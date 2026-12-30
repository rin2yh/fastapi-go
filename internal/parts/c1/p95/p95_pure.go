//go:build !arm64 && !amd64

package p95

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p94"
	"unsafe"
)

func Fn346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, cq, b, aS, aT, at, au, aU, av, aV, aw, aW, ax, cr, cs, aX int32
	var P, aY, Q, ct, ay, cu, R, aZ, az, S, a0, T, a1, U, a2, F int32
	var cv, a3, a4, cw, cx, cy, V, cz, cA, d, c, W, x, p, a5, cB int32
	var a6, cC, cD, cE, a7, cF, cG, a8, cH, a9, ba, bb, bc, q, bd, be int32
	var cI, cJ, aA, aB, bf, bg, cK, X, Y, G, aC, aD, bh, bi, g, bj int32
	var bk, bl, Z, e, f, cL, aE, bm, bn, aF, bo, bp, bq, cM, cN, y int32
	var H, br, bs, aG, aH, bt, bu, h, aa, r, ab, bv, z, bw, bx, by int32
	var bz, bA, cO, cP, A, I, bB, bC, aI, aJ, bD, bE, ac, i, s, ad int32
	var bF, B, bG, bH, bI, bJ, cQ, bK, bL, bM, bN, bO, bP, t, aK, cR int32
	var cS, C, bQ, bR, bS, cT, cU, cV, cW, aL, cX, cY, cZ, ae, aM, bT int32
	var bU, c0, c1, c2, bV, c3, aN, c4, c5, c6, aO, aP, aQ, bW, af, ag int32
	var ah, ai, bX, bY, j, k, l, n, aj, bZ, b0, D, E, J, o, ak int32
	var b1, b2, b3, b4, b5, aR, K, L, N, b6, b7, u, v, w, b8, b9 int32
	var ca, cb, al, cc, cd, am, ce, cf, an, cg, ch, ci, ao, c7, c8, c9 int32
	var ap, cj, ck, aq, cl, cm, ar, cn, co, cp, O int32
	var da, db int64
	_, _, _, _ = cv, cy, cE, c9
	as = 0
	cq = m.G0
	b = cq - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aS = m.G1
	da = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = da
	db = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = db
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == as {
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at < 0 {
		goto g
	}
	if at == 0 {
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
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 12347
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 26280
	cv = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto V
	}
	a3 = F + 7019
W:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	if l2 < 2 {
		goto X
	}
	a4 = 3
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	cw = m.G26
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, F+98397, b)
	a = m.M
a:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cl {
		goto h
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cm
	if cm != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
h:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar == 0 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cn {
		goto i
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = co
	if co != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
i:
	cp = m.G1
	Fn268(m, cp+12342, 205, cp+874)
	a = m.M
	O = 0
b:
	m.G0 = b + 144
	return O
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cj {
		goto a
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ck
	if ck != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao + 12347
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao + 26280
	c7 = m.G26
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, ao+98397, b+48)
	a = m.M
	goto g
C:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto Z
	}
	aO = 0
	aP = x
	aQ = 206
D:
	j = aO
	k = aP
	l = aQ
	n = 0
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aj == 0 {
		D = j
		E = k
		J = l
		o = n
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bZ {
		D = j
		E = k
		J = l
		o = n
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b0
	if b0 != 0 {
		D = j
		E = k
		J = l
		o = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	D = j
	E = k
	J = l
	o = n
d:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ak == 0 {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b1 {
		goto j
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b2
	if b2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto k
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	b5 = m.G1
	Fn268(m, b5+12342, J, b5+874)
	a = m.M
	aR = 0
	if p == aR {
		u = D
		v = E
		w = aR
		goto l
	}
	K = D
	L = E
	N = aR
E:
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b6 {
		u = K
		v = L
		w = N
		goto l
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b7
	if b7 != 0 {
		u = K
		v = L
		w = N
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	u = K
	v = L
	w = N
l:
	if v == 0 {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b8 {
		goto m
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b9
	if b9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	if u == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ca {
		goto n
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cb
	if cb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if al == 0 {
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cc {
		goto o
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cd
	if cd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am == 0 {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ce {
		goto p
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cf
	if cf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if an == 0 {
		O = w
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cg {
		O = w
		goto b
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ch
	if ch != 0 {
		O = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	O = w
	goto b
e:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = cA
	c = V
	W = cz
	goto C
x:
	switch l2 + -2 {
	case 0:
		az = as
		goto F
	case 1:
		goto aa
	default:
		goto U
	}
y:
	ax = 0
	cr = m.G1
	cs = Fn316(m, l3, l1+l2<<2, b+80, ax, b+104, l2, at, cr+12347, ax)
	a = m.M
	if cs < ax {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aX != 0 {
		Q = aX
		goto ab
	}
	P = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aY + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	Q = P
ab:
	if 1 < uint32(l2) {
		V = Q
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b+104+l2<<2)))
	if ct == 0 {
		ci = l2
		goto B
	}
	ay = l2 + 1
	if ay == 2 {
		V = Q
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b+104+ay<<2)))
	if cu == 0 {
		ci = ay
		goto B
	}
	V = Q
	goto e
z:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aW {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aW + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	goto y
A:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aV {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aV + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	goto z
T:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aU {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aU + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	goto A
F:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a0 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a1 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	if az != 0 {
		d = T
		c = az
		W = S
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a2 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	V = U
	goto e
aa:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aZ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aZ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	az = R
	goto F
V:
	a3 = F + 7679
	goto W
X:
	a4 = 2
	goto Y
G:
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		j = af
		k = ag
		l = ah
		n = ai
		goto c
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		j = af
		k = ag
		l = ah
		n = ai
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = af
	k = ag
	l = ah
	n = ai
	goto c
H:
	af = aF
	ag = aE
	ah = 208
	ai = bW
	goto G
I:
	bW = 0
	goto H
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	K = e
	L = f
	N = aN
	goto E
Z:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a5
	cB = m.G5
	if d == cB {
		a6 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6 + 19215
		cC = m.G4
		cD = *(*int32)(unsafe.Add(a, uint32(cC)))
		cE = m.Env.PyErr_Format(m, cD, a6+98657, b+32)
		a = m.M
		aO = 0
		aP = a5
		aQ = 207
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = m.G23
	cG = m.G1
	if a7 == cF {
		goto al
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[2])))
	cH = m.G18
	if a7 != cH {
		goto am
	}
al:
	a9 = m.Env.PyDict_Size(m, d)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if ba <= 1073741823 {
		goto an
	}
	G = d
	aC = a9
	aD = 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	if G != 0 {
		g = G
		bj = aC
		bk = aD
		goto K
	}
	bh = 0
ao:
	bi = 0
	D = bi
	E = bi
	J = 207
	o = bh
	goto d
K:
	bl = b + 84
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	e = Z
	f = Z
ap:
	cL = Fn343(m, g, bj, b+140, b+136, b+132, bk)
	a = m.M
	switch cL + 1 {
	case 0:
		af = e
		ag = f
		ah = 207
		ai = Z
		goto G
	case 1:
		goto aq
	default:
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if f == 0 {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		goto q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if e == 0 {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
ar:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = m.G32
	if cM == cN {
		goto as
	}
	h = 0
	aa = -2147483646
	r = c
	ab = bl
s:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	bv = 0
	z = Fn270(m, r, ab, aa, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	if h == bv {
		goto t
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	if z == 0 {
		goto I
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
at:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = m.G32
	if cO == cP {
		goto au
	}
	ac = -2147483646
	i = 0
	s = c
	ad = bl
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	bF = 0
	B = Fn270(m, s, ad, ac, bF)
	a = m.M
	if i == bF {
		goto v
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto v
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	if B == 0 {
		goto I
	}
	cQ = m.Env.PyDict_SetItem(m, p, B, z)
	a = m.M
	if 0 <= cQ {
		goto av
	}
	bW = B
	goto H
N:
	g = q
	bj = 0
	bk = bc
	goto K
am:
	if a8 == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bc = 0
	q = m.Env.PyObject_VectorcallMethod(m, a8, b+80, int32(-2147483647), bc)
	a = m.M
	if q != 0 {
		goto ax
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bd
	bh = bd
	goto ao
an:
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + bb
	G = d
	aC = a9
	aD = bb
	goto J
f:
	G = X
	aC = Y
	aD = 0
	goto J
aw:
	cK = m.Env.PyObject_GetIter(m, d)
	a = m.M
	X = cK
	Y = 0
	goto f
ax:
	be = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cI = m.G16
	if be == cI {
		goto N
	}
	cJ = m.G22
	if be == cJ {
		goto N
	}
	aA = m.Env.PyObject_GetIter(m, q)
	a = m.M
	aB = 0
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		X = aA
		Y = aB
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		X = aA
		Y = aB
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	X = aA
	Y = aB
	goto f
aq:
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
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn339(m, t, b+128, b+124, b+120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[3])))
	C = Fn270(m, cS, b+84, -2147483647, aK)
	a = m.M
	if C == aK {
		goto P
	}
	bQ = Fn327(m, W, C)
	a = m.M
	if bQ == 0 {
		goto P
	}
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn341(m, t, cT, cU, cV)
	a = m.M
	K = e
	L = f
	N = bQ
	goto E
as:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = br + 1
ay:
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bs + 1
az:
	aG = 3
	aH = b + 80
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		h = y
		aa = aG
		r = H
		ab = aH
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		h = y
		aa = aG
		r = H
		ab = aH
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = y
	aa = aG
	r = H
	ab = aH
	goto s
au:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bB {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bB + 1
aA:
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bC + 1
aB:
	aI = 3
	aJ = b + 80
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		ac = aI
		i = A
		s = I
		ad = aJ
		goto u
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		ac = aI
		i = A
		s = I
		ad = aJ
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ac = aI
	i = A
	s = I
	ad = aJ
	goto u
av:
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bK {
		goto R
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bL
	if bL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		goto S
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	e = aF
	f = aE
	goto ap
P:
	Fn246(m, C)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn246(m, cW)
	a = m.M
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aL
	cX = m.G38
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = Fn340(m, t, cY)
	a = m.M
	if cZ == aL {
		goto aC
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)+88))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = aM
	if ae == aM {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn341(m, t, c0, c1, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	c3 = m.G18
	aN = Fn270(m, c3, b+84, -2147483647, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	if aN != 0 {
		goto ak
	}
	j = e
	k = f
	l = 217
	n = aM
	goto c
aC:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn341(m, t, c4, c5, c6)
	a = m.M
	aO = e
	aP = f
	aQ = 214
	goto D
}
func Fn348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cd, b, ap, ce, J, aq, Y, ar, Z, as, aa, cf, cg, ab, at, ac int32
	var au, K, ch, ci, cj, ad, ck, cl, av, ae, af, aw, cm, ax, ay, ag int32
	var A, B, cn, co, cp, cq, az, r, n, o, cr, ah, s, cs, aA, ai int32
	var aB, aj, aC, ct, t, d, f, E, cu, cv, k, aD, aE, aF, aG, cw int32
	var cx, cy, cz, c, L, aH, cA, cB, aI, N, aJ, cC, cD, cE, aK, O int32
	var aL, aM, aN, cF, aO, aP, aQ, aR, cG, aS, u, p, cH, aT, cI, cJ int32
	var cK, cL, cM, ak, aU, al, aV, cN, aW, am, aX, cO, cP, an, F, aY int32
	var e, aZ, a0, cQ, a1, g, a2, j, a3, a4, a5, a6, G, a7, a8, a9 int32
	var ba, h, i, l, bb, bc, ao, q, bd, cR, P, cS, cT, C, cU, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, Q, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, v, w, x, y, R, z, bB, S, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, D, T, b4, b5, U int32
	var b6, b7, H, V, cV, cW, cX, W, b8, b9, X, ca, cb, cc, I int32
	var cY int64
	_, _ = cj, cX
	cd = m.G0
	b = cd - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ap = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	cY = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cY
	if l3 == 0 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto e
	}
	if J == 0 {
		goto F
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto G
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 53432
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 26280
	ch = m.G26
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, K+98397, b)
	a = m.M
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ca {
		goto k
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cb
	if cb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	cc = m.G1
	Fn268(m, cc+53427, 226, cc+874)
	a = m.M
	I = 0
g:
	m.G0 = b + 80
	return I
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b8 {
		goto f
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b9
	if b9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 53432
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 26280
	cV = m.G26
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, V+98397, b+32)
	a = m.M
	goto e
aa:
	H = A + 2
	goto c
ab:
	H = A + 3
	goto c
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(o)+92))
	ah = cr
ac:
	s = *(*int32)(unsafe.Add(a, uint32(ah)))
	if s == 0 {
		goto ad
	}
	cs = m.G5
	if s != cs {
		goto ae
	}
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if aA != 0 {
		ah = aA
		goto ac
	}
	ai = 0
	t = ai
	d = ai
	f = ai
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[3])))
	k = Fn270(m, cv, b+60, -2147483647, E)
	a = m.M
	if k == E {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+52))
	aF = *(*int32)(unsafe.Add(a, uint32(aD)+56))
	if aF == 0 {
		goto H
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aG == 0 {
		goto H
	}
	cw = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, r, k)
	a = m.M
	c = cw
I:
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == 0 {
		goto ag
	}
	if 1073741823 < L {
		goto J
	}
	aH = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = m.G22
	if cA != cB {
		goto ah
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aI <= N {
		goto K
	}
	if N <= aI>>1 {
		goto K
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 1
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cC+N<<2))) = n
i:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto L
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if d == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if t == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	if f == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bZ {
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		goto b
	}
M:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	b1 = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < b2 {
		D = b1
		goto N
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2 + 1
	D = b3
N:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b4 {
		goto n
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b5
	if b5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		I = D
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b6 {
		I = D
		goto g
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b7
	if b7 != 0 {
		I = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	I = D
	goto g
O:
	av = (2 - l2) & 3
	if av == 0 {
		ag = l2
		goto aj
	}
	ae = l2
	af = b + 72 + l2<<2
	aw = av
ak:
	cm = *(*int32)(unsafe.Add(a, uint32(af)))
	if cm == 0 {
		H = ae
		goto c
	}
	ax = ae + 1
	ay = aw + -1
	if ay != 0 {
		ae = ax
		af = af + 4
		aw = ay
		goto ak
	}
	ag = ax
aj:
	if uint32(l2+1) < 3 {
		goto h
	}
	A = ag
	B = b + 72 + ag<<2
al:
	cn = *(*int32)(unsafe.Add(a, uint32(B)))
	if cn == 0 {
		H = A
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if co != 0 {
		goto am
	}
	H = A + 1
	goto c
X:
	ad = 0
	ck = m.G1
	cl = Fn316(m, l3, aq, b+56, ad, b+72, l2, J, ck+53432, ad)
	a = m.M
	if cl < ad {
		goto e
	}
	goto O
F:
	if l2 != 2 {
		goto Z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < at {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = at + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < au {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = au + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	goto h
G:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < as {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = as + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = 0
	cf = m.G1
	cg = Fn316(m, l3, aq, b+56, aa, b+72, l2, J, cf+53432, aa)
	a = m.M
	if cg < aa {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto O
Y:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ar {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	goto G
am:
	cp = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if cp == 0 {
		goto aa
	}
	cq = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if cq == 0 {
		goto ab
	}
	az = A + 4
	if az != 2 {
		A = az
		B = B + 16
		goto al
	}
	goto h
ae:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aB + 1
ar:
	aj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aC {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aC + 1
as:
	ct = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	t = s
	d = aj
	f = ct
	goto af
a:
	aR = *(*int32)(unsafe.Add(a, uint32(o)+88))
	cG = m.G38
	aS = 237
	if aR == 0 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	p = *(*int32)(unsafe.Add(a, uint32(cG)))
	if u == p {
		goto p
	}
	cH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cH)+84))
	if aT&67108864 == 0 {
		goto at
	}
	cI = Fn336(m, u, p)
	a = m.M
	an = cI
P:
	F = 0
	if an == F {
		v = F
		w = F
		x = F
		y = E
		R = aS
		z = F
		goto q
	}
p:
	aY = m.G1
	Fn268(m, aY+53427, 237, aY+874)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(o)+88))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = aZ
	if e != 0 {
		goto au
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+92))
	cQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	h = aZ
	i = a1
	l = cQ
d:
	if l == 0 {
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto r
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	ao = 240
	q = m.Env.PyList_New(m, int32(1))
	a = m.M
	if q == 0 {
		bw = h
		bx = i
		by = e
		bz = ao
		goto Q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bd + 1
av:
	cR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(cR))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[3])))
	C = Fn270(m, cT, b+60, -2147483647, P)
	a = m.M
	if C == P {
		v = h
		w = i
		x = q
		y = e
		R = ao
		z = P
		goto q
	}
	cU = m.Env.PyObject_SetItem(m, r, C, q)
	a = m.M
	if 0 <= cU {
		goto aw
	}
	v = h
	w = i
	x = q
	y = e
	R = ao
	z = C
q:
	bB = *(*int32)(unsafe.Add(a, uint32(o)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = t
	if S == 0 {
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bC {
		goto s
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bD
	if bD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	if d == 0 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto u
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if y == 0 {
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto v
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if v == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bL
	if bL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	if w == 0 {
		goto x
	}
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bM {
		goto x
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bN
	if bN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if x == 0 {
		goto y
	}
	bO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bO {
		goto y
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bP
	if bP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if z == 0 {
		goto z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bQ {
		goto z
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bR
	if bR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	bS = m.G1
	Fn268(m, bS+53427, R, bS+874)
	a = m.M
	D = 0
	goto N
H:
	if aE == 0 {
		goto ax
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if cx != 0 {
		cy = Fn325(m, r, k)
		a = m.M
		c = cy
		goto I
	}
ax:
	cz = Fn326(m, r, k)
	a = m.M
	c = cz
	goto I
R:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto a
S:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto a
	}
	aQ = c
	goto R
K:
	cF = m.Env.PyList_Append(m, c, n)
	a = m.M
	if 0 <= cF {
		goto i
	}
	goto S
ag:
	if 1073741823 < L {
		goto a
	}
	aN = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN == 0 {
		aQ = k
		goto R
	}
	goto a
ah:
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aK = 0
	O = m.Env.PyObject_VectorcallMethod(m, cE, b+56, int32(-2147483646), aK)
	a = m.M
	if O == aK {
		goto S
	}
	aL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto i
Q:
	bA = 0
	v = bw
	w = bx
	x = bA
	y = by
	R = bz
	z = bA
	goto q
o:
	bv = 0
	bw = bv
	bx = bv
	by = E
	bz = aS
	goto Q
at:
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+84))
	if -1 < cK {
		goto j
	}
	if -1 < aT {
		goto j
	}
	cL = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cL&1073741824 == 0 {
		goto j
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if cM&64 == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if ak == 0 {
		goto ay
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if aU < 1 {
		goto o
	}
	al = ak + 16
	aV = aU
az:
	cN = *(*int32)(unsafe.Add(a, uint32(al)))
	if cN == p {
		goto p
	}
	aW = aV + -1
	if aW == 0 {
		goto o
	}
	al = al + 4
	aV = aW
	goto az
j:
	cP = m.Env.PyErr_GivenExceptionMatches(m, u, p)
	a = m.M
	an = cP
	goto P
ay:
	am = u
aA:
	if am == 0 {
		goto aB
	}
	aX = *(*int32)(unsafe.Add(a, uint32(am)+128))
	if aX != p {
		am = aX
		goto aA
	}
	goto p
aB:
	cO = m.G30
	an = base.B2i32(p == cO)
	goto P
au:
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
aC:
	j = m.Env.PyException_GetTraceback(m, e)
	a = m.M
	if j == 0 {
		goto T
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a3 + 1
T:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a4 + 1
aD:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a5 + 1
aE:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+92))
	G = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = e
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto U
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	if j == 0 {
		h = g
		i = 0
		l = G
		goto d
	}
aF:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		h = g
		i = j
		l = G
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		h = g
		i = j
		l = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = g
	i = j
	l = G
	goto d
U:
	if j != 0 {
		goto aF
	}
	h = g
	i = 0
	l = G
	goto d
aw:
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		goto V
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	if bf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto W
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	if bh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	if h == 0 {
		goto A
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto A
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if e == 0 {
		goto B
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto B
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if i == 0 {
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto C
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	bo = *(*int32)(unsafe.Add(a, uint32(o)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = t
	if Q == 0 {
		goto D
	}
	bp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bq
	if bq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
D:
	if d == 0 {
		goto E
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto E
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	if f == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		goto b
	}
	goto M
	goto M
}
func Fn690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, b, g, bT, E, F, af, G, ag, H, ah, I, ai, J, aj, K int32
	var ak, L, al, N, bU, bV, bW, bX, am, bY, bZ, b0, b1, O, an, b2 int32
	var b3, P, ao, b4, b5, Q, ap, b6, b7, R, aq, ar, b8, as, b9, at int32
	var S, au, ca, av, cb, aw, T, cc, k, cd, ce, cf, l, ax, ay, U int32
	var az, V, aA, W, aB, X, aC, Y, aD, n, aE, aF, Z, aG, cg, aH int32
	var ch, aI, ci, cj, ck, cl, aa, aJ, cm, cn, ab, aK, co, cp, ac, aL int32
	var cq, cr, ad, aM, aN, cs, aO, ct, aP, ae, aQ, cu, aR, cv, aS, h int32
	var i, cw, aT, aU, aV, aW, aX, c, cx, aY, cy, d, cz, aZ, a0, a1 int32
	var cA, cB, cC, o, a2, a3, p, a4, a5, q, a6, a7, r, a8, a9, s int32
	var ba, bb, t, bc, bd, u, be, bf, bg, cD, bh, bi, cE, bj, cF, bk int32
	var cG, cH, bl, cI, bm, cJ, bn, cK, cL, bo, cM, bp, cN, bq, cO, cP int32
	var br, cQ, bs, cR, bt, cS, cT, bu, cU, bv, cV, bw, cW, cX, bx, by int32
	var bz, bA, e, bB, f, v, bC, bD, w, bE, bF, x, bG, bH, y, bI int32
	var bJ, z, bK, bL, A, bM, bN, B, bO, bP, C, bQ, bR, j int32
	var D, cY, cZ, c0, c1 int64
	_, _, _ = cf, cz, cC
	bS = m.G0
	b = bS - 144
	m.G0 = b
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	g = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bT
	cY = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c1
	if l3 == 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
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
		goto z
	case 6:
		goto A
	case 7:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 77850
	cz = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto L
	}
	aZ = d + 7019
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	if l2 < 1 {
		goto N
	}
	a0 = 7
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	if l2 < 1 {
		goto P
	}
	a1 = d + 26280
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a1
	cA = m.G26
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, d+98397, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if o == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	if a3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if p == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if q == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if r == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if s == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if t == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if u == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	bg = m.G1
	Fn508(m, bg+75420, 443, bg+2099)
	a = m.M
	j = 0
c:
	m.G0 = b + 144
	return j
B:
	bi = 0
	if bi <= bh {
		goto R
	}
	e = 457
a:
	bB = m.G1
	Fn508(m, bB+75420, e, bB+2099)
	a = m.M
	f = bi
C:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto n
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bG {
		goto o
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bH
	if bH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		goto q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if A == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bM {
		goto r
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bN
	if bN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if B == 0 {
		goto s
	}
	bO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bO {
		goto s
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bP
	if bP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if C == 0 {
		j = f
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bQ {
		j = f
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bR
	if bR != 0 {
		j = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	j = f
	goto c
S:
	cD = m.Env.PyObject_SetAttr(m, c, aT, aX)
	a = m.M
	bh = cD
	goto B
d:
	cw = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[13])))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cx)+76))
	if aY == 0 {
		goto S
	}
	cy = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aT, aX)
	a = m.M
	bh = cy
	goto B
t:
	switch l2 + -1 {
	case 0:
		aF = 0
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto T
	default:
		goto K
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if l == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
u:
	N = 0
	bU = m.G1
	bV = Fn641(m, l3, l1+l2<<2, b+64, N, b+112, l2, E, bU+77850, N)
	a = m.M
	if bV < N {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bW != 0 {
		goto U
	}
	bX = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < am {
		goto V
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = am + 1
V:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bZ
U:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b0 != 0 {
		goto W
	}
	b1 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[12])))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
W:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b2 != 0 {
		goto Y
	}
	b3 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[12])))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
Y:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if b4 != 0 {
		goto aa
	}
	b5 = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[12])))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
aa:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b6 != 0 {
		goto ac
	}
	b7 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[12])))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = R
ac:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ar != 0 {
		S = ar
		goto ae
	}
	b8 = m.G34
	as = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < as {
		goto af
	}
	b9 = m.G34
	*(*int32)(unsafe.Add(a, uint32(b9))) = as + 1
af:
	at = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = at
	S = at
ae:
	au = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if au != 0 {
		T = au
		goto ag
	}
	ca = m.G34
	av = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < av {
		goto ah
	}
	cb = m.G34
	*(*int32)(unsafe.Add(a, uint32(cb))) = av + 1
ah:
	aw = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aw
	T = aw
ag:
	if l2 != 0 {
		h = S
		i = T
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cc != 0 {
		h = S
		i = T
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 99017
	cd = m.G26
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, k+98397, b+32)
	a = m.M
	goto e
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto u
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	goto v
x:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aj {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aj + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	goto w
y:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	goto x
z:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	goto y
A:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	goto z
J:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < af {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = af + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = F
	goto A
D:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aG {
		aH = aF
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG + 1
	cg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aH = cg
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	if aH != 0 {
		goto aq
	}
	ch = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aI {
		goto ar
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = aI + 1
ar:
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cj
aq:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ck != 0 {
		goto as
	}
	cl = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[12])))
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aJ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
as:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cm != 0 {
		goto au
	}
	cn = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[12])))
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aK {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aK + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ab
au:
	co = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if co != 0 {
		goto aw
	}
	cp = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[12])))
	aL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aL {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aL + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ac
aw:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cq != 0 {
		goto ay
	}
	cr = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[12])))
	aM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aM {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aM + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ad
ay:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aN != 0 {
		ae = aN
		goto aA
	}
	cs = m.G34
	aO = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aO {
		goto aB
	}
	ct = m.G34
	*(*int32)(unsafe.Add(a, uint32(ct))) = aO + 1
aB:
	aP = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP
	ae = aP
aA:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aQ != 0 {
		h = ae
		i = aQ
		goto d
	}
	cu = m.G34
	aR = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aR {
		goto aC
	}
	cv = m.G34
	*(*int32)(unsafe.Add(a, uint32(cv))) = aR + 1
aC:
	aS = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	h = ae
	i = aS
	goto d
E:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aE + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	aF = n
	goto D
F:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aD {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aD + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	goto E
G:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aC {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aC + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	goto F
H:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aB {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aB + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	goto G
I:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aA {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aA + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	goto H
T:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	goto I
L:
	aZ = d + 7679
	goto M
N:
	a0 = 1
	goto O
P:
	a1 = d + 99017
	goto Q
R:
	cE = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[14])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cF)+76))
	if bk == 0 {
		goto aJ
	}
	cG = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, bj, aW)
	a = m.M
	bl = cG
aK:
	if 0 <= bl {
		goto aL
	}
	e = 458
	goto a
aJ:
	cH = m.Env.PyObject_SetAttr(m, c, bj, aW)
	a = m.M
	bl = cH
	goto aK
aL:
	cI = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[15])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cJ)+76))
	if bn == 0 {
		goto aM
	}
	cK = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, c, bm, aV)
	a = m.M
	bo = cK
aN:
	if 0 <= bo {
		goto aO
	}
	e = 459
	goto a
aM:
	cL = m.Env.PyObject_SetAttr(m, c, bm, aV)
	a = m.M
	bo = cL
	goto aN
aO:
	cM = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[16])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if bq == 0 {
		goto aP
	}
	cO = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, c, bp, aU)
	a = m.M
	br = cO
aQ:
	if 0 <= br {
		goto aR
	}
	e = 460
	goto a
aP:
	cP = m.Env.PyObject_SetAttr(m, c, bp, aU)
	a = m.M
	br = cP
	goto aQ
aR:
	cQ = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[17])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(cR)+76))
	if bt == 0 {
		goto aS
	}
	cS = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, c, bs, h)
	a = m.M
	bu = cS
aT:
	if 0 <= bu {
		goto aU
	}
	e = 461
	goto a
aS:
	cT = m.Env.PyObject_SetAttr(m, c, bs, h)
	a = m.M
	bu = cT
	goto aT
aU:
	cU = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[18])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(cV)+76))
	if bw == 0 {
		goto aV
	}
	cW = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, c, bv, i)
	a = m.M
	bx = cW
aW:
	if 0 <= bx {
		goto aX
	}
	e = 462
	goto a
aV:
	cX = m.Env.PyObject_SetAttr(m, c, bv, i)
	a = m.M
	bx = cX
	goto aW
aX:
	by = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < bz {
		f = by
		goto C
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz + 1
	f = bA
	goto C
}
func Fn1310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	db = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[19])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 6170
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 99017
	cp = m.G26
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, P+98397, b+48)
	a = m.M
a:
	cf = m.G1
	Fn1009(m, cf+6143, 1196, cf+2354)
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
	Fn1009(m, ca+6143, 1208, ca+2354)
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
	Fn1009(m, b7+6143, 1208, b7+2354)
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
	c6 = Fn1263(m)
	a = m.M
	if c6 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	c7 = m.G1
	c8 = m.G39
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, c7+49410, b+32)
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
	Fn1009(m, bP+6143, H, bP+2354)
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
	V = Fn1001(m, F, bF, bG)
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
	Fn1009(m, bA+6143, 1208, bA+2354)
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
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cy
	c = Fn1001(m, w, aH, aI)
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
	cz = m.G16
	if aN == cz {
		goto ab
	}
	cA = m.G22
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
	cQ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[20])))
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[23])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	f = Fn1001(m, D, bo, bp)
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
	cZ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[20])))
	ao = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[25])))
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
	cs = m.G8
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aB, ct)
	a = m.M
	if cu == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aC = Fn1012(m, ae)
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
	cn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[20])))
	ae = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[21])))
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
	cj = Fn1155(m, l3, l1+l2<<2, b+112, ad, b+108, l2, ab, ci+6170, ad)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N + 6170
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N + 99017
	ck = m.G26
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, N+98397, b+80)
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
	ar = cK + 26280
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
	cE = m.G39
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, cD+98481, b)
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
	aW = 26280
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV + aW
	cH = m.G39
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, aV+49410, b+16)
	a = m.M
	goto e
aw:
	aW = 99017
	goto ax
ar:
	cM = m.G1
	r = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if r == 0 {
		ar = cM + 99017
		Y = a7
		as = 1
		goto j
	}
	cN = m.G1
	B = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if B == 0 {
		ar = cN + 26280
		Y = r
		as = 2
		goto j
	}
	cO = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	cP = Fn1266(m, cO, 3)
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
	cS = m.G8
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, bi, cT)
	a = m.M
	if cU == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bj = Fn1012(m, al)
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
	c1 = m.G8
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
	bz = Fn1012(m, ao)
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
func Fn1311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	db = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[19])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 8741
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 99017
	cp = m.G26
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, P+98397, b+48)
	a = m.M
a:
	cf = m.G1
	Fn1009(m, cf+8714, 1213, cf+2354)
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
	Fn1009(m, ca+8714, 1223, ca+2354)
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
	Fn1009(m, b7+8714, 1223, b7+2354)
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
	c6 = Fn1263(m)
	a = m.M
	if c6 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	c7 = m.G1
	c8 = m.G39
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, c7+49410, b+32)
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
	Fn1009(m, bP+8714, H, bP+2354)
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
	V = Fn1001(m, F, bF, bG)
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
	Fn1009(m, bA+8714, 1223, bA+2354)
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
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cy
	c = Fn1001(m, w, aH, aI)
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
	cz = m.G16
	if aN == cz {
		goto ab
	}
	cA = m.G22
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
	cQ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[20])))
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[27])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	f = Fn1001(m, D, bo, bp)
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
	cZ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[20])))
	ao = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[25])))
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
	cs = m.G8
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aB, ct)
	a = m.M
	if cu == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aC = Fn1012(m, ae)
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
	cn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[20])))
	ae = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[21])))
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
	cj = Fn1155(m, l3, l1+l2<<2, b+112, ad, b+108, l2, ab, ci+8741, ad)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N + 8741
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N + 99017
	ck = m.G26
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, N+98397, b+80)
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
	ar = cK + 26280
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
	cE = m.G39
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, cD+98481, b)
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
	aW = 26280
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV + aW
	cH = m.G39
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, aV+49410, b+16)
	a = m.M
	goto e
aw:
	aW = 99017
	goto ax
ar:
	cM = m.G1
	r = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if r == 0 {
		ar = cM + 99017
		Y = a7
		as = 1
		goto j
	}
	cN = m.G1
	B = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if B == 0 {
		ar = cN + 26280
		Y = r
		as = 2
		goto j
	}
	cO = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	cP = Fn1266(m, cO, 3)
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
	cS = m.G8
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, bi, cT)
	a = m.M
	if cU == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bj = Fn1012(m, al)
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
	c1 = m.G8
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
	bz = Fn1012(m, ao)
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
func Fn1478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, h, s, H, k, t, I, u, v, b, J, K, L, N, O, i int32
	var w, x, P, e, l, y, n, z, A, B, C, f, D, o, p, q int32
	var Q, R, r, E, S, T, c, U, V, g, F, j int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	h = 1
	if l0 == l1 {
		c = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G12
	if s != H {
		goto g
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto h
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ge(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
b:
	return int32(uint32(j^-1) >> 31)
d:
	if g != 0 {
		goto i
	}
	return 1
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = U - V
	goto d
a:
	return c
e:
	S = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	T = Fn1480(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G11
	if s != P {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto k
	}
	f = int32(uint32(e) >> 3)
l:
	if f == 0 {
		c = h
		goto a
	}
	if f == 1 {
		goto j
	}
	D = f<<2 + 8
	o = l0 + D
	p = l1 + D
	q = f
m:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Q - R
	if uint32(q) < 2 {
		g = r
		goto d
	}
	E = -4
	if r == 0 {
		o = o + E
		p = p + E
		q = q + -1
		goto m
	}
	g = r
	goto d
h:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto n
	}
	if base.F64_ge(d, float64(0)) == 0 {
		goto c
	}
	c = h
	goto a
n:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto o
	}
	v = 1
	if uint32(v) < uint32(u) {
		c = v
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		goto c
	}
p:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if b != 0 {
		goto q
	}
	return -1
o:
	if u == 0 {
		goto c
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		c = h
		goto a
	}
	goto p
q:
	J = m.G33
	if b == J {
		goto f
	}
	K = m.G34
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto r
	}
f:
	N = m.G33
	i = base.B2i32(b == N)
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = i
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return i
r:
	O = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	i = O
	goto s
k:
	y = 3
	n = e & y
	z = l & y
	if !(uint32(n) <= uint32(z)) {
		j = -1
		goto b
	}
	if !(uint32(z) <= uint32(n)) {
		j = 1
		goto b
	}
	A = 3
	B = int32(uint32(e) >> (uint(A) % 32))
	C = (B - int32(uint32(l)>>(uint(A)%32))) * (1 - n)
	if C != 0 {
		j = C
		goto b
	}
	f = B
	goto l
i:
	if e&2 != 0 {
		goto t
	}
	F = g
u:
	j = F
	goto b
t:
	F = 0 - g
	goto u
}
func Fn2966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c7 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[29])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 70030
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 26280
	b9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Q
	}
	aw = v + 7019
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 2 {
		goto S
	}
	ax = 3
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	ca = m.G26
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, v+98397, b)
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
	Fn2814(m, bZ+70008, 343, bZ+3024)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 70030
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 26280
	c4 = m.G26
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, L+98397, b+32)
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
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[30])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[32])))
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
	Fn2814(m, bH+70008, f, bH+3024)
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
	b2 = Fn2916(m, l3, l1+l2<<2, b+64, V, b+80, l2, R, b1+70030, V)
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
	aw = v + 7679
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
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[33])))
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
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[31])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[31])))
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
	cm = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[34])))
	ac = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[35])))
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
	co = m.G8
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
	aH = Fn2817(m, ac)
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
	cr = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[34])))
	ad = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[35])))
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
	aV = Fn2806(m, y, aT, aU)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[36])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[30])))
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
	ct = m.G8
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
	aO = Fn2817(m, ad)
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
	bp = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[32])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[38])))
	cM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cM)+64))
	if bg == 0 {
		goto aK
	}
	cN = m.G1
	cO = m.Env.Py_EnterRecursiveCall(m, cN+12836)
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
	cR = m.G28
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	m.Env.PyErr_SetString(m, cS, cQ+47128)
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
	bl = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[32])))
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
func Fn3042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dF = *(*int64)(unsafe.Add(a, uint32(cG)+uint32(_consts[39])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 9139
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N + 99017
	cM = m.G26
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, N+98397, b+48)
	a = m.M
a:
	cE = m.G1
	Fn2814(m, cE+9116, 1206, cE+3024)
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
	Fn2814(m, cB+9116, B, cB+3024)
	a = m.M
	C = aI
	goto i
X:
	cP = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[40])))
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
	cI = Fn2916(m, l3, l1+l2<<2, b+104, ak, b+100, l2, ai, cH+9139, ak)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K + 9139
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K + 99017
	cJ = m.G26
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, K+98397, b+80)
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
	cY = m.G22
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
	dd = m.G16
	if bk == dd {
		goto ah
	}
	de = m.G22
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
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[41])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[43])))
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
	du = m.G33
	if o == du {
		goto J
	}
	dv = m.G34
	if o == dv {
		goto J
	}
	dw = m.G5
	if o != dw {
		goto an
	}
J:
	dx = m.G33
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
	cT = m.G22
	if aP == cT {
		goto at
	}
	cU = m.G16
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
	dB = Fn2951(m)
	a = m.M
	if dB != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b6
	b9 = m.G1
	if s != 0 {
		goto ay
	}
	ca = 26280
az:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9 + ca
	dC = m.G39
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, b9+49410, b+32)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[40])))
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
	be = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[32])))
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
	c0 = m.G37
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = Fn2838(m, a2, c1)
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
	dh = m.G39
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, dg+98481, b)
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
	bs = 26280
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = br + bs
	dk = m.G39
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, br+49410, b+16)
	a = m.M
	W = au
	goto h
aL:
	bs = 99017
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
	dp = Fn2950(m, do, 2)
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
	ca = 99017
	goto az
}
func Fn3245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cz = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cz
	dD = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 56717
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V + 26280
	cC = m.G26
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, V+98397, b+80)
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
	Fn3147(m, cx+56600, 124, cx+954)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah + 56717
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah + 26280
	dA = m.G26
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, ah+98397, b+112)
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
	l = Fn3241(m, au, at, at)
	a = m.M
	if l != 0 {
		goto U
	}
	aR = m.G1
	Fn3147(m, aR+56600, 133, aR+954)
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
	cG = Fn3231(m, l3, aH, b+136, ap, b+152, l2, U, cF+56717, ap)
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
	cB = Fn3231(m, l3, aH, b+136, am, b+152, l2, U, cA+56717, am)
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
	aS = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[46])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[47])))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cR)+64))
	if aX == 0 {
		goto af
	}
	av = 133
	cS = m.G1
	cT = m.Env.Py_EnterRecursiveCall(m, cS+12836)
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
	Fn3147(m, ck+56600, aE, ck+954)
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
	Fn3147(m, cd+56600, 133, cd+954)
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
	cY = m.G16
	if a4 == cY {
		goto aj
	}
	cZ = m.G22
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
	de = m.G26
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, dd+62991, b)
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
	cW = m.G28
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	m.Env.PyErr_SetString(m, cX, cV+47128)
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
	dw = Fn3247(m)
	a = m.M
	if dw != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	b0 = m.G1
	if n != 0 {
		goto ar
	}
	b1 = 26280
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0 + b1
	dx = m.G39
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, b0+49410, b+64)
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
	c2 = m.G39
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, c1+98481, b+32)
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
	bc = 26280
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb + bc
	c5 = m.G39
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, bb+49410, b+48)
	a = m.M
	I = ay
	J = c
	goto c
ax:
	bc = 99017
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
	da = Fn3246(m, c9)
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
	Fn3147(m, bW+56600, bV, bW+954)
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[48])))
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
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[49])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[51])))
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
	do = m.G15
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
	dq = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[53])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ds
	dt = m.G26
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, bT+26051, b+16)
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
	b1 = 99017
	goto as
}
func Fn6402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ck, b, cl, e, cm, at, cn, co, cp, cq, au, aa, cr, av, cs, ct int32
	var g, aw, ax, ay, cu, cv, az, aA, ab, aB, aC, aD, aE, cw, ac, cx int32
	var x, aF, aG, cy, cz, cA, aH, j, cB, cC, ad, ae, aI, aJ, aK, aL int32
	var y, aM, u, aN, cD, d, aO, aP, aQ, aR, aS, cE, cF, aT, aU, K int32
	var aV, cG, aW, af, aX, aY, z, cH, cI, cJ, cK, aZ, a0, a1, cL, cM int32
	var cN, L, a2, ag, a3, a4, a5, ah, A, B, a6, a7, f, a8, a9, cO int32
	var ai, n, C, cP, cQ, ba, bb, bc, bd, be, D, E, F, cR, cS, cT int32
	var cU, bf, bg, G, cV, cW, cX, cY, bh, bi, H, cZ, c0, c1, c2, bj int32
	var bk, N, bl, bm, c3, c4, v, c5, bn, aj, c6, bo, c7, c8, h, c9 int32
	var da, db, dc, bp, dd, de, bq, br, bs, df, bt, ak, dg, bu, dh, di int32
	var i, dj, dk, dl, dm, bv, dn, do, o, dp, dq, al, am, bw, bx, by int32
	var bz, w, bA, bB, O, dr, ds, dt, p, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, P, bO, an, du, dv, I, Q, ao, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, R, bX, ap, dw, dx, J, S, aq, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, dy, b8, b9, dz, dA, dB, T, U, V int32
	var ar, W, X, Y, Z, ca, cb, q, r, s, cc, cd, ce, cf, k, l int32
	var cg, ch, c, as, dC, ci, t, cj int32
	_, _, _ = cK, cN, dB
	ck = m.G0
	b = ck - 64
	m.G0 = b
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if cl != 0 {
		cj = 0
		goto J
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cm = m.G5
	if l2 == cm {
		goto K
	}
	at = 305
	if l2 == 0 {
		c = at
		goto a
	}
	cn = m.G1
	co = m.G26
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	m.Env.PyErr_SetString(m, cp, cn+60006)
	a = m.M
	c = at
a:
	as = 0
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dC == as {
		t = as
		goto c
	}
	ci = m.G1
	Fn6391(m)
	a = m.M
	Fn6274(m, ci+85870, c, ci+2582)
	a = m.M
	t = as
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6286(m, l0)
	a = m.M
	cj = t
J:
	m.G0 = b + 64
	return cj
K:
	cq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[54])))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if av == 0 {
		goto L
	}
	cs = m.T0[av].(func(*base.Module, int32, int32) int32)(m, aa, au)
	a = m.M
	g = cs
M:
	aw = 308
	if g == 0 {
		c = aw
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
N:
	ay = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	az = m.Env.PyObject_VectorcallMethod(m, cv, b+52, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto f
	}
	ab = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		aC = ab
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB
O:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if az == 0 {
		c = aw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az
	aE = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[57])))
	ac = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[58])))
	cx = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cw, ac, cx)
	a = m.M
	if x == 0 {
		goto P
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		j = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aF + 1
	j = x
k:
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cC = m.G32
	if cB == cC {
		goto Q
	}
	y = j
	aM = b + 56
	u = 0
	aN = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cD
	d = Fn6278(m, y, aM, aN)
	a = m.M
	if u == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if d != 0 {
		goto S
	}
	c = 309
	goto a
L:
	ct = m.Env.PyObject_GetAttr(m, aa, au)
	a = m.M
	g = ct
	goto M
P:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto m
	}
	cy = m.G8
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aG, cz)
	a = m.M
	if cA != 0 {
		goto T
	}
	c = 309
	goto a
m:
	aH = Fn6277(m, ac)
	a = m.M
	if aH != 0 {
		j = aH
		goto k
	}
	c = 309
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aI {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aI + 1
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
V:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	y = ad
	aM = b + 52
	u = ae
	aN = 2
	goto R
S:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G16
	if aS == cE {
		goto W
	}
	cF = m.G22
	if aS != cF {
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aT != 2 {
		z = aT
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aV {
		aW = aU
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aV + 1
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = cG
Y:
	af = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if aX <= 1073741823 {
		a4 = K
		a5 = aX
		ah = af
		goto p
	}
	A = K
	B = af
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		D = A
		E = B
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 == 0 {
		bc = A
		bd = d
		be = B
		goto r
	}
	D = A
	E = B
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cR = m.G33
	if F == cR {
		goto s
	}
	cS = m.G34
	if F == cS {
		goto s
	}
	cT = m.G5
	if F != cT {
		goto Z
	}
s:
	cU = m.G33
	bg = base.B2i32(F == cU)
aa:
	if bg == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cV = m.G33
	if G == cV {
		goto t
	}
	cW = m.G34
	if G == cW {
		goto t
	}
	cX = m.G5
	if G != cX {
		goto ab
	}
t:
	cY = m.G33
	bi = base.B2i32(G == cY)
ac:
	if bi == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cZ = m.G33
	if H == cZ {
		goto u
	}
	c0 = m.G34
	if H == c0 {
		goto u
	}
	c1 = m.G5
	if H != c1 {
		goto ad
	}
u:
	c2 = m.G33
	bk = base.B2i32(H == c2)
ae:
	if bk == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bl + 1
af:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[59])))
	v = m.Env.PyObject_VectorcallMethod(m, c4, b+52, int32(-2147483647), bm)
	a = m.M
	Fn6256(m, N)
	a = m.M
	if v != 0 {
		goto ag
	}
	c = 315
	goto a
b:
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cg {
		c = l
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = l
	goto a
e:
	if r == 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	if s == 0 {
		c = q
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		c = q
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = q
	goto a
v:
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		q = X
		r = Y
		s = Z
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	if cb != 0 {
		q = X
		r = Y
		s = Z
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	q = X
	r = Y
	s = Z
	goto e
j:
	ar = 0
	if T == ar {
		q = U
		r = V
		s = ar
		goto e
	}
	W = T
	X = U
	Y = V
	Z = ar
	goto v
w:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto x
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	b6 = 309
	b7 = 0
	dy = Fn6390(m)
	a = m.M
	if dy != 0 {
		T = n
		U = b6
		V = b7
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	b8 = m.G1
	if n != 0 {
		goto ah
	}
	b9 = 26280
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b8 + b9
	dz = m.G39
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, b8+49410, b+32)
	a = m.M
	T = n
	U = b6
	V = b7
	goto j
r:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	D = bc
	E = be
	goto d
X:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto aj
	}
	k = d
	l = 309
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(ah))) = a5 + 1
	A = a4
	B = ah
	goto q
ak:
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a2 + 1
al:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741824 <= a3 {
		A = L
		B = ag
		goto q
	}
	a4 = L
	a5 = a3
	ah = ag
	goto p
o:
	if z < 3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cH = m.G1
	cI = m.G39
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, cH+98481, b)
	a = m.M
	k = d
	l = 309
	goto b
W:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aY == 2 {
		goto ak
	}
	z = aY
	goto o
am:
	aZ = 309
	if z < 0 {
		k = d
		l = aZ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	a0 = m.G1
	if z == 1 {
		goto an
	}
	a1 = 26280
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0 + a1
	cL = m.G39
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, a0+49410, b+16)
	a = m.M
	k = d
	l = aZ
	goto b
an:
	a1 = 99017
	goto ao
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(cO)+112))
	n = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if n == 0 {
		b3 = 0
		goto w
	}
	C = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if C == 0 {
		b3 = 1
		goto w
	}
	cP = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cQ = Fn6389(m, cP, 2)
	a = m.M
	if !(0 <= cQ) {
		W = n
		X = 309
		Y = C
		Z = f
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		D = n
		E = C
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		D = n
		E = C
		goto d
	}
	bc = n
	bd = f
	be = C
	goto r
Z:
	bf = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if 0 <= bf {
		bg = bf
		goto aa
	}
	c = 310
	goto a
z:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto A
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if bU == 0 {
		goto ap
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bX + 1
aq:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[60])))
	J = m.Env.PyObject_VectorcallMethod(m, dx, b+52, int32(-2147483647), ap)
	a = m.M
	Fn6256(m, R)
	a = m.M
	S = 312
	if J == ap {
		c = S
		goto a
	}
	aq = 0
	Fn6306(m, J, aq, aq, aq)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bY {
		c = S
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bZ
	if bZ != 0 {
		c = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = S
	goto a
ag:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[61])))
	bq = Fn6399(m, v, de)
	a = m.M
	if 0 <= bq {
		goto ar
	}
	k = v
	l = 315
	goto b
h:
	c5 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[62])))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bo == 0 {
		goto as
	}
	c7 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, aj, bn)
	a = m.M
	h = c7
at:
	if h != 0 {
		goto au
	}
	c = 311
	goto a
ab:
	bh = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if 0 <= bh {
		bi = bh
		goto ac
	}
	c = 310
	goto a
ad:
	bj = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if 0 <= bj {
		bk = bj
		goto ae
	}
	c = 310
	goto a
as:
	c8 = m.Env.PyObject_GetAttr(m, aj, bn)
	a = m.M
	h = c8
	goto at
au:
	c9 = m.G33
	if h == c9 {
		goto B
	}
	da = m.G34
	if h == da {
		goto B
	}
	db = m.G5
	if h != db {
		goto av
	}
B:
	dc = m.G33
	bU = base.B2i32(h == dc)
	goto z
av:
	bp = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bp {
		bU = bp
		goto z
	}
	k = h
	l = 311
	goto b
ar:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto C
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if bq == 0 {
		goto aw
	}
	df = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[62])))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bu == 0 {
		goto ax
	}
	dh = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, ak, bt)
	a = m.M
	i = dh
ay:
	if i != 0 {
		goto az
	}
	c = 316
	goto a
D:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto E
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if bL == 0 {
		goto aA
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bO + 1
aB:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[60])))
	I = m.Env.PyObject_VectorcallMethod(m, dv, b+52, int32(-2147483647), an)
	a = m.M
	Fn6256(m, P)
	a = m.M
	Q = 317
	if I == an {
		c = Q
		goto a
	}
	ao = 0
	Fn6306(m, I, ao, ao, ao)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bP {
		c = Q
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	if bQ != 0 {
		c = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = Q
	goto a
aw:
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[63])))
	o = Fn6268(m, do)
	a = m.M
	if o != 0 {
		goto aC
	}
	c = 320
	goto a
ax:
	di = m.Env.PyObject_GetAttr(m, ak, bt)
	a = m.M
	i = di
	goto ay
az:
	dj = m.G33
	if i == dj {
		goto F
	}
	dk = m.G34
	if i == dk {
		goto F
	}
	dl = m.G5
	if i != dl {
		goto aD
	}
F:
	dm = m.G33
	bL = base.B2i32(i == dm)
	goto D
aD:
	bv = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bv {
		bL = bv
		goto D
	}
	k = i
	l = 316
	goto b
aC:
	dp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dq = m.G32
	if dp == dq {
		goto aE
	}
	w = o
	bA = b + 56
	bB = -2147483648
	O = 0
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	dr = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ds
	dt = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[64])))
	if p == 0 {
		bJ = w
		bK = O
		goto aG
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bC + 1
aH:
	bD = m.Env.PyObject_Vectorcall(m, w, bA, bB, p)
	a = m.M
	Fn6256(m, O)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bG {
		goto H
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bH
	if bH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	if bD != 0 {
		t = bD
		goto c
	}
	bI = 0
	bJ = bI
	bK = bI
aG:
	T = bJ
	U = 320
	V = bK
	goto j
aE:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bx {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bx + 1
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	w = al
	bA = b + 52
	bB = 1
	O = am
	goto aF
aA:
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
		t = bR
		goto c
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	t = bT
	goto c
ap:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		t = b0
		goto c
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 + 1
	t = b2
	goto c
ah:
	b9 = 99017
	goto ai
}
func Fn6405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ck, b, cl, e, cm, at, cn, co, cp, cq, au, aa, cr, av, cs, ct int32
	var g, aw, ax, ay, cu, cv, az, aA, ab, aB, aC, aD, aE, cw, ac, cx int32
	var x, aF, aG, cy, cz, cA, aH, j, cB, cC, ad, ae, aI, aJ, aK, aL int32
	var y, aM, u, aN, cD, d, aO, aP, aQ, aR, aS, cE, cF, aT, aU, K int32
	var aV, cG, aW, af, aX, aY, z, cH, cI, cJ, cK, aZ, a0, a1, cL, cM int32
	var cN, L, a2, ag, a3, a4, a5, ah, A, B, a6, a7, f, a8, a9, cO int32
	var ai, n, C, cP, cQ, ba, bb, bc, bd, be, D, E, F, cR, cS, cT int32
	var cU, bf, bg, G, cV, cW, cX, cY, bh, bi, H, cZ, c0, c1, c2, bj int32
	var bk, N, bl, bm, c3, c4, v, c5, bn, aj, c6, bo, c7, c8, h, c9 int32
	var da, db, dc, bp, dd, de, bq, br, bs, df, bt, ak, dg, bu, dh, di int32
	var i, dj, dk, dl, dm, bv, dn, do, o, dp, dq, al, am, bw, bx, by int32
	var bz, w, bA, bB, O, dr, ds, dt, p, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, P, bO, an, du, dv, I, Q, ao, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, R, bX, ap, dw, dx, J, S, aq, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, dy, b8, b9, dz, dA, dB, T, U, V int32
	var ar, W, X, Y, Z, ca, cb, q, r, s, cc, cd, ce, cf, k, l int32
	var cg, ch, c, as, dC, ci, t, cj int32
	_, _, _ = cK, cN, dB
	ck = m.G0
	b = ck - 64
	m.G0 = b
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if cl != 0 {
		cj = 0
		goto J
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cm = m.G5
	if l2 == cm {
		goto K
	}
	at = 408
	if l2 == 0 {
		c = at
		goto a
	}
	cn = m.G1
	co = m.G26
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	m.Env.PyErr_SetString(m, cp, cn+60006)
	a = m.M
	c = at
a:
	as = 0
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dC == as {
		t = as
		goto c
	}
	ci = m.G1
	Fn6391(m)
	a = m.M
	Fn6274(m, ci+85870, c, ci+2582)
	a = m.M
	t = as
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6286(m, l0)
	a = m.M
	cj = t
J:
	m.G0 = b + 64
	return cj
K:
	cq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[54])))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if av == 0 {
		goto L
	}
	cs = m.T0[av].(func(*base.Module, int32, int32) int32)(m, aa, au)
	a = m.M
	g = cs
M:
	aw = 411
	if g == 0 {
		c = aw
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
N:
	ay = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	az = m.Env.PyObject_VectorcallMethod(m, cv, b+52, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto f
	}
	ab = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		aC = ab
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB
O:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if az == 0 {
		c = aw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az
	aE = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[57])))
	ac = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[58])))
	cx = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cw, ac, cx)
	a = m.M
	if x == 0 {
		goto P
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		j = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aF + 1
	j = x
k:
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cC = m.G32
	if cB == cC {
		goto Q
	}
	y = j
	aM = b + 56
	u = 0
	aN = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cD
	d = Fn6278(m, y, aM, aN)
	a = m.M
	if u == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto l
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if d != 0 {
		goto S
	}
	c = 412
	goto a
L:
	ct = m.Env.PyObject_GetAttr(m, aa, au)
	a = m.M
	g = ct
	goto M
P:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto m
	}
	cy = m.G8
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aG, cz)
	a = m.M
	if cA != 0 {
		goto T
	}
	c = 412
	goto a
m:
	aH = Fn6277(m, ac)
	a = m.M
	if aH != 0 {
		j = aH
		goto k
	}
	c = 412
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aI {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aI + 1
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
V:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	y = ad
	aM = b + 52
	u = ae
	aN = 2
	goto R
S:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G16
	if aS == cE {
		goto W
	}
	cF = m.G22
	if aS != cF {
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aT != 2 {
		z = aT
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aV {
		aW = aU
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aV + 1
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = cG
Y:
	af = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if aX <= 1073741823 {
		a4 = K
		a5 = aX
		ah = af
		goto p
	}
	A = K
	B = af
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		D = A
		E = B
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 == 0 {
		bc = A
		bd = d
		be = B
		goto r
	}
	D = A
	E = B
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cR = m.G33
	if F == cR {
		goto s
	}
	cS = m.G34
	if F == cS {
		goto s
	}
	cT = m.G5
	if F != cT {
		goto Z
	}
s:
	cU = m.G33
	bg = base.B2i32(F == cU)
aa:
	if bg == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cV = m.G33
	if G == cV {
		goto t
	}
	cW = m.G34
	if G == cW {
		goto t
	}
	cX = m.G5
	if G != cX {
		goto ab
	}
t:
	cY = m.G33
	bi = base.B2i32(G == cY)
ac:
	if bi == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cZ = m.G33
	if H == cZ {
		goto u
	}
	c0 = m.G34
	if H == c0 {
		goto u
	}
	c1 = m.G5
	if H != c1 {
		goto ad
	}
u:
	c2 = m.G33
	bk = base.B2i32(H == c2)
ae:
	if bk == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bl + 1
af:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[59])))
	v = m.Env.PyObject_VectorcallMethod(m, c4, b+52, int32(-2147483647), bm)
	a = m.M
	Fn6256(m, N)
	a = m.M
	if v != 0 {
		goto ag
	}
	c = 418
	goto a
b:
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cg {
		c = l
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = l
	goto a
e:
	if r == 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	if s == 0 {
		c = q
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		c = q
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = q
	goto a
v:
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		q = X
		r = Y
		s = Z
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	if cb != 0 {
		q = X
		r = Y
		s = Z
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	q = X
	r = Y
	s = Z
	goto e
j:
	ar = 0
	if T == ar {
		q = U
		r = V
		s = ar
		goto e
	}
	W = T
	X = U
	Y = V
	Z = ar
	goto v
w:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto x
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	b6 = 412
	b7 = 0
	dy = Fn6390(m)
	a = m.M
	if dy != 0 {
		T = n
		U = b6
		V = b7
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	b8 = m.G1
	if n != 0 {
		goto ah
	}
	b9 = 26280
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b8 + b9
	dz = m.G39
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, b8+49410, b+32)
	a = m.M
	T = n
	U = b6
	V = b7
	goto j
r:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	D = bc
	E = be
	goto d
X:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto aj
	}
	k = d
	l = 412
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(ah))) = a5 + 1
	A = a4
	B = ah
	goto q
ak:
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a2 + 1
al:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741824 <= a3 {
		A = L
		B = ag
		goto q
	}
	a4 = L
	a5 = a3
	ah = ag
	goto p
o:
	if z < 3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cH = m.G1
	cI = m.G39
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, cH+98481, b)
	a = m.M
	k = d
	l = 412
	goto b
W:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aY == 2 {
		goto ak
	}
	z = aY
	goto o
am:
	aZ = 412
	if z < 0 {
		k = d
		l = aZ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	a0 = m.G1
	if z == 1 {
		goto an
	}
	a1 = 26280
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0 + a1
	cL = m.G39
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, a0+49410, b+16)
	a = m.M
	k = d
	l = aZ
	goto b
an:
	a1 = 99017
	goto ao
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(cO)+112))
	n = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if n == 0 {
		b3 = 0
		goto w
	}
	C = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if C == 0 {
		b3 = 1
		goto w
	}
	cP = m.T0[ai].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cQ = Fn6389(m, cP, 2)
	a = m.M
	if !(0 <= cQ) {
		W = n
		X = 412
		Y = C
		Z = f
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		D = n
		E = C
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		D = n
		E = C
		goto d
	}
	bc = n
	bd = f
	be = C
	goto r
Z:
	bf = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if 0 <= bf {
		bg = bf
		goto aa
	}
	c = 413
	goto a
z:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto A
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if bU == 0 {
		goto ap
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bX + 1
aq:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[60])))
	J = m.Env.PyObject_VectorcallMethod(m, dx, b+52, int32(-2147483647), ap)
	a = m.M
	Fn6256(m, R)
	a = m.M
	S = 415
	if J == ap {
		c = S
		goto a
	}
	aq = 0
	Fn6306(m, J, aq, aq, aq)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bY {
		c = S
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bZ
	if bZ != 0 {
		c = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = S
	goto a
ag:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[65])))
	bq = Fn6399(m, v, de)
	a = m.M
	if 0 <= bq {
		goto ar
	}
	k = v
	l = 418
	goto b
h:
	c5 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[62])))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bo == 0 {
		goto as
	}
	c7 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, aj, bn)
	a = m.M
	h = c7
at:
	if h != 0 {
		goto au
	}
	c = 414
	goto a
ab:
	bh = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if 0 <= bh {
		bi = bh
		goto ac
	}
	c = 413
	goto a
ad:
	bj = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if 0 <= bj {
		bk = bj
		goto ae
	}
	c = 413
	goto a
as:
	c8 = m.Env.PyObject_GetAttr(m, aj, bn)
	a = m.M
	h = c8
	goto at
au:
	c9 = m.G33
	if h == c9 {
		goto B
	}
	da = m.G34
	if h == da {
		goto B
	}
	db = m.G5
	if h != db {
		goto av
	}
B:
	dc = m.G33
	bU = base.B2i32(h == dc)
	goto z
av:
	bp = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bp {
		bU = bp
		goto z
	}
	k = h
	l = 414
	goto b
ar:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto C
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if bq == 0 {
		goto aw
	}
	df = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[62])))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bu == 0 {
		goto ax
	}
	dh = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, ak, bt)
	a = m.M
	i = dh
ay:
	if i != 0 {
		goto az
	}
	c = 419
	goto a
D:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto E
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if bL == 0 {
		goto aA
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bO + 1
aB:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[60])))
	I = m.Env.PyObject_VectorcallMethod(m, dv, b+52, int32(-2147483647), an)
	a = m.M
	Fn6256(m, P)
	a = m.M
	Q = 420
	if I == an {
		c = Q
		goto a
	}
	ao = 0
	Fn6306(m, I, ao, ao, ao)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bP {
		c = Q
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	if bQ != 0 {
		c = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = Q
	goto a
aw:
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[63])))
	o = Fn6268(m, do)
	a = m.M
	if o != 0 {
		goto aC
	}
	c = 423
	goto a
ax:
	di = m.Env.PyObject_GetAttr(m, ak, bt)
	a = m.M
	i = di
	goto ay
az:
	dj = m.G33
	if i == dj {
		goto F
	}
	dk = m.G34
	if i == dk {
		goto F
	}
	dl = m.G5
	if i != dl {
		goto aD
	}
F:
	dm = m.G33
	bL = base.B2i32(i == dm)
	goto D
aD:
	bv = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bv {
		bL = bv
		goto D
	}
	k = i
	l = 419
	goto b
aC:
	dp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dq = m.G32
	if dp == dq {
		goto aE
	}
	w = o
	bA = b + 56
	bB = -2147483648
	O = 0
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	dr = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ds
	dt = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[64])))
	if p == 0 {
		bJ = w
		bK = O
		goto aG
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bC + 1
aH:
	bD = m.Env.PyObject_Vectorcall(m, w, bA, bB, p)
	a = m.M
	Fn6256(m, O)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bG {
		goto H
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bH
	if bH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	if bD != 0 {
		t = bD
		goto c
	}
	bI = 0
	bJ = bI
	bK = bI
aG:
	T = bJ
	U = 423
	V = bK
	goto j
aE:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bx {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bx + 1
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	w = al
	bA = b + 52
	bB = 1
	O = am
	goto aF
aA:
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
		t = bR
		goto c
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	t = bT
	goto c
ap:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		t = b0
		goto c
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 + 1
	t = b2
	goto c
ah:
	b9 = 99017
	goto ai
}
func Fn7853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cQ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cQ
	dK = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[67])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V + 66047
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V + 26280
	cT = m.G26
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, V+98397, b+48)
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
	Fn7660(m, cO+66028, 870, cO+1735)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az + 66047
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az + 26280
	dH = m.G26
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, az+98397, b+80)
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
	bb = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[68])))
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
	Fn7660(m, bd+66028, 872, bd+1735)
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
	cX = Fn7760(m, l3, a1, b+112, b+104, l2, U, cW+66047)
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
	cS = Fn7760(m, l3, a1, b+112, b+104, l2, U, cR+66047)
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
	be = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[68])))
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
	Fn7660(m, cx+66028, as, cx+1735)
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
	bg = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[69])))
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
	Fn7660(m, cl+66028, ae, cl+1735)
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
	l = Fn7776(m, k, i, bj)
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
	bm = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[69])))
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
	dj = m.G16
	if by == dj {
		goto av
	}
	dk = m.G22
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
	dw = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[70])))
	aO = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[71])))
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
	F = Fn7776(m, d, i, b0)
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
	x = Fn7776(m, d, n, 0)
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
	dD = Fn7659(m)
	a = m.M
	if dD != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cf
	ci = m.G1
	if o != 0 {
		goto aB
	}
	cj = 26280
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci + cj
	dE = m.G39
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, ci+49410, b+32)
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
	dn = m.G39
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, dm+98481, b)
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
	bH = 26280
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bG + bH
	dq = m.G39
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, bG+49410, b+16)
	a = m.M
	aa = aK
	ab = c
	ac = bF
	goto q
aI:
	bH = 99017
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
	dv = Fn7654(m, du, 2)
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
	dy = m.G8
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
	bZ = Fn7656(m, aO)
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
	aR = Fn7646(m, G, b5, b6)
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
	cj = 99017
	goto aC
}
func Fn8473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dy = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[72])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R + 59555
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R + 99017
	cC = m.G26
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, R+98397, b+48)
	a = m.M
a:
	cs = m.G1
	Fn8278(m, cs+59550, 261, cs+3209)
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
	Fn8278(m, cn+59550, 266, cn+3209)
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
	Fn8278(m, ci+59550, ag, ci+3209)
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
	du = Fn8444(m)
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
	cf = 26280
W:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ce + cf
	dv = m.G39
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, ce+49410, b+32)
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
	Fn8278(m, b4+59550, aw, b4+3209)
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
	Fn8278(m, b3+59550, 266, b3+3209)
	a = m.M
	goto v
n:
	cI = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[75])))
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
	cF = m.G8
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, aM, cG)
	a = m.M
	if cH == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aN = Fn8285(m, ak)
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
	cA = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[73])))
	ak = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[74])))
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
	cw = Fn8428(m, l3, l1+l2<<2, b+112, b+108, l2, ai, cv+59555)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P + 59555
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P + 99017
	cx = m.G26
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, P+98397, b+80)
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
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[76])))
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
	cO = m.G16
	if aY == cO {
		goto ai
	}
	cP = m.G22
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
	bn = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[73])))
	if c2&8 == 0 {
		goto al
	}
	c4 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[77])))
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
	br = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[78])))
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
	cS = m.G39
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, cR+98481, b)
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
	a6 = 26280
av:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5 + a6
	cV = m.G39
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, a5+49410, b+16)
	a = m.M
	goto f
au:
	a6 = 99017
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
	c0 = Fn8441(m, cZ, 2)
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
	b2 = Fn8474(m, i, r, 0)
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
	at = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[79])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[78])))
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
	c6 = m.G8
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bp, c7)
	a = m.M
	if c8 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bq = Fn8285(m, aq)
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
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dg
	U = Fn8271(m, F, bz, bA)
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
	dj = m.G8
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_GivenExceptionMatches(m, bI, dk)
	a = m.M
	if dl == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bJ = Fn8285(m, at)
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
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
	V = Fn8271(m, H, bT, bU)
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
	cf = 99017
	goto W
}
func Fn8496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cW = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[83])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 34947
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 26280
	b2 = m.G26
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, G+98397, b)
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
	Fn8278(m, bX+34929, 414, bX+3209)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 34947
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 26280
	cT = m.G26
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, O+98397, b+32)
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
	H = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[84])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[85])))
	if aA < 1 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if cc != 20 {
		goto t
	}
	aB = m.G1
	aC = aA + -1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[85]))) = aC
	r = *(*int32)(unsafe.Add(a, uint32(aB+947236+aC<<2)+1736))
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
	cg = m.G34
	ch = m.G33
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
	Fn8278(m, bI+34929, d, bI+3209)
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
	b6 = Fn8428(m, l3, ap, b+64, b+80, l2, F, b5+34947)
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
	b1 = Fn8428(m, l3, ap, b+64, b+80, l2, F, b0+34947)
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
	ci = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[73])))
	af = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[79])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[86])))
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
	ck = m.G8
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
	aQ = Fn8285(m, af)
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
	x = Fn8468(m, f, -1, 1)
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
	t = Fn8271(m, y, a0, aZ)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[87])))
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
	cA = m.G22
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
	u = Fn8474(m, j, k, bd)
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
	bi = Fn8474(m, cG, u, 1)
	a = m.M
	if bi != 0 {
		goto ay
	}
	I = 422
	J = u
	goto x
aw:
	cF = Fn8490(m, f)
	a = m.M
	k = cF
	goto H
ax:
	cE = Fn8489(m, f)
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
	bs = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[87])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[88])))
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
	bu = Fn8474(m, cL, n, 1)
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
	cO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[89])))
	cP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[90])))
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[73])))
	cR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[91])))
	h = Fn8269(m, z+821084, 0, cO, c, cP, cQ, cR)
	a = m.M
	if h == 0 {
		d = 428
		e = c
		goto a
	}
	cS = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[92])))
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
func Fn10064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b6 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6
	df = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[94])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 37145
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 99017
	cj = m.G26
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, R+98397, b)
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
	Fn9809(m, b4+37113, 469, b4+3661)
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
	Fn9809(m, bR+37113, e, bR+3661)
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
	co = m.G33
	if y == co {
		goto s
	}
	cp = m.G34
	if y == cp {
		goto s
	}
	cq = m.G5
	if y != cq {
		goto T
	}
s:
	cr = m.G33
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
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cu
	S = 483
	cv = m.G39
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	B = Fn9801(m, cw, b+60, -2147483647, af)
	a = m.M
	if B == af {
		d = c
		e = S
		goto a
	}
	ag = 0
	Fn9843(m, B, ag, ag, ag)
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
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[95])))
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[96])))
	if ay < 1 {
		goto u
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if ch != 12 {
		goto u
	}
	az = m.G1
	aA = ay + -1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[96]))) = aA
	A = *(*int32)(unsafe.Add(a, uint32(az+977540+aA<<2)+3724))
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
	b8 = Fn9997(m, l3, l1+l2<<2, b+56, h, b+72, l2, ab, b7+37145, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 37145
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 99017
	cc = m.G26
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, O+98397, b+32)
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
	cx = m.G33
	if C == cx {
		goto v
	}
	cy = m.G34
	if C == cy {
		goto v
	}
	cz = m.G5
	if C != cz {
		goto aa
	}
v:
	cA = m.G33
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
	cT = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[97])))
	am = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[101])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[102])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[97])))
	ai = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[98])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[99])))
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
	cE = m.G8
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
	aR = Fn9816(m, ai)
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
	aW = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[100])))
	cM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cM)+64))
	if aX == 0 {
		goto an
	}
	aj = 484
	ak = 0
	cN = m.G1
	cO = m.Env.Py_EnterRecursiveCall(m, cN+12836)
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
	cR = m.G28
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	m.Env.PyErr_SetString(m, cS, cQ+47128)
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
	cV = m.G8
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
	a9 = Fn9816(m, am)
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
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[103])))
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
	T = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[104])))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[105])))
	if bk < 1 {
		goto J
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if c4 != 32 {
		goto J
	}
	bl = m.G1
	bm = bk + -1
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[105]))) = bm
	q = *(*int32)(unsafe.Add(a, uint32(bl+977540+bm<<2)+3760))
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
	c8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[106])))
	c9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[107])))
	da = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[108])))
	db = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[109])))
	dc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[110])))
	H = Fn10008(m, c8, c7+5330, c9, o, da, db, dc)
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
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[111])))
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
	Fn9809(m, bF+32539, bE, bF+3661)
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
func Fn11138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, b, aC, cl, S, aD, ad, aE, ae, aF, cm, cn, af, aG, ag, aH int32
	var T, co, cp, cq, cr, cs, aI, ah, ai, aJ, ct, aK, aL, aj, o, p int32
	var cu, cv, cw, cx, aM, aN, j, h, cy, ak, cz, C, aO, aP, cA, cB int32
	var cC, aQ, g, cD, aR, cE, aS, cF, cG, q, al, cH, cI, am, an, aT int32
	var aU, aV, aW, D, aX, r, aY, s, aZ, a0, a1, a2, a3, a4, cJ, a5 int32
	var cK, a6, cL, cM, l, t, d, a7, a8, a9, ba, i, U, cN, cO, c int32
	var ao, bb, cP, cQ, bc, ap, cR, bd, be, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, bf, bg, bh, c0, e, bi, bj, bk, bl, c1, bm, c2, bn, c3, c4 int32
	var n, c5, c6, V, bo, bp, bq, br, c7, c8, bs, E, bt, bu, c9, aq int32
	var bv, da, db, F, dc, bw, dd, de, df, dg, u, dh, di, G, bx, by int32
	var ar, bz, bA, bB, bC, bD, bE, W, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, v, w, x, y, z, A, B, bQ, as, bR, X, at, au int32
	var bS, bT, bU, f, av, H, aw, ax, ay, az, aA, aB, bV, bW, I, J int32
	var K, L, N, O, P, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, k, Y, b9, ca, Z, cb, cc, Q, aa, dj, dk, dl, ab, cd, ce int32
	var ac, cf, cg, ch, R int32
	var dm, dn, do, ci, cj int64
	var dp float64
	_, _ = cq, dl
	ck = m.G0
	b = ck - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aC = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cl
	dm = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dm
	if l3 == 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto d
	}
	if S == 0 {
		goto s
	}
	aD = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto t
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 8579
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 26280
	co = m.G26
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, T+98397, b)
	a = m.M
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cf {
		goto j
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cg
	if cg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	ch = m.G1
	Fn10864(m, ch+8554, 436, ch+1359)
	a = m.M
	R = 0
f:
	m.G0 = b + 80
	return R
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce
	if ce != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 8579
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 26280
	dj = m.G26
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, aa+98397, b+32)
	a = m.M
	goto d
O:
	Q = o + 2
	goto c
P:
	Q = o + 3
	goto c
g:
	aN = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cy = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[115])))
	ak = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[116])))
	cz = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ak, cz)
	a = m.M
	if C == 0 {
		goto Q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		g = C
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aO + 1
	g = C
u:
	cD = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[117])))
	cE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aS == 0 {
		goto R
	}
	cF = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, h, aR)
	a = m.M
	q = cF
S:
	if q != 0 {
		goto T
	}
	al = 0
	as = al
	bR = 450
	X = g
	at = al
	au = al
U:
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bS {
		goto v
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bT
	if bT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	bU = m.G1
	Fn10864(m, bU+8554, bR, bU+1359)
	a = m.M
	f = 0
	if at == f {
		I = as
		J = f
		K = f
		L = f
		N = f
		O = au
		P = f
		goto V
	}
	av = as
	H = at
	aw = f
	ax = au
	ay = f
	az = f
	aA = f
	aB = f
w:
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto x
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	I = av
	J = aB
	K = az
	L = aw
	N = aA
	O = ax
	P = ay
V:
	if I == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	if O == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	if L == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	if P == 0 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	if N == 0 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	if J == 0 {
		k = K
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b7 {
		k = K
		goto h
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b8
	if b8 != 0 {
		k = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	k = K
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto p
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b9 {
		goto p
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ca
	if ca != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		R = k
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cb {
		R = k
		goto f
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cc
	if cc != 0 {
		R = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	R = k
	goto f
y:
	aI = (2 - l2) & 3
	if aI == 0 {
		aj = l2
		goto W
	}
	ah = l2
	ai = b + 56 + l2<<2
	aJ = aI
X:
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ct == 0 {
		Q = ah
		goto c
	}
	aK = ah + 1
	aL = aJ + -1
	if aL != 0 {
		ah = aK
		ai = ai + 4
		aJ = aL
		goto X
	}
	aj = aK
W:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = aj
	p = b + 56 + aj<<2
Y:
	cu = *(*int32)(unsafe.Add(a, uint32(p)))
	if cu == 0 {
		Q = o
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cv != 0 {
		goto Z
	}
	Q = o + 1
	goto c
L:
	cr = m.G1
	cs = Fn11049(m, l3, aD, b+64, b+56, l2, S, cr+8579)
	a = m.M
	if cs < 0 {
		goto d
	}
	goto y
s:
	if l2 != 2 {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto g
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	cm = m.G1
	cn = Fn11049(m, l3, aD, b+64, b+56, l2, S, cm+8579)
	a = m.M
	if cn < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto y
M:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aE {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aE + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	goto t
Z:
	cw = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cw == 0 {
		goto O
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cx == 0 {
		goto P
	}
	aM = o + 4
	if aM != 2 {
		o = aM
		p = p + 16
		goto Y
	}
	goto g
a:
	bQ = m.G1
	Fn10864(m, bQ+8554, w, bQ+1359)
	a = m.M
	av = v
	H = s
	aw = x
	ax = y
	ay = z
	az = 0
	aA = A
	aB = B
	goto w
z:
	bP = 0
	av = d
	H = s
	aw = bL
	ax = bM
	ay = bP
	az = bN
	aA = bP
	aB = bO
	goto w
A:
	bH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bH {
		goto B
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bI
	if bI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	bJ = m.G1
	Fn10864(m, bJ+8554, bE, bJ+1359)
	a = m.M
	bK = 0
	bL = bF
	bM = bG
	bN = bK
	bO = bK
	goto z
b:
	if e != 0 {
		goto ae
	}
	as = d
	bR = 453
	X = c
	at = s
	au = i
	goto U
af:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bd != 0 {
		goto ag
	}
	bh = bg
ah:
	c0 = m.Env.PyLong_FromLong(m, bh+-1)
	a = m.M
	e = c0
	goto b
q:
	bf = m.G1
	Fn10864(m, bf+8554, 449, bf+1359)
	a = m.M
	k = 0
	goto h
Q:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto ai
	}
	cA = m.G8
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, aP, cB)
	a = m.M
	if cC == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aQ = Fn10871(m, ak)
	a = m.M
	if aQ == 0 {
		goto q
	}
	g = aQ
	goto u
R:
	cG = m.Env.PyObject_GetAttr(m, h, aR)
	a = m.M
	q = cG
	goto S
T:
	cH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cI = m.G32
	if cH == cI {
		goto aj
	}
	D = g
	aX = b + 68
	r = 0
	aY = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	s = Fn10857(m, D, aX, aY)
	a = m.M
	if r == 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	if s == 0 {
		goto q
	}
	cJ = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[117])))
	cK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if a6 == 0 {
		goto al
	}
	cL = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, h, a5)
	a = m.M
	l = cL
am:
	if l != 0 {
		goto an
	}
	t = 0
	v = t
	w = 451
	x = t
	y = t
	z = t
	A = t
	B = t
	goto a
aj:
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aT + 1
ao:
	aU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aU {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aU + 1
ap:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	D = am
	aX = b + 64
	r = an
	aY = 3
	goto ak
al:
	cM = m.Env.PyObject_GetAttr(m, h, a5)
	a = m.M
	l = cM
	goto am
an:
	d = Fn11096(m, l, s)
	a = m.M
	if d == 0 {
		a7 = 0
		bE = 451
		W = l
		bF = a7
		bG = a7
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	ba = 0
	i = m.Env.PyNumber_Rshift(m, j, s)
	a = m.M
	if i == 0 {
		U = 0
		v = d
		w = 452
		x = U
		y = U
		z = ba
		A = U
		B = U
		goto a
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[118])))
	c = m.Env.PyNumber_Lshift(m, cO, d)
	a = m.M
	if c == 0 {
		ao = 0
		v = d
		w = 453
		x = ao
		y = i
		z = ba
		A = ao
		B = ao
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = m.G11
	cQ = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[118])))
	if bb != cP {
		goto aq
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap&1 == 0 {
		goto ar
	}
	cR = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = cR
	goto b
aq:
	cX = m.G12
	if bb != cX {
		goto as
	}
	dp = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cY = m.Env.PyFloat_FromDouble(m, base.F64_add(dp, float64(-1)))
	a = m.M
	e = cY
	goto b
ar:
	bd = ap & 2
	be = int32(uint32(ap) >> 3)
	if be == 1 {
		goto af
	}
	if be != 2 {
		goto at
	}
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	do = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ci = dn<<30 | do
	if bd != 0 {
		goto au
	}
	cj = ci
av:
	cS = m.Env.PyLong_FromLongLong(m, cj+-1)
	a = m.M
	e = cS
	goto b
at:
	cT = m.G11
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+48))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	cW = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, c, bc)
	a = m.M
	e = cW
	goto b
au:
	cj = 0 - ci
	goto av
as:
	cZ = m.Env.PyNumber_Subtract(m, c, bc)
	a = m.M
	e = cZ
	goto b
ag:
	bh = 0 - bg
	goto ah
ae:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bk = 0
	bl = Fn11070(m, i, e)
	a = m.M
	if bk <= bl {
		goto aw
	}
	bC = 454
ax:
	bD = 0
	v = d
	w = bC
	x = e
	y = i
	z = bk
	A = bD
	B = bD
	goto a
aw:
	if bl == 0 {
		goto ay
	}
	c1 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[117])))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if bn == 0 {
		goto az
	}
	c3 = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, h, bm)
	a = m.M
	n = c3
aA:
	if n != 0 {
		goto aB
	}
	bC = 455
	goto ax
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bB + 1
aC:
	bL = e
	bM = i
	bN = d
	bO = 0
	goto z
az:
	c4 = m.Env.PyObject_GetAttr(m, h, bm)
	a = m.M
	n = c4
	goto aA
aB:
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[119])))
	V = Fn11139(m, n, c6, 8)
	a = m.M
	if V == 0 {
		bE = 455
		W = n
		bF = e
		bG = i
		goto A
	}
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
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bq + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	br = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bs = 0
	E = m.Env.PyObject_VectorcallMethod(m, c8, b+64, int32(-2147483645), bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if E == 0 {
		v = d
		w = 456
		x = e
		y = i
		z = V
		A = bs
		B = 0
		goto a
	}
	c9 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[122])))
	bv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bv {
		F = aq
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bv + 1
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[122])))
	F = db
aE:
	dc = m.G5
	if F == dc {
		goto aF
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(bw)+84))
	de = m.G15
	if bw == de {
		goto J
	}
	if dd&268435456 == 0 {
		goto J
	}
aF:
	df = m.Env.PyNumber_Remainder(m, F, E)
	a = m.M
	u = df
aG:
	if u == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	dh = m.G39
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	G = Fn10857(m, di, b+68, -2147483647)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if G == 0 {
		goto i
	}
	ar = 0
	Fn10898(m, G, ar, ar, ar)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	v = d
	w = 458
	x = e
	y = i
	z = V
	A = E
	B = F
	goto a
J:
	dg = m.Env.PyUnicode_Format(m, F, E)
	a = m.M
	u = dg
	goto aG
}
func Fn11184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b8 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b8
	dj = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[124])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 82867
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 26280
	cb = m.G26
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, P+98397, b)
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
	Fn10864(m, b6+82709, 720, b6+1359)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 82867
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 26280
	dg = m.G26
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, ab+98397, b+32)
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
	aT = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[125])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[125])))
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
	c = Fn11151(m, n, s)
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
	cw = m.G33
	if c == cw {
		goto v
	}
	cx = m.G34
	if c == cx {
		goto v
	}
	cy = m.G5
	if c != cy {
		goto Z
	}
v:
	cz = m.G33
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
	a6 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[126])))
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
	Fn10823(m, J)
	a = m.M
	Fn10823(m, I)
	a = m.M
	Fn10823(m, K)
	a = m.M
	dd = m.G4
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = Fn11063(m, C, de)
	a = m.M
	if df == 0 {
		goto af
	}
	aA = m.G1
	Fn10864(m, aA+82709, E, aA+1359)
	a = m.M
	Fn11062(m, C, b+64, b+92, b+88)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[127])))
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
	Fn11057(m, C, q, Q, r)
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
	cf = Fn11049(m, l3, aG, b+64, b+80, l2, O, ce+82867)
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
	ca = Fn11049(m, l3, aG, b+64, b+80, l2, O, b9+82867)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[126])))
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
	d = Fn11151(m, o, u)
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
	cI = m.G33
	if d == cI {
		goto D
	}
	cJ = m.G34
	if d == cJ {
		goto D
	}
	cK = m.G5
	if d != cK {
		goto at
	}
D:
	cL = m.G33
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
	bi = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[128])))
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
	cR = m.G11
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
	bo = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[128])))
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
	cY = m.G11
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
	c2 = m.G33
	if i == c1 {
		w = c2
		goto j
	}
aH:
	dc = m.G34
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
	c4 = m.G33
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
	c5 = m.G33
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
	da = m.G33
	if az == 0 {
		D = da
		goto J
	}
L:
	db = m.G34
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
	Fn11057(m, C, q, Q, r)
	a = m.M
	bX = m.G1
	Fn10864(m, bX+82709, E, bX+1359)
	a = m.M
	l = 0
	goto d
}
func Fn11957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b8
	dm = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[130])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 325
	cl = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto X
	}
	aA = q + 7019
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
	aC = q + 26280
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC
	cm = m.G26
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, q+98397, b)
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
	Fn11824(m, aF+305, 278, aF+2174)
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
	Fn11824(m, b0+305, o, b0+2174)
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
	cq = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[133])))
	aa = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[134])))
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
	cv = m.G33
	if e == cv {
		goto v
	}
	cw = m.G34
	if e == cw {
		goto v
	}
	cx = m.G5
	if e != cx {
		goto af
	}
v:
	cy = m.G33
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
	cz = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[133])))
	ab = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[139])))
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
	cE = m.G33
	if f == cE {
		goto z
	}
	cF = m.G34
	if f == cF {
		goto z
	}
	cG = m.G5
	if f != cG {
		goto ai
	}
z:
	cH = m.G33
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
	K = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[131])))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[132])))
	if ax < 1 {
		goto B
	}
	cj = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if cj != 12 {
		goto B
	}
	ay = m.G1
	az = ax + -1
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[132]))) = az
	v = *(*int32)(unsafe.Add(a, uint32(ay+1001428+az<<2)+2820))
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
	ca = Fn11928(m, l3, l1+l2<<2, b+56, b+72, l2, T, b9+325)
	a = m.M
	if ca < 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an != 0 {
		W = an
		goto al
	}
	cb = m.G33
	ao = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ao {
		goto am
	}
	cc = m.G33
	*(*int32)(unsafe.Add(a, uint32(cc))) = ao + 1
am:
	ap = m.G33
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 325
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 99017
	ce = m.G26
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, H+98397, b+32)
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
	ch = m.G33
	au = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < au {
		goto aq
	}
	ci = m.G33
	*(*int32)(unsafe.Add(a, uint32(ci))) = au + 1
aq:
	av = m.G33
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
	aA = q + 7679
	goto Y
Z:
	aB = 1
	goto aa
ab:
	aC = q + 99017
	goto ac
ae:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto D
	}
	cs = m.G8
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
	aP = Fn11841(m, aa)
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
	Fn11824(m, bX+305, ai, bX+2174)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[135])))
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
	cB = m.G8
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
	aY = Fn11841(m, ab)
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
	cM = m.G33
	if l == cM {
		goto H
	}
	cN = m.G34
	if l == cN {
		goto H
	}
	cO = m.G5
	if l != cO {
		goto ax
	}
H:
	cP = m.G33
	bc = base.B2i32(l == cP)
ay:
	if bc != 0 {
		goto az
	}
	d = n
m:
	bf = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[133])))
	ad = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[134])))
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
	cZ = m.G33
	if g == cZ {
		goto J
	}
	c0 = m.G34
	if g == c0 {
		goto J
	}
	c1 = m.G5
	if g != c1 {
		goto aB
	}
J:
	c2 = m.G33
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
	bn = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[133])))
	if bk == 0 {
		goto aD
	}
	c4 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[134])))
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
	da = m.G32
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
	O = Fn11834(m, B, bv, bw)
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
	Fn11824(m, bU+305, u, bU+2174)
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
	cQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[136])))
	cR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[137])))
	cS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[133])))
	cT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[138])))
	N = Fn11831(m, y+872172, 0, cQ, c, cR, cS, cT)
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
	cW = m.G8
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, bh, cX)
	a = m.M
	if cY == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bi = Fn11841(m, ad)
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
	ah = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[139])))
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
	dg = m.G33
	if h == dg {
		goto R
	}
	dh = m.G34
	if h == dh {
		goto R
	}
	di = m.G5
	if h != di {
		goto aK
	}
R:
	dj = m.G33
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[140])))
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
	c6 = m.G8
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bp, c7)
	a = m.M
	if c8 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bq = Fn11841(m, ae)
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
	dd = m.G8
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bE, de)
	a = m.M
	if df == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bF = Fn11841(m, ah)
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
func Fn11978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b5, b, b6, aj, ak, at, b7, b8, p, S, b9, ca, cb, T, au int32
	var d, av, aw, cc, cd, A, ax, U, ce, cf, cg, ay, az, aA, ch, ci int32
	var e, G, aB, aC, aD, cj, ck, V, q, aE, aF, aG, aH, aI, cl, aJ int32
	var al, aK, cm, aL, aM, H, r, I, aN, aO, c, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, cn, aX, co, aY, cp, cq, h, am, j, aZ, cr, cs, ct int32
	var a0, cu, cv, cw, cx, a1, cy, a2, an, cz, cA, a3, cB, cC, cD, cE int32
	var J, a4, W, a5, a6, a7, a8, a9, ba, cF, bb, cG, bc, cH, cI, f int32
	var g, bd, be, cJ, cK, cL, bf, cM, cN, cO, cP, bg, cQ, bh, ao, cR int32
	var cS, bi, cT, cU, cV, cW, bj, X, bk, bl, bm, bn, bo, bp, bq, Y int32
	var cX, cY, cZ, s, br, c0, c1, Z, bs, bt, bu, bv, bw, bx, by, bz int32
	var c2, c3, t, bA, bB, bC, bD, bE, bF, c4, c5, ap, bG, bH, aa, bI int32
	var bJ, bK, bL, aq, bM, bN, bO, u, v, w, x, y, bP, bQ, K, L int32
	var N, O, k, i, l, n, o, bR, bS, ab, ac, ad, ae, bT, bU, B int32
	var C, P, bV, ar, D, E, F, bW, bX, z, af, ag, bY, bZ, ah, Q int32
	var b0, b1, ai, b2, b3, b4, R int32
	var c6 int64
	_, _ = cb, cg
	as = 0
	b5 = m.G0
	b = b5 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	b6 = m.G1
	c6 = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c6
	if l3 == as {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto b
	}
	if aj == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 21332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 99017
	ce = m.G26
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, U+98397, b)
	a = m.M
b:
	b4 = m.G1
	Fn11824(m, b4+21322, 719, b4+2174)
	a = m.M
	R = 0
c:
	m.G0 = b + 80
	return R
r:
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b0 {
		goto s
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b1
	if b1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ai == 0 {
		R = Q
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b2 {
		R = Q
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b3
	if b3 != 0 {
		R = Q
		goto c
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	R = Q
	goto c
Q:
	aA = 0
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[142])))
	e = Fn11822(m, A, ci)
	a = m.M
	if e != 0 {
		goto R
	}
	u = 0
	v = A
	w = d
	x = aA
	y = 720
d:
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		K = u
		L = w
		N = x
		O = y
		goto g
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	if bQ != 0 {
		K = u
		L = w
		N = x
		O = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	K = u
	L = w
	N = x
	O = y
g:
	if N != 0 {
		goto S
	}
	B = K
	C = L
	P = O
e:
	bV = m.G1
	Fn11824(m, bV+21322, P, bV+2174)
	a = m.M
	ar = 0
	if e == ar {
		z = B
		af = ar
		ag = C
		goto h
	}
	D = B
	E = ar
	F = C
i:
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		z = D
		af = E
		ag = F
		goto h
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		z = D
		af = E
		ag = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	z = D
	af = E
	ag = F
h:
	if z == 0 {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bY {
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bZ
	if bZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	ah = ag
	Q = af
	goto r
T:
	if p == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
k:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
U:
	aw = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[143])))
	A = Fn11820(m, cd, b+64, 1)
	a = m.M
	if A != 0 {
		goto Q
	}
	ax = m.G1
	Fn11824(m, ax+21322, 720, ax+2174)
	a = m.M
	ah = d
	Q = 0
	goto r
p:
	if l2 != 1 {
		goto P
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	d = T
	goto k
q:
	b7 = m.G1
	b8 = Fn11928(m, l3, l1+l2<<2, b+64, b+60, l2, aj, b7+21332)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b8 < 0 {
		goto T
	}
	if l2 != 0 {
		d = p
		goto k
	}
	if p != 0 {
		d = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 21332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 99017
	b9 = m.G26
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, S+98397, b+32)
	a = m.M
	goto b
O:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = at + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	goto q
t:
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		B = ab
		C = ad
		P = ae
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bU
	if bU != 0 {
		B = ab
		C = ad
		P = ae
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	B = ab
	C = ad
	P = ae
	goto e
a:
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto u
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if l == 0 {
		B = k
		C = n
		P = o
		goto e
	}
	ab = k
	ac = l
	ad = n
	ae = o
	goto t
R:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
	if G == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aD + 1
X:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = m.G32
	if cj != ck {
		goto Y
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aE + 1
Z:
	aF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aF {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aF + 1
aa:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	aI = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[145])))
	if aJ == 0 {
		goto ab
	}
	aM = b + 64
	H = V
	r = aJ
	I = q
	aN = 1
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aO + 1
ad:
	c = m.Env.PyObject_Vectorcall(m, H, aM, aN, r)
	a = m.M
	if I == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	if c != 0 {
		goto ae
	}
	aV = m.G1
	Fn11824(m, aV+21322, 722, aV+2174)
	a = m.M
	aW = 0
	D = aW
	E = aW
	F = d
	goto i
z:
	bO = m.G1
	Fn11824(m, bO+21322, bM, bO+2174)
	a = m.M
	D = c
	E = 0
	F = bN
	goto i
n:
	bM = aq
	bN = d
	goto z
o:
	k = 0
	i = V
	l = 0
	n = d
	o = 722
	goto a
af:
	bL = 0
	k = bL
	i = e
	l = bL
	n = d
	o = 722
	goto a
ab:
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bJ {
		goto o
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bK
	if bK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto o
Y:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	aK = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[145])))
	if aL == al {
		goto af
	}
	aM = b + 68
	H = e
	r = aL
	I = al
	aN = -2147483648
	goto ac
ae:
	cn = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[146])))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aY == 0 {
		goto ag
	}
	cp = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	h = cp
ah:
	if h != 0 {
		goto ai
	}
	aq = 725
	goto n
ag:
	cq = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	h = cq
	goto ah
ai:
	am = 727
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		u = c
		v = h
		w = d
		x = aA
		y = am
		goto d
	}
	aZ = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[147])))
	cs = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[148])))
	ct = m.Env.PyDict_SetItem(m, j, cr, cs)
	a = m.M
	if ct < 0 {
		J = am
		goto f
	}
	a0 = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[149])))
	cv = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[150])))
	cw = m.Env.PyDict_SetItem(m, j, cu, cv)
	a = m.M
	if cw < 0 {
		J = am
		goto f
	}
	cx = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[151])))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cy)+64))
	if a2 == 0 {
		goto aj
	}
	an = 725
	cz = m.G1
	cA = m.Env.Py_EnterRecursiveCall(m, cz+12836)
	a = m.M
	if cA != 0 {
		J = an
		goto f
	}
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, h, a1, j)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a3 != 0 {
		W = a3
		goto A
	}
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB != 0 {
		J = an
		goto f
	}
	cC = m.G1
	cD = m.G28
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	m.Env.PyErr_SetString(m, cE, cC+47128)
	a = m.M
	J = an
f:
	u = c
	v = h
	w = d
	x = j
	y = J
	goto d
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	cF = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[146])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bc == 0 {
		goto ak
	}
	cH = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	f = cH
al:
	if f != 0 {
		goto am
	}
	aq = 730
	goto n
aj:
	a4 = m.Env.PyObject_Call(m, h, a1, j)
	a = m.M
	if a4 != 0 {
		W = a4
		goto A
	}
	u = c
	v = h
	w = d
	x = j
	y = 725
	goto d
ak:
	cI = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	f = cI
	goto al
am:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		ab = c
		ac = f
		ad = d
		ae = 732
		goto t
	}
	bd = 732
	be = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[147])))
	cK = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[148])))
	cL = m.Env.PyDict_SetItem(m, g, cJ, cK)
	a = m.M
	if !(0 <= cL) {
		k = c
		i = g
		l = f
		n = d
		o = bd
		goto a
	}
	bf = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[149])))
	cN = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[152])))
	cO = m.Env.PyDict_SetItem(m, g, cM, cN)
	a = m.M
	if !(0 <= cO) {
		k = c
		i = g
		l = f
		n = d
		o = bd
		goto a
	}
	cP = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[153])))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cQ)+64))
	if bh == 0 {
		goto an
	}
	ao = 730
	cR = m.G1
	cS = m.Env.Py_EnterRecursiveCall(m, cR+12836)
	a = m.M
	if cS == 0 {
		goto ao
	}
	k = c
	i = g
	l = f
	n = d
	o = ao
	goto a
E:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto F
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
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
	bo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Y = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cZ
	s = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[157])))
	if s == 0 {
		bw = c
		goto aq
	}
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < br {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = br + 1
ar:
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[146])))
	Z = m.Env.PyObject_VectorcallMethod(m, c1, b+64, int32(-2147483646), s)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	if Z != 0 {
		goto as
	}
	bw = 0
aq:
	K = c
	L = d
	N = bw
	O = 735
	goto g
an:
	bj = m.Env.PyObject_Call(m, f, bg, g)
	a = m.M
	if bj != 0 {
		X = bj
		goto E
	}
	k = c
	i = g
	l = f
	n = d
	o = 730
	goto a
ao:
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, f, bg, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bi != 0 {
		X = bi
		goto E
	}
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT != 0 {
		k = c
		i = g
		l = f
		n = d
		o = ao
		goto a
	}
	cU = m.G1
	cV = m.G28
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	m.Env.PyErr_SetString(m, cW, cU+47128)
	a = m.M
	k = c
	i = g
	l = f
	n = d
	o = ao
	goto a
as:
	bx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
K:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bz + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	t = m.Env.PyObject_VectorcallMethod(m, c3, b+64, int32(-2147483646), int32(0))
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if t == 0 {
		aq = 736
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto M
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bE + 1
au:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ap = m.Env.PyObject_VectorcallMethod(m, c5, b+64, int32(-2147483647), bF)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if ap == 0 {
		bM = 737
		bN = t
		goto z
	}
	aa = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aa == 0 {
		u = c
		v = ap
		w = t
		x = 0
		y = 737
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bI {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bI + 1
av:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = t
	D = c
	E = aa
	F = t
	goto i
S:
	k = K
	i = N
	l = 0
	n = L
	o = O
	goto a
}
