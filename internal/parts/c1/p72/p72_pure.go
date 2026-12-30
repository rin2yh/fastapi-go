//go:build !arm64 && !amd64

package p72

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p71"
	"unsafe"
)

func Fn320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, cs, b, ar, V, W, as, X, at, Y, au, Z, ct, cu, av, cv int32
	var aw, cw, ax, E, cx, aa, cy, F, ay, ab, ac, az, ad, aA, cz, aB int32
	var cA, aC, y, cB, aD, aE, cC, cD, cE, z, n, aF, ae, aG, cF, af int32
	var cG, A, aH, aI, cH, cI, cJ, aJ, o, cK, cL, ag, ah, aK, aL, aM int32
	var aN, u, j, aO, aP, ai, cM, cN, v, aQ, c, aR, aS, aT, aU, aV int32
	var aW, aX, aY, cO, aZ, cP, a0, cQ, cR, h, a1, cS, cT, G, a2, aj int32
	var a3, a4, a5, a6, a7, cU, cV, H, a8, a9, p, ba, q, ak, cW, bb int32
	var bc, al, bd, B, be, am, bf, bg, bh, bi, bj, bk, bl, bm, r, s int32
	var an, e, bn, bo, cX, bp, g, bq, i, br, bs, bt, bu, C, bv, bw int32
	var bx, by, d, f, t, bz, bA, bB, bC, cY, cZ, I, bD, bE, bF, bG int32
	var bH, J, bI, bJ, bK, bL, bM, bN, c0, c1, K, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, L, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, ao, ap, aq, k, l, cb, x, w, cc, cd, N, ce, cf int32
	var O, cg, ch, P, ci, cj, ck, Q, c2, c3, c4, R, cl, cm, S, cn int32
	var co, T, cp, cq, cr, D int32
	var c5, c6 int64
	_, _, _, _ = cB, cE, c1, c4
	U = 0
	cs = m.G0
	b = cs - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ar = m.G1
	c5 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c6
	if l3 == U {
		goto C
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto h
	}
	if V == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 54232
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24961
	cB = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Z
	}
	aD = y + 7248
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	if l2 < 2 {
		goto ab
	}
	aE = 3
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, y+94797, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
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
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cp {
		goto j
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cq
	if cq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	cr = m.G1
	Fn262(m, cr+54112, 95, cr+2556)
	a = m.M
	D = 0
e:
	m.G0 = b + 96
	return D
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cl {
		goto d
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cm
	if cm != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 54232
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 24961
	c2 = m.G10
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, Q+94797, b+32)
	a = m.M
	goto h
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aF + 1
ad:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aG = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[2])))
	af = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[3])))
	cG = *(*int32)(unsafe.Add(a, uint32(af)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cF, af, cG)
	a = m.M
	if A == 0 {
		goto ae
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		o = A
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aH + 1
	o = A
H:
	cK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cL = m.G21
	if cK == cL {
		goto af
	}
	u = o
	j = 0
	aO = b + 80 | 4
	aP = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	ai = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cN
	v = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[6])))
	if v == 0 {
		goto ah
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ + 1
ai:
	c = m.Env.PyObject_Vectorcall(m, u, aO, aP, v)
	a = m.M
	if j == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto I
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto J
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	if c == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto K
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	cO = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[7])))
	cP = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if a0 == 0 {
		goto aj
	}
	cQ = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, ae, aZ)
	a = m.M
	h = cQ
ak:
	if h == 0 {
		goto L
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a1 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	G = m.Env.PyObject_VectorcallMethod(m, cT, b+80, int32(-2147483645), int32(0))
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto l
	}
	aj = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		a4 = aj
		goto am
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3
am:
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if G == 0 {
		goto L
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + 1
an:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	H = m.Env.PyObject_VectorcallMethod(m, cV, b+80, int32(-2147483647), a7)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto M
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if H != 0 {
		goto ao
	}
	k = c
	l = 107
a:
	cb = m.G1
	Fn262(m, cb+54112, l, cb+2556)
	a = m.M
	x = k
	w = 0
m:
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cc {
		goto N
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cd
	if cd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ce {
		goto n
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cf
	if cf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cg {
		goto o
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ch
	if ch != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		D = w
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ci {
		D = w
		goto e
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cj
	if cj != 0 {
		D = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	D = w
	goto e
C:
	switch l2 + -2 {
	case 0:
		ab = U
		goto O
	case 1:
		goto ap
	default:
		goto Y
	}
D:
	Z = 0
	ct = m.G1
	cu = Fn309(m, l3, l1+l2<<2, b+80, Z, b+64, l2, V, ct+54232, Z)
	a = m.M
	if cu < Z {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av != 0 {
		E = av
		goto aq
	}
	cv = m.G11
	aw = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aw {
		goto ar
	}
	cw = m.G11
	*(*int32)(unsafe.Add(a, uint32(cw))) = aw + 1
ar:
	ax = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	E = ax
aq:
	if 1 < uint32(l2) {
		z = E
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cx == 0 {
		ck = l2
		goto G
	}
	aa = l2 + 1
	if aa == 2 {
		z = E
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b+64+aa<<2)))
	if cy == 0 {
		ck = aa
		goto G
	}
	z = E
	goto b
E:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	goto D
F:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	goto E
X:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	goto F
O:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < az {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = az + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	if ab != 0 {
		z = ab
		goto b
	}
	cz = m.G11
	aB = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aB {
		goto ax
	}
	cA = m.G11
	*(*int32)(unsafe.Add(a, uint32(cA))) = aB + 1
ax:
	aC = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	z = aC
	goto b
ap:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ay {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ay + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	ab = F
	goto O
Z:
	aD = y + 7675
	goto aa
ab:
	aE = 2
	goto ac
f:
	k = n
	l = 103
	goto a
ae:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto az
	}
	cH = m.G15
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, aI, cI)
	a = m.M
	if cJ == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	aJ = Fn268(m, af)
	a = m.M
	if aJ == 0 {
		goto f
	}
	o = aJ
	goto H
af:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aK {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK + 1
aA:
	aL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aL {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aL + 1
aB:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto P
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	u = ag
	j = ah
	aO = b + 80
	aP = 2
	goto ag
p:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	k = ap
	l = aq
	goto a
Q:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = bn
	if e != 0 {
		goto aC
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)+92))
	cX = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	d = bp
	f = bn
	t = cX
c:
	if t == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
aD:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	I = m.Env.PyObject_VectorcallMethod(m, cZ, b+80, int32(-2147483647), bC)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto R
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if I == 0 {
		goto aE
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		goto S
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bG
	if bG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	bH = *(*int32)(unsafe.Add(a, uint32(p)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = an
	if J == 0 {
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bI {
		goto r
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ
	if bJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	if s == 0 {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		goto s
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	if bL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if r == 0 {
		goto t
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bM {
		goto t
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if e == 0 {
		goto T
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if c0 == d {
		goto T
	}
	c1 = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
T:
	K = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
	if K == 0 {
		goto u
	}
	bO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bO {
		goto u
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bP
	if bP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	if f == 0 {
		goto v
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	bS = 105
	if d == 0 {
		k = c
		l = bS
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		k = c
		l = bS
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	bV = 105
	if bU == 0 {
		ao = d
		ap = c
		aq = bV
		goto p
	}
	k = c
	l = bV
	goto a
g:
	bm = 0
	r = bm
	s = bm
	an = ak
	goto Q
ah:
	if j == 0 {
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto w
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bj {
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bk
	bl = 103
	if bk != 0 {
		k = n
		l = bl
		goto a
	}
	ao = u
	ap = n
	aq = bl
	goto p
aj:
	cR = m.Env.PyObject_GetAttr(m, ae, aZ)
	a = m.M
	h = cR
	goto ak
ao:
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bf {
		x = c
		w = G
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bg
	if bg != 0 {
		x = c
		w = G
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	x = c
	w = G
	goto m
L:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(p)+92))
	q = *(*int32)(unsafe.Add(a, uint32(ba)))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(ba))) = ak
	if q == ak {
		goto aF
	}
	cW = m.G5
	if q != cW {
		goto aG
	}
aF:
	if q == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bc
	if bc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto g
aG:
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bd {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bd + 1
aH:
	B = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if B != 0 {
		goto aI
	}
	am = 0
U:
	r = am
	s = al
	an = q
	goto Q
aI:
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		am = B
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = be + 1
	am = B
	goto U
aC:
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bq + 1
aJ:
	i = m.Env.PyException_GetTraceback(m, e)
	a = m.M
	if i == 0 {
		goto V
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = br + 1
V:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bs + 1
aK:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bt + 1
aL:
	bu = *(*int32)(unsafe.Add(a, uint32(p)+92))
	C = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = e
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto W
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	if i == 0 {
		d = 0
		f = g
		t = C
		goto c
	}
aM:
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		d = i
		f = g
		t = C
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		d = i
		f = g
		t = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = i
	f = g
	t = C
	goto c
W:
	if i != 0 {
		goto aM
	}
	d = 0
	f = g
	t = C
	goto c
aE:
	bW = *(*int32)(unsafe.Add(a, uint32(p)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = an
	if L == 0 {
		goto x
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		goto x
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	if s == 0 {
		goto y
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bZ {
		goto y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if r == 0 {
		goto z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto A
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	if b4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if e == 0 {
		goto B
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto B
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	b7 = 107
	if d == 0 {
		k = c
		l = b7
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		k = c
		l = b7
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	ca = 107
	if b9 != 0 {
		k = c
		l = ca
		goto a
	}
	ao = d
	ap = c
	aq = ca
	goto p
}
func Fn2086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, cG, b, cH, ag, ah, aC, cI, cJ, s, Z, cK, cL, cM, aa, aD int32
	var c, aE, aF, cN, ai, cO, H, aG, ab, cP, cQ, cR, aH, aI, aJ, cS int32
	var cT, cU, aK, n, cV, cW, aj, ak, aL, aM, aN, aO, B, I, aP, aQ int32
	var aR, j, aS, aT, aU, aV, aW, cX, al, cY, J, aX, aY, cZ, c0, c1 int32
	var aZ, t, a0, am, a1, a2, a3, a4, c2, an, c3, K, a5, a6, c4, c5 int32
	var c6, a7, u, a8, a9, ba, bb, bc, bd, be, bf, bg, c7, ao, c8, L int32
	var bh, bi, c9, da, db, bj, o, dc, dd, ap, aq, bk, bl, bm, bn, bo int32
	var N, C, bp, bq, e, br, bs, bt, bu, bv, de, df, dg, bw, bx, ac int32
	var by, dh, bz, bA, v, di, dj, bB, bC, bD, bE, w, bF, dk, O, dl int32
	var dm, dn, do, dp, x, bG, bH, bI, bJ, bK, ar, bL, bM, bN, bO, bP int32
	var bQ, P, bR, bS, bT, bU, bV, dq, dr, ds, dt, du, bW, d, f, bX int32
	var dv, as, dw, Q, bY, bZ, dx, dy, dz, b0, l, b1, dA, at, dB, R int32
	var b2, b3, dC, dD, dE, b4, D, dF, dG, S, T, b5, b6, au, av, b7 int32
	var b8, p, y, ad, ae, b9, k, ca, cb, cc, cd, ce, cf, cg, dH, dI int32
	var dJ, dK, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, E int32
	var F, z, G, cu, cv, U, V, W, X, cw, cx, aw, ax, ay, az, g int32
	var h, i, cy, A, q, r, cz, cA, cB, cC, af, cD, cE, cF, Y int32
	var dL, aA int64
	_, _, _, _ = cM, cR, di, du
	aB = 0
	cG = m.G0
	b = cG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	cH = m.G1
	dL = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dL
	if l3 == aB {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto b
	}
	if ag == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab + 55162
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab + 95378
	cP = m.G10
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, ab+94797, b+16)
	a = m.M
b:
	cF = m.G1
	Fn1806(m, cF+55135, 208, cF+2056)
	a = m.M
	Y = 0
e:
	m.G0 = b + 96
	return Y
c:
	if q == 0 {
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cz {
		goto g
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cA
	if cA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	cB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cB {
		goto v
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cC
	if cC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		Y = r
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cD {
		Y = r
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cE
	if cE != 0 {
		Y = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	Y = r
	goto e
a:
	cy = m.G1
	Fn1806(m, cy+55135, i, cy+2056)
	a = m.M
	A = g
	q = h
	r = 0
	goto c
h:
	g = c
	h = 0
	i = 209
	goto a
i:
	cV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cW = m.G21
	if cV == cW {
		goto Y
	}
	B = 0
	I = n
	aP = b + 84
	aQ = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	aR = 0
	j = Fn1802(m, I, aP, aQ, aR)
	a = m.M
	if B == aR {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	aU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	if j == 0 {
		goto h
	}
	aW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[11])))
	al = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[13])))
	cY = *(*int32)(unsafe.Add(a, uint32(al)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cX, al, cY)
	a = m.M
	if J == 0 {
		goto aa
	}
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aX {
		t = J
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aX + 1
	t = J
x:
	a0 = 0
	am = 209
	a1 = Fn2087(m, j, t)
	a = m.M
	if a1 < a0 {
		E = a0
		F = t
		z = j
		G = am
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	if a1 != 0 {
		goto ab
	}
	a4 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[11])))
	an = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[14])))
	c3 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, c2, an, c3)
	a = m.M
	if K == 0 {
		goto ac
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a5 {
		u = K
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a5 + 1
	u = K
z:
	a8 = 0
	a9 = Fn2087(m, j, u)
	a = m.M
	if a9 < a8 {
		E = a8
		F = u
		z = j
		G = am
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto A
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if a9 != 0 {
		goto f
	}
	d = c
	f = 0
k:
	bX = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[11])))
	as = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[15])))
	dw = *(*int32)(unsafe.Add(a, uint32(as)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dv, as, dw)
	a = m.M
	if Q == 0 {
		goto ad
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		l = Q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY + 1
	l = Q
C:
	b1 = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[11])))
	at = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[16])))
	dB = *(*int32)(unsafe.Add(a, uint32(at)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dA, at, dB)
	a = m.M
	if R == 0 {
		goto ae
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		D = R
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b2 + 1
	D = R
D:
	dF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dG = m.G21
	if dF == dG {
		goto af
	}
	p = 0
	y = l
	ad = b + 84
	ae = -2147483646
l:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	b9 = 0
	k = Fn1802(m, y, ad, ae, b9)
	a = m.M
	if p == b9 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ca {
		goto m
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cb
	if cb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cc {
		goto E
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cd
	if cd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		goto F
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	if cf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	cg = 213
	if k == 0 {
		g = d
		h = f
		i = cg
		goto a
	}
	dH = m.G12
	if k == dH {
		goto G
	}
	dI = m.G11
	if k == dI {
		goto G
	}
	dJ = m.G5
	if k != dJ {
		goto ag
	}
G:
	dK = m.G12
	ci = base.B2i32(k == dK)
ah:
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cj {
		goto H
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ck
	if ck != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if ci == 0 {
		goto ai
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if cl <= 1073741823 {
		goto aj
	}
	A = d
	q = f
	r = d
	goto c
ak:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto al
	}
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aJ, cT)
	a = m.M
	if cU == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aK = Fn1813(m, ai)
	a = m.M
	if aK == 0 {
		goto h
	}
	n = aK
	goto i
am:
	if s == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
n:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
an:
	aF = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[11])))
	ai = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[12])))
	cO = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cN, ai, cO)
	a = m.M
	if H == 0 {
		goto ak
	}
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aG {
		n = H
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aG + 1
	n = H
	goto i
t:
	if l2 != 1 {
		goto X
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aD {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	c = aa
	goto n
u:
	cI = m.G1
	cJ = Fn2072(m, l3, l1+l2<<2, b+80, b+76, l2, ag, cI+55162)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cJ < 0 {
		goto am
	}
	if l2 != 0 {
		c = s
		goto n
	}
	if s != 0 {
		c = s
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z + 55162
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z + 95378
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, Z+94797, b+48)
	a = m.M
	goto b
W:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	goto u
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aL + 1
aq:
	aM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aM {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aM + 1
ar:
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto I
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	B = ak
	I = aj
	aP = b + 80
	aQ = 2
	goto Z
o:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	g = aw
	h = ax
	i = az
	goto a
p:
	cw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cw {
		g = U
		h = V
		i = X
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cx
	if cx != 0 {
		g = U
		h = V
		i = X
		goto a
	}
	aw = U
	ax = V
	ay = W
	az = X
	goto o
d:
	cu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cu {
		goto J
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cv
	if cv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	if F == 0 {
		g = c
		h = E
		i = G
		goto a
	}
	U = c
	V = E
	W = F
	X = G
	goto p
K:
	ct = 0
	E = ct
	F = ct
	z = j
	G = 209
	goto d
aa:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto as
	}
	cZ = m.G15
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, aY, c0)
	a = m.M
	if c1 == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aZ = Fn1813(m, al)
	a = m.M
	if aZ == 0 {
		goto K
	}
	t = aZ
	goto x
L:
	cs = 0
	E = cs
	F = cs
	z = j
	G = am
	goto d
f:
	bg = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[11])))
	ao = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[17])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, c7, ao, c8)
	a = m.M
	if L == 0 {
		goto at
	}
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bh {
		o = L
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bh + 1
	o = L
M:
	dc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dd = m.G21
	if dc == dd {
		goto au
	}
	bo = b + 84
	N = o
	C = 0
	bp = -2147483647
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	bq = 0
	e = Fn1802(m, N, bo, bp, bq)
	a = m.M
	if C == bq {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < br {
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		goto N
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	if bu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	if e == 0 {
		goto r
	}
	bv = 211
	de = m.Env.PyObject_Size(m, e)
	a = m.M
	switch de + 1 {
	case 0:
		g = c
		h = e
		i = bv
		goto a
	default:
		d = c
		f = e
		goto k
	case 3:
		goto aw
	}
ab:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto f
ac:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto ax
	}
	c4 = m.G15
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, a6, c5)
	a = m.M
	if c6 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	a7 = Fn1813(m, an)
	a = m.M
	if a7 == 0 {
		goto L
	}
	u = a7
	goto z
r:
	g = c
	h = 0
	i = 210
	goto a
at:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto ay
	}
	c9 = m.G15
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, bi, da)
	a = m.M
	if db == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bj = Fn1813(m, ao)
	a = m.M
	if bj == 0 {
		goto r
	}
	o = bj
	goto M
au:
	ap = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bk {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bk + 1
az:
	bl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bl {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bl + 1
aA:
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
	bo = b + 80
	N = ap
	C = aq
	bp = 2
	goto av
aw:
	df = m.G5
	dg = *(*int32)(unsafe.Add(a, uint32(df)+4))
	bw = m.Env.PySequence_Contains(m, e, dg)
	a = m.M
	if bw < 0 {
		g = c
		h = e
		i = bv
		goto a
	}
	if bw != 1 {
		d = c
		f = e
		goto k
	}
	bx = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[18])))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[19])))
	if by < 1 {
		goto P
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if dh != 28 {
		goto P
	}
	bz = m.G1
	bA = by + -1
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[19]))) = bA
	v = *(*int32)(unsafe.Add(a, uint32(bz+826084+bA<<2)+3536))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 0
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(v))) = aA
	di = m.Env.PyObject_Init(m, v, ac)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	w = v
aB:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = e
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bF + 1
aC:
	dk = m.G2
	O = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[20])))
	dm = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[21])))
	dn = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[22])))
	do = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[23])))
	dp = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[24])))
	x = Fn2089(m, dl, dk+922, dm, w, dn, do, dp)
	a = m.M
	if x == 0 {
		P = w
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	bI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+112))
	if bJ == 0 {
		goto aD
	}
	bK = m.T0[bJ].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if bK != 0 {
		bM = bK
		goto aE
	}
	ar = 0
	bL = Fn2090(m, ar)
	a = m.M
	if bL == ar {
		bW = ar
		goto R
	}
	bM = bL
aE:
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bN {
		goto S
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bO
	if bO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto T
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	d = bM
	f = e
	goto k
R:
	E = e
	F = bW
	z = x
	G = 212
	goto d
aD:
	dq = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dq
	dr = m.G1
	ds = m.G10
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, dr+32630, b)
	a = m.M
	bW = 0
	goto R
s:
	bR = 212
	bS = m.G1
	Fn1806(m, bS+31091, bR, bS+2056)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bT {
		g = c
		h = e
		i = bR
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bU
	bV = 212
	if bU == 0 {
		aw = c
		ax = e
		ay = P
		az = bV
		goto o
	}
	g = c
	h = e
	i = bV
	goto a
P:
	dj = *(*int32)(unsafe.Add(a, uint32(ac)+152))
	bB = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, ac, 0)
	a = m.M
	if bB != 0 {
		w = bB
		goto aB
	}
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		P = bC
		goto s
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	P = bE
	goto s
ad:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto U
	}
	dx = m.G15
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bZ, dy)
	a = m.M
	if dz != 0 {
		goto aF
	}
	g = d
	h = f
	i = 213
	goto a
U:
	b0 = Fn1813(m, as)
	a = m.M
	if b0 != 0 {
		l = b0
		goto C
	}
	g = d
	h = f
	i = 213
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
ae:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto V
	}
	dC = m.G15
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, b3, dD)
	a = m.M
	if dE != 0 {
		goto aG
	}
	U = d
	V = f
	W = l
	X = 213
	goto p
V:
	b4 = Fn1813(m, at)
	a = m.M
	if b4 != 0 {
		D = b4
		goto D
	}
	U = d
	V = f
	W = l
	X = 213
	goto p
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
af:
	S = *(*int32)(unsafe.Add(a, uint32(l)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b5 + 1
aH:
	b6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b6 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b6 + 1
aI:
	au = 3
	av = b + 80
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b7 {
		p = T
		y = S
		ad = av
		ae = au
		goto l
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b8
	if b8 != 0 {
		p = T
		y = S
		ad = av
		ae = au
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = T
	y = S
	ad = av
	ae = au
	goto l
aJ:
	cp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cp {
		g = d
		h = f
		i = cg
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cq
	cr = 213
	if cq != 0 {
		g = d
		h = f
		i = cr
		goto a
	}
	aw = d
	ax = f
	ay = k
	az = cr
	goto o
ag:
	ch = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if ch < 0 {
		goto aJ
	}
	ci = ch
	goto ah
ai:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		A = d
		q = f
		r = cm
		goto c
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	A = d
	q = f
	r = co
	goto c
aj:
	*(*int32)(unsafe.Add(a, uint32(d))) = cl + 1
	A = d
	q = f
	r = d
	goto c
}
func Fn2656(m *base.Module, l0 int32) int32 {
	a := m.M
	var bV, i, bW, ay, bX, bY, bZ, az, aA, D, E, aB, aC, aD, aE, aF int32
	var aG, S, b0, b1, b2, b3, T, aH, U, aI, b4, aJ, V, b5, W, b6 int32
	var aK, X, aL, aM, Y, aN, aO, Z, F, aa, ab, aP, b7, aQ, aR, G int32
	var b8, H, b9, aS, e, f, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, ac, c7, c8, c9, da, ad, db, dc, aT, dd, de, aU, g, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var aV, dx, dy, dz, aW, aX, aY, ae, dA, dB, dC, dD, af, dE, dF, dG int32
	var dH, v, aZ, dI, dJ, dK, a0, a1, k, a2, a3, a4, a5, p, c, b int32
	var dL, dM, dN, dO, dP, y, z, dQ, I, a6, dR, J, ag, A, ah, ai int32
	var aj, dS, dT, dU, dV, dW, a7, a8, ak, a9, dX, K, ba, l, al, q int32
	var bb, j, bc, bd, am, be, bf, bg, bh, bi, bj, dY, dZ, bk, bl, bm int32
	var w, d, x, L, bn, bo, bp, bq, br, bs, d0, r, N, bt, bu, d1 int32
	var n, bv, d2, O, an, B, ao, ap, aq, d3, bw, bx, C, ar, d4, as int32
	var by, bz, bA, s, d5, d6, bB, at, au, d7, o, P, av, Q, bC, bD int32
	var aw, t, bE, bF, bG, bH, bI, d8, d9, bJ, ea, bK, bL, h, eb, ec int32
	var bM, u, ed, bN, bO, bP, bQ, bR, ee, R, ef, bS, bT, eg, eh, bU int32
	var ax int32
	var ei, ej, ek, el, em int64
	_, _, _ = b4, dZ, ed
	bV = m.G0
	i = bV - 240
	m.G0 = i
	bW = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[25])))
	if ay == 0 {
		goto w
	}
	if ay != l0 {
		goto x
	}
	ax = 0
n:
	m.G0 = i + 240
	return ax
w:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < az {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = az + 1
y:
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[25]))) = l0
	D = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[26]))) = D
	E = 0
	if D == E {
		p = E
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aB + 1
z:
	aC = m.G1
	aD = m.Env.PyImport_AddModuleRef(m, aC+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[27]))) = aD
	if aD == 0 {
		p = E
		goto f
	}
	aE = m.G1
	aF = m.Env.PyImport_AddModuleRef(m, aE+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[28]))) = aF
	if aF == 0 {
		p = E
		goto f
	}
	aG = 0
	S = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[25])))
	b1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[27])))
	b2 = m.Env.PyObject_SetAttrString(m, b0, S+76223, b1)
	a = m.M
	if b2 < aG {
		p = aG
		goto f
	}
	b3 = m.G7
	T = *(*int32)(unsafe.Add(a, uint32(b3)))
	if T&-65536 == 51314688 {
		goto A
	}
	aH = 16
	*(*int32)(unsafe.Add(a, uint32(i+aH))) = int32(uint32(T) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+20))) = int32(uint32(T)>>(uint(aH)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i))) = 64424509443
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U + 14489
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U + 49329
	aI = i + 32
	b4 = m.Env.PyOS_snprintf(m, aI, int32(200), U+66380, i)
	a = m.M
	aJ = 1
	V = 0
	b5 = m.Env.PyErr_WarnEx(m, V, aI, aJ)
	a = m.M
	if b5 < V {
		c = V
		b = aJ
		goto a
	}
A:
	W = 0
	b6 = m.G1
	aK = m.Env.PyTuple_New(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[29]))) = aK
	if aK == W {
		p = W
		goto f
	}
	X = 0
	aL = m.G1
	aM = m.Env.PyBytes_FromStringAndSize(m, aL+95378, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[30]))) = aM
	if aM == X {
		p = X
		goto f
	}
	Y = 0
	aN = m.G1
	aO = m.Env.PyUnicode_FromStringAndSize(m, aN+95378, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[31]))) = aO
	if aO == Y {
		c = Y
		b = 1
		goto a
	}
	Z = 0
	F = Z
	aa = Z
	ab = Z
B:
	aP = m.G1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aP+162592+F))))
	aQ = b7 & 31
	aR = 0
	G = m.Env.PyUnicode_DecodeUTF8(m, aP+162672+aa, aQ, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = G
	if G == aR {
		H = G
		goto o
	}
	if uint32(ab) < 3 {
		H = G
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, i+32)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	H = b8
o:
	if H == 0 {
		goto C
	}
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b9+834532+F+24))) = H
	aS = ab + 1
	if aS != 19 {
		F = F + 4
		aa = aa + aQ
		ab = aS
		goto B
	}
	e = 1
	f = 0
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[32])))
	cc = m.Env.PyObject_Hash(m, cb)
	a = m.M
	if cc == -1 {
		c = f
		b = e
		goto a
	}
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[33])))
	cf = m.Env.PyObject_Hash(m, ce)
	a = m.M
	if cf == -1 {
		c = f
		b = e
		goto a
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[34])))
	ci = m.Env.PyObject_Hash(m, ch)
	a = m.M
	if ci == -1 {
		c = f
		b = e
		goto a
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[35])))
	cl = m.Env.PyObject_Hash(m, ck)
	a = m.M
	if cl == -1 {
		c = f
		b = e
		goto a
	}
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[36])))
	co = m.Env.PyObject_Hash(m, cn)
	a = m.M
	if co == -1 {
		c = f
		b = e
		goto a
	}
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[37])))
	cr = m.Env.PyObject_Hash(m, cq)
	a = m.M
	if cr == -1 {
		c = f
		b = e
		goto a
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[38])))
	cu = m.Env.PyObject_Hash(m, ct)
	a = m.M
	if cu == -1 {
		c = f
		b = e
		goto a
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[39])))
	cx = m.Env.PyObject_Hash(m, cw)
	a = m.M
	if cx == -1 {
		c = f
		b = e
		goto a
	}
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[40])))
	cA = m.Env.PyObject_Hash(m, cz)
	a = m.M
	if cA == -1 {
		c = f
		b = e
		goto a
	}
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[41])))
	cD = m.Env.PyObject_Hash(m, cC)
	a = m.M
	if cD == -1 {
		c = f
		b = e
		goto a
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[42])))
	cG = m.Env.PyObject_Hash(m, cF)
	a = m.M
	if cG == -1 {
		c = f
		b = e
		goto a
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[43])))
	cJ = m.Env.PyObject_Hash(m, cI)
	a = m.M
	if cJ == -1 {
		c = f
		b = e
		goto a
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[44])))
	cM = m.Env.PyObject_Hash(m, cL)
	a = m.M
	if cM == -1 {
		c = f
		b = e
		goto a
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[45])))
	cP = m.Env.PyObject_Hash(m, cO)
	a = m.M
	if cP == -1 {
		c = f
		b = e
		goto a
	}
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[46])))
	cS = m.Env.PyObject_Hash(m, cR)
	a = m.M
	if cS == -1 {
		c = f
		b = e
		goto a
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[47])))
	cV = m.Env.PyObject_Hash(m, cU)
	a = m.M
	if cV == -1 {
		c = f
		b = e
		goto a
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[48])))
	cY = m.Env.PyObject_Hash(m, cX)
	a = m.M
	if cY == -1 {
		c = f
		b = e
		goto a
	}
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[49])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = f
		b = e
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[50])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = f
		b = e
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[51])))
	if c6 == 0 {
		goto D
	}
	ac = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[25])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[46])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[44])))
	da = m.Env.PyObject_SetAttr(m, c7, c8, c9)
	a = m.M
	if da < 0 {
		goto g
	}
D:
	ad = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ad == 0 {
		goto g
	}
	db = m.G1
	dc = m.Env.PyDict_GetItemString(m, ad, db+14489)
	a = m.M
	if dc != 0 {
		goto E
	}
	aT = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[25])))
	de = m.Env.PyDict_SetItemString(m, ad, aT+14489, dd)
	a = m.M
	if de < 0 {
		goto g
	}
E:
	aU = 0
	g = m.Env.PySet_New(m, aU)
	a = m.M
	if g == aU {
		goto g
	}
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[36])))
	dh = m.Env.PySet_Add(m, g, dg)
	a = m.M
	if dh < 0 {
		k = g
		goto c
	}
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[37])))
	dk = m.Env.PySet_Add(m, g, dj)
	a = m.M
	if dk < 0 {
		k = g
		goto c
	}
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[40])))
	dn = m.Env.PySet_Add(m, g, dm)
	a = m.M
	if dn < 0 {
		k = g
		goto c
	}
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[41])))
	dq = m.Env.PySet_Add(m, g, dp)
	a = m.M
	if dq < 0 {
		k = g
		goto c
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[35])))
	dt = m.Env.PySet_Add(m, g, ds)
	a = m.M
	if dt < 0 {
		k = g
		goto c
	}
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[39])))
	dw = m.Env.PySet_Add(m, g, dv)
	a = m.M
	if dw < 0 {
		k = g
		goto c
	}
	aV = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[26])))
	dy = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[38])))
	dz = m.Env.PyDict_SetItem(m, dx, dy, g)
	a = m.M
	if dz < 0 {
		k = g
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto p
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	aY = 1
	ae = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[26])))
	dB = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[42])))
	dC = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[32])))
	dD = m.Env.PyDict_SetItem(m, dA, dB, dC)
	a = m.M
	if 0 <= dD {
		goto F
	}
	c = aY
	b = 2
a:
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[25])))
	if dM == 0 {
		goto G
	}
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[26])))
	if c^1|base.B2i32(dO == 0) != 0 {
		goto d
	}
	dP = m.G1
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[52])))
	if z == 0 {
		goto h
	}
	dQ = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[53])))
	if I < 1 {
		goto q
	}
	a6 = I + -1
	dR = *(*int32)(unsafe.Add(a, uint32(z+a6<<3)+4))
	if dR < b {
		goto h
	}
	if I == 1 {
		goto q
	}
	J = 0
	ag = a6
H:
	A = int32(uint32(ag-J)>>1) + J
	ah = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+4))
	if b < ah {
		ai = J
		aj = A
		goto I
	}
	if b <= ah {
		ak = A
		goto J
	}
	ai = A + 1
	aj = ag
I:
	if ai < aj {
		J = ai
		ag = aj
		goto H
	}
	a7 = A
	a8 = ah
K:
	ak = a7 + base.B2i32(a8 < b)
J:
	if I <= ak {
		goto h
	}
	a9 = z + ak<<3
	dX = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if dX != b {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		h = K
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ba + 1
	h = K
b:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[26])))
	bM = 0
	u = m.Env.PyFrame_New(m, y, h, ec, bM)
	a = m.M
	if u == bM {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = b
	ed = m.Env.PyTraceBack_Here(m, u)
	a = m.M
L:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if u == 0 {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto d
	}
	bR = u
M:
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
d:
	ee = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[25])))
	if R == 0 {
		goto e
	}
	ef = m.G1
	*(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[25]))) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bS {
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bT
	if bT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
e:
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[25])))
	if eh != 0 {
		goto N
	}
	bU = -1
O:
	ax = bU
	goto n
x:
	bX = m.G1
	bY = m.G6
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+88413)
	a = m.M
	ax = -1
	goto n
C:
	c = 0
	b = 1
	goto a
f:
	c = p
	b = 1
	goto a
g:
	p = 1
	goto f
c:
	a2 = 1
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		c = a2
		b = a2
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	a5 = 1
	if a4 != 0 {
		c = a5
		b = a5
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto g
F:
	af = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[26])))
	dF = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[43])))
	dG = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[33])))
	dH = m.Env.PyDict_SetItem(m, dE, dF, dG)
	a = m.M
	if !(0 <= dH) {
		c = aY
		b = 3
		goto a
	}
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		goto g
	}
	aZ = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[26])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[48])))
	dK = m.Env.PyDict_SetItem(m, dI, dJ, v)
	a = m.M
	if dK < 0 {
		k = v
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
h:
	l = *(*int32)(unsafe.Add(a, uint32(y)+88))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = al
	if l == al {
		goto P
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bb + 1
Q:
	j = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if j == 0 {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bc + 1
s:
	bd = m.G1
	am = m.Env.PyCode_NewEmpty(m, bd+1462, bd+14484, b)
	a = m.M
	if am != 0 {
		goto R
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto u
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	if bh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if j == 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj == 0 {
		bR = j
		goto M
	}
	goto d
q:
	dW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a7 = 0
	a8 = dW
	goto K
G:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS != 0 {
		goto e
	}
	dT = m.G1
	dU = m.G3
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	m.Env.PyErr_SetString(m, dV, dT+14484)
	a = m.M
	goto e
i:
	L = *(*int32)(unsafe.Add(a, uint32(y)+88))
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = l
	if L == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if x == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if w == 0 {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		goto l
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	d0 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[52])))
	if r != 0 {
		goto S
	}
	N = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if N == 0 {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(N))) = d
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[52]))) = N
	*(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[53]))) = 274877906945
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bu + 1
	h = d
	goto b
P:
	bk = 0
	bl = m.G1
	bm = m.Env.PyCode_NewEmpty(m, bl+1462, bl+14484, b)
	a = m.M
	if bm == bk {
		goto d
	}
	w = bk
	d = bm
	x = al
	goto i
R:
	dY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if dY == j {
		w = j
		d = am
		x = q
		goto i
	}
	dZ = m.Env.PyException_SetTraceback(m, l, j)
	a = m.M
	w = j
	d = am
	x = q
	goto i
S:
	d1 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[53])))
	if n < 1 {
		goto v
	}
	bv = n + -1
	d2 = *(*int32)(unsafe.Add(a, uint32(r+bv<<3)+4))
	if d2 < b {
		s = n
		goto m
	}
	if n == 1 {
		goto v
	}
	O = 0
	an = bv
T:
	B = int32(uint32(an-O)>>1) + O
	ao = *(*int32)(unsafe.Add(a, uint32(r+B<<3)+4))
	if b < ao {
		ap = O
		aq = B
		goto U
	}
	if b <= ao {
		C = B
		goto V
	}
	ap = B + 1
	aq = an
U:
	if ap < aq {
		O = ap
		an = aq
		goto T
	}
	bw = B
	bx = ao
W:
	C = bw + base.B2i32(bx < b)
V:
	if n <= C {
		s = C
		goto m
	}
	ar = r + C<<3
	d4 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if d4 != b {
		s = C
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = d
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = by + 1
X:
	bz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bz {
		h = d
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bA
	if bA != 0 {
		h = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	h = d
	goto b
m:
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[54])))
	if n != d6 {
		o = n
		P = r
		goto Y
	}
	bB = n + 64
	at = m.Env.PyMem_Realloc(m, r, bB<<3)
	a = m.M
	if at == 0 {
		h = d
		goto b
	}
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[54]))) = bB
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[52]))) = at
	d7 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[53])))
	o = d7
	P = at
Y:
	if o <= s {
		bJ = o
		goto Z
	}
	av = (o - s) & 3
	if av == 0 {
		aw = o
		goto aa
	}
	Q = o<<3 + P + -8
	bC = av
ab:
	ei = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(Q+8))) = ei
	bD = bC + -1
	if bD != 0 {
		Q = Q + -8
		bC = bD
		goto ab
	}
	aw = o - av
aa:
	if 4294967292 < uint32(s-o) {
		goto ac
	}
	t = aw<<3 + P + -32
	bE = aw
ad:
	bF = t + 24
	ej = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(t+32))) = ej
	bG = t + 16
	ek = *(*int64)(unsafe.Add(a, uint32(bG)))
	bH = t + 8
	el = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(bG))) = el
	*(*int64)(unsafe.Add(a, uint32(bF))) = ek
	em = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(bH))) = em
	bI = bE + -4
	if s < bI {
		t = t + -32
		bE = bI
		goto ad
	}
ac:
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[53])))
	bJ = d9
Z:
	ea = m.G1
	*(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[53]))) = bJ + 1
	bK = P + s<<3
	*(*int32)(unsafe.Add(a, uint32(bK))) = d
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = b
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bL + 1
	h = d
	goto b
v:
	d3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bw = 0
	bx = d3
	goto W
N:
	bU = 0
	goto O
}
func Fn3740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, co, b, Z, ap, aa, ab, aq, cp, cq, ar, E, as, ac, at, cr int32
	var au, cs, av, ad, aw, ct, ax, cu, ay, ae, az, cv, aA, cw, aB, af int32
	var cx, F, cy, cz, cA, G, aC, aD, ag, aE, H, aF, cB, I, cC, aG int32
	var cD, cE, cF, aH, cG, aI, aJ, f, ah, J, K, aK, d, cH, ai, cI int32
	var w, aL, L, cJ, cK, cL, N, aM, aN, O, aO, aP, P, aQ, aR, Q int32
	var aS, aT, aU, aV, cM, cN, cO, aW, c, aX, cP, aj, cQ, x, aY, aZ int32
	var cR, cS, cT, a0, h, a1, cU, ak, cV, y, a2, a3, cW, cX, cY, a4 int32
	var t, cZ, c0, al, am, a5, a6, a7, a8, z, u, a9, ba, o, bb, bc int32
	var bd, be, bf, bg, bh, c1, c2, R, q, bi, bj, bk, bl, c3, bm, an int32
	var c4, bn, r, bo, A, B, bp, bq, s, br, bs, bt, bu, bv, bw, bx int32
	var by, c5, bz, c6, bA, c7, c8, bB, bC, bD, c9, da, db, dc, bE, bF int32
	var bG, bH, bI, dd, bJ, de, bK, df, dg, j, dh, bL, di, bM, dj, dk int32
	var i, bN, bO, bP, C, g, dl, bQ, dm, bR, dn, do, bS, bT, bU, dp int32
	var bV, dq, bW, dr, ds, bX, bY, bZ, b0, S, T, b1, b2, b3, k, l int32
	var p, n, b4, b5, b6, b7, b8, b9, ca, cb, e, cc, v, U, cd, ce int32
	var V, cf, cg, W, ch, ci, X, cj, ck, Y, cl, cm, D int32
	var cn, dt, du, dv int64
	_, _ = cA, cL
	ao = 0
	co = m.G0
	b = co - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	Z = m.G1
	dt = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dv
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ao {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto f
	}
	if aa == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 95378
	cJ = m.G10
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, L+94797, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	aU = m.G1
	Fn3629(m, aU+74464, 343, aU+4345)
	a = m.M
	D = 0
e:
	m.G0 = b + 128
	return D
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if U == 0 {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cd {
		goto l
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ce
	if ce != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if V == 0 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cf {
		goto m
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cg
	if cg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	W = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if W == 0 {
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto n
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
n:
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if X == 0 {
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cj {
		goto o
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ck
	if ck != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Y == 0 {
		D = v
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		D = v
		goto e
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm
	if cm != 0 {
		D = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	D = v
	goto e
a:
	cc = m.G1
	Fn3629(m, cc+74464, e, cc+4345)
	a = m.M
	v = 0
	goto k
p:
	aX = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[58])))
	aj = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[60])))
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cP, aj, cQ)
	a = m.M
	if x == 0 {
		goto T
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		h = x
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aY + 1
	h = x
w:
	a1 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[58])))
	ak = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[61])))
	cV = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cU, ak, cV)
	a = m.M
	if y == 0 {
		goto U
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		t = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a2 + 1
	t = y
x:
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c0 = m.G21
	if cZ == c0 {
		goto V
	}
	z = h
	u = 0
	a9 = b + 68
	ba = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	o = Fn3627(m, z, a9, ba)
	a = m.M
	if u == 0 {
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto q
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bd {
		goto y
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = be
	if be != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto z
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	bh = 0
	if o != 0 {
		goto X
	}
	k = 0
	l = 396
	p = c
	n = bh
b:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b4 {
		goto A
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	if b5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if k == 0 {
		goto r
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b6 {
		goto r
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	if b7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if n == 0 {
		e = l
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		e = l
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	if b9 != 0 {
		e = l
		goto a
	}
	ca = l
	cb = n
Y:
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	e = ca
	goto a
Z:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto B
	}
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, aV, cN)
	a = m.M
	if cO != 0 {
		goto aa
	}
	e = 395
	goto a
s:
	aK = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cH = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[58])))
	ai = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[59])))
	cI = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cH, ai, cI)
	a = m.M
	if w == 0 {
		goto Z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		c = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aL + 1
	c = w
	goto p
u:
	if l2 != 1 {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aE + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	H = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aF + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	cB = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(cB)))
	if I < 1073741824 {
		goto ad
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cC
C:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cE
	cF = m.G12
	aH = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aH {
		goto ae
	}
	cG = m.G12
	*(*int32)(unsafe.Add(a, uint32(cG))) = aH + 1
ae:
	aI = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = m.G5
	f = aJ
	ah = H
	J = aJ
	K = aI
	goto s
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
v:
	cp = m.G1
	cq = Fn3734(m, l3, l1+l2<<2, b+64, b+96, l2, aa, cp+74495)
	a = m.M
	if cq < 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ar != 0 {
		ac = ar
		goto af
	}
	E = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < as {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = as + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	ac = E
af:
	at = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if at != 0 {
		ad = at
		goto ah
	}
	cr = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < au {
		goto ai
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = au + 1
ai:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	ad = av
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw != 0 {
		ae = aw
		goto aj
	}
	ct = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ax {
		goto ak
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = ax + 1
ak:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	ae = ay
aj:
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if az != 0 {
		af = az
		goto al
	}
	cv = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aA {
		goto am
	}
	cw = m.G12
	*(*int32)(unsafe.Add(a, uint32(cw))) = aA + 1
am:
	aB = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	af = aB
al:
	if l2 != 0 {
		f = ad
		ah = ac
		J = ae
		K = af
		goto s
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cx != 0 {
		f = ad
		ah = ac
		J = ae
		K = af
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 95378
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, F+94797, b+32)
	a = m.M
	goto f
R:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aq {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aq + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	goto v
ad:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	if I == 1073741823 {
		goto C
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = I + 2
	goto C
B:
	aW = Fn3636(m, ai)
	a = m.M
	if aW != 0 {
		c = aW
		goto p
	}
	e = 395
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
D:
	b3 = 0
	k = b3
	l = 396
	p = c
	n = b3
	goto b
T:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto ao
	}
	cR = m.G15
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, aZ, cS)
	a = m.M
	if cT == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	a0 = Fn3636(m, aj)
	a = m.M
	if a0 == 0 {
		goto D
	}
	h = a0
	goto w
E:
	k = 0
	l = 396
	p = c
	n = h
	goto b
U:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto ap
	}
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, a3, cX)
	a = m.M
	if cY == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	a4 = Fn3636(m, ak)
	a = m.M
	if a4 == 0 {
		goto E
	}
	t = a4
	goto x
V:
	al = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a5 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a5 + 1
aq:
	a6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a6 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a6 + 1
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	z = al
	u = am
	a9 = b + 64
	ba = 3
	goto W
X:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = m.G21
	if c1 != c2 {
		goto as
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bi {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bi + 1
at:
	bj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bj {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bj + 1
au:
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	c3 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[62])))
	if bm == 0 {
		goto av
	}
	r = bm
	bo = b + 64
	A = R
	B = q
	bp = 1
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bq + 1
ax:
	s = m.Env.PyObject_Vectorcall(m, A, bo, bp, r)
	a = m.M
	if B == 0 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto H
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto I
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bw
	if bw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bx {
		goto J
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = by
	if by != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	if s != 0 {
		goto ay
	}
	e = 395
	goto a
K:
	b1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b1 {
		e = S
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b2
	if b2 == 0 {
		ca = S
		cb = T
		goto Y
	}
	e = S
	goto a
L:
	if bH == 0 {
		goto az
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		g = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bI + 1
	g = f
c:
	dl = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[63])))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dm)+76))
	if bR == 0 {
		goto aA
	}
	dn = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, d, bQ, g)
	a = m.M
	bS = dn
aB:
	if 0 <= bS {
		goto aC
	}
	S = 398
	T = g
	goto K
aD:
	k = o
	l = 395
	p = c
	n = 0
	goto b
av:
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto M
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	k = o
	l = 395
	p = R
	n = bh
	goto b
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	c4 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[62])))
	if bn == an {
		goto aD
	}
	r = bn
	bo = b + 68
	A = c
	B = an
	bp = -2147483648
	goto aw
ay:
	c5 = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[64])))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(c6)+76))
	if bA == 0 {
		goto aE
	}
	c7 = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, d, bz, s)
	a = m.M
	bB = c7
aF:
	if 0 <= bB {
		goto aG
	}
	S = 395
	T = s
	goto K
aE:
	c8 = m.Env.PyObject_SetAttr(m, d, bz, s)
	a = m.M
	bB = c8
	goto aF
aG:
	bC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	c9 = m.G12
	if f == c9 {
		goto O
	}
	da = m.G11
	if f == da {
		goto O
	}
	db = m.G5
	if f != db {
		goto aH
	}
O:
	dc = m.G12
	bH = base.B2i32(f == dc)
	goto L
aH:
	bE = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bE {
		bH = bE
		goto L
	}
	e = 398
	goto a
az:
	dd = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[65])))
	de = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if bK == 0 {
		goto aI
	}
	df = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, d, bJ)
	a = m.M
	j = df
aJ:
	if j != 0 {
		goto aK
	}
	e = 398
	goto a
aI:
	dg = m.Env.PyObject_GetAttr(m, d, bJ)
	a = m.M
	j = dg
	goto aJ
aK:
	dh = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[66])))
	di = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bM == 0 {
		goto aL
	}
	dj = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, j, bL)
	a = m.M
	i = dj
aM:
	if i != 0 {
		goto aN
	}
	bN = 0
	k = bN
	l = 398
	p = j
	n = bN
	goto b
aL:
	dk = m.Env.PyObject_GetAttr(m, j, bL)
	a = m.M
	i = dk
	goto aM
aN:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto P
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		g = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
	if C == 1073741823 {
		g = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		g = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = i
	goto c
aA:
	do = m.Env.PyObject_SetAttr(m, d, bQ, g)
	a = m.M
	bS = do
	goto aB
aC:
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	dp = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[67])))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dq)+76))
	if bW == 0 {
		goto aO
	}
	dr = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, d, bV, K)
	a = m.M
	bX = dr
aP:
	if 0 <= bX {
		goto aQ
	}
	e = 399
	goto a
aO:
	ds = m.Env.PyObject_SetAttr(m, d, bV, K)
	a = m.M
	bX = ds
	goto aP
aQ:
	bY = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < bZ {
		v = bY
		goto k
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = bZ + 1
	v = b0
	goto k
}
func Fn4421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, ch, b, ci, ad, ae, aC, cj, ck, t, L, cl, cm, cn, N, aD int32
	var e, aE, co, aF, cp, aG, cq, O, cr, cs, ct, aH, aI, cu, g, aJ int32
	var af, ag, cv, aK, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, P int32
	var aL, aM, cH, aN, cI, aO, cJ, cK, f, ah, cL, aP, aQ, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, Q, cX, ai, R, aR, q, r, aj int32
	var aS, aT, aU, aV, aW, cY, ak, cZ, E, aX, aY, c0, c1, c2, al, S int32
	var c3, aZ, c4, a0, c5, c6, n, a1, am, a2, a3, a4, c7, c8, an, ao int32
	var a5, a6, a7, a8, C, F, a9, ba, bb, c9, da, c, bc, bd, be, bf int32
	var T, bg, bh, db, dc, dd, bi, de, bj, df, dg, j, bk, dh, di, dj int32
	var dk, bl, bm, bn, bo, bp, bq, dl, dm, ap, dn, br, do, dp, dq, dr int32
	var ds, dt, du, dv, dw, dx, dy, U, d, dz, bs, dA, bt, dB, dC, h int32
	var u, aq, dD, dE, dF, bu, bv, bw, dG, V, ar, bx, k, dH, dI, W int32
	var by, bz, bA, o, bB, bC, dJ, bD, dK, bE, dL, dM, v, bF, bG, i int32
	var bH, bI, as, dN, bJ, bK, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var dY, X, dZ, Y, at, bL, l, d0, d1, bM, d2, d3, bN, bO, bP, bQ int32
	var bR, D, bS, bT, bU, bV, bW, bX, bY, bZ, G, H, I, b0, b1, b2 int32
	var au, av, aw, ax, w, p, x, y, z, b3, b4, b5, J, A, Z, B int32
	var aa, b6, b7, b8, b9, ca, cb, cc, ay, d4, az, ab, aA, cd, s, ac int32
	var ce, cf, cg, K int32
	var d5 int64
	_, _ = cn, ct
	aB = 0
	ch = m.G0
	b = ch - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	ci = m.G1
	d5 = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d5
	if l3 == aB {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto b
	}
	if ad == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 63364
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 95378
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, O+94797, b)
	a = m.M
b:
	cg = m.G1
	Fn4355(m, cg+63350, 95, cg+2115)
	a = m.M
	K = 0
c:
	m.G0 = b + 96
	return K
r:
	aJ = 96
	af = 0
	if g == af {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cv = m.G20
	if ag != cv {
		goto ab
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aK + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
ad:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	cH = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[71])))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aO == 0 {
		goto ae
	}
	cJ = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, e, aN)
	a = m.M
	f = cJ
af:
	if f == 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cL = m.G20
	if ah != cL {
		goto ag
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP <= 1073741823 {
		goto ah
	}
	q = f
f:
	r = Fn4420(m, b+92, q)
	a = m.M
	if r != 0 {
		goto ai
	}
	J = 0
	A = q
	Z = aJ
	B = af
g:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b6 {
		goto h
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b7
	if b7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
h:
	if A == 0 {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		goto i
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	if B == 0 {
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ca {
		goto j
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cb
	if cb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	cc = m.G1
	Fn4355(m, cc+63350, Z, cc+2115)
	a = m.M
	if J != 0 {
		ay = J
		goto u
	}
	s = 0
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		K = s
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ce {
		K = s
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cf
	if cf != 0 {
		K = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	K = s
	goto c
aj:
	cu = m.Env.PyObject_GetAttr(m, e, aF)
	a = m.M
	g = cu
	goto r
ak:
	if t == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
k:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	co = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[69])))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aG == aE {
		goto aj
	}
	cq = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, e, aF)
	a = m.M
	g = cq
	goto r
p:
	if l2 != 1 {
		goto aa
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aD {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aD + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	e = N
	goto k
q:
	cj = m.G1
	ck = Fn4402(m, l3, l1+l2<<2, b+64, b+60, l2, ad, cj+63364)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ck < 0 {
		goto ak
	}
	if l2 != 0 {
		e = t
		goto k
	}
	if t != 0 {
		e = t
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 63364
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 95378
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, L+94797, b+32)
	a = m.M
	goto b
Z:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aC + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	goto q
v:
	if 1073741823 < az {
		s = ab
		goto d
	}
	cd = az + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cd
	if cd != 0 {
		s = ab
		goto d
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	s = ab
	goto d
u:
	d4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = d4
	ab = 0
	aA = ay
	goto v
s:
	b5 = 0
	J = b5
	A = b5
	Z = aJ
	B = af
	goto g
a:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto w
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	J = x
	A = w
	Z = y
	B = z
	goto g
l:
	w = au
	p = av
	x = aw
	y = ax
	z = 0
	goto a
x:
	b2 = 0
	au = b2
	av = b1
	aw = b2
	ax = 96
	goto l
ab:
	cw = m.G34
	if ag != cw {
		goto an
	}
	cx = m.G34
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+44))
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	P = cz
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	if P == 0 {
		b1 = g
		goto x
	}
	goto ad
an:
	cA = m.G33
	if ag == cA {
		cB = m.G33
		cC = *(*int32)(unsafe.Add(a, uint32(cB)+44))
		cD = m.T0[cC].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		P = cD
		goto y
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[70])))
	cG = m.Env.PyObject_Format(m, g, cF)
	a = m.M
	P = cG
	goto y
ae:
	cK = m.Env.PyObject_GetAttr(m, e, aN)
	a = m.M
	f = cK
	goto af
z:
	if 1073741823 < ai {
		q = R
		goto f
	}
	aR = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		q = R
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = R
	goto f
ag:
	cM = m.G34
	if ah != cM {
		goto ao
	}
	cN = m.G34
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+44))
	cP = m.T0[cO].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	Q = cP
A:
	if Q == 0 {
		b1 = f
		goto x
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = cX
	R = Q
	goto z
ah:
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	ai = aQ
	R = f
	goto z
ao:
	cQ = m.G33
	if ah == cQ {
		cR = m.G33
		cS = *(*int32)(unsafe.Add(a, uint32(cR)+44))
		cT = m.T0[cS].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		Q = cT
		goto A
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[70])))
	cW = m.Env.PyObject_Format(m, f, cV)
	a = m.M
	Q = cW
	goto A
ai:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	aW = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[72])))
	ak = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[73])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cY, ak, cZ)
	a = m.M
	if E == 0 {
		goto ap
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aX + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	S = E
ar:
	c3 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[74])))
	c4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if a0 == 0 {
		goto as
	}
	c5 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, S, aZ)
	a = m.M
	n = c5
at:
	a1 = 97
	if n != 0 {
		goto au
	}
	G = r
	H = 0
	I = a1
e:
	J = G
	A = H
	Z = I
	B = 0
	goto g
D:
	b0 = m.G1
	Fn4355(m, b0+63350, 97, b0+2115)
	a = m.M
	ay = r
	goto u
ap:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto E
	}
	c0 = m.G15
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, aY, c1)
	a = m.M
	if c2 != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto D
E:
	al = Fn4357(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	if al == 0 {
		goto D
	}
	S = al
	goto ar
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
as:
	c6 = m.Env.PyObject_GetAttr(m, S, aZ)
	a = m.M
	n = c6
	goto at
au:
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
F:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c8 = m.G21
	if c7 == c8 {
		goto aw
	}
	C = a4
	F = n
	a9 = b + 64 | 4
	ba = -2147483645
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	bb = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = da
	c = Fn4382(m, F, a9, ba)
	a = m.M
	if C == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	T = 0
	if c == T {
		G = r
		H = T
		I = a1
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[77])))
	if dc == 0 {
		goto I
	}
	dd = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[78])))
	de = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if bj == 0 {
		goto ay
	}
	df = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, e, bi)
	a = m.M
	j = df
az:
	bk = 98
	if j != 0 {
		goto aA
	}
	G = c
	H = T
	I = bk
	goto e
aw:
	an = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a5 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a5 + 1
aB:
	a6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a6 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a6 + 1
aC:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		goto J
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	C = ao
	F = an
	a9 = b + 64
	ba = 4
	goto ax
I:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = m.G20
	if ap != dn {
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		d = c
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
	d = c
K:
	dz = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[78])))
	dA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bt == 0 {
		goto aE
	}
	dB = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, e, bs)
	a = m.M
	h = dB
aF:
	u = 99
	aq = 0
	if h != 0 {
		goto aG
	}
	w = 0
	p = d
	x = c
	y = u
	z = aq
	goto a
ay:
	dg = m.Env.PyObject_GetAttr(m, e, bi)
	a = m.M
	j = dg
	goto az
aA:
	dh = m.G12
	if j == dh {
		goto L
	}
	di = m.G11
	if j == di {
		goto L
	}
	dj = m.G5
	if j != dj {
		goto aH
	}
L:
	dk = m.G12
	bn = base.B2i32(j == dk)
aI:
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	if bn != 0 {
		goto I
	}
	bq = 0
	dl = m.G51
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	Fn4415(m, dm, bq)
	a = m.M
	G = c
	H = bq
	I = bk
	goto e
aH:
	bl = 0
	bm = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bl <= bm {
		bn = bm
		goto aI
	}
	au = bl
	av = j
	aw = c
	ax = 98
	goto l
aD:
	do = m.G34
	if ap != do {
		goto aJ
	}
	dp = m.G34
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+44))
	dr = m.T0[dq].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	U = dr
N:
	if U != 0 {
		d = U
		goto K
	}
	G = c
	H = T
	I = 99
	goto e
aJ:
	ds = m.G33
	if ap == ds {
		dt = m.G33
		du = *(*int32)(unsafe.Add(a, uint32(dt)+44))
		dv = m.T0[du].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		U = dv
		goto N
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[70])))
	dy = m.Env.PyObject_Format(m, c, dx)
	a = m.M
	U = dy
	goto N
aE:
	dC = m.Env.PyObject_GetAttr(m, e, bs)
	a = m.M
	h = dC
	goto aF
aG:
	dD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dE = m.G30
	if dD != dE {
		goto O
	}
	dF = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, h)
	a = m.M
	if dF == 0 {
		goto O
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if bu <= 1073741823 {
		goto aK
	}
	k = h
n:
	dH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if dH == 0 {
		goto aL
	}
	dI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	W = *(*int32)(unsafe.Add(a, uint32(dI)))
	by = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < by {
		o = W
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = by + 1
	o = W
P:
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto Q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bC
	if bC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	dJ = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[79])))
	dK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bE == 0 {
		goto aM
	}
	dL = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, o, bD)
	a = m.M
	v = dL
aN:
	if v != 0 {
		goto aO
	}
	w = 0
	p = d
	x = c
	y = u
	z = o
	goto a
R:
	if 1073741823 < ar {
		k = V
		goto n
	}
	bx = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		k = V
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = V
	goto n
O:
	bw = m.Env.PySequence_List(m, h)
	a = m.M
	if bw != 0 {
		goto aP
	}
	w = 0
	p = d
	x = c
	y = u
	z = h
	goto a
aK:
	bv = bu + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	V = h
	ar = bv
	goto R
aP:
	dG = *(*int32)(unsafe.Add(a, uint32(h)))
	V = bw
	ar = dG
	goto R
aL:
	bz = 0
	bA = Fn4422(m, k, bz)
	a = m.M
	if bA == bz {
		au = k
		av = d
		aw = c
		ax = u
		goto l
	}
	o = bA
	goto P
aM:
	dM = m.Env.PyObject_GetAttr(m, o, bD)
	a = m.M
	v = dM
	goto aN
aO:
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bF {
		goto S
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bG
	if bG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	i = Fn4382(m, v, b+64|4, -2147483648)
	a = m.M
	if i == 0 {
		w = v
		p = d
		x = c
		y = u
		z = aq
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bH {
		goto T
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	if bI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	as = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dN = m.G20
	if as != dN {
		goto aQ
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if bJ <= 1073741823 {
		goto aR
	}
	l = i
o:
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bO = 25
	bP = 31
	bQ = 2
	bR = 7
	D = Fn4414(m, b+64, d2+d3+1, bN<<(uint(bO)%32)>>(uint(bP)%32)+int32(uint32(bN)>>(uint(bQ)%32))&bR|(bM<<(uint(bO)%32)>>(uint(bP)%32)+int32(uint32(bM)>>(uint(bQ)%32))&bR))
	a = m.M
	if D == 0 {
		w = l
		p = d
		x = c
		y = u
		z = aq
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto U
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bU {
		goto V
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	if bV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto W
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	bY = *(*int32)(unsafe.Add(a, uint32(D)))
	if bY <= 1073741823 {
		goto aS
	}
	s = D
	goto d
X:
	if 1073741823 < at {
		l = Y
		goto o
	}
	bL = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		l = Y
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = Y
	goto o
aQ:
	dO = m.G34
	if as != dO {
		goto aT
	}
	dP = m.G34
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+44))
	dR = m.T0[dQ].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	X = dR
Y:
	if X != 0 {
		goto aU
	}
	w = 0
	p = d
	x = c
	y = u
	z = i
	goto a
aR:
	bK = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	Y = i
	at = bK
	goto X
aT:
	dS = m.G33
	if as == dS {
		dT = m.G33
		dU = *(*int32)(unsafe.Add(a, uint32(dT)+44))
		dV = m.T0[dU].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		X = dV
		goto Y
	}
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[70])))
	dY = m.Env.PyObject_Format(m, i, dX)
	a = m.M
	X = dY
	goto Y
aU:
	dZ = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = X
	at = dZ
	goto X
aS:
	bZ = bY + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = bZ
	az = bZ
	ab = D
	aA = D
	goto v
}
func Fn4666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ap, ci, c, d, cj, ck, aq, cl, cm, cn, ar, co, R, cp, w, as int32
	var at, cq, cr, cs, au, h, ct, av, cu, aw, cv, cw, i, ax, ay, cx int32
	var cy, S, T, az, aA, aB, aC, x, p, aD, aE, U, aF, aG, aH, aI int32
	var aJ, aK, cz, V, cA, y, aL, aM, cB, cC, cD, aN, j, cE, aO, cF int32
	var aP, cG, cH, k, aQ, aR, cI, cJ, W, X, aS, aT, aU, aV, q, z int32
	var aW, aX, Y, aY, aZ, a0, a1, a2, a3, cK, Z, cL, A, a4, a5, cM int32
	var cN, cO, a6, f, cP, a7, cQ, a8, cR, cS, l, K, a9, cT, cU, aa int32
	var ab, ba, bb, bc, bd, B, r, be, bf, ac, bg, bh, bi, bj, bk, cV int32
	var bl, cW, cX, C, cY, cZ, c0, c1, bm, D, c2, c3, c4, c5, bn, bo int32
	var c6, ad, c7, E, bp, bq, c8, c9, da, br, ae, bs, g, db, bt, dc int32
	var bu, dd, de, n, L, bv, df, dg, af, ag, bw, bx, by, bz, F, bA int32
	var s, bB, ah, e, bC, bD, bE, bF, bG, dh, G, di, dj, bH, bI, bJ int32
	var bK, bL, bM, bN, t, bO, bP, o, bQ, dk, dl, dm, dn, do, N, bR int32
	var bS, bT, bU, O, bV, ai, dp, dq, H, bW, bX, bY, bZ, aj, b0, b1 int32
	var I, dr, ds, dt, du, b2, P, ak, b3, dv, b4, al, b5, dw, b6, am int32
	var b7, Q, an, ao, b8, b9, ca, cb, u, J, v, cc, cd, ce, cf, b int32
	var dx, cg, dy, ch int32
	ap = 0
	ci = m.G0
	c = ci - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cj {
	case 0:
		goto O
	case 1:
		goto P
	default:
		ch = ap
	}
Q:
	m.G0 = c + 16
	return ch
j:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ch = dy
	goto Q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4481(m, l0)
	a = m.M
	goto j
a:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dx == 0 {
		goto b
	}
	cg = m.G1
	Fn4648(m)
	a = m.M
	Fn4470(m, cg+44027, b, cg+1187)
	a = m.M
	goto b
c:
	cc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cc {
		goto k
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cd
	if cd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if u == 0 {
		b = v
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		b = v
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf != 0 {
		b = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	b = v
	goto a
l:
	u = 0
	J = ca
	v = cb
	goto c
m:
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b8 {
		goto n
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b9
	if b9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
n:
	if an == 0 {
		b = ao
		goto a
	}
	ca = an
	cb = ao
	goto l
R:
	am = 215
	if 1073741823 < L {
		b = am
		goto a
	}
	b7 = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		b = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = am
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = b2
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if P != 0 {
		goto T
	}
	b = 224
	goto a
U:
	Fn4491(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
o:
	I = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[90])))
	ds = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[85])))
	dt = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[80])))
	du = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[91])))
	b2 = Fn4464(m, I+705764, 8, dr, d, ds, dt, du)
	a = m.M
	if b2 != 0 {
		goto S
	}
	b = 219
	goto a
d:
	ct = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[82])))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aw == 0 {
		goto V
	}
	cv = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, h, av)
	a = m.M
	i = cv
W:
	if i != 0 {
		goto X
	}
	u = 0
	J = h
	v = 192
	goto c
P:
	if l2 != 0 {
		goto o
	}
	b = 217
	goto a
O:
	ck = m.G5
	if l2 == ck {
		goto Y
	}
	aq = 191
	if l2 == 0 {
		b = aq
		goto a
	}
	cl = m.G1
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetString(m, cn, cl+56311)
	a = m.M
	b = aq
	goto a
Y:
	ar = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[80])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[81])))
	cp = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, co, R, cp)
	a = m.M
	if w == 0 {
		goto Z
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		h = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = as + 1
	h = w
	goto d
Z:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto p
	}
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, at, cr)
	a = m.M
	if cs != 0 {
		goto aa
	}
	b = 192
	goto a
p:
	au = Fn4473(m, R)
	a = m.M
	if au != 0 {
		h = au
		goto d
	}
	b = 192
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
V:
	cw = m.Env.PyObject_GetAttr(m, h, av)
	a = m.M
	i = cw
	goto W
X:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	cx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cy = m.G21
	if cx == cy {
		goto ab
	}
	x = i
	p = 0
	aD = c + 8
	aE = -2147483648
ac:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	aF = Fn4463(m, x, aD, aE, U)
	a = m.M
	if p == U {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if aF != 0 {
		goto ad
	}
	b = 192
	goto a
ab:
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aA + 1
af:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	x = S
	p = T
	aD = c + 4
	aE = 1
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aF
	aK = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[80])))
	V = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[81])))
	cA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cz, V, cA)
	a = m.M
	if y == 0 {
		goto ag
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		j = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
	j = y
t:
	cE = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[83])))
	cF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if aP == 0 {
		goto ah
	}
	cG = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, j, aO)
	a = m.M
	k = cG
ai:
	if k != 0 {
		goto aj
	}
	Q = j
	an = 0
	ao = 193
	goto m
ag:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto u
	}
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aM, cC)
	a = m.M
	if cD != 0 {
		goto ak
	}
	b = 193
	goto a
u:
	aN = Fn4473(m, V)
	a = m.M
	if aN != 0 {
		j = aN
		goto t
	}
	b = 193
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
ah:
	cH = m.Env.PyObject_GetAttr(m, j, aO)
	a = m.M
	k = cH
	goto ai
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	cI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cJ = m.G21
	if cI == cJ {
		goto al
	}
	q = 0
	z = k
	aW = c + 8
	aX = -2147483648
am:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	aY = Fn4463(m, z, aW, aX, Y)
	a = m.M
	if q == Y {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto w
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if aY != 0 {
		goto an
	}
	b = 193
	goto a
al:
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aS + 1
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aT {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aT + 1
ap:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	q = X
	z = W
	aW = c + 4
	aX = 1
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aY
	a3 = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[80])))
	Z = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[81])))
	cL = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cK, Z, cL)
	a = m.M
	if A == 0 {
		goto aq
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		f = A
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a4 + 1
	f = A
y:
	cP = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[83])))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if a8 == 0 {
		goto ar
	}
	cR = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, f, a7)
	a = m.M
	l = cR
as:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		goto at
	}
	if 1073741823 < K {
		goto z
	}
	a9 = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cU = m.G21
	if cT == cU {
		goto au
	}
	B = l
	r = 0
	be = c + 8
	bf = -2147483648
av:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	bg = Fn4463(m, B, be, bf, ac)
	a = m.M
	if r == ac {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto A
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	if bg != 0 {
		goto aw
	}
	b = 194
	goto a
aq:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto B
	}
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, a5, cN)
	a = m.M
	if cO != 0 {
		goto ax
	}
	b = 194
	goto a
B:
	a6 = Fn4473(m, Z)
	a = m.M
	if a6 != 0 {
		f = a6
		goto y
	}
	b = 194
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ar:
	cS = m.Env.PyObject_GetAttr(m, f, a7)
	a = m.M
	l = cS
	goto as
h:
	db = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[89])))
	dc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bu == 0 {
		goto ay
	}
	dd = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, g, bt)
	a = m.M
	n = dd
az:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == 0 {
		goto R
	}
	if 1073741823 < L {
		goto C
	}
	bv = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	df = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dg = m.G21
	if df == dg {
		goto aA
	}
	F = n
	bA = c + 8
	s = 0
	bB = -2147483648
aB:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	e = Fn4463(m, F, bA, bB, ah)
	a = m.M
	if s == ah {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		goto D
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	if e != 0 {
		goto aC
	}
	b = 215
	goto a
at:
	ae = 194
	if 1073741823 < K {
		b = ae
		goto a
	}
	bs = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		b = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = ae
	goto a
au:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ba {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ba + 1
aD:
	bb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bb {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bb + 1
aE:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	B = aa
	r = ab
	be = c + 4
	bf = 1
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg
	cV = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < bl {
		goto aF
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = bl + 1
aF:
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cX
	C = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[84])))
	cZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[85])))
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[80])))
	c1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[86])))
	bm = Fn4464(m, C+705732, 8, cY, d, cZ, c0, c1)
	a = m.M
	if bm == 0 {
		b = 197
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bm
	D = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[87])))
	c3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[85])))
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[80])))
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[88])))
	bn = Fn4464(m, D+705748, 8, c2, d, c3, c4, c5)
	a = m.M
	if bn == 0 {
		b = 204
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bn
	bo = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[80])))
	ad = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[81])))
	c7 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c6, ad, c7)
	a = m.M
	if E == 0 {
		goto aG
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		g = E
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bp + 1
	g = E
	goto h
aG:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto F
	}
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, bq, c9)
	a = m.M
	if da != 0 {
		goto aH
	}
	b = 215
	goto a
F:
	br = Fn4473(m, ad)
	a = m.M
	if br != 0 {
		g = br
		goto h
	}
	b = 215
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ay:
	de = m.Env.PyObject_GetAttr(m, g, bt)
	a = m.M
	n = de
	goto az
aA:
	af = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bw + 1
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bx {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bx + 1
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	F = af
	bA = c + 4
	s = ag
	bB = 1
	goto aB
aC:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bG + 1
aK:
	dh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	G = Fn4667(m, dh)
	a = m.M
	if G == 0 {
		Q = e
		an = e
		ao = 215
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	bH = m.Env.PyObject_VectorcallMethod(m, dj, c+4, int32(-2147483646), int32(0))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto H
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	if bJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bK {
		goto I
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bL
	if bL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bM {
		goto J
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if bH == 0 {
		b = 215
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bH
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bO + 1
aL:
	bP = 216
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		ca = t
		cb = bP
		goto l
	}
	bQ = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[93])))
	dl = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[94])))
	dm = m.Env.PyDict_SetItem(m, o, dk, dl)
	a = m.M
	if dm < 0 {
		u = o
		J = t
		v = bP
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	N = m.Env.PyObject_VectorcallMethod(m, do, c+4, int32(-2147483646), int32(0))
	a = m.M
	Fn4440(m, t)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	if N == 0 {
		b = 216
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto L
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	O = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bV {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bV + 1
aM:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[96])))
	H = m.Env.PyObject_VectorcallMethod(m, dq, c+4, int32(-2147483647), ai)
	a = m.M
	Fn4440(m, O)
	a = m.M
	bW = 217
	if H == ai {
		b = bW
		goto a
	}
	bX = Fn4647(m, l0, H, c+12)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	if bX == 1 {
		goto U
	}
	if bX != 0 {
		b = bW
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto o
T:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b3 {
		b4 = ak
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b3 + 1
	dv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = dv
aN:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = b4
	al = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b5 {
		b6 = al
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b5 + 1
	dw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b6 = dw
aO:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = b6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	goto b
}
func Fn5398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ci, b, f, ab, ap, cj, ck, cl, cm, aq, ar, o, cn, as, at int32
	var co, cp, au, c, av, cq, aw, ax, ay, p, ac, az, aA, ad, cr, i int32
	var ae, cs, H, af, aB, aC, aD, aE, B, aF, aG, aH, aI, ct, I, aJ int32
	var aK, aL, aM, J, aN, aO, C, cu, ag, q, cv, aP, ah, aQ, ai, aR int32
	var cw, K, d, e, L, aS, cx, cy, cz, aT, cA, j, cB, aU, cC, cD int32
	var cE, cF, aV, cG, cH, cI, cJ, aW, cK, cL, cM, N, aX, cN, cO, cP int32
	var aY, cQ, k, cR, cS, D, E, aZ, a0, aj, ak, a1, a2, l, r, O int32
	var P, a3, u, a4, a5, a6, a7, cT, cU, cV, v, F, a8, a9, al, am int32
	var ba, bb, Q, n, s, R, cW, G, bc, bd, be, bf, bg, bh, bi, bj int32
	var S, bk, bl, bm, bn, bo, bp, cX, bq, cY, br, cZ, T, bs, bt, U int32
	var bu, bv, V, bw, bx, by, h, w, x, y, c0, bz, c1, c2, c3, bA int32
	var c4, c5, c6, c7, g, bB, bC, bD, bE, c8, c9, da, db, dc, an, bF int32
	var bG, dd, ao, t, bH, W, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, X, bX, bY, bZ, b0, b1, b2, b3, b4, b5, de int32
	var df, b6, dg, dh, di, dj, z, b7, b8, b9, ca, dk, dl, cb, cc, Y int32
	var cd, ce, Z, cf, cg, ch, A int32
	var dm int64
	_, _, _, _, _, _ = cl, cz, cE, cI, cM, cP
	aa = 0
	ci = m.G0
	b = ci - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if ab != 0 {
		goto R
	}
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 48013
	cj = m.G16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, ap+55760, b)
	a = m.M
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Y == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Z == 0 {
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		goto f
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cg
	if cg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
f:
	ch = m.G1
	Fn5134(m, ch+40793, 720, ch+2003)
	a = m.M
	A = 0
c:
	m.G0 = b + 128
	return A
R:
	cm = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[97])))
	o = m.Env.X_PyType_Lookup(m, aq, ar)
	a = m.M
	if o == 0 {
		goto S
	}
	cn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	as = *(*int32)(unsafe.Add(a, uint32(cn)+136))
	if as != 0 {
		goto T
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		c = o
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = at + 1
	c = o
B:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	cq = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(f)+48))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[98])))
	p = m.Env.X_PyType_Lookup(m, ax, ay)
	a = m.M
	if p == av {
		goto U
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ac)+136))
	if az != 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		i = p
		ae = ac
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aA + 1
	i = p
	ae = ac
C:
	cs = m.G21
	if ae == cs {
		goto W
	}
	B = i
	aF = 0
	aG = b + 100
	aH = -2147483648
X:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	ct = Fn5122(m, B, aG, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ct
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if I == aI {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto D
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	J = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if J == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(C)+92))
	ag = cu
Y:
	q = *(*int32)(unsafe.Add(a, uint32(ag)))
	if q == 0 {
		goto Z
	}
	cv = m.G5
	if q != cv {
		goto aa
	}
Z:
	aP = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if aP != 0 {
		ag = aP
		goto Y
	}
	ah = 0
	K = ah
	d = ah
	e = ah
ab:
	L = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if L != 0 {
		goto ac
	}
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS + 40945
	cx = m.G16
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, aS+55760, b+16)
	a = m.M
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if U == 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bu {
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bv
	if bv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if V == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bw {
		goto i
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bx
	if bx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	by = m.G1
	Fn5134(m, by+40793, 721, by+2003)
	a = m.M
	Fn5345(m, C, b+124, b+120, b+116)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	y = m.Env.PyTuple_FromArray(m, b+96, int32(3))
	a = m.M
	if y == 0 {
		t = h
		goto j
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(c0)+64))
	if bz != 0 {
		goto ad
	}
	c1 = m.Env.PyObject_Call(m, c, y, int32(0))
	a = m.M
	g = c1
F:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto G
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bD {
		goto H
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bE
	if bE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	if g == 0 {
		t = h
		goto j
	}
	c8 = m.G12
	if g == c8 {
		goto I
	}
	c9 = m.G11
	if g == c9 {
		goto I
	}
	da = m.G5
	if g != da {
		goto ae
	}
I:
	db = m.G12
	an = base.B2i32(g == db)
af:
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bF {
		goto J
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if an < 0 {
		t = h
		goto j
	}
	if an != 0 {
		goto ag
	}
	dd = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn5143(m, dd, h, w, x)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	t = ao
j:
	bH = *(*int32)(unsafe.Add(a, uint32(C)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = K
	if W == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	if d == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if e == 0 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bM {
		goto m
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if t == 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bP
	if bP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
T:
	au = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, o, ab, aq)
	a = m.M
	if au == 0 {
		goto a
	}
	c = au
	goto B
S:
	co = m.G4
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	m.Env.PyErr_SetObject(m, cp, ar)
	a = m.M
	goto a
h:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
U:
	dk = m.G4
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	m.Env.PyErr_SetObject(m, dl, ay)
	a = m.M
	goto h
V:
	ad = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, p, aw, ax)
	a = m.M
	if ad == 0 {
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	i = ad
	ae = cr
	goto C
W:
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aB + 1
ah:
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
ai:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto K
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	B = af
	aF = H
	aG = b + 96
	aH = 1
	goto X
aa:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ + 1
aj:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aR {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR + 1
ak:
	cw = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	K = q
	d = ai
	e = cw
	goto ab
n:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto L
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if z == 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b9 {
		A = G
		goto c
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ca
	if ca != 0 {
		A = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	A = G
	goto c
al:
	de = m.G1
	df = m.Env.Py_EnterRecursiveCall(m, de+12646)
	a = m.M
	if df != 0 {
		goto M
	}
	b6 = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, c, bq, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b6 != 0 {
		z = b6
		goto n
	}
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg != 0 {
		goto M
	}
	dh = m.G1
	di = m.G14
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	m.Env.PyErr_SetString(m, dj, dh+45831)
	a = m.M
M:
	z = 0
	goto n
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aT {
		j = L
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aT + 1
	cA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	j = cA
am:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	cB = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if cB == 0 {
		aU = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU + 15614
		cC = m.G16
		cD = *(*int32)(unsafe.Add(a, uint32(cC)))
		cE = m.Env.PyErr_Format(m, cD, aU+55760, b+32)
		a = m.M
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if cF == 0 {
		aV = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV + 21108
		cG = m.G16
		cH = *(*int32)(unsafe.Add(a, uint32(cG)))
		cI = m.Env.PyErr_Format(m, cH, aV+55760, b+48)
		a = m.M
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if cJ == 0 {
		aW = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW + 51155
		cK = m.G16
		cL = *(*int32)(unsafe.Add(a, uint32(cK)))
		cM = m.Env.PyErr_Format(m, cL, aW+55760, b+64)
		a = m.M
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if N == 0 {
		aX = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX + 43809
		cN = m.G16
		cO = *(*int32)(unsafe.Add(a, uint32(cN)))
		cP = m.Env.PyErr_Format(m, cO, aX+55760, b+80)
		a = m.M
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aY {
		k = N
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aY + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	k = cQ
an:
	cR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cS = m.G21
	if cR == cS {
		goto ao
	}
	l = 0
	r = k
	O = b + 100
	P = -2147483648
o:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	u = Fn5122(m, r, O, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	if l == a3 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto N
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	if u == 0 {
		goto ap
	}
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cU = m.G21
	if cT == cU {
		goto aq
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Q = -2147483644
	n = 0
	s = cV
	R = b + 96 | 4
q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	cW = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cW
	dm = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_rotl(dm, int64(32))
	G = Fn5122(m, s, R, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	if n == 0 {
		goto r
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto r
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto O
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto P
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	if G == bi {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = K
	if S == 0 {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	if d == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto t
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if e == 0 {
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	cX = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[99])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cY)+64))
	if br != 0 {
		goto al
	}
	cZ = m.Env.PyObject_Call(m, c, bq, int32(0))
	a = m.M
	z = cZ
	goto n
ao:
	D = *(*int32)(unsafe.Add(a, uint32(k)+8))
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aZ + 1
ar:
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a0 + 1
as:
	aj = 1
	ak = b + 96
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		l = E
		r = D
		O = ak
		P = aj
		goto o
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		l = E
		r = D
		O = ak
		P = aj
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = E
	r = D
	O = ak
	P = aj
	goto o
ap:
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if T == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto b
aq:
	v = *(*int32)(unsafe.Add(a, uint32(j)+8))
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a8 + 1
at:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a9 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	al = 5
	am = b + 96
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		Q = al
		n = F
		s = v
		R = am
		goto q
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		Q = al
		n = F
		s = v
		R = am
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	Q = al
	n = F
	s = v
	R = am
	goto q
ag:
	if h == 0 {
		goto v
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bR
	if bR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if w == 0 {
		goto w
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		goto w
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if x == 0 {
		goto x
	}
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bU {
		goto x
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bV
	if bV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	bW = *(*int32)(unsafe.Add(a, uint32(C)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = K
	if X == 0 {
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bX {
		goto y
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	if bY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	if d == 0 {
		goto z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if e == 0 {
		goto A
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto A
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if b2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	b3 = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < b4 {
		A = b3
		goto c
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = b4 + 1
	A = b5
	goto c
ad:
	c2 = m.G1
	c3 = m.Env.Py_EnterRecursiveCall(m, c2+12646)
	a = m.M
	if c3 != 0 {
		goto Q
	}
	bA = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, c, y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bA != 0 {
		g = bA
		goto F
	}
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 != 0 {
		goto Q
	}
	c5 = m.G1
	c6 = m.G14
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	m.Env.PyErr_SetString(m, c7, c5+45831)
	a = m.M
Q:
	g = 0
	goto F
ae:
	dc = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	an = dc
	goto af
}
func Fn5680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cD, b, am, cE, an, ao, aM, ap, aN, aq, aO, ar, aP, cF, cG, aQ int32
	var cH, aR, cI, aS, z, cJ, as, cK, at, cL, P, aT, au, av, aU, aw int32
	var aV, ax, aW, cM, aX, cN, aY, A, cO, aZ, a0, cP, cQ, cR, w, cS int32
	var cT, cU, B, cV, cW, cX, a1, a2, a3, cY, Q, cZ, d, a4, a5, c0 int32
	var c1, c2, a6, g, c3, a7, c4, a8, c5, c6, C, ay, a9, ba, bb, bc int32
	var c7, c8, c9, bd, h, da, be, db, bf, dc, dd, D, bg, bh, bi, bj int32
	var bk, c, bl, de, az, df, E, bm, bn, dg, dh, di, bo, i, dj, dk int32
	var aA, aB, bp, bq, br, bs, q, x, bt, bu, dl, dm, r, bv, e, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, dn, aC, do, F, bG, bH, dp int32
	var dq, dr, bI, bJ, f, ds, bK, dt, bL, du, dv, j, R, bM, dw, dx int32
	var aD, aE, bN, bO, bP, bQ, y, s, bR, bS, dy, t, bT, k, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, aF, aG, aH, aI, S, T, U, V, W int32
	var b3, b4, G, H, I, J, X, Y, Z, aa, b5, b6, ab, K, L, b7 int32
	var b8, dz, b9, dA, ca, dB, dC, N, ac, cb, cc, cd, ce, cf, aJ, aK int32
	var cg, l, n, o, ch, ci, u, v, cj, ck, p, ad, cl, cm, ae, cn int32
	var co, af, cp, cq, ag, cr, cs, aL, ah, dD, dE, dF, ai, ct, cu, aj int32
	var cv, cw, ak, cx, cy, al, cz, cA, cB, O int32
	var cC, dG, dH int64
	_, _, _ = cO, cR, dF
	cD = m.G0
	b = cD - 112
	m.G0 = b
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cC
	am = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cE
	dG = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dH
	if l3 == 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto h
	}
	if an == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 41118
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 24961
	cO = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto V
	}
	aZ = A + 7248
W:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	if l2 < 3 {
		goto X
	}
	a0 = 4
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	cP = m.G10
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, A+94797, b)
	a = m.M
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aj == 0 {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cv {
		goto i
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cw
	if cw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == 0 {
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cx {
		goto j
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cy
	if cy != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
j:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al == 0 {
		goto k
	}
	cz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cz {
		goto k
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cA
	if cA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
k:
	cB = m.G1
	Fn5477(m, cB+41113, 334, cB+3391)
	a = m.M
	O = 0
f:
	m.G0 = b + 112
	return O
h:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+64))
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
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 41118
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 24961
	dD = m.G10
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, ah+94797, b+32)
	a = m.M
	goto h
b:
	cS = m.G12
	cT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cS == B {
		goto B
	}
	cV = m.G11
	if B == cV {
		goto B
	}
	cW = m.G5
	if B != cW {
		goto Z
	}
B:
	cX = m.G12
	a2 = base.B2i32(B == cX)
aa:
	a3 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[103])))
	Q = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[104])))
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	d = m.Env.X_PyDict_GetItem_KnownHash(m, cY, Q, cZ)
	a = m.M
	if a2 == 0 {
		goto ab
	}
	if d == 0 {
		goto ac
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		g = d
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
	g = d
C:
	c3 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[108])))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if a8 == 0 {
		goto ad
	}
	c5 = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, g, a7)
	a = m.M
	C = c5
ae:
	if C != 0 {
		goto af
	}
	ay = 0
	S = g
	T = ay
	U = 338
	V = ay
	W = ay
ag:
	b3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b3 {
		G = T
		H = U
		I = V
		J = W
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b4
	if b4 != 0 {
		G = T
		H = U
		I = V
		J = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	G = T
	H = U
	I = V
	J = W
m:
	if G == 0 {
		ab = H
		K = I
		L = J
		goto n
	}
	X = G
	Y = H
	Z = I
	aa = J
ah:
	b5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b5 {
		ab = Y
		K = Z
		L = aa
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b6
	if b6 != 0 {
		ab = Y
		K = Z
		L = aa
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	ab = Y
	K = Z
	L = aa
n:
	b7 = m.G1
	Fn5477(m, b7+41113, ab, b7+3391)
	a = m.M
	b8 = 0
	if L != 0 {
		l = b8
		n = K
		o = L
		goto a
	}
	u = b8
	v = K
o:
	if v == 0 {
		p = u
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cj {
		p = u
		goto g
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ck
	if ck != 0 {
		p = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = u
g:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto p
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cl {
		goto p
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cm
	if cm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		goto q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cn {
		goto q
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = co
	if co != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cp {
		goto r
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cq
	if cq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
r:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		O = p
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cr {
		O = p
		goto f
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cs
	if cs != 0 {
		O = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	O = p
	goto f
w:
	switch l2 + -3 {
	case 0:
		au = 0
		goto D
	case 1:
		goto ai
	default:
		goto U
	}
x:
	cF = m.G1
	cG = Fn5627(m, l3, l1+l2<<2, b+80, b+64, l2, an, cF+41118)
	a = m.M
	if cG < 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aQ != 0 {
		z = aQ
		goto aj
	}
	cH = m.G12
	aR = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aR {
		goto ak
	}
	cI = m.G12
	*(*int32)(unsafe.Add(a, uint32(cI))) = aR + 1
ak:
	aS = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	z = aS
aj:
	if 2 < uint32(l2) {
		w = z
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cJ != 0 {
		goto al
	}
	aL = l2
	goto l
y:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aP {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aP + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	goto x
z:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aO {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aO + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	goto y
A:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aN + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	goto z
T:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	goto A
al:
	as = l2 + 1
	if as == 3 {
		w = z
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+64+as<<2)))
	if cK == 0 {
		aL = as
		goto l
	}
	at = l2 + 2
	if at == 3 {
		w = z
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+64+at<<2)))
	if cL == 0 {
		aL = at
		goto l
	}
	w = z
	goto b
D:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aU {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aU + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aV {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aV + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aW + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	if au != 0 {
		w = au
		goto b
	}
	cM = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aX {
		goto at
	}
	cN = m.G12
	*(*int32)(unsafe.Add(a, uint32(cN))) = aX + 1
at:
	aY = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	w = aY
	goto b
ai:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	au = P
	goto D
V:
	aZ = A + 7675
	goto W
X:
	a0 = 3
	goto Y
a:
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		u = l
		v = n
		goto o
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		u = l
		v = n
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	u = l
	v = n
	goto o
s:
	cg = m.G1
	Fn5477(m, cg+41113, aJ, cg+3391)
	a = m.M
	l = 0
	n = aK
	o = c
	goto a
E:
	aJ = 339
	aK = 0
	goto s
av:
	if 1073741823 < R {
		goto F
	}
	ce = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	cf = m.G1
	Fn5477(m, cf+41113, 340, cf+3391)
	a = m.M
	l = 0
	n = e
	o = c
	goto a
aw:
	dz = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[109])))
	dA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if ca == 0 {
		goto ax
	}
	dB = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, k, b9)
	a = m.M
	N = dB
ay:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if N == 0 {
		goto az
	}
	if 1073741823 < ac {
		l = N
		n = e
		o = c
		goto a
	}
	cb = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cb
	if cb != 0 {
		l = N
		n = e
		o = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = N
	n = e
	o = c
	goto a
G:
	if aF == 0 {
		G = aG
		H = aH
		I = aI
		J = c
		goto m
	}
	S = aF
	T = aG
	U = aH
	V = aI
	W = c
	goto ag
t:
	ds = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[110])))
	dt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bL == 0 {
		goto aA
	}
	du = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, f, bK)
	a = m.M
	j = du
aB:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto av
	}
	if 1073741823 < R {
		goto H
	}
	bM = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	dw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dx = m.G21
	if dw == dx {
		goto aC
	}
	y = j
	s = 0
	bR = b + 84
	bS = -2147483647
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	dy = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[111])))
	if t == 0 {
		b1 = y
		b2 = s
		goto aE
	}
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bT {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bT + 1
aF:
	k = m.Env.PyObject_Vectorcall(m, y, bR, bS, t)
	a = m.M
	if s == 0 {
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bU {
		goto u
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bV
	if bV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	bY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bY {
		goto J
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bZ
	if bZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	if k != 0 {
		goto aw
	}
	b0 = 0
	b1 = b0
	b2 = b0
aE:
	aF = b1
	aG = b2
	aH = 340
	aI = e
	goto G
c:
	bJ = m.G1
	Fn5477(m, bJ+41113, 338, bJ+3391)
	a = m.M
	p = 0
	goto g
Z:
	a1 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if a1 < 0 {
		goto c
	}
	a2 = a1
	goto aa
d:
	bl = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[103])))
	az = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[106])))
	df = *(*int32)(unsafe.Add(a, uint32(az)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, de, az, df)
	a = m.M
	if E == 0 {
		goto aG
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		i = E
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bm + 1
	i = E
K:
	dj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dk = m.G21
	if dj == dk {
		goto aH
	}
	q = 0
	x = i
	bt = b + 80 | 4
	bu = -2147483647
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cT
	dl = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	dm = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[107])))
	if r == 0 {
		bD = q
		bE = x
		goto aJ
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bv + 1
aK:
	e = m.Env.PyObject_Vectorcall(m, x, bt, bu, r)
	a = m.M
	if q == 0 {
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto v
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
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
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	if e != 0 {
		goto aL
	}
	bC = 0
	bD = bC
	bE = bC
aJ:
	aF = bD
	aG = bE
	aH = 339
	aI = 0
	goto G
N:
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	c = bk
	goto d
ab:
	if d == 0 {
		goto aM
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		h = d
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bb + 1
	h = d
O:
	da = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[105])))
	db = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if bf == 0 {
		goto aN
	}
	dc = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, h, be)
	a = m.M
	D = dc
aO:
	if D != 0 {
		goto aP
	}
	bg = 0
	X = h
	Y = 338
	Z = bg
	aa = bg
	goto ah
ac:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto aQ
	}
	c0 = m.G15
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, a5, c1)
	a = m.M
	if c2 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	a6 = Fn5484(m, Q)
	a = m.M
	if a6 == 0 {
		goto c
	}
	g = a6
	goto C
ad:
	c6 = m.Env.PyObject_GetAttr(m, g, a7)
	a = m.M
	C = c6
	goto ae
af:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		c = C
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba == 0 {
		bj = g
		bk = C
		goto N
	}
	c = C
	goto d
aM:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aR
	}
	c7 = m.G15
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, bc, c8)
	a = m.M
	if c9 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bd = Fn5484(m, Q)
	a = m.M
	if bd == 0 {
		goto c
	}
	h = bd
	goto O
aN:
	dd = m.Env.PyObject_GetAttr(m, h, be)
	a = m.M
	D = dd
	goto aO
aP:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		c = D
		goto d
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		c = D
		goto d
	}
	bj = h
	bk = D
	goto N
aG:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aS
	}
	dg = m.G15
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bn, dh)
	a = m.M
	if di == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bo = Fn5484(m, az)
	a = m.M
	if bo == 0 {
		goto E
	}
	i = bo
	goto K
aH:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bp {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bp + 1
aT:
	bq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bq {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bq + 1
aU:
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto P
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	q = aB
	x = aA
	bt = b + 80
	bu = 2
	goto aI
aL:
	bF = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[103])))
	aC = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[104])))
	do = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dn, aC, do)
	a = m.M
	if F == 0 {
		goto aV
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		f = F
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bG + 1
	f = F
	goto t
aV:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto Q
	}
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bH, dq)
	a = m.M
	if dr != 0 {
		goto aW
	}
	aJ = 340
	aK = e
	goto s
Q:
	bI = Fn5484(m, aC)
	a = m.M
	if bI != 0 {
		f = bI
		goto t
	}
	aJ = 340
	aK = e
	goto s
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aA:
	dv = m.Env.PyObject_GetAttr(m, f, bK)
	a = m.M
	j = dv
	goto aB
aC:
	aD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bN {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bN + 1
aX:
	bO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bO {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bO + 1
aY:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto R
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	y = aD
	s = aE
	bR = b + 80
	bS = 2
	goto aD
ax:
	dC = m.Env.PyObject_GetAttr(m, k, b9)
	a = m.M
	N = dC
	goto ay
az:
	if 1073741823 < ac {
		goto S
	}
	cc = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	cd = m.G1
	Fn5477(m, cd+41113, 340, cd+3391)
	a = m.M
	l = 0
	n = e
	o = c
	goto a
}
func Fn6465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bY, b, bZ, Z, aa, at, ab, b0, b1, r, J, b2, b3, b4, K int32
	var au, c, ac, b5, av, b6, aw, b7, L, b8, b9, ca, ax, ay, cb, d int32
	var cc, cd, ce, cf, cg, ch, az, aA, ci, aB, aC, cj, ck, z, aD, aE int32
	var cl, aF, aG, N, cm, ad, s, cn, aH, ae, aI, af, aJ, co, x, k int32
	var l, aK, aL, cp, cq, e, aM, aN, aO, cr, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, cs, aY, aZ, a0, ct, a1, cu, O, P, t, o, cv, a2 int32
	var cw, cx, cy, cz, cA, ag, cB, a3, a4, ah, cC, a5, ai, a6, cD, cE int32
	var aj, a7, cF, cG, cH, cI, a8, cJ, ak, al, cK, am, cL, A, a9, ba int32
	var cM, cN, cO, cP, cQ, bb, n, cR, cS, B, C, bc, bd, an, ao, be int32
	var bf, p, u, Q, R, cT, cU, bg, D, bh, bi, bj, bk, cV, S, ap int32
	var cW, bl, bm, cX, cY, f, g, bn, T, bo, bp, bq, br, bs, bt, bu int32
	var bv, cZ, c0, E, bw, bx, c1, by, bz, bA, bB, c2, c3, F, bC, bD int32
	var c4, bE, bF, c5, bG, c6, bH, c7, bI, c8, c9, v, da, bJ, db, bK int32
	var dc, dd, bL, de, y, bM, bN, h, i, j, U, bO, bP, w, G, H int32
	var V, bQ, bR, W, bS, bT, df, dg, aq, ar, X, bU, q, Y, bV, bW int32
	var bX, I int32
	var dh int64
	var di float64
	_, _ = b4, ca
	as = 0
	bY = m.G0
	b = bY - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	bZ = m.G1
	dh = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dh
	if l3 == as {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto c
	}
	if Z == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 11058
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 95378
	b8 = m.G10
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, L+94797, b)
	a = m.M
c:
	bX = m.G1
	Fn6298(m, bX+11033, 602, bX+1266)
	a = m.M
	I = 0
d:
	m.G0 = b + 80
	return I
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	cc = m.G1
	if d != 0 {
		goto P
	}
	w = 0
	G = cc + 1266
	H = 608
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bQ {
		goto j
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bR
	if bR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W == 0 {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bS {
		goto k
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bT
	if bT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	df = m.G1
	Fn6298(m, df+11033, H, G)
	a = m.M
	if w != 0 {
		goto Q
	}
	q = 0
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y == 0 {
		I = q
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bV {
		I = q
		goto d
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bW
	if bW != 0 {
		I = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	I = q
	goto d
R:
	cb = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	d = cb
	goto v
S:
	if r == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
l:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	b5 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[113])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aw == ac {
		goto R
	}
	b7 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	d = b7
	goto v
t:
	if l2 != 1 {
		goto O
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = au + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	c = K
	goto l
u:
	ab = 0
	b0 = m.G1
	b1 = Fn6398(m, l3, l1+l2<<2, b+56, ab, b+52, l2, Z, b0+11058, ab)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b1 < ab {
		goto S
	}
	if l2 != 0 {
		c = r
		goto l
	}
	if r != 0 {
		c = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 11058
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 95378
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, J+94797, b+32)
	a = m.M
	goto c
N:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = at + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	goto u
w:
	if 1073741823 < aq {
		q = X
		goto f
	}
	bU = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bU
	if bU != 0 {
		q = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	q = X
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cd = m.G12
	if d == cd {
		goto x
	}
	ce = m.G11
	if d == ce {
		goto x
	}
	cf = m.G5
	if d != cf {
		goto V
	}
x:
	cg = m.G12
	aA = base.B2i32(d == cg)
W:
	if aA != 0 {
		y = d
		goto y
	}
	ci = m.G5
	if d == ci {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + 1
X:
	aC = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	z = m.Env.PyObject_VectorcallMethod(m, ck, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto A
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cl = m.G1
	if z != 0 {
		goto Y
	}
	h = d
	i = cl + 1266
	j = 612
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		w = h
		G = i
		H = j
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bO {
		w = h
		G = i
		H = j
		goto e
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bP
	if bP != 0 {
		w = h
		G = i
		H = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	w = h
	G = i
	H = j
	goto e
V:
	ch = m.G1
	az = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= az {
		aA = az
		goto W
	}
	h = d
	i = ch + 1266
	j = 609
	goto b
y:
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if bM <= 1073741823 {
		goto Z
	}
	q = y
	goto f
z:
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(N)+92))
	ad = cm
aa:
	s = *(*int32)(unsafe.Add(a, uint32(ad)))
	if s == 0 {
		goto ab
	}
	cn = m.G5
	if s != cn {
		goto ac
	}
ab:
	aH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if aH != 0 {
		ad = aH
		goto aa
	}
	ae = 0
	x = ae
	k = ae
	l = ae
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
ae:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, cq, b+56, int32(-2147483647), aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	cr = m.G1
	if e == aO {
		goto af
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	if k == aR {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if x == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if l == 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	cs = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[117])))
	if e != aY {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bu + 1
ai:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	E = m.Env.PyObject_VectorcallMethod(m, c0, b+56, int32(-2147483647), bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto D
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	c1 = m.G1
	if E != 0 {
		goto aj
	}
	h = e
	i = c1 + 1266
	j = 619
	goto b
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto E
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto z
ac:
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aI + 1
ak:
	af = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aJ + 1
al:
	co = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	x = s
	k = af
	l = co
	goto ad
g:
	da = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[113])))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(db)+76))
	if bK == 0 {
		goto am
	}
	dc = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, c, bJ, v)
	a = m.M
	bL = dc
an:
	de = m.G1
	if 0 <= bL {
		y = v
		goto y
	}
	h = v
	i = de + 1266
	j = 623
	goto b
a:
	bn = *(*int32)(unsafe.Add(a, uint32(N)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = x
	if T == 0 {
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bo {
		goto p
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bp
	if bp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if k == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if l == 0 {
		h = d
		i = f
		j = g
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bs {
		h = d
		i = f
		j = g
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	if bt != 0 {
		h = d
		i = f
		j = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = d
	i = f
	j = g
	goto b
h:
	al = m.G1
	Fn6298(m, al+11033, O, P)
	a = m.M
	Fn6399(m, N, b+76, b+72, b+68)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[119])))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[120])))
	cL = *(*int32)(unsafe.Add(a, uint32(am)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cK, am, cL)
	a = m.M
	if A == 0 {
		goto ao
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		n = A
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a9 + 1
	n = A
F:
	cR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cS = m.G21
	if cR == cS {
		goto ap
	}
	p = 0
	u = n
	Q = -2147483647
	R = b + 60
r:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cU
	bg = 0
	D = Fn6282(m, u, R, Q, bg)
	a = m.M
	if p == bg {
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	cV = m.G1
	S = 616
	if D != 0 {
		goto aq
	}
	f = cV + 1266
	g = S
	goto a
ag:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cF = m.G34
	if a7 != cF {
		goto ar
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = cG & 1
H:
	if ak != 0 {
		goto ah
	}
	v = e
	goto g
af:
	aZ = 614
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	ct = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(N)+88))
	cu = m.G24
	if a1 == 0 {
		f = ct + 1266
		g = aZ
		goto a
	}
	if e != 0 {
		goto as
	}
	O = 614
at:
	if e != 0 {
		goto au
	}
	P = cr + 1266
av:
	t = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(cu)))
	if t == o {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cv)+84))
	if a2&67108864 == 0 {
		goto aw
	}
	cw = Fn6309(m, t, o)
	a = m.M
	aj = cw
I:
	if aj != 0 {
		goto h
	}
	f = P
	g = O
	goto a
as:
	O = 0
	goto at
au:
	P = 0
	goto av
aw:
	cx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+84))
	if -1 < cy {
		goto i
	}
	if -1 < a2 {
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if cz&1073741824 == 0 {
		goto i
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cA&64 == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if ag == 0 {
		goto ax
	}
	cB = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if 1 <= a3 {
		goto ay
	}
	f = cB + 1266
	g = aZ
	goto a
i:
	cE = m.Env.PyErr_GivenExceptionMatches(m, t, o)
	a = m.M
	aj = cE
	goto I
ax:
	ai = t
az:
	if ai == 0 {
		goto aA
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)+128))
	if a6 == o {
		goto h
	}
	ai = a6
	goto az
ay:
	a4 = a3
	ah = ag + 16
aB:
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cC == o {
		goto h
	}
	a5 = a4 + -1
	if a5 != 0 {
		a4 = a5
		ah = ah + 4
		goto aB
	}
	f = P
	g = O
	goto a
aA:
	cD = m.G18
	aj = base.B2i32(o == cD)
	goto I
ar:
	cH = m.G33
	if a7 == cH {
		di = *(*float64)(unsafe.Add(a, uint32(e)+8))
		ak = base.F64_eq(di, float64(0))
		goto H
	}
	cI = m.Env.PyObject_RichCompare(m, e, aY, int32(2))
	a = m.M
	a8 = Fn6417(m, cI)
	a = m.M
	cJ = m.G1
	if 0 <= a8 {
		ak = a8
		goto H
	}
	h = e
	i = cJ + 1266
	j = 617
	goto b
ao:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto J
	}
	cM = m.G1
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, ba, cO)
	a = m.M
	if cP != 0 {
		goto aC
	}
	f = cM + 1266
	g = 616
	goto a
J:
	cQ = m.G1
	bb = Fn6301(m, am)
	a = m.M
	if bb != 0 {
		n = bb
		goto F
	}
	f = cQ + 1266
	g = 616
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ap:
	B = *(*int32)(unsafe.Add(a, uint32(n)+8))
	C = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bc + 1
aD:
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bd + 1
aE:
	an = 2
	ao = b + 56
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		p = C
		u = B
		Q = an
		R = ao
		goto r
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		p = C
		u = B
		Q = an
		R = ao
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = C
	u = B
	Q = an
	R = ao
	goto r
aq:
	ap = 0
	Fn6335(m, D, ap, ap, ap)
	a = m.M
	cW = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if !(bl <= 1073741823) {
		f = cW + 1266
		g = S
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	cX = m.G1
	if bm != 0 {
		f = cX + 1266
		g = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	cY = m.G1
	f = cY + 1266
	g = S
	goto a
aj:
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
aF:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bB
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	F = m.Env.PyObject_VectorcallMethod(m, c3, b+56, int32(-2147483647), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	c4 = m.G1
	if F == 0 {
		h = e
		i = c4 + 1266
		j = 621
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		goto M
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	c5 = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < bG {
		goto aG
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = bG + 1
aG:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	c7 = m.G5
	if 1073741823 < bH {
		v = c7
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	c8 = m.G5
	if bI != 0 {
		v = c8
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c9 = m.G5
	v = c9
	goto g
am:
	dd = m.Env.PyObject_SetAttr(m, c, bJ, v)
	a = m.M
	bL = dd
	goto an
Z:
	bN = bM + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	aq = bN
	ar = y
	X = y
	goto w
Q:
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	aq = dg
	ar = w
	X = 0
	goto w
}
func Fn6696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, cm, b, aA, ag, ah, aB, ai, aC, aj, aD, cn, co, aE, cp, aF int32
	var cq, aG, I, cr, ak, cs, J, aH, al, K, aI, L, aJ, ct, aK, cu int32
	var aL, v, cv, aM, aN, cw, cx, cy, N, cz, cA, s, e, O, P, aO int32
	var cB, cC, c, aP, aQ, aR, aS, cD, aT, cE, aU, cF, cG, r, aV, aW int32
	var aX, cH, cI, g, cJ, am, an, Q, cK, cL, cM, aY, t, cN, cO, w int32
	var aZ, a0, cP, cQ, ao, ap, a1, a2, a3, a4, aq, x, a5, a6, y, a7 int32
	var a8, a9, ba, R, bb, bc, bd, be, cR, ar, cS, z, bf, bg, cT, cU int32
	var cV, bh, p, cW, cX, as, at, bi, bj, bk, bl, bm, A, u, bn, j int32
	var bo, bp, bq, br, cY, cZ, c0, c1, bs, bt, bu, bv, c2, c3, d, c4 int32
	var B, au, S, c5, c6, c7, bw, k, c8, av, T, c9, da, db, bx, q int32
	var by, dc, dd, bz, de, df, bA, bB, bC, bD, bE, C, D, bF, bG, h int32
	var l, i, bH, bI, bJ, bK, bL, bM, bN, bO, dg, dh, aw, ax, bP, bQ int32
	var bR, bS, ay, E, bT, bU, F, bV, bW, bX, bY, U, bZ, b0, b1, di int32
	var az, dj, dk, dl, dm, b2, V, W, b3, b4, f, n, o, b5, X, G int32
	var b6, b7, Y, b8, b9, Z, ca, cb, aa, cc, cd, ce, ab, dn, do, dp int32
	var ac, cf, cg, ad, ch, ci, ae, cj, ck, cl, H int32
	var dq, dr int64
	_, _, _, _, _ = cv, cy, dl, dm, dp
	af = 0
	cm = m.G0
	b = cm - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aA = m.G1
	dq = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dr
	if l3 == af {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto g
	}
	if ag == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 9824
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24961
	cv = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto R
	}
	aM = v + 7248
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	if l2 < 2 {
		goto T
	}
	aN = 3
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	cw = m.G10
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, v+94797, b)
	a = m.M
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ch {
		goto h
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ci
	if ci != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae == 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cj {
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ck
	if ck != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
i:
	cl = m.G1
	Fn6578(m, cl+9804, 311, cl+2443)
	a = m.M
	H = 0
e:
	m.G0 = b + 112
	return H
g:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cf {
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cg
	if cg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab + 9824
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab + 24961
	dn = m.G10
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, ab+94797, b+48)
	a = m.M
	goto g
s:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
	if P == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 2
t:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	c = m.Env.PyObject_VectorcallMethod(m, cC, b+96, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if c != 0 {
		goto V
	}
	n = 312
	o = e
b:
	b5 = m.G1
	Fn6578(m, b5+9804, n, b5+2443)
	a = m.M
	X = o
	G = 0
W:
	b6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b6 {
		goto v
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b7
	if b7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b8 {
		goto j
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b9
	if b9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ca {
		goto k
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cb
	if cb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aa == 0 {
		H = G
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cc {
		H = G
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd
	if cd != 0 {
		H = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	H = G
	goto e
f:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	s = cA
	e = cz
	O = N
	goto s
n:
	switch l2 + -2 {
	case 0:
		al = af
		goto w
	case 1:
		goto X
	default:
		goto Q
	}
o:
	cn = m.G1
	co = Fn6669(m, l3, l1+l2<<2, b+96, b+72, l2, ag, cn+9824)
	a = m.M
	if co < 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aE != 0 {
		I = aE
		goto Y
	}
	cp = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aF {
		goto Z
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aF + 1
Z:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	I = aG
Y:
	if 1 < uint32(l2) {
		N = I
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b+72+l2<<2)))
	if cr == 0 {
		ce = l2
		goto r
	}
	ak = l2 + 1
	if ak == 2 {
		N = I
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b+72+ak<<2)))
	if cs == 0 {
		ce = ak
		goto r
	}
	N = I
	goto f
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aD {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aD + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	goto o
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aC {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aC + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	goto p
P:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aB {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aB + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	goto q
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aI {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aI + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aJ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aJ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	if al != 0 {
		s = L
		e = K
		O = al
		goto s
	}
	ct = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aK {
		goto af
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aK + 1
af:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	N = aL
	goto f
X:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aH + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	al = J
	goto w
R:
	aM = v + 7675
	goto S
T:
	aN = 2
	goto U
V:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	cD = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[126])))
	cE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aU == 0 {
		goto ah
	}
	cF = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, s, aT)
	a = m.M
	r = cF
ai:
	if r != 0 {
		goto aj
	}
	n = 313
	o = c
	goto b
ah:
	cG = m.Env.PyObject_GetAttr(m, s, aT)
	a = m.M
	r = cG
	goto ai
aj:
	aV = m.Env.PySequence_Contains(m, r, c)
	a = m.M
	if 0 <= aV {
		goto ak
	}
	V = 313
	W = r
al:
	b3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b3 {
		f = V
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b4
	if b4 != 0 {
		f = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	n = V
	o = c
	goto b
a:
	n = f
	o = c
	goto b
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if aV != 0 {
		goto am
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[129])))
	g = Fn6568(m, cI)
	a = m.M
	if g != 0 {
		goto an
	}
	n = 314
	o = c
	goto b
l:
	n = 315
	o = c
	goto b
ao:
	di = m.G5
	if s != di {
		goto ap
	}
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az + 9824
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az + 12874
	dj = m.G10
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, az+95218, b+32)
	a = m.M
aq:
	n = 317
	o = c
	goto b
ar:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto z
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto A
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	dg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dh = m.G21
	if dg == dh {
		goto as
	}
	ay = 0
	E = d
	bT = b + 92
	bU = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	F = Fn6570(m, E, bT, bU)
	a = m.M
	Fn6552(m, ay)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bV {
		goto B
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bW
	if bW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	bX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bX {
		goto C
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bY
	if bY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	U = 316
	if F == 0 {
		f = U
		goto a
	}
	bZ = 0
	Fn6609(m, F, bZ, bZ)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b0 {
		f = U
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b1
	if b1 != 0 {
		f = U
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	n = U
	o = c
	goto b
c:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto D
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if i == 0 {
		f = h
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		f = h
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		f = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = h
	goto a
am:
	be = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[127])))
	ar = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[128])))
	cS = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cR, ar, cS)
	a = m.M
	if z == 0 {
		goto au
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		p = z
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bf + 1
	p = z
E:
	cW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cX = m.G21
	if cW == cX {
		goto av
	}
	bm = b + 100
	A = p
	u = 0
	bn = -2147483646
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	j = Fn6570(m, A, bm, bn)
	a = m.M
	if u == 0 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bp
	if bp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if j == 0 {
		goto l
	}
	cY = m.G12
	if j == cY {
		goto G
	}
	cZ = m.G11
	if j == cZ {
		goto G
	}
	c0 = m.G5
	if j != c0 {
		goto ax
	}
G:
	c1 = m.G12
	bt = base.B2i32(j == c1)
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if bt == 0 {
		goto ao
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[129])))
	d = Fn6568(m, c3)
	a = m.M
	if d != 0 {
		goto az
	}
	n = 316
	o = c
	goto b
an:
	cJ = m.G1
	am = 314
	an = 0
	Q = m.Env.PyObject_Repr(m, c)
	a = m.M
	if Q == an {
		h = am
		l = g
		i = an
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[130])))
	cL = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cM = m.G20
	if cL == cM {
		t = Q
		goto aA
	}
	aY = Fn6687(m, Q, cK)
	a = m.M
	if aY == 0 {
		h = am
		l = g
		i = an
		goto c
	}
	t = aY
aA:
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[131])))
	w = m.Env.PyUnicode_Concat(m, cO, t)
	a = m.M
	if w == 0 {
		h = am
		l = g
		i = t
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto I
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	cP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cQ = m.G21
	if cP == cQ {
		goto aB
	}
	aq = 0
	x = g
	a5 = b + 100
	a6 = -2147483647
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	y = Fn6570(m, x, a5, a6)
	a = m.M
	Fn6552(m, aq)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto J
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a9 {
		goto K
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ba
	if ba != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	R = 314
	if y == 0 {
		f = R
		goto a
	}
	bb = 0
	Fn6609(m, y, bb, bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		f = R
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bd
	if bd != 0 {
		f = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = R
	o = c
	goto b
aB:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a1 + 1
aD:
	a2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a2 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a2 + 1
aE:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto L
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	aq = ap
	x = ao
	a5 = b + 96
	a6 = 2
	goto aC
au:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aF
	}
	cT = m.G15
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, bg, cU)
	a = m.M
	if cV == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bh = Fn6571(m, ar)
	a = m.M
	if bh == 0 {
		goto l
	}
	p = bh
	goto E
av:
	as = *(*int32)(unsafe.Add(a, uint32(p)+8))
	at = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bi {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bi + 1
aG:
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bj {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bj + 1
aH:
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		goto M
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	if bl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	bm = b + 96
	A = as
	u = at
	bn = 3
	goto aw
ax:
	bs = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bs {
		bt = bs
		goto ay
	}
	V = 315
	W = j
	goto al
az:
	c4 = m.G1
	B = 316
	au = 0
	S = m.Env.PyObject_Repr(m, c)
	a = m.M
	if S == au {
		h = B
		l = d
		i = au
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[130])))
	c6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c7 = m.G20
	if c6 == c7 {
		k = S
		goto aI
	}
	bw = Fn6687(m, S, c5)
	a = m.M
	if bw == 0 {
		h = B
		l = d
		i = au
		goto c
	}
	k = bw
aI:
	c8 = m.G1
	av = 0
	T = m.Env.PyObject_Repr(m, O)
	a = m.M
	if T == av {
		D = av
		goto N
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[130])))
	da = *(*int32)(unsafe.Add(a, uint32(T)+4))
	db = m.G20
	if da == db {
		q = T
		goto aJ
	}
	bx = Fn6687(m, T, c9)
	a = m.M
	if bx == 0 {
		D = av
		goto N
	}
	q = bx
aJ:
	by = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	bz = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	de = *(*int32)(unsafe.Add(a, uint32(k)+8))
	df = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bB = 25
	bC = 31
	bD = 2
	bE = 7
	C = Fn6688(m, b+96, 4, de+df+47, bA<<(uint(bB)%32)>>(uint(bC)%32)+int32(uint32(bA)>>(uint(bD)%32))&bE|(bz<<(uint(bB)%32)>>(uint(bC)%32)+int32(uint32(bz)>>(uint(bD)%32))&bE))
	a = m.M
	if C != 0 {
		goto ar
	}
	D = q
N:
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		h = B
		l = d
		i = D
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		h = B
		l = d
		i = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = B
	l = d
	i = D
	goto c
as:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bP {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bP + 1
aK:
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bQ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bQ + 1
aL:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto O
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	ay = ax
	E = aw
	bT = b + 88
	bU = 2
	goto at
ap:
	dm = m.Env.PyDict_SetDefaultRef(m, s, c, O, b+96)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b2 == 0 {
		goto aq
	}
	X = c
	G = b2
	goto W
}
func Fn8315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cT, e, b, cU, cV, bf, cW, cX, cY, cZ, bg, bh, aF, bi, bj, V int32
	var aG, c0, bk, c1, c2, c3, c4, aH, W, bl, bm, x, bn, bo, c5, c6 int32
	var bp, bq, br, X, bs, bt, c7, c8, bu, c9, da, y, bv, Y, bw, bx int32
	var db, Z, dc, dd, de, df, dg, dh, by, di, dj, dk, aa, C, bz, ab int32
	var bA, dl, dm, aI, bB, dn, bC, do, dp, dq, r, z, dr, aJ, ds, bD int32
	var dt, aK, du, dv, dw, dx, dy, dz, dA, aL, dB, D, bE, bF, dC, dD int32
	var bG, dE, bH, aM, dF, E, bI, bJ, dG, dH, bK, dI, bL, k, p, bM int32
	var bN, bO, dJ, F, ac, bP, aN, aO, bQ, dK, bR, aP, bS, bT, ad, l int32
	var ae, dL, dM, aQ, bU, af, bV, bW, bX, ag, dN, dO, bY, dP, bZ, dQ int32
	var dR, d, b0, dS, b1, aR, dT, b2, dU, dV, c, G, dW, b3, dX, dY int32
	var dZ, d0, A, b4, d1, H, aS, b5, aT, b6, b7, b8, b9, I, ca, cb int32
	var aU, aV, aW, d2, d3, aX, cc, d4, aY, cd, d5, ce, n, d6, d7, d8 int32
	var d9, ea, ah, cf, cg, eb, ec, ed, ch, ee, ef, J, ci, eg, ai, aZ int32
	var aj, eh, ei, a0, cj, ej, ak, ck, ek, al, a1, am, el, cl, em, a2 int32
	var en, an, cm, eo, K, cn, ep, ao, a3, ap, co, eq, cp, er, a4, es int32
	var aq, cq, et, ar, a5, as, cr, eu, ev, a6, ew, at, cs, o, ex, ey int32
	var ez, eA, eB, au, ct, cu, q, cv, cw, cx, cy, cz, eC, eD, L, cA int32
	var av, f, cB, cC, cD, cE, a7, cF, eE, cG, aw, cH, cI, a8, a9, ba int32
	var bb, cJ, cK, cL, N, O, P, Q, cM, cN, R, S, T, ax, ay, az int32
	var aA, aB, aC, cO, cP, s, t, u, v, w, cQ, cR, g, i, h, j int32
	var bc, eF, cS, U, aD, aE, bd, be int32
	var eG, eH, B float64
	cT = m.G0
	e = cT - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cU {
	case 0:
		goto O
	case 1:
		goto P
	default:
		bd = e
		be = 0
	}
u:
	m.G0 = bd + 16
	return be
g:
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = -1
	Fn8074(m, U)
	a = m.M
	bd = aD
	be = aE
	goto u
b:
	bc = 0
	eF = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if eF == bc {
		U = g
		aD = h
		aE = bc
		goto g
	}
	cS = m.G1
	Fn8270(m)
	a = m.M
	Fn8063(m, cS+46525, j, cS+1558)
	a = m.M
	U = g
	aD = h
	aE = bc
	goto g
h:
	if w == 0 {
		g = s
		i = t
		h = u
		j = v
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cQ {
		g = s
		i = t
		h = u
		j = v
		goto b
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cR
	if cR != 0 {
		g = s
		i = t
		h = u
		j = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	g = s
	i = t
	h = u
	j = v
	goto b
v:
	cO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cO {
		s = ax
		t = ay
		u = az
		v = aB
		w = aC
		goto h
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cP
	if cP != 0 {
		s = ax
		t = ay
		u = az
		v = aB
		w = aC
		goto h
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	s = ax
	t = ay
	u = az
	v = aB
	w = aC
	goto h
i:
	if R == 0 {
		s = l0
		t = l1
		u = e
		v = S
		w = T
		goto h
	}
	ax = l0
	ay = l1
	az = e
	aA = R
	aB = S
	aC = T
	goto v
m:
	cM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cM {
		R = N
		S = O
		T = P
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cN
	if cN != 0 {
		R = N
		S = O
		T = P
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	R = N
	S = O
	T = P
	goto i
w:
	cL = 0
	N = cL
	O = cJ
	P = cL
	Q = cK
	goto m
x:
	if bb == 0 {
		R = a8
		S = a9
		T = ba
		goto i
	}
	N = a8
	O = a9
	P = ba
	Q = bb
	goto m
j:
	ae = ad
Q:
	dL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dL <= ae {
		goto R
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(dM+ae<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bU {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bU + 1
S:
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	if af == 0 {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bV {
		goto n
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bW
	if bW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
n:
	bX = ae + 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dN = m.G5
	if ag == dN {
		goto y
	}
	dO = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[134])))
	dP = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if bZ == 0 {
		goto T
	}
	dQ = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, ag, bY)
	a = m.M
	d = dQ
U:
	b0 = 295
	if d == 0 {
		cJ = b0
		cK = l
		goto w
	}
	dS = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[134])))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if b2 == 0 {
		goto V
	}
	dU = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, aR, b1)
	a = m.M
	c = dU
W:
	if c != 0 {
		goto X
	}
	N = d
	O = b0
	P = 0
	Q = l
	goto m
P:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP
	if l2 != 0 {
		goto Y
	}
	a8 = 0
	a9 = 297
	ba = bP
	bb = ac
	goto x
O:
	cV = m.G5
	if l2 == cV {
		goto Z
	}
	bf = 252
	if l2 == 0 {
		g = l0
		i = l1
		h = e
		j = bf
		goto b
	}
	cW = m.G1
	cX = m.G10
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	m.Env.PyErr_SetString(m, cY, cW+32934)
	a = m.M
	g = l0
	i = l1
	h = e
	j = bf
	goto b
Z:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bg = m.Env.PySequence_List(m, cZ)
	a = m.M
	if bg == 0 {
		g = l0
		i = l1
		h = e
		j = 277
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bg
	bh = m.Env.PyDict_New(m)
	a = m.M
	if bh == 0 {
		g = l0
		i = l1
		h = e
		j = 278
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bh
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if bi == 0 {
		goto z
	}
	bj = aF + 8
	V = aF
	aG = bi
aa:
	c0 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if aG <= c0>>1 {
		goto ab
	}
	bk = aG + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	c1 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+bk<<2)))
	aH = c2
ac:
	if aH != 0 {
		goto ad
	}
	g = l0
	i = l1
	h = e
	j = 280
	goto b
z:
	dn = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < bC {
		goto ae
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = bC + 1
ae:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dp
	dq = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[135])))
	if z == 0 {
		goto af
	}
	dr = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[136])))
	if aJ == 4 {
		goto ag
	}
	switch aJ + -128 {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	default:
	}
	switch aJ + -1 {
	case 0:
		goto ak
	default:
	case 2:
		goto al
	}
ai:
	aL = m.G1
	dB = m.G0
	D = dB - 16
	m.G0 = D
	bE = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[137])))
	if bE != 0 {
		bG = bE
		goto am
	}
	bF = 0
	dC = Fn8320(m, aL+897792)
	a = m.M
	if dC < bF {
		bH = bF
		goto an
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[137])))
	bG = dD
am:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	dE = Fn8056(m, bG, D+12, -2147483647)
	a = m.M
	bH = dE
an:
	m.G0 = D + 16
	k = bH
e:
	if k != 0 {
		goto ao
	}
	g = l0
	i = l1
	h = e
	j = 291
	goto b
ab:
	c3 = m.G1
	c4 = Fn8316(m, c3+897812, V)
	a = m.M
	aH = c4
	goto ac
ad:
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH
	if W == 0 {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bl {
		goto o
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bm
	if bm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bn {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bn + 1
ap:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bo
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	bp = m.Env.PyObject_VectorcallMethod(m, c6, e+8, int32(-2147483647), bo)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		goto A
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	if bp == 0 {
		g = l0
		i = l1
		h = e
		j = 281
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp
	if X == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bu = m.Env.PyDict_GetItemWithError(m, c7, c8)
	a = m.M
	if bu != 0 {
		y = bu
		goto B
	}
	c9 = m.G5
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		y = c9
		goto B
	}
	g = l0
	i = l1
	h = e
	j = 282
	goto b
B:
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bv + 1
aq:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	if Y == 0 {
		Z = y
		goto C
	}
	bw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bw {
		Z = y
		goto C
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bx
	if bx != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ar:
	db = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = db
C:
	dc = m.G5
	if Z != dc {
		goto as
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	de = *(*int32)(unsafe.Add(a, uint32(b)+28))
	df = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dg = m.Env.PyDict_SetItem(m, dd, de, df)
	a = m.M
	if !(0 <= dg) {
		g = l0
		i = l1
		h = e
		j = 284
		goto b
	}
q:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if bB != 0 {
		bj = aI + 8
		V = aI
		aG = bB
		goto aa
	}
	goto z
as:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	by = Fn8269(m, Z, dh)
	a = m.M
	if !(0 <= by) {
		g = l0
		i = l1
		h = e
		j = 285
		goto b
	}
	if by == 0 {
		goto q
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dk = m.Env.PyDict_DelItem(m, di, dj)
	a = m.M
	if !(0 <= dk) {
		g = l0
		i = l1
		h = e
		j = 287
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if bz <= ab {
		goto D
	}
	if ab <= bz>>1 {
		goto D
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bA {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bA + 1
at:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ab + 1
	dl = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(dl+ab<<2))) = aa
	goto q
D:
	dm = m.Env.PyList_Append(m, C, aa)
	a = m.M
	if dm != -1 {
		goto q
	}
	g = l0
	i = l1
	h = e
	j = 288
	goto b
af:
	aM = m.G1
	dF = m.G0
	E = dF - 16
	m.G0 = E
	bI = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[137])))
	if bI != 0 {
		bK = bI
		goto au
	}
	bJ = 0
	dG = Fn8320(m, aM+897792)
	a = m.M
	if dG < bJ {
		bL = bJ
		goto av
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[137])))
	bK = dH
au:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	dI = Fn8056(m, bK, E+12, -2147483647)
	a = m.M
	bL = dI
av:
	m.G0 = E + 16
	k = bL
	goto e
ak:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[139])))
	dA = m.T0[z].(func(*base.Module, int32, int32) int32)(m, r, dz)
	a = m.M
	k = dA
	goto e
al:
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[139])))
	dx = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, r, dw, 0)
	a = m.M
	k = dx
	goto e
aj:
	aK = 0
	du = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, aK, aK, aK)
	a = m.M
	k = du
	goto e
ah:
	bD = 0
	dt = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, r, bD, bD)
	a = m.M
	k = dt
	goto e
ag:
	ds = m.T0[z].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	k = ds
	goto e
ao:
	p = m.Env.PySequence_List(m, k)
	a = m.M
	if p == 0 {
		cJ = 291
		cK = k
		goto w
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		goto E
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	bO = 0
	dJ = m.Env.PyList_Sort(m, p)
	a = m.M
	if !(bO <= dJ) {
		ax = l0
		ay = l1
		az = e
		aA = p
		aB = 291
		aC = bO
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	if F == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	if F != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	ad = 0
	l = p
	goto j
Y:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bQ {
		bR = aO
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bQ + 1
	dK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bR = dK
aw:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bS {
		ad = aN
		l = ac
		goto j
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = bT
	if bT != 0 {
		ad = aN
		l = ac
		goto j
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	ad = aN
	l = ac
	goto j
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cF {
		cG = a7
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cF + 1
	eE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cG = eE
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bX
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aw == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cH {
		goto s
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cI
	if cI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bd = e
	be = cG
	goto u
a:
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto F
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	if cC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto G
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if f != 0 {
		ae = bX
		goto Q
	}
	goto y
k:
	f = int32(uint32(av^-1) >> 31)
	goto a
t:
	if L == 0 {
		f = A
		goto a
	}
	if H&2 != 0 {
		goto ay
	}
	cA = L
az:
	av = cA
	goto k
l:
	a8 = d
	a9 = 295
	ba = c
	bb = l
	goto x
aA:
	eC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = eC - eD
	goto t
R:
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cv {
		goto H
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	if cw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	cx = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		U = l0
		aD = e
		aE = cx
		goto g
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	U = l0
	aD = e
	aE = cz
	goto g
T:
	dR = m.Env.PyObject_GetAttr(m, ag, bY)
	a = m.M
	d = dR
	goto U
V:
	dV = m.Env.PyObject_GetAttr(m, aR, b1)
	a = m.M
	c = dV
	goto W
X:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dW = m.G33
	if G != dW {
		goto aB
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = m.G33
	if b3 != dX {
		goto aC
	}
	eG = *(*float64)(unsafe.Add(a, uint32(d)+8))
	eH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ge(eG, eH) == 0 {
		goto c
	}
	f = 1
	goto a
d:
	if q < 0 {
		goto l
	}
	f = q
	goto a
f:
	o = m.Env.PyObject_RichCompare(m, d, c, int32(5))
	a = m.M
	if o == 0 {
		goto l
	}
	ex = m.G12
	if o == ex {
		goto I
	}
	ey = m.G11
	if o == ey {
		goto I
	}
	ez = m.G5
	if o != ez {
		goto aD
	}
I:
	eA = m.G12
	au = base.B2i32(o == eA)
aE:
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		q = au
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		q = au
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = au
	goto d
c:
	f = 0
	goto a
aB:
	d0 = m.G34
	if G != d0 {
		goto aF
	}
	A = 1
	if d == c {
		f = A
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d1 = m.G34
	if b4 != d1 {
		goto aG
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H != aS {
		goto aH
	}
	I = int32(uint32(H) >> 3)
aI:
	if I == 0 {
		f = A
		goto a
	}
	if I == 1 {
		goto aA
	}
	ca = I << 2
	cb = 8
	aU = d + ca + cb
	aV = I
	aW = c + ca + cb
aJ:
	d2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	d3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = d2 - d3
	if uint32(aV) < 2 {
		L = aX
		goto t
	}
	cc = -4
	if aX == 0 {
		aU = aU + cc
		aV = aV + -1
		aW = aW + cc
		goto aJ
	}
	L = aX
	goto t
aC:
	dY = m.G34
	if b3 != dY {
		goto f
	}
	dZ = Fn8318(m, d, c)
	a = m.M
	q = dZ
	goto d
aF:
	eb = m.G20
	if G != eb {
		goto aK
	}
	if d != c {
		goto aL
	}
	f = 1
	goto a
aG:
	d4 = m.G33
	if b4 != d4 {
		goto f
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aY) {
		goto aM
	}
	cd = 1
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_le(B, base.F64_convert_i32_s(d5*(cd-aY&3))) == 0 {
		goto c
	}
	f = cd
	goto a
aH:
	b5 = 3
	aT = H & b5
	b6 = aS & b5
	if !(uint32(aT) <= uint32(b6)) {
		av = -1
		goto k
	}
	if !(uint32(b6) <= uint32(aT)) {
		av = 1
		goto k
	}
	b7 = 3
	b8 = int32(uint32(H) >> (uint(b7) % 32))
	b9 = (b8 - int32(uint32(aS)>>(uint(b7)%32))) * (1 - aT)
	if b9 != 0 {
		av = b9
		goto k
	}
	I = b8
	goto aI
aM:
	if uint64(base.I64_reinterpret_f64(B)<<1) < 18437736874454810624 {
		goto aN
	}
	if base.F64_le(B, float64(0)) == 0 {
		goto c
	}
	f = A
	goto a
aN:
	ce = aY & 3
	if base.F64_ge(B, float64(0)) == 0 {
		goto aO
	}
	if 1 < uint32(ce) {
		goto c
	}
	if base.F64_lt(B, float64(1.073741824e+09)) != 0 {
		f = A
		goto a
	}
aP:
	n = m.Env.PyObject_RichCompare(m, d, c, int32(5))
	a = m.M
	if n == 0 {
		goto l
	}
	d6 = m.G12
	if n == d6 {
		goto J
	}
	d7 = m.G11
	if n == d7 {
		goto J
	}
	d8 = m.G5
	if n != d8 {
		goto aQ
	}
J:
	d9 = m.G12
	ah = base.B2i32(n == d9)
aR:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		q = ah
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		q = ah
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	q = ah
	goto d
aO:
	if ce == 0 {
		f = A
		goto a
	}
	if base.F64_gt(B, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto aP
aQ:
	ea = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ah = ea
	goto aR
aK:
	ef = m.G35
	if G != ef {
		goto aS
	}
	J = 1
	if d == c {
		f = J
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eg = m.G35
	if ci != eg {
		goto aT
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai < aZ {
		goto aU
	}
	aj = aZ
aV:
	if aj != 0 {
		goto aW
	}
	if ai == 0 {
		goto c
	}
	f = J
	goto a
aL:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = m.G20
	if ec != ed {
		goto f
	}
	ch = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if ch != -1 {
		goto aX
	}
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee != 0 {
		goto l
	}
aX:
	f = int32(uint32(ch^-1) >> 31)
	goto a
aS:
	eo = m.G36
	if G != eo {
		goto f
	}
	K = 1
	if d == c {
		f = K
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ep = m.G36
	if cn != ep {
		goto aY
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ao < a3 {
		goto aZ
	}
	ap = a3
a0:
	if ap != 0 {
		goto a1
	}
	if ao == 0 {
		goto c
	}
	f = K
	goto a
aT:
	ek = m.G36
	if ci != ek {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if al < a1 {
		goto a2
	}
	am = a1
a3:
	if am != 0 {
		goto a4
	}
	if al == 0 {
		goto c
	}
	f = J
	goto a
aW:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	a0 = eh - ei
	if aj < 2 {
		ak = a0
		goto K
	}
	if a0 != 0 {
		ak = a0
		goto K
	}
	cj = 16
	ej = m.Env.Memcmp(m, d+cj, c+cj, aj)
	a = m.M
	ak = ej
K:
	if ak != 0 {
		goto a5
	}
	ck = ai - aZ
a6:
	if ck <= -1 {
		goto c
	}
	f = J
	goto a
aU:
	aj = ai
	goto aV
a5:
	ck = ak
	goto a6
a4:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	a2 = el - em
	if am < 2 {
		an = a2
		goto L
	}
	if a2 != 0 {
		an = a2
		goto L
	}
	en = m.Env.Memcmp(m, d+16, cl, am)
	a = m.M
	an = en
L:
	if an != 0 {
		goto a7
	}
	cm = al - a1
a8:
	if cm <= -1 {
		goto c
	}
	f = J
	goto a
a2:
	am = al
	goto a3
a7:
	cm = an
	goto a8
aY:
	et = m.G35
	if cn != et {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar < a5 {
		goto a9
	}
	as = a5
ba:
	if as != 0 {
		goto bb
	}
	if ar == 0 {
		goto c
	}
	f = K
	goto a
a1:
	co = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	a4 = eq - er
	if ap < 2 {
		aq = a4
		goto M
	}
	if a4 != 0 {
		aq = a4
		goto M
	}
	es = m.Env.Memcmp(m, co, cp, ap)
	a = m.M
	aq = es
M:
	if aq != 0 {
		goto bc
	}
	cq = ao - a3
bd:
	if cq <= -1 {
		goto c
	}
	f = K
	goto a
aZ:
	ap = ao
	goto a0
bc:
	cq = aq
	goto bd
bb:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	a6 = eu - ev
	if as < 2 {
		at = a6
		goto N
	}
	if a6 != 0 {
		at = a6
		goto N
	}
	ew = m.Env.Memcmp(m, cr, c+16, as)
	a = m.M
	at = ew
N:
	if at != 0 {
		goto be
	}
	cs = ar - a5
bf:
	if -1 < cs {
		f = K
		goto a
	}
	goto c
a9:
	as = ar
	goto ba
be:
	cs = at
	goto bf
aD:
	eB = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	au = eB
	goto aE
ay:
	cA = 0 - L
	goto az
}
func Fn8381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, b, aU, cC, W, aV, ar, aW, as, aX, cD, cE, at, aY, au, aZ int32
	var X, cF, cG, cH, cI, cJ, a0, av, aw, a1, cK, a2, a3, ax, w, x int32
	var cL, cM, cN, cO, a4, e, c, a5, cP, a6, cQ, a7, cR, cS, j, a8 int32
	var cT, cU, a9, ba, bb, bc, cV, ay, Y, bd, n, cW, be, cX, bf, cY int32
	var cZ, k, c0, c1, bg, bh, bi, c2, az, Z, bj, d, c3, q, c4, bk int32
	var c5, c6, c7, G, aA, bl, aB, bm, bn, bo, bp, H, bq, aC, aD, aE int32
	var c8, c9, aF, br, da, db, aG, dc, dd, I, bs, aa, bt, l, de, aH int32
	var bu, df, dg, dh, J, aI, bv, aJ, bw, bx, by, bz, K, bA, aK, aL int32
	var aM, di, dj, aN, bB, dk, dl, aO, bC, dm, dn, y, aP, bD, bE, bF int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, bG, bH, dy, z, i, bI int32
	var bJ, A, bK, bL, bM, dz, dA, bN, dB, dC, L, aQ, bO, bP, N, dD int32
	var dE, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, O, b0, ab, P, b1 int32
	var b2, b3, dF, dG, b4, dH, dI, Q, aR, b5, b6, b7, b8, R, dJ, dK int32
	var b9, ca, cb, cc, cd, ac, ad, ae, ce, cf, af, ag, ah, ai, f, g int32
	var h, cg, aS, S, aj, ak, al, ch, ci, cj, aT, B, C, D, E, F int32
	var ck, cl, r, s, t, u, cm, cn, o, v, p, co, cp, am, cq, cr int32
	var an, cs, ct, T, ao, dL, dM, dN, ap, cu, cv, aq, cw, cx, cy, U int32
	var V int32
	var dO, dP, dQ, cz, cA int64
	var dR float64
	_, _ = cH, dN
	cB = m.G0
	b = cB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aU = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cC
	dO = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dO
	if l3 == 0 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto e
	}
	if W == 0 {
		goto x
	}
	aV = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 79931
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 24961
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, X+94797, b)
	a = m.M
f:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cw {
		goto n
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cx
	if cx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	cy = m.G1
	Fn8063(m, cy+79758, 695, cy+1558)
	a = m.M
	U = b
	V = 0
g:
	m.G0 = U + 80
	return V
e:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cu {
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cv
	if cv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 79931
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 24961
	dL = m.G10
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, ao+94797, b+32)
	a = m.M
	goto e
T:
	T = w + 2
	goto b
U:
	T = w + 3
	goto b
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 1
V:
	cP = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[142])))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if a7 == 0 {
		goto W
	}
	cR = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, e, a6)
	a = m.M
	j = cR
X:
	if j != 0 {
		goto Y
	}
	a8 = m.G1
	Fn8063(m, a8+79758, 696, a8+1558)
	a = m.M
	o = b
	v = c
	p = 0
i:
	co = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < co {
		goto z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cp
	if cp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	am = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if am == 0 {
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cq {
		goto o
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cr
	if cr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(o)+76))
	if an == 0 {
		U = o
		V = p
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cs {
		U = o
		V = p
		goto g
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ct
	if ct != 0 {
		U = o
		V = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	U = o
	V = p
	goto g
A:
	a0 = (2 - l2) & 3
	if a0 == 0 {
		ax = l2
		goto Z
	}
	av = l2
	aw = b + 72 + l2<<2
	a1 = a0
aa:
	cK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cK == 0 {
		T = av
		goto b
	}
	a2 = av + 1
	a3 = a1 + -1
	if a3 != 0 {
		av = a2
		aw = aw + 4
		a1 = a3
		goto aa
	}
	ax = a2
Z:
	if uint32(l2+1) < 3 {
		goto h
	}
	w = ax
	x = b + 72 + ax<<2
ab:
	cL = *(*int32)(unsafe.Add(a, uint32(x)))
	if cL == 0 {
		T = w
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cM != 0 {
		goto ac
	}
	T = w + 1
	goto b
Q:
	cI = m.G1
	cJ = Fn8248(m, l3, aV, b+56, b+72, l2, W, cI+79931)
	a = m.M
	if cJ < 0 {
		goto e
	}
	goto A
x:
	if l2 != 2 {
		goto S
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aY {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aY + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aZ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aZ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto h
y:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aX {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aX + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	cD = m.G1
	cE = Fn8248(m, l3, aV, b+56, b+72, l2, W, cD+79931)
	a = m.M
	if cE < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto A
R:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aW {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aW + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto y
ac:
	cN = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if cN == 0 {
		goto T
	}
	cO = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cO == 0 {
		goto U
	}
	a4 = w + 4
	if a4 != 2 {
		w = a4
		x = x + 16
		goto ab
	}
	goto h
W:
	cS = m.Env.PyObject_GetAttr(m, e, a6)
	a = m.M
	j = cS
	goto X
Y:
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cU = m.G34
	if cT != cU {
		goto ah
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a9 <= 1073741823 {
		goto ai
	}
	n = j
p:
	cW = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[134])))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bf == 0 {
		goto aj
	}
	cY = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, e, be)
	a = m.M
	k = cY
ak:
	if k != 0 {
		goto al
	}
	f = c
	g = 697
	h = 0
a:
	cg = m.G1
	Fn8063(m, cg+79758, g, cg+1558)
	a = m.M
	B = b
	C = f
	D = h
	E = 0
	F = n
q:
	ck = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ck {
		r = B
		s = C
		t = D
		u = E
		goto r
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cl
	if cl != 0 {
		r = B
		s = C
		t = D
		u = E
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	r = B
	s = C
	t = D
	u = E
r:
	if t == 0 {
		o = r
		v = s
		p = u
		goto i
	}
	cm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cm {
		o = r
		v = s
		p = u
		goto i
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cn
	if cn != 0 {
		o = r
		v = s
		p = u
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = r
	v = s
	p = u
	goto i
s:
	ch = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ch {
		goto B
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ci
	if ci != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	cj = m.G1
	Fn8063(m, cj+79758, aS, cj+1558)
	a = m.M
	aT = 0
	if al == aT {
		r = b
		s = aj
		t = ak
		u = aT
		goto r
	}
	B = b
	C = aj
	D = ak
	E = aT
	F = al
	goto q
C:
	if 1073741823 < ay {
		n = Y
		goto p
	}
	bd = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		n = Y
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = Y
	goto p
ah:
	bb = m.Env.PyNumber_Long(m, j)
	a = m.M
	if bb != 0 {
		goto am
	}
	bc = 0
	aS = 696
	S = j
	aj = c
	ak = bc
	al = bc
	goto s
ai:
	ba = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	ay = ba
	Y = j
	goto C
am:
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = cV
	Y = bb
	goto C
aj:
	cZ = m.Env.PyObject_GetAttr(m, e, be)
	a = m.M
	k = cZ
	goto ak
al:
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c1 = m.G34
	if c0 != c1 {
		goto an
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if bg <= 1073741823 {
		goto ao
	}
	d = k
t:
	c3 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[143])))
	c4 = m.G5
	if q == c4 {
		goto D
	}
	if c == q {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = m.G33
	if bk != c5 {
		goto ap
	}
	c6 = Fn8318(m, c, q)
	a = m.M
	aG = c6
aq:
	if 0 <= aG {
		bt = aG
		goto E
	}
	f = c
	g = 698
	h = d
	goto a
k:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	f = ag
	g = ah
	h = ai
	goto a
F:
	ce = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ce {
		f = c
		g = ad
		h = ae
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cf
	if cf != 0 {
		f = c
		g = ad
		h = ae
		goto a
	}
	af = ac
	ag = c
	ah = ad
	ai = ae
	goto k
G:
	if 1073741823 < az {
		d = Z
		goto t
	}
	bj = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		d = Z
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = Z
	goto t
an:
	bi = m.Env.PyNumber_Long(m, k)
	a = m.M
	if bi != 0 {
		goto ar
	}
	ac = k
	ad = 697
	ae = 0
	goto F
ao:
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	az = bh
	Z = k
	goto G
ar:
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	az = c2
	Z = bi
	goto G
c:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b1 {
		goto H
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if P == 0 {
		goto as
	}
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b3
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dG
	b4 = 700
	dH = m.G29
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	Q = Fn8056(m, dI, b+60, -2147483647)
	a = m.M
	if Q == b3 {
		f = c
		g = b4
		h = d
		goto a
	}
	aR = 0
	Fn8097(m, Q, aR, aR, aR)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b5 {
		f = c
		g = b4
		h = d
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b6
	b7 = 700
	if b6 == 0 {
		af = Q
		ag = c
		ah = b7
		ai = d
		goto k
	}
	f = c
	g = b7
	h = d
	goto a
l:
	P = base.B2i32(0 < ab)
	goto c
u:
	if O == 0 {
		P = aH
		goto c
	}
	if J&2 != 0 {
		goto at
	}
	b0 = O
au:
	ab = b0
	goto l
v:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto I
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	A = Fn8362(m, d, i)
	a = m.M
	if A != 0 {
		goto av
	}
	f = i
	g = 704
	h = d
	goto a
d:
	if z != 0 {
		i = z
		goto v
	}
	f = c
	g = 703
	h = d
	goto a
aw:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bE != 0 {
		goto ax
	}
	bH = bG
ay:
	dy = m.Env.PyLong_FromLong(m, bH+1)
	a = m.M
	z = dy
	goto d
az:
	dw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = dw - dx
	goto u
aA:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dm = m.G34
	dn = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[145])))
	if bC != dm {
		goto aB
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aP&1 == 0 {
		goto aC
	}
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bD {
		i = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bD + 1
	i = y
	goto v
j:
	l = Fn8362(m, n, c)
	a = m.M
	if l != 0 {
		goto aD
	}
	f = c
	g = 699
	h = d
	goto a
E:
	if bt == 0 {
		goto aA
	}
	goto j
m:
	bt = int32(uint32(aa^-1) >> 31)
	goto E
w:
	if I == 0 {
		goto j
	}
	if G&2 != 0 {
		goto aE
	}
	bs = I
aF:
	aa = bs
	goto m
aG:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	I = dc - dd
	goto w
D:
	da = m.Env.PyObject_RichCompare(m, c, q, int32(5))
	a = m.M
	db = Fn8277(m, da)
	a = m.M
	aG = db
	goto aq
ap:
	c7 = m.G34
	if bk != c7 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if G != aA {
		goto aH
	}
	H = int32(uint32(G) >> 3)
aI:
	if H == 0 {
		goto j
	}
	if H == 1 {
		goto aG
	}
	bq = H<<2 + 8
	aC = c + bq
	aD = H
	aE = q + bq
aJ:
	c8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	c9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = c8 - c9
	if uint32(aD) < 2 {
		I = aF
		goto w
	}
	br = -4
	if aF == 0 {
		aC = aC + br
		aD = aD + -1
		aE = aE + br
		goto aJ
	}
	I = aF
	goto w
aH:
	bl = 3
	aB = G & bl
	bm = aA & bl
	if !(uint32(aB) <= uint32(bm)) {
		aa = -1
		goto m
	}
	if !(uint32(bm) <= uint32(aB)) {
		aa = 1
		goto m
	}
	bn = 3
	bo = int32(uint32(G) >> (uint(bn) % 32))
	bp = (bo - int32(uint32(aA)>>(uint(bn)%32))) * (1 - aB)
	if bp != 0 {
		aa = bp
		goto m
	}
	H = bo
	goto aI
aE:
	bs = 0 - I
	goto aF
aD:
	de = m.G5
	if d == de {
		goto J
	}
	aH = 0
	if l == d {
		P = aH
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	df = m.G33
	if bu != df {
		goto aK
	}
	dg = Fn8296(m, l, d)
	a = m.M
	aO = dg
aL:
	if 0 <= aO {
		P = aO
		goto c
	}
	aS = 699
	S = l
	aj = c
	ak = d
	al = n
	goto s
J:
	dk = m.Env.PyObject_RichCompare(m, l, d, int32(4))
	a = m.M
	dl = Fn8277(m, dk)
	a = m.M
	aO = dl
	goto aL
aK:
	dh = m.G34
	if bu != dh {
		goto J
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J != aI {
		goto aM
	}
	K = int32(uint32(J) >> 3)
aN:
	if K == 0 {
		P = aH
		goto c
	}
	if K == 1 {
		goto az
	}
	bA = K<<2 + 8
	aK = K
	aL = l + bA
	aM = d + bA
aO:
	di = *(*int32)(unsafe.Add(a, uint32(aL)))
	dj = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = di - dj
	if uint32(aK) < 2 {
		O = aN
		goto u
	}
	bB = -4
	if aN == 0 {
		aK = aK + -1
		aL = aL + bB
		aM = aM + bB
		goto aO
	}
	O = aN
	goto u
aM:
	bv = 3
	aJ = J & bv
	bw = aI & bv
	if !(uint32(aJ) <= uint32(bw)) {
		ab = -1
		goto l
	}
	if !(uint32(bw) <= uint32(aJ)) {
		ab = 1
		goto l
	}
	bx = 3
	by = int32(uint32(J) >> (uint(bx) % 32))
	bz = (by - int32(uint32(aI)>>(uint(bx)%32))) * (1 - aJ)
	if bz != 0 {
		ab = bz
		goto l
	}
	K = by
	goto aN
aB:
	dt = m.G33
	if bC != dt {
		goto aP
	}
	dR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	du = m.Env.PyFloat_FromDouble(m, base.F64_add(dR, float64(1)))
	a = m.M
	z = du
	goto d
aC:
	bE = aP & 2
	bF = int32(uint32(aP) >> 3)
	if bF == 1 {
		goto aw
	}
	if bF != 2 {
		goto aQ
	}
	dP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	dQ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	cz = dP<<30 | dQ
	if bE != 0 {
		goto aR
	}
	cA = cz
aS:
	do = m.Env.PyLong_FromLongLong(m, cA+1)
	a = m.M
	z = do
	goto d
aQ:
	dp = m.G34
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+48))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	z = ds
	goto d
aR:
	cA = 0 - cz
	goto aS
aP:
	dv = m.Env.PyNumber_InPlaceAdd(m, c, y)
	a = m.M
	z = dv
	goto d
ax:
	bH = 0 - bG
	goto ay
av:
	bK = Fn8332(m, A, n)
	a = m.M
	if !(0 <= bK) {
		aS = 704
		S = A
		aj = i
		ak = d
		al = n
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bL {
		goto K
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bM
	if bM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	if bK == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dA
	bN = 705
	dB = m.G29
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	L = Fn8056(m, dC, b+60, -2147483647)
	a = m.M
	if L != 0 {
		goto aU
	}
	f = i
	g = bN
	h = d
	goto a
aV:
	bY = bO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	bZ = 705
	if bY != 0 {
		f = i
		g = bZ
		h = d
		goto a
	}
	af = L
	ag = i
	ah = bZ
	ai = d
	goto k
aT:
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bP + 1
aW:
	N = Fn8362(m, d, i)
	a = m.M
	if N == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	bQ = m.Env.PyObject_VectorcallMethod(m, dE, b+56, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto L
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto M
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
M:
	if bQ == 0 {
		goto N
	}
	B = b
	C = i
	D = d
	E = bQ
	F = n
	goto q
aU:
	aQ = 0
	Fn8097(m, L, aQ, aQ, aQ)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(L)))
	if bO <= 1073741823 {
		goto aV
	}
	f = i
	g = bN
	h = d
	goto a
aY:
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	bX = 706
	if bW == 0 {
		af = e
		ag = i
		ah = bX
		ai = d
		goto k
	}
	f = i
	g = bX
	h = d
	goto a
N:
	f = i
	g = 706
	h = d
	goto a
aX:
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if bV <= 1073741823 {
		goto aY
	}
	goto N
at:
	b0 = 0 - O
	goto au
as:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b8 + 1
aZ:
	R = Fn8362(m, n, c)
	a = m.M
	if R == 0 {
		ac = e
		ad = 701
		ae = d
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	b9 = m.Env.PyObject_VectorcallMethod(m, dK, b+56, int32(-2147483646), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto O
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cc {
		goto P
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cd
	if cd != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	if b9 != 0 {
		B = b
		C = c
		D = d
		E = b9
		F = n
		goto q
	}
	f = c
	g = 701
	h = d
	goto a
}
func Fn8585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b0, b, g, v, b1, E, R, S, ap, b2, b3, aq, b4, ar, b5 int32
	var as, T, at, b6, au, b7, av, U, aw, b8, ax, b9, ay, V, az, ca int32
	var aA, cb, aB, W, aC, cc, aD, cd, aE, X, aF, ce, aG, cf, aH, Y int32
	var aI, cg, aJ, ch, aK, Z, aL, ci, aM, cj, aN, aa, aO, ck, aP, cl int32
	var aQ, ab, cm, F, cn, co, cp, ac, aR, cq, aS, cr, cs, ct, w, cu int32
	var aT, cv, aU, cw, cx, cy, x, cz, aV, aW, cA, aX, cB, cC, aY, ad int32
	var cD, cE, cF, cG, aZ, cH, ae, af, G, o, h, p, q, r, H, s int32
	var I, J, a0, a1, cI, cJ, cK, cL, K, cM, cN, cO, L, ag, N, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, cP, cQ, cR, cS, ba, bb, cT, cU, cV int32
	var cW, bc, bd, cX, cY, cZ, c0, be, bf, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, bg, c9, da, bh, db, dc, dd, de, t, df, bi, dg, bj, dh, di int32
	var n, dj, bk, bl, dk, dl, ah, ai, bm, bn, bo, bp, y, bq, br, aj int32
	var bs, bt, bu, bv, bw, dm, ak, dn, z, bx, by, do, dp, dq, dr, ds int32
	var bz, al, dt, bA, du, bB, dv, d, c, u, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, am, dU, dV, dW, dX, dY, dZ, bC, d0, d1, l, bD, bE, bF int32
	var d2, d3, bG, bH, an, bI, bJ, bK, O, bL, bM, i, j, k, bN, bO int32
	var bP, bQ, bR, e, f, bS, A, B, bT, bU, ao, P, bV, bW, bX, bY int32
	var bZ, C int32
	var D, d4, d5, d6, d7, d8 int64
	_, _ = cp, cO
	Q = 0
	b0 = m.G0
	b = b0 - 160
	m.G0 = b
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == Q {
		C = Q
		goto d
	}
	v = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b1
	d4 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d8
	if l3 == 0 {
		goto l
	}
	E = 0
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < E {
		L = E
		goto e
	}
	if R == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 17607
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 95378
	cM = m.G10
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, K+94797, b)
	a = m.M
	L = 0
e:
	ag = L
J:
	N = *(*int32)(unsafe.Add(a, uint32(b+112+ag)))
	if N == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a2 {
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a3
	if a3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
f:
	a4 = ag + 4
	if a4 == 40 {
		goto K
	}
	ag = a4
	goto J
d:
	m.G0 = b + 160
	return C
g:
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bT {
		goto n
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bU
	if bU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	ao = 0
L:
	P = *(*int32)(unsafe.Add(a, uint32(b+112+ao)))
	if P == 0 {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	bX = ao + 4
	if bX != 40 {
		ao = bX
		goto L
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		C = B
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		C = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	C = B
	goto d
a:
	bS = m.G1
	Fn8530(m, bS+17527, e, bS+3810)
	a = m.M
	A = f
	B = 0
	goto g
o:
	if a9 != 0 {
		goto c
	}
	cP = m.G12
	if q == cP {
		goto p
	}
	cQ = m.G11
	if q == cQ {
		goto p
	}
	cR = m.G5
	if q != cR {
		goto M
	}
p:
	cS = m.G12
	bb = base.B2i32(q == cS)
N:
	if bb == 0 {
		goto c
	}
	cT = m.G12
	if r == cT {
		goto q
	}
	cU = m.G11
	if r == cU {
		goto q
	}
	cV = m.G5
	if r != cV {
		goto O
	}
q:
	cW = m.G12
	bd = base.B2i32(r == cW)
P:
	if bd == 0 {
		goto c
	}
	cX = m.G12
	if p == cX {
		goto r
	}
	cY = m.G11
	if p == cY {
		goto r
	}
	cZ = m.G5
	if p != cZ {
		goto Q
	}
r:
	c0 = m.G12
	bf = base.B2i32(p == c0)
R:
	c1 = m.G5
	if J != c1 {
		goto c
	}
	c2 = m.G5
	if I != c2 {
		goto c
	}
	c3 = m.G5
	if H != c3 {
		goto c
	}
	c4 = m.G5
	if h != c4 {
		goto c
	}
	if bf == 0 {
		goto c
	}
	c5 = m.G12
	if s == c5 {
		goto s
	}
	c6 = m.G11
	if s == c6 {
		goto s
	}
	c7 = m.G5
	if s != c7 {
		goto S
	}
s:
	c8 = m.G12
	bh = base.B2i32(s == c8)
T:
	if bh != 0 {
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if db != 0 {
		goto i
	}
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[153])))
	de = m.G5
	t = Fn8527(m, dd)
	a = m.M
	if t != 0 {
		goto U
	}
	e = 234
	f = de
	goto a
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto t
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	a8 = m.G1
	Fn8530(m, a8+17527, 184, a8+3810)
	a = m.M
	C = Q
	goto d
V:
	a5 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= a5 {
		a9 = a5
		goto o
	}
	e = 230
	f = h
	goto a
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a1 + 1
W:
	cI = m.G12
	if o == cI {
		goto u
	}
	cJ = m.G11
	if o == cJ {
		goto u
	}
	cK = m.G5
	if o != cK {
		goto V
	}
u:
	cL = m.G12
	a9 = base.B2i32(o == cL)
	goto o
l:
	if l2 != 1 {
		goto I
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aR {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	cq = m.G11
	aS = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aS {
		goto Y
	}
	cr = m.G11
	*(*int32)(unsafe.Add(a, uint32(cr))) = aS + 1
Y:
	cs = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	ct = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(ct)))
	if w < 1073741824 {
		goto Z
	}
	cu = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cu
aa:
	cv = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cv
v:
	cx = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cx
	cy = m.G5
	x = *(*int32)(unsafe.Add(a, uint32(cy)))
	if x < 1073741824 {
		goto ab
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cz
ac:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aW
	cA = *(*int32)(unsafe.Add(a, uint32(aW)))
	ad = cA
ad:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cD
	if 1073741823 < ad {
		goto w
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = ad + 1
w:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cF
	cG = m.G11
	aZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aZ {
		goto ae
	}
	cH = m.G11
	*(*int32)(unsafe.Add(a, uint32(cH))) = aZ + 1
ae:
	ae = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ae
	af = m.G12
	G = m.G5
	o = ae
	h = G
	p = af
	q = af
	r = af
	H = G
	s = ae
	I = G
	J = G
	goto j
m:
	b2 = m.G1
	b3 = Fn8570(m, l3, l1+l2<<2, b+64, g, b+112, l2, R, b2+17607, 1)
	a = m.M
	if b3 < 0 {
		L = E
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aq != 0 {
		T = aq
		goto af
	}
	b4 = m.G11
	ar = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ar {
		goto ag
	}
	b5 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b5))) = ar + 1
ag:
	as = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	T = as
af:
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at != 0 {
		U = at
		goto ah
	}
	b6 = m.G12
	au = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < au {
		goto ai
	}
	b7 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b7))) = au + 1
ai:
	av = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	U = av
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aw != 0 {
		V = aw
		goto aj
	}
	b8 = m.G12
	ax = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ax {
		goto ak
	}
	b9 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b9))) = ax + 1
ak:
	ay = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	V = ay
aj:
	az = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if az != 0 {
		W = az
		goto al
	}
	ca = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aA {
		goto am
	}
	cb = m.G12
	*(*int32)(unsafe.Add(a, uint32(cb))) = aA + 1
am:
	aB = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aB
	W = aB
al:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aC != 0 {
		X = aC
		goto an
	}
	cc = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aD {
		goto ao
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = aD + 1
ao:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	X = aE
an:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aF != 0 {
		Y = aF
		goto ap
	}
	ce = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aG {
		goto aq
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = aG + 1
aq:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	Y = aH
ap:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aI != 0 {
		Z = aI
		goto ar
	}
	cg = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aJ {
		goto as
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = aJ + 1
as:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aK
	Z = aK
ar:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aL != 0 {
		aa = aL
		goto at
	}
	ci = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aM {
		goto au
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = aM + 1
au:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	aa = aN
at:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aO != 0 {
		ab = aO
		goto av
	}
	ck = m.G11
	aP = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aP {
		goto aw
	}
	cl = m.G11
	*(*int32)(unsafe.Add(a, uint32(cl))) = aP + 1
aw:
	aQ = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aQ
	ab = aQ
av:
	if l2 != 0 {
		o = T
		h = X
		p = W
		q = U
		r = V
		H = Y
		s = ab
		I = Z
		J = aa
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cm != 0 {
		o = T
		h = X
		p = W
		q = U
		r = V
		H = Y
		s = ab
		I = Z
		J = aa
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 17607
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 95378
	cn = m.G10
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, F+94797, b+32)
	a = m.M
	L = E
	goto e
H:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	goto m
ay:
	aU = m.G12
	*(*int32)(unsafe.Add(a, uint32(aU))) = w + 2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	if 1073741821 < w {
		goto v
	}
	cw = m.G12
	*(*int32)(unsafe.Add(a, uint32(cw))) = w + 3
	goto v
Z:
	aT = m.G12
	*(*int32)(unsafe.Add(a, uint32(aT))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
	if w != 1073741823 {
		goto ay
	}
	goto aa
az:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = x + 2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aX
	if x < 1073741822 {
		goto aA
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cB
	goto w
ab:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	if x != 1073741823 {
		goto az
	}
	goto ac
aA:
	cC = m.G5
	aY = x + 3
	*(*int32)(unsafe.Add(a, uint32(cC))) = aY
	ad = aY
	goto ad
x:
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	e = bP
	f = bQ
	goto a
b:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		e = i
		f = j
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bO
	if bO != 0 {
		e = i
		f = j
		goto a
	}
	bP = i
	bQ = j
	bR = k
	goto x
y:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto aB
	}
	e = 238
	f = d
	goto a
i:
	bw = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[154])))
	ak = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[155])))
	dn = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dm, ak, dn)
	a = m.M
	if z == 0 {
		goto aC
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		al = z
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bx + 1
	al = z
z:
	dt = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < bA {
		goto A
	}
	du = m.G5
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = bB
	if bB != 0 {
		goto A
	}
	dv = m.G5
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
A:
	d = al
	goto y
c:
	da = m.G5
	if h != da {
		d = h
		goto y
	}
	goto i
M:
	ba = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= ba {
		bb = ba
		goto N
	}
	e = 230
	f = h
	goto a
O:
	bc = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= bc {
		bd = bc
		goto P
	}
	e = 231
	f = h
	goto a
Q:
	be = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= be {
		bf = be
		goto R
	}
	e = 231
	f = h
	goto a
S:
	bg = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	c9 = m.G5
	if 0 <= bg {
		bh = bg
		goto T
	}
	e = 233
	f = c9
	goto a
U:
	df = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[156])))
	dg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bj == 0 {
		goto aD
	}
	dh = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, t, bi)
	a = m.M
	n = dh
aE:
	dj = m.G5
	if n != 0 {
		goto aF
	}
	i = 234
	j = dj
	k = t
	goto b
aD:
	di = m.Env.PyObject_GetAttr(m, t, bi)
	a = m.M
	n = di
	goto aE
aF:
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bk {
		goto B
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	dk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dl = m.G21
	if dk == dl {
		goto aG
	}
	y = n
	bq = -2147483647
	br = b + 68
	aj = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	bs = Fn8529(m, y, br, bq, 0)
	a = m.M
	Fn8518(m, aj)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto C
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	bv = m.G5
	if bs != 0 {
		A = bv
		B = bs
		goto g
	}
	e = 234
	f = bv
	goto a
aG:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bm {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bm + 1
aI:
	bn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bn {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bn + 1
aJ:
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	y = ah
	bq = 2
	br = b + 64
	aj = ai
	goto aH
aC:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto E
	}
	do = m.G15
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.G5
	dr = m.Env.PyErr_GivenExceptionMatches(m, by, dp)
	a = m.M
	if dr != 0 {
		goto aK
	}
	e = 236
	f = dq
	goto a
E:
	ds = m.G5
	bz = Fn8532(m, ak)
	a = m.M
	if bz != 0 {
		al = bz
		goto z
	}
	e = 236
	f = ds
	goto a
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
aB:
	u = 238
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[157])))
	dy = m.Env.PyDict_SetItem(m, c, dx, o)
	a = m.M
	if dy < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[158])))
	dB = m.Env.PyDict_SetItem(m, c, dA, q)
	a = m.M
	if dB < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[159])))
	dE = m.Env.PyDict_SetItem(m, c, dD, r)
	a = m.M
	if dE < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[160])))
	dH = m.Env.PyDict_SetItem(m, c, dG, p)
	a = m.M
	if dH < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[161])))
	dK = m.Env.PyDict_SetItem(m, c, dJ, H)
	a = m.M
	if dK < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[162])))
	dN = m.Env.PyDict_SetItem(m, c, dM, I)
	a = m.M
	if dN < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[163])))
	dQ = m.Env.PyDict_SetItem(m, c, dP, J)
	a = m.M
	if dQ < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[164])))
	dT = m.Env.PyDict_SetItem(m, c, dS, s)
	a = m.M
	if dT < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(am)+84))
	dV = m.G32
	if am == dV {
		goto F
	}
	if dU&536870912 != 0 {
		goto F
	}
	dW = m.G32
	dX = m.Env.PyType_IsSubtype(m, am, dW)
	a = m.M
	if dX == 0 {
		goto aL
	}
F:
	dY = Fn8571(m, c, g)
	a = m.M
	bC = dY
aM:
	if 0 <= bC {
		goto aN
	}
	O = 241
aO:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		e = O
		f = d
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		e = O
		f = d
		goto a
	}
	bP = O
	bQ = d
	bR = c
	goto x
aL:
	dZ = Fn8572(m, c, g)
	a = m.M
	bC = dZ
	goto aM
aN:
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[165])))
	l = Fn8573(m, d, d1, c)
	a = m.M
	if l == 0 {
		O = 237
		goto aO
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto G
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bF + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	bG = m.Env.PyObject_VectorcallMethod(m, d3, b+64, int32(-2147483646), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto k
	}
	an = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		bJ = an
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI
aQ:
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if bG != 0 {
		A = d
		B = bG
		goto g
	}
	e = 241
	f = d
	goto a
}
func Fn9138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ci, b, ab, cj, ac, ad, as, ae, at, af, au, ag, av, ck, cl, aw int32
	var cm, ax, cn, ay, A, co, ah, cp, ai, cq, H, az, aj, ak, aA, al int32
	var aB, am, aC, cr, aD, cs, aE, B, ct, aF, aG, cu, cv, cw, l, cx int32
	var x, y, d, cy, cz, cA, aH, aI, aJ, aK, aL, cB, cC, aM, o, aN int32
	var aO, cD, cE, cF, cG, aP, aQ, aR, aS, aT, aU, cH, cI, z, aV, cJ int32
	var cK, e, C, aW, aX, k, aY, cL, cM, cN, cO, aZ, cP, a0, an, cQ int32
	var cR, a1, cS, cT, cU, cV, a2, I, a3, a4, a5, a6, c, cW, cX, cY int32
	var cZ, a7, a8, a9, ba, bb, bc, bd, c0, be, c1, bf, c2, c3, p, bg int32
	var bh, bi, bj, c4, c5, c6, c7, t, bk, bl, c8, bm, bn, c9, bo, da int32
	var bp, db, dc, n, bq, J, br, bs, bt, bu, dd, de, df, dg, i, K int32
	var bv, bw, D, dh, di, j, bx, by, bz, bA, bB, bC, bD, dj, dk, bE int32
	var L, bF, dl, dm, dn, do, N, bG, bH, bI, bJ, bK, bL, bM, E, O int32
	var F, bN, bO, P, bP, bQ, q, r, s, bR, bS, bT, ao, ap, aq, Q int32
	var R, bU, f, g, h, bV, u, v, w, bW, bX, bY, bZ, S, b0, b1 int32
	var T, b2, b3, U, b4, b5, V, b6, b7, ar, W, dp, dq, dr, X, b8 int32
	var b9, Y, ca, cb, Z, cc, cd, aa, ce, cf, cg, G int32
	var ch, ds, dt int64
	_, _, _ = ct, cw, dr
	ci = m.G0
	b = ci - 112
	m.G0 = b
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ch
	ab = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cj
	ds = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dt
	if l3 == 0 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto j
	}
	if ac == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 55365
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 24961
	ct = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto Y
	}
	aF = B + 7248
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	if l2 < 3 {
		goto aa
	}
	aG = 4
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	cu = m.G10
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, B+94797, b)
	a = m.M
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Y == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ca {
		goto k
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb
	if cb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z == 0 {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cc {
		goto l
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cd
	if cd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa == 0 {
		goto m
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ce {
		goto m
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cf
	if cf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
m:
	cg = m.G1
	Fn9023(m, cg+55345, 89, cg+2340)
	a = m.M
	G = 0
f:
	m.G0 = b + 112
	return G
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if X == 0 {
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b8 {
		goto e
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b9
	if b9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 55365
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 24961
	dp = m.G10
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, W+94797, b+32)
	a = m.M
	goto j
c:
	cx = m.G12
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cx == d {
		goto A
	}
	cy = m.G11
	if d == cy {
		goto A
	}
	cz = m.G5
	if d != cz {
		goto ac
	}
A:
	cA = m.G12
	aJ = base.B2i32(d == cA)
ad:
	if aJ != 0 {
		goto ae
	}
	c = 0
g:
	cW = m.G12
	if x == cW {
		goto B
	}
	cX = m.G11
	if x == cX {
		goto B
	}
	cY = m.G5
	if x != cY {
		goto af
	}
B:
	cZ = m.G12
	a9 = base.B2i32(x == cZ)
ag:
	if a9 != 0 {
		goto ah
	}
	ba = 0
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		u = bb
		v = ba
		w = c
		goto h
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	u = bd
	v = ba
	w = c
h:
	if w == 0 {
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	if v == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if S == 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		goto q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b1
	if b1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if T == 0 {
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b2 {
		goto r
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b3
	if b3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
r:
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U == 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		goto s
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b5
	if b5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V == 0 {
		G = u
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b6 {
		G = u
		goto f
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b7
	if b7 != 0 {
		G = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	G = u
	goto f
v:
	switch l2 + -3 {
	case 0:
		aj = 0
		goto C
	case 1:
		goto ai
	default:
		goto X
	}
w:
	ck = m.G1
	cl = Fn9127(m, l3, l1+l2<<2, b+64, b+96, l2, ac, ck+55365)
	a = m.M
	if cl < 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw != 0 {
		A = aw
		goto aj
	}
	cm = m.G12
	ax = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ax {
		goto ak
	}
	cn = m.G12
	*(*int32)(unsafe.Add(a, uint32(cn))) = ax + 1
ak:
	ay = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	A = ay
aj:
	if 2 < uint32(l2) {
		l = A
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if co != 0 {
		goto al
	}
	ar = l2
	goto n
x:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < av {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = av + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	goto w
y:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < au {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = au + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	goto x
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < at {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = at + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	goto y
W:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < as {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = as + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	goto z
al:
	ah = l2 + 1
	if ah == 3 {
		l = A
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b+96+ah<<2)))
	if cp == 0 {
		ar = ah
		goto n
	}
	ai = l2 + 2
	if ai == 3 {
		l = A
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b+96+ai<<2)))
	if cq == 0 {
		ar = ai
		goto n
	}
	l = A
	goto c
C:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aA {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aA + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aB {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aB + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aC {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aC + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	if aj != 0 {
		l = aj
		goto c
	}
	cr = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aD {
		goto at
	}
	cs = m.G12
	*(*int32)(unsafe.Add(a, uint32(cs))) = aD + 1
at:
	aE = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	l = aE
	goto c
ai:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < az {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = az + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	aj = H
	goto C
Y:
	aF = B + 7675
	goto Z
aa:
	aG = 3
	goto ab
a:
	bV = m.G1
	Fn9023(m, bV+55345, h, bV+2340)
	a = m.M
	u = 0
	v = f
	w = g
	goto h
D:
	f = bU
	g = 0
	h = 103
	goto a
ac:
	aH = 0
	aI = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aI < aH {
		bU = aH
		goto D
	}
	aJ = aI
	goto ad
i:
	f = 0
	g = Q
	h = R
	goto a
t:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	Q = ap
	R = aq
	goto i
b:
	bR = 0
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		f = bR
		g = r
		h = s
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		f = bR
		g = r
		h = s
		goto a
	}
	ao = q
	ap = r
	aq = s
	goto t
ae:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aK + 1
av:
	aL = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aM = 0
	o = m.Env.PyObject_VectorcallMethod(m, cC, b+64, int32(-2147483646), aM)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	if o == 0 {
		bU = aM
		goto D
	}
	cD = m.G12
	if o == cD {
		goto F
	}
	cE = m.G11
	if o == cE {
		goto F
	}
	cF = m.G5
	if o != cF {
		goto aw
	}
F:
	cG = m.G12
	aR = base.B2i32(o == cG)
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto G
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	if aR == 0 {
		goto ay
	}
	c = 0
	goto g
aw:
	aP = 0
	aQ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if aP <= aQ {
		aR = aQ
		goto ax
	}
	q = o
	r = aP
	s = 103
	goto b
ay:
	aU = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[172])))
	z = Fn9019(m, cI, b+64, 1)
	a = m.M
	if z == 0 {
		aV = 0
		f = aV
		g = aV
		h = 104
		goto a
	}
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[171])))
	e = Fn9021(m, z, cK)
	a = m.M
	if e == 0 {
		q = z
		r = 0
		s = 104
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
	if C == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto H
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		Q = e
		R = 110
		goto i
	}
	aY = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[173])))
	cM = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[174])))
	cN = m.Env.PyDict_SetItem(m, k, cL, cM)
	a = m.M
	if !(0 <= cN) {
		q = k
		r = e
		s = 110
		goto b
	}
	cO = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[175])))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cP)+64))
	if a0 == 0 {
		goto az
	}
	an = 106
	cQ = m.G1
	cR = m.Env.Py_EnterRecursiveCall(m, cQ+12646)
	a = m.M
	if cR != 0 {
		q = k
		r = e
		s = an
		goto b
	}
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, e, aZ, k)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		I = a1
		goto I
	}
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS != 0 {
		q = k
		r = e
		s = an
		goto b
	}
	cT = m.G1
	cU = m.G14
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	m.Env.PyErr_SetString(m, cV, cT+45831)
	a = m.M
	q = k
	r = e
	s = an
	goto b
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a5 {
		c = e
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a6
	if a6 != 0 {
		c = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = e
	goto g
az:
	a2 = m.Env.PyObject_Call(m, e, aZ, k)
	a = m.M
	if a2 != 0 {
		I = a2
		goto I
	}
	q = k
	r = e
	s = 106
	goto b
af:
	a7 = 0
	a8 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if a7 <= a8 {
		a9 = a8
		goto ag
	}
	f = a7
	g = c
	h = 113
	goto a
ah:
	c0 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[176])))
	c1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if bf == 0 {
		goto aA
	}
	c2 = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, y, be)
	a = m.M
	p = c2
aB:
	if p != 0 {
		goto aC
	}
	Q = c
	R = 115
	goto i
aA:
	c3 = m.Env.PyObject_GetAttr(m, y, be)
	a = m.M
	p = c3
	goto aB
aC:
	bg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+52))
	bi = *(*int32)(unsafe.Add(a, uint32(bg)+56))
	if bi == 0 {
		goto K
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if bj == 0 {
		goto K
	}
	c4 = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, p, l)
	a = m.M
	t = c4
L:
	if t != 0 {
		goto aD
	}
	E = 0
	O = p
	F = 115
aE:
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		goto M
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bO
	if bO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	P = 0
	if E == P {
		f = P
		g = c
		h = F
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bP {
		f = P
		g = c
		h = F
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bQ
	if bQ == 0 {
		ao = E
		ap = c
		aq = F
		goto t
	}
	f = P
	g = c
	h = F
	goto a
K:
	if bh == 0 {
		goto aF
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if c5 != 0 {
		c6 = Fn9139(m, p, l)
		a = m.M
		t = c6
		goto L
	}
aF:
	c7 = Fn9140(m, p, l)
	a = m.M
	t = c7
	goto L
aD:
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		goto N
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	if bl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	c8 = m.Env.PyObject_SetItem(m, t, d, x)
	a = m.M
	if !(0 <= c8) {
		q = t
		r = c
		s = 115
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bm {
		goto O
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bn
	if bn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	c9 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[177])))
	da = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bp == 0 {
		goto aG
	}
	db = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, y, bo)
	a = m.M
	n = db
aH:
	bq = 116
	J = 0
	if n == J {
		f = J
		g = c
		h = bq
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+52))
	bt = *(*int32)(unsafe.Add(a, uint32(br)+56))
	if bt == 0 {
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if bu == 0 {
		goto P
	}
	dd = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, n, l)
	a = m.M
	i = dd
Q:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if i == 0 {
		goto aI
	}
	if 1073741823 < K {
		goto R
	}
	bv = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bw + 1
aJ:
	D = m.Env.PyList_New(m, int32(0))
	a = m.M
	if D != 0 {
		goto aK
	}
	E = i
	O = i
	F = 116
	goto aE
aG:
	dc = m.Env.PyObject_GetAttr(m, y, bo)
	a = m.M
	n = dc
	goto aH
P:
	if bs == 0 {
		goto aL
	}
	de = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if de != 0 {
		df = Fn9139(m, n, l)
		a = m.M
		i = df
		goto Q
	}
aL:
	dg = Fn9140(m, n, l)
	a = m.M
	i = dg
	goto Q
aI:
	if 1073741823 < K {
		f = J
		g = c
		h = bq
		goto a
	}
	bL = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	bM = 116
	if bL != 0 {
		f = J
		g = c
		h = bM
		goto a
	}
	ao = n
	ap = c
	aq = bM
	goto t
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	j = m.Env.PyObject_VectorcallMethod(m, di, b+64, int32(-2147483645), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto S
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto T
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto U
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bC
	if bC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	if j == 0 {
		Q = c
		R = 116
		goto i
	}
	bD = m.Env.PySequence_Contains(m, j, d)
	a = m.M
	if !(0 <= bD) {
		f = j
		g = c
		h = 117
		goto a
	}
	if bD != 0 {
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dk = m.G30
	if dj != dk {
		goto aM
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bE <= L {
		goto V
	}
	if L <= bE>>1 {
		goto V
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bF + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = L + 1
	dl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(dl+L<<2))) = d
d:
	bI = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
		u = bI
		v = j
		w = c
		goto h
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ + 1
	u = bK
	v = j
	w = c
	goto h
aM:
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	N = m.Env.PyObject_VectorcallMethod(m, do, b+64, int32(-2147483646), int32(0))
	a = m.M
	if N != 0 {
		goto aO
	}
	f = j
	g = c
	h = 118
	goto a
V:
	dm = m.Env.PyList_Append(m, j, d)
	a = m.M
	if 0 <= dm {
		goto d
	}
	f = j
	g = c
	h = 118
	goto a
aO:
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto d
}
func Fn9165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b5, b, c, b6, b7, ap, b8, b9, ca, cb, U, aq, cc, cd, ar int32
	var as, at, au, av, aw, ax, ay, V, A, B, C, ce, W, q, cf, az int32
	var X, aA, Y, aB, cg, g, d, e, aC, aD, ch, Z, ci, D, aE, aF int32
	var cj, ck, cl, aG, h, cm, aH, cn, aI, co, cp, f, aJ, aK, cq, cr int32
	var v, w, aL, aM, aa, ab, aN, aO, l, E, r, F, ac, aP, aQ, aR int32
	var aS, aT, aU, G, aV, aW, cs, ct, aX, cu, aY, ad, aZ, cv, a0, H int32
	var a1, a2, a3, a4, a5, a6, a7, a8, n, a9, cw, cx, x, ae, ba, bb int32
	var bc, cy, cz, cA, cB, cC, cD, cE, cF, bd, be, cG, s, af, ag, bf int32
	var bg, y, I, bh, bi, bj, J, bk, bl, bm, bn, bo, K, bp, bq, br int32
	var bs, cH, L, t, o, cI, bt, cJ, cK, cL, cM, cN, ah, bu, bv, ai int32
	var cO, bw, aj, bx, cP, cQ, ak, by, al, bz, bA, am, bB, bC, N, bD int32
	var bE, bF, O, bG, bH, bI, bJ, bK, bL, bM, bN, bO, i, z, j, k int32
	var bP, P, bQ, bR, bS, bT, bU, bV, u, Q, bW, bX, R, bY, bZ, S int32
	var b0, b1, an, cR, b2, T, ao int32
	var cS, cT, cU, b3, b4 int64
	var cV float64
	p = 0
	b5 = m.G0
	b = b5 - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch b6 {
	case 0:
		goto N
	case 1:
		goto O
	default:
		ao = p
	}
B:
	m.G0 = b + 32
	return ao
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9051(m, l0)
	a = m.M
	ao = T
	goto B
a:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Q == 0 {
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bW {
		goto f
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bX
	if bX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R == 0 {
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bY {
		goto g
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bZ
	if bZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if S == 0 {
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		goto h
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b1
	if b1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	an = 0
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cR == an {
		T = an
		goto d
	}
	b2 = m.G1
	Fn9167(m)
	a = m.M
	Fn9023(m, b2+21774, u, b2+2340)
	a = m.M
	T = an
	goto d
b:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	P = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = z
	if P == 0 {
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bQ {
		goto i
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bR
	if bR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	if j == 0 {
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bS {
		goto j
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bT
	if bT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if k == 0 {
		u = i
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		u = i
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		u = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	u = i
	goto a
C:
	V = av
	A = aw
	B = ax
	C = ay
D:
	switch V {
	case 0:
		goto P
	default:
	}
	if B == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	if A == 0 {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto l
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	if C == 0 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cw = m.G34
	cx = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[180])))
	if a9 != cw {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ae&1 == 0 {
		goto R
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		af = x
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ba + 1
	af = x
E:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	bf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	V = 0
	goto D
O:
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		goto S
	}
	i = 311
	z = as
	j = at
	k = au
	goto b
N:
	b7 = m.G5
	if l2 == b7 {
		goto T
	}
	ap = 302
	if l2 == 0 {
		u = ap
		goto a
	}
	b8 = m.G1
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	m.Env.PyErr_SetString(m, ca, b8+32934)
	a = m.M
	u = ap
	goto a
T:
	cb = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[181])))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		ar = U
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[181])))
	ar = cd
U:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	av = 0
	aw = p
	ax = p
	ay = p
	goto C
S:
	av = 1
	aw = as
	ax = at
	ay = au
	goto C
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if I == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bj
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if J == bj {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bm
	if y == bm {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if K == 0 {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto r
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cH = m.G67
	L = 306
	if bs == br {
		i = L
		z = g
		j = d
		k = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	o = *(*int32)(unsafe.Add(a, uint32(cH)))
	if t == o {
		goto s
	}
	cI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(cI)+84))
	if bt&67108864 == 0 {
		goto V
	}
	cJ = Fn9038(m, t, o)
	a = m.M
	ak = cJ
G:
	if ak == 0 {
		i = L
		z = g
		j = d
		k = e
		goto b
	}
s:
	by = m.G1
	Fn9023(m, by+21731, 306, by+2340)
	a = m.M
	Fn9024(m, l1, b+28, b+20, b+24)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
H:
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
I:
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if N == 0 {
		goto t
	}
	bD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bD {
		goto t
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bE
	if bE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = g
	if O == 0 {
		goto u
	}
	bG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bG {
		goto u
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bH
	if bH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
u:
	if d == 0 {
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto v
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	bM = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < bN {
		T = bM
		goto d
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN + 1
	T = bO
	goto d
J:
	y = 0
	goto n
W:
	V = 1
	A = g
	B = d
	C = e
	goto D
P:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	W = ce
X:
	q = *(*int32)(unsafe.Add(a, uint32(W)))
	if q == 0 {
		goto Y
	}
	cf = m.G5
	if q != cf {
		goto Z
	}
Y:
	az = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if az != 0 {
		W = az
		goto X
	}
	X = 0
	g = X
	d = X
	e = X
aa:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[182])))
	Z = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[183])))
	ci = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, ch, Z, ci)
	a = m.M
	if D == aC {
		goto ab
	}
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aE {
		h = D
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aE + 1
	h = D
K:
	cm = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[184])))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aI == 0 {
		goto ac
	}
	co = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, h, aH)
	a = m.M
	f = co
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		y = h
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto L
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	cq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cr = m.G21
	if cq == cr {
		goto ae
	}
	l = 0
	E = -2147483646
	r = f
	F = b + 12
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	cS = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = base.I64_rotl(cS, int64(32))
	ac = Fn9033(m, r, F, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	if l == 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto M
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU
	if ac == aU {
		y = aR
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	if G == 0 {
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[185])))
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = m.Env.PySequence_Contains(m, cu, ct)
	a = m.M
	if aX <= aY {
		goto af
	}
	i = 310
	z = g
	j = d
	k = e
	goto b
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aA + 1
ag:
	Y = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aB + 1
ah:
	cg = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	g = q
	d = Y
	e = cg
	goto aa
ab:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto ai
	}
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aF, ck)
	a = m.M
	if cl == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aG = Fn9040(m, Z)
	a = m.M
	if aG == 0 {
		goto J
	}
	h = aG
	goto K
ac:
	cp = m.Env.PyObject_GetAttr(m, h, aH)
	a = m.M
	f = cp
	goto ad
ae:
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aL + 1
aj:
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aM + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	aa = 3
	ab = b + 8
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		l = v
		E = aa
		r = w
		F = ab
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		l = v
		E = aa
		r = w
		F = ab
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = v
	E = aa
	r = w
	F = ab
	goto x
af:
	if aY != 0 {
		goto W
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aZ {
		a0 = ad
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aZ + 1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a0 = cv
al:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ao = a0
	goto B
am:
	u = 312
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if s == 0 {
		goto am
	}
	af = s
	goto E
an:
	bd = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bb != 0 {
		goto ao
	}
	be = bd
ap:
	cG = m.Env.PyLong_FromLong(m, be+1)
	a = m.M
	s = cG
	goto c
Q:
	cD = m.G33
	if a9 != cD {
		goto aq
	}
	cV = *(*float64)(unsafe.Add(a, uint32(n)+8))
	cE = m.Env.PyFloat_FromDouble(m, base.F64_add(cV, float64(1)))
	a = m.M
	s = cE
	goto c
R:
	bb = ae & 2
	bc = int32(uint32(ae) >> 3)
	if bc == 1 {
		goto an
	}
	if bc != 2 {
		goto ar
	}
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(n)+16)))
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(n)+12)))
	b3 = cT<<30 | cU
	if bb != 0 {
		goto as
	}
	b4 = b3
at:
	cy = m.Env.PyLong_FromLongLong(m, b4+1)
	a = m.M
	s = cy
	goto c
ar:
	cz = m.G34
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+48))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, n, x)
	a = m.M
	s = cC
	goto c
as:
	b4 = 0 - b3
	goto at
aq:
	cF = m.Env.PyNumber_InPlaceAdd(m, n, x)
	a = m.M
	s = cF
	goto c
ao:
	be = 0 - bd
	goto ap
V:
	cK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+84))
	if -1 < cL {
		goto e
	}
	if -1 < bt {
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if cM&1073741824 == 0 {
		goto e
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if cN&64 == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if ah == 0 {
		goto au
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if bu < 1 {
		i = L
		z = g
		j = d
		k = e
		goto b
	}
	bv = bu
	ai = ah + 16
av:
	cO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cO == o {
		goto s
	}
	bw = bv + -1
	if bw == 0 {
		i = L
		z = g
		j = d
		k = e
		goto b
	}
	bv = bw
	ai = ai + 4
	goto av
e:
	cQ = m.Env.PyErr_GivenExceptionMatches(m, t, o)
	a = m.M
	ak = cQ
	goto G
au:
	aj = t
aw:
	if aj == 0 {
		goto ax
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aj)+128))
	if bx != o {
		aj = bx
		goto aw
	}
	goto s
ax:
	cP = m.G18
	ak = base.B2i32(o == cP)
	goto G
}
func Fn10822(m *base.Module, l0 int32) int32 {
	a := m.M
	var b6, b, b7, as, b8, b9, ca, at, au, L, V, av, aw, ax, ay, az int32
	var aA, W, cb, cc, cd, ce, X, aB, Y, aC, cf, aD, Z, cg, aE, ch int32
	var aF, aG, aH, aI, aa, aJ, aK, ab, N, ac, ad, aL, ci, aM, aN, O int32
	var cj, P, ck, aO, aP, aQ, aR, aS, ae, Q, cl, aT, af, cm, cn, co int32
	var aU, cp, aV, D, aW, aX, aY, aZ, cq, cr, a0, cs, ct, cu, cv, ag int32
	var cw, cx, cy, cz, ah, cA, cB, a1, cC, cD, l, ai, cE, cF, cG, R int32
	var cH, cI, cJ, E, cK, h, aj, a2, a3, q, a4, r, cL, cM, cN, a5 int32
	var a6, s, cO, cP, cQ, a7, a8, t, cR, cS, cT, a9, ba, bb, bc, bd int32
	var cU, cV, p, be, cW, bf, u, cX, cY, cZ, bg, bh, bi, bj, ak, c0 int32
	var c1, c2, k, bk, bl, S, bm, v, c3, c4, c5, bn, bo, w, c6, c7 int32
	var c8, bp, bq, br, bs, al, c9, da, db, dc, bt, dd, de, F, df, dg int32
	var x, bu, bv, bw, bx, dh, di, dj, by, bz, i, bA, T, bB, dk, dl int32
	var dm, bC, bD, dn, do, dp, am, bE, dq, dr, ds, G, dt, du, dv, dw int32
	var n, dx, dy, an, bF, H, bG, dz, dA, dB, bH, bI, j, ao, bJ, dC int32
	var dD, dE, bK, dF, dG, dH, I, dI, dJ, dK, dL, o, dM, dN, ap, bL int32
	var J, bM, bN, dO, dP, dQ, bO, bP, y, bQ, bR, dR, dS, dT, bS, bT int32
	var z, A, bU, bV, K, B, C, e, f, g, bW, bX, bY, bZ, b0, c int32
	var d, dU, b1, dV, dW, aq, b2, U, dX, b3, b4, dY, dZ, d0, d1, d2 int32
	var d3, b5, ar int32
	_, _, _ = cf, dx, dM
	b6 = m.G0
	b = b6 - 256
	m.G0 = b
	b7 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[186])))
	if as == 0 {
		goto A
	}
	if as != l0 {
		goto B
	}
	ar = 0
j:
	m.G0 = b + 256
	return ar
A:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = at + 1
C:
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[186]))) = l0
	L = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[187]))) = L
	V = 0
	if L != 0 {
		goto D
	}
	c = V
	d = 1
a:
	dU = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[186])))
	if b1 == 0 {
		goto E
	}
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[187])))
	if c^1|base.B2i32(dW == 0) != 0 {
		U = b1
		goto F
	}
	aq = m.G1
	Fn10832(m, aq+42958, d, aq+3887)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[186])))
	if b2 == 0 {
		goto c
	}
	U = b2
F:
	dX = m.G1
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[186]))) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b3 {
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b4
	if b4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
c:
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[186])))
	if d3 != 0 {
		goto G
	}
	b5 = -1
H:
	ar = b5
	goto j
B:
	b8 = m.G1
	b9 = m.G6
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	m.Env.PyErr_SetString(m, ca, b8+91997)
	a = m.M
	ar = -1
	goto j
D:
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < av {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = av + 1
I:
	aw = m.G1
	ax = m.Env.PyImport_AddModuleRef(m, aw+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[188]))) = ax
	if ax == 0 {
		c = V
		d = 1
		goto a
	}
	ay = m.G1
	az = m.Env.PyImport_AddModuleRef(m, ay+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[189]))) = az
	if az == 0 {
		c = V
		d = 1
		goto a
	}
	aA = 0
	W = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[186])))
	cc = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[188])))
	cd = m.Env.PyObject_SetAttrString(m, cb, W+76223, cc)
	a = m.M
	if !(aA <= cd) {
		c = aA
		d = 1
		goto a
	}
	ce = m.G7
	X = *(*int32)(unsafe.Add(a, uint32(ce)))
	if X&-65536 == 51314688 {
		goto J
	}
	aB = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(X) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(X)>>(uint(aB)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y + 42963
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y + 49329
	aC = b + 48
	cf = m.Env.PyOS_snprintf(m, aC, int32(200), Y+66380, b+aB)
	a = m.M
	aD = 1
	Z = 0
	cg = m.Env.PyErr_WarnEx(m, Z, aC, aD)
	a = m.M
	if cg < Z {
		c = Z
		d = aD
		goto a
	}
J:
	aE = 0
	ch = m.G1
	aF = m.Env.PyTuple_New(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[190]))) = aF
	if aF == 0 {
		c = aE
		d = 1
		goto a
	}
	aG = 0
	aH = m.G1
	aI = m.Env.PyBytes_FromStringAndSize(m, aH+95378, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[191]))) = aI
	if aI == 0 {
		c = aG
		d = 1
		goto a
	}
	aa = 0
	aJ = m.G1
	aK = m.Env.PyUnicode_FromStringAndSize(m, aJ+95378, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[192]))) = aK
	if aK == aa {
		c = aa
		d = 1
		goto a
	}
	ab = 0
	N = ab
	ac = ab
	ad = ab
K:
	aL = m.G1
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aL+602272+N))))
	aM = ci & 63
	aN = 0
	O = m.Env.PyUnicode_DecodeUTF8(m, aL+602432+ac, aM, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	if O == aN {
		P = O
		goto k
	}
	if uint32(ad) < 5 {
		P = O
		goto k
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	P = cj
k:
	if P != 0 {
		goto L
	}
	c = 0
	d = 1
	goto a
M:
	aQ = m.G1
	aR = aQ + 602432 + aO
	aS = m.Env.PyBytes_FromStringAndSize(m, aR, int32(56))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[193]))) = aS
	ae = 1
	Q = 0
	if aS == Q {
		c = Q
		d = ae
		goto a
	}
	cl = m.G1
	aT = m.Env.PyBytes_FromStringAndSize(m, aR+56, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[194]))) = aT
	if aT == 0 {
		c = Q
		d = ae
		goto a
	}
	af = 100
N:
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm+929636+af)))
	co = m.Env.PyObject_Hash(m, cn)
	a = m.M
	if co == -1 {
		c = Q
		d = ae
		goto a
	}
	aU = af + 4
	if aU != 260 {
		af = aU
		goto N
	}
	cp = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = cp
	aV = 1
	D = m.Env.PyTuple_Pack(m, aV, b)
	a = m.M
	if D == 0 {
		goto O
	}
	aW = m.G1
	aX = Fn10823(m, 0, aW+797728, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[195]))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aY {
		a0 = aX
		goto P
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ
	if aZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[195])))
	a0 = cr
P:
	if a0 != 0 {
		goto l
	}
O:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto l
	}
	c = aV
	d = 1
	goto a
L:
	ck = m.G1
	*(*int32)(unsafe.Add(a, uint32(ck+929636+N+100))) = P
	aO = ac + aM
	aP = ad + 1
	if aP != 38 {
		N = N + 4
		ac = aO
		ad = aP
		goto K
	}
	goto M
l:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct != 0 {
		goto d
	}
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[196])))
	if cv == 0 {
		goto R
	}
	ag = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[186])))
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[197])))
	cy = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[198])))
	cz = m.Env.PyObject_SetAttr(m, cw, cx, cy)
	a = m.M
	if cz < 0 {
		goto d
	}
R:
	ah = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ah == 0 {
		goto d
	}
	cA = m.G1
	cB = m.Env.PyDict_GetItemString(m, ah, cA+42963)
	a = m.M
	if cB != 0 {
		goto S
	}
	a1 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[186])))
	cD = m.Env.PyDict_SetItemString(m, ah, a1+42963, cC)
	a = m.M
	if cD < 0 {
		goto d
	}
S:
	l = m.G1
	ai = m.G9
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[199]))) = ai
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[200]))) = ai
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[201]))) = ai
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[202]))) = l + 929884
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[203]))) = l + 929860
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[204]))) = l + 929840
	cE = Fn10824(m)
	a = m.M
	if cE < 0 {
		goto d
	}
	cF = Fn10825(m)
	a = m.M
	if cF < 0 {
		goto d
	}
	cG = Fn10826(m)
	a = m.M
	if cG < 0 {
		goto d
	}
	R = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cJ
	E = 1
	cK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[208])))
	h = Fn10827(m, cK, b+48, 3)
	a = m.M
	if h != 0 {
		goto T
	}
	c = E
	d = 4
	goto a
d:
	b0 = 1
	c = b0
	d = b0
	goto a
T:
	aj = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[207])))
	a3 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[206])))
	q = 4
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[205])))
	r = Fn10828(m, h, a4)
	a = m.M
	if r == 0 {
		B = q
		C = h
		goto e
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[187])))
	cN = m.Env.PyDict_SetItem(m, cM, a4, r)
	a = m.M
	if cN < 0 {
		e = r
		f = q
		g = h
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = Fn10828(m, h, a3)
	a = m.M
	if s == 0 {
		B = q
		C = h
		goto e
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[187])))
	cQ = m.Env.PyDict_SetItem(m, cP, a3, s)
	a = m.M
	if cQ < 0 {
		e = s
		f = q
		g = h
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto n
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = Fn10828(m, h, a2)
	a = m.M
	if t == 0 {
		B = q
		C = h
		goto e
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[187])))
	cT = m.Env.PyDict_SetItem(m, cS, a2, t)
	a = m.M
	if cT < 0 {
		e = t
		f = q
		g = h
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto o
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bb {
		goto p
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	if bc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bd = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[210])))
	p = Fn10827(m, cV, b+48, 1)
	a = m.M
	if p != 0 {
		goto U
	}
	c = 1
	d = 5
	goto a
b:
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if e == 0 {
		c = E
		d = f
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		c = E
		d = f
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ != 0 {
		c = E
		d = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = E
	d = f
	goto a
e:
	e = 0
	f = B
	g = C
	goto b
U:
	be = 5
	cW = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[209])))
	u = Fn10828(m, p, bf)
	a = m.M
	if u == 0 {
		B = be
		C = p
		goto e
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[187])))
	cZ = m.Env.PyDict_SetItem(m, cY, bf, u)
	a = m.M
	if cZ < 0 {
		e = u
		f = be
		g = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto s
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	ak = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[213])))
	k = Fn10827(m, c2, b+48, 2)
	a = m.M
	if k == 0 {
		c = 1
		d = 6
		goto a
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[212])))
	S = 6
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[211])))
	v = Fn10828(m, k, bm)
	a = m.M
	if v == 0 {
		B = S
		C = k
		goto e
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[187])))
	c5 = m.Env.PyDict_SetItem(m, c4, bm, v)
	a = m.M
	if c5 < 0 {
		e = v
		f = S
		g = k
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		goto t
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bo
	if bo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	w = Fn10828(m, k, bl)
	a = m.M
	if w == 0 {
		B = S
		C = k
		goto e
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[187])))
	c8 = m.Env.PyDict_SetItem(m, c7, bl, w)
	a = m.M
	if c8 < 0 {
		e = w
		f = S
		g = k
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto u
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto v
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	al = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[187])))
	da = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[214])))
	db = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[215])))
	dc = m.Env.PyDict_SetItem(m, c9, da, db)
	a = m.M
	if !(0 <= dc) {
		c = 1
		d = 8
		goto a
	}
	bt = 9
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[205])))
	F = Fn10829(m, de)
	a = m.M
	if F == 0 {
		K = bt
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dg
	x = Fn10830(m, F, b+52)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bu {
		goto w
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bv
	if bv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	if x == 0 {
		K = bt
		goto f
	}
	bw = 0
	bx = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[187])))
	di = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[216])))
	dj = m.Env.PyDict_SetItem(m, dh, di, x)
	a = m.M
	if bw <= dj {
		goto V
	}
	e = bw
	f = 9
	g = x
	goto b
f:
	c = 1
	d = K
	goto a
V:
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		c = 1
		d = 12
		goto a
	}
	bA = 0
	T = 12
	bB = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[217])))
	dl = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[212])))
	dm = m.Env.PyDict_SetItem(m, i, dk, dl)
	a = m.M
	if dm < bA {
		e = bA
		f = T
		g = i
		goto b
	}
	bC = 0
	bD = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[218])))
	do = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[219])))
	dp = m.Env.PyDict_SetItem(m, i, dn, do)
	a = m.M
	if dp < bC {
		e = bC
		f = T
		g = i
		goto b
	}
	am = 0
	bE = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[220])))
	dr = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[209])))
	ds = m.Env.PyDict_SetItem(m, i, dq, dr)
	a = m.M
	if ds < am {
		e = am
		f = T
		g = i
		goto b
	}
	G = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[221])))
	du = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[222])))
	dv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[187])))
	dw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[223])))
	n = Fn10831(m, G+797696, dt, du, dv, dw)
	a = m.M
	if n == 0 {
		e = am
		f = T
		g = i
		goto b
	}
	dx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	dy = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = an
	bF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bF {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bF + 1
W:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = i
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
	if H == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	bG = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[187])))
	dA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[221])))
	dB = m.Env.PyDict_SetItem(m, dz, dA, n)
	a = m.M
	if 0 <= dB {
		goto X
	}
	z = 12
	A = n
h:
	bU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bU {
		K = z
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bV
	if bV != 0 {
		K = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	K = z
	goto f
X:
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bH {
		goto y
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bI
	if bI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		c = 1
		d = 24
		goto a
	}
	ao = 24
	bJ = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[218])))
	dD = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[219])))
	dE = m.Env.PyDict_SetItem(m, j, dC, dD)
	a = m.M
	if dE < 0 {
		z = ao
		A = j
		goto h
	}
	bK = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[220])))
	dG = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[212])))
	dH = m.Env.PyDict_SetItem(m, j, dF, dG)
	a = m.M
	if dH < 0 {
		z = ao
		A = j
		goto h
	}
	I = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[225])))
	dJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[222])))
	dK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[187])))
	dL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[226])))
	o = Fn10831(m, I+797712, dI, dJ, dK, dL)
	a = m.M
	if o == 0 {
		z = ao
		A = j
		goto h
	}
	dM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	dN = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = ap
	bL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bL {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bL + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = j
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
	if J == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	bM = 0
	bN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[187])))
	dP = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[225])))
	dQ = m.Env.PyDict_SetItem(m, dO, dP, o)
	a = m.M
	if !(bM <= dQ) {
		e = bM
		f = 24
		g = o
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bO {
		goto z
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bP
	if bP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		goto d
	}
	bQ = 0
	bR = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[187])))
	dS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[227])))
	dT = m.Env.PyDict_SetItem(m, dR, dS, y)
	a = m.M
	if !(bQ <= dT) {
		e = bQ
		f = 1
		g = y
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
E:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY != 0 {
		goto c
	}
	dZ = m.G1
	d0 = m.G3
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	m.Env.PyErr_SetString(m, d1, dZ+42958)
	a = m.M
	goto c
G:
	b5 = 0
	goto H
}
func Fn11415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, cg, b, as, I, at, Z, au, aa, av, ab, aw, ac, ch, ci, ad int32
	var ax, ae, ay, af, az, J, cj, ck, cl, ag, cm, cn, aA, aB, ah, ai int32
	var co, aj, ak, v, w, cp, cq, cr, cs, aC, aD, K, aE, L, al, aF int32
	var ct, aG, aH, A, cu, cv, aI, aJ, aK, aL, aM, c, aN, N, aO, x int32
	var aP, cw, cx, h, aQ, aR, t, cy, cz, cA, cB, aS, aT, aU, aV, aW int32
	var cC, am, cD, B, aX, aY, cE, cF, cG, aZ, i, cH, a0, cI, a1, cJ int32
	var cK, o, O, a2, cL, cM, an, ao, a3, a4, a5, a6, C, a7, y, a8 int32
	var j, a9, ba, bb, bc, cN, cO, cP, cQ, bd, be, bf, bg, bh, cR, cS int32
	var cT, cU, bi, cV, cW, f, bj, ap, cX, cY, bk, D, u, bl, bm, bn int32
	var bo, bp, cZ, bq, c0, br, c1, c2, p, bs, bt, bu, c3, c4, c5, c6 int32
	var c7, aq, c8, c9, k, bv, bw, bx, P, by, da, bz, bA, z, db, dc int32
	var bB, bC, bD, bE, s, bF, bG, dd, E, de, df, dg, dh, di, l, bH int32
	var bI, bJ, bK, dj, dk, bL, dl, dm, dn, F, Q, bM, bN, bO, bP, bQ int32
	var do, dp, bR, R, bS, bT, q, r, bU, bV, d, e, bW, bX, bY, bZ int32
	var n, g, b0, b1, S, b2, b3, T, b4, b5, U, b6, b7, G, V, dq int32
	var dr, ds, W, b8, b9, X, ca, cb, Y, cc, cd, ce, H int32
	var dt, du, cf int64
	_, _, _, _, _, _ = cl, cu, c7, db, dp, ds
	ar = 0
	cg = m.G0
	b = cg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	as = m.G1
	dt = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = du
	if l3 == ar {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto p
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J + 61805
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J + 24961
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, J+94797, b+16)
	a = m.M
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if X == 0 {
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ca {
		goto j
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cb
	if cb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y == 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cc {
		goto k
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cd
	if cd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	ce = m.G1
	Fn11305(m, ce+61778, 93, ce+1361)
	a = m.M
	H = 0
g:
	m.G0 = b + 112
	return H
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V + 61805
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V + 24961
	dq = m.G10
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, V+94797, b+48)
	a = m.M
	goto e
P:
	G = w + 2
	goto d
Q:
	G = w + 3
	goto d
R:
	G = l2 + ai
	goto d
h:
	aD = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[230])))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	al = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aF = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[231])))
	if aF < 1 {
		goto s
	}
	ct = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if ct != 12 {
		goto s
	}
	aG = m.G1
	aH = aF + -1
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[231]))) = aH
	A = *(*int32)(unsafe.Add(a, uint32(aG+932868+aH<<2)+740))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	cu = m.Env.PyObject_Init(m, A, K)
	a = m.M
	m.Env.PyObject_GC_Track(m, A)
	a = m.M
	c = A
S:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	aN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aN {
		x = L
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aN + 1
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aO {
		x = N
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aO + 1
	x = N
t:
	aP = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	h = m.Env.PyObject_VectorcallMethod(m, cx, b+80, int32(-2147483646), int32(0))
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	t = 94
	if h == 0 {
		d = c
		e = t
		goto a
	}
	cy = m.G12
	if h == cy {
		goto v
	}
	cz = m.G11
	if h == cz {
		goto v
	}
	cA = m.G5
	if h != cA {
		goto T
	}
v:
	cB = m.G12
	aT = base.B2i32(h == cB)
U:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if aT != 0 {
		goto x
	}
	aW = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[234])))
	am = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[235])))
	cD = *(*int32)(unsafe.Add(a, uint32(am)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cC, am, cD)
	a = m.M
	if B == 0 {
		goto V
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		i = B
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aX + 1
	i = B
y:
	cH = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[236])))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if a1 == 0 {
		goto W
	}
	cJ = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, i, a0)
	a = m.M
	o = cJ
X:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if o == 0 {
		goto Y
	}
	if 1073741823 < O {
		goto z
	}
	a2 = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	cL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cM = m.G21
	if cL == cM {
		goto Z
	}
	C = o
	a7 = b + 84
	y = 0
	a8 = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	j = Fn11296(m, C, a7, a8)
	a = m.M
	if y == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto A
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	if j == 0 {
		d = c
		e = t
		goto a
	}
	cN = m.G12
	if j == cN {
		goto B
	}
	cO = m.G11
	if j == cO {
		goto B
	}
	cP = m.G5
	if j != cP {
		goto ab
	}
B:
	cQ = m.G12
	bf = base.B2i32(j == cQ)
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if bf == 0 {
		goto x
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[237])))
	cT = m.Env.PyObject_GetOptionalAttr(m, aE, cS, b+80)
	a = m.M
	if cT != 0 {
		goto ad
	}
	cU = m.G11
	bi = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < bi {
		goto ae
	}
	cV = m.G11
	*(*int32)(unsafe.Add(a, uint32(cV))) = bi + 1
ae:
	cW = m.G11
	D = 0
	u = cW
i:
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bl {
		goto D
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bm
	if bm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	if D == 0 {
		goto af
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		n = c
		g = bn
		goto b
	}
	bp = m.G11
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	n = c
	g = bp
b:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b0 {
		goto E
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b1
	if b1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if S == 0 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b2 {
		goto m
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b3
	if b3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U == 0 {
		H = g
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b6 {
		H = g
		goto g
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b7
	if b7 != 0 {
		H = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	H = g
	goto g
F:
	aA = 3
	aB = l2 & aA
	if aB == aA {
		ak = l2
		goto ag
	}
	ah = b + 96 + l2<<2
	ai = 0
ah:
	co = *(*int32)(unsafe.Add(a, uint32(ah)))
	if co == 0 {
		goto R
	}
	aj = ai + 1
	if aB^aj != 3 {
		ah = ah + 4
		ai = aj
		goto ah
	}
	ak = l2 + aj
ag:
	if uint32(l2) < 3 {
		goto h
	}
	v = b + 96 + ak<<2
	w = ak
ai:
	cp = *(*int32)(unsafe.Add(a, uint32(v)))
	if cp == 0 {
		G = w
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cq != 0 {
		goto aj
	}
	G = w + 1
	goto d
M:
	ag = 0
	cm = m.G1
	cn = Fn11393(m, l3, at, b+80, ag, b+96, l2, I, cm+61805, ag)
	a = m.M
	if cn < ag {
		goto e
	}
	goto F
p:
	if l2 != 3 {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ay {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ay + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	goto h
q:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	ac = 0
	ch = m.G1
	ci = Fn11393(m, l3, at, b+80, ac, b+96, l2, I, ch+61805, ac)
	a = m.M
	if ci < ac {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto F
r:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	goto q
N:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	goto r
aj:
	cr = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cr == 0 {
		goto P
	}
	cs = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cs == 0 {
		goto Q
	}
	aC = w + 4
	if aC != 3 {
		v = v + 16
		w = aC
		goto ai
	}
	goto h
x:
	bX = m.G11
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < bY {
		n = c
		g = bX
		goto b
	}
	bZ = m.G11
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY + 1
	n = c
	g = bZ
	goto b
a:
	bW = m.G1
	Fn11305(m, bW+61778, e, bW+1361)
	a = m.M
	n = d
	g = 0
	goto b
s:
	cv = *(*int32)(unsafe.Add(a, uint32(K)+152))
	aI = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, K, 0)
	a = m.M
	if aI != 0 {
		c = aI
		goto S
	}
	aJ = 93
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		d = aK
		e = aJ
		goto a
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	d = aM
	e = aJ
	goto a
c:
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bU {
		d = c
		e = r
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bV
	if bV != 0 {
		d = c
		e = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = c
	e = r
	goto a
T:
	aS = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aS {
		aT = aS
		goto U
	}
	q = h
	r = 94
	goto c
V:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto aq
	}
	cE = m.G15
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aY, cF)
	a = m.M
	if cG == 0 {
		d = c
		e = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aZ = Fn11308(m, am)
	a = m.M
	if aZ == 0 {
		d = c
		e = t
		goto a
	}
	i = aZ
	goto y
W:
	cK = m.Env.PyObject_GetAttr(m, i, a0)
	a = m.M
	o = cK
	goto X
Y:
	if 1073741823 < O {
		d = c
		e = t
		goto a
	}
	be = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		d = c
		e = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = c
	e = t
	goto a
Z:
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a3 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a3 + 1
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a4 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a4 + 1
as:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	C = an
	a7 = b + 80
	y = ao
	a8 = 2
	goto aa
ab:
	bd = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bd {
		bf = bd
		goto ac
	}
	q = j
	r = 94
	goto c
ad:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if f == 0 {
		d = c
		e = 96
		goto a
	}
	bj = m.G12
	ap = base.B2i32(f == bj)
	if f == bj {
		D = ap
		u = f
		goto i
	}
	cX = m.G11
	if f == cX {
		D = ap
		u = f
		goto i
	}
	cY = m.G5
	if f == cY {
		D = ap
		u = f
		goto i
	}
	bk = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bk {
		D = bk
		u = f
		goto i
	}
	q = f
	r = 96
	goto c
af:
	cZ = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[238])))
	c0 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	br = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if br == 0 {
		goto at
	}
	c1 = m.T0[br].(func(*base.Module, int32, int32) int32)(m, al, bq)
	a = m.M
	p = c1
au:
	if p != 0 {
		goto av
	}
	d = c
	e = 100
	goto a
at:
	c2 = m.Env.PyObject_GetAttr(m, al, bq)
	a = m.M
	p = c2
	goto au
av:
	bs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+56))
	if bt == 0 {
		goto aw
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if bu != 0 {
		goto ax
	}
aw:
	c3 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	c4 = m.G1
	c5 = m.G10
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, c4+58379, b)
	a = m.M
	q = p
	r = 100
	goto c
ax:
	aq = 100
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[239])))
	k = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, p, c9)
	a = m.M
	if k == 0 {
		q = p
		r = aq
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto H
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	bx = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[240])))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[241])))
	if by < 1 {
		goto I
	}
	da = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if da != 20 {
		goto I
	}
	bz = m.G1
	bA = by + -1
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[241]))) = bA
	z = *(*int32)(unsafe.Add(a, uint32(bz+932868+bA<<2)+776))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cf
	*(*int64)(unsafe.Add(a, uint32(z))) = cf
	db = m.Env.PyObject_Init(m, z, P)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	s = z
ay:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bF + 1
az:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = k
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bG + 1
aA:
	dd = m.G2
	E = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[242])))
	df = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[243])))
	dg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[244])))
	dh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[245])))
	di = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[246])))
	l = Fn11402(m, de, dd+6242, df, s, dg, dh, di)
	a = m.M
	if l == 0 {
		F = s
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto J
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bJ {
		goto K
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	if bK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+60)))
	dk = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(dk)
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	if dj != bL {
		dl = m.G1
		dm = m.G24
		dn = *(*int32)(unsafe.Add(a, uint32(dm)))
		m.Env.PyErr_SetString(m, dn, dl+49784)
		a = m.M
		q = l
		r = aq
		goto c
	}
	do = m.G5
	dp = Fn11321(m, l, do, b+80)
	a = m.M
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(bR)
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == bR {
		q = l
		r = aq
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		n = c
		g = R
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		n = c
		g = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = c
	g = R
	goto b
o:
	Q = 100
	bM = m.G1
	Fn11305(m, bM+31313, Q, bM+1361)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bO
	if bO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		d = c
		e = Q
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		d = c
		e = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = c
	e = Q
	goto a
I:
	dc = *(*int32)(unsafe.Add(a, uint32(P)+152))
	bB = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, P, 0)
	a = m.M
	if bB != 0 {
		s = bB
		goto ay
	}
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		F = bC
		goto o
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	F = bE
	goto o
}
