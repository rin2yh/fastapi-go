//go:build !arm64 && !amd64

package p26

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p25"
	"unsafe"
)

func Fn904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b6, b, b7, ad, ae, ax, af, b8, b9, n, S, ca, cb, cc, T int32
	var ay, e, ag, cd, ce, cf, o, az, U, cg, ch, ci, aA, aB, aC, cj int32
	var aD, ck, d, z, c, A, aE, aF, cl, cm, cn, co, aG, aH, aI, aJ int32
	var aK, g, cp, aL, aM, cq, cr, cs, aN, ct, aO, V, aP, aQ, aR, aS int32
	var aT, aU, aV, cu, cv, cw, cx, cy, aW, ah, aX, cz, cA, p, aY, B int32
	var cB, cC, C, D, aZ, a0, ai, aj, a1, a2, i, q, W, X, E, a3 int32
	var a4, a5, a6, a7, a8, cD, cE, F, G, a9, ba, ak, al, bb, bc, Y int32
	var j, r, Z, bd, be, bf, bg, bh, bi, bj, bk, bl, k, bm, cF, am int32
	var cG, H, bn, bo, cH, cI, cJ, bp, h, cK, bq, cL, br, cM, cN, s int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, cO, cP, cQ, cR int32
	var cS, cT, cU, bE, bF, cV, cW, aa, cX, cY, I, bG, bH, bI, f, bJ int32
	var an, ao, ap, bK, bL, bM, J, x, K, L, N, bN, bO, ab, aq, y int32
	var ar, as, at, O, bP, bQ, bR, bS, au, P, Q, bT, bU, bV, bW, bX int32
	var bY, av, t, u, bZ, b0, v, w, b1, b2, l, ac, b3, b4, b5, R int32
	var cZ int64
	var c0 float64
	_, _, _, _ = cc, ci, cy, cS
	aw = 0
	b6 = m.G0
	b = b6 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	b7 = m.G1
	cZ = *(*int64)(unsafe.Add(a, uint32(b7)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cZ
	if l3 == aw {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto b
	}
	if ad == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 26356
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 123923
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, U+123345, b+32)
	a = m.M
b:
	b5 = m.G1
	Fn388(m, b5+26345, 6371, b5+2422)
	a = m.M
	R = 0
d:
	m.G0 = b + 112
	return R
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ac == 0 {
		R = l
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b3 {
		R = l
		goto d
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b4
	if b4 != 0 {
		R = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	R = l
	goto d
R:
	aC = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[2])))
	aD = 0
	ck = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[1])))
	d = Fn385(m, o, ck)
	a = m.M
	if d == aD {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	if z == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	c = Fn385(m, o, cj)
	a = m.M
	if c == 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	if A == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	cl = m.G31
	if e == cl {
		goto y
	}
	cm = m.G30
	if e == cm {
		goto y
	}
	cn = m.G5
	if e != cn {
		goto S
	}
y:
	co = m.G31
	aH = base.B2i32(e == co)
T:
	if aH != 0 {
		goto U
	}
	aI = m.Env.PyList_New(m, int32(0))
	a = m.M
	if aI != 0 {
		t = c
		u = aI
		goto e
	}
	f = 6386
a:
	bJ = m.G1
	Fn388(m, bJ+26345, f, bJ+2422)
	a = m.M
	t = c
	u = 0
e:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		v = t
		w = u
		goto i
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		v = t
		w = u
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = t
	w = u
i:
	if v == 0 {
		l = w
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b1 {
		l = w
		goto c
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b2
	if b2 != 0 {
		l = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	l = w
	goto c
V:
	if n == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	ag = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3])))
	o = Fn383(m, cf, b+96, 2)
	a = m.M
	if o != 0 {
		goto R
	}
	az = m.G1
	Fn388(m, az+26345, 6384, az+2422)
	a = m.M
	l = 0
	goto c
u:
	if l2 != 1 {
		goto Q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ay + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	e = T
	goto j
v:
	af = 0
	b8 = m.G1
	b9 = Fn524(m, l3, l1+l2<<2, b+96, af, b+92, l2, ad, b8+26356, af)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if b9 < af {
		goto V
	}
	if l2 != 0 {
		e = n
		goto j
	}
	if n != 0 {
		e = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S + 26356
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S + 123923
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, S+123345, b+64)
	a = m.M
	goto b
P:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	goto v
z:
	if Q == 0 {
		goto k
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bU {
		goto k
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bV
	if bV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	if P == 0 {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		goto l
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bX
	if bX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	bY = m.G1
	Fn388(m, bY+26345, bT, bY+2422)
	a = m.M
	av = 0
	if d == av {
		v = au
		w = av
		goto i
	}
	t = au
	u = av
	goto e
m:
	bP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bP {
		goto A
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bQ
	if bQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	if y == 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bR {
		goto n
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bS
	if bS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	au = aq
	P = ar
	Q = as
	bT = at
	goto z
f:
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bN {
		goto B
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bO
	if bO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	ab = 0
	if N == ab {
		au = J
		P = ab
		Q = K
		bT = L
		goto z
	}
	aq = J
	y = ab
	ar = ab
	as = K
	at = L
	O = N
	goto m
C:
	J = bK
	x = bL
	K = 0
	L = bM
	N = aD
	goto f
w:
	bK = 0
	bL = o
	bM = 6384
	goto C
o:
	aq = c
	y = an
	ar = 0
	as = ao
	at = ap
	O = d
	goto m
D:
	bK = c
	bL = k
	bM = 6389
	goto C
S:
	aG = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aG {
		aH = aG
		goto T
	}
	f = 6385
	goto a
U:
	aJ = 6387
	aK = 1
	g = Fn538(m, e, -1, aK)
	a = m.M
	if g == 0 {
		f = aJ
		goto a
	}
	cp = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[4])))
	if g == aL {
		V = aK
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cq = m.G36
	if aM != cq {
		goto Y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = cr & 1
p:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	if V == 0 {
		goto F
	}
	aR = m.Env.PyObject_Size(m, e)
	a = m.M
	if aR == -1 {
		f = aJ
		goto a
	}
	if aR < 2 {
		goto F
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aS + 1
Z:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+56))
	if aU == 0 {
		goto aa
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if aV != 0 {
		goto ab
	}
aa:
	cu = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cu
	cv = m.G1
	cw = m.G10
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, cv+81690, b+16)
	a = m.M
	aW = 0
	an = aW
	ao = aW
	ap = 6388
	goto o
Y:
	cs = m.G35
	if aM == cs {
		c0 = *(*float64)(unsafe.Add(a, uint32(g)+8))
		V = base.F64_eq(c0, float64(0))
		goto p
	}
	aN = 0
	ct = m.Env.PyObject_RichCompare(m, g, aL, int32(2))
	a = m.M
	aO = Fn423(m, ct)
	a = m.M
	if aN <= aO {
		V = aO
		goto p
	}
	J = c
	x = g
	K = aN
	L = 6387
	N = 0
	goto f
F:
	k = Fn538(m, e, -1, 1)
	a = m.M
	if k != 0 {
		goto ac
	}
	f = 6389
	goto a
ab:
	ah = 6388
	aX = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[5])))
	p = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, e, cA)
	a = m.M
	if p == 0 {
		an = 0
		ao = aX
		ap = ah
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 1
ad:
	B = Fn538(m, e, -2, 1)
	a = m.M
	if B == 0 {
		aq = c
		y = p
		ar = c
		as = aX
		at = ah
		O = d
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cC = m.G43
	if cB == cC {
		goto ae
	}
	i = 0
	q = c
	W = b + 100
	X = -2147483647
q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	E = Fn399(m, q, W, X)
	a = m.M
	if i == 0 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto H
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if E != 0 {
		goto af
	}
	an = p
	ao = 0
	ap = ah
	goto o
ae:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ + 1
ag:
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a0 + 1
ah:
	ai = 2
	aj = b + 96
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		i = D
		q = C
		W = aj
		X = ai
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		i = D
		q = C
		W = aj
		X = ai
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = D
	q = C
	W = aj
	X = ai
	goto q
af:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G43
	if cD == cE {
		goto ai
	}
	Y = b + 100
	j = 0
	r = d
	Z = -2147483646
s:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	bd = Fn399(m, r, Y, Z)
	a = m.M
	if j == 0 {
		goto t
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto K
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	if bd != 0 {
		t = c
		u = bd
		goto e
	}
	f = 6388
	goto a
ai:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a9 + 1
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ba + 1
ak:
	ak = 3
	al = b + 96
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		Y = al
		j = G
		r = F
		Z = ak
		goto s
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		Y = al
		j = G
		r = F
		Z = ak
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Y = al
	j = G
	r = F
	Z = ak
	goto s
ac:
	bm = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[6])))
	am = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[7])))
	cG = *(*int32)(unsafe.Add(a, uint32(am)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cF, am, cG)
	a = m.M
	if H == 0 {
		goto al
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		h = H
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bn + 1
	h = H
L:
	cK = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[8])))
	cL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if br == 0 {
		goto am
	}
	cM = m.T0[br].(func(*base.Module, int32, int32) int32)(m, h, bq)
	a = m.M
	s = cM
an:
	bs = 6389
	if s != 0 {
		goto ao
	}
	J = c
	x = k
	K = 0
	L = bs
	N = h
	goto f
al:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto ap
	}
	cH = m.G11
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, bo, cI)
	a = m.M
	if cJ == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	bp = Fn410(m, am)
	a = m.M
	if bp == 0 {
		goto D
	}
	h = bp
	goto L
am:
	cN = m.Env.PyObject_GetAttr(m, h, bq)
	a = m.M
	s = cN
	goto an
ao:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto M
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bv = 0
	bw = Fn392(m, k, s)
	a = m.M
	if bw < bv {
		J = c
		x = k
		K = s
		L = bs
		N = bv
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	bz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bz {
		goto O
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bA
	if bA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	if bw == 0 {
		goto aq
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+56))
	if bC == 0 {
		goto ar
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if bD != 0 {
		goto as
	}
ar:
	cO = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cO
	cP = m.G1
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, cP+81690, b)
	a = m.M
	f = 6390
	goto a
aq:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bF
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cW
	aa = 6392
	cX = m.G25
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	I = Fn399(m, cY, b+100, -2147483647)
	a = m.M
	if I == bF {
		f = aa
		goto a
	}
	bG = 0
	Fn401(m, I, bG, bG)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bH {
		f = aa
		goto a
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bI
	if bI != 0 {
		f = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	f = aa
	goto a
as:
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[5])))
	bE = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, e, cU)
	a = m.M
	if bE != 0 {
		t = c
		u = bE
		goto e
	}
	f = 6390
	goto a
}
func Fn9554(m *base.Module, l0 int32) int32 {
	a := m.M
	var li, p, lj, dW, lk, ll, lm, dX, dY, ci, c0, dZ, d0, d1, d2, d3 int32
	var d4, c1, ln, lo, lp, lq, c2, d5, c3, d6, lr, d7, c4, ls, d8, lt int32
	var d9, ea, eb, ec, ed, ee, ef, c5, U, bm, eg, eh, c6, lu, lv, a9 int32
	var cj, aK, lw, lx, ei, ej, ly, ek, el, c7, bn, lz, lA, c8, ck, c9 int32
	var da, cl, cm, db, dc, cn, dd, lB, lC, em, en, co, lD, cp, eo, ep int32
	var lE, eq, er, de, cq, es, lF, et, eu, df, dg, ev, ew, ex, ey, ez int32
	var dh, eA, lG, lH, lI, eB, bo, lJ, eC, di, lK, eD, lL, eE, lM, lN int32
	var eF, bp, eG, eH, eI, eJ, lO, lP, eK, lQ, lR, dj, lS, eL, eM, eN int32
	var eO, eP, lT, lU, eQ, lV, bq, br, eR, eS, eT, eU, eV, lW, eW, lX int32
	var lY, dk, lZ, eX, l1, l2, l3, dl, l4, l5, l6, l7, dm, l8, l9, eY int32
	var ma, mb, mc, md, me, mf, mg, mh, mi, mj, ba, mk, ml, bb, eZ, mm int32
	var mn, mo, dn, e0, e1, bs, bt, mp, mq, bc, e2, mr, ms, mt, do, e3 int32
	var e4, bu, mu, mv, bd, e5, mw, mx, my, dp, e6, e7, bv, mz, mA, be int32
	var e8, mB, mC, mD, dq, e9, fa, bw, mE, mF, bf, fb, mG, mH, mI, dr int32
	var fc, fd, bg, mJ, mK, bh, fe, mL, mM, mN, ds, ff, fg, dt, mO, du int32
	var mP, mQ, aL, fh, mR, fi, bi, dv, fj, mS, mT, mU, fk, fl, fm, fn int32
	var fo, dw, mV, dx, mW, mX, aM, fp, mY, fq, bj, fr, mZ, m0, m1, fs int32
	var ft, fu, fv, dy, m2, cr, m3, m4, aN, fw, m5, fx, bk, fy, m6, m7 int32
	var m8, fz, fA, fB, fC, m9, na, Y, nb, fD, nc, fE, nd, ne, aO, fF int32
	var fG, G, dz, fH, fI, fJ, cs, c, dA, fK, fL, fM, d, fN, fO, fP int32
	var nf, b, fQ, ng, nh, fR, fS, fT, e, fU, ct, bx, ni, nj, nk, nl int32
	var X, nm, nn, no, dB, fV, np, nq, nr, fW, ns, nt, fX, fY, fZ, f0 int32
	var f1, cu, by, nu, nv, nw, nx, Z, ny, nz, nA, nB, f2, nC, nD, f3 int32
	var f4, f5, f6, f7, cv, bz, nE, nF, nG, nH, aa, nI, nJ, nK, nL, f8 int32
	var nM, nN, f9, ga, gb, gc, gd, cw, bA, nO, nP, nQ, nR, ab, nS, nT int32
	var nU, nV, ge, nW, nX, gf, gg, gh, gi, gj, cx, bB, nY, nZ, n0, n1 int32
	var ac, n2, n3, n4, n5, gk, n6, n7, gl, gm, gn, gp, gq, cy, bC, n8 int32
	var n9, oa, ob, ad, oc, od, oe, of, gr, og, oh, gs, gt, gu, gv, gw int32
	var cz, bD, oi, oj, ok, ol, ae, om, on, oo, op, gx, oq, or, gy, gz int32
	var gA, gB, cA, cB, bE, os, ot, ou, ov, V, ow, cC, ox, oy, gC, oz int32
	var oA, af, oB, gD, oC, gE, oD, oE, dC, gF, gG, oF, oG, oH, oI, oJ int32
	var gH, oK, oL, gI, gJ, gK, gL, gM, cD, bF, oM, oN, oO, oP, ag, oQ int32
	var oR, oS, oT, gN, oU, oV, gO, gP, gQ, gR, gS, cE, bG, oW, oX, oY int32
	var oZ, ah, o0, o1, o2, o3, gT, o4, o5, gU, gV, gW, gX, gY, cF, bH int32
	var o6, o7, o8, o9, ai, pa, pb, pc, pd, gZ, pe, pf, g0, g1, g2, g3 int32
	var g4, cG, bI, pg, ph, pi, pj, aj, pk, pl, pm, pn, g5, po, pp, g6 int32
	var g7, g8, g9, dD, ha, pq, pr, ak, ps, hb, pt, hc, pu, pv, aP, hd int32
	var he, hf, pw, px, hg, hh, hi, dE, hj, hk, hl, hm, cH, hn, py, al int32
	var pz, pA, pB, pC, ho, pD, pE, hp, hq, hr, hs, ht, cI, bJ, pF, pG int32
	var pH, pI, am, pJ, pK, pL, pM, hu, pN, pO, hv, hw, hx, hy, hz, cJ int32
	var bK, pP, pQ, pR, pS, an, pT, pU, pV, pW, hA, pX, pY, hB, hC, hD int32
	var hE, hF, cK, hG, pZ, ao, p0, p1, p2, p3, hH, p4, p5, hI, hJ, hK int32
	var hL, hM, cL, bL, p6, p7, p8, p9, ap, qa, qb, qc, qd, hN, qe, qf int32
	var hO, hP, hQ, hR, hS, cM, bM, qg, qh, qi, qj, aq, qk, ql, qm, qn int32
	var hT, qo, qp, hU, hV, hW, hX, hY, hZ, dF, bN, qq, qr, qs, qt, ar int32
	var qu, qv, qw, qx, h0, qy, qz, h1, h2, h3, h4, h5, cN, bO, qA, qB int32
	var qC, qD, as, qE, qF, qG, qH, h6, qI, qJ, h7, h8, h9, ia, ib, cO int32
	var bP, qK, qL, qM, qN, at, qO, qP, qQ, qR, ic, qS, qT, id, ie, ig int32
	var ih, ii, cP, bQ, qU, qV, qW, qX, au, qY, qZ, q0, q1, ij, q2, q3 int32
	var ik, il, im, in, io, cQ, bR, q4, q5, q6, q7, av, q8, q9, ra, rb int32
	var ip, rc, rd, iq, ir, is, it, iu, dG, bS, re, rf, rg, rh, aw, ri int32
	var rj, rk, rl, iv, rm, rn, iw, ix, iy, iz, iA, cR, bT, ro, rp, rq int32
	var rr, ax, rs, rt, ru, rv, iB, rw, rx, iC, iD, iE, iF, iG, cS, bU int32
	var ry, rz, rA, rB, ay, rC, rD, rE, rF, iH, rG, rH, iI, iJ, iK, iL int32
	var rI, rJ, az, rK, iM, iN, iO, iP, rL, rM, rN, iQ, iR, iS, iT, iU int32
	var iV, iW, iX, rO, rP, aA, rQ, iY, rR, iZ, rS, rT, aQ, cT, i0, i1 int32
	var i2, i3, H, i4, i5, i6, i7, r, i8, i9, J, dH, cU, ja, jb, rU int32
	var o, jc, rV, rW, jd, je, dI, bV, rX, rY, rZ, r0, aB, r1, r2, r3 int32
	var r4, jf, r5, r6, jg, jh, ji, jj, dJ, bW, r7, r8, r9, sa, aC, sb int32
	var sc, sd, se, jk, sf, sg, jl, jm, jn, jo, dK, bX, sh, si, sj, sk int32
	var aD, sl, sm, sn, so, jp, sp, sq, jq, jr, js, jt, dL, bY, sr, ss int32
	var st, su, aE, sv, sw, sx, sy, ju, sz, sA, jv, jw, jx, jy, dM, bZ int32
	var sB, sC, sD, sE, aF, sF, sG, sH, sI, jz, sJ, sK, jA, jB, jC, jD int32
	var dN, b0, sL, sM, sN, sO, aG, sP, sQ, sR, sS, jE, sT, sU, jF, jG int32
	var jH, jI, sV, sW, aR, dO, sX, jJ, jK, sY, sZ, s0, jL, jM, jN, jO int32
	var jP, jQ, jR, jS, s1, s2, aH, s3, s4, aI, s5, jT, s6, jU, s7, s8 int32
	var aS, jV, jW, jX, I, jY, jZ, j0, j1, j2, j3, cV, K, cW, j4, j5 int32
	var j6, W, j7, j8, s9, T, j9, ka, ta, tb, kb, kc, dP, b1, tc, td int32
	var te, tf, aJ, tg, th, ti, tj, kd, tk, tl, ke, kf, kg, kh, tm, tn int32
	var aT, ki, to, kj, kk, tp, tq, tr, kl, km, kn, ko, kp, kq, kr, ks int32
	var bl, kt, ku, ts, tt, tu, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE int32
	var kF, kG, kH, kI, kJ, kK, kL, kM, aU, aV, aW, aX, aY, kN, kO, kP int32
	var kQ, kR, kS, dQ, dR, cX, f, g, h, i, j, k, L, N, O, P int32
	var Q, R, S, s, t, q, u, v, w, x, y, kT, kU, z, A, B int32
	var C, D, E, F, kV, kW, b2, b3, b4, b5, b6, b7, aZ, a0, a1, a2 int32
	var a3, a4, kX, kY, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, kZ, k0 int32
	var a5, a6, a7, a8, k1, k2, k3, k4, cY, k5, k6, k7, tv, tw, tx, dS int32
	var dT, k8, k9, la, lb, lc, l, n, ty, ld, tz, tA, dU, le, cZ, tB int32
	var lf, lg, tC, tD, tE, tF, tG, tH, lh, dV int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lr, nm, nn, ny, nI, nS, n2, oc, om, ow, oQ, o0, pa, pk, pz, pJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pT, p0, qa, qk, qu, qE, qO, qY, q8, ri, rs, rC, rK, r1, sb, sl
	_, _, _, _, _, _ = sv, sF, sP, sX, tg, to
	li = m.G0
	p = li - 256
	m.G0 = p
	lj = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[10])))
	if dW == 0 {
		goto aZ
	}
	if dW != l0 {
		goto a0
	}
	dV = 0
r:
	m.G0 = p + 256
	return dV
aZ:
	dX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dX {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dX + 1
a1:
	dY = m.G1
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[10]))) = l0
	ci = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[11]))) = ci
	c0 = 0
	if ci != 0 {
		goto a2
	}
	l = c0
	n = 1
b:
	ty = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[10])))
	if ld == 0 {
		goto a3
	}
	tz = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[11])))
	if l^1|base.B2i32(tA == 0) != 0 {
		cZ = ld
		goto a4
	}
	dU = m.G1
	Fn9575(m, dU+23111, n, dU+1085)
	a = m.M
	le = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[10])))
	if le == 0 {
		goto g
	}
	cZ = le
a4:
	tB = m.G1
	*(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[10]))) = 0
	lf = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < lf {
		goto g
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = lg
	if lg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
g:
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[10])))
	if tH != 0 {
		goto a5
	}
	lh = -1
a6:
	dV = lh
	goto r
a0:
	lk = m.G1
	ll = m.G6
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	m.Env.PyErr_SetString(m, lm, lk+118276)
	a = m.M
	dV = -1
	goto r
a2:
	dZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dZ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dZ + 1
a7:
	d0 = m.G1
	d1 = m.Env.PyImport_AddModuleRef(m, d0+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[12]))) = d1
	if d1 == 0 {
		l = c0
		n = 1
		goto b
	}
	d2 = m.G1
	d3 = m.Env.PyImport_AddModuleRef(m, d2+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[13]))) = d3
	if d3 == 0 {
		l = c0
		n = 1
		goto b
	}
	d4 = 0
	c1 = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[10])))
	lo = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[12])))
	lp = m.Env.PyObject_SetAttrString(m, ln, c1+104650, lo)
	a = m.M
	if !(d4 <= lp) {
		l = d4
		n = 1
		goto b
	}
	lq = m.G7
	c2 = *(*int32)(unsafe.Add(a, uint32(lq)))
	if c2&-65536 == 51314688 {
		goto a8
	}
	d5 = 16
	*(*int32)(unsafe.Add(a, uint32(p+32))) = int32(uint32(c2) >> 24)
	*(*int32)(unsafe.Add(a, uint32(p+36))) = int32(uint32(c2)>>(uint(d5)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 64424509443
	c3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = c3 + 23116
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = c3 + 61061
	d6 = p + 48
	lr = m.Env.PyOS_snprintf(m, d6, int32(200), c3+91543, p+d5)
	a = m.M
	d7 = 1
	c4 = 0
	ls = m.Env.PyErr_WarnEx(m, c4, d6, d7)
	a = m.M
	if ls < c4 {
		l = c4
		n = d7
		goto b
	}
a8:
	d8 = 0
	lt = m.G1
	d9 = m.Env.PyTuple_New(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[14]))) = d9
	if d9 == 0 {
		l = d8
		n = 1
		goto b
	}
	ea = 0
	eb = m.G1
	ec = m.Env.PyBytes_FromStringAndSize(m, eb+123923, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[15]))) = ec
	if ec == 0 {
		l = ea
		n = 1
		goto b
	}
	ed = 0
	ee = m.G1
	ef = m.Env.PyUnicode_FromStringAndSize(m, ee+123923, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[16]))) = ef
	if ef == 0 {
		l = ed
		n = 1
		goto b
	}
	c5 = 0
	U = m.Env.PyBytes_FromStringAndSize(m, c5, int32(4208))
	a = m.M
	if U == c5 {
		l = c5
		n = 1
		goto b
	}
	bm = U + 16
	eg = 0
	eh = eg
	c6 = eg
a9:
	lu = m.G1
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(lu+471520+c6))))
	a9 = eh
	cj = lv | 65280
	aK = c6 + 1
ba:
	if cj&1 == 0 {
		goto bb
	}
	lw = m.G1
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(lw+471520+aK))))
	*(*uint8)(unsafe.Add(a, uint32(bm+a9))) = uint8(lx)
	ei = 1
	cl = a9 + ei
	cm = aK + ei
bc:
	if 4208 <= uint32(cl) {
		goto bd
	}
	if cj&512 == 0 {
		eh = cl
		c6 = cm
		goto a9
	}
	a9 = cl
	cj = int32(uint32(cj) >> 1)
	aK = cm
	goto ba
bd:
	if cm != 2441 {
		goto be
	}
	db = 0
	dc = db
	cn = db
	dd = db
bf:
	lB = m.G1
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(lB+470560+cn))))
	em = lC & 63
	en = 0
	co = m.Env.PyUnicode_DecodeUTF8(m, bm+dc, em, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = co
	if co == en {
		cp = co
		goto s
	}
	if uint32(dd) < 26 {
		cp = co
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, p+48)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(p)+48))
	cp = lD
s:
	if cp != 0 {
		goto bg
	}
	eo = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eo {
		goto t
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ep
	if ep != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	lc = 1
bh:
	l = 0
	n = lc
	goto b
bb:
	ej = aK + 2
	ly = m.G1
	ek = ly + 471520 + aK
	el = int32(*(*int8)(unsafe.Add(a, uint32(ek))))
	c7 = el & 255
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ek+1))))
	if el <= -1 {
		goto bi
	}
	c8 = ej
	ck = bn
	c9 = c7
u:
	da = ck + 3
	if da == 0 {
		goto bj
	}
	base.MemoryCopy(m, bm+a9, bm+(a9-(c9+ck))+-3, da)
bj:
	cl = da + a9
	cm = c8
	goto bc
bi:
	if !(base.I32_extend8_s(bn) < 0) {
		c8 = ej
		ck = bn & 31
		c9 = bn<<2&384 + c7
		goto u
	}
	lz = m.G1
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(lz+471520+aK+2))))
	c8 = aK + 3
	ck = lA
	c9 = bn<<7&16256 + c7
	goto u
v:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	l = la
	n = lb
	goto b
be:
	tv = m.G1
	tw = m.G6
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	m.Env.PyErr_SetString(m, tx, tv+89834)
	a = m.M
	dS = 1
	dT = 0
	k8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < k8 {
		l = dT
		n = dS
		goto b
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = k9
	if k9 != 0 {
		l = dT
		n = dS
		goto b
	}
	la = dT
	lb = dS
	goto v
bk:
	de = eq
	cq = -124
bl:
	es = m.G1
	lF = int32(*(*uint16)(unsafe.Add(a, uint32(es+471392+cq+124))))
	et = lF & 511
	eu = m.Env.PyBytes_FromStringAndSize(m, bm+de, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(es+970324+cq+1220))) = eu
	if eu != 0 {
		goto bm
	}
	df = 1
	dg = 0
	ev = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ev {
		l = dg
		n = df
		goto b
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ew
	if ew == 0 {
		la = dg
		lb = df
		goto v
	}
	l = dg
	n = df
	goto b
bg:
	lE = m.G1
	*(*int32)(unsafe.Add(a, uint32(lE+970324+cn+272))) = cp
	eq = dc + em
	er = dd + 1
	if er != 206 {
		dc = eq
		cn = cn + 4
		dd = er
		goto bf
	}
	goto bk
bn:
	ey = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ey {
		goto w
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ez
	if ez != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	dh = 272
bo:
	eA = 1
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG+970324+dh)))
	lI = m.Env.PyObject_Hash(m, lH)
	a = m.M
	if lI == -1 {
		lc = eA
		goto bh
	}
	eB = dh + 4
	if eB != 1220 {
		dh = eB
		goto bo
	}
	bo = 0
	lJ = m.G1
	eC = m.Env.PyLong_FromLong(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[17]))) = eC
	if eC == bo {
		l = bo
		n = eA
		goto b
	}
	di = 1
	lK = m.G1
	eD = m.Env.PyLong_FromLong(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[18]))) = eD
	if eD == 0 {
		l = bo
		n = di
		goto b
	}
	lL = m.G1
	eE = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[19]))) = eE
	if eE == 0 {
		l = bo
		n = di
		goto b
	}
	lM = m.Env.PyErr_Occurred(m)
	a = m.M
	if lM != 0 {
		goto c
	}
	lN = m.G8
	*(*int32)(unsafe.Add(a, uint32(p))) = lN
	eF = 1
	bp = m.Env.PyTuple_Pack(m, eF, p)
	a = m.M
	if bp == 0 {
		goto bp
	}
	eG = m.G1
	eH = Fn9555(m, 0, eG+819024, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[20]))) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eI {
		eK = eH
		goto bq
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eJ
	if eJ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
br:
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[20])))
	eK = lP
bq:
	if eK != 0 {
		goto x
	}
bp:
	lQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lQ == 0 {
		goto x
	}
	l = eF
	n = 1
	goto b
bm:
	ex = cq + 4
	if ex != 0 {
		de = de + et
		cq = ex
		goto bl
	}
	goto bn
c:
	k7 = 1
	l = k7
	n = k7
	goto b
x:
	lR = m.Env.PyErr_Occurred(m)
	a = m.M
	if lR != 0 {
		goto c
	}
	dj = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[20])))
	eL = 0
	eM = Fn9555(m, lS, dj+819112, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[21]))) = eM
	if eM == eL {
		goto bs
	}
	eN = m.G1
	eO = 0
	eP = Fn9555(m, eO, eN+819132, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[22]))) = eP
	if eP != 0 {
		goto bt
	}
bs:
	lT = m.Env.PyErr_Occurred(m)
	a = m.M
	if lT != 0 {
		goto c
	}
bt:
	lU = m.Env.PyErr_Occurred(m)
	a = m.M
	if lU != 0 {
		goto c
	}
	eQ = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if eQ == 0 {
		goto j
	}
	lV = m.G1
	bq = m.Env.PyUnicode_FromStringAndSize(m, lV+112791, int32(9))
	a = m.M
	if bq == 0 {
		goto j
	}
	br = m.Env.PyObject_GetItem(m, eQ, bq)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eR {
		goto y
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eS
	if eS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
y:
	if br == 0 {
		goto j
	}
	eT = m.Env.PyObject_IsTrue(m, br)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eU {
		goto z
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = eV
	if eV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
z:
	if eT == -1 {
		goto j
	}
	lW = m.G1
	*(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[23]))) = eT
bu:
	dk = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[20])))
	eX = Fn9555(m, lZ, dk+819696, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[24]))) = eX
	if eX != 0 {
		goto bv
	}
	l1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l1 != 0 {
		goto c
	}
bv:
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[25])))
	if l3 == 0 {
		goto bw
	}
	dl = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[10])))
	l5 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[26])))
	l6 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[27])))
	l7 = m.Env.PyObject_SetAttr(m, l4, l5, l6)
	a = m.M
	if l7 < 0 {
		goto c
	}
bw:
	dm = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dm == 0 {
		goto c
	}
	l8 = m.G1
	l9 = m.Env.PyDict_GetItemString(m, dm, l8+23116)
	a = m.M
	if l9 != 0 {
		goto bx
	}
	eY = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[10])))
	mb = m.Env.PyDict_SetItemString(m, dm, eY+23116, ma)
	a = m.M
	if mb < 0 {
		goto c
	}
bx:
	mc = Fn9556(m)
	a = m.M
	if mc < 0 {
		goto c
	}
	md = Fn9557(m)
	a = m.M
	if md < 0 {
		goto c
	}
	me = Fn9558(m)
	a = m.M
	if me < 0 {
		goto c
	}
	mf = Fn9559(m)
	a = m.M
	if mf < 0 {
		goto c
	}
	mg = Fn9560(m)
	a = m.M
	if mg < 0 {
		goto c
	}
	mh = Fn9561(m)
	a = m.M
	if mh < 0 {
		goto c
	}
	mi = Fn9562(m)
	a = m.M
	if mi < 0 {
		goto c
	}
	mj = Fn9563(m)
	a = m.M
	if mj < 0 {
		goto c
	}
	ba = 0
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[28])))
	bb = Fn9564(m, ml, ba, ba, ba, ba)
	a = m.M
	if bb == ba {
		goto c
	}
	eZ = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[11])))
	mn = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[28])))
	mo = m.Env.PyDict_SetItem(m, mm, mn, bb)
	a = m.M
	if 0 <= mo {
		goto by
	}
	dn = 0
	f = dn
	g = 1
	h = bb
	i = ba
	j = dn
	k = dn
a:
	L = f
	N = g
	O = h
	P = i
	Q = j
	R = k
	S = 0
f:
	s = L
	t = N
	q = O
	u = P
	v = 0
	w = Q
	x = R
	y = S
d:
	kT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kT {
		goto A
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kU
	if kU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if u == 0 {
		b2 = s
		b3 = t
		b4 = v
		b5 = w
		b6 = x
		b7 = y
		goto l
	}
	z = s
	A = t
	B = u
	C = v
	D = w
	E = x
	F = y
e:
	kV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kV {
		b2 = z
		b3 = A
		b4 = C
		b5 = D
		b6 = E
		b7 = F
		goto l
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kW
	if kW != 0 {
		b2 = z
		b3 = A
		b4 = C
		b5 = D
		b6 = E
		b7 = F
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	b2 = z
	b3 = A
	b4 = C
	b5 = D
	b6 = E
	b7 = F
l:
	if b5 == 0 {
		b8 = b2
		b9 = b3
		ca = b4
		cb = b6
		cc = b7
		goto m
	}
	aZ = b2
	a0 = b3
	a1 = b4
	a2 = b5
	a3 = b6
	a4 = b7
k:
	kX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kX {
		b8 = aZ
		b9 = a0
		ca = a1
		cb = a3
		cc = a4
		goto m
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kY
	if kY != 0 {
		b8 = aZ
		b9 = a0
		ca = a1
		cb = a3
		cc = a4
		goto m
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	b8 = aZ
	b9 = a0
	ca = a1
	cb = a3
	cc = a4
m:
	if b8 == 0 {
		a5 = b9
		a6 = ca
		a7 = cb
		a8 = cc
		goto n
	}
	cd = b8
	ce = b9
	cf = ca
	cg = cb
	ch = cc
B:
	kZ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < kZ {
		a5 = ce
		a6 = cf
		a7 = cg
		a8 = ch
		goto n
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = k0
	if k0 != 0 {
		a5 = ce
		a6 = cf
		a7 = cg
		a8 = ch
		goto n
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	a5 = ce
	a6 = cf
	a7 = cg
	a8 = ch
n:
	if a7 == 0 {
		goto o
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < k1 {
		goto o
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = k2
	if k2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
o:
	if a8 == 0 {
		goto p
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < k3 {
		goto p
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = k4
	if k4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
p:
	cY = 1
	if a6 == 0 {
		l = cY
		n = a5
		goto b
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < k5 {
		l = cY
		n = a5
		goto b
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = k6
	if k6 != 0 {
		l = cY
		n = a5
		goto b
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	l = cY
	n = a5
	goto b
j:
	eW = 1
	lX = m.G1
	*(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[23]))) = eW
	lY = m.Env.PyErr_Occurred(m)
	a = m.M
	if lY == 0 {
		goto bu
	}
	l = eW
	n = 1
	goto b
by:
	e0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e0 {
		goto C
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e1
	if e1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
C:
	bs = 1
	bt = 0
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[29])))
	bc = Fn9564(m, mq, bt, bt, bt, bt)
	a = m.M
	if bc == 0 {
		l = bs
		n = 2
		goto b
	}
	e2 = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[11])))
	ms = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[29])))
	mt = m.Env.PyDict_SetItem(m, mr, ms, bc)
	a = m.M
	if !(0 <= mt) {
		do = 0
		f = do
		g = 2
		h = bc
		i = bt
		j = do
		k = do
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e3 {
		goto D
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e4
	if e4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
D:
	bu = 0
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[30])))
	bd = Fn9564(m, mv, bu, bu, bu, bu)
	a = m.M
	if bd == 0 {
		l = bs
		n = 3
		goto b
	}
	e5 = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[11])))
	mx = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[30])))
	my = m.Env.PyDict_SetItem(m, mw, mx, bd)
	a = m.M
	if !(0 <= my) {
		dp = 0
		f = dp
		g = 3
		h = bd
		i = bu
		j = dp
		k = dp
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e6 {
		goto E
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e7
	if e7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
E:
	bv = 0
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[31])))
	be = Fn9564(m, mA, bv, bv, bv, bv)
	a = m.M
	if be == 0 {
		l = bs
		n = 4
		goto b
	}
	e8 = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[11])))
	mC = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[31])))
	mD = m.Env.PyDict_SetItem(m, mB, mC, be)
	a = m.M
	if !(0 <= mD) {
		dq = 0
		f = dq
		g = 4
		h = be
		i = bv
		j = dq
		k = dq
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e9 {
		goto F
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fa
	if fa != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
F:
	bw = 0
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[32])))
	bf = Fn9564(m, mF, bw, bw, bw, bw)
	a = m.M
	if bf == 0 {
		l = bs
		n = 5
		goto b
	}
	fb = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[11])))
	mH = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[32])))
	mI = m.Env.PyDict_SetItem(m, mG, mH, bf)
	a = m.M
	if !(0 <= mI) {
		dr = 0
		f = dr
		g = 5
		h = bf
		i = bw
		j = dr
		k = dr
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fc {
		goto G
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fd
	if fd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
G:
	bg = 0
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[33])))
	bh = Fn9564(m, mK, bg, bg, bg, bg)
	a = m.M
	if bh == 0 {
		l = bs
		n = 6
		goto b
	}
	fe = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[11])))
	mM = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[33])))
	mN = m.Env.PyDict_SetItem(m, mL, mM, bh)
	a = m.M
	if !(0 <= mN) {
		ds = 0
		f = ds
		g = 6
		h = bh
		i = bg
		j = ds
		k = ds
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ff {
		goto H
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fg
	if fg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
H:
	dt = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = mO
	du = 1
	mP = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[35])))
	mQ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[36])))
	aL = Fn9564(m, mP, p+48, du, mQ, du)
	a = m.M
	if aL == 0 {
		l = du
		n = 8
		goto b
	}
	fh = 8
	mR = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[34])))
	bi = Fn9565(m, aL, fi)
	a = m.M
	if bi == 0 {
		dv = 0
		f = dv
		g = fh
		h = aL
		i = bg
		j = dv
		k = dv
		goto a
	}
	fj = 0
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[11])))
	mU = m.Env.PyDict_SetItem(m, mT, fi, bi)
	a = m.M
	if !(fj <= mU) {
		fk = 0
		f = fk
		g = fh
		h = aL
		i = bi
		j = fj
		k = fk
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fl {
		goto I
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fm
	if fm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
I:
	fn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fn {
		goto J
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fo
	if fo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
J:
	dw = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = mV
	dx = 1
	mW = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[35])))
	mX = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[36])))
	aM = Fn9564(m, mW, p+48, dx, mX, dx)
	a = m.M
	if aM == 0 {
		l = dx
		n = 9
		goto b
	}
	fp = 9
	mY = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[37])))
	bj = Fn9565(m, aM, fq)
	a = m.M
	if bj == 0 {
		dQ = fp
		dR = aM
		goto q
	}
	fr = 0
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[11])))
	m1 = m.Env.PyDict_SetItem(m, m0, fq, bj)
	a = m.M
	if m1 < fr {
		kO = fp
		kP = aM
		kQ = bj
		kR = fr
		goto K
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fs {
		goto L
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ft
	if ft != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
L:
	fu = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fu {
		goto M
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fv
	if fv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
M:
	dy = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = m2
	cr = 1
	m3 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[39])))
	m4 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[40])))
	aN = Fn9564(m, m3, p+48, cr, m4, cr)
	a = m.M
	if aN != 0 {
		goto bz
	}
	l = cr
	n = 10
	goto b
q:
	cX = 0
	f = cX
	g = dQ
	h = dR
	i = cX
	j = cX
	k = cX
	goto a
K:
	kS = 0
	f = kS
	g = kO
	h = kP
	i = kQ
	j = kR
	k = kS
	goto a
bz:
	fw = 10
	m5 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[38])))
	bk = Fn9565(m, aN, fx)
	a = m.M
	if bk == 0 {
		dQ = fw
		dR = aN
		goto q
	}
	fy = 0
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[11])))
	m8 = m.Env.PyDict_SetItem(m, m7, fx, bk)
	a = m.M
	if m8 < fy {
		kO = fw
		kP = aN
		kQ = bk
		kR = fy
		goto K
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fz {
		goto N
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fA
	if fA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
N:
	fB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fB {
		goto O
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fC
	if fC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
O:
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[37])))
	Y = Fn9566(m, na)
	a = m.M
	if Y == 0 {
		l = cr
		n = 13
		goto b
	}
	nb = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[41])))
	nc = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(nc)+72))
	if fE == 0 {
		goto bA
	}
	nd = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, Y, fD)
	a = m.M
	aO = nd
bB:
	if aO != 0 {
		goto bC
	}
	dQ = 13
	dR = Y
	goto q
bA:
	ne = m.Env.PyObject_GetAttr(m, Y, fD)
	a = m.M
	aO = ne
	goto bB
bC:
	fF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fF {
		goto P
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fG
	if fG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aO
	G = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if G != 0 {
		goto bD
	}
	dz = 0
	aU = dz
	aV = 13
	aW = aO
	aX = dz
	aY = dz
h:
	kN = 0
	z = aU
	A = aV
	B = aW
	C = kN
	D = aX
	E = aY
	F = kN
	goto e
bD:
	fH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fH {
		goto Q
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fI
	if fI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Q:
	fJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fJ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = fJ + 1
bE:
	cs = 13
	c = Fn9567(m, G)
	a = m.M
	if c == 0 {
		dA = 0
		f = dA
		g = cs
		h = G
		i = G
		j = dA
		k = dA
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fK {
		goto R
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fL
	if fL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	fM = 0
	d = Fn9568(m, c)
	a = m.M
	if d == 0 {
		fN = 0
		f = fN
		g = cs
		h = G
		i = fN
		j = c
		k = fM
		goto a
	}
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[42])))
	nf = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[43])))
	b = Fn9569(m, d, c, fP, fP, nf)
	a = m.M
	if b == 0 {
		f = 0
		g = cs
		h = G
		i = d
		j = c
		k = fM
		goto a
	}
	if c == G {
		goto bF
	}
	fQ = 0
	ng = m.G1
	nh = m.Env.PyDict_SetItemString(m, b, ng+104743, G)
	a = m.M
	if nh < fQ {
		f = b
		g = cs
		h = G
		i = d
		j = c
		k = fQ
		goto a
	}
bF:
	fR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fR {
		goto S
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fS
	if fS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	fT = 0
	e = m.Env.PyList_New(m, fT)
	a = m.M
	if e == 0 {
		aU = b
		aV = 13
		aW = d
		aX = c
		aY = fT
		goto h
	}
	fU = 15
	ct = 0
	bx = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[44])))
	nj = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[43])))
	nk = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[11])))
	nl = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[45])))
	X = Fn9570(m, bx+818496, ct, ni, ct, nj, nk, nl)
	a = m.M
	if X == ct {
		f = b
		g = fU
		h = e
		i = d
		j = c
		k = ct
		goto a
	}
	nm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	nn = m.Env.PyList_Append(m, e, X)
	a = m.M
	no = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = dB
	fV = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < fV {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = fV + 1
bG:
	np = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nq = m.G9
	nr = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[47])))
	if np != nq {
		goto bH
	}
	ns = m.Env.PyDict_SetItem(m, b, fW, X)
	a = m.M
	fX = ns
bI:
	fY = 0
	if fY <= fX {
		goto bJ
	}
	L = b
	N = fU
	O = e
	P = d
	Q = c
	R = X
	S = fY
	goto f
bH:
	nt = m.Env.PyObject_SetItem(m, b, fW, X)
	a = m.M
	fX = nt
	goto bI
bJ:
	fZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fZ {
		goto T
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f0
	if f0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
T:
	f1 = 58
	cu = 0
	by = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[48])))
	nv = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[43])))
	nw = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[11])))
	nx = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[49])))
	Z = Fn9570(m, by+818512, cu, nu, cu, nv, nw, nx)
	a = m.M
	if Z == cu {
		f = b
		g = f1
		h = e
		i = d
		j = c
		k = cu
		goto a
	}
	ny = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nA = m.G9
	nB = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[50])))
	if nz != nA {
		goto bK
	}
	nC = m.Env.PyDict_SetItem(m, b, f2, Z)
	a = m.M
	f3 = nC
bL:
	f4 = 0
	if f4 <= f3 {
		goto bM
	}
	L = b
	N = f1
	O = e
	P = d
	Q = c
	R = Z
	S = f4
	goto f
bK:
	nD = m.Env.PyObject_SetItem(m, b, f2, Z)
	a = m.M
	f3 = nD
	goto bL
bM:
	f5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f5 {
		goto U
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f6
	if f6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
U:
	f7 = 87
	cv = 0
	bz = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[51])))
	nF = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[43])))
	nG = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[11])))
	nH = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[52])))
	aa = Fn9570(m, bz+818528, cv, nE, cv, nF, nG, nH)
	a = m.M
	if aa == cv {
		f = b
		g = f7
		h = e
		i = d
		j = c
		k = cv
		goto a
	}
	nI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nK = m.G9
	nL = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[53])))
	if nJ != nK {
		goto bN
	}
	nM = m.Env.PyDict_SetItem(m, b, f8, aa)
	a = m.M
	f9 = nM
bO:
	ga = 0
	if ga <= f9 {
		goto bP
	}
	L = b
	N = f7
	O = e
	P = d
	Q = c
	R = aa
	S = ga
	goto f
bN:
	nN = m.Env.PyObject_SetItem(m, b, f8, aa)
	a = m.M
	f9 = nN
	goto bO
bP:
	gb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gb {
		goto V
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gc
	if gc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	gd = 90
	cw = 0
	bA = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[54])))
	nP = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[43])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[11])))
	nR = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[55])))
	ab = Fn9570(m, bA+818544, cw, nO, cw, nP, nQ, nR)
	a = m.M
	if ab == cw {
		f = b
		g = gd
		h = e
		i = d
		j = c
		k = cw
		goto a
	}
	nS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	nT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nU = m.G9
	nV = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[56])))
	if nT != nU {
		goto bQ
	}
	nW = m.Env.PyDict_SetItem(m, b, ge, ab)
	a = m.M
	gf = nW
bR:
	gg = 0
	if gg <= gf {
		goto bS
	}
	L = b
	N = gd
	O = e
	P = d
	Q = c
	R = ab
	S = gg
	goto f
bQ:
	nX = m.Env.PyObject_SetItem(m, b, ge, ab)
	a = m.M
	gf = nX
	goto bR
bS:
	gh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gh {
		goto W
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gi
	if gi != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
W:
	gj = 93
	cx = 0
	bB = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[57])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[43])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[11])))
	n1 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[58])))
	ac = Fn9570(m, bB+818560, cx, nY, cx, nZ, n0, n1)
	a = m.M
	if ac == cx {
		f = b
		g = gj
		h = e
		i = d
		j = c
		k = cx
		goto a
	}
	n2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n4 = m.G9
	n5 = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[59])))
	if n3 != n4 {
		goto bT
	}
	n6 = m.Env.PyDict_SetItem(m, b, gk, ac)
	a = m.M
	gl = n6
bU:
	gm = 0
	if gm <= gl {
		goto bV
	}
	L = b
	N = gj
	O = e
	P = d
	Q = c
	R = ac
	S = gm
	goto f
bT:
	n7 = m.Env.PyObject_SetItem(m, b, gk, ac)
	a = m.M
	gl = n7
	goto bU
bV:
	gn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gn {
		goto X
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gp
	if gp != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
X:
	gq = 96
	cy = 0
	bC = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[60])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[43])))
	oa = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[11])))
	ob = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[61])))
	ad = Fn9570(m, bC+818576, cy, n8, cy, n9, oa, ob)
	a = m.M
	if ad == cy {
		f = b
		g = gq
		h = e
		i = d
		j = c
		k = cy
		goto a
	}
	oc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	od = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oe = m.G9
	of = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[62])))
	if od != oe {
		goto bW
	}
	og = m.Env.PyDict_SetItem(m, b, gr, ad)
	a = m.M
	gs = og
bX:
	gt = 0
	if gt <= gs {
		goto bY
	}
	L = b
	N = gq
	O = e
	P = d
	Q = c
	R = ad
	S = gt
	goto f
bW:
	oh = m.Env.PyObject_SetItem(m, b, gr, ad)
	a = m.M
	gs = oh
	goto bX
bY:
	gu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gu {
		goto Y
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gv
	if gv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Y:
	gw = 99
	cz = 0
	bD = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[63])))
	oj = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[43])))
	ok = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[11])))
	ol = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[64])))
	ae = Fn9570(m, bD+818592, cz, oi, cz, oj, ok, ol)
	a = m.M
	if ae == cz {
		f = b
		g = gw
		h = e
		i = d
		j = c
		k = cz
		goto a
	}
	om = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oo = m.G9
	op = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[65])))
	if on != oo {
		goto bZ
	}
	oq = m.Env.PyDict_SetItem(m, b, gx, ae)
	a = m.M
	gy = oq
b0:
	gz = 0
	if gz <= gy {
		goto b1
	}
	L = b
	N = gw
	O = e
	P = d
	Q = c
	R = ae
	S = gz
	goto f
bZ:
	or = m.Env.PyObject_SetItem(m, b, gx, ae)
	a = m.M
	gy = or
	goto b0
b1:
	gA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gA {
		goto Z
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gB
	if gB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Z:
	cA = 132
	cB = 0
	bE = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[66])))
	ot = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[43])))
	ou = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[11])))
	ov = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[67])))
	V = Fn9570(m, bE+818608, cB, os, cB, ot, ou, ov)
	a = m.M
	if V == cB {
		f = b
		g = cA
		h = e
		i = d
		j = c
		k = cB
		goto a
	}
	ow = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	cC = 0
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[68])))
	gC = m.Env.PyObject_CallObject(m, oy, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = gC
	if gC == cC {
		goto aa
	}
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[30])))
	af = Fn9566(m, oA)
	a = m.M
	if af == 0 {
		goto aa
	}
	oB = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[69])))
	oC = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(oC)+72))
	if gE == 0 {
		goto b2
	}
	oD = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, af, gD)
	a = m.M
	dC = oD
b3:
	if dC != 0 {
		goto b4
	}
	s = b
	t = cA
	q = e
	u = d
	v = cC
	w = c
	x = V
	y = af
	goto d
aa:
	s = b
	t = cA
	q = e
	u = d
	v = cC
	w = c
	x = V
	y = 0
	goto d
b2:
	oE = m.Env.PyObject_GetAttr(m, af, gD)
	a = m.M
	dC = oE
	goto b3
b4:
	gF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gF {
		goto ab
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gG
	if gG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ab:
	oF = *(*int32)(unsafe.Add(a, uint32(V)+56))
	*(*int32)(unsafe.Add(a, uint32(oF)+8)) = dC
	oG = m.G2
	*(*int32)(unsafe.Add(a, uint32(V)+72)) = oG + 5958
	oH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oI = m.G9
	oJ = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[70])))
	if oH != oI {
		goto b5
	}
	oK = m.Env.PyDict_SetItem(m, b, gH, V)
	a = m.M
	gI = oK
b6:
	gJ = 0
	if gJ <= gI {
		goto b7
	}
	L = b
	N = cA
	O = e
	P = d
	Q = c
	R = V
	S = gJ
	goto f
b5:
	oL = m.Env.PyObject_SetItem(m, b, gH, V)
	a = m.M
	gI = oL
	goto b6
b7:
	gK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gK {
		goto ac
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gL
	if gL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ac:
	gM = 137
	cD = 0
	bF = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[71])))
	oN = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[43])))
	oO = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[11])))
	oP = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[72])))
	ag = Fn9570(m, bF+818624, cD, oM, cD, oN, oO, oP)
	a = m.M
	if ag == cD {
		f = b
		g = gM
		h = e
		i = d
		j = c
		k = cD
		goto a
	}
	oQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	oR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oS = m.G9
	oT = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[73])))
	if oR != oS {
		goto b8
	}
	oU = m.Env.PyDict_SetItem(m, b, gN, ag)
	a = m.M
	gO = oU
b9:
	gP = 0
	if gP <= gO {
		goto ca
	}
	L = b
	N = gM
	O = e
	P = d
	Q = c
	R = ag
	S = gP
	goto f
b8:
	oV = m.Env.PyObject_SetItem(m, b, gN, ag)
	a = m.M
	gO = oV
	goto b9
ca:
	gQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gQ {
		goto ad
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gR
	if gR != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ad:
	gS = 140
	cE = 0
	bG = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[74])))
	oX = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[43])))
	oY = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[11])))
	oZ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[75])))
	ah = Fn9570(m, bG+818640, cE, oW, cE, oX, oY, oZ)
	a = m.M
	if ah == cE {
		f = b
		g = gS
		h = e
		i = d
		j = c
		k = cE
		goto a
	}
	o0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o2 = m.G9
	o3 = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[76])))
	if o1 != o2 {
		goto cb
	}
	o4 = m.Env.PyDict_SetItem(m, b, gT, ah)
	a = m.M
	gU = o4
cc:
	gV = 0
	if gV <= gU {
		goto cd
	}
	L = b
	N = gS
	O = e
	P = d
	Q = c
	R = ah
	S = gV
	goto f
cb:
	o5 = m.Env.PyObject_SetItem(m, b, gT, ah)
	a = m.M
	gU = o5
	goto cc
cd:
	gW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gW {
		goto ae
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gX
	if gX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ae:
	gY = 143
	cF = 0
	bH = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[77])))
	o7 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[43])))
	o8 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[11])))
	o9 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[78])))
	ai = Fn9570(m, bH+818656, cF, o6, cF, o7, o8, o9)
	a = m.M
	if ai == cF {
		f = b
		g = gY
		h = e
		i = d
		j = c
		k = cF
		goto a
	}
	pa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	pb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pc = m.G9
	pd = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[79])))
	if pb != pc {
		goto ce
	}
	pe = m.Env.PyDict_SetItem(m, b, gZ, ai)
	a = m.M
	g0 = pe
cf:
	g1 = 0
	if g1 <= g0 {
		goto cg
	}
	L = b
	N = gY
	O = e
	P = d
	Q = c
	R = ai
	S = g1
	goto f
ce:
	pf = m.Env.PyObject_SetItem(m, b, gZ, ai)
	a = m.M
	g0 = pf
	goto cf
cg:
	g2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < g2 {
		goto af
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = g3
	if g3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
af:
	g4 = 149
	cG = 0
	bI = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[80])))
	ph = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[43])))
	pi = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[11])))
	pj = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[81])))
	aj = Fn9570(m, bI+818672, cG, pg, cG, ph, pi, pj)
	a = m.M
	if aj == cG {
		f = b
		g = g4
		h = e
		i = d
		j = c
		k = cG
		goto a
	}
	pk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	pl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pm = m.G9
	pn = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[82])))
	if pl != pm {
		goto ch
	}
	po = m.Env.PyDict_SetItem(m, b, g5, aj)
	a = m.M
	g6 = po
ci:
	g7 = 0
	if g7 <= g6 {
		goto cj
	}
	L = b
	N = g4
	O = e
	P = d
	Q = c
	R = aj
	S = g7
	goto f
ch:
	pp = m.Env.PyObject_SetItem(m, b, g5, aj)
	a = m.M
	g6 = pp
	goto ci
cj:
	g8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g8 {
		goto ag
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g9
	if g9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ag:
	dD = 153
	ha = 0
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[33])))
	ak = Fn9566(m, pr)
	a = m.M
	if ak == 0 {
		L = b
		N = dD
		O = e
		P = d
		Q = c
		R = 0
		S = ha
		goto f
	}
	ps = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[83])))
	pt = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(pt)+72))
	if hc == 0 {
		goto ck
	}
	pu = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, ak, hb)
	a = m.M
	aP = pu
cl:
	if aP == 0 {
		L = b
		N = dD
		O = e
		P = d
		Q = c
		R = ak
		S = ha
		goto f
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hd {
		goto ah
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = he
	if he != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ah:
	hf = 0
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[84])))
	hg = Fn9572(m, aP, px)
	a = m.M
	if hf <= hg {
		goto cm
	}
	s = b
	t = dD
	q = e
	u = d
	v = aP
	w = c
	x = hf
	y = 0
	goto d
ck:
	pv = m.Env.PyObject_GetAttr(m, ak, hb)
	a = m.M
	aP = pv
	goto cl
cm:
	hh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hh {
		goto ai
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hi
	if hi != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ai:
	dE = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[11])))
	hk = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[43])))
	hl = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[85])))
	if hg == 0 {
		goto cn
	}
	hm = 154
	cH = 0
	hn = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[86])))
	al = Fn9570(m, hn+818688, cH, hl, cH, hk, hj, py)
	a = m.M
	if al == cH {
		f = b
		g = hm
		h = e
		i = d
		j = c
		k = cH
		goto a
	}
	pz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	pA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pB = m.G9
	pC = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[87])))
	if pA != pB {
		goto co
	}
	pD = m.Env.PyDict_SetItem(m, b, ho, al)
	a = m.M
	hp = pD
cp:
	hq = 0
	if hq <= hp {
		goto cq
	}
	s = b
	t = hm
	q = e
	u = d
	v = al
	w = c
	x = hq
	y = 0
	goto d
i:
	hZ = 182
	dF = 0
	bN = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[88])))
	qr = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[43])))
	qs = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[11])))
	qt = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[89])))
	ar = Fn9570(m, bN+818784, 8, qq, dF, qr, qs, qt)
	a = m.M
	if ar == dF {
		f = b
		g = hZ
		h = e
		i = d
		j = c
		k = dF
		goto a
	}
	qu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	qv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qw = m.G9
	qx = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[90])))
	if qv != qw {
		goto cr
	}
	qy = m.Env.PyDict_SetItem(m, b, h0, ar)
	a = m.M
	h1 = qy
cs:
	h2 = 0
	if h2 <= h1 {
		goto ct
	}
	s = b
	t = hZ
	q = e
	u = d
	v = ar
	w = c
	x = h2
	y = 0
	goto d
aj:
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
	goto i
cn:
	hF = 166
	cK = 0
	hG = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[91])))
	ao = Fn9570(m, hG+818736, cK, hl, cK, hk, hj, pZ)
	a = m.M
	if ao == cK {
		f = b
		g = hF
		h = e
		i = d
		j = c
		k = cK
		goto a
	}
	p0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p2 = m.G9
	p3 = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[87])))
	if p1 != p2 {
		goto cu
	}
	p4 = m.Env.PyDict_SetItem(m, b, hH, ao)
	a = m.M
	hI = p4
cv:
	hJ = 0
	if hJ <= hI {
		goto cw
	}
	s = b
	t = hF
	q = e
	u = d
	v = ao
	w = c
	x = hJ
	y = 0
	goto d
co:
	pE = m.Env.PyObject_SetItem(m, b, ho, al)
	a = m.M
	hp = pE
	goto cp
cq:
	hr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hr {
		goto ak
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hs
	if hs != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ak:
	ht = 158
	cI = 0
	bJ = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[92])))
	pG = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[43])))
	pH = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[11])))
	pI = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[93])))
	am = Fn9570(m, bJ+818704, cI, pF, cI, pG, pH, pI)
	a = m.M
	if am == cI {
		f = b
		g = ht
		h = e
		i = d
		j = c
		k = cI
		goto a
	}
	pJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	pK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pL = m.G9
	pM = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[94])))
	if pK != pL {
		goto cx
	}
	pN = m.Env.PyDict_SetItem(m, b, hu, am)
	a = m.M
	hv = pN
cy:
	hw = 0
	if hw <= hv {
		goto cz
	}
	s = b
	t = ht
	q = e
	u = d
	v = am
	w = c
	x = hw
	y = 0
	goto d
cx:
	pO = m.Env.PyObject_SetItem(m, b, hu, am)
	a = m.M
	hv = pO
	goto cy
cz:
	hx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hx {
		goto al
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hy
	if hy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
al:
	hz = 162
	cJ = 0
	bK = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[95])))
	pQ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[43])))
	pR = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[11])))
	pS = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[96])))
	an = Fn9570(m, bK+818720, cJ, pP, cJ, pQ, pR, pS)
	a = m.M
	if an == cJ {
		f = b
		g = hz
		h = e
		i = d
		j = c
		k = cJ
		goto a
	}
	pT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	pU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pV = m.G9
	pW = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[97])))
	if pU != pV {
		goto cA
	}
	pX = m.Env.PyDict_SetItem(m, b, hA, an)
	a = m.M
	hB = pX
cB:
	hC = 0
	if hC <= hB {
		goto cC
	}
	s = b
	t = hz
	q = e
	u = d
	v = an
	w = c
	x = hC
	y = 0
	goto d
cA:
	pY = m.Env.PyObject_SetItem(m, b, hA, an)
	a = m.M
	hB = pY
	goto cB
cC:
	hD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hD {
		goto i
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hE
	if hE == 0 {
		hY = an
		goto aj
	}
	goto i
cu:
	p5 = m.Env.PyObject_SetItem(m, b, hH, ao)
	a = m.M
	hI = p5
	goto cv
cw:
	hK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hK {
		goto am
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hL
	if hL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
am:
	hM = 176
	cL = 0
	bL = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[92])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[43])))
	p8 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[11])))
	p9 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[98])))
	ap = Fn9570(m, bL+818752, cL, p6, cL, p7, p8, p9)
	a = m.M
	if ap == cL {
		f = b
		g = hM
		h = e
		i = d
		j = c
		k = cL
		goto a
	}
	qa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	qb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qc = m.G9
	qd = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[94])))
	if qb != qc {
		goto cD
	}
	qe = m.Env.PyDict_SetItem(m, b, hN, ap)
	a = m.M
	hO = qe
cE:
	hP = 0
	if hP <= hO {
		goto cF
	}
	s = b
	t = hM
	q = e
	u = d
	v = ap
	w = c
	x = hP
	y = 0
	goto d
cD:
	qf = m.Env.PyObject_SetItem(m, b, hN, ap)
	a = m.M
	hO = qf
	goto cE
cF:
	hQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hQ {
		goto an
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hR
	if hR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
an:
	hS = 179
	cM = 0
	bM = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[95])))
	qh = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[43])))
	qi = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[11])))
	qj = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[99])))
	aq = Fn9570(m, bM+818768, cM, qg, cM, qh, qi, qj)
	a = m.M
	if aq == cM {
		f = b
		g = hS
		h = e
		i = d
		j = c
		k = cM
		goto a
	}
	qk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	ql = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qm = m.G9
	qn = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[97])))
	if ql != qm {
		goto cG
	}
	qo = m.Env.PyDict_SetItem(m, b, hT, aq)
	a = m.M
	hU = qo
cH:
	hV = 0
	if hV <= hU {
		goto cI
	}
	s = b
	t = hS
	q = e
	u = d
	v = aq
	w = c
	x = hV
	y = 0
	goto d
cG:
	qp = m.Env.PyObject_SetItem(m, b, hT, aq)
	a = m.M
	hU = qp
	goto cH
cI:
	hW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hW {
		goto i
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hX
	if hX != 0 {
		goto i
	}
	hY = aq
	goto aj
cr:
	qz = m.Env.PyObject_SetItem(m, b, h0, ar)
	a = m.M
	h1 = qz
	goto cs
ct:
	h3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < h3 {
		goto ao
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = h4
	if h4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ao:
	h5 = 228
	cN = 0
	bO = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[100])))
	qB = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[43])))
	qC = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[11])))
	qD = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[101])))
	as = Fn9570(m, bO+818800, cN, qA, cN, qB, qC, qD)
	a = m.M
	if as == cN {
		f = b
		g = h5
		h = e
		i = d
		j = c
		k = cN
		goto a
	}
	qE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	qF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qG = m.G9
	qH = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[102])))
	if qF != qG {
		goto cJ
	}
	qI = m.Env.PyDict_SetItem(m, b, h6, as)
	a = m.M
	h7 = qI
cK:
	h8 = 0
	if h8 <= h7 {
		goto cL
	}
	s = b
	t = h5
	q = e
	u = d
	v = as
	w = c
	x = h8
	y = 0
	goto d
cJ:
	qJ = m.Env.PyObject_SetItem(m, b, h6, as)
	a = m.M
	h7 = qJ
	goto cK
cL:
	h9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h9 {
		goto ap
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ia
	if ia != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ap:
	ib = 234
	cO = 0
	bP = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[103])))
	qL = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[43])))
	qM = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[11])))
	qN = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[104])))
	at = Fn9570(m, bP+818816, cO, qK, cO, qL, qM, qN)
	a = m.M
	if at == cO {
		f = b
		g = ib
		h = e
		i = d
		j = c
		k = cO
		goto a
	}
	qO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	qP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qQ = m.G9
	qR = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[105])))
	if qP != qQ {
		goto cM
	}
	qS = m.Env.PyDict_SetItem(m, b, ic, at)
	a = m.M
	id = qS
cN:
	ie = 0
	if ie <= id {
		goto cO
	}
	s = b
	t = ib
	q = e
	u = d
	v = at
	w = c
	x = ie
	y = 0
	goto d
cM:
	qT = m.Env.PyObject_SetItem(m, b, ic, at)
	a = m.M
	id = qT
	goto cN
cO:
	ig = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ig {
		goto aq
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ih
	if ih != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aq:
	ii = 238
	cP = 0
	bQ = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[106])))
	qV = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[43])))
	qW = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[11])))
	qX = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[107])))
	au = Fn9570(m, bQ+818832, cP, qU, cP, qV, qW, qX)
	a = m.M
	if au == cP {
		f = b
		g = ii
		h = e
		i = d
		j = c
		k = cP
		goto a
	}
	qY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q0 = m.G9
	q1 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[108])))
	if qZ != q0 {
		goto cP
	}
	q2 = m.Env.PyDict_SetItem(m, b, ij, au)
	a = m.M
	ik = q2
cQ:
	il = 0
	if il <= ik {
		goto cR
	}
	s = b
	t = ii
	q = e
	u = d
	v = au
	w = c
	x = il
	y = 0
	goto d
cP:
	q3 = m.Env.PyObject_SetItem(m, b, ij, au)
	a = m.M
	ik = q3
	goto cQ
cR:
	im = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < im {
		goto ar
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = in
	if in != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ar:
	io = 241
	cQ = 0
	bR = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[109])))
	q5 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[43])))
	q6 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[11])))
	q7 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[110])))
	av = Fn9570(m, bR+818848, cQ, q4, cQ, q5, q6, q7)
	a = m.M
	if av == cQ {
		f = b
		g = io
		h = e
		i = d
		j = c
		k = cQ
		goto a
	}
	q8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ra = m.G9
	rb = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[111])))
	if q9 != ra {
		goto cS
	}
	rc = m.Env.PyDict_SetItem(m, b, ip, av)
	a = m.M
	iq = rc
cT:
	ir = 0
	if ir <= iq {
		goto cU
	}
	s = b
	t = io
	q = e
	u = d
	v = av
	w = c
	x = ir
	y = 0
	goto d
cS:
	rd = m.Env.PyObject_SetItem(m, b, ip, av)
	a = m.M
	iq = rd
	goto cT
cU:
	is = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < is {
		goto as
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = it
	if it != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	iu = 263
	dG = 0
	bS = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[112])))
	rf = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[43])))
	rg = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[11])))
	rh = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[113])))
	aw = Fn9570(m, bS+818864, 8, re, dG, rf, rg, rh)
	a = m.M
	if aw == dG {
		f = b
		g = iu
		h = e
		i = d
		j = c
		k = dG
		goto a
	}
	ri = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	rj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rk = m.G9
	rl = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[114])))
	if rj != rk {
		goto cV
	}
	rm = m.Env.PyDict_SetItem(m, b, iv, aw)
	a = m.M
	iw = rm
cW:
	ix = 0
	if ix <= iw {
		goto cX
	}
	s = b
	t = iu
	q = e
	u = d
	v = aw
	w = c
	x = ix
	y = 0
	goto d
cV:
	rn = m.Env.PyObject_SetItem(m, b, iv, aw)
	a = m.M
	iw = rn
	goto cW
cX:
	iy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iy {
		goto at
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iz
	if iz != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
at:
	iA = 278
	cR = 0
	bT = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[115])))
	rp = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[43])))
	rq = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[11])))
	rr = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[116])))
	ax = Fn9570(m, bT+818880, cR, ro, cR, rp, rq, rr)
	a = m.M
	if ax == cR {
		f = b
		g = iA
		h = e
		i = d
		j = c
		k = cR
		goto a
	}
	rs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	rt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ru = m.G9
	rv = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[117])))
	if rt != ru {
		goto cY
	}
	rw = m.Env.PyDict_SetItem(m, b, iB, ax)
	a = m.M
	iC = rw
cZ:
	iD = 0
	if iD <= iC {
		goto c0
	}
	s = b
	t = iA
	q = e
	u = d
	v = ax
	w = c
	x = iD
	y = 0
	goto d
cY:
	rx = m.Env.PyObject_SetItem(m, b, iB, ax)
	a = m.M
	iC = rx
	goto cZ
c0:
	iE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iE {
		goto au
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iF
	if iF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
au:
	iG = 288
	cS = 0
	bU = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[118])))
	rz = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[43])))
	rA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[11])))
	rB = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[119])))
	ay = Fn9570(m, bU+818896, cS, ry, cS, rz, rA, rB)
	a = m.M
	if ay == cS {
		f = b
		g = iG
		h = e
		i = d
		j = c
		k = cS
		goto a
	}
	rC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	rD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rE = m.G9
	rF = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[120])))
	if rD != rE {
		goto c1
	}
	rG = m.Env.PyDict_SetItem(m, b, iH, ay)
	a = m.M
	iI = rG
c2:
	iJ = 0
	if iJ <= iI {
		goto c3
	}
	s = b
	t = iG
	q = e
	u = d
	v = ay
	w = c
	x = iJ
	y = 0
	goto d
c1:
	rH = m.Env.PyObject_SetItem(m, b, iH, ay)
	a = m.M
	iI = rH
	goto c2
c3:
	iK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iK {
		goto av
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iL
	if iL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
av:
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[42])))
	az = Fn9573(m, d, rJ, c, b)
	a = m.M
	if az == 0 {
		f = b
		g = 13
		h = e
		i = d
		j = c
		k = 0
		goto a
	}
	rK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	Fn9574(m, e, az)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iM {
		goto aw
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iN
	if iN != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	iO = 0
	iP = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[11])))
	rM = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[42])))
	rN = m.Env.PyDict_SetItem(m, rL, rM, az)
	a = m.M
	if !(iO <= rN) {
		z = b
		A = 13
		B = d
		C = az
		D = c
		E = iO
		F = 0
		goto e
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iQ {
		goto ax
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iR
	if iR != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ax:
	iS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iS {
		goto ay
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = iT
	if iT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ay:
	iU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iU {
		goto az
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iV
	if iV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
az:
	iW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iW {
		goto aA
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iX
	if iX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[34])))
	aA = Fn9566(m, rP)
	a = m.M
	if aA == 0 {
		l = 1
		n = 297
		goto b
	}
	rQ = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[121])))
	rR = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(rR)+72))
	if iZ == 0 {
		goto c4
	}
	rS = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, aA, iY)
	a = m.M
	aQ = rS
c5:
	if aQ != 0 {
		goto c6
	}
	cT = 0
	aZ = cT
	a0 = 297
	a1 = cT
	a2 = aA
	a3 = cT
	a4 = cT
	goto k
c4:
	rT = m.Env.PyObject_GetAttr(m, aA, iY)
	a = m.M
	aQ = rT
	goto c5
c6:
	i0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < i0 {
		goto aB
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = i1
	if i1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aQ
	i2 = 297
	i3 = 0
	H = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if H == 0 {
		i4 = 0
		aU = i4
		aV = i2
		aW = aQ
		aX = i4
		aY = i3
		goto h
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < i5 {
		goto aC
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = i6
	if i6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aC:
	i7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < i7 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = i7 + 1
c7:
	r = Fn9567(m, H)
	a = m.M
	if r == 0 {
		aU = 0
		aV = i2
		aW = H
		aX = H
		aY = i3
		goto h
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < i8 {
		goto aD
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = i9
	if i9 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aD:
	J = Fn9568(m, r)
	a = m.M
	if J == 0 {
		dH = 0
		aZ = r
		a0 = 297
		a1 = dH
		a2 = H
		a3 = dH
		a4 = dH
		goto k
	}
	cU = 297
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[122])))
	rU = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[43])))
	o = Fn9569(m, J, r, jb, jb, rU)
	a = m.M
	if o == 0 {
		aU = r
		aV = cU
		aW = J
		aX = H
		aY = 0
		goto h
	}
	if r == H {
		goto c8
	}
	jc = 0
	rV = m.G1
	rW = m.Env.PyDict_SetItemString(m, o, rV+104743, H)
	a = m.M
	if !(jc <= rW) {
		z = r
		A = cU
		B = J
		C = o
		D = H
		E = jc
		F = 0
		goto e
	}
c8:
	jd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jd {
		goto aE
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = je
	if je != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aE:
	dI = 0
	bV = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[123])))
	rY = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[43])))
	rZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[11])))
	r0 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[124])))
	aB = Fn9570(m, bV+818912, dI, rX, dI, rY, rZ, r0)
	a = m.M
	if aB != 0 {
		goto c9
	}
	kL = dI
	kM = 0
da:
	z = r
	A = 299
	B = J
	C = o
	D = kL
	E = kM
	F = 0
	goto e
c9:
	r1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	r2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	r3 = m.G9
	r4 = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[47])))
	if r2 != r3 {
		goto db
	}
	r5 = m.Env.PyDict_SetItem(m, o, jf, aB)
	a = m.M
	jg = r5
dc:
	jh = 0
	if jh <= jg {
		goto dd
	}
	kL = aB
	kM = jh
	goto da
db:
	r6 = m.Env.PyObject_SetItem(m, o, jf, aB)
	a = m.M
	jg = r6
	goto dc
dd:
	ji = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ji {
		goto aF
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jj
	if jj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aF:
	dJ = 0
	bW = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[125])))
	r8 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[43])))
	r9 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[11])))
	sa = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[126])))
	aC = Fn9570(m, bW+818928, dJ, r7, dJ, r8, r9, sa)
	a = m.M
	if aC != 0 {
		goto de
	}
	kJ = dJ
	kK = 0
df:
	z = r
	A = 305
	B = J
	C = o
	D = kJ
	E = kK
	F = 0
	goto e
de:
	sb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	sc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	sd = m.G9
	se = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[127])))
	if sc != sd {
		goto dg
	}
	sf = m.Env.PyDict_SetItem(m, o, jk, aC)
	a = m.M
	jl = sf
dh:
	jm = 0
	if jm <= jl {
		goto di
	}
	kJ = aC
	kK = jm
	goto df
dg:
	sg = m.Env.PyObject_SetItem(m, o, jk, aC)
	a = m.M
	jl = sg
	goto dh
di:
	jn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jn {
		goto aG
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jo
	if jo != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aG:
	dK = 0
	bX = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[128])))
	si = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[43])))
	sj = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[11])))
	sk = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[129])))
	aD = Fn9570(m, bX+818944, dK, sh, dK, si, sj, sk)
	a = m.M
	if aD != 0 {
		goto dj
	}
	kH = dK
	kI = 0
dk:
	z = r
	A = 308
	B = J
	C = o
	D = kH
	E = kI
	F = 0
	goto e
dj:
	sl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	sm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	sn = m.G9
	so = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[50])))
	if sm != sn {
		goto dl
	}
	sp = m.Env.PyDict_SetItem(m, o, jp, aD)
	a = m.M
	jq = sp
dm:
	jr = 0
	if jr <= jq {
		goto dn
	}
	kH = aD
	kI = jr
	goto dk
dl:
	sq = m.Env.PyObject_SetItem(m, o, jp, aD)
	a = m.M
	jq = sq
	goto dm
dn:
	js = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < js {
		goto aH
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jt
	if jt != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aH:
	dL = 0
	bY = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[130])))
	ss = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[43])))
	st = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[11])))
	su = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[131])))
	aE = Fn9570(m, bY+818960, dL, sr, dL, ss, st, su)
	a = m.M
	if aE != 0 {
		goto do
	}
	kF = dL
	kG = 0
dp:
	z = r
	A = 311
	B = J
	C = o
	D = kF
	E = kG
	F = 0
	goto e
do:
	sv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	sw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	sx = m.G9
	sy = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[132])))
	if sw != sx {
		goto dq
	}
	sz = m.Env.PyDict_SetItem(m, o, ju, aE)
	a = m.M
	jv = sz
dr:
	jw = 0
	if jw <= jv {
		goto ds
	}
	kF = aE
	kG = jw
	goto dp
dq:
	sA = m.Env.PyObject_SetItem(m, o, ju, aE)
	a = m.M
	jv = sA
	goto dr
ds:
	jx = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jx {
		goto aI
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jy
	if jy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aI:
	dM = 0
	bZ = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[133])))
	sC = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[43])))
	sD = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[11])))
	sE = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[134])))
	aF = Fn9570(m, bZ+818976, dM, sB, dM, sC, sD, sE)
	a = m.M
	if aF != 0 {
		goto dt
	}
	kD = dM
	kE = 0
du:
	z = r
	A = 316
	B = J
	C = o
	D = kD
	E = kE
	F = 0
	goto e
dt:
	sF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	sG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	sH = m.G9
	sI = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[135])))
	if sG != sH {
		goto dv
	}
	sJ = m.Env.PyDict_SetItem(m, o, jz, aF)
	a = m.M
	jA = sJ
dw:
	jB = 0
	if jB <= jA {
		goto dx
	}
	kD = aF
	kE = jB
	goto du
dv:
	sK = m.Env.PyObject_SetItem(m, o, jz, aF)
	a = m.M
	jA = sK
	goto dw
dx:
	jC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jC {
		goto aJ
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jD
	if jD != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aJ:
	dN = 0
	b0 = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[136])))
	sM = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[43])))
	sN = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[11])))
	sO = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[137])))
	aG = Fn9570(m, b0+818992, dN, sL, dN, sM, sN, sO)
	a = m.M
	if aG != 0 {
		goto dy
	}
	kB = dN
	kC = 0
dz:
	z = r
	A = 319
	B = J
	C = o
	D = kB
	E = kC
	F = 0
	goto e
dy:
	sP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	sQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	sR = m.G9
	sS = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[138])))
	if sQ != sR {
		goto dA
	}
	sT = m.Env.PyDict_SetItem(m, o, jE, aG)
	a = m.M
	jF = sT
dB:
	jG = 0
	if jG <= jF {
		goto dC
	}
	kB = aG
	kC = jG
	goto dz
dA:
	sU = m.Env.PyObject_SetItem(m, o, jE, aG)
	a = m.M
	jF = sU
	goto dB
dC:
	jH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jH {
		goto aK
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jI
	if jI != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aK:
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[122])))
	aR = Fn9573(m, J, sW, r, o)
	a = m.M
	if aR == 0 {
		dO = 0
		z = r
		A = cU
		B = J
		C = o
		D = dO
		E = dO
		F = dO
		goto e
	}
	sX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	jJ = 0
	jK = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[11])))
	sZ = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[122])))
	s0 = m.Env.PyDict_SetItem(m, sY, sZ, aR)
	a = m.M
	if !(jJ <= s0) {
		z = r
		A = cU
		B = J
		C = o
		D = aR
		E = jJ
		F = 0
		goto e
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jL {
		goto aL
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jM
	if jM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aL:
	jN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jN {
		goto aM
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jO
	if jO != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aM:
	jP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jP {
		goto aN
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jQ
	if jQ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aN:
	jR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jR {
		goto aO
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jS
	if jS != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aO:
	s1 = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[122])))
	aH = Fn9566(m, s2)
	a = m.M
	if aH == 0 {
		l = 1
		n = 323
		goto b
	}
	s3 = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[34])))
	aI = Fn9566(m, s4)
	a = m.M
	if aI != 0 {
		goto dD
	}
	kv = aH
	kw = 324
	kx = 0
dE:
	ky = 0
	cd = kv
	ce = kw
	cf = ky
	cg = kx
	ch = ky
	goto B
dF:
	kz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kz {
		goto g
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = kA
	if kA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto g
dD:
	s5 = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[139])))
	s6 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(s6)+72))
	if jU == 0 {
		goto dG
	}
	s7 = m.T0[jU].(func(*base.Module, int32, int32) int32)(m, aI, jT)
	a = m.M
	aS = s7
dH:
	if aS != 0 {
		goto dI
	}
	jV = 0
	aU = aH
	aV = 324
	aW = aI
	aX = jV
	aY = jV
	goto h
dG:
	s8 = m.Env.PyObject_GetAttr(m, aI, jT)
	a = m.M
	aS = s8
	goto dH
dI:
	jW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jW {
		goto aP
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jX
	if jX != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = aS
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aH
	I = m.Env.PyTuple_FromArray(m, p+48, int32(2))
	a = m.M
	if I == 0 {
		jY = 0
		cd = aH
		ce = 323
		cf = aS
		cg = jY
		ch = jY
		goto B
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jZ {
		goto aQ
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = j0
	if j0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aQ:
	j1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < j1 {
		goto aR
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = j2
	if j2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aR:
	j3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < j3 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = j3 + 1
dJ:
	cV = 323
	K = Fn9567(m, I)
	a = m.M
	if K == 0 {
		cW = 0
		z = cW
		A = cV
		B = I
		C = I
		D = cW
		E = cW
		F = cW
		goto e
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < j4 {
		goto aS
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = j5
	if j5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aS:
	j6 = 0
	W = Fn9568(m, K)
	a = m.M
	if W == 0 {
		aU = K
		aV = cV
		aW = I
		aX = 0
		aY = j6
		goto h
	}
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[140])))
	s9 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[43])))
	T = Fn9569(m, W, K, j8, j8, s9)
	a = m.M
	if T == 0 {
		j9 = 0
		z = K
		A = cV
		B = I
		C = W
		D = j9
		E = j6
		F = j9
		goto e
	}
	if K == I {
		goto dK
	}
	ka = 0
	ta = m.G1
	tb = m.Env.PyDict_SetItemString(m, T, ta+104743, I)
	a = m.M
	if !(ka <= tb) {
		z = K
		A = cV
		B = I
		C = W
		D = T
		E = ka
		F = 0
		goto e
	}
dK:
	kb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kb {
		goto aT
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kc
	if kc != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aT:
	dP = 0
	b1 = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[141])))
	td = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[43])))
	te = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[11])))
	tf = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[142])))
	aJ = Fn9570(m, b1+819008, dP, tc, dP, td, te, tf)
	a = m.M
	if aJ == 0 {
		aZ = K
		a0 = 326
		a1 = W
		a2 = T
		a3 = 0
		a4 = dP
		goto k
	}
	tg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	th = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ti = m.G9
	tj = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[143])))
	if th != ti {
		goto dL
	}
	tk = m.Env.PyDict_SetItem(m, T, kd, aJ)
	a = m.M
	ke = tk
dM:
	kf = 0
	if kf <= ke {
		goto dN
	}
	z = K
	A = 326
	B = aJ
	C = W
	D = T
	E = kf
	F = 0
	goto e
dL:
	tl = m.Env.PyObject_SetItem(m, T, kd, aJ)
	a = m.M
	ke = tl
	goto dM
dN:
	kg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kg {
		goto aU
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kh
	if kh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aU:
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[140])))
	aT = Fn9573(m, W, tn, K, T)
	a = m.M
	if aT == 0 {
		ki = 0
		aZ = K
		a0 = 323
		a1 = W
		a2 = T
		a3 = ki
		a4 = ki
		goto k
	}
	to = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	kj = 0
	kk = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[11])))
	tq = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[140])))
	tr = m.Env.PyDict_SetItem(m, tp, tq, aT)
	a = m.M
	if !(kj <= tr) {
		z = K
		A = 323
		B = aT
		C = W
		D = T
		E = kj
		F = 0
		goto e
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kl {
		goto aV
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = km
	if km != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aV:
	kn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kn {
		goto aW
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ko
	if ko != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aW:
	kp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kp {
		goto aX
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kq
	if kq != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aX:
	kr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kr {
		goto aY
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ks
	if ks != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aY:
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl == 0 {
		goto c
	}
	kt = 0
	ku = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[11])))
	tt = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[144])))
	tu = m.Env.PyDict_SetItem(m, ts, tt, bl)
	a = m.M
	if kt <= tu {
		goto dF
	}
	kv = bl
	kw = 1
	kx = kt
	goto dE
a3:
	tC = m.Env.PyErr_Occurred(m)
	a = m.M
	if tC != 0 {
		goto g
	}
	tD = m.G1
	tE = m.G3
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	m.Env.PyErr_SetString(m, tF, tD+23111)
	a = m.M
	goto g
a5:
	lh = 0
	goto a6
}
func Fn12223(m *base.Module, l0 int32) int32 {
	a := m.M
	var j1, r, j2, cQ, j3, j4, j5, cR, cS, bS, b7, cT, cU, cV, cW, cX int32
	var cY, b8, j6, j7, j8, j9, b9, cZ, ca, c0, ka, c1, cb, kb, c2, kc int32
	var c3, c4, c5, c6, c7, c8, c9, cc, X, a6, da, db, cd, kd, ke, aX int32
	var bT, aI, kf, kg, dc, dd, kh, de, df, ce, a7, ki, kj, cf, bU, cg int32
	var ch, bV, bW, ci, cj, bX, ck, kk, kl, dg, dh, bY, km, bZ, di, dj int32
	var kn, dk, dl, cl, b0, dm, ko, dn, do, cm, cn, dp, dq, dr, ds, dt int32
	var co, b1, kp, kq, kr, du, a8, ks, dv, kt, dw, ku, dx, dy, kv, a9 int32
	var ba, dz, dA, dB, dC, dD, kw, dE, kx, ky, kz, dF, bb, dG, dH, dI int32
	var dJ, kA, kB, dK, kC, kD, kE, kF, cp, kG, kH, kI, kJ, cq, kK, kL int32
	var dL, kM, kN, kO, kP, kQ, kR, aJ, cr, kS, kT, kU, kV, b2, kW, dM int32
	var kX, kY, k, kZ, k0, dN, dO, dP, k1, k2, dQ, cs, dR, bc, k3, k4 int32
	var k5, k6, ac, k7, k8, ct, dS, k9, la, lb, dT, lc, ld, dU, dV, dW int32
	var dX, dY, bd, le, lf, lg, lh, ad, li, lj, cu, dZ, lk, ll, lm, d0 int32
	var ln, lo, d1, d2, d3, d4, d5, be, lp, lq, lr, ls, ai, lt, lu, lv int32
	var lw, d6, lx, ly, d7, d8, d9, ea, eb, bf, lz, lA, lB, lC, aj, lD int32
	var lE, lF, lG, ec, lH, lI, ed, ee, ef, eg, eh, bg, lJ, lK, lL, lM int32
	var ak, lN, lO, lP, lQ, ei, lR, lS, ej, ek, el, em, en, bh, lT, lU int32
	var lV, lW, al, lX, lY, lZ, l1, eo, l2, l3, ep, eq, er, es, et, l4 int32
	var l5, eu, l6, aK, l7, ev, ew, l8, l9, ma, ex, ey, ez, eA, mb, mc int32
	var aY, eB, eC, P, eD, eE, eF, eG, y, eH, eI, Q, b3, cv, eJ, md int32
	var me, q, eK, mf, mg, eL, eM, mh, mi, eN, eO, eP, mj, mk, eQ, cw int32
	var bi, ml, mm, mn, mo, am, mp, mq, mr, ms, eR, mt, mu, eS, eT, eU int32
	var eV, bj, mv, mw, mx, my, an, eW, mz, mA, mB, mC, eX, mD, mE, eY int32
	var eZ, e0, e1, bk, mF, mG, mH, mI, ao, e2, mJ, mK, mL, mM, e3, mN int32
	var mO, e4, e5, e6, e7, mP, mQ, aL, mR, e8, e9, mS, mT, mU, fa, fb int32
	var fc, fd, fe, ff, fg, fh, mV, mW, aZ, R, fi, fj, fk, fl, b4, o int32
	var fm, fn, fo, s, fp, cx, fq, mX, mY, c, fr, mZ, m0, fs, ft, m1 int32
	var m2, fu, fv, fw, m3, m4, fx, cy, bl, m5, m6, m7, m8, ae, m9, na int32
	var cz, fy, nb, nc, nd, fz, ne, nf, fA, fB, fC, fD, bm, ng, nh, ni int32
	var nj, ap, nk, nl, nm, nn, fE, no, np, fF, fG, fH, fI, bn, nq, nr int32
	var ns, nt, aq, nu, nv, nw, nx, fJ, ny, nz, fK, fL, fM, fN, bo, nA int32
	var nB, nC, nD, ar, nE, nF, nG, nH, fO, nI, nJ, fP, fQ, fR, fS, bp int32
	var nK, nL, nM, nN, as, nO, nP, nQ, nR, fT, nS, nT, fU, fV, fW, fX int32
	var bq, nU, nV, nW, nX, at, nY, nZ, n0, n1, fY, n2, n3, fZ, f0, f1 int32
	var f2, br, n4, n5, n6, n7, au, n8, n9, oa, ob, f3, oc, od, f4, f5 int32
	var f6, f7, bs, oe, of, og, oh, av, oi, oj, ok, ol, f8, om, on, f9 int32
	var ga, gb, gc, oo, op, aM, oq, gd, ge, or, os, ot, gf, gg, gh, gi int32
	var gj, gk, gl, gm, ou, ov, aN, ow, ox, a0, S, gn, gp, gq, gr, gs int32
	var cA, Y, gt, gu, gv, gw, aa, cB, gx, oy, oz, Z, gy, oA, oB, gz int32
	var gA, oC, oD, gB, gC, gD, oE, oF, gE, cC, gF, oG, oH, aO, oI, gG int32
	var gH, oJ, oK, oL, gI, gJ, gK, gL, gM, gN, gO, gP, oM, oN, a1, T int32
	var gQ, gR, gS, O, gT, gU, gV, W, gW, cD, gX, oO, oP, v, gY, oQ int32
	var oR, gZ, g0, oS, oT, g1, g2, g3, oU, oV, g4, cE, g5, bt, oW, oX int32
	var oY, oZ, af, o0, o1, cF, g6, o2, o3, o4, g7, o5, o6, g8, g9, ha int32
	var hb, hc, bu, o7, o8, o9, pa, aw, pb, pc, pd, pe, hd, pf, pg, he int32
	var hf, hg, hh, ph, pi, aP, hi, pj, hj, hk, pk, pl, pm, hl, hm, hn int32
	var ho, hp, hq, hr, hs, pn, po, a2, ht, hu, U, hv, hw, hx, t, hy int32
	var hz, w, hA, hB, hC, hD, pp, j, hE, pq, pr, hF, hG, ps, pt, hH int32
	var hI, hJ, pu, pv, hK, cG, hL, bv, pw, px, py, pz, ax, pA, pB, pC int32
	var pD, hM, pE, pF, hN, hO, hP, hQ, hR, bw, pG, pH, pI, pJ, ay, pK int32
	var pL, pM, pN, hS, pO, pP, hT, hU, hV, hW, hX, bx, pQ, pR, pS, pT int32
	var az, pU, pV, pW, pX, hY, pY, pZ, hZ, h0, h1, h2, h3, by, p0, p1 int32
	var p2, p3, aA, p4, p5, p6, p7, h4, p8, p9, h5, h6, h7, h8, h9, bz int32
	var qa, qb, qc, qd, aB, qe, qf, qg, qh, ia, qi, qj, ib, ic, id, ie int32
	var ig, bA, qk, ql, qm, qn, aC, qo, qp, qq, qr, ih, qs, qt, ii, ij int32
	var ik, il, qu, qv, aQ, im, qw, in, io, qx, qy, qz, ip, iq, ir, is int32
	var it, iu, iv, iw, qA, qB, a3, V, ix, iy, iz, b5, p, iA, iB, iC int32
	var u, iD, cH, iE, qC, qD, i, iF, qE, qF, iG, iH, iI, x, qG, qH int32
	var iJ, iK, iL, qI, qJ, iM, cI, iN, bB, qK, qL, qM, qN, ab, qO, qP int32
	var qQ, cJ, iO, qR, qS, qT, iP, qU, qV, iQ, iR, iS, iT, bC, qW, qX int32
	var qY, qZ, aD, q0, q1, q2, q3, iU, q4, q5, iV, iW, iX, iY, bD, q6 int32
	var q7, q8, q9, aE, ra, rb, rc, rd, iZ, re, rf, i0, i1, i2, i3, bE int32
	var rg, rh, ri, rj, aF, rk, rl, rm, rn, i4, ro, rp, i5, i6, i7, i8 int32
	var bF, rq, rr, rs, rt, ag, ru, rv, cK, i9, rw, rx, ry, ja, rz, rA int32
	var jb, jc, jd, je, bG, rB, rC, rD, rE, ah, rF, rG, cL, jf, rH, rI int32
	var rJ, jg, rK, rL, jh, ji, jj, jk, bH, rM, rN, rO, rP, aG, rQ, rR int32
	var rS, rT, jl, rU, rV, jm, jn, jo, rW, rX, aH, rY, jp, jq, jr, rZ int32
	var r0, r1, js, jt, ju, jv, jw, jx, jy, jz, a4, jA, jB, r2, r3, r4 int32
	var jC, jD, jE, jF, jG, jH, a5, jI, J, K, L, N, z, A, B, C int32
	var D, d, b, e, f, g, h, jJ, jK, E, F, G, H, I, jL, jM int32
	var bI, bJ, bK, bL, aR, aS, aT, aU, jN, jO, bM, bN, bO, bP, bQ, bR int32
	var jP, jQ, aV, aW, jR, jS, jT, r5, r6, r7, cM, cN, jU, jV, l, n int32
	var r8, jW, r9, sa, cO, jX, b6, sb, jY, jZ, sc, sd, se, sf, sg, sh int32
	var j0, cP int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ka, k7, li, lt, lD, lN, lX, l7, mp, mz, mJ, mR, m9, nk, nu, nE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nO, nY, n8, oi, oq, oI, o0, pb, pj, pA, pK, pU, p4, qe, qo, qw
	_, _, _, _, _, _, _, _, _ = qO, qP, q0, ra, rk, ru, rF, rQ, rY
	j1 = m.G0
	r = j1 - 256
	m.G0 = r
	j2 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[145])))
	if cQ == 0 {
		goto aX
	}
	if cQ != l0 {
		goto aY
	}
	cP = 0
n:
	m.G0 = r + 256
	return cP
aX:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cR {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cR + 1
aZ:
	cS = m.G1
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[145]))) = l0
	bS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[146]))) = bS
	b7 = 0
	if bS != 0 {
		goto a0
	}
	l = b7
	n = 1
b:
	r8 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[145])))
	if jW == 0 {
		goto a1
	}
	r9 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[146])))
	if l^1|base.B2i32(sa == 0) != 0 {
		b6 = jW
		goto a2
	}
	cO = m.G1
	Fn12236(m, cO+20630, n, cO+874)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[145])))
	if jX == 0 {
		goto g
	}
	b6 = jX
a2:
	sb = m.G1
	*(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[145]))) = 0
	jY = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jY {
		goto g
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jZ
	if jZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
g:
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[145])))
	if sh != 0 {
		goto a3
	}
	j0 = -1
a4:
	cP = j0
	goto n
aY:
	j3 = m.G1
	j4 = m.G6
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	m.Env.PyErr_SetString(m, j5, j3+117774)
	a = m.M
	cP = -1
	goto n
a0:
	cT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cT {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cT + 1
a5:
	cU = m.G1
	cV = m.Env.PyImport_AddModuleRef(m, cU+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[147]))) = cV
	if cV == 0 {
		l = b7
		n = 1
		goto b
	}
	cW = m.G1
	cX = m.Env.PyImport_AddModuleRef(m, cW+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[148]))) = cX
	if cX == 0 {
		l = b7
		n = 1
		goto b
	}
	cY = 0
	b8 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[145])))
	j7 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[147])))
	j8 = m.Env.PyObject_SetAttrString(m, j6, b8+104650, j7)
	a = m.M
	if !(cY <= j8) {
		l = cY
		n = 1
		goto b
	}
	j9 = m.G7
	b9 = *(*int32)(unsafe.Add(a, uint32(j9)))
	if b9&-65536 == 51314688 {
		goto a6
	}
	cZ = 16
	*(*int32)(unsafe.Add(a, uint32(r+32))) = int32(uint32(b9) >> 24)
	*(*int32)(unsafe.Add(a, uint32(r+36))) = int32(uint32(b9)>>(uint(cZ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 64424509443
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ca + 20635
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = ca + 61061
	c0 = r + 48
	ka = m.Env.PyOS_snprintf(m, c0, int32(200), ca+91543, r+cZ)
	a = m.M
	c1 = 1
	cb = 0
	kb = m.Env.PyErr_WarnEx(m, cb, c0, c1)
	a = m.M
	if kb < cb {
		l = cb
		n = c1
		goto b
	}
a6:
	c2 = 0
	kc = m.G1
	c3 = m.Env.PyTuple_New(m, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[149]))) = c3
	if c3 == 0 {
		l = c2
		n = 1
		goto b
	}
	c4 = 0
	c5 = m.G1
	c6 = m.Env.PyBytes_FromStringAndSize(m, c5+123923, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[150]))) = c6
	if c6 == 0 {
		l = c4
		n = 1
		goto b
	}
	c7 = 0
	c8 = m.G1
	c9 = m.Env.PyUnicode_FromStringAndSize(m, c8+123923, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[151]))) = c9
	if c9 == 0 {
		l = c7
		n = 1
		goto b
	}
	cc = 0
	X = m.Env.PyBytes_FromStringAndSize(m, cc, int32(4158))
	a = m.M
	if X == cc {
		l = cc
		n = 1
		goto b
	}
	a6 = X + 16
	da = 0
	db = da
	cd = da
a7:
	kd = m.G1
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(kd+559440+cd))))
	aX = db
	bT = ke | 65280
	aI = cd + 1
a8:
	if bT&1 == 0 {
		goto a9
	}
	kf = m.G1
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(kf+559440+aI))))
	*(*uint8)(unsafe.Add(a, uint32(a6+aX))) = uint8(kg)
	dc = 1
	bV = aX + dc
	bW = aI + dc
ba:
	if 4158 <= uint32(bV) {
		goto bb
	}
	if bT&512 == 0 {
		db = bV
		cd = bW
		goto a7
	}
	aX = bV
	bT = int32(uint32(bT) >> 1)
	aI = bW
	goto a8
bb:
	if bW != 2213 {
		goto bc
	}
	ci = 0
	cj = ci
	bX = ci
	ck = ci
bd:
	kk = m.G1
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(kk+558832+bX))))
	dg = kl & 1023
	dh = 0
	bY = m.Env.PyUnicode_DecodeUTF8(m, a6+cj, dg, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = bY
	if bY == dh {
		bZ = bY
		goto o
	}
	if uint32(ck) < 13 {
		bZ = bY
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, r+48)
	a = m.M
	km = *(*int32)(unsafe.Add(a, uint32(r)+48))
	bZ = km
o:
	if bZ != 0 {
		goto be
	}
	di = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < di {
		goto p
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dj
	if dj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	l = 0
	n = 1
	goto b
a9:
	dd = aI + 2
	kh = m.G1
	de = kh + 559440 + aI
	df = int32(*(*int8)(unsafe.Add(a, uint32(de))))
	ce = df & 255
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(de+1))))
	if df <= -1 {
		goto bf
	}
	cf = dd
	bU = a7
	cg = ce
q:
	ch = bU + 3
	if ch == 0 {
		goto bg
	}
	base.MemoryCopy(m, a6+aX, a6+(aX-(cg+bU))+-3, ch)
bg:
	bV = ch + aX
	bW = cf
	goto ba
bf:
	if !(base.I32_extend8_s(a7) < 0) {
		cf = dd
		bU = a7 & 31
		cg = a7<<2&384 + ce
		goto q
	}
	ki = m.G1
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(ki+559440+aI+2))))
	cf = aI + 3
	bU = kj
	cg = a7<<7&16256 + ce
	goto q
bc:
	r5 = m.G1
	r6 = m.G6
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	m.Env.PyErr_SetString(m, r7, r5+89834)
	a = m.M
	cM = 1
	cN = 0
	jU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jU {
		l = cN
		n = cM
		goto b
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jV
	if jV != 0 {
		l = cN
		n = cM
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	l = cN
	n = cM
	goto b
bh:
	cl = dk
	b0 = -80
bi:
	dm = m.G1
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(dm+559360+b0+80))))
	dn = ko & 127
	do = m.Env.PyBytes_FromStringAndSize(m, a6+cl, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm+989924+b0+840))) = do
	if do != 0 {
		goto bj
	}
	cm = 1
	cn = 0
	dp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dp {
		l = cn
		n = cm
		goto b
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dq
	if dq != 0 {
		l = cn
		n = cm
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	l = cn
	n = cm
	goto b
be:
	kn = m.G1
	*(*int32)(unsafe.Add(a, uint32(kn+989924+bX+236))) = bZ
	dk = cj + dg
	dl = ck + 1
	if dl != 131 {
		cj = dk
		bX = bX + 4
		ck = dl
		goto bd
	}
	goto bh
bk:
	ds = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ds {
		goto r
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dt
	if dt != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	co = 236
bl:
	b1 = 1
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp+989924+co)))
	kr = m.Env.PyObject_Hash(m, kq)
	a = m.M
	if kr == -1 {
		goto bm
	}
	du = co + 4
	if du == 840 {
		goto bn
	}
	co = du
	goto bl
bj:
	dr = b0 + 4
	if dr != 0 {
		cl = cl + dn
		b0 = dr
		goto bi
	}
	goto bk
bn:
	a8 = 0
	ks = m.G1
	dv = m.Env.PyLong_FromLong(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[152]))) = dv
	if dv == a8 {
		l = a8
		n = b1
		goto b
	}
	kt = m.G1
	dw = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[153]))) = dw
	if dw == 0 {
		l = a8
		n = b1
		goto b
	}
	ku = m.G1
	dx = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[154]))) = dx
	if dx == 0 {
		l = a8
		n = b1
		goto b
	}
	dy = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if dy == 0 {
		goto i
	}
	kv = m.G1
	a9 = m.Env.PyUnicode_FromStringAndSize(m, kv+112791, int32(9))
	a = m.M
	if a9 == 0 {
		goto i
	}
	ba = m.Env.PyObject_GetItem(m, dy, a9)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dz {
		goto s
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dA
	if dA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
s:
	if ba == 0 {
		goto i
	}
	dB = m.Env.PyObject_IsTrue(m, ba)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dC {
		goto t
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dD
	if dD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
t:
	if dB == -1 {
		goto i
	}
	kw = m.G1
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[155]))) = dB
bo:
	kz = m.G8
	*(*int32)(unsafe.Add(a, uint32(r))) = kz
	dF = 1
	bb = m.Env.PyTuple_Pack(m, dF, r)
	a = m.M
	if bb == 0 {
		goto bp
	}
	dG = m.G1
	dH = Fn12224(m, 0, dG+863280, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[156]))) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dI {
		dK = dH
		goto bq
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dJ
	if dJ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
br:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[156])))
	dK = kB
bq:
	if dK != 0 {
		goto u
	}
bp:
	kC = m.Env.PyErr_Occurred(m)
	a = m.M
	if kC == 0 {
		goto u
	}
	l = dF
	n = 1
	goto b
bm:
	l = 0
	n = b1
	goto b
i:
	dE = 1
	kx = m.G1
	*(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[155]))) = dE
	ky = m.Env.PyErr_Occurred(m)
	a = m.M
	if ky == 0 {
		goto bo
	}
	l = dE
	n = 1
	goto b
u:
	kD = m.Env.PyErr_Occurred(m)
	a = m.M
	if kD != 0 {
		goto f
	}
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[157])))
	if kF == 0 {
		goto bs
	}
	cp = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[145])))
	kH = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[158])))
	kI = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[159])))
	kJ = m.Env.PyObject_SetAttr(m, kG, kH, kI)
	a = m.M
	if kJ < 0 {
		goto f
	}
bs:
	cq = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cq == 0 {
		goto f
	}
	kK = m.G1
	kL = m.Env.PyDict_GetItemString(m, cq, kK+20635)
	a = m.M
	if kL != 0 {
		goto bt
	}
	dL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[145])))
	kN = m.Env.PyDict_SetItemString(m, cq, dL+20635, kM)
	a = m.M
	if kN < 0 {
		goto f
	}
bt:
	kO = Fn12225(m)
	a = m.M
	if kO < 0 {
		goto f
	}
	kP = Fn12226(m)
	a = m.M
	if kP < 0 {
		goto f
	}
	kQ = Fn12227(m)
	a = m.M
	if kQ < 0 {
		goto f
	}
	kR = Fn12228(m)
	a = m.M
	if kR < 0 {
		goto f
	}
	aJ = 1
	cr = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[146])))
	kT = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[160])))
	kU = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[161])))
	kV = m.Env.PyDict_SetItem(m, kS, kT, kU)
	a = m.M
	if 0 <= kV {
		goto bu
	}
	l = aJ
	n = 3
	goto b
f:
	jT = 1
	l = jT
	n = jT
	goto b
bu:
	b2 = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[149])))
	dM = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[162])))
	kX = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[163])))
	kY = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[164])))
	k = Fn12229(m, 0, kW, dM, dM, kX, kY)
	a = m.M
	if k == 0 {
		l = aJ
		n = 9
		goto b
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	k0 = m.G9
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[165])))
	dP = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[166])))
	if kZ != k0 {
		goto bv
	}
	k1 = m.Env.PyDict_SetItem(m, k, dP, dO)
	a = m.M
	dQ = k1
bw:
	cs = 0
	if cs <= dQ {
		goto bx
	}
	J = 12
	K = k
	L = cs
	N = 0
d:
	z = J
	A = K
	B = L
	C = N
	D = 0
c:
	d = z
	b = A
	e = B
	f = C
	g = D
	h = 0
a:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < jJ {
		goto v
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = jK
	if jK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
v:
	if e == 0 {
		bI = d
		bJ = f
		bK = g
		bL = h
		goto k
	}
	E = d
	F = e
	G = f
	H = g
	I = h
e:
	jL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jL {
		bI = E
		bJ = G
		bK = H
		bL = I
		goto k
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jM
	if jM != 0 {
		bI = E
		bJ = G
		bK = H
		bL = I
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	bI = E
	bJ = G
	bK = H
	bL = I
k:
	if bJ == 0 {
		bM = bI
		bN = bK
		bO = bL
		goto l
	}
	aR = bI
	aS = bJ
	aT = bK
	aU = bL
j:
	jN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jN {
		bM = aR
		bN = aT
		bO = aU
		goto l
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jO
	if jO != 0 {
		bM = aR
		bN = aT
		bO = aU
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	bM = aR
	bN = aT
	bO = aU
l:
	if bN == 0 {
		aV = bM
		aW = bO
		goto m
	}
	bP = bM
	bQ = bN
	bR = bO
w:
	jP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jP {
		aV = bP
		aW = bR
		goto m
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jQ
	if jQ != 0 {
		aV = bP
		aW = bR
		goto m
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	aV = bP
	aW = bR
m:
	if aW == 0 {
		l = aJ
		n = aV
		goto b
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jR {
		l = aJ
		n = aV
		goto b
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jS
	if jS != 0 {
		l = aJ
		n = aV
		goto b
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	l = aJ
	n = aV
	goto b
bv:
	k2 = m.Env.PyObject_SetItem(m, k, dP, dO)
	a = m.M
	dQ = k2
	goto bw
bx:
	dR = 14
	bc = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[167])))
	k4 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[163])))
	k5 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[146])))
	k6 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[168])))
	ac = Fn12230(m, bc+862768, k3, k4, k5, k6)
	a = m.M
	if ac == 0 {
		J = dR
		K = k
		L = cs
		N = 0
		goto d
	}
	k7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	k8 = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = ct
	dS = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dS {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dS + 1
by:
	k9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	la = m.G9
	lb = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[170])))
	if k9 != la {
		goto bz
	}
	lc = m.Env.PyDict_SetItem(m, k, dT, ac)
	a = m.M
	dU = lc
bA:
	dV = 0
	if dV <= dU {
		goto bB
	}
	J = dR
	K = k
	L = ac
	N = dV
	goto d
bz:
	ld = m.Env.PyObject_SetItem(m, k, dT, ac)
	a = m.M
	dU = ld
	goto bA
bB:
	dW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dW {
		goto x
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dX
	if dX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	dY = 19
	bd = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[171])))
	lf = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[163])))
	lg = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[146])))
	lh = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[172])))
	ad = Fn12230(m, bd+862784, le, lf, lg, lh)
	a = m.M
	if ad == 0 {
		a5 = dY
		goto h
	}
	li = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	lj = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = cu
	dZ = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dZ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dZ + 1
bC:
	lk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ll = m.G9
	lm = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[173])))
	if lk != ll {
		goto bD
	}
	ln = m.Env.PyDict_SetItem(m, k, d0, ad)
	a = m.M
	d1 = ln
bE:
	d2 = 0
	if d1 < d2 {
		J = dY
		K = k
		L = ad
		N = d2
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d3 {
		goto y
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d4
	if d4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	d5 = 23
	be = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[174])))
	lq = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[163])))
	lr = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[146])))
	ls = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[175])))
	ai = Fn12230(m, be+862800, lp, lq, lr, ls)
	a = m.M
	if ai == 0 {
		a5 = d5
		goto h
	}
	lt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	lu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lv = m.G9
	lw = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[176])))
	if lu != lv {
		goto bF
	}
	lx = m.Env.PyDict_SetItem(m, k, d6, ai)
	a = m.M
	d7 = lx
bG:
	d8 = 0
	if d7 < d8 {
		J = d5
		K = k
		L = ai
		N = d8
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d9 {
		goto z
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ea
	if ea != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
z:
	eb = 27
	bf = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[177])))
	lA = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[163])))
	lB = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[146])))
	lC = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[178])))
	aj = Fn12230(m, bf+862816, lz, lA, lB, lC)
	a = m.M
	if aj == 0 {
		a5 = eb
		goto h
	}
	lD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	lE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lF = m.G9
	lG = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[179])))
	if lE != lF {
		goto bH
	}
	lH = m.Env.PyDict_SetItem(m, k, ec, aj)
	a = m.M
	ed = lH
bI:
	ee = 0
	if ed < ee {
		J = eb
		K = k
		L = aj
		N = ee
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ef {
		goto A
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eg
	if eg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	eh = 37
	bg = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[180])))
	lK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[163])))
	lL = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[146])))
	lM = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[181])))
	ak = Fn12230(m, bg+862832, lJ, lK, lL, lM)
	a = m.M
	if ak == 0 {
		a5 = eh
		goto h
	}
	lN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lP = m.G9
	lQ = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[182])))
	if lO != lP {
		goto bJ
	}
	lR = m.Env.PyDict_SetItem(m, k, ei, ak)
	a = m.M
	ej = lR
bK:
	ek = 0
	if ej < ek {
		J = eh
		K = k
		L = ak
		N = ek
		goto d
	}
	el = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < el {
		goto B
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = em
	if em != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
B:
	en = 41
	bh = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[183])))
	lU = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[163])))
	lV = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[146])))
	lW = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[184])))
	al = Fn12230(m, bh+862848, lT, lU, lV, lW)
	a = m.M
	if al == 0 {
		a5 = en
		goto h
	}
	lX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lZ = m.G9
	l1 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[185])))
	if lY != lZ {
		goto bL
	}
	l2 = m.Env.PyDict_SetItem(m, k, eo, al)
	a = m.M
	ep = l2
bM:
	eq = 0
	if ep < eq {
		J = en
		K = k
		L = al
		N = eq
		goto d
	}
	er = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < er {
		goto C
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = es
	if es != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	et = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[149])))
	l5 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[162])))
	eu = 9
	l6 = m.G8
	aK = Fn12231(m, l6, l5, l4, k)
	a = m.M
	if aK == 0 {
		a5 = eu
		goto h
	}
	l7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	ev = 0
	ew = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[146])))
	l9 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[162])))
	ma = m.Env.PyDict_SetItem(m, l8, l9, aK)
	a = m.M
	if ma < ev {
		J = eu
		K = k
		L = aK
		N = ev
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ex {
		goto D
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ey
	if ey != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
D:
	ez = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ez {
		goto E
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eA
	if eA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[162])))
	aY = Fn12232(m, mc)
	a = m.M
	if aY != 0 {
		goto bN
	}
	l = aJ
	n = 46
	goto b
h:
	jI = 0
	J = a5
	K = k
	L = jI
	N = jI
	goto d
bD:
	lo = m.Env.PyObject_SetItem(m, k, d0, ad)
	a = m.M
	d1 = lo
	goto bE
bF:
	ly = m.Env.PyObject_SetItem(m, k, d6, ai)
	a = m.M
	d7 = ly
	goto bG
bH:
	lI = m.Env.PyObject_SetItem(m, k, ec, aj)
	a = m.M
	ed = lI
	goto bI
bJ:
	lS = m.Env.PyObject_SetItem(m, k, ei, ak)
	a = m.M
	ej = lS
	goto bK
bL:
	l3 = m.Env.PyObject_SetItem(m, k, eo, al)
	a = m.M
	ep = l3
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = aY
	eB = 46
	eC = 0
	P = m.Env.PyTuple_FromArray(m, r+48, int32(1))
	a = m.M
	if P == 0 {
		eD = 0
		z = eB
		A = aY
		B = eD
		C = eD
		D = eC
		goto c
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eE {
		goto F
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eF
	if eF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	eG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eG {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eG + 1
bO:
	y = Fn12233(m, P)
	a = m.M
	if y == 0 {
		z = eB
		A = P
		B = P
		C = 0
		D = eC
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eH {
		goto G
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eI
	if eI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	Q = Fn12234(m, y)
	a = m.M
	if Q != 0 {
		goto bP
	}
	jE = 46
	jF = P
	jG = y
bQ:
	jH = 0
	E = jE
	F = jF
	G = jG
	H = jH
	I = jH
	goto e
bP:
	b3 = 46
	cv = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[186])))
	md = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[163])))
	me = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[187])))
	q = Fn12229(m, Q, y, eJ, eJ, md, me)
	a = m.M
	if q == 0 {
		J = b3
		K = Q
		L = P
		N = y
		goto d
	}
	if y == P {
		goto bR
	}
	eK = 0
	mf = m.G1
	mg = m.Env.PyDict_SetItemString(m, q, mf+104743, P)
	a = m.M
	if mg < eK {
		d = b3
		b = Q
		e = P
		f = y
		g = q
		h = eK
		goto a
	}
bR:
	eL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eL {
		goto H
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eM
	if eM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	mh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mi = m.G9
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[149])))
	eP = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[166])))
	if mh != mi {
		goto bS
	}
	mj = m.Env.PyDict_SetItem(m, q, eP, eO)
	a = m.M
	eQ = mj
bT:
	cw = 0
	if cw <= eQ {
		goto bU
	}
	z = 49
	A = Q
	B = cw
	C = y
	D = q
	goto c
bS:
	mk = m.Env.PyObject_SetItem(m, q, eP, eO)
	a = m.M
	eQ = mk
	goto bT
bU:
	bi = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[188])))
	mm = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[163])))
	mn = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[146])))
	mo = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[189])))
	am = Fn12230(m, bi+862864, ml, mm, mn, mo)
	a = m.M
	if am == 0 {
		d = 51
		b = Q
		e = cw
		f = y
		g = q
		h = 0
		goto a
	}
	mp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	mq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mr = m.G9
	ms = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[190])))
	if mq != mr {
		goto bV
	}
	mt = m.Env.PyDict_SetItem(m, q, eR, am)
	a = m.M
	eS = mt
bW:
	eT = 0
	if eT <= eS {
		goto bX
	}
	d = 51
	b = Q
	e = am
	f = y
	g = q
	h = eT
	goto a
bV:
	mu = m.Env.PyObject_SetItem(m, q, eR, am)
	a = m.M
	eS = mu
	goto bW
bX:
	eU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eU {
		goto I
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eV
	if eV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
I:
	bj = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[191])))
	mw = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[163])))
	mx = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[146])))
	my = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[192])))
	an = Fn12230(m, bj+862880, mv, mw, mx, my)
	a = m.M
	if an == 0 {
		eW = 0
		d = 55
		b = Q
		e = eW
		f = y
		g = q
		h = eW
		goto a
	}
	mz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	mA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mB = m.G9
	mC = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[193])))
	if mA != mB {
		goto bY
	}
	mD = m.Env.PyDict_SetItem(m, q, eX, an)
	a = m.M
	eY = mD
bZ:
	eZ = 0
	if eZ <= eY {
		goto b0
	}
	d = 55
	b = Q
	e = an
	f = y
	g = q
	h = eZ
	goto a
bY:
	mE = m.Env.PyObject_SetItem(m, q, eX, an)
	a = m.M
	eY = mE
	goto bZ
b0:
	e0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e0 {
		goto J
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e1
	if e1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	bk = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[194])))
	mG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[163])))
	mH = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[146])))
	mI = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[195])))
	ao = Fn12230(m, bk+862896, mF, mG, mH, mI)
	a = m.M
	if ao == 0 {
		e2 = 0
		d = 63
		b = Q
		e = e2
		f = y
		g = q
		h = e2
		goto a
	}
	mJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mL = m.G9
	mM = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[196])))
	if mK != mL {
		goto b1
	}
	mN = m.Env.PyDict_SetItem(m, q, e3, ao)
	a = m.M
	e4 = mN
b2:
	e5 = 0
	if e5 <= e4 {
		goto b3
	}
	d = 63
	b = Q
	e = ao
	f = y
	g = q
	h = e5
	goto a
b1:
	mO = m.Env.PyObject_SetItem(m, q, e3, ao)
	a = m.M
	e4 = mO
	goto b2
b3:
	e6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e6 {
		goto K
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e7
	if e7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
K:
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[186])))
	aL = Fn12231(m, Q, mQ, y, q)
	a = m.M
	if aL == 0 {
		z = b3
		A = Q
		B = 0
		C = y
		D = q
		goto c
	}
	mR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	e8 = 0
	e9 = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[146])))
	mT = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[186])))
	mU = m.Env.PyDict_SetItem(m, mS, mT, aL)
	a = m.M
	if mU < e8 {
		d = b3
		b = Q
		e = aL
		f = y
		g = q
		h = e8
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fa {
		goto L
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fb
	if fb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
L:
	fc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fc {
		goto M
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fd
	if fd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	fe = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fe {
		goto N
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ff
	if ff != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	fg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fg {
		goto O
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fh
	if fh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[162])))
	aZ = Fn12232(m, mW)
	a = m.M
	if aZ == 0 {
		l = 1
		n = 72
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = aZ
	R = m.Env.PyTuple_FromArray(m, r+48, int32(1))
	a = m.M
	if R == 0 {
		fi = 0
		aR = 72
		aS = aZ
		aT = fi
		aU = fi
		goto j
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fj {
		goto P
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fk
	if fk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
P:
	fl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fl {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fl + 1
b4:
	b4 = 72
	o = Fn12233(m, R)
	a = m.M
	if o == 0 {
		J = b4
		K = R
		L = 0
		N = R
		goto d
	}
	fm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fm {
		goto Q
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fn
	if fn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Q:
	fo = 0
	s = Fn12234(m, o)
	a = m.M
	if s == 0 {
		fp = 0
		d = b4
		b = R
		e = fp
		f = fp
		g = o
		h = fo
		goto a
	}
	cx = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[197])))
	mX = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[163])))
	mY = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[198])))
	c = Fn12229(m, s, o, fq, fq, mX, mY)
	a = m.M
	if c == 0 {
		d = b4
		b = R
		e = 0
		f = s
		g = o
		h = fo
		goto a
	}
	if o == R {
		goto b5
	}
	fr = 0
	mZ = m.G1
	m0 = m.Env.PyDict_SetItemString(m, c, mZ+104743, R)
	a = m.M
	if m0 < fr {
		d = b4
		b = R
		e = c
		f = s
		g = o
		h = fr
		goto a
	}
b5:
	fs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fs {
		goto R
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ft
	if ft != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m2 = m.G9
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[149])))
	fw = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[166])))
	if m1 != m2 {
		goto b6
	}
	m3 = m.Env.PyDict_SetItem(m, c, fw, fv)
	a = m.M
	fx = m3
b7:
	cy = 0
	if cy <= fx {
		goto b8
	}
	E = 75
	F = c
	G = s
	H = o
	I = cy
	goto e
b6:
	m4 = m.Env.PyObject_SetItem(m, c, fw, fv)
	a = m.M
	fx = m4
	goto b7
b8:
	bl = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[199])))
	m6 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[163])))
	m7 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[146])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[200])))
	ae = Fn12230(m, bl+862912, m5, m6, m7, m8)
	a = m.M
	if ae == 0 {
		E = 77
		F = c
		G = s
		H = o
		I = cy
		goto e
	}
	m9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	na = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = cz
	fy = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fy {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fy + 1
b9:
	nb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nc = m.G9
	nd = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[202])))
	if nb != nc {
		goto ca
	}
	ne = m.Env.PyDict_SetItem(m, c, fz, ae)
	a = m.M
	fA = ne
cb:
	fB = 0
	if fB <= fA {
		goto cc
	}
	d = 77
	b = ae
	e = c
	f = s
	g = o
	h = fB
	goto a
ca:
	nf = m.Env.PyObject_SetItem(m, c, fz, ae)
	a = m.M
	fA = nf
	goto cb
cc:
	fC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fC {
		goto S
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fD
	if fD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	bm = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[203])))
	nh = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[163])))
	ni = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[146])))
	nj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[204])))
	ap = Fn12230(m, bm+862928, ng, nh, ni, nj)
	a = m.M
	if ap == 0 {
		E = 98
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	nk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	nl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nm = m.G9
	nn = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[205])))
	if nl != nm {
		goto cd
	}
	no = m.Env.PyDict_SetItem(m, c, fE, ap)
	a = m.M
	fF = no
ce:
	fG = 0
	if fG <= fF {
		goto cf
	}
	d = 98
	b = ap
	e = c
	f = s
	g = o
	h = fG
	goto a
cd:
	np = m.Env.PyObject_SetItem(m, c, fE, ap)
	a = m.M
	fF = np
	goto ce
cf:
	fH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fH {
		goto T
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fI
	if fI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
T:
	bn = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[206])))
	nr = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[163])))
	ns = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[146])))
	nt = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[207])))
	aq = Fn12230(m, bn+862944, nq, nr, ns, nt)
	a = m.M
	if aq == 0 {
		E = 102
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	nu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	nv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nw = m.G9
	nx = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[208])))
	if nv != nw {
		goto cg
	}
	ny = m.Env.PyDict_SetItem(m, c, fJ, aq)
	a = m.M
	fK = ny
ch:
	fL = 0
	if fL <= fK {
		goto ci
	}
	d = 102
	b = aq
	e = c
	f = s
	g = o
	h = fL
	goto a
cg:
	nz = m.Env.PyObject_SetItem(m, c, fJ, aq)
	a = m.M
	fK = nz
	goto ch
ci:
	fM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fM {
		goto U
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fN
	if fN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
U:
	bo = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[209])))
	nB = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[163])))
	nC = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[146])))
	nD = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[210])))
	ar = Fn12230(m, bo+862960, nA, nB, nC, nD)
	a = m.M
	if ar == 0 {
		E = 108
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	nE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nG = m.G9
	nH = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[211])))
	if nF != nG {
		goto cj
	}
	nI = m.Env.PyDict_SetItem(m, c, fO, ar)
	a = m.M
	fP = nI
ck:
	fQ = 0
	if fQ <= fP {
		goto cl
	}
	d = 108
	b = ar
	e = c
	f = s
	g = o
	h = fQ
	goto a
cj:
	nJ = m.Env.PyObject_SetItem(m, c, fO, ar)
	a = m.M
	fP = nJ
	goto ck
cl:
	fR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fR {
		goto V
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fS
	if fS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
V:
	bp = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[212])))
	nL = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[163])))
	nM = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[146])))
	nN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[213])))
	as = Fn12230(m, bp+862976, nK, nL, nM, nN)
	a = m.M
	if as == 0 {
		E = 116
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	nO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	nP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nQ = m.G9
	nR = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[214])))
	if nP != nQ {
		goto cm
	}
	nS = m.Env.PyDict_SetItem(m, c, fT, as)
	a = m.M
	fU = nS
cn:
	fV = 0
	if fV <= fU {
		goto co
	}
	d = 116
	b = as
	e = c
	f = s
	g = o
	h = fV
	goto a
cm:
	nT = m.Env.PyObject_SetItem(m, c, fT, as)
	a = m.M
	fU = nT
	goto cn
co:
	fW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fW {
		goto W
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fX
	if fX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	bq = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[215])))
	nV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[163])))
	nW = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[146])))
	nX = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[216])))
	at = Fn12230(m, bq+862992, nU, nV, nW, nX)
	a = m.M
	if at == 0 {
		E = 125
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	nY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n0 = m.G9
	n1 = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[217])))
	if nZ != n0 {
		goto cp
	}
	n2 = m.Env.PyDict_SetItem(m, c, fY, at)
	a = m.M
	fZ = n2
cq:
	f0 = 0
	if f0 <= fZ {
		goto cr
	}
	d = 125
	b = at
	e = c
	f = s
	g = o
	h = f0
	goto a
cp:
	n3 = m.Env.PyObject_SetItem(m, c, fY, at)
	a = m.M
	fZ = n3
	goto cq
cr:
	f1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f1 {
		goto X
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f2
	if f2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
X:
	br = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[218])))
	n5 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[163])))
	n6 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[146])))
	n7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[219])))
	au = Fn12230(m, br+863008, n4, n5, n6, n7)
	a = m.M
	if au == 0 {
		E = 134
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	n8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oa = m.G9
	ob = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[220])))
	if n9 != oa {
		goto cs
	}
	oc = m.Env.PyDict_SetItem(m, c, f3, au)
	a = m.M
	f4 = oc
ct:
	f5 = 0
	if f5 <= f4 {
		goto cu
	}
	d = 134
	b = au
	e = c
	f = s
	g = o
	h = f5
	goto a
cs:
	od = m.Env.PyObject_SetItem(m, c, f3, au)
	a = m.M
	f4 = od
	goto ct
cu:
	f6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < f6 {
		goto Y
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f7
	if f7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Y:
	bs = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[221])))
	of = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[163])))
	og = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[146])))
	oh = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[222])))
	av = Fn12230(m, bs+863024, oe, of, og, oh)
	a = m.M
	if av == 0 {
		E = 138
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	oi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	oj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ok = m.G9
	ol = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[223])))
	if oj != ok {
		goto cv
	}
	om = m.Env.PyDict_SetItem(m, c, f8, av)
	a = m.M
	f9 = om
cw:
	ga = 0
	if ga <= f9 {
		goto cx
	}
	d = 138
	b = av
	e = c
	f = s
	g = o
	h = ga
	goto a
cv:
	on = m.Env.PyObject_SetItem(m, c, f8, av)
	a = m.M
	f9 = on
	goto cw
cx:
	gb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gb {
		goto Z
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gc
	if gc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Z:
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[197])))
	aM = Fn12231(m, s, op, o, c)
	a = m.M
	if aM == 0 {
		E = 72
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	oq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	gd = 0
	ge = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[146])))
	os = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[197])))
	ot = m.Env.PyDict_SetItem(m, or, os, aM)
	a = m.M
	if !(gd <= ot) {
		d = 72
		b = aM
		e = c
		f = s
		g = o
		h = gd
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gf {
		goto aa
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gg
	if gg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aa:
	gh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gh {
		goto ab
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gi
	if gi != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	gj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gj {
		goto ac
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gk
	if gk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	gl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gl {
		goto ad
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gm
	if gm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[186])))
	aN = Fn12232(m, ov)
	a = m.M
	if aN == 0 {
		l = 1
		n = 148
		goto b
	}
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[197])))
	a0 = Fn12232(m, ox)
	a = m.M
	if a0 == 0 {
		bP = 148
		bQ = aN
		bR = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = a0
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = aN
	S = m.Env.PyTuple_FromArray(m, r+48, int32(2))
	a = m.M
	if S == 0 {
		aR = 148
		aS = a0
		aT = aN
		aU = 0
		goto j
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gn {
		goto ae
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gp
	if gp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ae:
	gq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gq {
		goto af
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gr
	if gr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
af:
	gs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gs {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = gs + 1
cy:
	cA = 148
	Y = Fn12233(m, S)
	a = m.M
	if Y == 0 {
		gt = 0
		E = cA
		F = S
		G = S
		H = gt
		I = gt
		goto e
	}
	gu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gu {
		goto ag
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gv
	if gv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	gw = 0
	aa = Fn12234(m, Y)
	a = m.M
	if aa == 0 {
		E = cA
		F = S
		G = 0
		H = Y
		I = gw
		goto e
	}
	cB = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[224])))
	oy = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[163])))
	oz = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[225])))
	Z = Fn12229(m, aa, Y, gx, gx, oy, oz)
	a = m.M
	if Z == 0 {
		E = cA
		F = S
		G = aa
		H = Y
		I = gw
		goto e
	}
	if Y == S {
		goto cz
	}
	gy = 0
	oA = m.G1
	oB = m.Env.PyDict_SetItemString(m, Z, oA+104743, S)
	a = m.M
	if !(gy <= oB) {
		d = 148
		b = Z
		e = S
		f = aa
		g = Y
		h = gy
		goto a
	}
cz:
	gz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gz {
		goto ah
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gA
	if gA != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	oC = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	oD = m.G9
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[149])))
	gD = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[166])))
	if oC != oD {
		goto cA
	}
	oE = m.Env.PyDict_SetItem(m, Z, gD, gC)
	a = m.M
	gE = oE
cB:
	cC = 0
	if cC <= gE {
		goto cC
	}
	z = 169
	A = Z
	B = cC
	C = aa
	D = Y
	goto c
cA:
	oF = m.Env.PyObject_SetItem(m, Z, gD, gC)
	a = m.M
	gE = oF
	goto cB
cC:
	gF = 148
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[224])))
	aO = Fn12231(m, aa, oH, Y, Z)
	a = m.M
	if aO == 0 {
		z = gF
		A = Z
		B = cC
		C = aa
		D = Y
		goto c
	}
	oI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	gG = 0
	gH = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[146])))
	oK = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[224])))
	oL = m.Env.PyDict_SetItem(m, oJ, oK, aO)
	a = m.M
	if !(gG <= oL) {
		d = gF
		b = Z
		e = aO
		f = aa
		g = Y
		h = gG
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gI {
		goto ai
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gJ
	if gJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ai:
	gK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gK {
		goto aj
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gL
	if gL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aj:
	gM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gM {
		goto ak
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gN
	if gN != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ak:
	gO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gO {
		goto al
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gP
	if gP != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
al:
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[162])))
	a1 = Fn12232(m, oN)
	a = m.M
	if a1 == 0 {
		l = 1
		n = 172
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = a1
	T = m.Env.PyTuple_FromArray(m, r+48, int32(1))
	a = m.M
	if T == 0 {
		bP = 172
		bQ = a1
		bR = 0
		goto w
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gQ {
		goto am
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gR
	if gR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
am:
	gS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gS {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = gS + 1
cD:
	O = Fn12233(m, T)
	a = m.M
	if O == 0 {
		aR = 172
		aS = T
		aT = T
		aU = 0
		goto j
	}
	gT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gT {
		goto an
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gU
	if gU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	gV = 0
	W = Fn12234(m, O)
	a = m.M
	if W == 0 {
		gW = 0
		d = 172
		b = O
		e = gW
		f = T
		g = gW
		h = gV
		goto a
	}
	cD = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[226])))
	oO = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[163])))
	oP = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[227])))
	v = Fn12229(m, W, O, gX, gX, oO, oP)
	a = m.M
	if v == 0 {
		d = 172
		b = O
		e = 0
		f = T
		g = W
		h = gV
		goto a
	}
	if O == T {
		goto cE
	}
	gY = 0
	oQ = m.G1
	oR = m.Env.PyDict_SetItemString(m, v, oQ+104743, T)
	a = m.M
	if !(gY <= oR) {
		d = 172
		b = O
		e = v
		f = T
		g = W
		h = gY
		goto a
	}
cE:
	gZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gZ {
		goto ao
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g0
	if g0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ao:
	oS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	oT = m.G9
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[149])))
	g3 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[166])))
	if oS != oT {
		goto cF
	}
	oU = m.Env.PyDict_SetItem(m, v, g3, g2)
	a = m.M
	g4 = oU
cG:
	cE = 0
	if cE <= g4 {
		goto cH
	}
	z = 175
	A = O
	B = v
	C = cE
	D = W
	goto c
cF:
	oV = m.Env.PyObject_SetItem(m, v, g3, g2)
	a = m.M
	g4 = oV
	goto cG
cH:
	g5 = 177
	bt = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[228])))
	oX = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[163])))
	oY = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[146])))
	oZ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[229])))
	af = Fn12230(m, bt+863040, oW, oX, oY, oZ)
	a = m.M
	if af == 0 {
		z = g5
		A = O
		B = v
		C = cE
		D = W
		goto c
	}
	o0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	o1 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = cF
	g6 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < g6 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = g6 + 1
cI:
	o2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	o3 = m.G9
	o4 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[230])))
	if o2 != o3 {
		goto cJ
	}
	o5 = m.Env.PyDict_SetItem(m, v, g7, af)
	a = m.M
	g8 = o5
cK:
	g9 = 0
	if g9 <= g8 {
		goto cL
	}
	d = g5
	b = O
	e = v
	f = af
	g = W
	h = g9
	goto a
cJ:
	o6 = m.Env.PyObject_SetItem(m, v, g7, af)
	a = m.M
	g8 = o6
	goto cK
cL:
	ha = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ha {
		goto ap
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hb
	if hb != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ap:
	hc = 189
	bu = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[231])))
	o8 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[163])))
	o9 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[146])))
	pa = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[232])))
	aw = Fn12230(m, bu+863056, o7, o8, o9, pa)
	a = m.M
	if aw == 0 {
		z = hc
		A = O
		B = v
		C = 0
		D = W
		goto c
	}
	pb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	pc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	pd = m.G9
	pe = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[223])))
	if pc != pd {
		goto cM
	}
	pf = m.Env.PyDict_SetItem(m, v, hd, aw)
	a = m.M
	he = pf
cN:
	hf = 0
	if he < hf {
		d = hc
		b = O
		e = v
		f = aw
		g = W
		h = hf
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hg {
		goto aq
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hh
	if hh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aq:
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[226])))
	aP = Fn12231(m, W, pi, O, v)
	a = m.M
	if aP != 0 {
		goto cO
	}
	hi = 0
	d = 172
	b = O
	e = v
	f = hi
	g = W
	h = hi
	goto a
cM:
	pg = m.Env.PyObject_SetItem(m, v, hd, aw)
	a = m.M
	he = pg
	goto cN
cO:
	pj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	hj = 0
	hk = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[146])))
	pl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[226])))
	pm = m.Env.PyDict_SetItem(m, pk, pl, aP)
	a = m.M
	if !(hj <= pm) {
		d = 172
		b = O
		e = v
		f = aP
		g = W
		h = hj
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hl {
		goto ar
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hm
	if hm != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ar:
	hn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hn {
		goto as
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ho
	if ho != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
as:
	hp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hp {
		goto at
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hq
	if hq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
at:
	hr = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hr {
		goto au
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hs
	if hs != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
au:
	pn = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[162])))
	a2 = Fn12232(m, po)
	a = m.M
	if a2 == 0 {
		l = 1
		n = 199
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = a2
	ht = 199
	hu = 0
	U = m.Env.PyTuple_FromArray(m, r+48, int32(1))
	a = m.M
	if U == 0 {
		J = ht
		K = a2
		L = 0
		N = hu
		goto d
	}
	hv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hv {
		goto av
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hw
	if hw != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
av:
	hx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hx {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = hx + 1
cP:
	t = Fn12233(m, U)
	a = m.M
	if t == 0 {
		z = ht
		A = U
		B = 0
		C = hu
		D = U
		goto c
	}
	hy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hy {
		goto aw
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hz
	if hz != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aw:
	w = Fn12234(m, t)
	a = m.M
	if w == 0 {
		hA = 0
		E = 199
		F = t
		G = hA
		H = U
		I = hA
		goto e
	}
	hB = 0
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[233])))
	pp = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[163])))
	j = Fn12229(m, w, t, hD, hD, pp, hB)
	a = m.M
	if j == 0 {
		d = 199
		b = w
		e = t
		f = 0
		g = U
		h = hB
		goto a
	}
	if t == U {
		goto cQ
	}
	hE = 0
	pq = m.G1
	pr = m.Env.PyDict_SetItemString(m, j, pq+104743, U)
	a = m.M
	if !(hE <= pr) {
		d = 199
		b = w
		e = t
		f = j
		g = U
		h = hE
		goto a
	}
cQ:
	hF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hF {
		goto ax
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hG
	if hG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	ps = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pt = m.G9
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[149])))
	hJ = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[166])))
	if ps != pt {
		goto cR
	}
	pu = m.Env.PyDict_SetItem(m, j, hJ, hI)
	a = m.M
	hK = pu
cS:
	cG = 0
	if cG <= hK {
		goto cT
	}
	z = 201
	A = w
	B = t
	C = j
	D = cG
	goto c
cR:
	pv = m.Env.PyObject_SetItem(m, j, hJ, hI)
	a = m.M
	hK = pv
	goto cS
cT:
	hL = 203
	bv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[234])))
	px = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[163])))
	py = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[146])))
	pz = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[235])))
	ax = Fn12230(m, bv+863072, pw, px, py, pz)
	a = m.M
	if ax == 0 {
		z = hL
		A = w
		B = t
		C = j
		D = cG
		goto c
	}
	pA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	pB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pC = m.G9
	pD = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[236])))
	if pB != pC {
		goto cU
	}
	pE = m.Env.PyDict_SetItem(m, j, hM, ax)
	a = m.M
	hN = pE
cV:
	hO = 0
	if hO <= hN {
		goto cW
	}
	d = hL
	b = w
	e = t
	f = j
	g = ax
	h = hO
	goto a
cU:
	pF = m.Env.PyObject_SetItem(m, j, hM, ax)
	a = m.M
	hN = pF
	goto cV
cW:
	hP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hP {
		goto ay
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hQ
	if hQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ay:
	hR = 207
	bw = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[237])))
	pH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[163])))
	pI = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[146])))
	pJ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[238])))
	ay = Fn12230(m, bw+863088, pG, pH, pI, pJ)
	a = m.M
	if ay == 0 {
		J = hR
		K = w
		L = t
		N = j
		goto d
	}
	pK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	pL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pM = m.G9
	pN = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[239])))
	if pL != pM {
		goto cX
	}
	pO = m.Env.PyDict_SetItem(m, j, hS, ay)
	a = m.M
	hT = pO
cY:
	hU = 0
	if hT < hU {
		d = hR
		b = w
		e = t
		f = j
		g = ay
		h = hU
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hV {
		goto az
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hW
	if hW != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
az:
	hX = 215
	bx = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[240])))
	pR = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[163])))
	pS = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[146])))
	pT = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[241])))
	az = Fn12230(m, bx+863104, pQ, pR, pS, pT)
	a = m.M
	if az == 0 {
		J = hX
		K = w
		L = t
		N = j
		goto d
	}
	pU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	pV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pW = m.G9
	pX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[242])))
	if pV != pW {
		goto cZ
	}
	pY = m.Env.PyDict_SetItem(m, j, hY, az)
	a = m.M
	hZ = pY
c0:
	h0 = 0
	if hZ < h0 {
		d = hX
		b = w
		e = t
		f = j
		g = az
		h = h0
		goto a
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h1 {
		goto aA
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h2
	if h2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aA:
	h3 = 219
	by = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[243])))
	p1 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[163])))
	p2 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[146])))
	p3 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[244])))
	aA = Fn12230(m, by+863120, p0, p1, p2, p3)
	a = m.M
	if aA == 0 {
		J = h3
		K = w
		L = t
		N = j
		goto d
	}
	p4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	p5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p6 = m.G9
	p7 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[245])))
	if p5 != p6 {
		goto c1
	}
	p8 = m.Env.PyDict_SetItem(m, j, h4, aA)
	a = m.M
	h5 = p8
c2:
	h6 = 0
	if h5 < h6 {
		d = h3
		b = w
		e = t
		f = j
		g = aA
		h = h6
		goto a
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h7 {
		goto aB
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = h8
	if h8 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aB:
	h9 = 227
	bz = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[246])))
	qb = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[163])))
	qc = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[146])))
	qd = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[247])))
	aB = Fn12230(m, bz+863136, qa, qb, qc, qd)
	a = m.M
	if aB == 0 {
		J = h9
		K = w
		L = t
		N = j
		goto d
	}
	qe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	qf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	qg = m.G9
	qh = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[248])))
	if qf != qg {
		goto c3
	}
	qi = m.Env.PyDict_SetItem(m, j, ia, aB)
	a = m.M
	ib = qi
c4:
	ic = 0
	if ib < ic {
		d = h9
		b = w
		e = t
		f = j
		g = aB
		h = ic
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < id {
		goto aC
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ie
	if ie != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aC:
	ig = 241
	bA = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[249])))
	ql = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[163])))
	qm = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[146])))
	qn = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[250])))
	aC = Fn12230(m, bA+863152, qk, ql, qm, qn)
	a = m.M
	if aC == 0 {
		J = ig
		K = w
		L = t
		N = j
		goto d
	}
	qo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	qp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	qq = m.G9
	qr = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[251])))
	if qp != qq {
		goto c5
	}
	qs = m.Env.PyDict_SetItem(m, j, ih, aC)
	a = m.M
	ii = qs
c6:
	ij = 0
	if ii < ij {
		d = ig
		b = w
		e = t
		f = j
		g = aC
		h = ij
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ik {
		goto aD
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = il
	if il != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aD:
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[233])))
	aQ = Fn12231(m, w, qv, t, j)
	a = m.M
	if aQ != 0 {
		goto c7
	}
	im = 0
	d = 199
	b = w
	e = t
	f = j
	g = im
	h = im
	goto a
cX:
	pP = m.Env.PyObject_SetItem(m, j, hS, ay)
	a = m.M
	hT = pP
	goto cY
cZ:
	pZ = m.Env.PyObject_SetItem(m, j, hY, az)
	a = m.M
	hZ = pZ
	goto c0
c1:
	p9 = m.Env.PyObject_SetItem(m, j, h4, aA)
	a = m.M
	h5 = p9
	goto c2
c3:
	qj = m.Env.PyObject_SetItem(m, j, ia, aB)
	a = m.M
	ib = qj
	goto c4
c5:
	qt = m.Env.PyObject_SetItem(m, j, ih, aC)
	a = m.M
	ii = qt
	goto c6
c7:
	qw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	in = 0
	io = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[146])))
	qy = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[233])))
	qz = m.Env.PyDict_SetItem(m, qx, qy, aQ)
	a = m.M
	if !(in <= qz) {
		d = 199
		b = w
		e = t
		f = j
		g = aQ
		h = in
		goto a
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ip {
		goto aE
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iq
	if iq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aE:
	ir = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ir {
		goto aF
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = is
	if is != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aF:
	it = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < it {
		goto aG
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iu
	if iu != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aG:
	iv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iv {
		goto aH
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iw
	if iw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aH:
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[224])))
	a3 = Fn12232(m, qB)
	a = m.M
	if a3 == 0 {
		l = 1
		n = 253
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = a3
	V = m.Env.PyTuple_FromArray(m, r+48, int32(1))
	a = m.M
	if V == 0 {
		jE = 253
		jF = a3
		jG = 0
		goto bQ
	}
	ix = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ix {
		goto aI
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iy
	if iy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aI:
	iz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iz {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = iz + 1
c8:
	b5 = 253
	p = Fn12233(m, V)
	a = m.M
	if p == 0 {
		J = b5
		K = V
		L = V
		N = 0
		goto d
	}
	iA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iA {
		goto aJ
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iB
	if iB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aJ:
	iC = 0
	u = Fn12234(m, p)
	a = m.M
	if u == 0 {
		iD = 0
		d = b5
		b = V
		e = iD
		f = p
		g = iD
		h = iC
		goto a
	}
	cH = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[252])))
	qC = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[163])))
	qD = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[253])))
	i = Fn12229(m, u, p, iE, iE, qC, qD)
	a = m.M
	if i == 0 {
		d = b5
		b = V
		e = u
		f = p
		g = 0
		h = iC
		goto a
	}
	if p == V {
		goto c9
	}
	iF = 0
	qE = m.G1
	qF = m.Env.PyDict_SetItemString(m, i, qE+104743, V)
	a = m.M
	if qF < iF {
		d = b5
		b = V
		e = u
		f = p
		g = i
		h = iF
		goto a
	}
c9:
	iG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iG {
		goto aK
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iH
	if iH != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aK:
	iI = 0
	x = m.Env.PyList_New(m, iI)
	a = m.M
	if x == 0 {
		E = 253
		F = u
		G = p
		H = i
		I = iI
		goto e
	}
	qG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	qH = m.G9
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[254])))
	iL = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[166])))
	if qG != qH {
		goto da
	}
	qI = m.Env.PyDict_SetItem(m, i, iL, iK)
	a = m.M
	iM = qI
db:
	cI = 0
	if cI <= iM {
		goto dc
	}
	d = 270
	b = x
	e = u
	f = p
	g = i
	h = cI
	goto a
da:
	qJ = m.Env.PyObject_SetItem(m, i, iL, iK)
	a = m.M
	iM = qJ
	goto db
dc:
	iN = 272
	bB = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[255])))
	qL = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[163])))
	qM = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[146])))
	qN = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[256])))
	ab = Fn12230(m, bB+863168, qK, qL, qM, qN)
	a = m.M
	if ab == 0 {
		d = iN
		b = x
		e = u
		f = p
		g = i
		h = cI
		goto a
	}
	qO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	qP = m.Env.PyList_Append(m, x, ab)
	a = m.M
	qQ = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = cJ
	iO = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < iO {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = iO + 1
dd:
	qR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	qS = m.G9
	qT = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[170])))
	if qR != qS {
		goto de
	}
	qU = m.Env.PyDict_SetItem(m, i, iP, ab)
	a = m.M
	iQ = qU
df:
	if 0 <= iQ {
		goto dg
	}
	d = iN
	b = x
	e = u
	f = p
	g = i
	h = ab
	goto a
de:
	qV = m.Env.PyObject_SetItem(m, i, iP, ab)
	a = m.M
	iQ = qV
	goto df
dg:
	iR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iR {
		goto aL
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iS
	if iS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aL:
	iT = 279
	bC = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[257])))
	qX = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[163])))
	qY = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[146])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[258])))
	aD = Fn12230(m, bC+863184, qW, qX, qY, qZ)
	a = m.M
	if aD == 0 {
		z = iT
		A = x
		B = u
		C = p
		D = i
		goto c
	}
	q0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	q1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	q2 = m.G9
	q3 = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[259])))
	if q1 != q2 {
		goto dh
	}
	q4 = m.Env.PyDict_SetItem(m, i, iU, aD)
	a = m.M
	iV = q4
di:
	if iV < 0 {
		d = iT
		b = x
		e = u
		f = p
		g = i
		h = aD
		goto a
	}
	iW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iW {
		goto aM
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iX
	if iX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aM:
	iY = 297
	bD = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[260])))
	q7 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[163])))
	q8 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[146])))
	q9 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[261])))
	aE = Fn12230(m, bD+863200, q6, q7, q8, q9)
	a = m.M
	if aE == 0 {
		z = iY
		A = x
		B = u
		C = p
		D = i
		goto c
	}
	ra = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	rb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	rc = m.G9
	rd = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[262])))
	if rb != rc {
		goto dj
	}
	re = m.Env.PyDict_SetItem(m, i, iZ, aE)
	a = m.M
	i0 = re
dk:
	if i0 < 0 {
		d = iY
		b = x
		e = u
		f = p
		g = i
		h = aE
		goto a
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < i1 {
		goto aN
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = i2
	if i2 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aN:
	i3 = 313
	bE = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[263])))
	rh = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[163])))
	ri = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[146])))
	rj = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[264])))
	aF = Fn12230(m, bE+863216, rg, rh, ri, rj)
	a = m.M
	if aF == 0 {
		z = i3
		A = x
		B = u
		C = p
		D = i
		goto c
	}
	rk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	rl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	rm = m.G9
	rn = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[208])))
	if rl != rm {
		goto dl
	}
	ro = m.Env.PyDict_SetItem(m, i, i4, aF)
	a = m.M
	i5 = ro
dm:
	if i5 < 0 {
		d = i3
		b = x
		e = u
		f = p
		g = i
		h = aF
		goto a
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < i6 {
		goto aO
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = i7
	if i7 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aO:
	i8 = 316
	bF = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[265])))
	rr = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[163])))
	rs = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[146])))
	rt = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[266])))
	ag = Fn12230(m, bF+863232, rq, rr, rs, rt)
	a = m.M
	if ag == 0 {
		z = i8
		A = x
		B = u
		C = p
		D = i
		goto c
	}
	ru = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	rv = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = cK
	i9 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < i9 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = i9 + 1
dn:
	rw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	rx = m.G9
	ry = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[267])))
	if rw != rx {
		goto do
	}
	rz = m.Env.PyDict_SetItem(m, i, ja, ag)
	a = m.M
	jb = rz
dp:
	if jb < 0 {
		d = i8
		b = x
		e = u
		f = p
		g = i
		h = ag
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jc {
		goto aP
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jd
	if jd != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aP:
	je = 332
	bG = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[268])))
	rC = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[163])))
	rD = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[146])))
	rE = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[269])))
	ah = Fn12230(m, bG+863248, rB, rC, rD, rE)
	a = m.M
	if ah == 0 {
		z = je
		A = x
		B = u
		C = p
		D = i
		goto c
	}
	rF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	rG = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(ah)+64)) = cL
	jf = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < jf {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = jf + 1
dq:
	rH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	rI = m.G9
	rJ = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[202])))
	if rH != rI {
		goto dr
	}
	rK = m.Env.PyDict_SetItem(m, i, jg, ah)
	a = m.M
	jh = rK
ds:
	if jh < 0 {
		d = je
		b = x
		e = u
		f = p
		g = i
		h = ah
		goto a
	}
	ji = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ji {
		goto aQ
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jj
	if jj != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aQ:
	jk = 336
	bH = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[270])))
	rN = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[163])))
	rO = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[146])))
	rP = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[271])))
	aG = Fn12230(m, bH+863264, rM, rN, rO, rP)
	a = m.M
	if aG == 0 {
		z = jk
		A = x
		B = u
		C = p
		D = i
		goto c
	}
	rQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	rR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	rS = m.G9
	rT = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[205])))
	if rR != rS {
		goto dt
	}
	rU = m.Env.PyDict_SetItem(m, i, jl, aG)
	a = m.M
	jm = rU
du:
	if jm < 0 {
		d = jk
		b = x
		e = u
		f = p
		g = i
		h = aG
		goto a
	}
	jn = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jn {
		goto aR
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jo
	if jo != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aR:
	rW = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[252])))
	aH = Fn12231(m, u, rX, p, i)
	a = m.M
	if aH != 0 {
		goto dv
	}
	z = 253
	A = x
	B = u
	C = p
	D = i
	goto c
dh:
	q5 = m.Env.PyObject_SetItem(m, i, iU, aD)
	a = m.M
	iV = q5
	goto di
dj:
	rf = m.Env.PyObject_SetItem(m, i, iZ, aE)
	a = m.M
	i0 = rf
	goto dk
dl:
	rp = m.Env.PyObject_SetItem(m, i, i4, aF)
	a = m.M
	i5 = rp
	goto dm
do:
	rA = m.Env.PyObject_SetItem(m, i, ja, ag)
	a = m.M
	jb = rA
	goto dp
dr:
	rL = m.Env.PyObject_SetItem(m, i, jg, ah)
	a = m.M
	jh = rL
	goto ds
dt:
	rV = m.Env.PyObject_SetItem(m, i, jl, aG)
	a = m.M
	jm = rV
	goto du
dv:
	rY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	Fn12235(m, x, aH)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jp {
		goto aS
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jq
	if jq != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	jr = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[146])))
	r0 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[252])))
	r1 = m.Env.PyDict_SetItem(m, rZ, r0, aH)
	a = m.M
	if !(0 <= r1) {
		E = 253
		F = u
		G = p
		H = i
		I = aH
		goto e
	}
	js = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < js {
		goto aT
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jt
	if jt != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aT:
	ju = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ju {
		goto aU
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jv
	if jv != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aU:
	jw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jw {
		goto aV
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jx
	if jx != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aV:
	jy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jy {
		goto aW
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jz
	if jz != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aW:
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		goto f
	}
	jA = 0
	jB = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[146])))
	r3 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[272])))
	r4 = m.Env.PyDict_SetItem(m, r2, r3, a4)
	a = m.M
	if !(jA <= r4) {
		aR = 1
		aS = a4
		aT = 0
		aU = jA
		goto j
	}
	jC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jC {
		goto g
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jD
	if jD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto g
a1:
	sc = m.Env.PyErr_Occurred(m)
	a = m.M
	if sc != 0 {
		goto g
	}
	sd = m.G1
	se = m.G3
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	m.Env.PyErr_SetString(m, sf, sd+20630)
	a = m.M
	goto g
a3:
	j0 = 0
	goto a4
}
func Fn12616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, lE, b, c, lF, lG, cN, ed, lH, lI, lJ, az, lK, lL, bL, lM int32
	var lN, lO, lP, aA, ee, bM, ef, eg, lQ, lR, lS, lT, lU, lV, eh, ei int32
	var ej, ek, bN, lW, lX, lY, lZ, aB, el, bO, em, en, l3, l4, aX, l5 int32
	var l6, l7, l8, eo, ep, eq, bP, l9, ma, mb, mc, aC, er, bQ, es, et int32
	var md, me, aY, mf, bR, mg, mh, mi, mj, aD, eu, bS, ev, ew, ex, mk int32
	var cO, ml, aZ, ey, ez, mm, mn, mo, eA, cP, mp, aE, mq, mr, ms, mt int32
	var aF, eB, bT, eC, eD, mu, eE, mv, eF, mw, mx, ac, cQ, cR, eG, my int32
	var cS, mz, a0, eH, eI, mA, mB, mC, eJ, cT, ad, mD, eK, mE, eL, mF int32
	var mG, ae, eM, eN, cU, eO, eP, eQ, eR, eS, mH, eT, cV, mI, eU, mJ int32
	var mK, af, eV, mL, cW, mM, a1, eW, eX, mN, mO, mP, eY, cX, ag, mQ int32
	var eZ, mR, e0, mS, mT, ah, e1, e2, e3, cY, e4, e5, e6, e7, e8, e9 int32
	var fa, mU, mV, a2, mW, mX, mY, cZ, a3, mZ, m0, a4, fb, fc, a5, m1 int32
	var m2, aG, fd, fe, ff, bU, fg, fh, ai, m3, fi, m4, fj, m5, m6, z int32
	var fk, fl, m7, m8, c0, c1, fm, fn, fo, fp, fq, aH, a6, fr, m9, fs int32
	var na, ft, fu, fv, fw, fx, c2, fy, fz, fA, fB, nb, c3, nc, a7, fC int32
	var fD, nd, ne, nf, fE, A, ng, fF, nh, fG, ni, nj, r, bV, L, fH int32
	var fI, fJ, nk, c4, nl, a8, fK, fL, nm, nn, no, fM, B, np, fN, nq int32
	var fO, nr, ns, aj, fP, fQ, fR, nt, c5, nu, a9, fS, fT, nv, nw, nx int32
	var fU, C, ny, fV, nz, fW, nA, nB, aI, fX, fY, nC, nD, bW, c6, fZ int32
	var f0, f1, f2, ba, aJ, f3, f4, f5, c7, f6, f7, f8, f9, ga, gb, gc int32
	var gd, c8, c9, ge, gf, da, nE, g, nF, gg, gh, nG, nH, nI, gi, nJ int32
	var gj, db, nK, gk, nL, nM, nN, dc, nO, bb, dd, gl, gm, nP, gn, nQ int32
	var nR, nS, nT, nU, gp, nV, gq, nW, bc, de, gr, nX, gs, bX, gt, gu int32
	var gv, gw, df, nY, dg, ak, nZ, gx, dh, gy, di, gz, n0, gA, gB, gC int32
	var n1, dj, n2, bd, gD, gE, n3, n4, n5, gF, D, n6, gG, n7, gH, n8 int32
	var n9, dk, gI, gJ, gK, oa, dl, ob, be, gL, gM, oc, od, oe, gN, E int32
	var of, gO, og, gP, oh, oi, F, bY, gQ, gR, oj, ok, bf, bg, gS, gT int32
	var dm, gU, gV, al, N, bZ, b0, ol, gW, O, gX, gY, gZ, g0, om, g1 int32
	var on, g2, oo, op, aK, g3, g4, am, oq, or, os, b1, b2, g5, g6, g7 int32
	var g8, bh, g9, dn, ha, hb, s, hc, hd, he, hf, do, ot, ou, ov, ow int32
	var hg, hh, hi, hj, hk, bi, hl, dp, ox, oy, G, oz, hm, oA, hn, oB int32
	var oC, t, b3, ho, oD, oE, aL, aM, hp, hq, dq, hr, hs, an, bj, b4 int32
	var b5, oF, ht, bk, hu, hv, dr, hw, hx, oG, oH, oI, b6, hy, hz, hA int32
	var hB, hC, hD, hE, hF, hG, hH, hI, n, o, b7, hJ, hK, hL, hM, hN int32
	var b8, hO, hP, hQ, b9, hR, hS, hT, ds, oJ, P, u, oK, hU, oL, oM int32
	var oN, oO, oP, hV, dt, hW, du, dv, hX, hY, dw, hZ, oQ, bl, h0, oR int32
	var dx, h1, h2, ca, h3, h4, oS, oT, oU, h5, dy, h6, h7, oV, oW, Q int32
	var oX, h8, oY, h9, oZ, o0, H, ia, ib, o1, o2, bm, bn, ic, id, dz int32
	var ie, ig, bo, ao, cb, cc, o3, o4, o5, o6, cd, ih, ii, dA, bp, dB int32
	var dC, ij, ik, ap, o7, o8, o9, pa, pb, pc, dD, il, pd, pe, pf, im int32
	var in, dE, io, ip, ce, pg, ph, pi, pj, pk, pl, pm, dF, R, pn, iq int32
	var bq, ir, cf, is, po, S, aq, ar, as, it, pp, pq, pr, cg, iu, iv int32
	var iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, br, ps, pt, pu int32
	var pv, ch, iI, iJ, ci, iK, pw, T, v, px, iL, py, pz, pA, pB, pC int32
	var iM, dG, iN, dH, dI, iO, iP, dJ, iQ, pD, bs, iR, pE, dK, iS, cj int32
	var iT, ck, iU, iV, pF, pG, cl, iW, iX, pH, iY, dL, pI, iZ, pJ, pK int32
	var I, cm, pL, pM, U, pN, i0, pO, i1, pP, pQ, at, i2, i3, i4, i5 int32
	var i6, i7, i8, i9, pR, aN, dM, pS, cn, pT, pU, pV, ja, V, jb, pW int32
	var pX, pY, jc, jd, je, jf, aO, pZ, p0, W, p1, jg, p2, jh, p3, p4 int32
	var aP, ji, jj, dN, p5, p6, p7, bt, jk, jl, bu, p8, jm, jn, p9, qa int32
	var qb, co, p, q, jo, jp, jq, cp, cq, cr, cs, bv, au, dO, jr, js int32
	var av, qc, qd, qe, qf, qg, qh, qi, qj, qk, jt, ct, ju, jv, ql, qm int32
	var cu, jw, jx, qn, qo, qp, qq, dP, aw, aQ, dQ, aR, aS, jy, cv, jz int32
	var jA, jB, jC, bw, jD, jE, jF, jG, jH, aT, jI, dR, qr, qs, dS, jJ int32
	var jK, dT, jL, jM, cw, qt, h, dU, qu, jN, jO, qv, qw, qx, jP, qy int32
	var jQ, dV, qz, jR, qA, qB, qC, dW, qD, bx, dX, jS, jT, qE, jU, qF int32
	var qG, qH, qI, qJ, jV, qK, jW, qL, by, dY, jX, qM, jY, jZ, j0, cx int32
	var j1, j2, cy, qN, qO, X, qP, j3, qQ, j4, qR, qS, w, j5, j6, qT int32
	var qU, cz, dZ, j7, j8, j9, ka, d0, bz, kb, kc, qV, kd, ke, kf, qW int32
	var J, cA, qX, kg, qY, kh, qZ, q0, ax, ki, kj, q1, kk, d1, q2, kl int32
	var q3, q4, Y, q5, q6, km, kn, ko, kp, cB, q7, q8, q9, aU, ra, bA int32
	var rb, rc, rd, re, cC, kq, kr, ks, rf, rg, rh, ri, rj, rk, ay, kt int32
	var rl, rm, rn, ku, bB, kv, kw, kx, ky, d2, kz, ro, d3, rp, bC, kA int32
	var kB, rq, rr, rs, kC, K, rt, kD, ru, kE, rv, rw, x, kF, kG, aV int32
	var d4, kH, rx, kI, ry, rz, rA, cD, cE, kJ, kK, kL, kM, kN, bD, kO int32
	var kP, rB, rC, rD, rE, kQ, d5, cF, kR, kS, kT, kU, kV, kW, kX, bE int32
	var rF, rG, rH, rI, kY, kZ, k0, rJ, cG, k1, cH, rK, rL, bF, k2, k3 int32
	var d6, rM, rN, Z, rO, k4, rP, k5, rQ, rR, y, d7, k6, k7, rS, rT int32
	var cI, cJ, k8, k9, la, lb, lc, bG, d8, ld, rU, rV, le, aW, lf, lg int32
	var d9, lh, li, lj, lk, ea, eb, ll, lm, aa, ec, ln, rW, lo, lp, lq int32
	var lr, bH, d, e, f, bI, ab, bJ, bK, cK, ls, lt, lu, lv, j, i int32
	var k, cL, lw, lx, cM, ly, lz, lA, lB, rX, lC, rY, lD int32
	var rZ, r0 float64
	var r1 int64
	l = 0
	lE = m.G0
	b = lE - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	lF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch lF {
	case 0:
		goto bV
	case 1:
		goto bW
	default:
		lD = l
	}
bX:
	m.G0 = b + 96
	return lD
U:
	rY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lD = rY
	goto bX
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn12456(m, l0)
	a = m.M
	goto U
b:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cL == 0 {
		goto s
	}
	lw = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < lw {
		goto s
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = lx
	if lx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
s:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cM == 0 {
		goto t
	}
	ly = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ly {
		goto t
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = lz
	if lz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
t:
	if i == 0 {
		goto u
	}
	lA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lA {
		goto u
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lB
	if lB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	rX = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if rX == 0 {
		goto f
	}
	lC = m.G1
	Fn12601(m)
	a = m.M
	Fn12445(m, lC+35959, k, lC+903)
	a = m.M
	goto f
g:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cK == 0 {
		goto v
	}
	ls = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ls {
		goto v
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lt
	if lt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
v:
	if ab == 0 {
		goto w
	}
	lu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lu {
		goto w
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lv
	if lv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
w:
	j = bI
	i = bJ
	k = bK
	goto b
a:
	bI = d
	ab = 0
	bJ = e
	bK = f
	goto g
V:
	d = l1
	e = 0
	f = 295
	goto a
W:
	d = l1
	e = 0
	f = 296
	goto a
h:
	d = l1
	e = 0
	f = bH
	goto a
X:
	d = l1
	e = lr
	f = 299
	goto a
x:
	d = l1
	e = 0
	f = 344
	goto a
bY:
	Fn12466(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto U
i:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ln = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < ln {
		lo = ec
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = ln + 1
	rW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	lo = rW
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lo
	if aa == 0 {
		goto f
	}
	lp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lp {
		goto f
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lq
	if lq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto f
Y:
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	l4 = m.G5
	if l3 == l4 {
		goto Z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	l5 = m.G31
	if aX == l5 {
		goto aa
	}
	l6 = m.G30
	if aX == l6 {
		goto aa
	}
	l7 = m.G5
	if aX != l7 {
		goto b0
	}
aa:
	l8 = m.G31
	eq = base.B2i32(aX == l8)
b1:
	if eq != 0 {
		goto Z
	}
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bP
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ma
	mb = m.G25
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	aC = Fn12434(m, mc, b+4, -2147483647, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	er = 287
	if aC == bP {
		j = l1
		i = bP
		k = er
		goto b
	}
	bQ = 0
	Fn12435(m, aC, bQ, bQ, bQ)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < es {
		goto ab
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = et
	if et != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	j = l1
	i = bQ
	k = er
	goto b
ac:
	if ek != 0 {
		goto Y
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lX
	lY = m.G25
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	aB = Fn12434(m, lZ, b+4, -2147483647, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	el = 283
	if aB == bN {
		j = l1
		i = bN
		k = el
		goto b
	}
	bO = 0
	Fn12435(m, aB, bO, bO, bO)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < em {
		goto ad
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = en
	if en != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	j = l1
	i = bO
	k = el
	goto b
bW:
	ej = 0
	if l2 != 0 {
		aa = ej
		goto i
	}
	d = l1
	e = ej
	f = 351
	goto a
bV:
	lG = m.G5
	if l2 == lG {
		goto b2
	}
	cN = 0
	ed = 273
	if l2 == cN {
		d = l1
		e = cN
		f = ed
		goto a
	}
	lH = m.G1
	lI = m.G10
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	m.Env.PyErr_SetString(m, lJ, lH+78268)
	a = m.M
	d = l1
	e = cN
	f = ed
	goto a
b2:
	az = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lK = *(*int32)(unsafe.Add(a, uint32(az)+4))
	lL = m.G59
	if lK != lL {
		goto b3
	}
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lN
	lO = m.G10
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	aA = Fn12434(m, lP, b+4, -2147483647, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	ee = 280
	if aA == bL {
		j = l1
		i = bL
		k = ee
		goto b
	}
	bM = 0
	Fn12435(m, aA, bM, bM, bM)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ef {
		goto ae
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eg
	if eg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	j = l1
	i = bM
	k = ee
	goto b
b3:
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	lR = m.G5
	if lQ == lR {
		goto Y
	}
	lS = m.G31
	if az == lS {
		goto af
	}
	lT = m.G30
	if az == lT {
		goto af
	}
	lU = m.G5
	if az != lU {
		goto b4
	}
af:
	lV = m.G31
	ek = base.B2i32(az == lV)
	goto ac
b4:
	eh = 0
	ei = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	if eh <= ei {
		ek = ei
		goto ac
	}
	d = l1
	e = eh
	f = 282
	goto a
Z:
	md = *(*int32)(unsafe.Add(a, uint32(c)+28))
	me = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if md == me {
		goto b5
	}
	mf = m.G5
	if aY == mf {
		goto b6
	}
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mh
	mi = m.G25
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	aD = Fn12434(m, mj, b+4, -2147483647, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	eu = 292
	if aD == bR {
		j = l1
		i = bR
		k = eu
		goto b
	}
	bS = 0
	Fn12435(m, aD, bS, bS, bS)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ev {
		goto ag
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ew
	if ew != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	j = l1
	i = bS
	k = eu
	goto b
b0:
	eo = 0
	ep = m.Env.PyObject_IsTrue(m, aX)
	a = m.M
	if eo <= ep {
		eq = ep
		goto b1
	}
	d = l1
	e = eo
	f = 286
	goto a
ah:
	if jH == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jI = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jI {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = jI + 1
b7:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dR
	qr = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	dS = m.Env.PyObject_VectorcallMethod(m, qs, b, int32(-2147483647), dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dS
	jJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jJ {
		goto ai
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jK
	if jK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ai:
	if dS != 0 {
		goto b8
	}
	d = l1
	e = dR
	f = 335
	goto a
b9:
	jF = 0
	jG = m.Env.PyObject_IsTrue(m, br)
	a = m.M
	if jF <= jG {
		jH = jG
		goto ah
	}
	d = l1
	e = jF
	f = 334
	goto a
ca:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ch == 0 {
		goto y
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iI {
		goto y
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iJ
	if iJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
y:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	iK = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	pw = m.G67
	if iK == ci {
		goto aj
	}
	T = *(*int32)(unsafe.Add(a, uint32(iK)+4))
	v = *(*int32)(unsafe.Add(a, uint32(pw)))
	if T == v {
		goto cb
	}
	px = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(px)+84))
	if iL&67108864 == 0 {
		goto cc
	}
	py = Fn12571(m, T, v)
	a = m.M
	dK = py
ak:
	if dK == 0 {
		goto aj
	}
cb:
	iS = m.G1
	Fn12445(m, iS+35916, 311, iS+903)
	a = m.M
	Fn12582(m, l1, b+80, b+84, b+88)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iT = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iT {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = iT + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iU = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iU {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = iU + 1
ce:
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iV
	*(*int32)(unsafe.Add(a, uint32(b))) = ck
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[278])))
	cl = m.Env.PyObject_VectorcallMethod(m, pG, b, int32(-2147483647), iV)
	a = m.M
	Fn12417(m, ck)
	a = m.M
	if cl != 0 {
		goto cf
	}
	p = 0
	q = 313
d:
	jo = p
	jp = 0
	jq = q
cg:
	cp = jo
	cq = 0
	cr = jp
	cs = jq
z:
	bv = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	Fn12417(m, cr)
	a = m.M
	Fn12417(m, cp)
	a = m.M
	Fn12417(m, cq)
	a = m.M
	Fn12417(m, au)
	a = m.M
	Fn12583(m, bv, b+56, b+60, b+64)
	a = m.M
	Fn12582(m, bv, b+44, b+48, b+52)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jr = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < jr {
		goto al
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = js
	if js != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
al:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av
	qc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	qe = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn12574(m, bv, qc, qd, qe)
	a = m.M
	qf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn12473(m, bv, qf, qg, qh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	qi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	qj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	qk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aw = bv
	aQ = qi
	dQ = qj
	aR = cs
	aS = qk
am:
	jy = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	cv = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = dQ
	if cv == 0 {
		goto A
	}
	jz = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jz {
		goto A
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jA
	if jA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
A:
	if aS == 0 {
		goto B
	}
	jB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jB {
		goto B
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jC
	if jC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
B:
	bw = 0
	if aQ == bw {
		d = aw
		e = bw
		f = aR
		goto a
	}
	jD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jD {
		d = aw
		e = bw
		f = aR
		goto a
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jE
	if jE != 0 {
		d = aw
		e = bw
		f = aR
		goto a
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	d = aw
	e = bw
	f = aR
	goto a
an:
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ps = m.G31
	if br == ps {
		goto ao
	}
	pt = m.G30
	if br == pt {
		goto ao
	}
	pu = m.G5
	if br != pu {
		goto b9
	}
ao:
	pv = m.G31
	jH = base.B2i32(br == pv)
	goto ah
ap:
	m3 = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[279])))
	m4 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(m4)+72))
	if fj == 0 {
		goto ch
	}
	m5 = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, ai, fi)
	a = m.M
	z = m5
ci:
	if z == 0 {
		goto V
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fk {
		goto aq
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fl
	if fl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	m7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m8 = m.G43
	if m7 == m8 {
		goto cj
	}
	fq = b + 4
	aH = 0
	a6 = z
	fr = -2147483647
ck:
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = m9
	fs = 0
	na = Fn12434(m, a6, fq, fr, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = na
	if aH == fs {
		goto C
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ft {
		goto C
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fu
	if fu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
C:
	fv = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fv {
		goto ar
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fw
	if fw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ar:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if fx != 0 {
		goto cl
	}
	j = l1
	i = 0
	k = 295
	goto b
b5:
	mp = m.G5
	if aY != mp {
		goto cm
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mr
	ms = m.G25
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	aF = Fn12434(m, mt, b+4, -2147483647, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	Fn12417(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	eB = 326
	if aF == aE {
		d = l1
		e = aE
		f = eB
		goto a
	}
	bT = 0
	Fn12435(m, aF, bT, bT, bT)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eC {
		goto as
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eD
	if eD != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	d = l1
	e = bT
	f = eB
	goto a
b6:
	ex = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[281])))
	cO = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[282])))
	ml = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, mk, cO, ml)
	a = m.M
	if aZ == 0 {
		goto cn
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ey {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ey + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	ai = aZ
	goto ap
cn:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto at
	}
	mm = m.G11
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = m.Env.PyErr_GivenExceptionMatches(m, ez, mn)
	a = m.M
	if mo != 0 {
		goto cp
	}
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eA
	d = l1
	e = eA
	f = 295
	goto a
at:
	cP = Fn12448(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cP
	if cP != 0 {
		ai = cP
		goto ap
	}
	goto V
cp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
cm:
	mu = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[283])))
	mv = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(mv)+72))
	if eF == 0 {
		goto cq
	}
	mw = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, aY, eE)
	a = m.M
	ac = mw
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	cQ = 0
	cR = 329
	if ac == cQ {
		d = l1
		e = cQ
		f = cR
		goto a
	}
	eG = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[281])))
	cS = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[284])))
	mz = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, my, cS, mz)
	a = m.M
	if a0 == 0 {
		goto cs
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eH {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eH + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	ad = a0
cu:
	mD = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[285])))
	mE = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if eL == 0 {
		goto cv
	}
	mF = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, ad, eK)
	a = m.M
	ae = mF
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	if ae != 0 {
		goto cx
	}
	j = l1
	i = 0
	k = 329
	goto b
cq:
	mx = m.Env.PyObject_GetAttr(m, aY, eE)
	a = m.M
	ac = mx
	goto cr
cs:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI == 0 {
		goto au
	}
	mA = m.G11
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_GivenExceptionMatches(m, eI, mB)
	a = m.M
	if mC != 0 {
		goto cy
	}
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eJ
	d = l1
	e = eJ
	f = cR
	goto a
au:
	cT = Fn12448(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cT
	if cT == 0 {
		d = l1
		e = cQ
		f = cR
		goto a
	}
	ad = cT
	goto cu
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
cv:
	mG = m.Env.PyObject_GetAttr(m, ad, eK)
	a = m.M
	ae = mG
	goto cw
cx:
	eM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eM {
		goto av
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eN
	if eN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
av:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cU
	eO = Fn12610(m, ac, ae)
	a = m.M
	if !(cU <= eO) {
		d = l1
		e = cU
		f = 329
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eP {
		goto aw
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eQ
	if eQ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eR {
		goto ax
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eS
	if eS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ax:
	if eO != 0 {
		goto ay
	}
	mH = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[286])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	mI = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(mI)+72))
	if eU == 0 {
		goto cz
	}
	mJ = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, cV, eT)
	a = m.M
	af = mJ
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	if af != 0 {
		goto cB
	}
	j = l1
	i = 0
	k = 330
	goto b
ay:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fa
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a2 = m.Env.PyObject_Repr(m, mV)
	a = m.M
	if a2 != 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	d = l1
	e = fa
	f = 332
	goto a
cz:
	mK = m.Env.PyObject_GetAttr(m, cV, eT)
	a = m.M
	af = mK
	goto cA
cB:
	eV = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[281])))
	cW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[284])))
	mM = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, mL, cW, mM)
	a = m.M
	if a1 == 0 {
		goto cD
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eW {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = eW + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	ag = a1
cF:
	mQ = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[287])))
	mR = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if e0 == 0 {
		goto cG
	}
	mS = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, ag, eZ)
	a = m.M
	ah = mS
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	e1 = 330
	if ah == 0 {
		bH = e1
		goto h
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e2 {
		goto az
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e3
	if e3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
az:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cY
	e4 = Fn12610(m, af, ah)
	a = m.M
	if e4 < cY {
		d = l1
		e = cY
		f = e1
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < e5 {
		goto aA
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = e6
	if e6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e7 {
		goto aB
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e8
	if e8 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aB:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e9
	if e4 == e9 {
		goto an
	}
	goto ay
cD:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto aC
	}
	mN = m.G11
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, eX, mO)
	a = m.M
	if mP != 0 {
		goto cI
	}
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eY
	d = l1
	e = eY
	f = 330
	goto a
aC:
	cX = Fn12448(m, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cX
	if cX != 0 {
		ag = cX
		goto cF
	}
	d = l1
	e = 0
	f = 330
	goto a
cI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
cG:
	mT = m.Env.PyObject_GetAttr(m, ag, eZ)
	a = m.M
	ah = mT
	goto cH
cC:
	mW = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[288])))
	mX = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	mY = m.G17
	if mX != mY {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = a2
cK:
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[289])))
	a4 = m.Env.PyUnicode_Concat(m, m0, a3)
	a = m.M
	if a4 == 0 {
		goto aD
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fb {
		goto aE
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fc
	if fc != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aE:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	m1 = m.G25
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	aG = Fn12434(m, m2, b+4, -2147483647, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	fd = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fd {
		goto aF
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fe
	if fe != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aF:
	ff = 331
	if aG == 0 {
		d = l1
		e = a5
		f = ff
		goto a
	}
	bU = 0
	Fn12435(m, aG, bU, bU, bU)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fg {
		goto aG
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fh
	if fh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	d = l1
	e = bU
	f = ff
	goto a
aD:
	d = l1
	e = 0
	f = 332
	goto a
cJ:
	cZ = Fn12577(m, a2, mW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cZ
	if cZ == 0 {
		goto aD
	}
	a3 = cZ
	goto cK
ch:
	m6 = m.Env.PyObject_GetAttr(m, ai, fi)
	a = m.M
	z = m6
	goto ci
cj:
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fm {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fm + 1
cL:
	fn = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < fn {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = fn + 1
cM:
	fo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fo {
		goto aH
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fp
	if fp != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aH:
	fq = b
	aH = c1
	a6 = c0
	fr = 2
	goto ck
cl:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < fy {
		goto aI
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = fz
	if fz != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aI:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fA
	fB = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[281])))
	c3 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[284])))
	nc = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, nb, c3, nc)
	a = m.M
	if a7 == fA {
		goto cN
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fC {
		A = a7
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = fC + 1
	A = a7
aJ:
	ng = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[284])))
	nh = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(nh)+72))
	if fG == 0 {
		goto cO
	}
	ni = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, A, fF)
	a = m.M
	r = ni
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	bV = 0
	L = 296
	if r == bV {
		bI = l1
		ab = A
		bJ = bV
		bK = L
		goto g
	}
	fH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fH {
		goto aK
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fI
	if fI != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aK:
	fJ = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[281])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[284])))
	nl = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, nk, c4, nl)
	a = m.M
	if a8 == 0 {
		goto cQ
	}
	fK = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fK {
		B = a8
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fK + 1
	B = a8
aL:
	np = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[285])))
	nq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if fO == 0 {
		goto cR
	}
	nr = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, B, fN)
	a = m.M
	aj = nr
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	if aj == 0 {
		bI = l1
		ab = B
		bJ = bV
		bK = L
		goto g
	}
	fP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fP {
		goto aM
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fQ
	if fQ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aM:
	fR = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[281])))
	c5 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[284])))
	nu = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, nt, c5, nu)
	a = m.M
	if a9 == 0 {
		goto cT
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fS {
		C = a9
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fS + 1
	C = a9
aN:
	ny = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[287])))
	nz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(nz)+72))
	if fW == 0 {
		goto cU
	}
	nA = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, C, fV)
	a = m.M
	aI = nA
cV:
	if aI == 0 {
		bI = l1
		ab = C
		bJ = bV
		bK = L
		goto g
	}
	fX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fX {
		goto aO
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fY
	if fY != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aO:
	nC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nD = m.G43
	if nC == nD {
		goto cW
	}
	ba = r
	aJ = 0
	f3 = b + 4
	f4 = -2147483646
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	f5 = 0
	c7 = Fn12434(m, ba, f3, f4, f5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c7
	if aJ == f5 {
		goto D
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f6 {
		goto D
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f7
	if f7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
D:
	f8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f8 {
		goto aP
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f9
	if f9 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	ga = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ga {
		goto aQ
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gb
	if gb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aQ:
	gc = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gc {
		goto aR
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gd
	if gd != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aR:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c8
	if c7 == c8 {
		d = l1
		e = c8
		f = L
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c7
	ge = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ge {
		goto aS
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = gf
	if gf != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aS:
	da = 0
	nE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = Fn12617(m, nE, da, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	if g != 0 {
		goto cY
	}
	j = l1
	i = da
	k = 299
	goto b
cN:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto cZ
	}
	nd = m.G11
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = m.Env.PyErr_GivenExceptionMatches(m, fD, ne)
	a = m.M
	if nf == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	fE = Fn12448(m, c3)
	a = m.M
	if fE == 0 {
		goto W
	}
	A = fE
	goto aJ
cO:
	nj = m.Env.PyObject_GetAttr(m, A, fF)
	a = m.M
	r = nj
	goto cP
cQ:
	fL = m.Env.PyErr_Occurred(m)
	a = m.M
	if fL == 0 {
		goto c0
	}
	nm = m.G11
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_GivenExceptionMatches(m, fL, nn)
	a = m.M
	if no == 0 {
		bH = L
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	fM = Fn12448(m, c4)
	a = m.M
	if fM == 0 {
		bH = L
		goto h
	}
	B = fM
	goto aL
cR:
	ns = m.Env.PyObject_GetAttr(m, B, fN)
	a = m.M
	aj = ns
	goto cS
cT:
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT == 0 {
		goto c1
	}
	nv = m.G11
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = m.Env.PyErr_GivenExceptionMatches(m, fT, nw)
	a = m.M
	if nx == 0 {
		bH = L
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	fU = Fn12448(m, c5)
	a = m.M
	if fU == 0 {
		bH = L
		goto h
	}
	C = fU
	goto aN
cU:
	nB = m.Env.PyObject_GetAttr(m, C, fV)
	a = m.M
	aI = nB
	goto cV
cW:
	bW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fZ {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fZ + 1
c2:
	f0 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < f0 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = f0 + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	f1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f1 {
		goto aT
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f2
	if f2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aT:
	ba = bW
	aJ = c6
	f3 = b
	f4 = 3
	goto cX
cY:
	nF = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[290])))
	if g == gg {
		goto aU
	}
	gh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nG = m.G36
	if gh != nG {
		goto c4
	}
	nH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	db = (nH ^ -1) & 1
aV:
	if db == 0 {
		goto aU
	}
	nK = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[291])))
	if g != gk {
		goto c5
	}
	bX = 0
E:
	gt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gt {
		goto aW
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gu
	if gu != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aW:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gv
	if bX == gv {
		goto F
	}
	gw = 4
	df = b + gw
	nY = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dg = nY
c6:
	ak = *(*int32)(unsafe.Add(a, uint32(dg)))
	if ak == 0 {
		goto c7
	}
	nZ = m.G5
	if ak != nZ {
		goto c8
	}
c7:
	gx = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	if gx != 0 {
		dg = gx
		goto c6
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dh
	gA = dh
c9:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gA
	gC = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[281])))
	dj = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[292])))
	n2 = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, n1, dj, n2)
	a = m.M
	if bd == gB {
		goto da
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gD {
		D = bd
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gD + 1
	D = bd
aX:
	n6 = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[293])))
	n7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(n7)+72))
	if gH == 0 {
		goto db
	}
	n8 = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, D, gG)
	a = m.M
	dk = n8
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dk
	if dk == 0 {
		b6 = D
		goto aY
	}
	gI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gI {
		goto aZ
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gJ
	if gJ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aZ:
	gK = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[281])))
	dl = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[282])))
	ob = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, oa, dl, ob)
	a = m.M
	if be == 0 {
		goto dd
	}
	gL = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gL {
		E = be
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = gL + 1
	E = be
a0:
	of = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[292])))
	og = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if gP == 0 {
		goto de
	}
	oh = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, E, gO)
	a = m.M
	F = oh
df:
	bY = 301
	if F == 0 {
		n = E
		o = bY
		goto c
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gQ {
		goto a1
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gR
	if gR != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a1:
	oj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ok = m.G43
	if oj == ok {
		goto dg
	}
	al = F
	N = 0
	bZ = df
	b0 = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	ol = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ol
	gW = 0
	O = Fn12434(m, al, bZ, b0, gW)
	a = m.M
	if N == gW {
		goto H
	}
	gX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gX {
		goto H
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gY
	if gY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
H:
	gZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gZ {
		goto a2
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = g0
	if g0 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a2:
	if O == 0 {
		hG = bY
		goto a3
	}
	om = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[294])))
	on = *(*int32)(unsafe.Add(a, uint32(O)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(on)+72))
	if g2 == 0 {
		goto dh
	}
	oo = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, O, g1)
	a = m.M
	aK = oo
di:
	if aK == 0 {
		b6 = O
		goto aY
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < g3 {
		goto a4
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = g4
	if g4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a4:
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	oq = *(*int32)(unsafe.Add(a, uint32(am)+4))
	or = m.G43
	if oq == or {
		goto dj
	}
	os = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bh = am
	g9 = -2147483647
	dn = os
	ha = df
dk:
	*(*int32)(unsafe.Add(a, uint32(b))) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	hb = 0
	s = Fn12434(m, bh, ha, g9, hb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	Fn12417(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hc {
		goto a5
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hd
	if hd != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a5:
	he = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < he {
		goto a6
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hf
	if hf != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a6:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = do
	if s == do {
		n = do
		o = bY
		goto c
	}
	ot = m.G31
	if s == ot {
		goto a7
	}
	ou = m.G30
	if s == ou {
		goto a7
	}
	ov = m.G5
	if s != ov {
		goto dl
	}
a7:
	ow = m.G31
	hi = base.B2i32(s == ow)
dm:
	hj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hj {
		goto a8
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hk
	if hk != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a8:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	if hi == bi {
		goto dn
	}
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hl
	dp = 302
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[282])))
	G = Fn12432(m, oy)
	a = m.M
	if G == hl {
		n = bi
		o = dp
		goto c
	}
	oz = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[295])))
	oA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(oA)+72))
	if hn == 0 {
		goto do
	}
	oB = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, G, hm)
	a = m.M
	t = oB
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if t == 0 {
		goto dq
	}
	if 1073741823 < b3 {
		goto a9
	}
	ho = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ho
	if ho != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a9:
	oD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	oE = m.G43
	if oD == oE {
		goto dr
	}
	an = t
	bj = 0
	b4 = -2147483647
	b5 = df
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	oF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oF
	ht = 0
	bk = Fn12434(m, an, b5, b4, ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bk
	Fn12417(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hu {
		goto ba
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hv
	if hv != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ba:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dr
	if bk == dr {
		n = dr
		o = dp
		goto c
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hw {
		goto bb
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hx
	if hx != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
dn:
	oG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn12417(m, oG)
	a = m.M
	oH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn12417(m, oH)
	a = m.M
	oI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn12417(m, oI)
	a = m.M
F:
	pm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dF = pm
ds:
	R = *(*int32)(unsafe.Add(a, uint32(dF)))
	if R == 0 {
		goto dt
	}
	pn = m.G5
	if R != pn {
		goto du
	}
dt:
	iq = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if iq != 0 {
		dF = iq
		goto ds
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	S = bq
	aq = bq
	ar = bq
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	as = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	it = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < it {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = it + 1
dw:
	pp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pp
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	cg = m.Env.PyObject_VectorcallMethod(m, pr, b, int32(-2147483646), int32(0))
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iu {
		goto bc
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iv
	if iv != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bc:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iw
	if cg == iw {
		goto ca
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ix {
		goto bd
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iy
	if iy != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bd:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iz
	if ar == iz {
		goto J
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iA {
		goto J
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iB
	if iB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
J:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iC
	if aq == iC {
		goto K
	}
	iD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iD {
		goto K
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iE
	if iE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
K:
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iF
	if S == iF {
		goto L
	}
	iG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iG {
		goto L
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iH
	if iH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto an
c:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b7 == 0 {
		goto M
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hJ {
		goto M
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hK
	if hK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
M:
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hL
	if n == hL {
		goto N
	}
	hM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hM {
		goto N
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hN
	if hN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b8 == 0 {
		goto O
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hO {
		goto O
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hP
	if hP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
O:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hQ
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b9 == hQ {
		goto P
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hR {
		goto P
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hS
	if hS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
P:
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hT
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	oJ = m.G68
	if ds == hT {
		goto be
	}
	P = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	u = *(*int32)(unsafe.Add(a, uint32(oJ)))
	if P != u {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	ca = ds
dy:
	h3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < h3 {
		goto m
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = h4
	if h4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
m:
	pj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	pk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn12574(m, l1, pj, pk, pl)
	a = m.M
	goto F
n:
	n = 0
	o = 301
	goto c
aU:
	hH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hH {
		goto bf
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hI
	if hI != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto F
c4:
	nI = m.G35
	if gh == nI {
		rZ = *(*float64)(unsafe.Add(a, uint32(g)+8))
		db = base.F64_ne(rZ, float64(0))
		goto aV
	}
	gi = 0
	nJ = m.Env.PyObject_RichCompare(m, g, gg, int32(3))
	a = m.M
	gj = Fn12562(m, nJ)
	a = m.M
	if gj < gi {
		lr = gi
		goto X
	}
	db = gj
	goto aV
c5:
	nL = m.G5
	if g == nL {
		bX = 1
		goto E
	}
	nM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nN = m.G17
	if nM != nN {
		goto dz
	}
	dc = 1
	nO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if nO != dc {
		de = dc
		goto bg
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dd = bb & 32
	gl = int32(uint32(bb)>>2) & 7
	if gl == 1 {
		goto dA
	}
	if gl != 2 {
		goto dB
	}
	if dd == 0 {
		goto dC
	}
	if bb&64 != 0 {
		goto dD
	}
	gm = 28
dE:
	nP = int32(*(*uint16)(unsafe.Add(a, uint32(g+gm))))
	bc = nP
o:
	if bc != 0 {
		de = dc
		goto bg
	}
	de = 0
bg:
	bX = de
	goto E
dz:
	gr = 0
	nX = m.Env.PyObject_RichCompare(m, g, gk, int32(3))
	a = m.M
	gs = Fn12562(m, nX)
	a = m.M
	if gs < gr {
		lr = gr
		goto X
	}
	bX = gs
	goto E
dB:
	if dd == 0 {
		goto dF
	}
	if bb&64 != 0 {
		goto dG
	}
	gp = 28
dH:
	gq = g + gp
dI:
	nW = *(*int32)(unsafe.Add(a, uint32(gq)))
	bc = nW
	goto o
dC:
	nT = *(*int32)(unsafe.Add(a, uint32(g)+28))
	nU = int32(*(*uint16)(unsafe.Add(a, uint32(nT))))
	bc = nU
	goto o
dA:
	if dd == 0 {
		goto dJ
	}
	if bb&64 != 0 {
		goto dK
	}
	gn = 28
dL:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(g+gn))))
	bc = nQ
	goto o
dD:
	gm = 20
	goto dE
dJ:
	nR = *(*int32)(unsafe.Add(a, uint32(g)+28))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(nR))))
	bc = nS
	goto o
dK:
	gn = 20
	goto dL
dF:
	nV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gq = nV
	goto dI
dG:
	gp = 20
	goto dH
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	gy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gy {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = gy + 1
dM:
	di = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = di
	gz = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < gz {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = gz + 1
dN:
	n0 = m.Env.PyException_GetTraceback(m, ak)
	a = m.M
	gA = n0
	goto c9
da:
	gE = m.Env.PyErr_Occurred(m)
	a = m.M
	if gE == 0 {
		goto dO
	}
	n3 = m.G11
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = m.Env.PyErr_GivenExceptionMatches(m, gE, n4)
	a = m.M
	if n5 == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dO:
	gF = Fn12448(m, dj)
	a = m.M
	if gF == 0 {
		goto n
	}
	D = gF
	goto aX
db:
	n9 = m.Env.PyObject_GetAttr(m, D, gG)
	a = m.M
	dk = n9
	goto dc
a3:
	n = 0
	o = hG
	goto c
bh:
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
	hG = hF
	goto a3
dq:
	if 1073741823 < b3 {
		n = bi
		o = dp
		goto c
	}
	hC = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hC
	hD = 302
	if hC != 0 {
		n = bi
		o = hD
		goto c
	}
	hE = G
	hF = hD
	goto bh
aY:
	hy = 0
	hz = *(*int32)(unsafe.Add(a, uint32(b6)))
	if hz <= 1073741823 {
		goto dP
	}
	n = hy
	o = 301
	goto c
dd:
	gM = m.Env.PyErr_Occurred(m)
	a = m.M
	if gM == 0 {
		goto dQ
	}
	oc = m.G11
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = m.Env.PyErr_GivenExceptionMatches(m, gM, od)
	a = m.M
	if oe == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dQ:
	gN = Fn12448(m, dl)
	a = m.M
	if gN == 0 {
		goto n
	}
	E = gN
	goto a0
de:
	oi = m.Env.PyObject_GetAttr(m, E, gO)
	a = m.M
	F = oi
	goto df
dg:
	bf = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gS {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gS + 1
dR:
	gT = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gT {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = gT + 1
dS:
	dm = 2
	gU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gU {
		al = bf
		N = bg
		bZ = b
		b0 = dm
		goto G
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gV
	if gV != 0 {
		al = bf
		N = bg
		bZ = b
		b0 = dm
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	al = bf
	N = bg
	bZ = b
	b0 = dm
	goto G
dh:
	op = m.Env.PyObject_GetAttr(m, O, g1)
	a = m.M
	aK = op
	goto di
dj:
	b1 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < g5 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = g5 + 1
dT:
	g6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < g6 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = g6 + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	g7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g7 {
		goto bi
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g8
	if g8 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bi:
	bh = b2
	g9 = 2
	dn = b1
	ha = b
	goto dk
dl:
	hg = 0
	hh = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if hh < hg {
		n = hg
		o = bY
		goto c
	}
	hi = hh
	goto dm
do:
	oC = m.Env.PyObject_GetAttr(m, G, hm)
	a = m.M
	t = oC
	goto dp
dr:
	aL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hp {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = hp + 1
dV:
	hq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hq {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = hq + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	dq = 2
	hr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hr {
		an = aM
		bj = aL
		b4 = dq
		b5 = b
		goto I
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hs
	if hs != 0 {
		an = aM
		bj = aL
		b4 = dq
		b5 = b
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	an = aM
	bj = aL
	b4 = dq
	b5 = b
	goto I
dP:
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = hA
	hB = 301
	if hA == 0 {
		hE = b6
		hF = hB
		goto bh
	}
	n = hy
	o = hB
	goto c
be:
	oS = m.G67
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	oU = Fn12573(m, l1, oT)
	a = m.M
	if oU == 0 {
		dD = l1
		il = o
		goto dX
	}
	h5 = m.G1
	Fn12445(m, h5+35916, o, h5+903)
	a = m.M
	Fn12582(m, l1, b+88, b+84, b+80)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h6 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < h6 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = h6 + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dy
	h7 = 0
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[297])))
	Q = Fn12432(m, oW)
	a = m.M
	if Q == h7 {
		dA = h7
		goto bj
	}
	oX = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[298])))
	oY = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(oY)+72))
	if h9 == 0 {
		goto dZ
	}
	oZ = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, Q, h8)
	a = m.M
	H = oZ
d0:
	if H != 0 {
		goto d1
	}
	dA = Q
bj:
	bp = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dB
	Fn12417(m, dB)
	a = m.M
	Fn12417(m, dB)
	a = m.M
	Fn12417(m, dA)
	a = m.M
	Fn12583(m, bp, b+52, b+48, b+44)
	a = m.M
	Fn12582(m, bp, b+64, b+60, b+56)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < ij {
		goto bk
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = ik
	if ik != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
bk:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ap
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12574(m, bp, o7, o8, o9)
	a = m.M
	pa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	pb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	pc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn12473(m, bp, pa, pb, pc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	dD = bp
	il = 307
dX:
	pd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	pe = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn12574(m, dD, pd, pe, pf)
	a = m.M
	d = dD
	e = 0
	f = il
	goto a
dx:
	oK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(oK)+84))
	if hU&67108864 == 0 {
		goto d2
	}
	oL = Fn12571(m, P, u)
	a = m.M
	dx = oL
bl:
	if dx == 0 {
		goto be
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = h2
	if h1 == h2 {
		goto m
	}
	ca = h1
	goto dy
d2:
	oM = *(*int32)(unsafe.Add(a, uint32(P)+4))
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+84))
	if -1 < oN {
		goto p
	}
	if -1 < hU {
		goto p
	}
	oO = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if oO&1073741824 == 0 {
		goto p
	}
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if oP&64 == 0 {
		goto p
	}
	hV = 1
	if P == u {
		bl = hV
		goto j
	}
	dt = *(*int32)(unsafe.Add(a, uint32(P)+172))
	if dt == 0 {
		goto d3
	}
	hW = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	if 1 <= hW {
		goto d4
	}
	h0 = 0
d5:
	dx = h0
	goto bl
p:
	oR = m.Env.PyErr_GivenExceptionMatches(m, P, u)
	a = m.M
	dx = oR
	goto bl
j:
	h0 = bl
	goto d5
d3:
	dw = P
d6:
	if dw == 0 {
		goto d7
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dw)+128))
	if hZ != u {
		dw = hZ
		goto d6
	}
	bl = hV
	goto j
d4:
	du = dt + 16
	dv = hW + -1
d8:
	hX = *(*int32)(unsafe.Add(a, uint32(du)))
	hY = base.B2i32(hX == u)
	if hX == u {
		bl = hY
		goto j
	}
	if dv != 0 {
		du = du + 4
		dv = dv + -1
		goto d8
	}
	bl = hY
	goto j
d7:
	oQ = m.G14
	bl = base.B2i32(u == oQ)
	goto j
d9:
	im = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < im {
		goto bm
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = in
	if in != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bm:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	io = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < io {
		goto bn
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = ip
	if ip != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
bn:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ce
	pg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn12417(m, pg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ce
	ph = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn12417(m, ph)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ce
	pi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn12417(m, pi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ce
	goto m
dZ:
	o0 = m.Env.PyObject_GetAttr(m, Q, h8)
	a = m.M
	H = o0
	goto d0
d1:
	ia = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ia {
		goto bo
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ib
	if ib != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bo:
	o1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	o2 = m.G43
	if o1 == o2 {
		goto ea
	}
	bo = 0
	ao = H
	cb = -2147483645
	cc = b | gw
Q:
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o4
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o6
	cd = Fn12434(m, ao, cc, cb, 0)
	a = m.M
	Fn12417(m, bo)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ih {
		goto bp
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ii
	if ii != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bp:
	if cd != 0 {
		goto d9
	}
	dA = 0
	goto bj
ea:
	bm = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ic {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ic + 1
eb:
	id = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < id {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = id + 1
ec:
	dz = 4
	ie = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ie {
		bo = bn
		ao = bm
		cb = dz
		cc = b
		goto Q
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ig
	if ig != 0 {
		bo = bn
		ao = bm
		cb = dz
		cc = b
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	bo = bn
	ao = bm
	cb = dz
	cc = b
	goto Q
du:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	ir = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ir {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ir + 1
ed:
	cf = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	is = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < is {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = is + 1
ee:
	po = m.Env.PyException_GetTraceback(m, R)
	a = m.M
	S = po
	aq = R
	ar = cf
	goto dv
aj:
	jt = m.G1
	Fn12445(m, jt+35916, 311, jt+903)
	a = m.M
	Fn12582(m, l1, b+88, b+84, b+80)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ju = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ju {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = ju + 1
ef:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jv
	*(*int32)(unsafe.Add(a, uint32(b))) = ct
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[278])))
	cu = m.Env.PyObject_VectorcallMethod(m, qm, b, int32(-2147483647), jv)
	a = m.M
	Fn12417(m, ct)
	a = m.M
	if cu != 0 {
		goto eg
	}
	aw = l1
	aQ = S
	dQ = aq
	aR = 322
	aS = ar
	goto am
cc:
	pz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+84))
	if -1 < pA {
		goto q
	}
	if -1 < iL {
		goto q
	}
	pB = *(*int32)(unsafe.Add(a, uint32(T)+84))
	if pB&1073741824 == 0 {
		goto q
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if pC&64 == 0 {
		goto q
	}
	iM = 1
	if T == v {
		bs = iM
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(T)+172))
	if dG == 0 {
		goto eh
	}
	iN = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	if 1 <= iN {
		goto ei
	}
	iR = 0
ej:
	dK = iR
	goto ak
q:
	pE = m.Env.PyErr_GivenExceptionMatches(m, T, v)
	a = m.M
	dK = pE
	goto ak
k:
	iR = bs
	goto ej
eh:
	dJ = T
ek:
	if dJ == 0 {
		goto el
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(dJ)+128))
	if iQ != v {
		dJ = iQ
		goto ek
	}
	bs = iM
	goto k
ei:
	dH = dG + 16
	dI = iN + -1
em:
	iO = *(*int32)(unsafe.Add(a, uint32(dH)))
	iP = base.B2i32(iO == v)
	if iO == v {
		bs = iP
		goto k
	}
	if dI != 0 {
		dH = dH + 4
		dI = dI + -1
		goto em
	}
	bs = iP
	goto k
el:
	pD = m.G14
	bs = base.B2i32(v == pD)
	goto k
cf:
	iW = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iW {
		goto bq
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iX
	if iX != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bq:
	pH = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[300])))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pI = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(pI)+72))
	if iZ == 0 {
		goto en
	}
	pJ = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, dL, iY)
	a = m.M
	I = pJ
eo:
	cm = 314
	if I != 0 {
		goto ep
	}
	p = 0
	q = cm
	goto d
en:
	pK = m.Env.PyObject_GetAttr(m, dL, iY)
	a = m.M
	I = pK
	goto eo
ep:
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[300])))
	U = Fn12432(m, pM)
	a = m.M
	if U == 0 {
		p = I
		q = cm
		goto d
	}
	pN = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[301])))
	pO = *(*int32)(unsafe.Add(a, uint32(U)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(pO)+72))
	if i1 == 0 {
		goto eq
	}
	pP = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, U, i0)
	a = m.M
	at = pP
er:
	if at != 0 {
		goto es
	}
	cp = I
	cq = U
	cr = 0
	cs = cm
	goto z
eq:
	pQ = m.Env.PyObject_GetAttr(m, U, i0)
	a = m.M
	at = pQ
	goto er
es:
	i2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i2 {
		goto br
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i3
	if i3 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
br:
	i4 = 0
	i5 = Fn12584(m, I, at)
	a = m.M
	if i5 < i4 {
		cp = I
		cq = i4
		cr = at
		cs = cm
		goto z
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < i6 {
		goto bs
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = i7
	if i7 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bs:
	i8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < i8 {
		goto bt
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = i9
	if i9 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bt:
	if i5 == 0 {
		goto et
	}
	pR = m.G1
	aN = 0
	dM = 317
	pS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cn = m.Env.PyObject_Repr(m, pS)
	a = m.M
	if cn == aN {
		p = aN
		q = dM
		goto d
	}
	pT = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[288])))
	pU = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	pV = m.G17
	if pU == pV {
		V = cn
		goto eu
	}
	ja = Fn12577(m, cn, pT)
	a = m.M
	if ja == 0 {
		p = aN
		q = dM
		goto d
	}
	V = ja
eu:
	jb = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b))) = pW
	pX = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = pX
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	pY = *(*int32)(unsafe.Add(a, uint32(V)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(V)+16))
	jd = Fn12578(m, b, pY+26, jc<<25>>31+int32(uint32(jc)>>2)&7)
	a = m.M
	if jd == 0 {
		jo = aN
		jp = V
		jq = dM
		goto cg
	}
	je = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < je {
		goto bu
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jf
	if jf != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = jd
	aO = 318
	pZ = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[300])))
	W = Fn12432(m, p0)
	a = m.M
	if W == 0 {
		p = aN
		q = aO
		goto d
	}
	p1 = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[301])))
	p2 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(p2)+72))
	if jh == 0 {
		goto ev
	}
	p3 = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, W, jg)
	a = m.M
	aP = p3
ew:
	if aP != 0 {
		goto ex
	}
	cp = aN
	cq = W
	cr = 0
	cs = aO
	goto z
et:
	p9 = m.Env.PyThreadState_Get(m)
	a = m.M
	qa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	qb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn12473(m, p9, qa, cj, qb)
	a = m.M
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = co
	p = co
	q = 320
	goto d
ev:
	p4 = m.Env.PyObject_GetAttr(m, W, jg)
	a = m.M
	aP = p4
	goto ew
ex:
	ji = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ji {
		goto bv
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jj
	if jj != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bv:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dN
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	p6 = m.G67
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	bt = Fn12434(m, p7, b+36, -2147483646, dN)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jk {
		goto bw
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jl
	if jl != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bw:
	if bt == 0 {
		p = dN
		q = aO
		goto d
	}
	bu = 0
	p8 = m.G5
	Fn12435(m, bt, bu, bu, p8)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jm {
		p = bu
		q = aO
		goto d
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = jn
	if jn != 0 {
		p = bu
		q = aO
		goto d
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	p = bu
	q = aO
	goto d
eg:
	jw = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < jw {
		goto bx
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jx
	if jx != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bx:
	qn = m.Env.PyThreadState_Get(m)
	a = m.M
	qo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	qp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	qq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn12473(m, qn, qo, qp, qq)
	a = m.M
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dP
	aw = l1
	aQ = S
	dQ = aq
	aR = 323
	aS = ar
	goto am
e:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	kt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kt {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = kt + 1
ey:
	rl = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rl
	rm = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	ku = 0
	bB = m.Env.PyObject_VectorcallMethod(m, rn, b, int32(-2147483646), ku)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	kv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kv {
		goto by
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kw
	if kw != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if bB != 0 {
		goto ez
	}
	d = l1
	e = ku
	f = 343
	goto a
b8:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dS
	jL = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < jL {
		goto bz
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = jM
	if jM != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bz:
	cw = 0
	qt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = Fn12617(m, qt, cw, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	dU = 337
	if h == cw {
		d = l1
		e = cw
		f = dU
		goto a
	}
	qu = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[290])))
	if h == jN {
		goto bA
	}
	jO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	qv = m.G36
	if jO != qv {
		goto eA
	}
	qw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dV = (qw ^ -1) & 1
bB:
	if dV == 0 {
		goto bA
	}
	qz = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[291])))
	if h != jR {
		goto eB
	}
	cx = 0
R:
	j1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < j1 {
		goto bC
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = j2
	if j2 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bC:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cy
	if cx == cy {
		goto e
	}
	Fn12572(m, l1, b+76, b+72, b+68)
	a = m.M
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[282])))
	X = Fn12432(m, qO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	if X == 0 {
		aU = cy
		goto l
	}
	qP = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[292])))
	qQ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(qQ)+72))
	if j4 == 0 {
		goto eC
	}
	qR = m.T0[j4].(func(*base.Module, int32, int32) int32)(m, X, j3)
	a = m.M
	w = qR
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	if w == 0 {
		aU = cy
		goto l
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < j5 {
		goto bD
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = j6
	if j6 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	qT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	qU = m.G43
	if qT == qU {
		goto eE
	}
	d0 = 0
	bz = w
	kb = b + 4
	kc = -2147483647
eF:
	*(*int32)(unsafe.Add(a, uint32(b))) = d0
	qV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qV
	kd = Fn12434(m, bz, kb, kc, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kd
	Fn12417(m, d0)
	a = m.M
	ke = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ke {
		J = kd
		goto eG
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = kf
	if kf != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
eH:
	qW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = qW
eG:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cA
	if J == cA {
		aU = cA
		goto l
	}
	qX = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[305])))
	qY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(qY)+72))
	if kh == 0 {
		goto eI
	}
	qZ = m.T0[kh].(func(*base.Module, int32, int32) int32)(m, J, kg)
	a = m.M
	ax = qZ
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	if ax != 0 {
		goto eK
	}
	aU = J
l:
	ra = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn12417(m, ra)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	Fn12417(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	rb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn12417(m, rb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	rc = m.G68
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = Fn12573(m, l1, rd)
	a = m.M
	if re == bA {
		goto eL
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	kq = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = kq
	if cC == kq {
		goto S
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < kr {
		goto S
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = ks
	if ks != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
S:
	rf = *(*int32)(unsafe.Add(a, uint32(b)+76))
	rg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn12574(m, l1, rf, rg, rh)
	a = m.M
	goto e
bA:
	jZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jZ {
		goto e
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = j0
	if j0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto e
eA:
	qx = m.G35
	if jO == qx {
		r0 = *(*float64)(unsafe.Add(a, uint32(h)+8))
		dV = base.F64_ne(r0, float64(0))
		goto bB
	}
	jP = 0
	qy = m.Env.PyObject_RichCompare(m, h, jN, int32(3))
	a = m.M
	jQ = Fn12562(m, qy)
	a = m.M
	if jQ < jP {
		d = l1
		e = jP
		f = dU
		goto a
	}
	dV = jQ
	goto bB
eB:
	qA = m.G5
	if h == qA {
		cx = 1
		goto R
	}
	qB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	qC = m.G17
	if qB != qC {
		goto eM
	}
	dW = 1
	qD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if qD != dW {
		dY = dW
		goto bE
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dX = bx & 32
	jS = int32(uint32(bx)>>2) & 7
	if jS == 1 {
		goto eN
	}
	if jS != 2 {
		goto eO
	}
	if dX == 0 {
		goto eP
	}
	if bx&64 != 0 {
		goto eQ
	}
	jT = 28
eR:
	qE = int32(*(*uint16)(unsafe.Add(a, uint32(h+jT))))
	by = qE
r:
	if by != 0 {
		dY = dW
		goto bE
	}
	dY = 0
bE:
	cx = dY
	goto R
eM:
	jX = 0
	qM = m.Env.PyObject_RichCompare(m, h, jR, int32(3))
	a = m.M
	jY = Fn12562(m, qM)
	a = m.M
	if jX <= jY {
		cx = jY
		goto R
	}
	d = l1
	e = jX
	f = dU
	goto a
eO:
	if dX == 0 {
		goto eS
	}
	if bx&64 != 0 {
		goto eT
	}
	jV = 28
eU:
	jW = h + jV
eV:
	qL = *(*int32)(unsafe.Add(a, uint32(jW)))
	by = qL
	goto r
eP:
	qI = *(*int32)(unsafe.Add(a, uint32(h)+28))
	qJ = int32(*(*uint16)(unsafe.Add(a, uint32(qI))))
	by = qJ
	goto r
eN:
	if dX == 0 {
		goto eW
	}
	if bx&64 != 0 {
		goto eX
	}
	jU = 28
eY:
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(h+jU))))
	by = qF
	goto r
eQ:
	jT = 20
	goto eR
eW:
	qG = *(*int32)(unsafe.Add(a, uint32(h)+28))
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(qG))))
	by = qH
	goto r
eX:
	jU = 20
	goto eY
eS:
	qK = *(*int32)(unsafe.Add(a, uint32(h)+28))
	jW = qK
	goto eV
eT:
	jV = 20
	goto eU
eC:
	qS = m.Env.PyObject_GetAttr(m, X, j3)
	a = m.M
	w = qS
	goto eD
eE:
	cz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j7 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < j7 {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = j7 + 1
eZ:
	j8 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < j8 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = j8 + 1
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cz
	j9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < j9 {
		goto bF
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ka
	if ka != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bF:
	d0 = dZ
	bz = cz
	kb = b
	kc = 2
	goto eF
eI:
	q0 = m.Env.PyObject_GetAttr(m, J, kg)
	a = m.M
	ax = q0
	goto eJ
eK:
	ki = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ki {
		goto bG
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kj
	if kj != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bG:
	q1 = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[306])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	q2 = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(q2)+72))
	if kl == 0 {
		goto e1
	}
	q3 = m.T0[kl].(func(*base.Module, int32, int32) int32)(m, d1, kk)
	a = m.M
	Y = q3
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	if Y == 0 {
		aU = cA
		goto l
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	q6 = m.Env.PyObject_SetItem(m, Y, q5, ax)
	a = m.M
	if 0 <= q6 {
		goto e3
	}
	aU = Y
	goto l
e1:
	q4 = m.Env.PyObject_GetAttr(m, d1, kk)
	a = m.M
	Y = q4
	goto e2
e3:
	km = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < km {
		goto bH
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kn
	if kn != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ko = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ko {
		goto bI
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kp
	if kp != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bI:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cB
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn12417(m, q7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn12417(m, q8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn12417(m, q9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	goto e
eL:
	ri = *(*int32)(unsafe.Add(a, uint32(b)+76))
	rj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn12574(m, l1, ri, rj, rk)
	a = m.M
	d = l1
	e = bA
	f = 339
	goto a
ez:
	kx = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < kx {
		goto bJ
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ky
	if ky != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bJ:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d2
	kz = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[281])))
	d3 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[307])))
	rp = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, ro, d3, rp)
	a = m.M
	if bC == d2 {
		goto e4
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < kA {
		K = bC
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = kA + 1
	K = bC
bK:
	rt = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[308])))
	ru = *(*int32)(unsafe.Add(a, uint32(K)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(ru)+72))
	if kE == 0 {
		goto e5
	}
	rv = m.T0[kE].(func(*base.Module, int32, int32) int32)(m, K, kD)
	a = m.M
	x = rv
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	if x != 0 {
		goto e7
	}
	j = l1
	i = K
	k = 344
	goto b
e4:
	kB = m.Env.PyErr_Occurred(m)
	a = m.M
	if kB == 0 {
		goto e8
	}
	rq = m.G11
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	rs = m.Env.PyErr_GivenExceptionMatches(m, kB, rr)
	a = m.M
	if rs == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e8:
	kC = Fn12448(m, d3)
	a = m.M
	if kC == 0 {
		goto x
	}
	K = kC
	goto bK
e5:
	rw = m.Env.PyObject_GetAttr(m, K, kD)
	a = m.M
	x = rw
	goto e6
e7:
	kF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kF {
		goto bL
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kG
	if kG != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bL:
	aV = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aV == 0 {
		goto x
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	kH = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < kH {
		kI = d4
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = kH + 1
	rx = *(*int32)(unsafe.Add(a, uint32(c)+44))
	kI = rx
e9:
	ry = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	*(*int32)(unsafe.Add(a, uint32(ry))) = kI
	rz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	rA = m.G43
	if rz == rA {
		goto fa
	}
	kN = 0
	bD = x
	kO = b | 4
	kP = -2147483641
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	rB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rB
	rC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = rC
	*(*int32)(unsafe.Add(a, uint32(b))) = kN
	rD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rD
	rE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rE
	r1 = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r1
	kQ = 0
	d5 = Fn12434(m, bD, kO, kP, kQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d5
	cF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cF == kQ {
		goto T
	}
	kR = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kR {
		goto T
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kS
	if kS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	kT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kT {
		goto bM
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kU
	if kU != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bM:
	kV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < kV {
		goto bN
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = kW
	if kW != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bN:
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kX
	if d5 != 0 {
		goto fc
	}
	j = l1
	i = kX
	k = 344
	goto b
fa:
	cD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	kJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kJ {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = kJ + 1
fd:
	kK = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < kK {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = kK + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cE
	kL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kL {
		goto bO
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kM
	if kM != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bO:
	kN = cD
	bD = cE
	kO = b
	kP = 8
	goto fb
fc:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(c)+60))
	rF = m.G31
	if bE == rF {
		goto bP
	}
	rG = m.G30
	if bE == rG {
		goto bP
	}
	rH = m.G5
	if bE != rH {
		goto ff
	}
bP:
	rI = m.G31
	k0 = base.B2i32(bE == rI)
fg:
	if k0 != 0 {
		goto fh
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aa = rJ
	goto i
ff:
	kY = 0
	kZ = m.Env.PyObject_IsTrue(m, bE)
	a = m.M
	if kY <= kZ {
		k0 = kZ
		goto fg
	}
	d = l1
	e = kY
	f = 347
	goto a
fh:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	k1 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < k1 {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = k1 + 1
fi:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(b))) = cG
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[309])))
	bF = m.Env.PyObject_VectorcallMethod(m, rL, b, int32(-2147483647), cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bF
	Fn12417(m, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cH
	if bF == 0 {
		j = l1
		i = cH
		k = 348
		goto b
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < k2 {
		goto bQ
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = k3
	if k3 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bQ:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d6
	rM = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[310])))
	Z = Fn12432(m, rN)
	a = m.M
	if Z == 0 {
		j = l1
		i = d6
		k = 351
		goto b
	}
	rO = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[311])))
	rP = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(rP)+72))
	if k5 == 0 {
		goto fj
	}
	rQ = m.T0[k5].(func(*base.Module, int32, int32) int32)(m, Z, k4)
	a = m.M
	y = rQ
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	d7 = 351
	if y == 0 {
		d = l1
		e = Z
		f = d7
		goto a
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < k6 {
		goto bR
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = k7
	if k7 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bR:
	rS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	rT = m.G43
	if rS == rT {
		goto fl
	}
	lc = b + 4
	bG = y
	d8 = 0
	ld = -2147483647
fm:
	*(*int32)(unsafe.Add(a, uint32(b))) = d8
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rV
	le = 0
	aW = Fn12434(m, bG, lc, ld, le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	Fn12417(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < lf {
		goto bS
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = lg
	if lg != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bS:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d9
	if aW == d9 {
		d = l1
		e = d9
		f = d7
		goto a
	}
	lh = Fn12600(m, l0, aW, b+92)
	a = m.M
	li = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < li {
		goto bT
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = lj
	if lj != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bT:
	lk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lk
	if lh == 1 {
		goto bY
	}
	if lh != 0 {
		bI = l1
		ab = 0
		bJ = lk
		bK = d7
		goto g
	}
	ea = 0
	eb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ll = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < ll {
		aa = ea
		goto i
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = lm
	if lm != 0 {
		aa = ea
		goto i
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
	aa = ea
	goto i
fj:
	rR = m.Env.PyObject_GetAttr(m, Z, k4)
	a = m.M
	y = rR
	goto fk
fl:
	cI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	k8 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < k8 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = k8 + 1
fn:
	k9 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < k9 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = k9 + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cJ
	la = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < la {
		goto bU
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = lb
	if lb != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bU:
	lc = b
	bG = cJ
	d8 = cI
	ld = 2
	goto fm
}
func Fn12809(m *base.Module) int32 {
	a := m.M
	var H, l4, b, l5, l6, c, b4, l7, l8, e, l9, eq, ma, er, mb, mc int32
	var aC, F, es, et, cU, md, cV, eu, ev, me, mf, mg, mh, mi, mj, mk int32
	var ml, mm, mn, mo, a3, mp, aD, cW, ew, ex, mq, mr, ms, ey, i, ez int32
	var eA, cX, ag, mt, cY, ah, mu, eB, a4, eC, b5, eD, mv, a5, a6, I int32
	var eE, mw, eF, mx, eG, my, mz, ai, eH, eI, eJ, mA, mB, mC, mD, mE int32
	var mF, mG, aM, eK, eL, eM, eN, mH, mI, B, eO, eP, eQ, eR, eS, mJ int32
	var mK, eT, eU, b6, eV, mL, eW, b7, eX, eY, a7, mM, mN, mO, mP, eZ int32
	var e0, mQ, mR, mS, a8, e1, a9, e2, ba, bb, e3, J, e4, e5, cZ, mT int32
	var c0, aN, bc, e6, e7, e8, mU, e9, fa, mV, mW, mX, mY, mZ, fb, fc int32
	var fd, fe, ff, fg, fh, fi, fj, bd, aj, ak, b8, fk, fl, fm, fn, fo int32
	var fp, fq, fr, aO, fs, ft, fu, b9, fv, fw, ca, fx, fy, cb, fz, fA int32
	var al, c1, fB, aP, fC, aQ, fD, T, x, m0, fE, m1, fF, m2, m3, z int32
	var m4, m5, m6, m7, fG, m8, fH, c2, fI, fJ, c3, fK, m9, fL, c4, fM int32
	var na, be, fN, c5, c6, fO, nb, fP, c7, aR, nc, nd, ne, cc, c8, fQ int32
	var c9, fR, nf, fS, da, fT, ng, fU, bf, db, nh, cd, fV, fW, fX, ni int32
	var nj, ce, fY, fZ, f0, f1, f2, f3, dc, f4, K, f5, nk, f6, nl, f7 int32
	var nm, nn, U, f8, no, f9, np, ga, nq, nr, gb, gc, gd, dd, ns, nt int32
	var bg, ge, gf, de, nu, nv, bh, gg, gh, gi, gj, nw, nx, gk, bi, gl int32
	var gm, gn, gp, gq, gr, cf, gs, gt, gu, gv, gw, cg, gx, gy, gz, ch int32
	var ny, gA, ci, gB, gC, gD, gE, gF, gG, gH, bj, bk, am, bl, bm, cj int32
	var gI, gJ, gK, gL, gM, gN, V, df, nz, gO, gP, gQ, dg, gR, bn, gS int32
	var dh, gT, gU, aS, bo, gV, gW, gX, ck, gY, gZ, g0, g1, g2, g3, aT int32
	var cl, cm, nA, nB, cn, g4, g5, g6, g7, g8, g9, co, di, ha, cp, nC int32
	var cq, hb, hc, hd, he, hf, hg, hh, an, hi, hj, g, h, hk, nD, dj int32
	var nE, bp, hl, hm, nF, nG, nH, hn, dk, ho, aU, bq, hp, hq, nI, nJ int32
	var nK, aV, hr, nL, nM, hs, ht, hu, dl, hv, nN, hw, dm, cr, hx, d int32
	var D, aE, E, ao, nO, nP, hy, nQ, dn, hz, do, hA, dp, hB, cs, dq int32
	var hC, nR, nS, nT, hD, hE, hF, hG, nU, nV, nW, ct, nX, nY, nZ, n0 int32
	var hH, hI, hJ, A, hK, hL, n1, hM, n2, n3, n4, n5, br, dr, hN, hO int32
	var n6, hP, n7, n8, n9, oa, ob, hQ, oc, hR, od, bs, hS, oe, hT, bt int32
	var hU, hV, ds, hW, aW, ap, dt, of, hX, cu, du, og, oh, oi, hY, hZ int32
	var oj, ok, P, cv, h0, h1, h2, ol, h3, h4, aF, om, h5, h6, on, oo int32
	var h7, G, h8, op, h9, ia, aG, ib, ic, id, cw, oq, aH, ie, or, cx int32
	var cy, ig, ih, ii, ij, aX, bu, ik, il, im, bv, in, io, ip, iq, ir int32
	var is, it, cz, iu, iv, os, iw, ot, ix, ou, ov, Q, iy, ow, iz, ox int32
	var iA, oy, oz, aI, iB, iC, oA, oB, dv, dw, iD, iE, dx, dy, iF, iG int32
	var cA, cB, iH, cC, bw, iI, iJ, iK, iL, oC, dz, iM, oD, oE, oF, oG int32
	var iN, dA, dB, dC, aY, W, iO, iP, iQ, iR, iS, oH, oI, oJ, oK, iT int32
	var iU, cD, oL, oM, oN, oO, oP, bx, iV, iW, iX, iY, iZ, oQ, dD, i0 int32
	var i1, oR, dE, oS, oT, oU, i2, i3, oV, oW, dF, i4, i5, oX, i6, oY int32
	var i7, oZ, o0, L, dG, i8, i9, o1, o2, R, ja, dH, jb, jc, jd, dI int32
	var o3, o4, o5, o6, je, jf, jg, jh, ji, by, o7, o8, aq, jj, o9, jk int32
	var pa, jl, pb, pc, X, dJ, pd, jm, pe, jn, pf, pg, N, jo, jp, jq int32
	var jr, ph, pi, bz, js, dK, jt, ju, jv, dL, jw, dM, pj, pk, dN, pl int32
	var jx, pm, jy, pn, po, Y, jz, pp, jA, pq, jB, pr, ps, cE, jC, jD int32
	var dO, aZ, bA, bB, jE, pt, jF, pu, jG, pv, pw, Z, jH, dP, px, jI int32
	var py, jJ, pz, pA, aJ, jK, jL, pB, pC, dQ, dR, jM, jN, dS, dT, jO int32
	var jP, cF, cG, bC, cH, bD, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ int32
	var cI, pD, pE, pF, dU, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka int32
	var C, kb, kc, pG, pH, kd, ke, dV, kf, pI, kg, dW, kh, ki, bE, pJ int32
	var pK, pL, pM, dX, kj, kk, kl, pN, pO, pP, dY, km, dZ, kn, ko, kp int32
	var pQ, O, cJ, d0, kq, kr, d1, pR, d2, cK, ks, kt, ku, kv, d3, pS int32
	var kw, kx, pT, pU, pV, ky, pW, pX, kz, kA, f, kB, kC, kD, aK, kE int32
	var kF, pY, bF, pZ, p0, d4, p1, p2, p3, p4, kG, aa, p5, p6, p7, p8 int32
	var p9, d5, kH, kI, kJ, kK, kL, qa, d6, qb, bG, kM, kN, qc, qd, qe int32
	var kO, d7, kP, kQ, kR, a0, qf, bH, qg, qh, d8, qi, qj, qk, ql, kS int32
	var ab, qm, qn, qo, qp, qq, d9, kT, kU, kV, kW, kX, qr, ea, qs, bI int32
	var kY, kZ, qt, qu, qv, k0, eb, cL, cM, ec, k1, k2, k3, a1, qw, bJ int32
	var qx, qy, ed, qz, qA, qB, qC, k4, ac, qD, qE, qF, qG, qH, ee, k5 int32
	var k6, k7, k8, k9, qI, ef, qJ, bK, la, lb, qK, qL, qM, lc, eg, cN int32
	var cO, eh, ld, le, lf, aL, qN, bL, qO, lg, ei, qP, qQ, qR, qS, lh int32
	var ad, qT, qU, qV, qW, li, lj, qX, ej, lk, ll, lm, ln, a2, ek, qY int32
	var qZ, bM, el, lo, lp, q0, lq, q1, em, lr, ls, ae, lt, bN, bO, bP int32
	var en, j, k, eo, bQ, af, lu, S, l, y, n, o, p, q, r, s int32
	var t, u, v, w, cP, lv, lw, cQ, lx, ly, cR, lz, lA, cS, lB, lC int32
	var cT, lD, lE, lF, ep, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, lG, lH, ar, as, b3, at, au, av, aw, ax, ay, az, aA, aB, lI int32
	var lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY int32
	var lZ, l0, l1, l2, l3 int32
	_, _, _, _, _, _, _, _, _, _, _ = mE, mP, mS, mX, nj, nB, nK, nW, pM, pP, pV
	H = 0
	l4 = m.G0
	b = l4 - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = H
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[312])))
	c = Fn12704(m, l6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	if c == H {
		lu = H
		goto aD
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b4
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[313])))
	e = Fn12704(m, l8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	if e == b4 {
		lu = b4
		goto aD
	}
	l9 = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[314])))
	ma = *(*int32)(unsafe.Add(a, uint32(c)+4))
	er = *(*int32)(unsafe.Add(a, uint32(ma)+72))
	if er == 0 {
		goto cb
	}
	mb = m.T0[er].(func(*base.Module, int32, int32) int32)(m, c, eq)
	a = m.M
	aC = mb
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aC
	if aC == 0 {
		goto i
	}
	F = Fn12810(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = F
	if F == 0 {
		goto i
	}
	es = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < es {
		goto aE
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = et
	if et != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aE:
	cU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	md = m.G17
	if cU != md {
		goto cd
	}
	cV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cV {
		ev = cV
		goto ce
	}
	eu = cV + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = eu
	ev = eu
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = F
	aD = F
	cW = ev
cf:
	if 1073741823 < cW {
		goto aF
	}
	ew = cW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ew
	if ew != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aF:
	ex = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mq
	mr = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mr
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aD
	ms = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	i = Fn12780(m, b+184, 3, ms+127, ey<<25>>31+int32(uint32(ey)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = i
	if i == 0 {
		goto i
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ez {
		goto aG
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eA
	if eA != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aG:
	cX = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mt = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	cY = mt
cg:
	ah = *(*int32)(unsafe.Add(a, uint32(cY)))
	if ah == 0 {
		goto ch
	}
	mu = m.G5
	if ah != mu {
		goto ci
	}
ch:
	eB = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if eB != 0 {
		cY = eB
		goto cg
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a4
	a5 = a4
	a6 = a4
	I = a4
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eE {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eE + 1
ck:
	mw = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[314])))
	mx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if eG == 0 {
		goto cl
	}
	my = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, c, eF)
	a = m.M
	ai = my
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ai
	if ai == 0 {
		aO = e
		goto w
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+56))
	if eI == 0 {
		goto cn
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	if eJ != 0 {
		goto co
	}
cn:
	mA = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mA
	mB = m.G1
	mC = m.G10
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = m.Env.PyErr_Format(m, mD, mB+81690, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	aO = e
w:
	fs = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fs {
		goto c
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ft
	if ft != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
c:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fu
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b9 == fu {
		goto j
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fv {
		goto j
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = fw
	if fw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
j:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ca == 0 {
		goto x
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fx {
		goto x
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = fy
	if fy != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
x:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cb == 0 {
		goto y
	}
	fz = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fz {
		goto y
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = fA
	if fA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
y:
	al = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = al
	if al != 0 {
		goto cp
	}
	fB = 0
	T = fB
	x = fB
z:
	m0 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[317])))
	m1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(m1)+72))
	if fF == 0 {
		goto cq
	}
	m2 = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, e, fE)
	a = m.M
	z = m2
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = z
	if z != 0 {
		goto cs
	}
	di = 472
aH:
	ha = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	cp = *(*int32)(unsafe.Add(a, uint32(ha)))
	nC = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(ha))) = nC
	cq = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cp == 0 {
		goto A
	}
	hb = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hb {
		goto A
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = hc
	if hc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
A:
	if cq == 0 {
		goto B
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hd {
		goto B
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = he
	if he != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
B:
	hf = 0
	if I == hf {
		goto C
	}
	hg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hg {
		goto C
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hh
	if hh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	an = 0
	l = hf
	y = di
	n = e
	o = an
	p = i
	q = an
	r = an
	s = an
	t = an
	u = an
	v = an
	w = an
b:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cP == 0 {
		goto D
	}
	lv = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < lv {
		goto D
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = lw
	if lw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
D:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cQ == 0 {
		goto E
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lx {
		goto E
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ly
	if ly != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
E:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cR == 0 {
		goto F
	}
	lz = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lz {
		goto F
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = lA
	if lA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
F:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cS == 0 {
		goto G
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < lB {
		goto G
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = lC
	if lC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
G:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cT == 0 {
		goto H
	}
	lD = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < lD {
		goto H
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = lE
	if lE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
H:
	lF = m.G1
	Fn12714(m, lF+51478, y, lF+3029)
	a = m.M
	ep = 0
	if c == ep {
		ar = l
		as = n
		b3 = ep
		at = o
		au = p
		av = q
		aw = r
		ax = s
		ay = t
		az = u
		aA = v
		aB = w
		goto k
	}
	bR = l
	bS = n
	bT = ep
	bU = o
	bV = p
	bW = q
	bX = r
	bY = s
	bZ = t
	b0 = u
	b1 = v
	b2 = w
aI:
	lG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lG {
		ar = bR
		as = bS
		b3 = bT
		at = bU
		au = bV
		av = bW
		aw = bX
		ax = bY
		ay = bZ
		az = b0
		aA = b1
		aB = b2
		goto k
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lH
	if lH != 0 {
		ar = bR
		as = bS
		b3 = bT
		at = bU
		au = bV
		av = bW
		aw = bX
		ax = bY
		ay = bZ
		az = b0
		aA = b1
		aB = b2
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = bR
	as = bS
	b3 = bT
	at = bU
	au = bV
	av = bW
	aw = bX
	ax = bY
	ay = bZ
	az = b0
	aA = b1
	aB = b2
k:
	if as == 0 {
		goto I
	}
	lI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lI {
		goto I
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = lJ
	if lJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
I:
	if au == 0 {
		goto J
	}
	lK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < lK {
		goto J
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = lL
	if lL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
J:
	if aA == 0 {
		goto K
	}
	lM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lM {
		goto K
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lN
	if lN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
K:
	if ay == 0 {
		goto L
	}
	lO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lO {
		goto L
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lP
	if lP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
L:
	if at == 0 {
		goto M
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lQ {
		goto M
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = lR
	if lR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
M:
	if az == 0 {
		goto N
	}
	lS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lS {
		goto N
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lT
	if lT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
N:
	if aw == 0 {
		goto O
	}
	lU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lU {
		goto O
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = lV
	if lV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
O:
	if ax == 0 {
		goto P
	}
	lW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < lW {
		goto P
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lX
	if lX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
P:
	if aB == 0 {
		goto Q
	}
	lY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lY {
		goto Q
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lZ
	if lZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Q:
	if av == 0 {
		goto R
	}
	l0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < l0 {
		goto R
	}
	l1 = l0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = l1
	if l1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
R:
	if ar == 0 {
		goto S
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < l2 {
		goto S
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = l3
	if l3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
S:
	m.G0 = b + 208
	return b3
aD:
	S = 0
	l = lu
	y = 465
	n = S
	o = S
	p = S
	q = S
	r = S
	s = S
	t = S
	u = S
	v = S
	w = S
	goto b
cb:
	mc = m.Env.PyObject_GetAttr(m, c, eq)
	a = m.M
	aC = mc
	goto cc
i:
	af = 0
	l = b4
	y = 466
	n = e
	o = af
	p = af
	q = af
	r = af
	s = af
	t = af
	u = af
	v = af
	w = af
	goto b
cd:
	me = m.G36
	if cU != me {
		goto ct
	}
	mf = m.G36
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+44))
	mh = m.T0[mg].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	a3 = mh
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a3
	if a3 == 0 {
		goto i
	}
	mp = *(*int32)(unsafe.Add(a, uint32(F)))
	aD = a3
	cW = mp
	goto cf
ct:
	mi = m.G35
	if cU == mi {
		mj = m.G35
		mk = *(*int32)(unsafe.Add(a, uint32(mj)+44))
		ml = m.T0[mk].(func(*base.Module, int32) int32)(m, F)
		a = m.M
		a3 = ml
		goto aJ
	}
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[318])))
	mo = m.Env.PyObject_Format(m, F, mn)
	a = m.M
	a3 = mo
	goto aJ
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ah
	eC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eC {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eC + 1
cu:
	b5 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b5
	eD = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eD {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = eD + 1
cv:
	mv = m.Env.PyException_GetTraceback(m, ah)
	a = m.M
	a5 = ah
	a6 = b5
	I = mv
	goto cj
cl:
	mz = m.Env.PyObject_GetAttr(m, c, eF)
	a = m.M
	ai = mz
	goto cm
d:
	hk = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[319])))
	dj = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[320])))
	nE = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, nD, dj, nE)
	a = m.M
	if bp == 0 {
		goto cw
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hl {
		bq = bp
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = hl + 1
	bq = bp
aK:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hp
	if h != 0 {
		goto cx
	}
	hq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = hq + 20685
	nI = m.G27
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_Format(m, nJ, hq+11168, b)
	a = m.M
	aV = 0
	l = hp
	y = 478
	n = e
	o = bq
	p = i
	q = aV
	r = aV
	s = aV
	t = g
	u = aV
	v = aV
	w = aV
	goto b
aL:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	g = hi
	h = hj
	goto d
co:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[321])))
	aM = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, ai, mG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aM
	if aM == 0 {
		aO = e
		goto w
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eK {
		goto aM
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eL
	if eL != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aM:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aM
	eN = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	B = m.Env.PyObject_VectorcallMethod(m, mI, b+140, int32(-2147483645), eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = B
	eO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eO {
		goto aN
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eP
	if eP != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aN:
	eQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eQ {
		goto aO
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eR
	if eR != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if B == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
		goto j
	}
	eS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	mJ = m.G21
	if eS == mJ {
		goto cy
	}
	mK = m.G20
	if eS != mK {
		goto cz
	}
	eT = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if eT != 2 {
		a7 = eT
		goto aP
	}
	eU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eV {
		eW = eU
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = eV + 1
	mL = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eW = mL
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eX {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = eX + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b7
	ba = b7
	bb = b6
aQ:
	e3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if e3 <= 1073741823 {
		goto cC
	}
	bd = b + 196
	aj = ba
	ak = bb
l:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b8
	if a6 == b8 {
		goto T
	}
	fk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fk {
		goto T
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fl
	if fl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
T:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fm
	if a5 == fm {
		goto U
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fn {
		goto U
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fo
	if fo != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
U:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fp
	if I == fp {
		g = aj
		h = ak
		goto d
	}
	fq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fq {
		g = aj
		h = ak
		goto d
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fr
	if fr != 0 {
		g = aj
		h = ak
		goto d
	}
	hi = aj
	hj = ak
	goto aL
aR:
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
	bd = fh
	aj = fi
	ak = fj
	goto l
cC:
	fe = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fe
	ff = b + 196
	if fe != 0 {
		bd = ff
		aj = ba
		ak = bb
		goto l
	}
	fg = B
	fh = ff
	fi = ba
	fj = bb
	goto aR
cz:
	J = m.Env.PyObject_GetIter(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = J
	if J == 0 {
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e4 {
		goto aS
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e5
	if e5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aS:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cZ
	mT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(mT)+112))
	aN = m.T0[c0].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aN
	if aN == cZ {
		e6 = cZ
		goto cD
	}
	bc = m.T0[c0].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if bc != 0 {
		goto cE
	}
	e6 = 1
cD:
	e7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e7 {
		goto aT
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e8
	if e8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	mU = Fn12811(m)
	a = m.M
	if mU != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e6
	e9 = m.G1
	if aN != 0 {
		goto cF
	}
	fa = 30434
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e9 + fa
	mV = m.G25
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, e9+59554, b+128)
	a = m.M
	goto c
cH:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a8
	e1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e1 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = e1 + 1
cI:
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a9
	e2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e2 {
		ba = a9
		bb = a8
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = e2 + 1
	ba = a9
	bb = a8
	goto aQ
aP:
	if a7 < 3 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	mM = m.G1
	mN = m.G25
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_Format(m, mO, mM+123429, b+96)
	a = m.M
	goto c
cy:
	eY = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if eY == 2 {
		goto cH
	}
	a7 = eY
	goto aP
cJ:
	if a7 < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	eZ = m.G1
	if a7 != 0 {
		goto cK
	}
	e0 = 30434
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eZ + e0
	mQ = m.G25
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = m.Env.PyErr_Format(m, mR, eZ+59554, b+112)
	a = m.M
	goto c
cK:
	e0 = 123923
	goto cL
cE:
	mY = m.T0[c0].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	mZ = Fn12812(m, mY)
	a = m.M
	if mZ < 0 {
		aO = bc
		goto w
	}
	fb = *(*int32)(unsafe.Add(a, uint32(J)))
	if fb <= 1073741823 {
		goto cM
	}
	bd = b + 176
	aj = bc
	ak = aN
	goto l
cF:
	fa = 123923
	goto cG
cM:
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fc
	fd = b + 176
	if fc == 0 {
		fg = J
		fh = fd
		fi = bc
		fj = aN
		goto aR
	}
	bd = fd
	aj = bc
	ak = aN
	goto l
cp:
	aP = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aP
	fC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fC {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fC + 1
cN:
	aQ = *(*int32)(unsafe.Add(a, uint32(al)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aQ
	if aQ == 0 {
		T = 0
		x = aP
		goto z
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fD {
		T = aQ
		x = aP
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fD + 1
	T = aQ
	x = aP
	goto z
cq:
	m3 = m.Env.PyObject_GetAttr(m, e, fE)
	a = m.M
	z = m3
	goto cr
cs:
	if x == z {
		cd = 1
		goto m
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+84))
	if -1 < m5 {
		goto V
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if m6&64 == 0 {
		goto V
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(m7)+84))
	if -1 < fG {
		goto aU
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if m8&64 == 0 {
		goto aU
	}
	fH = 1
	if x == z {
		be = fH
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if c2 == 0 {
		goto cO
	}
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	if fJ < 1 {
		be = fI
		goto e
	}
	c3 = c2 + 16
	fK = fJ
cP:
	m9 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if m9 == z {
		goto cQ
	}
	fL = fK + -1
	if fL == 0 {
		be = fI
		goto e
	}
	c3 = c3 + 4
	fK = fL
	goto cP
m:
	fV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fV {
		goto aV
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fW
	if fW != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aV:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fX
	if al == fX {
		goto aW
	}
	ni = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if ni == T {
		goto aW
	}
	nj = m.Env.PyException_SetTraceback(m, al, T)
	a = m.M
aW:
	ce = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = al
	if ce == 0 {
		goto W
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fY {
		goto W
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = fZ
	if fZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
W:
	if x == 0 {
		goto X
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f0 {
		goto X
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f1
	if f1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	if T == 0 {
		goto Y
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f2 {
		goto Y
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f3
	if f3 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dc
	if cd != 0 {
		goto cR
	}
	di = 471
	goto aH
V:
	nh = m.Env.PyErr_GivenExceptionMatches(m, x, z)
	a = m.M
	cd = nh
	goto m
aU:
	if fG&67108864 == 0 {
		goto V
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= c5 {
		goto cS
	}
	db = 0
aX:
	cd = db
	goto m
aY:
	cd = fN
	goto m
e:
	fN = be
	goto aY
cO:
	c4 = x
cT:
	if c4 == 0 {
		goto cU
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c4)+128))
	if fM != z {
		c4 = fM
		goto cT
	}
	be = fH
	goto e
cQ:
	fN = 1
	goto aY
cU:
	na = m.G14
	be = base.B2i32(z == na)
	goto e
cS:
	c6 = z + 16
	fO = c5
cV:
	nb = *(*int32)(unsafe.Add(a, uint32(c6)))
	if x == nb {
		goto cW
	}
	fP = fO + -1
	if fP != 0 {
		c6 = c6 + 4
		fO = fP
		goto cV
	}
	c7 = 0
cX:
	aR = *(*int32)(unsafe.Add(a, uint32(z+16+c7<<2)))
	nc = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+84))
	if -1 < nd {
		goto f
	}
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+87)))
	if ne&64 == 0 {
		goto f
	}
	cc = 1
	if x == aR {
		bf = cc
		goto g
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if c8 == 0 {
		goto cY
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	if fQ < 1 {
		goto f
	}
	c9 = c8 + 16
	fR = fQ
cZ:
	nf = *(*int32)(unsafe.Add(a, uint32(c9)))
	if nf == aR {
		bf = cc
		goto g
	}
	fS = fR + -1
	if fS == 0 {
		goto f
	}
	c9 = c9 + 4
	fR = fS
	goto cZ
cW:
	db = 1
	goto aX
g:
	db = bf
	goto aX
c0:
	bf = 0
	goto g
f:
	fU = c7 + 1
	if fU != c5 {
		c7 = fU
		goto cX
	}
	goto c0
cY:
	da = x
c1:
	if da == 0 {
		goto c2
	}
	fT = *(*int32)(unsafe.Add(a, uint32(da)+128))
	if fT != aR {
		da = fT
		goto c1
	}
	bf = cc
	goto g
c2:
	ng = m.G14
	if aR == ng {
		bf = cc
		goto g
	}
	goto f
cR:
	f4 = m.G1
	Fn12714(m, f4+51478, 471, f4+3029)
	a = m.M
	Fn12762(m, ag, b+172, b+204, b+196)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+204))
	f5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f5 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = f5 + 1
c3:
	nk = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[323])))
	nl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(nl)+72))
	if f7 == 0 {
		goto c4
	}
	nm = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, c, f6)
	a = m.M
	U = nm
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = U
	f8 = 473
	if U != 0 {
		goto c6
	}
	bk = f8
	am = 0
n:
	bl = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bm
	cj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cj == bm {
		goto Z
	}
	gI = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gI {
		goto Z
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = gJ
	if gJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
Z:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gK
	if am == gK {
		goto aa
	}
	gL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gL {
		goto aa
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gM
	if gM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aa:
	gN = *(*int32)(unsafe.Add(a, uint32(bl)+92))
	V = *(*int32)(unsafe.Add(a, uint32(gN)))
	df = 0
	*(*int32)(unsafe.Add(a, uint32(gN))) = df
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = df
	if V == df {
		goto c7
	}
	nz = m.G5
	if V != nz {
		goto c8
	}
c7:
	gO = 0
	if V == gO {
		goto ab
	}
	gP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gP {
		goto ab
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gQ
	if gQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ab:
	gT = 0
	gU = gO
	aS = gT
	bo = gT
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aS
	Fn12762(m, bl, b+164, b+160, b+156)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gV {
		goto aZ
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gW
	if gW != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aZ:
	gX = *(*int32)(unsafe.Add(a, uint32(bl)+92))
	ck = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gU
	if ck == 0 {
		goto ac
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gY {
		goto ac
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = gZ
	if gZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ac:
	if bo == 0 {
		goto ad
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < g0 {
		goto ad
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = g1
	if g1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ad:
	if aS == 0 {
		goto ae
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g2 {
		goto ae
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g3
	if g3 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cm == 0 {
		goto a0
	}
	nA = *(*int32)(unsafe.Add(a, uint32(cm)+20))
	if nA == aT {
		goto a0
	}
	nB = m.Env.PyException_SetTraceback(m, cm, aT)
	a = m.M
a0:
	cn = *(*int32)(unsafe.Add(a, uint32(bl)+88))
	*(*int32)(unsafe.Add(a, uint32(bl)+88)) = cm
	if cn == 0 {
		goto af
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < g4 {
		goto af
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = g5
	if g5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
af:
	if cl == 0 {
		goto ag
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < g6 {
		goto ag
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = g7
	if g7 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ag:
	if aT == 0 {
		goto ah
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g8 {
		goto ah
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = g9
	if g9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ah:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
	di = bk
	goto aH
c4:
	nn = m.Env.PyObject_GetAttr(m, c, f6)
	a = m.M
	U = nn
	goto c5
c6:
	no = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[324])))
	np = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(np)+76))
	if ga == 0 {
		goto da
	}
	nq = m.T0[ga].(func(*base.Module, int32, int32, int32) int32)(m, c, f9, U)
	a = m.M
	gb = nq
db:
	if gb < 0 {
		bk = f8
		am = U
		goto n
	}
	gc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gc {
		goto a1
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gd
	if gd != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dd
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[325])))
	bg = Fn12713(m, nt, b+144, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bg
	if bg != 0 {
		goto dc
	}
	bk = 474
	am = dd
	goto n
da:
	nr = m.Env.PyObject_SetAttr(m, c, f9, U)
	a = m.M
	gb = nr
	goto db
dc:
	ge = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ge {
		goto a2
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gf
	if gf != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = de
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[325])))
	bh = Fn12713(m, nv, b+144, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bh
	if bh == 0 {
		bk = 475
		am = de
		goto n
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gg {
		goto a3
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gh
	if gh != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	gi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gi {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gi + 1
dd:
	gj = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	gk = 0
	bi = m.Env.PyObject_VectorcallMethod(m, nx, b+140, int32(-2147483646), gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bi
	gl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gl {
		goto a4
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gm
	if gm != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if bi == 0 {
		bk = 476
		am = gk
		goto n
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gn {
		goto a5
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gp
	if gp != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	gq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gq {
		goto a6
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gr
	if gr != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a6:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cf == 0 {
		goto ai
	}
	gs = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gs {
		goto ai
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = gt
	if gt != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	gu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gu {
		goto a7
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gv
	if gv != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a7:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gw
	cg = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cg == gw {
		goto aj
	}
	gx = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gx {
		goto aj
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = gy
	if gy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aj:
	gz = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	ch = *(*int32)(unsafe.Add(a, uint32(gz)))
	ny = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(gz))) = ny
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gA
	ci = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ch == gA {
		goto ak
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gB {
		goto ak
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = gC
	if gC != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
ak:
	if ci == 0 {
		goto al
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gD {
		goto al
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = gE
	if gE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
al:
	gF = 0
	if I == 0 {
		g = gF
		h = 0
		goto d
	}
	gG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gG {
		g = gF
		h = 0
		goto d
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gH
	bj = 0
	if gH == bj {
		hi = bj
		hj = bj
		goto aL
	}
	g = bj
	h = bj
	goto d
c8:
	dg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gR {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = gR + 1
de:
	bn = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if bn != 0 {
		goto df
	}
	dh = 0
a8:
	gU = V
	aS = dh
	bo = dg
	goto c9
df:
	gS = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gS {
		dh = bn
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = gS + 1
	dh = bn
	goto a8
cw:
	hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if hm == 0 {
		goto a9
	}
	nF = m.G11
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = m.Env.PyErr_GivenExceptionMatches(m, hm, nG)
	a = m.M
	if nH != 0 {
		goto dg
	}
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hn
	ho = hn
dh:
	aU = 0
	l = ho
	y = 477
	n = e
	o = aU
	p = i
	q = aU
	r = aU
	s = aU
	t = g
	u = aU
	v = h
	w = aU
	goto b
a9:
	dk = Fn12720(m, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dk
	if dk != 0 {
		bq = dk
		goto aK
	}
	ho = 0
	goto dh
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
cx:
	hr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nL = m.G20
	if hr == nL {
		goto di
	}
	nM = m.G21
	if hr != nM {
		goto dj
	}
di:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	hs = 0
	ht = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ht {
		dm = hs
		cr = hs
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ht + 1
	hu = 0
	dm = hu
	cr = hu
ba:
	hx = 0
	d = bq
	D = hx
	aE = dm
	E = hx
dk:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cr != 0 {
		goto dl
	}
	nO = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	nP = m.G20
	hy = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if nO != nP {
		goto dm
	}
	if hy <= aE {
		goto o
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(nQ+aE<<2)))
	hz = *(*int32)(unsafe.Add(a, uint32(dn)))
	if hz < 1073741824 {
		dp = dn
		hB = hz
		goto bb
	}
	cs = dn
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cs
	C = cs
	kb = aE + 1
dn:
	kc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	pG = m.G21
	if kc == pG {
		goto do
	}
	pH = m.G20
	if kc != pH {
		goto dp
	}
	kd = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if kd != 2 {
		bE = kd
		goto bd
	}
	ke = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(ke)))
	kf = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < kf {
		kg = ke
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = kf + 1
	pI = *(*int32)(unsafe.Add(a, uint32(C)+12))
	kg = pI
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < kh {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = kh + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dW
be:
	ko = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ko {
		goto bf
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kp
	if kp != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	f = pQ
ds:
	if E == 0 {
		goto am
	}
	kB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kB {
		goto am
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kC
	if kC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kD
	aK = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if D == kD {
		goto an
	}
	kE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kE {
		goto an
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kF
	if kF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	pY = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[328])))
	pZ = m.G5
	if bF != pZ {
		goto dt
	}
	p0 = m.G5
	if f != p0 {
		goto p
	}
ao:
	kL = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[319])))
	d6 = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[320])))
	qb = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, qa, d6, qb)
	a = m.M
	if bG == 0 {
		goto du
	}
	kM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < kM {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = kM + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bG
	kP = bG
dw:
	kQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kQ {
		goto bg
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kR
	if kR != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	a0 = kP
dx:
	qf = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[329])))
	qg = m.G5
	if bH != qg {
		goto dy
	}
	qh = m.G5
	if f != qh {
		goto q
	}
ap:
	kX = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[319])))
	ea = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[330])))
	qs = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, qr, ea, qs)
	a = m.M
	if bI == 0 {
		goto dz
	}
	kY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < kY {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = kY + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bI
	k1 = bI
dB:
	k2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < k2 {
		goto bh
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = k3
	if k3 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	a1 = k1
dC:
	qw = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[331])))
	qx = m.G5
	if bJ != qx {
		goto dD
	}
	qy = m.G5
	if f != qy {
		goto r
	}
aq:
	k9 = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[319])))
	ef = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[330])))
	qJ = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, qI, ef, qJ)
	a = m.M
	if bK == 0 {
		goto dE
	}
	la = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < la {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = la + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bK
	ld = bK
dG:
	le = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < le {
		goto bi
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = lf
	if lf != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	aL = ld
dH:
	qN = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[332])))
	qO = m.G5
	if bL != qO {
		goto dI
	}
	lg = m.G5
	if f == lg {
		a2 = lg
		goto ar
	}
as:
	lh = 482
	ad = m.Env.PyObject_RichCompare(m, f, bL, int32(2))
	a = m.M
	if ad == 0 {
		li = lh
		lj = aL
		goto bj
	}
	qT = m.G31
	if ad == qT {
		goto bk
	}
	qU = m.G30
	if ad == qU {
		goto bk
	}
	qV = m.G5
	if ad != qV {
		goto dJ
	}
bk:
	qW = m.G31
	ej = base.B2i32(ad == qW)
dK:
	lk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lk {
		goto bl
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ll
	if ll != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bl:
	lm = 0
	if ej < lm {
		bN = lm
		bO = lh
		bP = aL
		goto h
	}
	ln = ej
dL:
	if ln == 0 {
		d = aL
		D = aK
		aE = kb
		E = f
		goto dk
	}
	a2 = f
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ek
	qY = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[325])))
	bM = Fn12713(m, qZ, b+144, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bM
	if bM != 0 {
		goto dM
	}
	el = 0
	l = ek
	y = 482
	n = e
	o = aL
	p = i
	q = el
	r = aK
	s = el
	t = g
	u = a2
	v = h
	w = el
	goto b
bm:
	bQ = 0
	l = hv
	y = 478
	n = e
	o = bq
	p = i
	q = bQ
	r = bQ
	s = bQ
	t = g
	u = bQ
	v = h
	w = bQ
	goto b
dj:
	dl = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dl
	hv = 0
	if dl == hv {
		goto bm
	}
	nN = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(nN)+112))
	if hw == 0 {
		goto bm
	}
	dm = -1
	cr = hw
	goto ba
a:
	eo = 0
	l = j
	y = k
	n = e
	o = d
	p = i
	q = eo
	r = D
	s = eo
	t = g
	u = E
	v = h
	w = eo
	goto b
bn:
	j = 0
	k = 478
	goto a
h:
	en = 0
	l = bN
	y = bO
	n = e
	o = bP
	p = i
	q = en
	r = aK
	s = en
	t = g
	u = f
	v = h
	w = en
	goto b
dN:
	kq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kq {
		goto bo
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kr
	if kr != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bo:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d1
	pR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(pR)+112))
	cK = m.T0[d2].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cK
	if cK == d1 {
		kt = d1
		goto dO
	}
	ks = m.T0[d2].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ks
	if ks != 0 {
		goto dP
	}
	kt = 1
dO:
	ku = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ku {
		goto bp
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kv
	if kv != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bp:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d3
	pS = Fn12811(m)
	a = m.M
	if pS != 0 {
		j = d3
		k = cJ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kt
	kw = m.G1
	if cK != 0 {
		goto dQ
	}
	kx = 30434
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kw + kx
	pT = m.G25
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	pV = m.Env.PyErr_Format(m, pU, kw+59554, b+48)
	a = m.M
	j = d3
	k = cJ
	goto a
at:
	j = 0
	k = d0
	goto a
o:
	hD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hD {
		goto bq
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hE
	if hE != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bq:
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hF
	if g != 0 {
		goto dS
	}
	hG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hG + 26371
	nU = m.G27
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_Format(m, nV, hG+11168, b+64)
	a = m.M
	ct = 0
	l = hF
	y = 483
	n = e
	o = d
	p = i
	q = ct
	r = D
	s = ct
	t = ct
	u = E
	v = h
	w = ct
	goto b
dl:
	dq = m.T0[cr].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dq
	if dq != 0 {
		C = dq
		kb = aE
		goto dn
	}
	hC = m.Env.PyErr_Occurred(m)
	a = m.M
	if hC == 0 {
		goto o
	}
	nR = m.G22
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = Fn12773(m, hC, nS)
	a = m.M
	if nT == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bb:
	*(*int32)(unsafe.Add(a, uint32(dp))) = hB + 1
	cs = dp
	goto bc
dm:
	if hy <= aE {
		goto o
	}
	do = *(*int32)(unsafe.Add(a, uint32(ao+aE<<2+16)))
	hA = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < hA {
		cs = do
		goto bc
	}
	dp = do
	hB = hA
	goto bb
dS:
	nX = m.G31
	if g == nX {
		goto br
	}
	nY = m.G30
	if g == nY {
		goto br
	}
	nZ = m.G5
	if g != nZ {
		goto dT
	}
br:
	n0 = m.G31
	hJ = base.B2i32(g == n0)
dU:
	if hJ == 0 {
		goto bs
	}
	A = Fn12810(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = A
	hK = 483
	if A == 0 {
		d0 = hK
		goto at
	}
	hL = 0
	n1 = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[333])))
	if A == hM {
		bt = hL
		goto s
	}
	n2 = m.G5
	if A != n2 {
		goto dV
	}
	bt = 1
s:
	hU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hU {
		goto bt
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hV
	if hV != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bt:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ds
	if bt == ds {
		goto bs
	}
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hW
	aW = Fn12810(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aW
	ap = 484
	if aW == hW {
		j = ds
		k = ap
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	dt = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = of
	hX = b + 144
	cu = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[335])))
	du = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	og = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[336])))
	if du != og {
		goto dW
	}
	hY = 24
dX:
	hZ = *(*int32)(unsafe.Add(a, uint32(cu+hY)))
	if hZ == 0 {
		goto bu
	}
	oj = m.T0[hZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, cu, hX, -2147483646, 0)
	a = m.M
	P = oj
dY:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = P
	h0 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < h0 {
		goto bv
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = h1
	if h1 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bv:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h2
	if P == h2 {
		j = cv
		k = ap
		goto a
	}
	ol = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[337])))
	aF = m.Env.X_PyType_Lookup(m, h3, h4)
	a = m.M
	if aF == 0 {
		goto dZ
	}
	om = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(om)+136))
	if h5 != 0 {
		goto d0
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < h6 {
		G = aF
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = h6 + 1
	G = aF
bw:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h8
	op = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[338])))
	aG = m.Env.X_PyType_Lookup(m, h9, ia)
	a = m.M
	if aG == h8 {
		goto d1
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+136))
	if ic != 0 {
		goto d2
	}
	id = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < id {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = id + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aG
	aH = aG
	ie = ib
d4:
	or = m.G43
	if ie == or {
		goto d5
	}
	aX = 0
	bu = aH
	ik = cX
	il = -2147483648
d6:
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = im
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX
	bv = Fn12713(m, bu, ik, il)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bv
	if aX == im {
		goto au
	}
	in = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < in {
		goto au
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = io
	if io != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	ip = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ip {
		goto bx
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = iq
	if iq != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bx:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ir
	if bv == ir {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	is = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < is {
		goto by
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = it
	if it != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
by:
	cz = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn12768(m, cz, b+180, b+200, b+152)
	a = m.M
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iu
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iv {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iv + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	os = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[324])))
	ot = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(ot)+72))
	if ix == 0 {
		goto d8
	}
	ou = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, c, iw)
	a = m.M
	Q = ou
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Q
	iy = 0
	if Q == iy {
		dz = iy
		goto bz
	}
	ow = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[339])))
	ox = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(ox)+72))
	if iA == 0 {
		goto ea
	}
	oy = m.T0[iA].(func(*base.Module, int32, int32) int32)(m, Q, iz)
	a = m.M
	aI = oy
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aI
	if aI != 0 {
		goto ec
	}
	dz = Q
bz:
	Fn12696(m, dz)
	a = m.M
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = iM
	oD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn12696(m, oD)
	a = m.M
	oE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn12696(m, oE)
	a = m.M
	oF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn12696(m, oF)
	a = m.M
	oG = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn12696(m, oG)
	a = m.M
	iN = m.G1
	Fn12714(m, iN+51478, 485, iN+3029)
	a = m.M
	Fn12762(m, cz, b+172, b+176, b+168)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dC
	aY = m.Env.PyTuple_FromArray(m, b+140, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aY
	if aY == iM {
		goto aw
	}
	W = Fn12709(m, G, aY)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iO {
		goto bA
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iP
	if iP != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bA:
	iQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iQ {
		goto bB
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iR
	if iR != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bB:
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iS
	if W == iS {
		goto aw
	}
	oH = m.G31
	if W == oH {
		goto bC
	}
	oI = m.G30
	if W == oI {
		goto bC
	}
	oJ = m.G5
	if W != oJ {
		goto ed
	}
bC:
	oK = m.G31
	dD = base.B2i32(W == oK)
ee:
	i0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < i0 {
		goto bD
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = i1
	if i1 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bD:
	if dD < 0 {
		goto aw
	}
	if dD != 0 {
		goto ef
	}
	oR = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn12805(m, oR, dA, dB, dC)
	a = m.M
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dE
aw:
	oS = *(*int32)(unsafe.Add(a, uint32(b)+180))
	oT = *(*int32)(unsafe.Add(a, uint32(b)+200))
	oU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn12771(m, cz, oS, oT, oU)
	a = m.M
	i2 = 0
eg:
	i3 = 0
	l = i2
	y = ap
	n = e
	o = d
	p = i
	q = i3
	r = D
	s = bv
	t = g
	u = E
	v = h
	w = i3
	goto b
dT:
	hH = 0
	hI = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if hH <= hI {
		hJ = hI
		goto dU
	}
	j = hH
	k = 483
	goto a
bE:
	j7 = m.G5
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < j8 {
		ka = j7
		goto eh
	}
	j9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j9))) = j8 + 1
	ka = j9
eh:
	bR = j3
	bS = e
	bT = ka
	bU = d
	bV = i
	bW = j4
	bX = D
	bY = j5
	bZ = g
	b0 = E
	b1 = h
	b2 = j6
	goto aI
bF:
	j2 = 0
	j3 = j1
	j4 = j2
	j5 = bv
	j6 = j2
	goto bE
ax:
	j0 = 0
	l = dU
	y = 490
	n = e
	o = d
	p = i
	q = j0
	r = D
	s = j0
	t = g
	u = E
	v = h
	w = aq
	goto b
ef:
	Fn12696(m, dA)
	a = m.M
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cI
	Fn12696(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cI
	Fn12696(m, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cI
	pD = *(*int32)(unsafe.Add(a, uint32(b)+180))
	pE = *(*int32)(unsafe.Add(a, uint32(b)+200))
	pF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn12771(m, cz, pD, pE, pF)
	a = m.M
	j1 = cI
	goto bF
bs:
	oX = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[340])))
	oY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(oY)+72))
	if i7 == 0 {
		goto ei
	}
	oZ = m.T0[i7].(func(*base.Module, int32, int32) int32)(m, c, i6)
	a = m.M
	L = oZ
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = L
	dG = 487
	if L == 0 {
		d0 = dG
		goto at
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < i8 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = i8 + 1
ek:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i9
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = L
	R = m.Env.PyObject_VectorcallMethod(m, o2, b+140, int32(-2147483647), i9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = R
	ja = *(*int32)(unsafe.Add(a, uint32(L)))
	if ja < 1073741824 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
ay:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dI
	if R == dI {
		j = dI
		k = dG
		goto a
	}
	o3 = m.G31
	if R == o3 {
		goto bG
	}
	o4 = m.G30
	if R == o4 {
		goto bG
	}
	o5 = m.G5
	if R != o5 {
		goto em
	}
bG:
	o6 = m.G31
	jg = base.B2i32(R == o6)
en:
	jh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jh {
		goto bH
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ji
	if ji != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bH:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = by
	if jg == by {
		goto eo
	}
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[342])))
	aq = Fn12704(m, o8)
	a = m.M
	if aq != 0 {
		goto ep
	}
	j = by
	k = 489
	goto a
dV:
	n3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	n4 = m.G17
	if n3 != n4 {
		goto eq
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if n5 != 1 {
		goto er
	}
	br = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dr = br & 32
	hN = int32(uint32(br)>>2) & 7
	if hN == 1 {
		goto es
	}
	if hN != 2 {
		goto et
	}
	if dr == 0 {
		goto eu
	}
	if br&64 != 0 {
		goto ev
	}
	hO = 28
ew:
	n6 = int32(*(*uint16)(unsafe.Add(a, uint32(A+hO))))
	bs = n6
t:
	if bs == 45 {
		bt = hL
		goto s
	}
er:
	bt = 1
	goto s
eq:
	hS = 0
	oe = m.Env.PyObject_RichCompare(m, A, hM, int32(3))
	a = m.M
	hT = Fn12792(m, oe)
	a = m.M
	if hT < hS {
		j = hS
		k = hK
		goto a
	}
	bt = hT
	goto s
et:
	if dr == 0 {
		goto ex
	}
	if br&64 != 0 {
		goto ey
	}
	hQ = 28
ez:
	hR = A + hQ
eA:
	od = *(*int32)(unsafe.Add(a, uint32(hR)))
	bs = od
	goto t
eu:
	oa = *(*int32)(unsafe.Add(a, uint32(A)+28))
	ob = int32(*(*uint16)(unsafe.Add(a, uint32(oa))))
	bs = ob
	goto t
es:
	if dr == 0 {
		goto eB
	}
	if br&64 != 0 {
		goto eC
	}
	hP = 28
eD:
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(A+hP))))
	bs = n7
	goto t
ev:
	hO = 20
	goto ew
eB:
	n8 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(n8))))
	bs = n9
	goto t
eC:
	hP = 20
	goto eD
ex:
	oc = *(*int32)(unsafe.Add(a, uint32(A)+28))
	hR = oc
	goto eA
ey:
	hQ = 20
	goto ez
bu:
	ok = m.Env.PyObject_VectorcallDict(m, cu, hX, int32(-2147483646), int32(0))
	a = m.M
	P = ok
	goto dY
dW:
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(du)+85)))
	if oh&8 == 0 {
		goto bu
	}
	oi = *(*int32)(unsafe.Add(a, uint32(du)+28))
	hY = oi
	goto dX
d0:
	h7 = m.T0[h5].(func(*base.Module, int32, int32, int32) int32)(m, aF, P, h3)
	a = m.M
	if h7 == 0 {
		j = cv
		k = ap
		goto a
	}
	G = h7
	goto bw
dZ:
	on = m.G4
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	m.Env.PyErr_SetObject(m, oo, h4)
	a = m.M
	j = cv
	k = ap
	goto a
av:
	dF = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i4 {
		j = dF
		k = ap
		goto a
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = i5
	if i5 != 0 {
		j = dF
		k = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	j = dF
	k = ap
	goto a
d1:
	oV = m.G4
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	m.Env.PyErr_SetObject(m, oW, ia)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto av
d2:
	cw = m.T0[ic].(func(*base.Module, int32, int32, int32) int32)(m, aG, P, h9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cw
	if cw == 0 {
		goto av
	}
	oq = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	aH = cw
	ie = oq
	goto d4
d5:
	cx = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ig {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = ig + 1
eE:
	ih = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ih {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = ih + 1
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cy
	ii = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ii {
		goto bI
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ij
	if ij != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bI:
	aX = cx
	bu = cy
	ik = b + 140
	il = 1
	goto d6
d8:
	ov = m.Env.PyObject_GetAttr(m, c, iw)
	a = m.M
	Q = ov
	goto d9
ed:
	oQ = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	dD = oQ
	goto ee
eG:
	iT = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iT {
		goto bJ
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = iU
	if iU != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bJ:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cD
	oL = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn12696(m, oL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cD
	oM = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn12696(m, oM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cD
	oN = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn12696(m, oN)
	a = m.M
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[343])))
	bx = Fn12709(m, G, oP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	iV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iV {
		goto bK
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iW
	if iW != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bK:
	if bx == 0 {
		i2 = cD
		goto eg
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < iX {
		goto bL
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = iY
	if iY != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bL:
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = iZ
	j1 = iZ
	goto bF
ea:
	oz = m.Env.PyObject_GetAttr(m, Q, iz)
	a = m.M
	aI = oz
	goto eb
ec:
	iB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iB {
		goto bM
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iC
	if iC != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	oA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oB = m.G43
	if oA != oB {
		cA = -2147483646
		cB = cX
		goto az
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < iD {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = iD + 1
eH:
	iE = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < iE {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = iE + 1
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dw
	dx = 3
	dy = b + 140
	iF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iF {
		cA = dx
		cB = dy
		goto az
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iG
	if iG != 0 {
		cA = dx
		cB = dy
		goto az
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cA = dx
	cB = dy
az:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bv
	iH = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iH
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
	cC = *(*int32)(unsafe.Add(a, uint32(b)+176))
	bw = Fn12713(m, cC, cB, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bw
	Fn12696(m, iH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	iI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iI {
		goto bN
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iJ
	if iJ != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	iK = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < iK {
		goto bO
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = iL
	if iL != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	if bw != 0 {
		goto eG
	}
	oC = *(*int32)(unsafe.Add(a, uint32(b)+204))
	dz = oC
	goto bz
ei:
	o0 = m.Env.PyObject_GetAttr(m, c, i6)
	a = m.M
	L = o0
	goto ej
el:
	dH = ja + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dH
	if dH == 0 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	jc = dH
eK:
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jd
	if jd != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto ay
eJ:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	jb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jb {
		goto ay
	}
	jc = jb
	goto eK
em:
	je = 0
	jf = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if jf < je {
		j = je
		k = dG
		goto a
	}
	jg = jf
	goto en
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	jE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jE {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jE + 1
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	pt = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[324])))
	pu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(pu)+72))
	if jG == 0 {
		goto eM
	}
	pv = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, c, jF)
	a = m.M
	Z = pv
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Z
	jH = 0
	dP = 494
	if Z != 0 {
		goto eO
	}
	l = aZ
	y = dP
	n = e
	o = d
	p = i
	q = bA
	r = D
	s = jH
	t = g
	u = E
	v = h
	w = bB
	goto b
eo:
	pl = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[340])))
	pm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if jy == 0 {
		goto eP
	}
	pn = m.T0[jy].(func(*base.Module, int32, int32) int32)(m, c, jx)
	a = m.M
	Y = pn
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Y
	jz = 493
	if Y == 0 {
		j = by
		k = jz
		goto a
	}
	pp = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[339])))
	pq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(pq)+72))
	if jB == 0 {
		goto eR
	}
	pr = m.T0[jB].(func(*base.Module, int32, int32) int32)(m, Y, jA)
	a = m.M
	cE = pr
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cE
	if cE == 0 {
		j = by
		k = jz
		goto a
	}
	jC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jC {
		goto bQ
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jD
	if jD != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bQ:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dO
	aZ = cE
	bA = dO
	bB = dO
	goto bP
ep:
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jj
	o9 = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[340])))
	pa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(pa)+72))
	if jl == jj {
		goto eT
	}
	pb = m.T0[jl].(func(*base.Module, int32, int32) int32)(m, c, jk)
	a = m.M
	X = pb
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = X
	dJ = 0
	if X == dJ {
		dU = dJ
		goto ax
	}
	pd = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[339])))
	pe = *(*int32)(unsafe.Add(a, uint32(X)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(pe)+72))
	if jn == 0 {
		goto eV
	}
	pf = m.T0[jn].(func(*base.Module, int32, int32) int32)(m, X, jm)
	a = m.M
	N = pf
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = N
	if N == 0 {
		dU = dJ
		goto ax
	}
	jo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jo {
		goto bR
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jp
	if jp != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	jq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jq {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = jq + 1
eX:
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jr
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	bz = m.Env.PyObject_VectorcallMethod(m, pi, b+140, int32(-2147483647), jr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bz
	js = *(*int32)(unsafe.Add(a, uint32(N)))
	if js < 1073741824 {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
aA:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dL
	if bz == dL {
		dU = dL
		goto ax
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jw {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = jw + 1
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	dM = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[345])))
	dN = m.Env.PyObject_VectorcallMethod(m, pk, b+140, int32(-2147483646), dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dN
	Fn12696(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dM
	if dN != 0 {
		aZ = dN
		bA = bz
		bB = aq
		goto bP
	}
	l = dM
	y = 491
	n = e
	o = d
	p = i
	q = bz
	r = D
	s = 0
	t = g
	u = E
	v = h
	w = aq
	goto b
eT:
	pc = m.Env.PyObject_GetAttr(m, c, jk)
	a = m.M
	X = pc
	goto eU
eV:
	pg = m.Env.PyObject_GetAttr(m, X, jm)
	a = m.M
	N = pg
	goto eW
eY:
	dK = js + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dK
	if dK == 0 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ju = dK
e1:
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jv
	if jv != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto aA
e0:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	jt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jt {
		goto aA
	}
	ju = jt
	goto e1
eP:
	po = m.Env.PyObject_GetAttr(m, c, jx)
	a = m.M
	Y = po
	goto eQ
eR:
	ps = m.Env.PyObject_GetAttr(m, Y, jA)
	a = m.M
	cE = ps
	goto eS
eM:
	pw = m.Env.PyObject_GetAttr(m, c, jF)
	a = m.M
	Z = pw
	goto eN
eO:
	px = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[339])))
	py = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(py)+72))
	if jJ == 0 {
		goto e2
	}
	pz = m.T0[jJ].(func(*base.Module, int32, int32) int32)(m, Z, jI)
	a = m.M
	aJ = pz
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aJ
	if aJ != 0 {
		goto e4
	}
	l = aZ
	y = dP
	n = e
	o = d
	p = i
	q = bA
	r = D
	s = jH
	t = g
	u = E
	v = h
	w = bB
	goto b
e2:
	pA = m.Env.PyObject_GetAttr(m, Z, jI)
	a = m.M
	aJ = pA
	goto e3
e4:
	jK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jK {
		goto bS
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jL
	if jL != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	pB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pC = m.G43
	if pB != pC {
		cF = -2147483646
		cG = cX
		goto aB
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jM = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < jM {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = jM + 1
e5:
	jN = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < jN {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = jN + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dR
	dS = 3
	dT = b + 140
	jO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jO {
		cF = dS
		cG = dT
		goto aB
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jP
	if jP != 0 {
		cF = dS
		cG = dT
		goto aB
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cF = dS
	cG = dT
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aZ
	bC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bC
	cH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bD = Fn12713(m, cH, cG, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bD
	if bC == 0 {
		goto aC
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jQ {
		goto aC
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = jR
	if jR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	jS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jS {
		goto bT
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jT
	if jT != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	jU = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jU {
		goto bU
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jV
	if jV != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
bU:
	jW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jW
	if bD == 0 {
		l = aZ
		y = dP
		n = e
		o = d
		p = i
		q = bA
		r = D
		s = jW
		t = g
		u = E
		v = h
		w = bB
		goto b
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jX {
		goto bV
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jY
	if jY != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bV:
	jZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jZ
	j3 = aZ
	j4 = bA
	j5 = jZ
	j6 = bB
	goto bE
dp:
	O = m.Env.PyObject_GetIter(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = O
	cJ = 478
	if O != 0 {
		goto dN
	}
	d0 = cJ
	goto at
e7:
	dY = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dY
	km = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < km {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = km + 1
e8:
	dZ = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dZ
	kn = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < kn {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = kn + 1
	goto be
bd:
	if bE < 3 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	pJ = m.G1
	pK = m.G25
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	pM = m.Env.PyErr_Format(m, pL, pJ+123429, b+16)
	a = m.M
	goto bn
do:
	ki = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if ki == 2 {
		goto e7
	}
	bE = ki
	goto bd
e9:
	dX = 0
	kj = 478
	if bE < dX {
		j = dX
		k = kj
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bE
	kk = m.G1
	if bE != 0 {
		goto fa
	}
	kl = 30434
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kk + kl
	pN = m.G25
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = m.Env.PyErr_Format(m, pO, kk+59554, b+32)
	a = m.M
	j = dX
	k = kj
	goto a
fa:
	kl = 123923
	goto fb
dP:
	ky = 0
	pW = m.T0[d2].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	pX = Fn12812(m, pW)
	a = m.M
	if pX < ky {
		j = ky
		k = cJ
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kz {
		goto bW
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kA
	if kA != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	f = cK
	goto ds
dQ:
	kx = 123923
	goto dR
dJ:
	qX = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	ej = qX
	goto dK
bj:
	bN = 0
	bO = li
	bP = lj
	goto h
bX:
	if kK != 0 {
		goto ao
	}
	a0 = d
	goto dx
p:
	kG = 479
	aa = m.Env.PyObject_RichCompare(m, f, bF, int32(2))
	a = m.M
	if aa == 0 {
		li = kG
		lj = d
		goto bj
	}
	p5 = m.G31
	if aa == p5 {
		goto bY
	}
	p6 = m.G30
	if aa == p6 {
		goto bY
	}
	p7 = m.G5
	if aa != p7 {
		goto fc
	}
bY:
	p8 = m.G31
	d5 = base.B2i32(aa == p8)
fd:
	kH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kH {
		goto bZ
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kI
	if kI != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bZ:
	kJ = 0
	if d5 < kJ {
		bN = kJ
		bO = kG
		bP = d
		goto h
	}
	kK = d5
	goto bX
dt:
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p1 = m.G35
	if d4 == p1 {
		goto p
	}
	p2 = m.G36
	if d4 != p2 {
		goto fe
	}
	if f == bF {
		goto ao
	}
	goto p
fe:
	p3 = m.G17
	if d4 != p3 {
		goto p
	}
	if f == bF {
		goto ao
	}
	p4 = m.Env.PyUnicode_Equal(m, f, bF)
	a = m.M
	kK = base.B2i32(p4 != 0)
	goto bX
fc:
	p9 = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	d5 = p9
	goto fd
du:
	kN = m.Env.PyErr_Occurred(m)
	a = m.M
	if kN == 0 {
		goto b0
	}
	qc = m.G11
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	qe = m.Env.PyErr_GivenExceptionMatches(m, kN, qd)
	a = m.M
	if qe != 0 {
		goto ff
	}
	kO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kO
	bN = kO
	bO = 479
	bP = d
	goto h
b0:
	d7 = Fn12720(m, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d7
	if d7 != 0 {
		kP = d7
		goto dw
	}
	bN = 0
	bO = 479
	bP = d
	goto h
ff:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b0
u:
	ec = 0
	l = cL
	y = cM
	n = e
	o = a0
	p = i
	q = ec
	r = aK
	s = ec
	t = g
	u = f
	v = h
	w = ec
	goto b
b1:
	if kW != 0 {
		goto ap
	}
	a1 = a0
	goto dC
q:
	kS = 480
	ab = m.Env.PyObject_RichCompare(m, f, bH, int32(2))
	a = m.M
	if ab != 0 {
		goto fg
	}
	cL = 0
	cM = kS
	goto u
dy:
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qi = m.G35
	if d8 == qi {
		goto q
	}
	qj = m.G36
	if d8 != qj {
		goto fh
	}
	if f == bH {
		goto ap
	}
	goto q
fh:
	qk = m.G17
	if d8 != qk {
		goto q
	}
	if f == bH {
		goto ap
	}
	ql = m.Env.PyUnicode_Equal(m, f, bH)
	a = m.M
	kW = base.B2i32(ql != 0)
	goto b1
fg:
	qm = m.G31
	if ab == qm {
		goto b2
	}
	qn = m.G30
	if ab == qn {
		goto b2
	}
	qo = m.G5
	if ab != qo {
		goto fi
	}
b2:
	qp = m.G31
	d9 = base.B2i32(ab == qp)
fj:
	kT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < kT {
		goto b3
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = kU
	if kU != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b3:
	kV = 0
	if d9 < kV {
		cL = kV
		cM = kS
		goto u
	}
	kW = d9
	goto b1
fi:
	qq = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	d9 = qq
	goto fj
dz:
	kZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kZ == 0 {
		goto b4
	}
	qt = m.G11
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	qv = m.Env.PyErr_GivenExceptionMatches(m, kZ, qu)
	a = m.M
	if qv != 0 {
		goto fk
	}
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k0
	cL = k0
	cM = 480
	goto u
b4:
	eb = Fn12720(m, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eb
	if eb != 0 {
		k1 = eb
		goto dB
	}
	cL = 0
	cM = 480
	goto u
fk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b4
v:
	eh = 0
	l = cN
	y = cO
	n = e
	o = a1
	p = i
	q = eh
	r = aK
	s = eh
	t = g
	u = f
	v = h
	w = eh
	goto b
b5:
	if k8 != 0 {
		goto aq
	}
	aL = a1
	goto dH
r:
	k4 = 481
	ac = m.Env.PyObject_RichCompare(m, f, bJ, int32(2))
	a = m.M
	if ac != 0 {
		goto fl
	}
	cN = 0
	cO = k4
	goto v
dD:
	ed = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qz = m.G35
	if ed == qz {
		goto r
	}
	qA = m.G36
	if ed != qA {
		goto fm
	}
	if f == bJ {
		goto aq
	}
	goto r
fm:
	qB = m.G17
	if ed != qB {
		goto r
	}
	if f == bJ {
		goto aq
	}
	qC = m.Env.PyUnicode_Equal(m, f, bJ)
	a = m.M
	k8 = base.B2i32(qC != 0)
	goto b5
fl:
	qD = m.G31
	if ac == qD {
		goto b6
	}
	qE = m.G30
	if ac == qE {
		goto b6
	}
	qF = m.G5
	if ac != qF {
		goto fn
	}
b6:
	qG = m.G31
	ee = base.B2i32(ac == qG)
fo:
	k5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < k5 {
		goto b7
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = k6
	if k6 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
b7:
	k7 = 0
	if ee < k7 {
		cN = k7
		cO = k4
		goto v
	}
	k8 = ee
	goto b5
fn:
	qH = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	ee = qH
	goto fo
dE:
	lb = m.Env.PyErr_Occurred(m)
	a = m.M
	if lb == 0 {
		goto b8
	}
	qK = m.G11
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	qM = m.Env.PyErr_GivenExceptionMatches(m, lb, qL)
	a = m.M
	if qM != 0 {
		goto fp
	}
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = lc
	cN = lc
	cO = 481
	goto v
b8:
	eg = Fn12720(m, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eg
	if eg != 0 {
		ld = eg
		goto dG
	}
	cN = 0
	cO = 481
	goto v
fp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b8
dI:
	ei = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qP = m.G35
	if ei == qP {
		goto as
	}
	qQ = m.G36
	if ei != qQ {
		goto fq
	}
	if f != bL {
		goto as
	}
	a2 = f
	goto ar
fq:
	qR = m.G17
	if ei != qR {
		goto as
	}
	if f == bL {
		a2 = f
		goto ar
	}
	qS = m.Env.PyUnicode_Equal(m, f, bL)
	a = m.M
	ln = base.B2i32(qS != 0)
	goto dL
dM:
	lo = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < lo {
		goto b9
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = lp
	if lp != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	q0 = m.G5
	lq = *(*int32)(unsafe.Add(a, uint32(q0)))
	if 1073741823 < lq {
		goto fr
	}
	q1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(q1))) = lq + 1
fr:
	em = *(*int32)(unsafe.Add(a, uint32(b)+196))
	lr = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < lr {
		goto ca
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = ls
	if ls != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
ca:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ae
	lt = m.G5
	if c != 0 {
		bR = ae
		bS = e
		bT = lt
		bU = aL
		bV = i
		bW = ae
		bX = aK
		bY = ae
		bZ = g
		b0 = a2
		b1 = h
		b2 = ae
		goto aI
	}
	ar = ae
	as = e
	b3 = lt
	at = aL
	au = i
	av = ae
	aw = aK
	ax = ae
	ay = g
	az = a2
	aA = h
	aB = ae
	goto k
}
