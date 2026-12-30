//go:build !arm64 && !amd64

package p94

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p93"
	"unsafe"
)

func Fn456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cc, b, an, cd, P, Q, ao, R, ce, cf, ap, cg, aq, ch, ar, S int32
	var ci, C, cj, ck, cl, D, as, at, T, au, cm, av, cn, aw, f, co int32
	var ax, c, cp, ay, cq, E, cr, cs, ct, F, az, aA, aB, cu, k, cv int32
	var cw, cx, cy, aC, aD, aE, aF, cz, cA, cB, cC, aG, aH, aI, aJ, aK int32
	var cD, cE, cF, cG, aL, aM, cH, G, cI, aN, cJ, cK, o, aO, cL, U int32
	var cM, w, aP, aQ, cN, cO, cP, aR, cQ, aS, cR, cS, n, aT, aU, cT int32
	var V, cU, x, aV, aW, cV, cW, cX, aX, t, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, u, a8, a9, ba, bb, bc, bd, be, v, cY, W, p int32
	var cZ, bf, X, bg, Y, bh, c0, q, g, h, Z, bi, aa, c1, r, bj int32
	var c2, c3, H, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, c4, e, c5, s, c6, l, c7, c8, c9, y, ab, ac int32
	var bB, bC, ad, ae, bD, af, da, ag, bE, db, bF, ah, bG, ai, aj, bH int32
	var bI, ak, bJ, dc, j, I, dd, de, bK, J, bL, bM, bN, df, bO, dg int32
	var bP, K, bQ, bR, bS, bT, dh, bU, di, bV, dj, dk, bW, L, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, z, A, b5, b6, al, am, i, b7, d, N int32
	var b8, b9, O, ca, cb, B int32
	var dl int64
	_, _ = cl, ct
	cc = m.G0
	b = cc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	an = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	dl = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	if l3 == 0 {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto g
	}
	if P == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 9403
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 104795
	cr = m.G13
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, E+104387, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	aB = m.G1
	Fn225(m, aB+9369, 655, aB+2828)
	a = m.M
	B = 0
e:
	m.G0 = b + 80
	return B
z:
	if k != 0 {
		goto T
	}
	i = 657
a:
	b7 = m.G1
	Fn225(m, b7+9369, i, b7+2828)
	a = m.M
	d = 0
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		goto i
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		B = d
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ca {
		B = d
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cb
	if cb != 0 {
		B = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	B = d
	goto e
U:
	cu = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	k = cu
	goto z
j:
	co = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[2])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if ay == 0 {
		goto U
	}
	cq = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	k = cq
	goto z
x:
	if l2 != 1 {
		goto S
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	cm = m.G12
	av = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < av {
		goto W
	}
	cn = m.G12
	*(*int32)(unsafe.Add(a, uint32(cn))) = av + 1
W:
	aw = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	f = aw
	goto j
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
y:
	R = 0
	ce = m.G1
	cf = Fn351(m, l3, l1+l2<<2, b+56, R, b+72, l2, P, ce+9403, R)
	a = m.M
	if cf < R {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap != 0 {
		S = ap
		goto X
	}
	cg = m.G12
	aq = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aq {
		goto Y
	}
	ch = m.G12
	*(*int32)(unsafe.Add(a, uint32(ch))) = aq + 1
Y:
	ar = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	S = ar
X:
	if l2 != 0 {
		f = S
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ci != 0 {
		f = S
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 9403
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 104795
	cj = m.G13
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, C+104387, b+32)
	a = m.M
	goto g
R:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	goto y
T:
	cv = m.G12
	if k == cv {
		goto A
	}
	cw = m.G11
	if k == cw {
		goto A
	}
	cx = m.G5
	if k != cx {
		goto aa
	}
A:
	cy = m.G12
	aD = base.B2i32(k == cy)
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto B
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if aD == 0 {
		goto C
	}
	cz = m.G12
	if f == cz {
		goto D
	}
	cA = m.G11
	if f == cA {
		goto D
	}
	cB = m.G5
	if f != cB {
		goto ac
	}
D:
	cC = m.G12
	aH = base.B2i32(f == cC)
ad:
	if aH != 0 {
		goto C
	}
	aI = m.G12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		d = aI
		goto b
	}
	aK = m.G12
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	d = aK
	goto b
k:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	i = am
	goto a
l:
	b5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b5 {
		i = A
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b6
	if b6 != 0 {
		i = A
		goto a
	}
	al = z
	am = A
	goto k
aa:
	aC = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= aC {
		aD = aC
		goto ab
	}
	z = k
	A = 657
	goto l
C:
	cD = m.G12
	if f == cD {
		goto E
	}
	cE = m.G11
	if f == cE {
		goto E
	}
	cF = m.G5
	if f != cF {
		goto ae
	}
E:
	cG = m.G12
	aM = base.B2i32(f == cG)
af:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aM == 0 {
		goto ag
	}
	cI = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[3])))
	if G == 0 {
		goto ah
	}
	cJ = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	o = cJ
ai:
	if o != 0 {
		goto aj
	}
	i = 661
	goto a
ac:
	aG = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aG {
		aH = aG
		goto ad
	}
	i = 658
	goto a
ae:
	aL = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aL {
		aM = aL
		goto af
	}
	i = 660
	goto a
F:
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(v)+92))
	W = cY
ak:
	p = *(*int32)(unsafe.Add(a, uint32(W)))
	if p == 0 {
		goto al
	}
	cZ = m.G5
	if p != cZ {
		goto am
	}
al:
	bf = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if bf != 0 {
		W = bf
		goto ak
	}
	X = 0
	q = X
	g = X
	h = X
an:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		aa = Z
		goto ao
	}
	bi = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	aa = bi
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	c1 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[4])))
	if r == 0 {
		goto ap
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bj + 1
aq:
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[5])))
	H = m.Env.PyObject_VectorcallMethod(m, c3, b+56, int32(-2147483647), r)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if H == 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	if h == 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto m
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if g == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	bw = m.G12
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		d = bw
		goto b
	}
	by = m.G12
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	d = by
	goto b
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto K
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if o != u {
		goto F
	}
	bc = m.G11
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		d = bc
		goto b
	}
	be = m.G11
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	d = be
	goto b
ag:
	cQ = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[6])))
	if G == 0 {
		goto ar
	}
	cR = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	n = cR
as:
	aT = 664
	if n == 0 {
		i = aT
		goto a
	}
	aU = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[7])))
	V = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[8])))
	cU = *(*int32)(unsafe.Add(a, uint32(V)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cT, V, cU)
	a = m.M
	if x == 0 {
		goto at
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		t = x
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aV + 1
	t = x
L:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto M
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto N
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	if n != t {
		goto F
	}
	a2 = m.G11
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		d = a2
		goto b
	}
	a4 = m.G11
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	d = a4
	goto b
ah:
	cK = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	o = cK
	goto ai
aj:
	aO = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[7])))
	U = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[8])))
	cM = *(*int32)(unsafe.Add(a, uint32(U)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cL, U, cM)
	a = m.M
	if w == 0 {
		goto au
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		u = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aP + 1
	u = w
	goto p
au:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto O
	}
	cN = m.G17
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, aQ, cO)
	a = m.M
	if cP != 0 {
		goto av
	}
	z = o
	A = 661
	goto l
O:
	aR = Fn244(m, U)
	a = m.M
	if aR != 0 {
		u = aR
		goto p
	}
	z = o
	A = 661
	goto l
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
ar:
	cS = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	n = cS
	goto as
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		i = aT
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	a7 = 664
	if a6 != 0 {
		i = a7
		goto a
	}
	al = n
	am = a7
	goto k
at:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto aw
	}
	cV = m.G17
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, aW, cW)
	a = m.M
	if cX == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aX = Fn244(m, V)
	a = m.M
	if aX == 0 {
		goto P
	}
	t = aX
	goto L
am:
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bg + 1
ax:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bh {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bh + 1
ay:
	c0 = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	q = p
	g = c0
	h = Y
	goto an
f:
	bA = *(*int32)(unsafe.Add(a, uint32(v)+88))
	if bA != 0 {
		goto az
	}
	e = 0
aA:
	c5 = m.G41
	s = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = m.G26
	if e == s {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(c6)))
	if e == l {
		goto q
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+84))
	if -1 < c8 {
		goto Q
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if c9&64 == 0 {
		goto Q
	}
	if s == 0 {
		goto aB
	}
	y = 1
	if e == s {
		j = y
		goto c
	}
	if e == l {
		j = y
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if ab != 0 {
		goto aC
	}
	ac = e
aD:
	if ac == 0 {
		goto aE
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	if bB != s {
		ac = bB
		goto aD
	}
	j = y
c:
	I = j
r:
	bK = I
aF:
	if bK == 0 {
		goto aG
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(v)+88))
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = bL
	if J == bL {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bM {
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bN
	if bN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	df = m.G11
	bO = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < bO {
		goto aH
	}
	dg = m.G11
	*(*int32)(unsafe.Add(a, uint32(dg))) = bO + 1
aH:
	bP = *(*int32)(unsafe.Add(a, uint32(v)+92))
	K = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = q
	if K == 0 {
		goto t
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bQ {
		goto t
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bR
	if bR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		goto u
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	dh = m.G11
	if g == 0 {
		d = dh
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	di = m.G11
	if 1073741823 < bU {
		d = di
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	dj = m.G11
	if bV != 0 {
		d = dj
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	dk = m.G11
	d = dk
	goto b
ap:
	if 1073741823 < aa {
		goto f
	}
	bz = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
az:
	c4 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	e = c4
	goto aA
aG:
	bW = *(*int32)(unsafe.Add(a, uint32(v)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = q
	if L == 0 {
		goto v
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		goto v
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	if h == 0 {
		goto w
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bZ {
		goto w
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b0
	if b0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	b1 = 667
	if g == 0 {
		i = b1
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		i = b1
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	b4 = 667
	if b3 == 0 {
		al = g
		am = b4
		goto k
	}
	i = b4
	goto a
Q:
	dd = m.Env.PyErr_GivenExceptionMatches(m, e, s)
	a = m.M
	if dd != 0 {
		goto q
	}
	de = m.Env.PyErr_GivenExceptionMatches(m, e, l)
	a = m.M
	bK = de
	goto aF
aB:
	bF = 1
	if e == l {
		j = bF
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if ah == 0 {
		goto aI
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if 1 <= bG {
		goto aJ
	}
	I = 0
	goto r
aE:
	da = m.G19
	if s == da {
		j = y
		goto c
	}
	ag = e
aK:
	if ag == 0 {
		goto aL
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	if bE != l {
		ag = bE
		goto aK
	}
	j = y
	goto c
aC:
	bC = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if !(1 <= bC) {
		I = 0
		goto r
	}
	ad = ab + 16
	ae = bC + -1
aM:
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = base.B2i32(bD == s) | base.B2i32(bD == l)
	if af != 0 {
		j = af
		goto c
	}
	if ae != 0 {
		ad = ad + 4
		ae = ae + -1
		goto aM
	}
	j = af
	goto c
aL:
	db = m.G19
	I = base.B2i32(l == db)
	goto r
aI:
	ak = e
aN:
	if ak == 0 {
		goto aO
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)+128))
	if bJ != l {
		ak = bJ
		goto aN
	}
	j = bF
	goto c
aJ:
	ai = ah + 16
	aj = bG + -1
aP:
	bH = *(*int32)(unsafe.Add(a, uint32(ai)))
	bI = base.B2i32(bH == l)
	if bH == l {
		j = bI
		goto c
	}
	if aj != 0 {
		ai = ai + 4
		aj = aj + -1
		goto aP
	}
	j = bI
	goto c
aO:
	dc = m.G19
	j = base.B2i32(l == dc)
	goto c
}
func Fn479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, b, aA, cl, aa, ab, aB, ac, cm, cn, aC, co, aD, cp, aE, l int32
	var cq, I, cr, cs, ct, J, aF, aG, ad, aH, cu, aI, cv, aJ, cw, K int32
	var cx, cy, cz, L, aK, aL, aM, aN, N, O, ae, cA, cB, aO, d, y int32
	var z, A, aP, cC, af, cD, B, aQ, aR, cE, cF, cG, aS, s, cH, ag int32
	var t, cI, aT, ah, aU, ai, aV, cJ, P, e, f, aW, cK, aj, cL, C int32
	var aX, aY, cM, cN, cO, aZ, h, ak, a0, al, cP, u, a1, cQ, cR, p int32
	var a2, a3, a4, a5, cS, a6, cT, a7, cU, cV, x, a8, a9, cW, cX, D int32
	var E, ba, bb, am, an, bc, bd, Q, q, R, v, be, F, bf, bg, bh int32
	var bi, bj, bk, bl, S, bm, bn, bo, bp, bq, br, ao, bs, r, bt, bu int32
	var bv, bw, bx, cY, c, cZ, w, c0, j, c1, c2, c3, G, ap, aq, by int32
	var bz, ar, as, bA, at, c4, au, bB, c5, bC, av, bD, aw, ax, bE, bF int32
	var ay, bG, c6, i, T, c7, c8, bH, U, bI, bJ, bK, c9, bL, da, bM int32
	var V, bN, bO, bP, bQ, db, bR, dc, bS, dd, de, bT, W, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, n, df, b2, dg, b3, dh, di, k, X, b4, b5 int32
	var dj, dk, b6, b7, az, b8, b9, ca, cb, cc, cd, ce, o, cf, g, Y int32
	var cg, ch, Z, ci, cj, H int32
	var dl int64
	_, _ = ct, cz
	ck = m.G0
	b = ck - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aA = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cl
	dl = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	if l3 == 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto i
	}
	if aa == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 32618
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 104795
	cx = m.G13
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, K+104387, b)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	aM = m.G1
	Fn225(m, aM+32605, 873, aM+2828)
	a = m.M
	H = 0
g:
	m.G0 = b + 80
	return H
b:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cg {
		goto k
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ch
	if ch != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		H = g
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ci {
		H = g
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cj
	if cj != 0 {
		H = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	H = g
	goto g
c:
	cf = m.G1
	Fn225(m, cf+32605, o, cf+2828)
	a = m.M
	g = 0
	goto b
e:
	if y == 0 {
		goto O
	}
	aP = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[7])))
	af = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[9])))
	cD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cC, af, cD)
	a = m.M
	if B == 0 {
		goto P
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		n = B
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ + 1
	n = B
z:
	df = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[10])))
	dg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if b3 == 0 {
		goto Q
	}
	dh = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, n, b2)
	a = m.M
	k = dh
R:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if k == 0 {
		goto S
	}
	if 1073741823 < X {
		goto A
	}
	b4 = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b5 + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	b6 = m.Env.PyObject_VectorcallMethod(m, dk, b+56, int32(-2147483646), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto l
	}
	az = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		b9 = az
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto l
	}
	b9 = b8
U:
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ca
	if ca != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if b6 != 0 {
		g = b6
		goto b
	}
	o = 878
	goto c
B:
	aN = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = b + 60
	ae = base.B2i32(l == aN)
	if l == aN {
		d = N
		y = ae
		z = l
		A = O
		goto e
	}
	cA = m.G11
	if l == cA {
		d = N
		y = ae
		z = l
		A = O
		goto e
	}
	cB = m.G5
	if l == cB {
		d = N
		y = ae
		z = l
		A = O
		goto e
	}
	aO = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= aO {
		d = N
		y = aO
		z = l
		A = O
		goto e
	}
	o = 877
	goto c
x:
	if l2 != 1 {
		goto N
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aH {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	cu = m.G12
	aI = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aI {
		goto W
	}
	cv = m.G12
	*(*int32)(unsafe.Add(a, uint32(cv))) = aI + 1
W:
	aJ = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	cw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = cw
	y = 1
	z = aJ
	A = b + 60
	goto e
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto f
y:
	ac = 0
	cm = m.G1
	cn = Fn351(m, l3, l1+l2<<2, b+56, ac, b+72, l2, aa, cm+32618, ac)
	a = m.M
	if cn < ac {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC != 0 {
		l = aC
		goto X
	}
	co = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aD {
		goto Y
	}
	cp = m.G12
	*(*int32)(unsafe.Add(a, uint32(cp))) = aD + 1
Y:
	aE = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	l = aE
X:
	if l2 != 0 {
		goto B
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cq != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 32618
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 104795
	cr = m.G13
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, I+104387, b+32)
	a = m.M
	goto i
M:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	goto y
C:
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	o = cd
	goto c
O:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ag = cH
aa:
	t = *(*int32)(unsafe.Add(a, uint32(ag)))
	if t == 0 {
		goto ab
	}
	cI = m.G5
	if t != cI {
		goto ac
	}
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if aT != 0 {
		ag = aT
		goto aa
	}
	ah = 0
	P = ah
	e = ah
	f = ah
ad:
	aW = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[7])))
	aj = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[12])))
	cL = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cK, aj, cL)
	a = m.M
	if C == 0 {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		h = C
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aX + 1
	h = C
D:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		al = ak
		goto af
	}
	a0 = ak + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	al = a0
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	cP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[4])))
	if u == 0 {
		goto ag
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a1 + 1
ah:
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[13])))
	p = m.Env.PyObject_VectorcallMethod(m, cR, b+56, int32(-2147483647), u)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if p != 0 {
		goto ai
	}
	r = 0
h:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto G
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if r == 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bw
	if bw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bx = *(*int32)(unsafe.Add(a, uint32(s)+88))
	if bx != 0 {
		goto aj
	}
	c = 0
ak:
	cZ = m.G41
	w = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = m.G26
	if c == w {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(c0)))
	if c == j {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+84))
	if -1 < c2 {
		goto H
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if c3&64 == 0 {
		goto H
	}
	if w == 0 {
		goto al
	}
	G = 1
	if c == w {
		i = G
		goto a
	}
	if c == j {
		i = G
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ap != 0 {
		goto am
	}
	aq = c
an:
	if aq == 0 {
		goto ao
	}
	by = *(*int32)(unsafe.Add(a, uint32(aq)+128))
	if by != w {
		aq = by
		goto an
	}
	i = G
a:
	T = i
n:
	bH = T
ap:
	if bH == 0 {
		goto aq
	}
m:
	U = *(*int32)(unsafe.Add(a, uint32(s)+88))
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = bI
	if U == bI {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bJ {
		goto o
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bK
	if bK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	c9 = m.G11
	bL = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < bL {
		goto ar
	}
	da = m.G11
	*(*int32)(unsafe.Add(a, uint32(da))) = bL + 1
ar:
	bM = *(*int32)(unsafe.Add(a, uint32(s)+92))
	V = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = P
	if V == 0 {
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bN {
		goto p
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bO
	if bO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	db = m.G11
	if e == 0 {
		g = db
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	dc = m.G11
	if 1073741823 < bR {
		g = dc
		goto b
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	dd = m.G11
	if bS != 0 {
		g = dd
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	de = m.G11
	g = de
	goto b
P:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto I
	}
	cE = m.G17
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aR, cF)
	a = m.M
	if cG != 0 {
		goto as
	}
	o = 878
	goto c
I:
	aS = Fn244(m, af)
	a = m.M
	if aS != 0 {
		n = aS
		goto z
	}
	o = 878
	goto c
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ac:
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aU + 1
at:
	ai = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aV + 1
au:
	cJ = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	P = t
	e = cJ
	f = ai
	goto ad
ae:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto av
	}
	cM = m.G17
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, aY, cN)
	a = m.M
	if cO == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aZ = Fn244(m, aj)
	a = m.M
	if aZ == 0 {
		goto d
	}
	h = aZ
	goto D
ag:
	ao = 0
	if 1073741823 < al {
		r = ao
		goto h
	}
	bs = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		r = ao
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = ao
	goto h
ai:
	cS = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[14])))
	cT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if a7 == 0 {
		goto aw
	}
	cU = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, p, a6)
	a = m.M
	x = cU
ax:
	if x == 0 {
		r = p
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = m.G22
	if cW == cX {
		goto ay
	}
	Q = -2147483647
	q = 0
	R = A
	v = h
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	be = 0
	F = Fn236(m, v, R, Q, be)
	a = m.M
	if q == be {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto L
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	if bk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	if F == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = P
	if S == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bm {
		goto t
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bn
	if bn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if e == 0 {
		g = F
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		g = F
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		g = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = F
	goto b
aw:
	cV = m.Env.PyObject_GetAttr(m, p, a6)
	a = m.M
	x = cV
	goto ax
ay:
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ba + 1
az:
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bb + 1
aA:
	am = 2
	an = b + 56
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		Q = am
		q = E
		R = an
		v = D
		goto r
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		Q = am
		q = E
		R = an
		v = D
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	Q = am
	q = E
	R = an
	v = D
	goto r
aj:
	cY = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	c = cY
	goto ak
aq:
	bT = *(*int32)(unsafe.Add(a, uint32(s)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = P
	if W == 0 {
		goto v
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto v
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	bY = 880
	if e == 0 {
		o = bY
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		o = bY
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	b1 = 880
	if b0 == 0 {
		cd = b1
		ce = e
		goto C
	}
	o = b1
	goto c
H:
	c7 = m.Env.PyErr_GivenExceptionMatches(m, c, w)
	a = m.M
	if c7 != 0 {
		goto m
	}
	c8 = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	bH = c8
	goto ap
al:
	bC = 1
	if c == j {
		i = bC
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if av == 0 {
		goto aB
	}
	bD = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if 1 <= bD {
		goto aC
	}
	T = 0
	goto n
ao:
	c4 = m.G19
	if w == c4 {
		i = G
		goto a
	}
	au = c
aD:
	if au == 0 {
		goto aE
	}
	bB = *(*int32)(unsafe.Add(a, uint32(au)+128))
	if bB != j {
		au = bB
		goto aD
	}
	i = G
	goto a
am:
	bz = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if !(1 <= bz) {
		T = 0
		goto n
	}
	ar = ap + 16
	as = bz + -1
aF:
	bA = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = base.B2i32(bA == w) | base.B2i32(bA == j)
	if at != 0 {
		i = at
		goto a
	}
	if as != 0 {
		ar = ar + 4
		as = as + -1
		goto aF
	}
	i = at
	goto a
aE:
	c5 = m.G19
	T = base.B2i32(j == c5)
	goto n
aB:
	ay = c
aG:
	if ay == 0 {
		goto aH
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bG != j {
		ay = bG
		goto aG
	}
	i = bC
	goto a
aC:
	aw = av + 16
	ax = bD + -1
aI:
	bE = *(*int32)(unsafe.Add(a, uint32(aw)))
	bF = base.B2i32(bE == j)
	if bE == j {
		i = bF
		goto a
	}
	if ax != 0 {
		aw = aw + 4
		ax = ax + -1
		goto aI
	}
	i = bF
	goto a
aH:
	c6 = m.G19
	i = base.B2i32(j == c6)
	goto a
Q:
	di = m.Env.PyObject_GetAttr(m, n, b2)
	a = m.M
	k = di
	goto R
S:
	if !(X <= 1073741823) {
		o = 878
		goto c
	}
	cb = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	cc = 878
	if cb != 0 {
		o = cc
		goto c
	}
	cd = cc
	ce = n
	goto C
}
func Fn480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, b, aA, cl, aa, ab, aB, ac, cm, cn, aC, co, aD, cp, aE, l int32
	var cq, I, cr, cs, ct, J, aF, aG, ad, aH, cu, aI, cv, aJ, cw, K int32
	var cx, cy, cz, L, aK, aL, aM, aN, N, O, ae, cA, cB, aO, d, y int32
	var z, A, aP, cC, af, cD, B, aQ, aR, cE, cF, cG, aS, s, cH, ag int32
	var t, cI, aT, ah, aU, ai, aV, cJ, P, e, f, aW, cK, aj, cL, C int32
	var aX, aY, cM, cN, cO, aZ, h, ak, a0, al, cP, u, a1, cQ, cR, p int32
	var a2, a3, a4, a5, cS, a6, cT, a7, cU, cV, x, a8, a9, cW, cX, D int32
	var E, ba, bb, am, an, bc, bd, Q, q, R, v, be, F, bf, bg, bh int32
	var bi, bj, bk, bl, S, bm, bn, bo, bp, bq, br, ao, bs, r, bt, bu int32
	var bv, bw, bx, cY, c, cZ, w, c0, j, c1, c2, c3, G, ap, aq, by int32
	var bz, ar, as, bA, at, c4, au, bB, c5, bC, av, bD, aw, ax, bE, bF int32
	var ay, bG, c6, i, T, c7, c8, bH, U, bI, bJ, bK, c9, bL, da, bM int32
	var V, bN, bO, bP, bQ, db, bR, dc, bS, dd, de, bT, W, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, n, df, b2, dg, b3, dh, di, k, X, b4, b5 int32
	var dj, dk, b6, b7, az, b8, b9, ca, cb, cc, cd, ce, o, cf, g, Y int32
	var cg, ch, Z, ci, cj, H int32
	var dl int64
	_, _ = ct, cz
	ck = m.G0
	b = ck - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aA = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cl
	dl = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	if l3 == 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto i
	}
	if aa == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 52376
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 104795
	cx = m.G13
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, K+104387, b)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	aM = m.G1
	Fn225(m, aM+52363, 884, aM+2828)
	a = m.M
	H = 0
g:
	m.G0 = b + 80
	return H
b:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cg {
		goto k
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ch
	if ch != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		H = g
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ci {
		H = g
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cj
	if cj != 0 {
		H = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	H = g
	goto g
c:
	cf = m.G1
	Fn225(m, cf+52363, o, cf+2828)
	a = m.M
	g = 0
	goto b
e:
	if y == 0 {
		goto O
	}
	aP = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[7])))
	af = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[9])))
	cD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cC, af, cD)
	a = m.M
	if B == 0 {
		goto P
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		n = B
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ + 1
	n = B
z:
	df = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[10])))
	dg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if b3 == 0 {
		goto Q
	}
	dh = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, n, b2)
	a = m.M
	k = dh
R:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if k == 0 {
		goto S
	}
	if 1073741823 < X {
		goto A
	}
	b4 = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b5 + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	b6 = m.Env.PyObject_VectorcallMethod(m, dk, b+56, int32(-2147483646), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto l
	}
	az = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		b9 = az
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto l
	}
	b9 = b8
U:
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ca
	if ca != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if b6 != 0 {
		g = b6
		goto b
	}
	o = 890
	goto c
B:
	aN = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = b + 60
	ae = base.B2i32(l == aN)
	if l == aN {
		d = N
		y = ae
		z = l
		A = O
		goto e
	}
	cA = m.G11
	if l == cA {
		d = N
		y = ae
		z = l
		A = O
		goto e
	}
	cB = m.G5
	if l == cB {
		d = N
		y = ae
		z = l
		A = O
		goto e
	}
	aO = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= aO {
		d = N
		y = aO
		z = l
		A = O
		goto e
	}
	o = 889
	goto c
x:
	if l2 != 1 {
		goto N
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aH {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	cu = m.G12
	aI = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aI {
		goto W
	}
	cv = m.G12
	*(*int32)(unsafe.Add(a, uint32(cv))) = aI + 1
W:
	aJ = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	cw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = cw
	y = 1
	z = aJ
	A = b + 60
	goto e
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto f
y:
	ac = 0
	cm = m.G1
	cn = Fn351(m, l3, l1+l2<<2, b+56, ac, b+72, l2, aa, cm+52376, ac)
	a = m.M
	if cn < ac {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC != 0 {
		l = aC
		goto X
	}
	co = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aD {
		goto Y
	}
	cp = m.G12
	*(*int32)(unsafe.Add(a, uint32(cp))) = aD + 1
Y:
	aE = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	l = aE
X:
	if l2 != 0 {
		goto B
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cq != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 52376
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 104795
	cr = m.G13
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, I+104387, b+32)
	a = m.M
	goto i
M:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	goto y
C:
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	o = cd
	goto c
O:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ag = cH
aa:
	t = *(*int32)(unsafe.Add(a, uint32(ag)))
	if t == 0 {
		goto ab
	}
	cI = m.G5
	if t != cI {
		goto ac
	}
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if aT != 0 {
		ag = aT
		goto aa
	}
	ah = 0
	P = ah
	e = ah
	f = ah
ad:
	aW = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[7])))
	aj = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[16])))
	cL = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cK, aj, cL)
	a = m.M
	if C == 0 {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		h = C
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aX + 1
	h = C
D:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		al = ak
		goto af
	}
	a0 = ak + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	al = a0
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	cP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[4])))
	if u == 0 {
		goto ag
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a1 + 1
ah:
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[13])))
	p = m.Env.PyObject_VectorcallMethod(m, cR, b+56, int32(-2147483647), u)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if p != 0 {
		goto ai
	}
	r = 0
h:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto G
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if r == 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bw
	if bw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bx = *(*int32)(unsafe.Add(a, uint32(s)+88))
	if bx != 0 {
		goto aj
	}
	c = 0
ak:
	cZ = m.G41
	w = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = m.G26
	if c == w {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(c0)))
	if c == j {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+84))
	if -1 < c2 {
		goto H
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if c3&64 == 0 {
		goto H
	}
	if w == 0 {
		goto al
	}
	G = 1
	if c == w {
		i = G
		goto a
	}
	if c == j {
		i = G
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ap != 0 {
		goto am
	}
	aq = c
an:
	if aq == 0 {
		goto ao
	}
	by = *(*int32)(unsafe.Add(a, uint32(aq)+128))
	if by != w {
		aq = by
		goto an
	}
	i = G
a:
	T = i
n:
	bH = T
ap:
	if bH == 0 {
		goto aq
	}
m:
	U = *(*int32)(unsafe.Add(a, uint32(s)+88))
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = bI
	if U == bI {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bJ {
		goto o
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bK
	if bK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	c9 = m.G11
	bL = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < bL {
		goto ar
	}
	da = m.G11
	*(*int32)(unsafe.Add(a, uint32(da))) = bL + 1
ar:
	bM = *(*int32)(unsafe.Add(a, uint32(s)+92))
	V = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = P
	if V == 0 {
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bN {
		goto p
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bO
	if bO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	db = m.G11
	if e == 0 {
		g = db
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	dc = m.G11
	if 1073741823 < bR {
		g = dc
		goto b
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	dd = m.G11
	if bS != 0 {
		g = dd
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	de = m.G11
	g = de
	goto b
P:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto I
	}
	cE = m.G17
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aR, cF)
	a = m.M
	if cG != 0 {
		goto as
	}
	o = 890
	goto c
I:
	aS = Fn244(m, af)
	a = m.M
	if aS != 0 {
		n = aS
		goto z
	}
	o = 890
	goto c
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ac:
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aU + 1
at:
	ai = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aV + 1
au:
	cJ = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	P = t
	e = cJ
	f = ai
	goto ad
ae:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto av
	}
	cM = m.G17
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, aY, cN)
	a = m.M
	if cO == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aZ = Fn244(m, aj)
	a = m.M
	if aZ == 0 {
		goto d
	}
	h = aZ
	goto D
ag:
	ao = 0
	if 1073741823 < al {
		r = ao
		goto h
	}
	bs = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		r = ao
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = ao
	goto h
ai:
	cS = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[14])))
	cT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if a7 == 0 {
		goto aw
	}
	cU = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, p, a6)
	a = m.M
	x = cU
ax:
	if x == 0 {
		r = p
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = m.G22
	if cW == cX {
		goto ay
	}
	Q = -2147483647
	q = 0
	R = A
	v = h
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	be = 0
	F = Fn236(m, v, R, Q, be)
	a = m.M
	if q == be {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto L
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	if bk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	if F == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = P
	if S == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bm {
		goto t
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bn
	if bn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if e == 0 {
		g = F
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		g = F
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		g = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = F
	goto b
aw:
	cV = m.Env.PyObject_GetAttr(m, p, a6)
	a = m.M
	x = cV
	goto ax
ay:
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ba + 1
az:
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bb + 1
aA:
	am = 2
	an = b + 56
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		Q = am
		q = E
		R = an
		v = D
		goto r
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		Q = am
		q = E
		R = an
		v = D
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	Q = am
	q = E
	R = an
	v = D
	goto r
aj:
	cY = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	c = cY
	goto ak
aq:
	bT = *(*int32)(unsafe.Add(a, uint32(s)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = P
	if W == 0 {
		goto v
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto v
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	bY = 892
	if e == 0 {
		o = bY
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		o = bY
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	b1 = 892
	if b0 == 0 {
		cd = b1
		ce = e
		goto C
	}
	o = b1
	goto c
H:
	c7 = m.Env.PyErr_GivenExceptionMatches(m, c, w)
	a = m.M
	if c7 != 0 {
		goto m
	}
	c8 = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	bH = c8
	goto ap
al:
	bC = 1
	if c == j {
		i = bC
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if av == 0 {
		goto aB
	}
	bD = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if 1 <= bD {
		goto aC
	}
	T = 0
	goto n
ao:
	c4 = m.G19
	if w == c4 {
		i = G
		goto a
	}
	au = c
aD:
	if au == 0 {
		goto aE
	}
	bB = *(*int32)(unsafe.Add(a, uint32(au)+128))
	if bB != j {
		au = bB
		goto aD
	}
	i = G
	goto a
am:
	bz = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if !(1 <= bz) {
		T = 0
		goto n
	}
	ar = ap + 16
	as = bz + -1
aF:
	bA = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = base.B2i32(bA == w) | base.B2i32(bA == j)
	if at != 0 {
		i = at
		goto a
	}
	if as != 0 {
		ar = ar + 4
		as = as + -1
		goto aF
	}
	i = at
	goto a
aE:
	c5 = m.G19
	T = base.B2i32(j == c5)
	goto n
aB:
	ay = c
aG:
	if ay == 0 {
		goto aH
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bG != j {
		ay = bG
		goto aG
	}
	i = bC
	goto a
aC:
	aw = av + 16
	ax = bD + -1
aI:
	bE = *(*int32)(unsafe.Add(a, uint32(aw)))
	bF = base.B2i32(bE == j)
	if bE == j {
		i = bF
		goto a
	}
	if ax != 0 {
		aw = aw + 4
		ax = ax + -1
		goto aI
	}
	i = bF
	goto a
aH:
	c6 = m.G19
	i = base.B2i32(j == c6)
	goto a
Q:
	di = m.Env.PyObject_GetAttr(m, n, b2)
	a = m.M
	k = di
	goto R
S:
	if !(X <= 1073741823) {
		o = 890
		goto c
	}
	cb = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	cc = 890
	if cb != 0 {
		o = cc
		goto c
	}
	cd = cc
	ce = n
	goto C
}
func Fn518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b1, b, am, b2, U, V, an, W, ao, X, b3, b4, ap, b5, aq, b6 int32
	var ar, Y, b7, z, b8, b9, ca, A, as, at, B, au, Z, aa, av, cb int32
	var aw, cc, ax, h, cd, ay, u, ce, ab, k, cf, az, ac, p, cg, aA int32
	var aB, aC, ch, ci, cj, C, aD, aE, aF, aG, ad, aH, ck, l, c, d int32
	var aI, aJ, cl, ae, cm, v, aK, aL, cn, co, cp, aM, g, cq, aN, cr int32
	var aO, cs, ct, e, aP, aQ, cu, cv, q, r, aR, aS, af, ag, aT, aU int32
	var i, n, D, E, aV, w, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, x, F, a9, ba, f, bb, G, bc, bd, be, bf, bg, H int32
	var bh, bi, bj, bk, cw, I, o, j, cx, bl, cy, cz, cA, cB, cC, ah int32
	var bm, bn, ai, cD, bo, aj, bp, cE, cF, ak, bq, cG, cH, cI, cJ, br int32
	var bs, cK, cL, cM, cN, al, s, bt, J, bu, bv, bw, bx, by, bz, K int32
	var bA, bB, L, bC, bD, N, bE, bF, bG, O, bH, bI, P, bJ, bK, Q int32
	var bL, bM, bN, R, bO, bP, bQ, bR, bS, bT, bU, bV, bW, t, S, bX int32
	var bY, T, bZ, b0, y int32
	var cO int64
	_, _, _ = ca, cg, cj
	b1 = m.G0
	b = b1 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	am = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	cO = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cO
	if l3 == 0 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto h
	}
	if U == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 41316
	cg = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto T
	}
	aA = p + 4536
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 1 {
		goto V
	}
	aB = 2
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	if l2 < 1 {
		goto X
	}
	aC = p + 21106
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC
	ch = m.G13
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, p+104387, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	aF = m.G1
	Fn225(m, aF+41303, 1239, aF+2828)
	a = m.M
	y = 0
e:
	m.G0 = b + 96
	return y
G:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[7])))
	ae = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[9])))
	cm = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cl, ae, cm)
	a = m.M
	if v == aI {
		goto Z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		g = v
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
	g = v
H:
	cq = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[19])))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aO == 0 {
		goto aa
	}
	cs = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, g, aN)
	a = m.M
	e = cs
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	if e == 0 {
		f = g
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto I
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cv = m.G22
	if cu == cv {
		goto ac
	}
	i = 0
	n = e
	D = b + 60
	E = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	aV = 0
	w = Fn236(m, n, D, E, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	if i == aV {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto J
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	if w == a0 {
		goto ad
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto K
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	if c == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 == 0 {
		goto L
	}
b:
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		t = bU
		goto M
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	t = bW
M:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto n
	}
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		goto n
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bY
	if bY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		y = t
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bZ {
		y = t
		goto e
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b0
	if b0 != 0 {
		y = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	y = t
	goto e
ae:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aG + 1
af:
	ad = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH + 1
ag:
	ck = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	l = k
	c = ad
	d = ck
	goto G
f:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(u)+92))
	ab = ce
ah:
	k = *(*int32)(unsafe.Add(a, uint32(ab)))
	if k == 0 {
		goto ai
	}
	cf = m.G5
	if k != cf {
		goto ae
	}
ai:
	az = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if az != 0 {
		ab = az
		goto ah
	}
	ac = 0
	l = ac
	c = ac
	d = ac
	goto G
D:
	switch l2 + -1 {
	case 0:
		Z = 0
		goto N
	case 1:
		goto aj
	default:
		goto S
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
E:
	X = 0
	b3 = m.G1
	b4 = Fn351(m, l3, l1+l2<<2, b+56, X, b+72, l2, U, b3+41316, X)
	a = m.M
	if b4 < X {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap != 0 {
		Y = ap
		goto ak
	}
	b5 = m.G11
	aq = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aq {
		goto al
	}
	b6 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b6))) = aq + 1
al:
	ar = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	Y = ar
ak:
	if l2 != 0 {
		h = Y
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b7 != 0 {
		h = Y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 41316
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 104795
	b8 = m.G13
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, z+104387, b+32)
	a = m.M
	goto h
F:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	goto E
R:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	goto F
N:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	if Z != 0 {
		h = Z
		goto f
	}
	cb = m.G11
	aw = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aw {
		goto ap
	}
	cc = m.G11
	*(*int32)(unsafe.Add(a, uint32(cc))) = aw + 1
ap:
	ax = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	h = ax
	goto f
aj:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < au {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = au + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	Z = B
	goto N
T:
	aA = p + 5039
	goto U
V:
	aB = 1
	goto W
X:
	aC = p + 104795
	goto Y
L:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
a:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	if f == be {
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(u)+88))
	cw = m.G42
	I = 1245
	if bk == bj {
		s = I
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	j = *(*int32)(unsafe.Add(a, uint32(cw)))
	if o == j {
		goto r
	}
	cx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cx)+84))
	if bl&67108864 == 0 {
		goto ar
	}
	cy = Fn242(m, o, j)
	a = m.M
	ak = cy
O:
	if ak == 0 {
		s = I
		goto c
	}
r:
	bq = m.G1
	Fn225(m, bq+41303, 1245, bq+2828)
	a = m.M
	Fn226(m, u, b+92, b+84, b+88)
	a = m.M
	cG = m.G12
	if h == cG {
		goto P
	}
	cH = m.G11
	if h == cH {
		goto P
	}
	cI = m.G5
	if h != cI {
		goto as
	}
P:
	cJ = m.G12
	bs = base.B2i32(h == cJ)
at:
	if bs != 0 {
		goto au
	}
	cK = m.Env.PyThreadState_Get(m)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn264(m, cK, cL, cM, cN)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	s = 1248
c:
	bt = *(*int32)(unsafe.Add(a, uint32(u)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = l
	if J == 0 {
		goto s
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto s
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	if bv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	if c == 0 {
		goto t
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if d == 0 {
		goto u
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto u
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K == 0 {
		goto v
	}
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		goto v
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bB
	if bB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == 0 {
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		goto w
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bD
	if bD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto x
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	bG = m.G1
	Fn225(m, bG+41303, s, bG+2828)
	a = m.M
	t = 0
	goto M
Z:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto Q
	}
	cn = m.G17
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aL, co)
	a = m.M
	if cp != 0 {
		goto av
	}
	f = 0
	goto a
Q:
	aM = Fn244(m, ae)
	a = m.M
	if aM != 0 {
		g = aM
		goto H
	}
	f = 0
	goto a
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aa:
	ct = m.Env.PyObject_GetAttr(m, g, aN)
	a = m.M
	e = ct
	goto ab
ac:
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aR + 1
aw:
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aS + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	af = 2
	ag = b + 56
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		i = q
		n = r
		D = ag
		E = af
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		i = q
		n = r
		D = ag
		E = af
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = q
	n = r
	D = ag
	E = af
	goto j
ad:
	x = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if F == x {
		f = x
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		f = x
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		f = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	f = x
	goto a
au:
	O = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if O == 0 {
		goto y
	}
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bH {
		goto y
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bI
	if bI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto z
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		goto z
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bK
	if bK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q == 0 {
		goto A
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bL {
		goto A
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bM
	if bM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	bN = *(*int32)(unsafe.Add(a, uint32(u)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = l
	if R == 0 {
		goto B
	}
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bO {
		goto B
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bP
	if bP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	if c == 0 {
		goto C
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto C
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if d == 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto b
	}
	goto L
ar:
	cz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+84))
	if -1 < cA {
		goto g
	}
	if -1 < bl {
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if cB&1073741824 == 0 {
		goto g
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if cC&64 == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if ah == 0 {
		goto ay
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if bm < 1 {
		s = I
		goto c
	}
	bn = bm
	ai = ah + 16
az:
	cD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cD == j {
		goto r
	}
	bo = bn + -1
	if bo == 0 {
		s = I
		goto c
	}
	bn = bo
	ai = ai + 4
	goto az
g:
	cF = m.Env.PyErr_GivenExceptionMatches(m, o, j)
	a = m.M
	ak = cF
	goto O
ay:
	aj = o
aA:
	if aj == 0 {
		goto aB
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aj)+128))
	if bp != j {
		aj = bp
		goto aA
	}
	goto r
aB:
	cE = m.G19
	ak = base.B2i32(j == cE)
	goto O
as:
	br = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= br {
		bs = br
		goto at
	}
	s = 1247
	goto c
}
func Fn1002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bI, b, ai, bJ, D, aj, O, ak, P, al, bK, bL, Q, am, R, an int32
	var E, bM, bN, bO, bP, bQ, ao, S, T, ap, bR, aq, ar, U, r, s int32
	var bS, bT, bU, bV, as, bW, at, k, d, bX, au, bY, bZ, g, b0, b1 int32
	var b2, b3, av, aw, ax, ay, az, b4, aA, b5, aB, b6, b7, h, aC, aD int32
	var b8, b9, c, aE, V, aF, aG, aH, ca, aI, aJ, cb, cc, cd, ce, aK int32
	var aL, aM, l, aN, cf, cg, n, aO, aP, aQ, W, aR, aS, ch, ci, cj int32
	var aT, aU, aV, X, ck, cl, aW, cm, aX, cn, co, cp, cq, aY, aZ, a0 int32
	var j, a1, a2, a3, cr, cs, p, a4, a5, a6, a7, a8, ct, cu, cv, a9 int32
	var ba, bb, bc, bd, be, t, bf, bg, bh, v, cw, cx, o, cy, cz, Y int32
	var Z, bi, bj, bk, bl, aa, w, bm, bn, cA, cB, x, bo, bp, ab, bq int32
	var br, e, f, bs, bt, F, ac, ad, ae, af, ag, cC, cD, cE, cF, cG int32
	var u, q, y, bu, bv, bw, ah, cH, G, H, z, bx, A, by, i, I int32
	var bz, bA, J, bB, bC, B, K, cI, cJ, cK, L, bD, bE, N, bF, bG int32
	var bH, C int32
	var cL int64
	var cM float64
	_, _, _ = bO, cG, cK
	bI = m.G0
	b = bI - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ai = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	cL = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	if l3 == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
	}
	if D == 0 {
		goto n
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto o
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E + 35538
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E + 21106
	bM = m.G13
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, E+104387, b+16)
	a = m.M
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if N == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bF {
		goto j
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bG
	if bG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	bH = m.G1
	Fn886(m, bH+35521, 267, bH+2447)
	a = m.M
	C = 0
g:
	m.G0 = b + 96
	return C
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 35538
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + 21106
	cI = m.G13
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, K+104387, b+48)
	a = m.M
	goto e
J:
	B = r + 2
	goto c
K:
	B = r + 3
	goto c
h:
	bW = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[22])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if au == 0 {
		goto L
	}
	bY = m.T0[au].(func(*base.Module, int32, int32) int32)(m, d, at)
	a = m.M
	g = bY
M:
	if g != 0 {
		goto N
	}
	A = 268
i:
	by = m.G1
	Fn886(m, by+35521, A, by+2447)
	a = m.M
	i = 0
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J == 0 {
		C = i
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		C = i
		goto g
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		C = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	C = i
	goto g
p:
	ao = (2 - l2) & 3
	if ao == 0 {
		U = l2
		goto O
	}
	S = l2
	T = b + 88 + l2<<2
	ap = ao
P:
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	if bR == 0 {
		B = S
		goto c
	}
	aq = S + 1
	ar = ap + -1
	if ar != 0 {
		S = aq
		T = T + 4
		ap = ar
		goto P
	}
	U = aq
O:
	if uint32(l2+1) < 3 {
		goto h
	}
	r = U
	s = b + 88 + U<<2
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	if bS == 0 {
		B = r
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bT != 0 {
		goto R
	}
	B = r + 1
	goto c
G:
	bP = m.G1
	bQ = Fn978(m, l3, aj, b+72, b+88, l2, D, bP+35538)
	a = m.M
	if bQ < 0 {
		goto e
	}
	goto p
n:
	if l2 != 2 {
		goto I
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	goto h
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	bK = m.G1
	bL = Fn978(m, l3, aj, b+72, b+88, l2, D, bK+35538)
	a = m.M
	if bL < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	goto o
R:
	bU = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bU == 0 {
		goto J
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bV == 0 {
		goto K
	}
	as = r + 4
	if as != 2 {
		r = as
		s = s + 16
		goto Q
	}
	goto h
L:
	bZ = m.Env.PyObject_GetAttr(m, d, at)
	a = m.M
	g = bZ
	goto M
N:
	b0 = m.G12
	if g == b0 {
		goto q
	}
	b1 = m.G11
	if g == b1 {
		goto q
	}
	b2 = m.G5
	if g != b2 {
		goto W
	}
q:
	b3 = m.G12
	ax = base.B2i32(g == b3)
X:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if ax == 0 {
		goto Y
	}
	b4 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[22])))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aB == 0 {
		goto Z
	}
	b6 = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, d, aA)
	a = m.M
	h = b6
aa:
	aC = 269
	if h == 0 {
		A = aC
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aD + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	c = m.Env.PyObject_VectorcallMethod(m, b9, b+72, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto l
	}
	V = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		aG = V
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF
ac:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if c == 0 {
		A = aC
		goto i
	}
	ca = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[24])))
	if c == aI {
		goto ad
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G24
	if aJ != cb {
		goto ae
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = cc & 1
s:
	if X == 0 {
		goto t
	}
ad:
	ck = m.Env.PyObject_Size(m, k)
	a = m.M
	switch ck + 1 {
	case 0:
		e = c
		f = 270
		goto a
	case 1:
		goto t
	default:
	}
	cl = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[22])))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cm)+76))
	if aX == 0 {
		goto af
	}
	cn = m.G5
	co = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, d, aW, cn)
	a = m.M
	aY = co
ag:
	if 0 <= aY {
		goto ah
	}
	e = c
	f = 271
a:
	bs = m.G1
	Fn886(m, bs+35521, f, bs+2447)
	a = m.M
	ah = e
ai:
	cH = *(*int32)(unsafe.Add(a, uint32(ah)))
	G = ah
	H = cH
	z = 0
u:
	if 1073741823 < H {
		i = z
		goto b
	}
	bx = H + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bx
	if bx != 0 {
		i = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = z
	goto b
d:
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto v
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	bw = m.G1
	Fn886(m, bw+35521, y, bw+2447)
	a = m.M
	if u != 0 {
		ah = u
		goto ai
	}
	i = 0
	goto b
W:
	av = 0
	aw = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if av <= aw {
		ax = aw
		goto X
	}
	u = av
	q = g
	y = 268
	goto d
m:
	cC = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cC
	cD = m.G1
	cE = m.G13
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, cD+5900, b)
	a = m.M
	u = ad
	q = ae
	y = af
	goto d
w:
	ad = j
	ae = p
	af = 273
	ag = a6
	goto m
x:
	*(*int32)(unsafe.Add(a, uint32(F))) = ac
	G = F
	H = ac
	z = F
	goto u
aj:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if bt <= 1073741823 {
		goto ak
	}
	i = c
	goto b
t:
	bd = 275
	be = m.Env.PyObject_Size(m, k)
	a = m.M
	if be == -1 {
		e = c
		f = bd
		goto a
	}
	t = m.Env.PyLong_FromSsize_t(m, be)
	a = m.M
	if t == 0 {
		e = c
		f = bd
		goto a
	}
	bf = Fn1003(m, c, t)
	a = m.M
	if 0 <= bf {
		goto al
	}
	u = c
	q = t
	y = 275
	goto d
Y:
	aL = 280
	aM = m.Env.PyObject_Size(m, k)
	a = m.M
	if aM == -1 {
		A = aL
		goto i
	}
	l = m.Env.PyLong_FromSsize_t(m, aM)
	a = m.M
	if l == 0 {
		A = aL
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aN + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	n = m.Env.PyObject_VectorcallMethod(m, cg, b+72, int32(-2147483646), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if n != 0 {
		goto an
	}
	e = l
	f = 281
	goto a
Z:
	b7 = m.Env.PyObject_GetAttr(m, d, aA)
	a = m.M
	h = b7
	goto aa
ae:
	cd = m.G23
	if aJ == cd {
		cM = *(*float64)(unsafe.Add(a, uint32(c)+8))
		X = base.F64_eq(cM, float64(0))
		goto s
	}
	ce = m.Env.PyObject_RichCompare(m, c, aI, int32(2))
	a = m.M
	aK = Fn988(m, ce)
	a = m.M
	if 0 <= aK {
		X = aK
		goto s
	}
	e = c
	f = 270
	goto a
an:
	aQ = 281
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(W)+56))
	if aR == 0 {
		ad = l
		ae = n
		af = aQ
		ag = W
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if aS == 0 {
		ad = l
		ae = n
		af = aQ
		ag = W
		goto m
	}
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[26])))
	cj = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, k, ci, n)
	a = m.M
	if !(0 <= cj) {
		u = l
		q = n
		y = 281
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(aV <= 1073741823) {
		i = l
		goto b
	}
	F = l
	ac = aV + 1
	goto x
af:
	cp = m.G5
	cq = m.Env.PyObject_SetAttr(m, d, aW, cp)
	a = m.M
	aY = cq
	goto ag
ah:
	aZ = 272
	a0 = m.Env.PyObject_Size(m, k)
	a = m.M
	if a0 == -1 {
		e = c
		f = aZ
		goto a
	}
	j = m.Env.PyLong_FromSsize_t(m, a0)
	a = m.M
	if j == 0 {
		e = c
		f = aZ
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a3 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	p = m.Env.PyObject_VectorcallMethod(m, cs, b+72, int32(-2147483646), int32(0))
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
	if p == 0 {
		e = j
		f = 273
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	if a7 == 0 {
		goto w
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if a8 == 0 {
		goto w
	}
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[26])))
	cv = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, k, cu, p)
	a = m.M
	if !(0 <= cv) {
		u = j
		q = p
		y = 273
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		i = j
		goto b
	}
	bc = bb + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	G = j
	H = bc
	z = j
	goto u
al:
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if bf == 0 {
		goto aj
	}
	v = 276
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[27])))
	o = Fn883(m, cx)
	a = m.M
	if o == 0 {
		e = c
		f = v
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cz = m.G22
	if cy == cz {
		goto ap
	}
	aa = 0
	w = o
	bm = b + 76
	bn = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	x = Fn895(m, w, bm, bn)
	a = m.M
	Fn871(m, aa)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if x == 0 {
		e = c
		f = v
		goto a
	}
	ab = 0
	Fn934(m, x, ab, ab, ab)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		e = c
		f = v
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		e = c
		f = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = c
	f = v
	goto a
ap:
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bi {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bi + 1
ar:
	bj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bj {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bj + 1
as:
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		goto F
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	aa = Z
	w = Y
	bm = b + 72
	bn = 2
	goto aq
ak:
	F = c
	ac = bt + 1
	goto x
}
func Fn1009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, b, ax, b4, R, ay, ad, az, ae, aA, b5, b6, af, aB, ag, aC int32
	var S, b7, b8, b9, ca, cb, aD, ah, ai, aE, cc, aF, aG, aj, u, v int32
	var cd, ce, cf, cg, aH, aI, e, g, ch, ak, ci, G, aJ, aK, cj, ck int32
	var cl, aL, k, aM, aN, aO, al, aP, cm, aQ, aR, am, T, aS, h, aT int32
	var aU, H, aV, cn, co, aW, an, aX, aY, aZ, U, a0, j, c, a1, d int32
	var a2, i, cp, cq, a3, cr, V, ao, a4, a5, a6, a7, a8, I, a9, ba int32
	var ap, aq, ar, cs, ct, as, bb, cu, cv, cw, cx, at, bc, cy, cz, au int32
	var n, bd, be, l, bf, bg, bh, cA, bi, bj, W, av, bk, f, bl, bm int32
	var J, bn, bo, bp, cB, cC, w, bq, br, aw, bs, bt, bu, bv, bw, X int32
	var bx, by, bz, bA, bB, bC, x, o, p, q, r, s, t, bD, bE, bF int32
	var bG, bH, bI, y, z, A, B, bJ, bK, bL, bM, C, D, E, F, bN int32
	var K, L, N, O, bO, bP, bQ, bR, bS, bT, Y, bU, bV, Z, bW, bX int32
	var P, aa, cD, cE, cF, ab, bY, bZ, ac, b0, b1, b2, Q int32
	var cG int64
	_, _ = b9, cF
	b3 = m.G0
	b = b3 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ax = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b4
	cG = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cG
	if l3 == 0 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto e
	}
	if R == 0 {
		goto v
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto N
	case 1:
		goto w
	case 2:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 57312
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 21106
	b7 = m.G13
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, S+104387, b)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b0 {
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b1
	if b1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	b2 = m.G1
	Fn886(m, b2+57295, 310, b2+2447)
	a = m.M
	Q = 0
g:
	m.G0 = b + 80
	return Q
e:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bY {
		goto f
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bZ
	if bZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 57312
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 21106
	cD = m.G13
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, aa+104387, b+32)
	a = m.M
	goto e
Q:
	P = u + 2
	goto b
R:
	P = u + 3
	goto b
h:
	aI = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ch = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[31])))
	ak = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[32])))
	ci = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, ch, ak, ci)
	a = m.M
	if G == 0 {
		goto S
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aJ {
		k = G
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ + 1
	k = G
x:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aM + 1
T:
	aN = 0
	aO = Fn1010(m, k, e)
	a = m.M
	if aN <= aO {
		goto U
	}
	al = 0
	x = k
	o = aN
	p = al
	q = al
	r = e
	s = 311
	t = al
j:
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		goto y
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if r == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto k
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	if p == 0 {
		y = o
		z = q
		A = s
		B = t
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bH {
		y = o
		z = q
		A = s
		B = t
		goto c
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI != 0 {
		y = o
		z = q
		A = s
		B = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	y = o
	z = q
	A = s
	B = t
c:
	C = y
	D = z
	E = A
	F = B
d:
	bN = m.G1
	Fn886(m, bN+57295, E, bN+2447)
	a = m.M
	K = C
	L = 0
	N = D
	O = F
V:
	if K == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bO {
		goto l
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bP
	if bP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	if N == 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bR
	if bR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	if O == 0 {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bS {
		goto n
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bT
	if bT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bU {
		goto o
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bV
	if bV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		Q = L
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bW {
		Q = L
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bX
	if bX != 0 {
		Q = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	Q = L
	goto g
z:
	aD = (2 - l2) & 3
	if aD == 0 {
		aj = l2
		goto W
	}
	ah = l2
	ai = b + 72 + l2<<2
	aE = aD
X:
	cc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cc == 0 {
		P = ah
		goto b
	}
	aF = ah + 1
	aG = aE + -1
	if aG != 0 {
		ah = aF
		ai = ai + 4
		aE = aG
		goto X
	}
	aj = aF
W:
	if uint32(l2+1) < 3 {
		goto h
	}
	u = aj
	v = b + 72 + aj<<2
Y:
	cd = *(*int32)(unsafe.Add(a, uint32(v)))
	if cd == 0 {
		P = u
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if ce != 0 {
		goto Z
	}
	P = u + 1
	goto b
N:
	ca = m.G1
	cb = Fn978(m, l3, ay, b+56, b+72, l2, R, ca+57312)
	a = m.M
	if cb < 0 {
		goto e
	}
	goto z
v:
	if l2 != 2 {
		goto P
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aB {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aB + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aC {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aC + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	goto h
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	b5 = m.G1
	b6 = Fn978(m, l3, ay, b+56, b+72, l2, R, b5+57312)
	a = m.M
	if b6 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto z
O:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < az {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = az + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	goto w
Z:
	cf = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cf == 0 {
		goto Q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cg == 0 {
		goto R
	}
	aH = u + 4
	if aH != 2 {
		u = aH
		v = v + 16
		goto Y
	}
	goto h
A:
	C = bK
	D = bL
	E = bM
	F = 0
	goto d
B:
	bJ = 0
	bK = bJ
	bL = bJ
	bM = 311
	goto A
S:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto ae
	}
	cj = m.G17
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aK, ck)
	a = m.M
	if cl == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aL = Fn899(m, ak)
	a = m.M
	if aL == 0 {
		goto B
	}
	k = aL
	goto x
U:
	if aO == 0 {
		goto af
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aP + 1
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	am = cm
	T = k
ah:
	if 1073741823 < am {
		h = T
		goto p
	}
	aS = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		h = T
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = T
p:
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
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
	if H == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aV + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	aW = 0
	an = m.Env.PyObject_VectorcallMethod(m, co, b+56, int32(-2147483646), aW)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if an != 0 {
		goto aj
	}
	bK = h
	bL = aW
	bM = 312
	goto A
af:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		h = e
		goto p
	}
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	am = aR
	T = e
	goto ah
aj:
	aZ = 0
	U = 313
	a0 = Fn1010(m, h, e)
	a = m.M
	if !(aZ <= a0) {
		C = h
		D = an
		E = U
		F = aZ
		goto d
	}
	j = 0
	c = h
	a1 = a0
	d = an
ak:
	if a1 == 0 {
		goto E
	}
	a2 = m.Env.PyObject_Size(m, d)
	a = m.M
	if a2 == -1 {
		y = c
		z = d
		A = U
		B = j
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, a2)
	a = m.M
	if i == 0 {
		y = c
		z = d
		A = U
		B = j
		goto c
	}
	cp = m.G5
	if i != cp {
		goto al
	}
	cq = m.G5
	if c != cq {
		goto F
	}
	n = 1
a:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto G
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	if n == 0 {
		goto E
	}
	l = Fn1012(m, e, c)
	a = m.M
	if l != 0 {
		goto am
	}
	C = c
	D = d
	E = 314
	F = j
	goto d
E:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + 1
an:
	K = c
	L = d
	N = d
	O = j
	goto V
ao:
	C = bA
	D = aw
	E = bB
	F = f
	goto d
r:
	n = base.B2i32(au == 0)
	goto a
ap:
	cy = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = cy - cz
	goto r
H:
	bc = 0
	if bc <= at {
		n = at
		goto a
	}
	x = i
	o = c
	p = bc
	q = d
	r = 0
	s = 313
	t = j
	goto j
F:
	cw = m.Env.PyObject_RichCompare(m, i, c, int32(2))
	a = m.M
	cx = Fn988(m, cw)
	a = m.M
	at = cx
	goto H
al:
	if i == c {
		n = 1
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = m.G24
	if a3 != cr {
		goto aq
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V != ao {
		goto ar
	}
	I = int32(uint32(V) >> 3)
as:
	if I == 0 {
		n = 1
		goto a
	}
	if I == 1 {
		goto ap
	}
	a9 = I << 2
	ba = 8
	ap = I
	aq = i + a9 + ba
	ar = c + a9 + ba
at:
	cs = *(*int32)(unsafe.Add(a, uint32(aq)))
	ct = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = cs - ct
	if uint32(ap) < 2 {
		au = as
		goto r
	}
	bb = -4
	if as == 0 {
		ap = ap + -1
		aq = aq + bb
		ar = ar + bb
		goto at
	}
	au = as
	goto r
aq:
	cu = m.G23
	if a3 != cu {
		goto F
	}
	cv = Fn1011(m, i, c)
	a = m.M
	at = cv
	goto H
ar:
	a4 = 3
	a5 = V & a4
	if a5 != ao&a4 {
		n = 0
		goto a
	}
	a6 = 0
	a7 = 3
	a8 = int32(uint32(V) >> (uint(a7) % 32))
	if base.B2i32(a8-int32(uint32(ao)>>(uint(a7)%32)) != a6)&base.B2i32(a5 != 1) != 0 {
		n = a6
		goto a
	}
	I = a8
	goto as
am:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
au:
	bg = Fn1010(m, l, c)
	a = m.M
	if !(0 <= bg) {
		x = l
		o = c
		p = c
		q = d
		r = 0
		s = 314
		t = j
		goto j
	}
	if bg == 0 {
		goto av
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bh + 1
aw:
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	W = l
	av = cA
ax:
	if 1073741823 < av {
		f = W
		goto s
	}
	bk = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		f = W
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = W
s:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	if J == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if j == 0 {
		goto u
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto u
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bp + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	w = m.Env.PyObject_VectorcallMethod(m, cC, b+56, int32(-2147483646), int32(0))
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if w != 0 {
		goto az
	}
	C = c
	D = d
	E = 315
	F = f
	goto d
av:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		f = c
		goto s
	}
	bj = bi + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	W = c
	av = bj
	goto ax
az:
	aw = Fn997(m, d, w, 1)
	a = m.M
	if aw == 0 {
		bs = 0
		x = w
		o = c
		p = bs
		q = d
		r = bs
		s = 315
		t = f
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto L
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	X = Fn997(m, c, f, 1)
	a = m.M
	if X != 0 {
		goto aA
	}
	bA = c
	bB = 316
aB:
	goto ao
aA:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto M
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bz = Fn1010(m, X, e)
	a = m.M
	if 0 <= bz {
		j = f
		c = X
		a1 = bz
		d = aw
		goto ak
	}
	bA = X
	bB = U
	goto aB
}
func Fn1071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, b, ai, bY, G, aj, W, ak, X, al, bZ, b0, Y, am, Z, an int32
	var H, b1, b2, b3, b4, b5, ao, aa, ab, ap, b6, aq, ar, ac, k, l int32
	var b7, b8, b9, ca, as, cb, at, au, c, cc, av, cd, ce, d, aw, cf int32
	var cg, ch, ci, ax, ay, az, aA, I, aB, cj, ad, ck, t, aC, aD, cl int32
	var cm, cn, aE, g, aF, co, ae, cp, u, aG, aH, cq, cr, cs, aI, e int32
	var ct, cu, af, ag, aJ, aK, aL, aM, aN, v, n, aO, cv, cw, o, aP int32
	var aQ, aR, aS, aT, aU, w, aV, aW, aX, aY, cx, cy, J, aZ, a0, a1 int32
	var a2, a3, a4, a5, cz, ah, cA, x, a6, a7, cB, cC, cD, a8, h, a9 int32
	var i, cE, ba, cF, cG, cH, cI, p, bb, bc, bd, q, be, bf, bg, bh int32
	var bi, cJ, cK, y, bj, bk, cL, cM, K, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, z, j, A, B, r int32
	var bD, bE, bF, bG, L, N, O, bH, bI, C, D, P, Q, bJ, bK, bL int32
	var bM, f, bN, s, R, bO, bP, S, bQ, bR, E, T, cN, cO, cP, U int32
	var bS, bT, V, bU, bV, bW, F int32
	var cQ int64
	_, _, _ = b3, cH, cP
	bX = m.G0
	b = bX - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ai = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	cQ = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	if l3 == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto n
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto o
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 8809
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H + 21106
	b1 = m.G13
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, H+104387, b+16)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bV
	if bV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	bW = m.G1
	Fn886(m, bW+8793, 853, bW+2447)
	a = m.M
	F = 0
f:
	m.G0 = b + 96
	return F
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bS {
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bT
	if bT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T + 8809
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T + 21106
	cN = m.G13
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, T+104387, b+48)
	a = m.M
	goto d
S:
	E = k + 2
	goto b
T:
	E = k + 3
	goto b
g:
	cb = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[35])))
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if av == 0 {
		goto U
	}
	cd = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	d = cd
V:
	aw = 854
	if d == 0 {
		f = aw
		goto a
	}
	cf = m.G12
	if d == cf {
		goto p
	}
	cg = m.G11
	if d == cg {
		goto p
	}
	ch = m.G5
	if d != ch {
		goto W
	}
p:
	ci = m.G12
	ay = base.B2i32(d == ci)
X:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay == 0 {
		goto Y
	}
	if 1073741823 < I {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
Z:
	aB = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[31])))
	ad = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[36])))
	ck = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cj, ad, ck)
	a = m.M
	if t == 0 {
		goto aa
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		g = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aC + 1
	g = t
r:
	aF = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[31])))
	ae = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[37])))
	cp = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, co, ae, cp)
	a = m.M
	if u == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		e = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aG + 1
	e = u
s:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cu = m.G22
	if ct == cu {
		goto ac
	}
	aN = b + 84
	v = e
	n = 0
	aO = -2147483646
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cw
	o = Fn895(m, v, aN, aO)
	a = m.M
	if n == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	aT = 855
	if o == 0 {
		by = aT
		goto u
	}
	aU = 0
	w = Fn997(m, g, o, aU)
	a = m.M
	if w != 0 {
		goto ae
	}
	z = o
	j = g
	A = aU
	B = aT
	r = c
j:
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bD {
		goto v
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bE
	if bE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if j == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto k
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	if bG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if z == 0 {
		C = A
		D = B
		goto l
	}
	L = z
	N = A
	O = B
af:
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		C = N
		D = O
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		C = N
		D = O
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	C = N
	D = O
l:
	if C == 0 {
		f = D
		goto a
	}
	P = C
	Q = D
ag:
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		f = Q
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bK
	if bK != 0 {
		f = Q
		goto a
	}
	bL = P
	bM = Q
ah:
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	f = bM
a:
	bN = m.G1
	Fn886(m, bN+8793, f, bN+2447)
	a = m.M
	s = 0
w:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		F = s
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bQ {
		F = s
		goto f
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bR
	if bR != 0 {
		F = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	F = s
	goto f
x:
	ao = (2 - l2) & 3
	if ao == 0 {
		ac = l2
		goto ai
	}
	aa = l2
	ab = b + 72 + l2<<2
	ap = ao
aj:
	b6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b6 == 0 {
		E = aa
		goto b
	}
	aq = aa + 1
	ar = ap + -1
	if ar != 0 {
		aa = aq
		ab = ab + 4
		ap = ar
		goto aj
	}
	ac = aq
ai:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = ac
	l = b + 72 + ac<<2
ak:
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if b7 == 0 {
		E = k
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if b8 != 0 {
		goto al
	}
	E = k + 1
	goto b
P:
	b4 = m.G1
	b5 = Fn978(m, l3, aj, b+80, b+72, l2, G, b4+8809)
	a = m.M
	if b5 < 0 {
		goto d
	}
	goto x
n:
	if l2 != 2 {
		goto R
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < am {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = am + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < an {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = an + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	goto g
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < al {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = al + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	bZ = m.G1
	b0 = Fn978(m, l3, aj, b+80, b+72, l2, G, bZ+8809)
	a = m.M
	if b0 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto x
Q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ak {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ak + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto o
al:
	b9 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if b9 == 0 {
		goto S
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if ca == 0 {
		goto T
	}
	as = k + 4
	if as != 2 {
		k = as
		l = l + 16
		goto ak
	}
	goto g
U:
	ce = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	d = ce
	goto V
y:
	z = bA
	j = bB
	A = 0
	B = bC
	r = c
	goto j
z:
	bz = 0
	bA = bz
	bB = bz
	bC = 855
	goto y
u:
	bA = 0
	bB = g
	bC = by
	goto y
A:
	by = 855
	goto u
B:
	P = c
	Q = 857
	goto ag
aq:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		f = aw
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	bx = 854
	if bw != 0 {
		f = bx
		goto a
	}
	bL = d
	bM = bx
	goto ah
W:
	ax = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ax < 0 {
		goto aq
	}
	ay = ax
	goto X
c:
	bs = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
		s = bs
		goto w
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt + 1
	s = bu
	goto w
C:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	goto c
Y:
	if 1073741823 < I {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
ar:
	a5 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[31])))
	ah = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[39])))
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cz, ah, cA)
	a = m.M
	if x == 0 {
		goto as
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		h = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a6 + 1
	h = x
D:
	a9 = 857
	i = m.Env.PyObject_Repr(m, au)
	a = m.M
	if i != 0 {
		goto at
	}
	be = 0
au:
	z = 0
	j = be
	A = c
	B = a9
	r = h
	goto j
aa:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto av
	}
	cl = m.G17
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, aD, cm)
	a = m.M
	if cn == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aE = Fn899(m, ad)
	a = m.M
	if aE == 0 {
		goto z
	}
	g = aE
	goto r
ab:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto aw
	}
	cq = m.G17
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, aH, cr)
	a = m.M
	if cs == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aI = Fn899(m, ae)
	a = m.M
	if aI == 0 {
		goto A
	}
	e = aI
	goto s
ac:
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aJ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aJ + 1
ax:
	aK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aK {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aK + 1
ay:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto E
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	aN = b + 80
	v = af
	n = ag
	aO = 3
	goto ad
ae:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto F
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		goto G
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	J = m.Env.PyObject_VectorcallMethod(m, cy, b+80, int32(-2147483646), int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto H
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto I
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if J == 0 {
		f = 855
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a3 {
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a4
	if a4 == 0 {
		br = J
		goto C
	}
	goto c
as:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto az
	}
	cB = m.G17
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, a7, cC)
	a = m.M
	if cD == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	a8 = Fn899(m, ah)
	a = m.M
	if a8 == 0 {
		goto B
	}
	h = a8
	goto D
aA:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[41])))
	y = m.Env.PyNumber_Add(m, q, cK)
	a = m.M
	if y != 0 {
		goto aB
	}
	L = q
	N = c
	O = 857
	goto af
at:
	cE = m.G5
	if i != cE {
		goto aC
	}
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ba + 53409
	cF = m.G4
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, ba+104551, b)
	a = m.M
	cI = m.G5
	bb = cI
aD:
	z = bb
	j = 0
	A = c
	B = a9
	r = h
	goto j
aE:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto L
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	q = m.Env.PyNumber_Add(m, h, p)
	a = m.M
	if q != 0 {
		goto aA
	}
	be = p
	goto au
aC:
	p = m.Env.PyUnicode_AsASCIIString(m, i)
	a = m.M
	if p != 0 {
		goto aE
	}
	bb = i
	goto aD
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bj {
		goto M
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	if bk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	K = m.Env.PyObject_VectorcallMethod(m, cM, b+80, int32(-2147483646), int32(0))
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto O
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if K == 0 {
		f = 857
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		goto c
	}
	br = K
	goto C
}
func Fn1073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, b, aj, bS, C, ak, Q, al, R, am, bT, bU, S, an, T, ao int32
	var D, bV, bW, bX, bY, bZ, ap, U, V, aq, b0, ar, as, W, q, r int32
	var b1, b2, b3, b4, at, b5, au, e, c, b6, av, b7, b8, h, aw, b9 int32
	var ca, ax, E, ay, cb, cc, cd, ce, az, aA, cf, cg, F, aB, aC, aD int32
	var aE, aF, ch, ci, G, aG, aH, aI, aJ, aK, aL, aM, aN, aO, H, cj int32
	var aP, ck, j, aQ, cl, cm, I, aR, aS, aT, aU, aV, aW, aX, cn, X int32
	var co, u, aY, aZ, cp, cq, cr, a0, f, cs, a1, ct, a2, cu, cv, g int32
	var a3, a4, a5, cw, a6, cx, cy, Y, cz, cA, a7, cB, a8, cC, cD, cE int32
	var cF, J, i, cG, Z, a9, cH, cI, ba, cJ, k, bb, cK, cL, K, bc int32
	var bd, be, bf, bg, bh, bi, bj, aa, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, v, ab, ac, ad, bv, bw, ae, af, ag, ah, bx, w, x int32
	var y, z, by, bz, l, n, o, bA, bB, bC, bD, bE, bF, d, bG, ai int32
	var bH, s, t, bI, bJ, p, L, bK, bL, A, N, cM, cN, cO, O, bM int32
	var bN, P, bO, bP, bQ, B int32
	var cP int64
	_, _ = bX, cO
	bR = m.G0
	b = bR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	cP = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	if l3 == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto o
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto p
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 17867
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 21106
	bV = m.G13
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, D+104387, b)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto i
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bP
	if bP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	bQ = m.G1
	Fn886(m, bQ+17851, 874, bQ+2447)
	a = m.M
	B = 0
f:
	m.G0 = b + 80
	return B
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bN
	if bN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 17867
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 21106
	cM = m.G13
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, N+104387, b+32)
	a = m.M
	goto d
P:
	A = q + 2
	goto b
Q:
	A = q + 3
	goto b
g:
	b5 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[42])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if av == 0 {
		goto R
	}
	b7 = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	h = b7
S:
	aw = 875
	if h == 0 {
		d = aw
		goto a
	}
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[43])))
	ax = Fn1003(m, h, ca)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if ax < 0 {
		goto T
	}
	if 1073741823 < E {
		goto q
	}
	ay = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if ax == 0 {
		goto U
	}
	cb = m.G12
	if e == cb {
		goto r
	}
	cc = m.G11
	if e == cc {
		goto r
	}
	cd = m.G5
	if e != cd {
		goto V
	}
r:
	ce = m.G12
	aO = base.B2i32(e == ce)
W:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if aO != 0 {
		goto X
	}
	if 1073741823 < H {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
Y:
	cj = m.G39
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	aP = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ck
	j = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[45])))
	if j == 0 {
		goto Z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ + 1
aa:
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[46])))
	I = m.Env.PyObject_VectorcallMethod(m, cm, b+64, int32(-2147483645), j)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto s
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto t
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if I != 0 {
		goto ab
	}
	d = 877
a:
	bG = m.G1
	Fn886(m, bG+17851, d, bG+2447)
	a = m.M
	ai = 0
	bH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bH == ai {
		p = ai
		goto j
	}
	s = ai
	t = bH
k:
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bI {
		p = s
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bJ
	if bJ != 0 {
		p = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = s
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		B = p
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bK {
		B = p
		goto f
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bL
	if bL != 0 {
		B = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = p
	goto f
u:
	ap = (2 - l2) & 3
	if ap == 0 {
		W = l2
		goto ac
	}
	U = l2
	V = b + 56 + l2<<2
	aq = ap
ad:
	b0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if b0 == 0 {
		A = U
		goto b
	}
	ar = U + 1
	as = aq + -1
	if as != 0 {
		U = ar
		V = V + 4
		aq = as
		goto ad
	}
	W = ar
ac:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = W
	r = b + 56 + W<<2
ae:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b1 == 0 {
		A = q
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b2 != 0 {
		goto af
	}
	A = q + 1
	goto b
M:
	bY = m.G1
	bZ = Fn978(m, l3, ak, b+64, b+56, l2, C, bY+17867)
	a = m.M
	if bZ < 0 {
		goto d
	}
	goto u
o:
	if l2 != 2 {
		goto O
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto g
p:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	bT = m.G1
	bU = Fn978(m, l3, ak, b+64, b+56, l2, C, bT+17867)
	a = m.M
	if bU < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
N:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto p
af:
	b3 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b3 == 0 {
		goto P
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b4 == 0 {
		goto Q
	}
	at = q + 4
	if at != 2 {
		q = at
		r = r + 16
		goto ae
	}
	goto g
R:
	b8 = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	h = b8
	goto S
v:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	d = bF
	goto a
h:
	if n == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if l == 0 {
		d = o
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		d = o
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		d = o
		goto a
	}
	bE = l
	bF = o
	goto v
m:
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		l = w
		n = y
		o = z
		goto h
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		l = w
		n = y
		o = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	l = w
	n = y
	o = z
	goto h
w:
	bx = 0
	w = bx
	x = c
	y = bx
	z = 879
	goto m
x:
	if af == 0 {
		l = ae
		n = ag
		o = ah
		goto h
	}
	w = ae
	x = af
	y = ag
	z = ah
	goto m
n:
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	ae = 0
	af = ab
	ag = ac
	ah = ad
	goto x
Z:
	bu = 0
	v = c
	ab = bu
	ac = bu
	ad = 877
	goto n
z:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	s = bt
	t = c
	goto k
T:
	if 1073741823 < E {
		d = aw
		goto a
	}
	aM = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	aN = 875
	if aM == 0 {
		bE = h
		bF = aN
		goto v
	}
	d = aN
	goto a
U:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, cg, b+64, int32(-2147483646), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if F != 0 {
		goto al
	}
	d = 882
	goto a
V:
	az = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= az {
		aO = az
		goto W
	}
	d = 876
	goto a
al:
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	G = m.Env.PyObject_VectorcallMethod(m, ci, b+64, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto C
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if G == 0 {
		d = 883
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aI {
		goto D
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ
	if aJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL < 1073741824 {
		bs = aL
		goto z
	}
	s = aK
	t = c
	goto k
c:
	bq = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741824 <= br {
		s = bq
		t = c
		goto k
	}
	bs = br
	goto z
E:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto c
X:
	if 1073741823 < H {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
an:
	aX = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[31])))
	X = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[49])))
	co = *(*int32)(unsafe.Add(a, uint32(X)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cn, X, co)
	a = m.M
	if u == 0 {
		goto ao
	}
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		f = u
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aY + 1
	f = u
F:
	cs = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[50])))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if a2 == 0 {
		goto ap
	}
	cu = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, f, a1)
	a = m.M
	g = cu
aq:
	if g != 0 {
		goto ar
	}
	v = f
	ab = c
	ac = 0
	ad = 879
	goto n
ab:
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aW
	if aW == 0 {
		bp = I
		goto E
	}
	goto c
ao:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto as
	}
	cp = m.G17
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_GivenExceptionMatches(m, aZ, cq)
	a = m.M
	if cr == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	a0 = Fn899(m, X)
	a = m.M
	if a0 == 0 {
		goto w
	}
	f = a0
	goto F
ap:
	cv = m.Env.PyObject_GetAttr(m, f, a1)
	a = m.M
	g = cv
	goto aq
ar:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto G
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	a5 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cw
	a6 = b + 68
	cx = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[52])))
	cy = m.G25
	Y = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cx != Y {
		goto at
	}
	a7 = 24
au:
	cB = m.G25
	a8 = *(*int32)(unsafe.Add(a, uint32(cB+a7)))
	if a8 == 0 {
		goto H
	}
	cC = m.G25
	cD = m.T0[a8].(func(*base.Module, int32, int32, int32, int32) int32)(m, cC, a6, -2147483646, 0)
	a = m.M
	J = cD
av:
	if J != 0 {
		goto aw
	}
	w = 0
	x = c
	y = g
	z = 880
	goto m
H:
	cE = m.G25
	cF = m.Env.PyObject_VectorcallDict(m, cE, a6, int32(-2147483646), int32(0))
	a = m.M
	J = cF
	goto av
at:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+85)))
	if cz&8 == 0 {
		goto H
	}
	cA = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	a7 = cA
	goto au
aw:
	i = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if i == 0 {
		v = J
		ab = c
		ac = g
		ad = 880
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = J
	cG = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[51])))
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a9 {
		ba = Z
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a9 + 1
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[51])))
	ba = cI
ax:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cJ = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[45])))
	if k == 0 {
		bk = i
		bl = c
		bm = g
		goto ay
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bb + 1
az:
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[46])))
	K = m.Env.PyObject_VectorcallMethod(m, cL, b+64, int32(-2147483645), k)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto I
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto K
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto L
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	if K != 0 {
		goto aA
	}
	aa = 0
	bk = aa
	bl = aa
	bm = aa
ay:
	ae = bk
	af = bl
	ag = bm
	ah = 879
	goto x
aA:
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bo
	if bo != 0 {
		goto c
	}
	bp = K
	goto E
}
func Fn1132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bO, b, bP, R, S, ag, bQ, bR, n, H, bS, bT, bU, I, ah int32
	var c, ai, bV, T, bW, r, aj, J, bX, bY, bZ, ak, al, am, b0, b1 int32
	var b2, an, f, ao, ap, b3, b4, aq, s, ar, as, b5, b6, U, V, at int32
	var au, av, aw, ax, t, q, ay, b7, b8, d, az, aA, aB, aC, aD, aE int32
	var aF, b9, ca, aG, cb, W, aH, aI, X, cc, cd, ce, cf, aJ, aK, aL int32
	var cg, ch, ci, aM, Y, aN, Z, aO, u, aP, aQ, e, aR, aS, aT, cj int32
	var aU, v, ck, cl, aV, aW, aX, aY, aZ, a0, cm, a1, cn, co, cp, a2 int32
	var K, w, a3, a4, a5, a6, a7, h, a8, cq, cr, a9, x, cs, ct, i int32
	var cu, cv, aa, ab, ba, bb, bc, bd, y, ac, be, bf, cw, cx, z, bg int32
	var bh, A, ad, bi, bj, bk, cy, cz, bl, B, bm, bn, bo, cA, cB, g int32
	var bp, bq, cC, cD, br, L, bs, cE, cF, cG, cH, bt, N, bu, bv, bw int32
	var bx, by, bz, bA, bB, C, O, ae, P, bC, bD, bE, bF, j, k, bG int32
	var D, E, F, bH, bI, o, p, bJ, bK, l, Q, bL, bM, bN, G int32
	var cI int64
	_, _, _, _, _ = bU, bZ, cf, ci, cp
	af = 0
	bO = m.G0
	b = bO - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	bP = m.G1
	cI = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cI
	if l3 == af {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J + 43247
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J + 104795
	bX = m.G13
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, J+104387, b+48)
	a = m.M
b:
	bN = m.G1
	Fn886(m, bN+43229, 1474, bN+2447)
	a = m.M
	G = 0
f:
	m.G0 = b + 128
	return G
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		G = l
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bL {
		G = l
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bM
	if bM != 0 {
		G = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = l
	goto f
g:
	if p == 0 {
		l = o
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bJ {
		l = o
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	if bK != 0 {
		l = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = o
	goto c
i:
	bH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bH {
		o = E
		p = F
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bI
	if bI != 0 {
		o = E
		p = F
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	o = E
	p = F
	goto g
a:
	bG = m.G1
	Fn886(m, bG+43229, j, bG+2447)
	a = m.M
	D = h
	E = a8
	F = k
	goto i
j:
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bC {
		goto r
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	if bD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	bE = m.G1
	Fn886(m, bE+43229, ae, bE+2447)
	a = m.M
	bF = 0
	if O != 0 {
		D = O
		E = bF
		F = P
		goto i
	}
	o = bF
	p = P
	goto g
d:
	a8 = 0
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[24])))
	a9 = Fn1003(m, h, cr)
	a = m.M
	if a8 <= a9 {
		goto O
	}
	j = 1477
	k = 0
	goto a
s:
	l = 0
	goto c
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		goto u
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a4
	if a4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	if w == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	a7 = m.G1
	Fn886(m, a7+43229, 1476, a7+2447)
	a = m.M
	goto s
e:
	a2 = m.G1
	Fn886(m, a2+43229, 1476, a2+2447)
	a = m.M
	goto s
l:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
P:
	ap = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aq = 0
	s = m.Env.PyObject_VectorcallMethod(m, b4, b+112, int32(-2147483646), aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if s == 0 {
		K = f
		w = aq
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b6 = m.G22
	if b5 == b6 {
		goto Q
	}
	ax = b + 116
	t = f
	q = 0
	ay = -2147483646
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b8
	d = Fn895(m, t, ax, ay)
	a = m.M
	if q == 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if d == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b9 = m.G32
	if aF == b9 {
		goto S
	}
	ca = m.G37
	if aF != ca {
		goto T
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aG != 1 {
		X = aG
		goto y
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(cb)))
	aH = *(*int32)(unsafe.Add(a, uint32(W)))
	if aH <= 1073741823 {
		Z = W
		aO = aH
		goto z
	}
	u = W
A:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		h = u
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ == 0 {
		aX = d
		aY = u
		goto B
	}
	h = u
	goto d
U:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto V
	}
	b0 = m.G17
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, am, b1)
	a = m.M
	if b2 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	an = Fn899(m, T)
	a = m.M
	if an == 0 {
		goto e
	}
	f = an
	goto l
W:
	if n == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
n:
	ai = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[31])))
	T = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[54])))
	bW = *(*int32)(unsafe.Add(a, uint32(T)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bV, T, bW)
	a = m.M
	if r == 0 {
		goto U
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		f = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aj + 1
	f = r
	goto l
p:
	if l2 != 1 {
		goto N
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	c = I
	goto n
q:
	bQ = m.G1
	bR = Fn978(m, l3, l1+l2<<2, b+112, b+108, l2, R, bQ+43247)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bR < 0 {
		goto W
	}
	if l2 != 0 {
		c = n
		goto n
	}
	if n != 0 {
		c = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 43247
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 104795
	bS = m.G13
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, H+104387, b+80)
	a = m.M
	goto b
M:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ag {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ag + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	goto q
Q:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
Z:
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = au + 1
aa:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto C
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	ax = b + 112
	t = U
	q = V
	ay = 3
	goto R
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	cm = Fn1027(m)
	a = m.M
	if cm != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 21106
	cn = m.G26
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, a1+41674, b+32)
	a = m.M
	goto e
B:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	h = aY
	goto d
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cj)+112))
	v = m.T0[aU].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if v == 0 {
		goto ab
	}
	ck = m.T0[aU].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cl = Fn1032(m, ck, 1)
	a = m.M
	if cl < 0 {
		K = v
		w = e
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		h = v
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		h = v
		goto d
	}
	aX = e
	aY = v
	goto B
F:
	aR = 0
	C = d
	O = aR
	ae = 1476
	P = aR
	goto j
T:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e != 0 {
		goto ac
	}
	goto F
z:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aO + 1
	u = Z
	goto A
ad:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741824 <= aN {
		u = Y
		goto A
	}
	Z = Y
	aO = aN
	goto z
y:
	if X < 2 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	cc = m.G1
	cd = m.G26
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, cc+104471, b)
	a = m.M
	goto F
S:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aI == 1 {
		goto ad
	}
	X = aI
	goto y
ae:
	aJ = 0
	if X < aJ {
		aM = aJ
		goto af
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + 21106
	cg = m.G26
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, aL+41674, b+16)
	a = m.M
	aM = aK
af:
	C = d
	O = aM
	ae = 1476
	P = 0
	goto j
O:
	if a9 == 0 {
		goto ag
	}
	x = 1478
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[27])))
	i = Fn883(m, ct)
	a = m.M
	if i != 0 {
		goto ah
	}
	j = x
	k = 0
	goto a
ag:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bl = 0
	B = m.Env.PyObject_VectorcallMethod(m, cz, b+112, int32(-2147483646), bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if B != 0 {
		goto aj
	}
	j = 1479
	k = bl
	goto a
ah:
	cu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cv = m.G22
	if cu == cv {
		goto ak
	}
	y = i
	ac = 0
	be = b + 116
	bf = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cx
	z = Fn895(m, y, be, bf)
	a = m.M
	Fn871(m, ac)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	A = 0
	if z == A {
		j = x
		k = A
		goto a
	}
	ad = 0
	Fn934(m, z, ad, ad, ad)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		j = x
		k = A
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		j = x
		k = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = x
	k = A
	goto a
ak:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ba {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ba + 1
am:
	bb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bb {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bb + 1
an:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto I
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	y = aa
	ac = ab
	be = b + 112
	bf = 2
	goto al
aj:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bo + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	g = m.Env.PyObject_VectorcallMethod(m, cB, b+112, int32(-2147483646), int32(0))
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if g == 0 {
		j = 1480
		k = B
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = m.G37
	if cC != cD {
		goto ap
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if br <= L {
		goto K
	}
	if L <= br>>1 {
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bs + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L + 1
	cE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cE+L<<2))) = g
h:
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	by = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < bz {
		bB = by
		goto ar
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz + 1
	bB = bA
ar:
	D = h
	E = bB
	F = B
	goto i
o:
	C = g
	O = h
	ae = 1480
	P = B
	goto j
ap:
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bt = 0
	N = m.Env.PyObject_VectorcallMethod(m, cH, b+112, int32(-2147483646), bt)
	a = m.M
	if N == bt {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto h
K:
	cF = m.Env.PyList_Append(m, c, g)
	a = m.M
	if 0 <= cF {
		goto h
	}
	goto o
	goto o
}
func Fn2764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, ay, bK, F, az, aa, aA, ab, aB, bL, bM, ac, aC, ad, aD int32
	var G, bN, bO, bP, bQ, bR, aE, ae, af, aF, bS, aG, aH, ag, s, t int32
	var bT, bU, bV, bW, aI, H, I, aJ, bX, bY, bZ, c, aK, b0, j, ah int32
	var b1, b2, b3, aL, aM, v, ai, b4, b5, e, k, aN, b6, b7, b8, aj int32
	var b9, aO, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, w, aP int32
	var f, l, ak, cm, aQ, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, x, cz, J, g, cA, aR, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, K, al, am, an, aS, aT, cM, aU, cN, aV, cO, cP, d, ao int32
	var L, cQ, y, cR, cS, ap, cT, cU, cV, h, aW, aX, aY, cW, cX, cY int32
	var cZ, c0, aq, aZ, a0, a1, c1, z, a2, a3, a4, c2, c3, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, i, N, c4, c5, c6, c7, bd, O, c8, c9, da int32
	var be, ar, as, at, bf, A, bg, bh, bi, bj, bk, bl, db, dc, au, av int32
	var bm, bn, bo, bp, aw, bq, br, B, C, bs, bt, bu, bv, u, bw, bx int32
	var n, o, P, Q, R, S, T, U, V, by, ax, bz, p, q, bA, bB int32
	var r, W, bC, bD, D, X, dd, de, df, Y, bE, bF, Z, bG, bH, bI int32
	var E int32
	var dg int64
	_, _, _, _ = bP, bZ, b8, df
	bJ = m.G0
	b = bJ - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	ay = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	dg = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dg
	if l3 == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto q
	}
	az = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto r
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 35292
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 21106
	bN = m.G13
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, G+104387, b+32)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z == 0 {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bG {
		goto l
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bH
	if bH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	bI = m.G1
	Fn2460(m, bI+35230, 650, bI+2690)
	a = m.M
	E = 0
f:
	m.G0 = b + 144
	return E
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Y == 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X + 35292
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X + 21106
	dd = m.G13
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, X+104387, b+64)
	a = m.M
	goto d
J:
	D = s + 2
	goto b
K:
	D = s + 3
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I != 0 {
		goto L
	}
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 35138
	bX = m.G14
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, aJ+50000, b)
	a = m.M
	n = 0
	o = 651
a:
	P = 0
	Q = n
	R = P
	S = P
	T = P
	U = o
	V = P
m:
	Fn2410(m, R)
	a = m.M
	Fn2410(m, V)
	a = m.M
	Fn2410(m, Q)
	a = m.M
	Fn2410(m, T)
	a = m.M
	Fn2410(m, S)
	a = m.M
	by = m.G1
	Fn2460(m, by+35230, U, by+2690)
	a = m.M
	ax = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bz == ax {
		r = ax
		goto n
	}
	p = ax
	q = bz
h:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		r = p
		goto n
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		r = p
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = p
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W == 0 {
		E = r
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bC {
		E = r
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bD
	if bD != 0 {
		E = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	E = r
	goto f
s:
	aE = (2 - l2) & 3
	if aE == 0 {
		ag = l2
		goto M
	}
	ae = l2
	af = b + 96 + l2<<2
	aF = aE
N:
	bS = *(*int32)(unsafe.Add(a, uint32(af)))
	if bS == 0 {
		D = ae
		goto b
	}
	aG = ae + 1
	aH = aF + -1
	if aH != 0 {
		ae = aG
		af = af + 4
		aF = aH
		goto N
	}
	ag = aG
M:
	if uint32(l2+1) < 3 {
		goto g
	}
	s = ag
	t = b + 96 + ag<<2
O:
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	if bT == 0 {
		D = s
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bU != 0 {
		goto P
	}
	D = s + 1
	goto b
G:
	bQ = m.G1
	bR = Fn2662(m, l3, az, b+112, b+96, l2, F, bQ+35292)
	a = m.M
	if bR < 0 {
		goto d
	}
	goto s
q:
	if l2 != 2 {
		goto I
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aD + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	goto g
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	bL = m.G1
	bM = Fn2662(m, l3, az, b+112, b+96, l2, F, bL+35292)
	a = m.M
	if bM < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
H:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	goto r
P:
	bV = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if bV == 0 {
		goto J
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if bW == 0 {
		goto K
	}
	aI = s + 4
	if aI != 2 {
		s = aI
		t = t + 16
		goto O
	}
	goto g
L:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aK {
		j = I
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aK + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	j = b0
U:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b1 = m.Env.PyObject_IsInstance(m, c, j)
	a = m.M
	if b1 != 0 {
		goto V
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+84))
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if b3&268435456 != 0 {
		goto i
	}
	v = 652
	ai = 0
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[63])))
	e = Fn2441(m, b5)
	a = m.M
	if e != 0 {
		goto W
	}
	aW = 0
	aX = ai
	aY = v
X:
	a8 = aW
	a9 = aX
	ba = 0
	bb = aY
Y:
	bc = 0
	Q = a8
	R = a9
	S = bc
	T = ba
	U = bb
	V = bc
	goto m
o:
	N = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	bd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	O = 7
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	da = *(*int32)(unsafe.Add(a, uint32(i)+8))
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ar = 25
	as = 31
	at = 2
	bf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	A = Fn2671(m, b+112, O, c8+c9+da+81, be<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(be)>>(uint(at)%32))&O|(bd<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(bd)>>(uint(at)%32))&O)|(bf<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(bf)>>(uint(at)%32))&O))
	a = m.M
	if A != 0 {
		goto Z
	}
	Q = f
	R = ai
	S = i
	T = g
	U = 653
	V = e
	goto m
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto u
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if z == 0 {
		goto aa
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a4 {
		p = c
		q = c
		goto h
	}
	a7 = a4
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
	p = c
	q = c
	goto h
ac:
	c1 = m.Env.PyUnicode_Equal(m, d, y)
	a = m.M
	z = base.B2i32(c1 != 0)
	goto c
ad:
	cW = m.G12
	if h == cW {
		goto v
	}
	cX = m.G11
	if h == cX {
		goto v
	}
	cY = m.G5
	if h != cY {
		goto ae
	}
v:
	cZ = m.G12
	aq = base.B2i32(h == cZ)
af:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto w
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	a1 = 0
	if a1 <= aq {
		z = aq
		goto c
	}
	a8 = 0
	a9 = d
	ba = a1
	bb = ao
	goto Y
i:
	cM = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[68])))
	cN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aV == 0 {
		goto ag
	}
	cO = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ah, aU)
	a = m.M
	d = cO
ah:
	ao = 655
	L = 0
	if d == L {
		n = L
		o = ao
		goto a
	}
	cQ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[69])))
	cR = m.G5
	if y != cR {
		goto ai
	}
	cS = m.G5
	if d != cS {
		goto j
	}
	z = 1
	goto c
V:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto i
W:
	k = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if k != 0 {
		goto aj
	}
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN + 35138
	b6 = m.G14
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, aN+50000, b+16)
	a = m.M
ak:
	aP = 0
	al = aP
	am = aP
	an = 653
x:
	Q = al
	R = ai
	S = 0
	T = am
	U = an
	V = e
	goto m
y:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cm = m.G25
	if ak != cm {
		goto al
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aQ <= 1073741823 {
		goto am
	}
	J = l
	g = l
an:
	cA = m.G25
	if J != cA {
		goto ao
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		i = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
	i = c
	goto o
aj:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b9 = m.G25
	if aj != b9 {
		goto ap
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		f = k
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aO + 1
	ca = *(*int32)(unsafe.Add(a, uint32(H)+12))
	w = ca
p:
	if w != 0 {
		f = w
		goto y
	}
	goto ak
ap:
	cb = m.G24
	if aj == cb {
		cc = m.G24
		cd = *(*int32)(unsafe.Add(a, uint32(cc)+44))
		ce = m.T0[cd].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		w = ce
		goto p
	}
	cf = m.G23
	if aj == cf {
		cg = m.G23
		ch = *(*int32)(unsafe.Add(a, uint32(cg)+44))
		ci = m.T0[ch].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		w = ci
		goto p
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[70])))
	cl = m.Env.PyObject_Format(m, k, ck)
	a = m.M
	w = cl
	goto p
k:
	if x != 0 {
		goto aq
	}
	al = f
	am = 0
	an = 653
	goto x
al:
	co = m.G24
	if ak != co {
		goto ar
	}
	cp = m.G24
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+44))
	cr = m.T0[cq].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	x = cr
	goto k
am:
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ + 1
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = cn
	goto k
ar:
	cs = m.G23
	if ak == cs {
		ct = m.G23
		cu = *(*int32)(unsafe.Add(a, uint32(ct)+44))
		cv = m.T0[cu].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		x = cv
		goto k
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[70])))
	cy = m.Env.PyObject_Format(m, l, cx)
	a = m.M
	x = cy
	goto k
aq:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = cz
	g = x
	goto an
ao:
	cB = m.G24
	if J != cB {
		goto as
	}
	cC = m.G24
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+44))
	cE = m.T0[cD].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = cE
z:
	if K != 0 {
		i = K
		goto o
	}
	al = f
	am = g
	an = 653
	goto x
as:
	cF = m.G23
	if J == cF {
		cG = m.G23
		cH = *(*int32)(unsafe.Add(a, uint32(cG)+44))
		cI = m.T0[cH].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		K = cI
		goto z
	}
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[70])))
	cL = m.Env.PyObject_Format(m, c, cK)
	a = m.M
	K = cL
	goto z
ag:
	cP = m.Env.PyObject_GetAttr(m, ah, aU)
	a = m.M
	d = cP
	goto ah
j:
	h = m.Env.PyObject_RichCompare(m, d, y, int32(2))
	a = m.M
	if h != 0 {
		goto ad
	}
	aW = L
	aX = d
	aY = ao
	goto X
ai:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cT = m.G23
	if ap == cT {
		goto j
	}
	cU = m.G24
	if ap != cU {
		goto at
	}
	if d != y {
		goto j
	}
	z = 1
	goto c
at:
	cV = m.G25
	if ap != cV {
		goto j
	}
	if d != y {
		goto ac
	}
	z = 1
	goto c
ae:
	c0 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aq = c0
	goto af
aa:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = m.G25
	if c2 != c3 {
		goto au
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a5 {
		p = c
		q = c
		goto h
	}
	a7 = a5
	goto ab
au:
	a6 = m.Env.PyObject_Str(m, c)
	a = m.M
	if a6 != 0 {
		p = a6
		q = c
		goto h
	}
	n = L
	o = 657
	goto a
Z:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	db = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dc = m.G22
	if db == dc {
		goto av
	}
	aw = 0
	bq = b + 108
	br = -2147483647
	B = e
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	C = Fn2447(m, B, bq, br)
	a = m.M
	Fn2410(m, aw)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto D
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	if C != 0 {
		goto ax
	}
	n = 0
	o = v
	goto a
av:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bm + 1
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bn {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bn + 1
az:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	aw = av
	bq = b + 104
	br = 2
	B = au
	goto aw
ax:
	u = 0
	Fn2495(m, C, u, u, u)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bw {
		n = u
		o = v
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bx
	if bx != 0 {
		n = u
		o = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	n = u
	o = v
	goto a
}
func Fn2775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, ay, bK, F, az, aa, aA, ab, aB, bL, bM, ac, aC, ad, aD int32
	var G, bN, bO, bP, bQ, bR, aE, ae, af, aF, bS, aG, aH, ag, s, t int32
	var bT, bU, bV, bW, aI, H, I, aJ, bX, bY, bZ, c, aK, b0, j, ah int32
	var b1, b2, b3, aL, aM, v, ai, b4, b5, e, k, aN, b6, b7, b8, aj int32
	var b9, aO, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, w, aP int32
	var f, l, ak, cm, aQ, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, x, cz, J, g, cA, aR, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, K, al, am, an, aS, aT, cM, aU, cN, aV, cO, cP, d, ao int32
	var L, cQ, y, cR, cS, ap, cT, cU, cV, h, aW, aX, aY, cW, cX, cY int32
	var cZ, c0, aq, aZ, a0, a1, c1, z, a2, a3, a4, c2, c3, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, i, N, c4, c5, c6, c7, bd, O, c8, c9, da int32
	var be, ar, as, at, bf, A, bg, bh, bi, bj, bk, bl, db, dc, au, av int32
	var bm, bn, bo, bp, aw, bq, br, B, C, bs, bt, bu, bv, u, bw, bx int32
	var n, o, P, Q, R, S, T, U, V, by, ax, bz, p, q, bA, bB int32
	var r, W, bC, bD, D, X, dd, de, df, Y, bE, bF, Z, bG, bH, bI int32
	var E int32
	var dg int64
	_, _, _, _ = bP, bZ, b8, df
	bJ = m.G0
	b = bJ - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	ay = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	dg = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dg
	if l3 == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto q
	}
	az = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto r
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 42158
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 21106
	bN = m.G13
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, G+104387, b+32)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z == 0 {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bG {
		goto l
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bH
	if bH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	bI = m.G1
	Fn2460(m, bI+42094, 700, bI+2690)
	a = m.M
	E = 0
f:
	m.G0 = b + 144
	return E
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Y == 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X + 42158
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X + 21106
	dd = m.G13
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, X+104387, b+64)
	a = m.M
	goto d
J:
	D = s + 2
	goto b
K:
	D = s + 3
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if I != 0 {
		goto L
	}
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 35138
	bX = m.G14
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, aJ+50000, b)
	a = m.M
	n = 0
	o = 701
a:
	P = 0
	Q = n
	R = P
	S = P
	T = P
	U = o
	V = P
m:
	Fn2410(m, R)
	a = m.M
	Fn2410(m, V)
	a = m.M
	Fn2410(m, Q)
	a = m.M
	Fn2410(m, T)
	a = m.M
	Fn2410(m, S)
	a = m.M
	by = m.G1
	Fn2460(m, by+42094, U, by+2690)
	a = m.M
	ax = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bz == ax {
		r = ax
		goto n
	}
	p = ax
	q = bz
h:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		r = p
		goto n
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		r = p
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = p
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W == 0 {
		E = r
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bC {
		E = r
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bD
	if bD != 0 {
		E = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	E = r
	goto f
s:
	aE = (2 - l2) & 3
	if aE == 0 {
		ag = l2
		goto M
	}
	ae = l2
	af = b + 96 + l2<<2
	aF = aE
N:
	bS = *(*int32)(unsafe.Add(a, uint32(af)))
	if bS == 0 {
		D = ae
		goto b
	}
	aG = ae + 1
	aH = aF + -1
	if aH != 0 {
		ae = aG
		af = af + 4
		aF = aH
		goto N
	}
	ag = aG
M:
	if uint32(l2+1) < 3 {
		goto g
	}
	s = ag
	t = b + 96 + ag<<2
O:
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	if bT == 0 {
		D = s
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bU != 0 {
		goto P
	}
	D = s + 1
	goto b
G:
	bQ = m.G1
	bR = Fn2662(m, l3, az, b+112, b+96, l2, F, bQ+42158)
	a = m.M
	if bR < 0 {
		goto d
	}
	goto s
q:
	if l2 != 2 {
		goto I
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aD + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	goto g
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	bL = m.G1
	bM = Fn2662(m, l3, az, b+112, b+96, l2, F, bL+42158)
	a = m.M
	if bM < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
H:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	goto r
P:
	bV = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if bV == 0 {
		goto J
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if bW == 0 {
		goto K
	}
	aI = s + 4
	if aI != 2 {
		s = aI
		t = t + 16
		goto O
	}
	goto g
L:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aK {
		j = I
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aK + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	j = b0
U:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b1 = m.Env.PyObject_IsInstance(m, c, j)
	a = m.M
	if b1 != 0 {
		goto V
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+84))
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if b3&268435456 != 0 {
		goto i
	}
	v = 702
	ai = 0
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[63])))
	e = Fn2441(m, b5)
	a = m.M
	if e != 0 {
		goto W
	}
	aW = 0
	aX = ai
	aY = v
X:
	a8 = aW
	a9 = aX
	ba = 0
	bb = aY
Y:
	bc = 0
	Q = a8
	R = a9
	S = bc
	T = ba
	U = bb
	V = bc
	goto m
o:
	N = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	bd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	O = 7
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	da = *(*int32)(unsafe.Add(a, uint32(i)+8))
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ar = 25
	as = 31
	at = 2
	bf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	A = Fn2671(m, b+112, O, c8+c9+da+81, be<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(be)>>(uint(at)%32))&O|(bd<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(bd)>>(uint(at)%32))&O)|(bf<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(bf)>>(uint(at)%32))&O))
	a = m.M
	if A != 0 {
		goto Z
	}
	Q = f
	R = ai
	S = i
	T = g
	U = 703
	V = e
	goto m
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto u
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if z == 0 {
		goto aa
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a4 {
		p = c
		q = c
		goto h
	}
	a7 = a4
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
	p = c
	q = c
	goto h
ac:
	c1 = m.Env.PyUnicode_Equal(m, d, y)
	a = m.M
	z = base.B2i32(c1 != 0)
	goto c
ad:
	cW = m.G12
	if h == cW {
		goto v
	}
	cX = m.G11
	if h == cX {
		goto v
	}
	cY = m.G5
	if h != cY {
		goto ae
	}
v:
	cZ = m.G12
	aq = base.B2i32(h == cZ)
af:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto w
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	a1 = 0
	if a1 <= aq {
		z = aq
		goto c
	}
	a8 = 0
	a9 = d
	ba = a1
	bb = ao
	goto Y
i:
	cM = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[68])))
	cN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aV == 0 {
		goto ag
	}
	cO = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ah, aU)
	a = m.M
	d = cO
ah:
	ao = 705
	L = 0
	if d == L {
		n = L
		o = ao
		goto a
	}
	cQ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[69])))
	cR = m.G5
	if y != cR {
		goto ai
	}
	cS = m.G5
	if d != cS {
		goto j
	}
	z = 1
	goto c
V:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto i
W:
	k = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if k != 0 {
		goto aj
	}
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN + 35138
	b6 = m.G14
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, aN+50000, b+16)
	a = m.M
ak:
	aP = 0
	al = aP
	am = aP
	an = 703
x:
	Q = al
	R = ai
	S = 0
	T = am
	U = an
	V = e
	goto m
y:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cm = m.G25
	if ak != cm {
		goto al
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aQ <= 1073741823 {
		goto am
	}
	J = l
	g = l
an:
	cA = m.G25
	if J != cA {
		goto ao
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		i = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
	i = c
	goto o
aj:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b9 = m.G25
	if aj != b9 {
		goto ap
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		f = k
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aO + 1
	ca = *(*int32)(unsafe.Add(a, uint32(H)+16))
	w = ca
p:
	if w != 0 {
		f = w
		goto y
	}
	goto ak
ap:
	cb = m.G24
	if aj == cb {
		cc = m.G24
		cd = *(*int32)(unsafe.Add(a, uint32(cc)+44))
		ce = m.T0[cd].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		w = ce
		goto p
	}
	cf = m.G23
	if aj == cf {
		cg = m.G23
		ch = *(*int32)(unsafe.Add(a, uint32(cg)+44))
		ci = m.T0[ch].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		w = ci
		goto p
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[70])))
	cl = m.Env.PyObject_Format(m, k, ck)
	a = m.M
	w = cl
	goto p
k:
	if x != 0 {
		goto aq
	}
	al = f
	am = 0
	an = 703
	goto x
al:
	co = m.G24
	if ak != co {
		goto ar
	}
	cp = m.G24
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+44))
	cr = m.T0[cq].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	x = cr
	goto k
am:
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ + 1
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = cn
	goto k
ar:
	cs = m.G23
	if ak == cs {
		ct = m.G23
		cu = *(*int32)(unsafe.Add(a, uint32(ct)+44))
		cv = m.T0[cu].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		x = cv
		goto k
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[70])))
	cy = m.Env.PyObject_Format(m, l, cx)
	a = m.M
	x = cy
	goto k
aq:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = cz
	g = x
	goto an
ao:
	cB = m.G24
	if J != cB {
		goto as
	}
	cC = m.G24
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+44))
	cE = m.T0[cD].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = cE
z:
	if K != 0 {
		i = K
		goto o
	}
	al = f
	am = g
	an = 703
	goto x
as:
	cF = m.G23
	if J == cF {
		cG = m.G23
		cH = *(*int32)(unsafe.Add(a, uint32(cG)+44))
		cI = m.T0[cH].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		K = cI
		goto z
	}
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[70])))
	cL = m.Env.PyObject_Format(m, c, cK)
	a = m.M
	K = cL
	goto z
ag:
	cP = m.Env.PyObject_GetAttr(m, ah, aU)
	a = m.M
	d = cP
	goto ah
j:
	h = m.Env.PyObject_RichCompare(m, d, y, int32(2))
	a = m.M
	if h != 0 {
		goto ad
	}
	aW = L
	aX = d
	aY = ao
	goto X
ai:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cT = m.G23
	if ap == cT {
		goto j
	}
	cU = m.G24
	if ap != cU {
		goto at
	}
	if d != y {
		goto j
	}
	z = 1
	goto c
at:
	cV = m.G25
	if ap != cV {
		goto j
	}
	if d != y {
		goto ac
	}
	z = 1
	goto c
ae:
	c0 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aq = c0
	goto af
aa:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = m.G25
	if c2 != c3 {
		goto au
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a5 {
		p = c
		q = c
		goto h
	}
	a7 = a5
	goto ab
au:
	a6 = m.Env.PyObject_Str(m, c)
	a = m.M
	if a6 != 0 {
		p = a6
		q = c
		goto h
	}
	n = L
	o = 707
	goto a
Z:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	db = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dc = m.G22
	if db == dc {
		goto av
	}
	aw = 0
	bq = b + 108
	br = -2147483647
	B = e
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	C = Fn2447(m, B, bq, br)
	a = m.M
	Fn2410(m, aw)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto D
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	if C != 0 {
		goto ax
	}
	n = 0
	o = v
	goto a
av:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bm + 1
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bn {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bn + 1
az:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	aw = av
	bq = b + 104
	br = 2
	B = au
	goto aw
ax:
	u = 0
	Fn2495(m, C, u, u, u)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bw {
		n = u
		o = v
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bx
	if bx != 0 {
		n = u
		o = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	n = u
	o = v
	goto a
}
func Fn4387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, b, as, bY, G, at, X, au, Y, av, bZ, b0, Z, aw, aa, ax int32
	var H, b1, b2, b3, b4, b5, ay, ab, ac, az, b6, aA, aB, ad, o, p int32
	var b7, b8, b9, ca, aC, aD, c, ae, aE, y, cb, af, i, cc, aF, ag int32
	var aG, ah, aH, cd, ai, q, r, aI, aj, e, ce, cf, cg, ch, aJ, aK int32
	var aL, aM, aN, j, ci, cj, d, g, ck, cl, h, cm, cn, ak, al, aO int32
	var aP, aQ, aR, z, aS, am, aT, s, aU, aV, aW, co, cp, cq, aX, aY int32
	var cr, cs, I, an, aZ, a0, a1, a2, a3, ao, a4, A, ct, cu, t, a5 int32
	var a6, a7, a8, a9, J, ba, bb, bc, bd, be, K, bf, bg, bh, bi, bj int32
	var bk, bl, bm, u, v, w, bn, bo, bp, bq, br, bs, ap, bt, bu, L int32
	var cv, cw, cx, bv, aq, cy, bw, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, N, k, B, cK, cL, C, bx, by, bz, cM, cN, D, bA, bB int32
	var x, bC, bD, l, f, O, bE, bF, P, bG, bH, Q, bI, bJ, bK, bL int32
	var bM, ar, bN, R, S, bO, bP, n, T, bQ, bR, E, U, cO, cP, cQ int32
	var V, bS, bT, W, bU, bV, bW, F int32
	var cR int64
	_, _ = b3, cQ
	bX = m.G0
	b = bX - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	as = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	cR = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cR
	if l3 == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto q
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto r
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 31408
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 21106
	b1 = m.G13
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, H+104387, b)
	a = m.M
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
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
	bW = m.G1
	Fn4242(m, bW+31377, 303, bW+919)
	a = m.M
	F = 0
f:
	m.G0 = b + 96
	return F
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if V == 0 {
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bS {
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bT
	if bT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 31408
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 21106
	cO = m.G13
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, U+104387, b+32)
	a = m.M
	goto d
K:
	E = o + 2
	goto b
L:
	E = o + 3
	goto b
g:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	aE = b + 76
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(y)+92))
	af = cb
M:
	i = *(*int32)(unsafe.Add(a, uint32(af)))
	if i == 0 {
		goto N
	}
	cc = m.G5
	if i != cc {
		goto O
	}
N:
	aF = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aF != 0 {
		af = aF
		goto M
	}
	ag = 0
	ai = ag
	q = ag
	r = ag
P:
	aI = 305
	aj = 0
	e = m.Env.PyNumber_Remainder(m, c, aD)
	a = m.M
	if e == aj {
		bl = aI
		goto s
	}
	ce = m.G12
	if e == ce {
		goto t
	}
	cf = m.G11
	if e == cf {
		goto t
	}
	cg = m.G5
	if e != cg {
		goto Q
	}
t:
	ch = m.G12
	aL = base.B2i32(e == ch)
R:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto u
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if aL == 0 {
		goto S
	}
	j = 306
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[75])))
	d = Fn4238(m, cj)
	a = m.M
	if d == 0 {
		bl = j
		goto s
	}
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto T
	}
	u = j
	v = d
	w = 0
c:
	bn = 0
	bo = u
	bp = v
	bq = w
U:
	br = bn
	bs = 0
	ap = bo
	bt = bp
	bu = bq
V:
	Fn4225(m, br)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	Fn4225(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	Fn4225(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	Fn4225(m, bs)
	a = m.M
	cv = m.G13
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = Fn4342(m, y, cw)
	a = m.M
	if cx == L {
		l = ap
		f = aj
		goto a
	}
	bv = m.G1
	Fn4242(m, bv+31377, ap, bv+919)
	a = m.M
	Fn4340(m, y, b+92, b+88, b+84)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = m.G25
	if aq != cy {
		goto W
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		k = c
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
	k = c
v:
	B = 309
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[76])))
	C = m.Env.PyUnicode_Concat(m, cL, k)
	a = m.M
	if C != 0 {
		goto X
	}
	l = B
	f = k
a:
	Fn4344(m, y, q, ai, r)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if O == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	bM = m.G1
	Fn4242(m, bM+31377, l, bM+919)
	a = m.M
	ar = 0
	bN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bN == ar {
		n = ar
		goto m
	}
	R = bN
	S = ar
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bO {
		n = S
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bP
	if bP != 0 {
		n = S
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	n = S
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		F = n
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bQ {
		F = n
		goto f
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bR
	if bR != 0 {
		F = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	F = n
	goto f
w:
	ay = (2 - l2) & 3
	if ay == 0 {
		ad = l2
		goto Z
	}
	ab = l2
	ac = b + 64 + l2<<2
	az = ay
aa:
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b6 == 0 {
		E = ab
		goto b
	}
	aA = ab + 1
	aB = az + -1
	if aB != 0 {
		ab = aA
		ac = ac + 4
		az = aB
		goto aa
	}
	ad = aA
Z:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = ad
	p = b + 64 + ad<<2
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b7 == 0 {
		E = o
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if b8 != 0 {
		goto ac
	}
	E = o + 1
	goto b
H:
	b4 = m.G1
	b5 = Fn4333(m, l3, at, b+72, b+64, l2, G, b4+31408)
	a = m.M
	if b5 < 0 {
		goto d
	}
	goto w
q:
	if l2 != 2 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	goto g
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	bZ = m.G1
	b0 = Fn4333(m, l3, at, b+72, b+64, l2, G, bZ+31408)
	a = m.M
	if b0 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto w
I:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	goto r
ac:
	b9 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if b9 == 0 {
		goto K
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if ca == 0 {
		goto L
	}
	aC = o + 4
	if aC != 2 {
		o = aC
		p = p + 16
		goto ab
	}
	goto g
O:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
ah:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aH + 1
ai:
	cd = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	ai = i
	q = ah
	r = cd
	goto P
s:
	bm = 0
	u = bl
	v = bm
	w = bm
	goto c
Q:
	aJ = 0
	aK = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aJ <= aK {
		aL = aK
		goto R
	}
	bn = e
	bo = aI
	bp = 0
	bq = aJ
	goto U
S:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
aj:
	be = *(*int32)(unsafe.Add(a, uint32(y)+92))
	K = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ai
	if K == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	R = c
	S = c
	goto Y
T:
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[77])))
	h = Fn4238(m, cl)
	a = m.M
	if h == 0 {
		u = j
		v = d
		w = g
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cn = m.G22
	if cm == cn {
		goto ak
	}
	z = h
	aS = aE
	am = 0
	aT = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	s = Fn4239(m, z, aS, aT)
	a = m.M
	Fn4225(m, am)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	if s == 0 {
		u = j
		v = d
		w = g
		goto c
	}
	aW = 0
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[78])))
	cq = m.Env.PyDict_SetItem(m, g, cp, s)
	a = m.M
	if cq < aW {
		br = aW
		bs = s
		ap = j
		bt = d
		bu = g
		goto V
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cs = m.G22
	if cr == cs {
		goto am
	}
	a3 = -2147483646
	ao = 0
	a4 = aE
	A = d
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	t = Fn4239(m, A, a4, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	Fn4225(m, ao)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto z
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto A
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if t != 0 {
		goto ao
	}
	u = j
	v = 0
	w = a7
	goto c
ak:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aO + 1
ap:
	aP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aP + 1
aq:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	z = ak
	aS = b + 72
	am = al
	aT = 2
	goto al
am:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aZ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aZ + 1
ar:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a0 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	a3 = 3
	ao = an
	a4 = b + 72
	A = I
	goto an
ao:
	J = 0
	Fn4275(m, t, J, J, J)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	u = j
	v = bc
	w = J
	goto c
W:
	cz = m.G24
	if aq != cz {
		goto at
	}
	cA = m.G24
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+44))
	cC = m.T0[cB].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	N = cC
E:
	if N == 0 {
		l = 309
		f = aj
		goto a
	}
	k = N
	goto v
at:
	cD = m.G23
	if aq == cD {
		cE = m.G23
		cF = *(*int32)(unsafe.Add(a, uint32(cE)+44))
		cG = m.T0[cF].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		N = cG
		goto E
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[79])))
	cJ = m.Env.PyObject_Format(m, c, cI)
	a = m.M
	N = cJ
	goto E
X:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto F
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	cM = m.G13
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	D = Fn4239(m, cN, b+76, -2147483647)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bA {
		goto G
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bB
	if bB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if D == 0 {
		l = B
		f = bz
		goto a
	}
	x = 0
	Fn4275(m, D, x, x, x)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bC {
		l = B
		f = x
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bD
	if bD != 0 {
		l = B
		f = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	l = B
	f = x
	goto a
}
func Fn4412(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, cZ, b, a2, c0, aq, c1, K, a3, a4, c2, c3, c4, ar, as, a5 int32
	var L, a6, a7, a8, a9, ba, bb, bc, h, c5, at, t, c6, bd, au, be int32
	var av, bf, c7, aw, i, j, bg, bh, c8, ax, c9, N, bi, bj, da, db int32
	var dc, ay, o, dd, de, Z, aa, bk, bl, bm, bn, O, bo, z, bp, A int32
	var bq, br, bs, bt, bu, ab, bv, bw, bx, by, bz, bA, ac, bB, bC, ad int32
	var bD, bE, k, az, bF, B, bG, C, bH, c, g, bI, df, aA, dg, P int32
	var bJ, bK, dh, di, dj, bL, d, dk, dl, dm, dn, bM, do, bN, aB, bO int32
	var aC, aD, bP, bQ, aE, bR, dp, Q, bS, aF, aG, bT, dq, bU, aH, D int32
	var dr, ds, dt, ae, aI, bV, aJ, bW, du, bX, aK, bY, dv, bZ, R, aL int32
	var dw, aM, dx, e, dy, dz, dA, dB, b0, dC, b1, aN, b2, aO, aP, b3 int32
	var b4, aQ, b5, dD, S, b6, aR, aS, b7, dE, b8, aT, E, dF, dG, dH int32
	var af, aU, b9, aV, ca, dI, cb, aW, cc, dJ, cd, T, aX, dK, aY, dL int32
	var dM, dN, dO, dP, dQ, ce, cf, ag, cg, ch, dR, dS, ah, ci, cj, ck int32
	var cl, cm, cn, ai, co, dT, aZ, dU, U, cp, cq, dV, dW, dX, cr, f int32
	var F, u, cs, dY, dZ, d0, d1, d2, V, W, ct, cu, a0, cv, cw, v int32
	var p, aj, ak, cx, d3, d4, X, cy, cz, cA, cB, cC, cD, Y, a1, cE int32
	var cF, w, x, G, H, I, cG, al, cH, cI, cJ, cK, cL, cM, q, r int32
	var s, am, cN, cO, l, J, n, an, cP, cQ, ao, cR, cS, cT, cU, cV int32
	var cW, cX, cY, y int32
	_ = dS
	ap = 0
	cZ = m.G0
	b = cZ - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	a2 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[80])))
	aq = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[81])))
	c1 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, c0, aq, c1)
	a = m.M
	if K == ap {
		goto Y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a3 + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	L = K
aa:
	a6 = m.Env.PyObject_IsInstance(m, l1, L)
	a = m.M
	if a6 != -1 {
		goto ab
	}
	a7 = 0
	q = a7
	r = 501
	s = a7
m:
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if am == 0 {
		l = q
		J = r
		n = s
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cN {
		l = q
		J = r
		n = s
		goto d
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cO
	if cO != 0 {
		l = q
		J = r
		n = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	l = q
	J = r
	n = s
d:
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if an == 0 {
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cP {
		goto n
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cQ
	if cQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ao == 0 {
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cR {
		goto o
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cS
	if cS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	if l == 0 {
		goto p
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cT {
		goto p
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cU
	if cU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if n == 0 {
		goto q
	}
	cV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cV {
		goto q
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cW
	if cW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	cX = m.G1
	cY = 0
	Fn4242(m, cX+cY, J, cX+919)
	a = m.M
	y = cY
a:
	m.G0 = b + 32
	return y
Y:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto E
	}
	c2 = m.G17
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, a4, c3)
	a = m.M
	if c4 != 0 {
		goto ac
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	l = ar
	J = 501
	n = ar
	goto d
E:
	as = Fn4249(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	if as != 0 {
		L = as
		goto aa
	}
	a5 = 0
	l = a5
	J = 501
	n = a5
	goto d
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ab:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ba
	if a6 == ba {
		goto ad
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bb {
		y = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bb + 1
	y = l1
	goto a
ad:
	bc = 4
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	at = c5
ae:
	t = *(*int32)(unsafe.Add(a, uint32(at)))
	if t == 0 {
		goto af
	}
	c6 = m.G5
	if t != c6 {
		goto ag
	}
af:
	bd = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bd != 0 {
		at = bd
		goto ae
	}
	au = 0
	aw = au
	i = au
	j = au
ah:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[80])))
	ax = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[81])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, c8, ax, c9)
	a = m.M
	if N == bg {
		goto ai
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bi + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	o = N
ak:
	dd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	de = m.G22
	if dd == de {
		goto al
	}
	O = o
	bo = -2147483647
	z = 0
	bp = b + bc
am:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = Fn4239(m, O, bp, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	if z == 0 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bq {
		goto r
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = br
	if br != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bs {
		goto G
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bt
	if bt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	if A == 0 {
		goto an
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aw
	if ab == 0 {
		goto s
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bv {
		goto s
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bw
	if bw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	if i == 0 {
		goto t
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto t
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if j != 0 {
		goto ao
	}
	y = A
	goto a
ag:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = be + 1
ap:
	av = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bf + 1
aq:
	c7 = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	aw = t
	i = av
	j = c7
	goto ah
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ad == 0 {
		goto u
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bD {
		goto u
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bE
	if bE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	k = *(*int32)(unsafe.Add(a, uint32(h)+88))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k != 0 {
		goto ar
	}
	bF = 0
	c = bF
	g = bF
v:
	bI = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[80])))
	aA = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[82])))
	dg = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, df, aA, dg)
	a = m.M
	if P == 0 {
		goto as
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		d = P
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bJ + 1
	d = P
H:
	if c == d {
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+84))
	if -1 < dl {
		goto w
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if dm&64 == 0 {
		goto w
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dn)+84))
	if -1 < bM {
		goto I
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if do&64 == 0 {
		goto I
	}
	bN = 1
	if c == d {
		Q = bN
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aB == 0 {
		goto at
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if 1 <= bO {
		goto au
	}
	bS = 0
av:
	aM = bS
J:
	if aM != 0 {
		goto e
	}
	dx = m.G26
	e = *(*int32)(unsafe.Add(a, uint32(dx)))
	if c == e {
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+84))
	if -1 < dz {
		goto x
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if dA&64 == 0 {
		goto x
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dB)+84))
	if -1 < b0 {
		goto K
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if dC&64 == 0 {
		goto K
	}
	b1 = 1
	if c == e {
		S = b1
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aN == 0 {
		goto aw
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if 1 <= b2 {
		goto ax
	}
	b6 = 0
ay:
	aY = b6
L:
	if aY != 0 {
		goto e
	}
	dL = m.G13
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = Fn4264(m, c, dM)
	a = m.M
	if dN != 0 {
		goto e
	}
	dO = m.G41
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = Fn4264(m, c, dP)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		goto M
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	Fn4265(m, h, c, k, g)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	if dQ != 0 {
		goto h
	}
	w = 504
	x = ag
c:
	G = 0
	H = w
	I = x
N:
	cG = *(*int32)(unsafe.Add(a, uint32(h)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aw
	if al == 0 {
		goto y
	}
	cH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cH {
		goto y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cI
	if cI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
y:
	if i == 0 {
		goto z
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cJ {
		goto z
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cK
	if cK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if j == 0 {
		q = G
		r = H
		s = I
		goto m
	}
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cL {
		q = G
		r = H
		s = I
		goto m
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	if cM != 0 {
		q = G
		r = H
		s = I
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = G
	r = H
	s = I
	goto m
ai:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto az
	}
	da = m.G17
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bj, db)
	a = m.M
	if dc == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	ay = Fn4249(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	if ay == 0 {
		goto b
	}
	o = ay
	goto ak
al:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bk {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bk + 1
aA:
	bl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bl {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bl + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto O
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	O = aa
	bo = 2
	z = Z
	bp = b
	goto am
an:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ac == 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bB {
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bC
	if bC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto b
ao:
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if !(bz <= 1073741823) {
		y = A
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA != 0 {
		y = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	y = A
	goto a
ar:
	B = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bG {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bG + 1
aC:
	C = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	if C == 0 {
		c = B
		g = 0
		goto v
	}
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bH {
		c = B
		g = C
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bH + 1
	c = B
	g = C
	goto v
P:
	w = 505
	x = 0
	goto c
as:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aD
	}
	dh = m.G17
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bK, di)
	a = m.M
	if dj == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bL = Fn4249(m, aA)
	a = m.M
	if bL == 0 {
		goto P
	}
	d = bL
	goto H
h:
	ai = m.G1
	co = 0
	Fn4242(m, ai+co, 504, ai+919)
	a = m.M
	Fn4340(m, h, b+24, b+20, b+28)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[80])))
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[83])))
	dU = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dT, aZ, dU)
	a = m.M
	if U == co {
		goto aE
	}
	cp = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cp {
		f = U
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cp + 1
	f = U
Q:
	F = 506
	u = m.Env.PyDict_New(m)
	a = m.M
	if u != 0 {
		goto aF
	}
	G = f
	H = F
	I = 0
	goto N
e:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto R
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if k == 0 {
		goto S
	}
	dR = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if dR == g {
		goto S
	}
	dS = m.Env.PyException_SetTraceback(m, k, g)
	a = m.M
S:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = k
	if ah == 0 {
		goto A
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ci {
		goto A
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cj
	if cj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
A:
	if c == 0 {
		goto B
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto B
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if g == 0 {
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cn
	if cn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto h
w:
	dw = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	aM = dw
	goto J
I:
	if bM&67108864 == 0 {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= aF {
		goto aG
	}
	aL = 0
T:
	aM = aL
	goto J
f:
	bS = Q
	goto av
at:
	aE = c
aH:
	if aE == 0 {
		goto aI
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aE)+128))
	if bR != d {
		aE = bR
		goto aH
	}
	Q = bN
	goto f
au:
	aC = aB + 16
	aD = bO + -1
aJ:
	bP = *(*int32)(unsafe.Add(a, uint32(aC)))
	bQ = base.B2i32(bP == d)
	if bP == d {
		Q = bQ
		goto f
	}
	if aD != 0 {
		aC = aC + 4
		aD = aD + -1
		goto aJ
	}
	Q = bQ
	goto f
aI:
	dp = m.G19
	Q = base.B2i32(d == dp)
	goto f
aG:
	aG = d + 16
	bT = aF
aK:
	dq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if c == dq {
		goto aL
	}
	bU = bT + -1
	if bU != 0 {
		aG = aG + 4
		bT = bU
		goto aK
	}
	aH = 0
aM:
	D = *(*int32)(unsafe.Add(a, uint32(d+16+aH<<2)))
	dr = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+84))
	if -1 < ds {
		goto i
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if dt&64 == 0 {
		goto i
	}
	ae = 1
	if c == D {
		R = ae
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aI == 0 {
		goto aN
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if bV < 1 {
		goto i
	}
	aJ = aI + 16
	bW = bV
aO:
	du = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if du == D {
		R = ae
		goto j
	}
	bX = bW + -1
	if bX == 0 {
		goto i
	}
	aJ = aJ + 4
	bW = bX
	goto aO
aL:
	aL = 1
	goto T
j:
	aL = R
	goto T
aP:
	R = 0
	goto j
i:
	bZ = aH + 1
	if bZ != aF {
		aH = bZ
		goto aM
	}
	goto aP
aN:
	aK = c
aQ:
	if aK == 0 {
		goto aR
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aK)+128))
	if bY != D {
		aK = bY
		goto aQ
	}
	R = ae
	goto j
aR:
	dv = m.G19
	if D == dv {
		R = ae
		goto j
	}
	goto i
x:
	dK = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	aY = dK
	goto L
K:
	if b0&67108864 == 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= aR {
		goto aS
	}
	aX = 0
U:
	aY = aX
	goto L
g:
	b6 = S
	goto ay
aw:
	aQ = c
aT:
	if aQ == 0 {
		goto aU
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aQ)+128))
	if b5 != e {
		aQ = b5
		goto aT
	}
	S = b1
	goto g
ax:
	aO = aN + 16
	aP = b2 + -1
aV:
	b3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	b4 = base.B2i32(b3 == e)
	if b3 == e {
		S = b4
		goto g
	}
	if aP != 0 {
		aO = aO + 4
		aP = aP + -1
		goto aV
	}
	S = b4
	goto g
aU:
	dD = m.G19
	S = base.B2i32(e == dD)
	goto g
aS:
	aS = e + 16
	b7 = aR
aW:
	dE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if c == dE {
		goto aX
	}
	b8 = b7 + -1
	if b8 != 0 {
		aS = aS + 4
		b7 = b8
		goto aW
	}
	aT = 0
aY:
	E = *(*int32)(unsafe.Add(a, uint32(e+16+aT<<2)))
	dF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+84))
	if -1 < dG {
		goto k
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if dH&64 == 0 {
		goto k
	}
	af = 1
	if c == E {
		T = af
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aU == 0 {
		goto aZ
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if b9 < 1 {
		goto k
	}
	aV = aU + 16
	ca = b9
a0:
	dI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if dI == E {
		T = af
		goto l
	}
	cb = ca + -1
	if cb == 0 {
		goto k
	}
	aV = aV + 4
	ca = cb
	goto a0
aX:
	aX = 1
	goto U
l:
	aX = T
	goto U
a1:
	T = 0
	goto l
k:
	cd = aT + 1
	if cd != aR {
		aT = cd
		goto aY
	}
	goto a1
aZ:
	aW = c
a2:
	if aW == 0 {
		goto a3
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aW)+128))
	if cc != E {
		aW = cc
		goto a2
	}
	T = af
	goto l
a3:
	dJ = m.G19
	if E == dJ {
		T = af
		goto l
	}
	goto k
V:
	w = 506
	x = 0
	goto c
aE:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto a4
	}
	dV = m.G17
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, cq, dW)
	a = m.M
	if dX == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	cr = Fn4249(m, aZ)
	a = m.M
	if cr == 0 {
		goto V
	}
	f = cr
	goto Q
aF:
	cs = 0
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[84])))
	d0 = m.Env.PyDict_SetItem(m, u, dZ, l1)
	a = m.M
	if d0 < cs {
		G = f
		H = F
		I = u
		goto N
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d2 = m.G22
	if d1 == d2 {
		goto a5
	}
	v = f
	p = cs
	aj = b | bc
	ak = -2147483645
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	cx = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d4
	X = Fn4239(m, v, aj, ak)
	a = m.M
	if p == 0 {
		goto D
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		goto D
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cz
	if cz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	cA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cA {
		goto W
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cB
	if cB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	cC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cC {
		goto X
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cD
	if cD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	Y = 0
	if X == Y {
		w = F
		x = Y
		goto c
	}
	a1 = 0
	Fn4275(m, X, a1, a1, a1)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cE {
		w = F
		x = Y
		goto c
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cF
	if cF != 0 {
		w = F
		x = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	w = F
	x = Y
	goto c
a5:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ct {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ct + 1
a6:
	cu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cu {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cu + 1
a7:
	a0 = 4
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cv {
		v = V
		p = W
		aj = b
		ak = a0
		goto C
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	if cw != 0 {
		v = V
		p = W
		aj = b
		ak = a0
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	v = V
	p = W
	aj = b
	ak = a0
	goto C
}
func Fn4809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, b, af, bN, G, ag, O, ah, P, ai, bO, bP, Q, aj, R, ak int32
	var H, bQ, bR, bS, bT, bU, al, S, T, am, bV, an, ao, U, q, r int32
	var bW, bX, bY, bZ, ap, c, aq, f, b0, ar, as, b1, V, b2, w, at int32
	var au, b3, b4, b5, av, b6, aw, b7, W, b8, x, ax, ay, b9, ca, cb int32
	var az, cc, X, cd, y, aA, aB, ce, cf, cg, aC, k, aD, aE, aF, ch int32
	var aG, ci, aH, cj, ck, j, cl, aI, cm, aJ, cn, co, aK, aL, aM, cp int32
	var aN, cq, aO, cr, cs, z, aP, ct, cu, s, cv, cw, A, aQ, aR, Y int32
	var aS, aT, aU, aV, h, cx, cy, Z, aa, aW, aX, aY, aZ, a0, B, t int32
	var a1, l, a2, a3, a4, a5, cz, a6, cA, a7, cB, cC, a8, a9, ba, i int32
	var cD, cE, ab, ac, bb, bc, bd, be, bf, C, u, bg, n, bh, bi, bj int32
	var bk, cF, bl, cG, bm, cH, cI, bn, o, p, bo, bp, bq, br, bs, bt int32
	var ad, ae, g, cJ, bu, cK, bv, cL, cM, bw, bx, by, bz, d, e, bA int32
	var v, D, bB, bC, I, bD, bE, J, bF, bG, E, K, cN, cO, cP, L int32
	var bH, bI, N, bJ, bK, bL, F int32
	var cQ int64
	_, _ = bS, cP
	bM = m.G0
	b = bM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	af = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	cQ = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
	if l3 == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto e
	}
	if G == 0 {
		goto n
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto o
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 21106
	bQ = m.G13
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, H+104387, b)
	a = m.M
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		goto i
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bK
	if bK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	bL = m.G1
	Fn4675(m, bL+74557, 83, bL+1805)
	a = m.M
	F = 0
g:
	m.G0 = b + 80
	return F
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 21106
	cN = m.G13
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, K+104387, b+32)
	a = m.M
	goto e
J:
	E = q + 2
	goto c
K:
	E = q + 3
	goto c
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
L:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	if ar&100663296 == 0 {
		goto M
	}
	as = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[89])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[90])))
	b2 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, b1, V, b2)
	a = m.M
	if w == 0 {
		goto N
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		i = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = at + 1
	i = w
p:
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cE = m.G22
	if cD == cE {
		goto O
	}
	bf = b + 60
	C = i
	u = 0
	bg = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	n = Fn4668(m, C, bf, bg)
	a = m.M
	if u == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		goto q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	if n != 0 {
		goto Q
	}
	d = c
	e = 87
a:
	bA = m.G1
	Fn4675(m, bA+74557, e, bA+1805)
	a = m.M
	v = 0
	D = d
r:
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		F = v
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		F = v
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bG
	if bG != 0 {
		F = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	F = v
	goto g
t:
	al = (2 - l2) & 3
	if al == 0 {
		U = l2
		goto R
	}
	S = l2
	T = b + 72 + l2<<2
	am = al
S:
	bV = *(*int32)(unsafe.Add(a, uint32(T)))
	if bV == 0 {
		E = S
		goto c
	}
	an = S + 1
	ao = am + -1
	if ao != 0 {
		S = an
		T = T + 4
		am = ao
		goto S
	}
	U = an
R:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = U
	r = b + 72 + U<<2
T:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if bW == 0 {
		E = q
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bX != 0 {
		goto U
	}
	E = q + 1
	goto c
G:
	bT = m.G1
	bU = Fn4803(m, l3, ag, b+56, b+72, l2, G, bT+77019)
	a = m.M
	if bU < 0 {
		goto e
	}
	goto t
n:
	if l2 != 2 {
		goto I
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto h
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	bO = m.G1
	bP = Fn4803(m, l3, ag, b+56, b+72, l2, G, bO+77019)
	a = m.M
	if bP < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto t
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto o
U:
	bY = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bY == 0 {
		goto J
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bZ == 0 {
		goto K
	}
	ap = q + 4
	if ap != 2 {
		q = ap
		r = r + 16
		goto T
	}
	goto h
b:
	cJ = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[91])))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cK)+76))
	if bv == 0 {
		goto Z
	}
	cL = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, f, bu, g)
	a = m.M
	bw = cL
aa:
	if 0 <= bw {
		goto ab
	}
	d = g
	e = 99
	goto a
l:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	g = ae
	goto b
u:
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	d = c
	e = bt
	goto a
ac:
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		g = c
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br == 0 {
		ad = n
		ae = c
		goto l
	}
	g = c
	goto b
d:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		d = c
		e = p
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	if bp == 0 {
		bs = o
		bt = p
		goto u
	}
	d = c
	e = p
	goto a
M:
	b6 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[89])))
	if ar&268435456 == 0 {
		goto ad
	}
	b7 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[92])))
	b8 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, aw, W, b8)
	a = m.M
	if x == 0 {
		goto ae
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		h = x
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
	h = x
v:
	cx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cy = m.G22
	if cx == cy {
		goto af
	}
	a0 = b + 60
	B = h
	t = 0
	a1 = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	l = Fn4668(m, B, a0, a1)
	a = m.M
	if t == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto w
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if l != 0 {
		goto ah
	}
	d = c
	e = 89
	goto a
N:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto x
	}
	b3 = m.G17
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, au, b4)
	a = m.M
	if b5 != 0 {
		goto ai
	}
	d = c
	e = 87
	goto a
x:
	av = Fn4680(m, V)
	a = m.M
	if av != 0 {
		i = av
		goto p
	}
	d = c
	e = 87
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
ad:
	cc = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[93])))
	cd = *(*int32)(unsafe.Add(a, uint32(X)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, aw, X, cd)
	a = m.M
	if y == 0 {
		goto aj
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		k = y
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aA + 1
	k = y
y:
	aD = m.Env.PyObject_IsInstance(m, c, k)
	a = m.M
	if aD != -1 {
		goto ak
	}
	o = k
	p = 90
	goto d
ae:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto z
	}
	b9 = m.G17
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, ay, ca)
	a = m.M
	if cb != 0 {
		goto al
	}
	d = c
	e = 89
	goto a
z:
	az = Fn4680(m, W)
	a = m.M
	if az != 0 {
		h = az
		goto v
	}
	d = c
	e = 89
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
aj:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto A
	}
	ce = m.G17
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aB, cf)
	a = m.M
	if cg != 0 {
		goto am
	}
	d = c
	e = 90
	goto a
A:
	aC = Fn4680(m, X)
	a = m.M
	if aC != 0 {
		k = aC
		goto y
	}
	d = c
	e = 90
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto B
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if aD == 0 {
		goto an
	}
	ch = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[94])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aH == 0 {
		goto ao
	}
	cj = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	j = cj
ap:
	if j != 0 {
		goto aq
	}
	d = c
	e = 91
	goto a
ar:
	aV = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		g = z
		goto b
	}
	ad = c
	ae = z
	goto l
an:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[95])))
	s = Fn4662(m, cu)
	a = m.M
	if s != 0 {
		goto as
	}
	d = c
	e = 94
	goto a
ao:
	ck = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	j = ck
	goto ap
aq:
	cl = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[94])))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cm)+76))
	if aJ == 0 {
		goto at
	}
	cn = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, f, aI, j)
	a = m.M
	aK = cn
au:
	if 0 <= aK {
		goto av
	}
	o = j
	p = 91
	goto d
at:
	co = m.Env.PyObject_SetAttr(m, f, aI, j)
	a = m.M
	aK = co
	goto au
av:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto C
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	cp = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[91])))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aO == 0 {
		goto aw
	}
	cr = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	z = cr
ax:
	if z != 0 {
		goto ay
	}
	d = c
	e = 92
	goto a
aw:
	cs = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	z = cs
	goto ax
ay:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP <= 1073741823 {
		goto ar
	}
	g = z
	goto b
as:
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[96])))
	A = Fn4714(m, s, cw)
	a = m.M
	if A == 0 {
		o = s
		p = 94
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto D
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	Y = 0
	Fn4713(m, A, Y, Y, Y)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if !(aS <= 1073741823) {
		d = c
		e = 94
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	aU = 94
	if aT != 0 {
		d = c
		e = aU
		goto a
	}
	bs = A
	bt = aU
	goto u
af:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aW {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aW + 1
az:
	aX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aX {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aX + 1
aA:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	a0 = b + 56
	B = Z
	t = aa
	a1 = 2
	goto ag
ah:
	cz = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[94])))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cA)+76))
	if a7 == 0 {
		goto aB
	}
	cB = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, f, a6, l)
	a = m.M
	a8 = cB
aC:
	if 0 <= a8 {
		goto aD
	}
	o = l
	p = 89
	goto d
aB:
	cC = m.Env.PyObject_SetAttr(m, f, a6, l)
	a = m.M
	a8 = cC
	goto aC
aD:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		g = c
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba == 0 {
		ad = l
		ae = c
		goto l
	}
	g = c
	goto b
O:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bb {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bb + 1
aE:
	bc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bc {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bc + 1
aF:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	bf = b + 56
	C = ab
	u = ac
	bg = 2
	goto P
Q:
	cF = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[94])))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cG)+76))
	if bm == 0 {
		goto aG
	}
	cH = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, f, bl, n)
	a = m.M
	bn = cH
aH:
	if 0 <= bn {
		goto ac
	}
	o = n
	p = 87
	goto d
aG:
	cI = m.Env.PyObject_SetAttr(m, f, bl, n)
	a = m.M
	bn = cI
	goto aH
Z:
	cM = m.Env.PyObject_SetAttr(m, f, bu, g)
	a = m.M
	bw = cM
	goto aa
ab:
	bx = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < by {
		v = bx
		D = g
		goto r
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = by + 1
	v = bz
	D = g
	goto r
}
func Fn5141(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, J, K, b2, L, N, c, O, P, b3, Q, R, d, S, T, b4 int32
	var U, V, e, W, X, b5, Y, Z, f, aa, ab, b6, ac, ad, g, ae int32
	var af, b7, ag, ah, h, ai, aj, b8, ak, al, i, am, an, b9, ao, ap int32
	var j, aq, ar, ca, as, at, k, au, av, cb, aw, ax, l, ay, az, cc int32
	var aA, aB, n, aC, aD, cd, aE, aF, o, aG, aH, ce, aI, aJ, p, aK int32
	var aL, cf, aM, aN, q, aO, aP, cg, aQ, aR, r, aS, aT, ch, aU, aV int32
	var s, aW, aX, ci, aY, aZ, t, a0, a1, cj, a2, a3, u, a4, a5, ck int32
	var a6, a7, v, a8, a9, cl, ba, bb, w, bc, bd, cm, be, bf, x, bg int32
	var bh, cn, bi, bj, y, bk, bl, co, bm, bn, z, bo, bp, cp, bq, br int32
	var A, bs, bt, cq, bu, bv, B, bw, bx, cr, by, bz, C, bA, bB, cs int32
	var bC, bD, D, bE, bF, ct, bG, bH, E, bI, bJ, cu, bK, bL, F, bM int32
	var bN, cv, bO, bP, G, bQ, bR, cw, bS, bT, H, bU, bV, cx, bW, bX int32
	var I, bY, bZ, cy, b0, b1 int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
	} else {
		b2 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b2))) = K + 1
	}
	if b == 0 {
	} else {
		L = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < L {
		} else {
			N = L + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = N
			if N != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
	} else {
		b3 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b3))) = P + 1
	}
	if c == 0 {
	} else {
		Q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < Q {
		} else {
			R = Q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = R
			if R != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
	} else {
		b4 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b4))) = T + 1
	}
	if d == 0 {
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < U {
		} else {
			V = U + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = V
			if V != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = W
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
	} else {
		b5 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b5))) = X + 1
	}
	if e == 0 {
	} else {
		Y = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < Y {
		} else {
			Z = Y + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = Z
			if Z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
	} else {
		b6 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b6))) = ab + 1
	}
	if f == 0 {
	} else {
		ac = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < ac {
		} else {
			ad = ac + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = ad
			if ad != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
	} else {
		b7 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b7))) = af + 1
	}
	if g == 0 {
	} else {
		ag = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < ag {
		} else {
			ah = ag + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = ah
			if ah != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
	} else {
		b8 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b8))) = aj + 1
	}
	if h == 0 {
	} else {
		ak = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < ak {
		} else {
			al = ak + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = al
			if al != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = am
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
	} else {
		b9 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b9))) = an + 1
	}
	if i == 0 {
	} else {
		ao = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < ao {
		} else {
			ap = ao + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = ap
			if ap != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
	} else {
		ca = m.G5
		*(*int32)(unsafe.Add(a, uint32(ca))) = ar + 1
	}
	if j == 0 {
	} else {
		as = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < as {
		} else {
			at = as + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = at
			if at != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = au
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
	} else {
		cb = m.G5
		*(*int32)(unsafe.Add(a, uint32(cb))) = av + 1
	}
	if k == 0 {
	} else {
		aw = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < aw {
		} else {
			ax = aw + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = ax
			if ax != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
	} else {
		cc = m.G5
		*(*int32)(unsafe.Add(a, uint32(cc))) = az + 1
	}
	if l == 0 {
	} else {
		aA = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < aA {
		} else {
			aB = aA + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = aB
			if aB != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
	} else {
		cd = m.G5
		*(*int32)(unsafe.Add(a, uint32(cd))) = aD + 1
	}
	if n == 0 {
	} else {
		aE = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < aE {
		} else {
			aF = aE + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = aF
			if aF != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
	} else {
		ce = m.G5
		*(*int32)(unsafe.Add(a, uint32(ce))) = aH + 1
	}
	if o == 0 {
	} else {
		aI = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < aI {
		} else {
			aJ = aI + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = aJ
			if aJ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
	} else {
		cf = m.G5
		*(*int32)(unsafe.Add(a, uint32(cf))) = aL + 1
	}
	if p == 0 {
	} else {
		aM = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < aM {
		} else {
			aN = aM + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aN
			if aN != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
	} else {
		cg = m.G5
		*(*int32)(unsafe.Add(a, uint32(cg))) = aP + 1
	}
	if q == 0 {
	} else {
		aQ = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < aQ {
		} else {
			aR = aQ + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = aR
			if aR != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, q)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
	} else {
		ch = m.G5
		*(*int32)(unsafe.Add(a, uint32(ch))) = aT + 1
	}
	if r == 0 {
	} else {
		aU = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aU {
		} else {
			aV = aU + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aV
			if aV != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, r)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
	} else {
		ci = m.G5
		*(*int32)(unsafe.Add(a, uint32(ci))) = aX + 1
	}
	if s == 0 {
	} else {
		aY = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < aY {
		} else {
			aZ = aY + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = aZ
			if aZ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, s)
				a = m.M
			}
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
	} else {
		cj = m.G5
		*(*int32)(unsafe.Add(a, uint32(cj))) = a1 + 1
	}
	if t == 0 {
	} else {
		a2 = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < a2 {
		} else {
			a3 = a2 + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = a3
			if a3 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, t)
				a = m.M
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
	} else {
		ck = m.G5
		*(*int32)(unsafe.Add(a, uint32(ck))) = a5 + 1
	}
	if u == 0 {
	} else {
		a6 = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < a6 {
		} else {
			a7 = a6 + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = a7
			if a7 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, u)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
	} else {
		cl = m.G5
		*(*int32)(unsafe.Add(a, uint32(cl))) = a9 + 1
	}
	if v == 0 {
	} else {
		ba = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < ba {
		} else {
			bb = ba + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = bb
			if bb != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, v)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
	} else {
		cm = m.G5
		*(*int32)(unsafe.Add(a, uint32(cm))) = bd + 1
	}
	if w == 0 {
	} else {
		be = *(*int32)(unsafe.Add(a, uint32(w)))
		if 1073741823 < be {
		} else {
			bf = be + -1
			*(*int32)(unsafe.Add(a, uint32(w))) = bf
			if bf != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, w)
				a = m.M
			}
		}
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
	} else {
		cn = m.G5
		*(*int32)(unsafe.Add(a, uint32(cn))) = bh + 1
	}
	if x == 0 {
	} else {
		bi = *(*int32)(unsafe.Add(a, uint32(x)))
		if 1073741823 < bi {
		} else {
			bj = bi + -1
			*(*int32)(unsafe.Add(a, uint32(x))) = bj
			if bj != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, x)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bl {
	} else {
		co = m.G5
		*(*int32)(unsafe.Add(a, uint32(co))) = bl + 1
	}
	if y == 0 {
	} else {
		bm = *(*int32)(unsafe.Add(a, uint32(y)))
		if 1073741823 < bm {
		} else {
			bn = bm + -1
			*(*int32)(unsafe.Add(a, uint32(y))) = bn
			if bn != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, y)
				a = m.M
			}
		}
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
	} else {
		cp = m.G5
		*(*int32)(unsafe.Add(a, uint32(cp))) = bp + 1
	}
	if z == 0 {
	} else {
		bq = *(*int32)(unsafe.Add(a, uint32(z)))
		if 1073741823 < bq {
		} else {
			br = bq + -1
			*(*int32)(unsafe.Add(a, uint32(z))) = br
			if br != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, z)
				a = m.M
			}
		}
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
	} else {
		cq = m.G5
		*(*int32)(unsafe.Add(a, uint32(cq))) = bt + 1
	}
	if A == 0 {
	} else {
		bu = *(*int32)(unsafe.Add(a, uint32(A)))
		if 1073741823 < bu {
		} else {
			bv = bu + -1
			*(*int32)(unsafe.Add(a, uint32(A))) = bv
			if bv != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, A)
				a = m.M
			}
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
	} else {
		cr = m.G5
		*(*int32)(unsafe.Add(a, uint32(cr))) = bx + 1
	}
	if B == 0 {
	} else {
		by = *(*int32)(unsafe.Add(a, uint32(B)))
		if 1073741823 < by {
		} else {
			bz = by + -1
			*(*int32)(unsafe.Add(a, uint32(B))) = bz
			if bz != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, B)
				a = m.M
			}
		}
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < bB {
	} else {
		cs = m.G5
		*(*int32)(unsafe.Add(a, uint32(cs))) = bB + 1
	}
	if C == 0 {
	} else {
		bC = *(*int32)(unsafe.Add(a, uint32(C)))
		if 1073741823 < bC {
		} else {
			bD = bC + -1
			*(*int32)(unsafe.Add(a, uint32(C))) = bD
			if bD != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, C)
				a = m.M
			}
		}
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
	} else {
		ct = m.G5
		*(*int32)(unsafe.Add(a, uint32(ct))) = bF + 1
	}
	if D == 0 {
	} else {
		bG = *(*int32)(unsafe.Add(a, uint32(D)))
		if 1073741823 < bG {
		} else {
			bH = bG + -1
			*(*int32)(unsafe.Add(a, uint32(D))) = bH
			if bH != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, D)
				a = m.M
			}
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
	} else {
		cu = m.G5
		*(*int32)(unsafe.Add(a, uint32(cu))) = bJ + 1
	}
	if E == 0 {
	} else {
		bK = *(*int32)(unsafe.Add(a, uint32(E)))
		if 1073741823 < bK {
		} else {
			bL = bK + -1
			*(*int32)(unsafe.Add(a, uint32(E))) = bL
			if bL != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, E)
				a = m.M
			}
		}
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < bN {
	} else {
		cv = m.G5
		*(*int32)(unsafe.Add(a, uint32(cv))) = bN + 1
	}
	if F == 0 {
	} else {
		bO = *(*int32)(unsafe.Add(a, uint32(F)))
		if 1073741823 < bO {
		} else {
			bP = bO + -1
			*(*int32)(unsafe.Add(a, uint32(F))) = bP
			if bP != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, F)
				a = m.M
			}
		}
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < bR {
	} else {
		cw = m.G5
		*(*int32)(unsafe.Add(a, uint32(cw))) = bR + 1
	}
	if G == 0 {
	} else {
		bS = *(*int32)(unsafe.Add(a, uint32(G)))
		if 1073741823 < bS {
		} else {
			bT = bS + -1
			*(*int32)(unsafe.Add(a, uint32(G))) = bT
			if bT != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, G)
				a = m.M
			}
		}
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
	} else {
		cx = m.G5
		*(*int32)(unsafe.Add(a, uint32(cx))) = bV + 1
	}
	if H == 0 {
	} else {
		bW = *(*int32)(unsafe.Add(a, uint32(H)))
		if 1073741823 < bW {
		} else {
			bX = bW + -1
			*(*int32)(unsafe.Add(a, uint32(H))) = bX
			if bX != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, H)
				a = m.M
			}
		}
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < bZ {
	} else {
		cy = m.G5
		*(*int32)(unsafe.Add(a, uint32(cy))) = bZ + 1
	}
	if I == 0 {
	} else {
		b0 = *(*int32)(unsafe.Add(a, uint32(I)))
		if 1073741823 < b0 {
		} else {
			b1 = b0 + -1
			*(*int32)(unsafe.Add(a, uint32(I))) = b1
			if b1 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, I)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, h, U, z, A, B, V, r, bj, bk, bl, bm, W, bn, bo int32
	var bp, bq, X, br, bs, bt, bu, Y, bv, bw, bx, by, Z, bz, bA, bB int32
	var bC, aa, bD, bE, bF, bG, ab, bH, bI, bJ, bK, ac, bL, bM, bN, bO int32
	var ad, bP, bQ, bR, bS, ae, bT, bU, bV, bW, af, bX, bY, bZ, b0, ag int32
	var b1, b2, ah, s, ai, t, aj, b3, ak, al, am, C, b4, an, b5, b6 int32
	var b7, b8, ao, b9, ca, cb, cc, ap, cd, ce, cf, cg, aq, ch, ci, cj int32
	var ck, ar, cl, cm, cn, co, as, cp, cq, cr, cs, at, ct, cu, cv, cw int32
	var au, cx, cy, cz, cA, av, cB, cC, cD, cE, aw, cF, cG, ax, u, ay int32
	var i, cH, az, aA, cI, cJ, cK, D, E, v, aB, aC, aD, aE, n, o int32
	var aF, w, F, G, H, I, J, K, L, N, O, P, aG, aH, cL, aI int32
	var aJ, e, cM, cN, aK, aL, aM, aN, aO, c, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, d, Q, R, a0, a1, cO, cP, cQ, a2, cR, cS int32
	var cT, p, a3, cU, cV, cW, cX, f, q, cY, a4, a5, a6, a7, a8, a9 int32
	var ba, cZ, x, S, bb, j, g, bc, bd, T, y, be, bf, bg, bh int32
	var k, c0, c1, c2, c3, c4, c5, l int64
	_, _ = cK, cM
	bi = m.G0
	b = bi - 128
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	h = m.G1
	c0 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c5
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < z {
		D = z
		goto j
	}
	if A == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 56185
	cH = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cH
	if -1 < l2 {
		goto u
	}
	az = i + 5039
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	if -1 < l2 {
		goto w
	}
	aA = i + 21106
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	cI = m.G13
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, i+104387, b)
	a = m.M
	D = 0
j:
	E = D
y:
	v = *(*int32)(unsafe.Add(a, uint32(b+80+E)))
	if v == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
c:
	aD = E + 4
	if aD != 48 {
		E = aD
		goto y
	}
	aE = m.G1
	Fn5078(m, aE+56169, 1865, aE+1639)
	a = m.M
	bh = 0
z:
	m.G0 = b + 128
	return bh
d:
	aF = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[103])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	G = *(*int32)(unsafe.Add(a, uint32(b)+116))
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[104])))
	if aH < 1 {
		goto l
	}
	cL = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if cL != 52 {
		goto l
	}
	aI = m.G1
	aJ = aH + -1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[104]))) = aJ
	e = *(*int32)(unsafe.Add(a, uint32(aI+834452+aJ<<2)+2544))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e))) = l
	cM = m.Env.PyObject_Init(m, e, w)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aP {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aP + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aQ {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aQ + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aR {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aR + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aS {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aS + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	aT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aT {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aT + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	aU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aU {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aU + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aV {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aV + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aW {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aW + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aX + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = F
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = o
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ + 1
L:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto M
	}
	Q = 2027
	R = c
m:
	a0 = m.G1
	Fn5078(m, a0+56169, Q, a0+1639)
	a = m.M
	j = 0
	g = R
a:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	T = 0
N:
	y = *(*int32)(unsafe.Add(a, uint32(b+80+T)))
	if y == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < be {
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bf
	if bf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	bg = T + 4
	if bg != 48 {
		T = bg
		goto N
	}
	bh = j
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	o = n
	goto d
i:
	switch l2 {
	case 0:
		goto O
	case 1:
		goto P
	default:
		goto t
	}
k:
	r = 0
	bj = m.G1
	bk = Fn5203(m, l3, l1+l2<<2, b+32, r, b+80|4, r, A, bj+56185, r)
	a = m.M
	if bk < r {
		D = z
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bl != 0 {
		goto Q
	}
	bm = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < W {
		goto R
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = W + 1
R:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bp != 0 {
		goto S
	}
	bq = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < X {
		goto T
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = X + 1
T:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
S:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bt != 0 {
		goto U
	}
	bu = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < Y {
		goto V
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = Y + 1
V:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
U:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bx != 0 {
		goto W
	}
	by = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Z {
		goto X
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = Z + 1
X:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
W:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bB != 0 {
		goto Y
	}
	bC = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < aa {
		goto Z
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = aa + 1
Z:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bE
Y:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bF != 0 {
		goto aa
	}
	bG = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ab {
		goto ab
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = ab + 1
ab:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bI
aa:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bJ != 0 {
		goto ac
	}
	bK = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ac {
		goto ad
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = ac + 1
ad:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
ac:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bN != 0 {
		goto ae
	}
	bO = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ad {
		goto af
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = ad + 1
af:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bQ
ae:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bR != 0 {
		goto ag
	}
	bS = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ae {
		goto ah
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = ae + 1
ah:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bU
ag:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bV != 0 {
		goto ai
	}
	bW = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < af {
		goto aj
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = af + 1
aj:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bY
ai:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bZ != 0 {
		goto ak
	}
	b0 = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ag {
		goto al
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = ag + 1
al:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b2
ak:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah != 0 {
		o = ah
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		n = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ai + 1
	n = s
	goto b
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	goto k
o:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b7 != 0 {
		goto an
	}
	b8 = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ao {
		goto ao
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = ao + 1
ao:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ca
an:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cb != 0 {
		goto ap
	}
	cc = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ap {
		goto aq
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = ap + 1
aq:
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ce
ap:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cf != 0 {
		goto ar
	}
	cg = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aq {
		goto as
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = aq + 1
as:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ci
ar:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cj != 0 {
		goto at
	}
	ck = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ar {
		goto au
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = ar + 1
au:
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cm
at:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cn != 0 {
		goto av
	}
	co = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < as {
		goto aw
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = as + 1
aw:
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cq
av:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cr != 0 {
		goto ax
	}
	cs = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < at {
		goto ay
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = at + 1
ay:
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cu
ax:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cv != 0 {
		goto az
	}
	cw = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < au {
		goto aA
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = au + 1
aA:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cy
az:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cz != 0 {
		goto aB
	}
	cA = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < av {
		goto aC
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = av + 1
aC:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cC
aB:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cD != 0 {
		goto aD
	}
	cE = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aw {
		goto aE
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = aw + 1
aE:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cG
aD:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ax != 0 {
		o = ax
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		n = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ay + 1
	n = u
	goto b
p:
	b4 = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < an {
		goto aF
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = an + 1
aF:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	goto o
f:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto p
O:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		C = ak
		goto f
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	C = am
	goto f
P:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741824 <= aj {
		C = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b3 == 0 {
		goto p
	}
	goto o
u:
	az = i + 4536
	goto v
w:
	aA = i + 104795
	goto x
M:
	a1 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[105])))
	cP = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[106])))
	cQ = m.Env.PyDict_SetItem(m, d, cO, cP)
	a = m.M
	if cQ < 0 {
		goto g
	}
	a2 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[107])))
	cS = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[106])))
	cT = m.Env.PyDict_SetItem(m, d, cR, cS)
	a = m.M
	if cT < 0 {
		goto g
	}
	p = m.G1
	a3 = 0
	cU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[108])))
	cV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[109])))
	cW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	cX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[111])))
	f = Fn5060(m, p+718576, a3, cU, c, cV, cW, cX)
	a = m.M
	if f == a3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	if q == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	cY = m.G5
	if aG != cY {
		goto aG
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a4 <= 1073741823 {
		goto aH
	}
	j = f
	g = c
	goto a
l:
	cN = *(*int32)(unsafe.Add(a, uint32(w)+152))
	aK = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	if aK != 0 {
		c = aK
		goto A
	}
	aL = 1865
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		Q = aL
		R = aM
		goto m
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	Q = aL
	R = aO
	goto m
q:
	if 1073741823 < S {
		j = x
		g = c
		goto a
	}
	bb = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		j = x
		g = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = x
	g = c
	goto a
aG:
	a9 = Fn5294(m, f, aG)
	a = m.M
	if a9 != 0 {
		goto aI
	}
	ba = m.G1
	Fn5078(m, ba+56169, 2065, ba+1639)
	a = m.M
aI:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	x = a9
	S = cZ
	goto q
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto r
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	a8 = m.G1
	Fn5078(m, a8+56169, 2027, a8+1639)
	a = m.M
	j = 0
	g = c
	goto a
aH:
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	x = f
	S = a5
	goto q
}
func Fn6024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, bx, b, au, F, av, V, aw, W, ax, X, ay, by, bz, Y, az int32
	var Z, aA, aa, aB, G, bA, bB, bC, bD, bE, aC, aD, ab, ac, bF, ad int32
	var ae, v, w, bG, bH, bI, bJ, aE, af, h, c, d, bK, aF, bL, bM int32
	var f, ag, bN, aG, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, H int32
	var ah, bZ, aH, b0, aI, b1, b2, e, aJ, b3, x, b4, b5, ai, b6, b7 int32
	var b8, i, b9, ca, cb, cc, cd, aj, aK, aL, aM, aN, ak, ce, y, aO int32
	var aP, cf, cg, aQ, aR, aS, g, o, al, ch, aT, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, z, cu, j, I, cv, aU, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, J, aV, aW, k, K, cH, cI, cJ int32
	var cK, aX, L, cL, cM, cN, aY, am, an, ao, aZ, A, a0, a1, a2, a3 int32
	var a4, a5, cO, cP, ap, aq, a6, a7, a8, a9, ba, bb, ar, B, C, bc int32
	var bd, be, bf, bg, bh, bi, N, as, O, p, q, r, s, t, u, bj int32
	var cQ, l, n, bk, bl, P, bm, bn, Q, bo, bp, D, R, cR, cS, cT int32
	var S, bq, br, T, bs, bt, U, bu, bv, bw, E int32
	var cU, cV int64
	_, _ = bC, cT
	at = 0
	bx = m.G0
	b = bx - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	au = m.G1
	cU = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	if l3 == at {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto r
	}
	av = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 40051
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 21106
	bA = m.G13
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, G+104387, b)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	bw = m.G1
	Fn5905(m, bw+40024, 344, bw+1278)
	a = m.M
	E = 0
f:
	m.G0 = b + 112
	return E
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = br
	if br != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 40051
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 21106
	cR = m.G13
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, R+104387, b+32)
	a = m.M
	goto d
L:
	D = w + 2
	goto b
M:
	D = w + 3
	goto b
N:
	D = l2 + ac
	goto b
g:
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bK = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	switch bK + 1 {
	case 0:
		p = h
		q = h
		r = 346
		s = h
		t = h
		u = h
		goto a
	case 1:
		goto O
	default:
	}
	bZ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[114])))
	b0 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aI == 0 {
		goto P
	}
	b1 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, af, aH)
	a = m.M
	e = b1
Q:
	aJ = 350
	if e == 0 {
		as = aJ
		goto m
	}
	b3 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[115])))
	b4 = m.G5
	if x != b4 {
		goto R
	}
	b5 = m.G5
	if e != b5 {
		goto h
	}
	y = 1
i:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto u
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if y == 0 {
		goto S
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G25
	if cf != cg {
		goto T
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		l = c
		n = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
	l = c
	n = d
c:
	if n == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bm {
		goto o
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bn
	if bn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		E = l
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bo {
		E = l
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bp
	if bp != 0 {
		E = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	E = l
	goto f
v:
	aC = 3
	aD = l2 & aC
	if aD == aC {
		ae = l2
		goto U
	}
	ab = b + 56 + l2<<2
	ac = 0
V:
	bF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bF == 0 {
		goto N
	}
	ad = ac + 1
	if aD^ad != 3 {
		ab = ab + 4
		ac = ad
		goto V
	}
	ae = l2 + ad
U:
	if uint32(l2) < 3 {
		goto g
	}
	v = b + 56 + ae<<2
	w = ae
W:
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	if bG == 0 {
		D = w
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if bH != 0 {
		goto X
	}
	D = w + 1
	goto b
I:
	bD = m.G1
	bE = Fn5962(m, l3, av, b+80, b+56, l2, F, bD+40051)
	a = m.M
	if bE < 0 {
		goto d
	}
	goto v
r:
	if l2 != 3 {
		goto K
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	goto g
s:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ay + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	by = m.G1
	bz = Fn5962(m, l3, av, b+80, b+56, l2, F, by+40051)
	a = m.M
	if bz < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto v
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto s
J:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	goto t
X:
	bI = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if bI == 0 {
		goto L
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if bJ == 0 {
		goto M
	}
	aE = w + 4
	if aE != 3 {
		v = v + 16
		w = aE
		goto W
	}
	goto g
a:
	Fn5883(m, t)
	a = m.M
	Fn5883(m, q)
	a = m.M
	Fn5883(m, u)
	a = m.M
	Fn5883(m, p)
	a = m.M
	Fn5883(m, s)
	a = m.M
	bj = m.G1
	Fn5905(m, bj+40024, r, bj+1278)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l = 0
	n = cQ
	goto c
m:
	O = 0
	p = O
	q = O
	r = as
	s = O
	t = h
	u = O
	goto a
p:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ch = m.G25
	if al != ch {
		goto ae
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if aT <= 1073741823 {
		goto af
	}
	j = o
	I = o
ag:
	cv = m.G25
	if I != cv {
		goto ah
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		k = c
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
	k = c
w:
	K = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	L = 7
	cL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	am = 25
	an = 31
	ao = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	A = Fn5973(m, b+80, L, cL+cM+cN+81, aY<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aY)>>(uint(ao)%32))&L|(aX<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aX)>>(uint(ao)%32))&L)|(aZ<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aZ)>>(uint(ao)%32))&L))
	a = m.M
	if A != 0 {
		goto ai
	}
	p = j
	q = f
	r = 348
	s = k
	t = h
	u = g
	goto a
O:
	aF = 347
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[120])))
	f = Fn5894(m, bM)
	a = m.M
	if f == 0 {
		as = aF
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G25
	if ag != bN {
		goto aj
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		g = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
	g = d
	goto p
aj:
	bO = m.G24
	if ag != bO {
		goto ak
	}
	bP = m.G24
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+44))
	bR = m.T0[bQ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	H = bR
x:
	if H != 0 {
		g = H
		goto p
	}
	ah = 0
	p = ah
	q = f
	r = 348
	s = ah
	t = h
	u = ah
	goto a
ak:
	bS = m.G23
	if ag == bS {
		bT = m.G23
		bU = *(*int32)(unsafe.Add(a, uint32(bT)+44))
		bV = m.T0[bU].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		H = bV
		goto x
	}
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[121])))
	bY = m.Env.PyObject_Format(m, d, bX)
	a = m.M
	H = bY
	goto x
P:
	b2 = m.Env.PyObject_GetAttr(m, af, aH)
	a = m.M
	e = b2
	goto Q
al:
	ce = m.Env.PyUnicode_Equal(m, e, x)
	a = m.M
	y = base.B2i32(ce != 0)
	goto i
h:
	i = m.Env.PyObject_RichCompare(m, e, x, int32(2))
	a = m.M
	if i != 0 {
		goto am
	}
	aN = 0
an:
	ak = 0
	p = aN
	q = ak
	r = aJ
	s = ak
	t = e
	u = ak
	goto a
R:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b6 = m.G23
	if ai == b6 {
		goto h
	}
	b7 = m.G24
	if ai != b7 {
		goto ao
	}
	if e != x {
		goto h
	}
	y = 1
	goto i
ao:
	b8 = m.G25
	if ai != b8 {
		goto h
	}
	if e != x {
		goto al
	}
	y = 1
	goto i
am:
	b9 = m.G12
	if i == b9 {
		goto y
	}
	ca = m.G11
	if i == ca {
		goto y
	}
	cb = m.G5
	if i != cb {
		goto ap
	}
y:
	cc = m.G12
	aj = base.B2i32(i == cc)
aq:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aM = 0
	if aM <= aj {
		y = aj
		goto i
	}
	aN = aM
	goto an
ap:
	cd = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	aj = cd
	goto aq
S:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		l = c
		n = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
	l = c
	n = d
	goto c
T:
	aR = m.Env.PyObject_Str(m, c)
	a = m.M
	if aR != 0 {
		l = aR
		n = d
		goto c
	}
	as = 351
	goto m
A:
	p = aV
	q = f
	r = aW
	s = 0
	t = h
	u = g
	goto a
j:
	if z != 0 {
		goto ar
	}
	aV = 0
	aW = 348
	goto A
ae:
	cj = m.G24
	if al != cj {
		goto as
	}
	ck = m.G24
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+44))
	cm = m.T0[cl].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	z = cm
	goto j
af:
	*(*int32)(unsafe.Add(a, uint32(o))) = aT + 1
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = ci
	goto j
as:
	cn = m.G23
	if al == cn {
		co = m.G23
		cp = *(*int32)(unsafe.Add(a, uint32(co)+44))
		cq = m.T0[cp].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		z = cq
		goto j
	}
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[121])))
	ct = m.Env.PyObject_Format(m, o, cs)
	a = m.M
	z = ct
	goto j
ar:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = z
	I = cu
	goto ag
ah:
	cw = m.G24
	if I != cw {
		goto at
	}
	cx = m.G24
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+44))
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	J = cz
B:
	if J != 0 {
		k = J
		goto w
	}
	aV = j
	aW = 348
	goto A
at:
	cA = m.G23
	if I == cA {
		cB = m.G23
		cC = *(*int32)(unsafe.Add(a, uint32(cB)+44))
		cD = m.T0[cC].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		J = cD
		goto B
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[121])))
	cG = m.Env.PyObject_Format(m, c, cF)
	a = m.M
	J = cG
	goto B
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cP = m.G22
	if cO == cP {
		goto au
	}
	ba = b + 76
	bb = -2147483647
	ar = 0
	B = f
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	C = Fn5898(m, B, ba, bb)
	a = m.M
	Fn5883(m, ar)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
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
	bg = 0
	if C == bg {
		goto q
	}
	Fn5974(m, C, 0)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	N = 0
	p = bg
	q = N
	r = aF
	s = N
	t = N
	u = N
	goto a
au:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a6 + 1
aw:
	a7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a7 + 1
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	ba = b + 72
	bb = 2
	ar = aq
	B = ap
	goto av
}
func Fn6055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b9, b, P, ca, aa, t, cb, as, ab, at, ac, au, cc, w, f int32
	var g, h, cd, ce, n, av, cf, cg, ch, Q, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, ci, ad, cj, B, aF, aG, aH, aI, ck, R, u, o, cl int32
	var aJ, cm, cn, co, cp, cq, ae, aK, af, aL, cr, aM, ag, aN, cs, ct int32
	var ah, aO, v, aP, aQ, cu, cv, cw, cx, C, aR, aS, D, aT, i, aU int32
	var cy, aV, aW, aX, ai, aY, E, aZ, aj, a0, cz, cA, cB, a1, j, cC int32
	var cD, ak, al, a2, a3, a4, a5, a6, F, x, a7, cE, cF, cG, a8, a9 int32
	var ba, bb, e, cH, bc, bd, cI, cJ, y, be, am, bf, bg, bh, bi, an int32
	var c, bj, bk, S, cK, bl, cL, cM, cN, cO, G, ao, bm, bn, cP, bo int32
	var cQ, cR, cS, cT, cU, bp, cV, bq, cW, H, br, cX, bs, I, bt, bu int32
	var bv, cY, cZ, c0, c1, J, bw, bx, by, bz, bA, bB, bC, K, L, bD int32
	var bE, bF, bG, T, bH, bI, bJ, bK, bL, bM, z, U, V, c2, c3, W int32
	var bN, bO, bP, bQ, bR, bS, ap, p, q, bT, X, bU, bV, bW, bX, bY int32
	var bZ, k, l, Y, b0, b1, r, s, b2, b3, b4, b5, d, Z, b6, b7 int32
	var N, O, b8, aq, ar int32
	_ = c3
	A = 0
	b9 = m.G0
	b = b9 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(P)+92))
	aa = ca
N:
	t = *(*int32)(unsafe.Add(a, uint32(aa)))
	if t == 0 {
		goto O
	}
	cb = m.G5
	if t != cb {
		goto P
	}
O:
	as = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if as != 0 {
		aa = as
		goto N
	}
	ab = 0
	w = ab
	f = ab
	g = ab
Q:
	h = 0
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[122])))
	n = Fn5892(m, ce, h, h, h, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == h {
		goto d
	}
	av = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[123])))
	cg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[122])))
	ch = m.Env.PyDict_SetItem(m, cf, cg, n)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if ch < 0 {
		goto R
	}
	if 1073741823 < Q {
		goto z
	}
	aw = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	if f == ax {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if w == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	if g == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	aE = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[123])))
	ad = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[124])))
	cj = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, ci, ad, cj)
	a = m.M
	if B == 0 {
		goto S
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		j = B
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aF + 1
	j = B
A:
	cC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cD = m.G22
	if cC == cD {
		goto T
	}
	a6 = b + 4
	F = j
	x = 0
	a7 = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cF
	cG = Fn5898(m, F, a6, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cG
	if x == 0 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto B
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e != 0 {
		goto V
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = 1043
	s = cH
e:
	if s == 0 {
		d = r
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b2 {
		d = r
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b3
	if b3 != 0 {
		d = r
		goto a
	}
	b4 = r
	b5 = s
W:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	d = b4
a:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Z == 0 {
		N = b
		O = d
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b6 {
		N = b
		O = d
		goto f
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b7
	if b7 != 0 {
		N = b
		O = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	N = b
	O = d
f:
	b8 = m.G1
	Fn5905(m, b8+30761, O, b8+1278)
	a = m.M
	aq = N
	ar = 0
C:
	m.G0 = aq + 32
	return ar
P:
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
X:
	ac = *(*int32)(unsafe.Add(a, uint32(t)+4))
	au = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = au + 1
Y:
	cc = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	w = t
	f = ac
	g = cc
	goto Q
b:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Y == 0 {
		r = k
		s = l
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b0 {
		r = k
		s = l
		goto e
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b1
	if b1 != 0 {
		r = k
		s = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	r = k
	s = l
	goto e
c:
	bT = *(*int32)(unsafe.Add(a, uint32(P)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = w
	if X == 0 {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bU {
		goto o
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bV
	if bV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto p
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		k = p
		l = q
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		k = p
		l = q
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		k = p
		l = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = p
	l = q
	goto b
D:
	Fn6057(m, D, b+24, b+12, b+8)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bE {
		goto E
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bF
	if bF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	bG = *(*int32)(unsafe.Add(a, uint32(D)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bD
	if T == 0 {
		goto q
	}
	bH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bH {
		goto q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bI
	if bI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	if K == 0 {
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		goto r
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bK
	if bK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	if L == 0 {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bL {
		goto s
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bM
	if bM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if V == 0 {
		goto F
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if c2 == z {
		goto F
	}
	c3 = m.Env.PyException_SetTraceback(m, V, z)
	a = m.M
F:
	W = *(*int32)(unsafe.Add(a, uint32(D)+88))
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = V
	if W == 0 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bN {
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bO
	if bO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	if U == 0 {
		goto u
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bP {
		goto u
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	if z == 0 {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bR {
		goto v
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	p = 1042
	q = v
	goto c
g:
	bC = 0
	K = bC
	L = bC
	bD = aV
	goto D
G:
	k = 1043
	l = 0
	goto b
S:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto Z
	}
	cz = m.G17
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, a0, cA)
	a = m.M
	if cB == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	a1 = Fn5908(m, ad)
	a = m.M
	if a1 == 0 {
		goto G
	}
	j = a1
	goto A
d:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(P)+88))
	ck = m.G3
	R = 1040
	if aI == aH {
		p = R
		q = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	o = *(*int32)(unsafe.Add(a, uint32(ck)))
	if u == o {
		goto w
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cl)+84))
	if aJ&67108864 == 0 {
		goto aa
	}
	cm = Fn6056(m, u, o)
	a = m.M
	ah = cm
H:
	if ah == 0 {
		p = R
		q = h
		goto c
	}
w:
	aO = m.G1
	Fn5905(m, aO+30761, 1040, aO+1278)
	a = m.M
	Fn6057(m, P, b+28, b+20, b+16)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aP + 1
ab:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cv
	cw = m.G3
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	C = Fn5898(m, cx, b+4, -2147483647)
	a = m.M
	if C == aQ {
		goto x
	}
	Fn5974(m, C, v)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(D)+92))
	i = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	if i == aU {
		goto ac
	}
	cy = m.G5
	if i != cy {
		goto ad
	}
ac:
	aV = 0
	if i == aV {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto g
R:
	if 1073741823 < Q {
		goto d
	}
	aG = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
aa:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+84))
	if -1 < co {
		goto h
	}
	if -1 < aJ {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cp&1073741824 == 0 {
		goto h
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cq&64 == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if ae == 0 {
		goto ae
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if aK < 1 {
		p = R
		q = h
		goto c
	}
	af = ae + 16
	aL = aK
af:
	cr = *(*int32)(unsafe.Add(a, uint32(af)))
	if cr == o {
		goto w
	}
	aM = aL + -1
	if aM == 0 {
		p = R
		q = h
		goto c
	}
	af = af + 4
	aL = aM
	goto af
h:
	ct = m.Env.PyErr_GivenExceptionMatches(m, u, o)
	a = m.M
	ah = ct
	goto H
ae:
	ag = u
ag:
	if ag == 0 {
		goto ah
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	if aN != o {
		ag = aN
		goto ag
	}
	goto w
ah:
	cs = m.G19
	ah = base.B2i32(o == cs)
	goto H
ad:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aY {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aY + 1
ai:
	E = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if E != 0 {
		goto aj
	}
	aj = 0
I:
	K = ai
	L = aj
	bD = i
	goto D
aj:
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		aj = E
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aZ + 1
	aj = E
	goto I
T:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a2 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a2 + 1
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a3 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3 + 1
al:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		goto J
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	if a5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	a6 = b
	F = ak
	x = al
	a7 = 2
	goto U
V:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bc + 1
am:
	bd = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	y = m.Env.PyObject_VectorcallMethod(m, cJ, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if be < 1073741824 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
y:
	bi = 1043
	if y == 0 {
		d = bi
		goto a
	}
	an = 0
	c = Fn6058(m, y, an, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == an {
		d = bi
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	cK = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[129])))
	if c == bl {
		goto L
	}
	cL = m.G5
	if c == cL {
		I = S
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = m.G25
	if cM != cN {
		goto ao
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cO != 1 {
		I = S
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = G & 32
	bm = int32(uint32(G)>>2) & 7
	if bm == 1 {
		goto ap
	}
	if bm != 2 {
		goto aq
	}
	if ao == 0 {
		goto ar
	}
	if G&64 != 0 {
		goto as
	}
	bn = 28
at:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(c+bn))))
	H = cP
j:
	if H == 50 {
		goto L
	}
	I = S
i:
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
	if I != 0 {
		goto au
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cZ
	c0 = m.G3
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	J = Fn5898(m, c1, b+4, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bv
	if J != 0 {
		goto av
	}
	N = b
	O = 1044
	goto f
an:
	am = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bg = am
ax:
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto y
aw:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto y
	}
	bg = bf
	goto ax
L:
	I = 1
	goto i
ao:
	br = 0
	cX = m.Env.PyObject_RichCompare(m, c, bl, int32(2))
	a = m.M
	bs = Fn5977(m, cX)
	a = m.M
	if br <= bs {
		I = bs
		goto i
	}
	k = 1043
	l = br
	goto b
aq:
	if ao == 0 {
		goto ay
	}
	if G&64 != 0 {
		goto az
	}
	bp = 28
aA:
	bq = c + bp
aB:
	cW = *(*int32)(unsafe.Add(a, uint32(bq)))
	H = cW
	goto j
ar:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(cT))))
	H = cU
	goto j
ap:
	if ao == 0 {
		goto aC
	}
	if G&64 != 0 {
		goto aD
	}
	bo = 28
aE:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+bo))))
	H = cQ
	goto j
as:
	bn = 20
	goto at
aC:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	H = cS
	goto j
aD:
	bo = 20
	goto aE
ay:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bq = cV
	goto aB
az:
	bp = 20
	goto aA
au:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		aq = b
		ar = bz
		goto C
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	aq = b
	ar = bB
	goto C
av:
	Fn5974(m, J, 0)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		d = 1044
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	by = 1044
	if bx != 0 {
		d = by
		goto a
	}
	b4 = by
	b5 = J
	goto W
}
func Fn7764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, b, Y, bo, z, Z, J, aa, K, ab, L, bp, bq, N, ac, O int32
	var ad, A, br, bs, bt, P, bu, bv, ae, Q, R, af, bw, ag, ah, S int32
	var l, n, bx, by, bz, bA, ai, bB, o, aj, bC, bD, bE, d, bF, bG int32
	var bH, bI, ak, al, bJ, am, bK, an, T, ao, ap, U, aq, ar, as, at int32
	var bL, j, au, bM, av, bN, p, aw, ax, bO, bP, bQ, bR, bS, ay, V int32
	var bT, bU, t, az, aA, aB, aC, B, W, bV, bW, bX, aD, aE, bY, bZ int32
	var k, aF, aG, aH, aI, b0, b1, g, C, aJ, b2, b3, b4, e, aK, b5 int32
	var b6, b7, f, aL, aM, b8, b9, aN, ca, cb, aO, aP, aQ, aR, aS, u int32
	var aT, aU, aV, aW, aX, cc, cd, v, aY, aZ, D, a0, a1, a2, X, a3 int32
	var a4, q, r, s, a5, a6, h, c, a7, a8, a9, w, ba, bb, bc, bd int32
	var i, E, be, bf, F, bg, bh, x, G, ce, cf, cg, H, bi, bj, I int32
	var bk, bl, bm, y int32
	var ch int64
	_, _, _, _, _ = bt, bE, bN, bS, cg
	bn = m.G0
	b = bn - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	Y = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
	ch = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ch
	if l3 == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 16489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 21106
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, A+104387, b+32)
	a = m.M
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bm = m.G1
	Fn7649(m, bm+16417, 234, bm+1729)
	a = m.M
	y = 0
f:
	m.G0 = b + 128
	return y
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	if bj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G + 16489
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G + 21106
	ce = m.G13
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, G+104387, b+64)
	a = m.M
	goto d
C:
	x = l + 2
	goto c
D:
	x = l + 3
	goto c
g:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if o != 0 {
		goto E
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 16404
	bC = m.G14
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, aj+50000, b)
	a = m.M
F:
	bc = 236
G:
	bd = m.G1
	Fn7649(m, bd+16417, bc, bd+1729)
	a = m.M
	i = 0
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		y = i
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		y = i
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		y = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = i
	goto f
o:
	ae = (2 - l2) & 3
	if ae == 0 {
		S = l2
		goto H
	}
	Q = l2
	R = b + 96 + l2<<2
	af = ae
I:
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	if bw == 0 {
		x = Q
		goto c
	}
	ag = Q + 1
	ah = af + -1
	if ah != 0 {
		Q = ag
		R = R + 4
		af = ah
		goto I
	}
	S = ag
H:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = S
	n = b + 96 + S<<2
J:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if bx == 0 {
		x = l
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if by != 0 {
		goto K
	}
	x = l + 1
	goto c
z:
	P = 0
	bu = m.G1
	bv = Fn7715(m, l3, Z, b+112, P, b+96, l2, z, bu+16489, P)
	a = m.M
	if bv < P {
		goto d
	}
	goto o
m:
	if l2 != 2 {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	goto g
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	L = 0
	bp = m.G1
	bq = Fn7715(m, l3, Z, b+112, L, b+96, l2, z, bp+16489, L)
	a = m.M
	if bq < L {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	goto n
K:
	bz = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bz == 0 {
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bA == 0 {
		goto D
	}
	ai = l + 4
	if ai != 2 {
		l = ai
		n = n + 16
		goto J
	}
	goto g
E:
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bF = m.G12
	if o == bF {
		goto p
	}
	bG = m.G11
	if o == bG {
		goto p
	}
	bH = m.G5
	if o != bH {
		goto P
	}
p:
	bI = m.G12
	al = base.B2i32(o == bI)
Q:
	bJ = m.G5
	if d == bJ {
		goto R
	}
	if al == 0 {
		goto S
	}
R:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		i = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am + 1
	i = d
	goto b
P:
	ak = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if ak < 0 {
		goto F
	}
	al = ak
	goto Q
S:
	bK = m.Env.PyObject_Size(m, d)
	a = m.M
	switch bK + 1 {
	case 0:
		bc = 239
		goto G
	default:
	case 2:
		goto T
	}
	ap = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[133])))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		j = U
		goto q
	}
	ar = aq
	as = U
	at = ap + 864584
U:
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	bL = *(*int32)(unsafe.Add(a, uint32(at)))
	j = bL
q:
	au = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[134])))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[135])))
	bN = m.Env.PyObject_GetOptionalAttr(m, bM, av, b+112)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p != 0 {
		goto V
	}
	aw = 0
	ax = 240
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO != 0 {
		h = ax
		c = aw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	bP = m.G1
	bQ = m.G14
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, bP+56908, b+16)
	a = m.M
	h = ax
	c = aw
a:
	a7 = m.G1
	Fn7649(m, a7+16417, h, a7+1729)
	a = m.M
	if j == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto k
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	w = 0
	if c == w {
		i = w
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		i = w
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		i = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = w
	goto b
T:
	an = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[136])))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741824 <= ao {
		j = T
		goto q
	}
	ar = ao
	as = T
	at = an + 863884
	goto U
V:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
W:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bU, b+112, int32(-2147483647), V)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if t != 0 {
		goto X
	}
	q = 240
	r = p
	s = V
l:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		h = q
		c = s
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		h = q
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = q
	c = s
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	aB = b + 116
	aC = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[138])))
	W = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[139])))
	if W != bV {
		goto Y
	}
	aD = 24
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(B+aD)))
	if aE == 0 {
		goto s
	}
	bY = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, B, aB, -2147483646, 0)
	a = m.M
	k = bY
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if k == 0 {
		goto h
	}
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[140])))
	g = m.Env.PyUnicode_Join(m, b1, k)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if g == 0 {
		goto ab
	}
	if 1073741823 < C {
		goto v
	}
	aJ = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	b2 = m.G5
	if j != b2 {
		e = j
		goto ac
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[141])))
	e = b4
ac:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aK + 1
ad:
	b5 = m.G5
	if g != b5 {
		f = g
		goto ae
	}
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[141])))
	f = b7
ae:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
af:
	aM = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	ca = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aP = 25
	aQ = 31
	aR = 2
	aS = 7
	u = Fn7729(m, b+112, 4, ca+cb+29, aO<<(uint(aP)%32)>>(uint(aQ)%32)+int32(uint32(aO)>>(uint(aR)%32))&aS|(aN<<(uint(aP)%32)>>(uint(aQ)%32)+int32(uint32(aN)>>(uint(aR)%32))&aS))
	a = m.M
	if u == 0 {
		goto ag
	}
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
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	cc = m.G13
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	v = Fn7646(m, cd, b+108, -2147483647, aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	D = 241
	if v == 0 {
		h = D
		c = g
		goto a
	}
	Fn7730(m, v, 0)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		h = D
		c = g
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		h = D
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = D
	c = g
	goto a
s:
	bZ = m.Env.PyObject_VectorcallDict(m, B, aB, int32(-2147483646), int32(0))
	a = m.M
	k = bZ
	goto aa
Y:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(W)+85)))
	if bW&8 == 0 {
		goto s
	}
	bX = *(*int32)(unsafe.Add(a, uint32(W)+28))
	aD = bX
	goto Z
ag:
	X = 241
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		q = X
		r = e
		s = g
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		q = X
		r = e
		s = g
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = X
	r = e
	s = g
	goto l
h:
	h = 240
	c = 0
	goto a
ab:
	if 1073741823 < C {
		goto h
	}
	a2 = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto h
}
func Fn8121(m *base.Module) int32 {
	a := m.M
	var aw, b, K, c, D, ax, ay, az, aA, aB, L, E, aC, aD, aE, aF int32
	var aG, N, h, aH, aI, aJ, aK, aL, aM, O, i, aN, aO, aP, aQ, aR int32
	var aS, P, F, aT, aU, aV, aW, aX, Q, G, aY, aZ, a0, a1, a2, R int32
	var d, a3, a4, S, a5, a6, a7, a8, T, j, a9, ba, bb, bc, bd, be int32
	var U, e, bf, bg, V, bh, bi, bj, bk, W, k, bl, bm, bn, bo, bp int32
	var bq, X, f, br, bs, bt, bu, bv, bw, bx, Y, l, by, bz, bA, bB int32
	var bC, bD, Z, n, bE, bF, bG, bH, bI, bJ, aa, o, bK, bL, bM, bN int32
	var bO, bP, ab, p, bQ, bR, bS, bT, bU, bV, ac, q, bW, bX, bY, bZ int32
	var b0, b1, ad, r, b2, b3, b4, b5, b6, b7, ae, s, b8, b9, ca, cb int32
	var cc, cd, af, t, ce, cf, cg, ch, ci, cj, ag, u, ck, cl, cm, cn int32
	var co, cp, ah, v, cq, cr, cs, ct, cu, cv, ai, w, cw, cx, cy, cz int32
	var cA, cB, aj, x, cC, cD, cE, cF, cG, cH, ak, y, cI, cJ, cK, cL int32
	var cM, cN, al, z, cO, cP, cQ, cR, cS, cT, am, A, cU, cV, cW, cX int32
	var cY, cZ, an, B, c0, c1, c2, c3, c4, c5, ao, C, c6, c7, c8, c9 int32
	var da, db, ap, g, dc, dd, de, df, dg, dh, aq, ar, as, I, at, J int32
	var au, av, H int32
	var di int64
	aw = m.G0
	b = aw - 144
	m.G0 = b
	K = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		H = K
		goto b
	}
	D = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[146])))
	aA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[147])))
	aB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[148])))
	L = Fn8135(m, b+124, b+128, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[149]))) = L
	if L == 0 {
		goto a
	}
	E = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[146])))
	aF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[147])))
	aG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[148])))
	N = Fn8135(m, b+120, b+128, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[151]))) = N
	if N == 0 {
		goto a
	}
	h = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	O = Fn8135(m, b+116, b+128, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157]))) = O
	if O == 0 {
		goto a
	}
	i = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161])))
	P = Fn8135(m, b+112, b+128, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162]))) = P
	if P == 0 {
		goto a
	}
	F = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[146])))
	aW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[164])))
	aX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[165])))
	Q = Fn8135(m, b+108, b+128, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[166]))) = Q
	if Q == 0 {
		goto a
	}
	G = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[146])))
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[168])))
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[169])))
	R = Fn8135(m, b+104, b+128, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[170]))) = R
	if R == 0 {
		goto a
	}
	d = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a4
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	T = Fn8135(m, b+100, b+128, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174]))) = T
	if T == 0 {
		goto a
	}
	j = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160])))
	be = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[177])))
	U = Fn8135(m, b+96, b+128, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178]))) = U
	if U == 0 {
		goto a
	}
	e = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bg
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = V
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	W = Fn8135(m, b+92, b+128, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181]))) = W
	if W == 0 {
		goto a
	}
	k = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[146])))
	bp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[160])))
	bq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184])))
	X = Fn8135(m, b+88, b+128, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185]))) = X
	if X == 0 {
		goto a
	}
	f = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160])))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189])))
	Y = Fn8135(m, b+84, b+128, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190]))) = Y
	if Y == 0 {
		goto a
	}
	l = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146])))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[160])))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[193])))
	Z = Fn8135(m, b+80, b+128, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[194]))) = Z
	if Z == 0 {
		goto a
	}
	n = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[146])))
	bI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[160])))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[193])))
	aa = Fn8135(m, b+76, b+128, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[196]))) = aa
	if aa == 0 {
		goto a
	}
	o = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	bO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[160])))
	bP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[193])))
	ab = Fn8135(m, b+72, b+128, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[198]))) = ab
	if ab == 0 {
		goto a
	}
	p = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[146])))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[160])))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[193])))
	ac = Fn8135(m, b+68, b+128, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[200]))) = ac
	if ac == 0 {
		goto a
	}
	q = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[146])))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[160])))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[193])))
	ad = Fn8135(m, b+64, b+128, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[202]))) = ad
	if ad == 0 {
		goto a
	}
	r = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[146])))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[160])))
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[193])))
	ae = Fn8135(m, b+60, b+128, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[204]))) = ae
	if ae == 0 {
		goto a
	}
	s = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[146])))
	cc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[160])))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[193])))
	af = Fn8135(m, b+56, b+128, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[206]))) = af
	if af == 0 {
		goto a
	}
	t = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[146])))
	ci = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[160])))
	cj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[193])))
	ag = Fn8135(m, b+52, b+128, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[208]))) = ag
	if ag == 0 {
		goto a
	}
	u = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[146])))
	co = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[160])))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[211])))
	ah = Fn8135(m, b+48, b+128, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[212]))) = ah
	if ah == 0 {
		goto a
	}
	v = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[146])))
	cu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[160])))
	cv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[214])))
	ai = Fn8135(m, b+44, b+128, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[215]))) = ai
	if ai == 0 {
		goto a
	}
	w = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[146])))
	cA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[160])))
	cB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[214])))
	aj = Fn8135(m, b+40, b+128, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[218]))) = aj
	if aj == 0 {
		goto a
	}
	x = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[146])))
	cG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[160])))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[221])))
	ak = Fn8135(m, b+36, b+128, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[222]))) = ak
	if ak == 0 {
		goto a
	}
	y = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[146])))
	cM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[160])))
	cN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[225])))
	al = Fn8135(m, b+32, b+128, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[226]))) = al
	if al == 0 {
		goto a
	}
	z = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[146])))
	cS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[160])))
	cT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[229])))
	am = Fn8135(m, b+28, b+128, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[230]))) = am
	if am == 0 {
		goto a
	}
	A = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[146])))
	cY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[160])))
	cZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[233])))
	an = Fn8135(m, b+24, b+128, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[234]))) = an
	if an == 0 {
		goto a
	}
	B = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[146])))
	c4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[160])))
	c5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[237])))
	ao = Fn8135(m, b+20, b+128, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[238]))) = ao
	if ao == 0 {
		goto a
	}
	C = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[146])))
	da = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[160])))
	db = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[241])))
	ap = Fn8135(m, b+16, b+128, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[242]))) = ap
	if ap == 0 {
		goto a
	}
	g = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dc
	di = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = di
	dd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = de
	df = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	dg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[160])))
	dh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[246])))
	aq = Fn8135(m, b+12, b+128, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[247]))) = aq
	if aq == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		H = 0
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	I = 0
	if as == I {
		av = I
		goto c
	}
	H = I
b:
	m.G0 = b + 144
	return H
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = av
	goto b
a:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		H = K
		goto b
	}
	J = -1
	au = at + J
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		H = J
		goto b
	}
	av = J
	goto c
}
