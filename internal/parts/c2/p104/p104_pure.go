//go:build !arm64 && !amd64

package p104

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p103"
	"unsafe"
)

func Fn578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn463(m, l0)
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
	Fn580(m)
	a = m.M
	Fn435(m, b2+24782, u, b2+2336)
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
	cw = m.G26
	cx = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[0])))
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
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	m.Env.PyErr_SetString(m, ca, b8+36591)
	a = m.M
	u = ap
	goto a
T:
	cb = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[1])))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		ar = U
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[1])))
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
	cH = m.G42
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
	cJ = Fn450(m, t, o)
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
	Fn435(m, by+24739, 306, by+2336)
	a = m.M
	Fn436(m, l1, b+28, b+20, b+24)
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
	ch = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[2])))
	Z = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[3])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[4])))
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
	cr = m.G12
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
	ac = Fn445(m, r, F, E)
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
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[5])))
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
	cj = m.G22
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aF, ck)
	a = m.M
	if cl == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aG = Fn452(m, Z)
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
	cD = m.G10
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
	cz = m.G26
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
	cP = m.G24
	ak = base.B2i32(o == cP)
	goto G
}
func Fn956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, bM, b, ag, O, P, ah, Q, ai, R, aj, bN, bO, ak, bP, al int32
	var bQ, am, A, bR, S, bS, B, an, T, U, ao, V, ap, bT, aq, bU int32
	var ar, p, bV, as, at, bW, bX, bY, g, au, bZ, b0, b1, W, b2, q int32
	var av, aw, b3, b4, b5, ax, c, b6, b7, C, h, ay, az, aA, aB, b8 int32
	var aC, X, b9, aD, i, r, s, aE, aF, aG, d, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, ca, cb, n, aP, Y, aQ, aR, aS, aT, cc, aU, cd, Z int32
	var ce, t, aV, aW, cf, cg, ch, aX, e, aY, ci, aa, cj, u, aZ, a0 int32
	var ck, cl, cm, a1, j, cn, co, ab, ac, a2, a3, a4, a5, o, k, a6 int32
	var a7, cp, l, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, ad, D, v, bm, bn, bo, bp, bq, E, w, ae, br, bs, bt, bu int32
	var af, bv, x, y, bw, bx, f, F, by, bz, G, bA, bB, H, bC, bD int32
	var bE, I, cq, cr, cs, J, bF, bG, K, bH, bI, L, bJ, bK, bL, z int32
	var ct, cu int64
	_, _, _ = bV, bY, cs
	N = 0
	bM = m.G0
	b = bM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ag = m.G1
	ct = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cu
	if l3 == N {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto f
	}
	if O == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 66837
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27635
	bV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto P
	}
	as = p + 6745
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l2 < 2 {
		goto R
	}
	at = 3
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, p+124861, b)
	a = m.M
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	if bI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bJ {
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bK
	if bK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	bL = m.G1
	Fn911(m, bL+66815, 50, bL+4364)
	a = m.M
	z = 0
c:
	m.G0 = b + 96
	return z
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		goto b
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bG
	if bG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 66837
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 27635
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, I+124861, b+32)
	a = m.M
	goto f
a:
	au = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b1 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[8])))
	W = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[9])))
	b2 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, b1, W, b2)
	a = m.M
	if q == 0 {
		goto T
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		c = q
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = av + 1
	c = q
v:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = m.G12
	if b6 != b7 {
		goto U
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ay + 1
V:
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < az {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = az + 1
W:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	b8 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[10])))
	if aC == 0 {
		goto X
	}
	i = aC
	r = C
	s = h
	aE = b + 80
	aF = 1
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
Z:
	d = m.Env.PyObject_Vectorcall(m, r, aE, aF, i)
	a = m.M
	if s == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if d == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aN + 1
aa:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	n = m.Env.PyObject_VectorcallMethod(m, cb, b+80, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto j
	}
	Y = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		aR = Y
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto j
	}
	aR = aQ
ab:
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if n == 0 {
		goto d
	}
	aT = 0
	cc = m.Env.PyObject_SetItem(m, n, b0, bZ)
	a = m.M
	if aT <= cc {
		goto ac
	}
	af = 62
z:
	bv = m.G1
	Fn911(m, bv+66815, af, bv+4364)
	a = m.M
	x = n
	y = aT
A:
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bw {
		f = y
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bx
	if bx != 0 {
		f = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	f = y
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if F == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		z = f
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		z = f
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		z = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	z = f
	goto c
q:
	switch l2 + -2 {
	case 0:
		T = N
		goto B
	case 1:
		goto ad
	default:
		goto O
	}
r:
	bN = m.G1
	bO = Fn950(m, l3, l1+l2<<2, b+80, b+64, l2, O, bN+66837)
	a = m.M
	if bO < 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak != 0 {
		A = ak
		goto ae
	}
	bP = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < al {
		goto af
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = al + 1
af:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	A = am
ae:
	if 1 < uint32(l2) {
		g = A
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bR == 0 {
		bE = l2
		goto u
	}
	S = l2 + 1
	if S == 2 {
		g = A
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b+64+S<<2)))
	if bS == 0 {
		bE = S
		goto u
	}
	g = A
	goto a
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	goto r
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	goto s
N:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	goto t
B:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	if T != 0 {
		g = T
		goto a
	}
	bT = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aq {
		goto al
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = aq + 1
al:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	g = ar
	goto a
ad:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < an {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = an + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	T = B
	goto B
P:
	as = p + 7219
	goto Q
R:
	at = 2
	goto S
m:
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		goto C
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	bt = m.G1
	Fn911(m, bt+66815, ae, bt+4364)
	a = m.M
	bu = 0
	if E != 0 {
		x = E
		y = bu
		goto A
	}
	f = bu
	goto e
D:
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto E
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	if v == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	bq = 63
	if ad == 0 {
		af = bq
		goto z
	}
	E = n
	w = ad
	ae = bq
	goto m
F:
	bl = 0
	ad = bl
	D = e
	v = bl
	goto D
d:
	bk = m.G1
	Fn911(m, bk+66815, 61, bk+4364)
	a = m.M
	f = 0
	goto e
T:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto an
	}
	b3 = m.G22
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, aw, b4)
	a = m.M
	if b5 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	ax = Fn908(m, W)
	a = m.M
	if ax == 0 {
		goto d
	}
	c = ax
	goto v
ao:
	E = 0
	w = c
	ae = 61
	goto m
o:
	af = 63
	goto z
X:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	E = 0
	w = C
	ae = 61
	goto m
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	b9 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[10])))
	if aD == X {
		goto ao
	}
	i = aD
	r = c
	s = X
	aE = b + 84
	aF = -2147483648
	goto Y
ac:
	aU = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[8])))
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[12])))
	ce = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cd, Z, ce)
	a = m.M
	if t == 0 {
		goto ap
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		e = t
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aV + 1
	e = t
H:
	aY = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[8])))
	aa = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[13])))
	cj = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ci, aa, cj)
	a = m.M
	if u == 0 {
		goto aq
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		j = u
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ + 1
	j = u
I:
	cn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	co = m.G12
	if cn == co {
		goto ar
	}
	o = e
	k = 0
	a6 = -2147483646
	a7 = b + 80 | 4
as:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	cp = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[10])))
	if l == 0 {
		ad = j
		D = o
		v = k
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a8 + 1
at:
	a9 = m.Env.PyObject_Vectorcall(m, o, a7, a6, l)
	a = m.M
	if k == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto K
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		goto L
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	if a9 == 0 {
		goto o
	}
	x = n
	y = a9
	goto A
ap:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto au
	}
	cf = m.G22
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aW, cg)
	a = m.M
	if ch == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aX = Fn908(m, Z)
	a = m.M
	if aX == 0 {
		goto o
	}
	e = aX
	goto H
aq:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto av
	}
	ck = m.G22
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, a0, cl)
	a = m.M
	if cm == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	a1 = Fn908(m, aa)
	a = m.M
	if a1 == 0 {
		goto F
	}
	j = a1
	goto I
ar:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a2 + 1
aw:
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a3 + 1
ax:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto M
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	o = ab
	k = ac
	a6 = 3
	a7 = b + 80
	goto as
}
func Fn2213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, d, bz, Y, g, l, q, Z, r, aa, s, ab, t, ac, u int32
	var ad, v, ae, w, af, x, ag, y, ah, bA, bB, z, ai, A, B, C int32
	var aj, ak, D, E, al, bC, am, an, bD, bE, F, ao, G, ap, bF, aq int32
	var bG, bH, bI, bJ, ar, bK, bL, bM, H, as, bN, bO, at, bP, bQ, bR int32
	var bS, au, bT, bU, bV, bW, av, bX, bY, bZ, b0, aw, b1, b2, b3, b4 int32
	var ax, b5, b6, b7, b8, ay, b9, ca, az, I, aA, J, cb, aB, aC, K int32
	var e, f, cc, cd, ce, cf, aD, c, L, aE, aF, N, aG, aH, aI, O int32
	var aJ, aK, aL, aM, P, aN, aO, aP, aQ, aR, Q, aS, aT, aU, aV, aW int32
	var aX, R, aY, aZ, a0, a1, a2, a3, a4, S, a5, a6, a7, a8, a9, ba int32
	var bb, bc, T, bd, U, be, cg, bf, ch, ci, V, bg, cj, bh, ck, cl int32
	var cm, bi, cn, co, cp, bj, cq, cr, cs, bk, ct, cu, cv, bl, cw, cx int32
	var cy, bm, cz, cA, h, cB, bn, bo, cC, cD, cE, cF, bp, cG, W, n int32
	var bq, br, cH, bs, i, o, cI, cJ, cK, j, X, p, bt, bu, bv, bw int32
	var bx int32
	var k, cL, cM, cN, cO, cP int64
	_, _, _ = cB, cE, cK
	by = m.G0
	b = by - 160
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	d = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	cL = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto f
	}
	g = 0
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < g {
		j = g
		goto b
	}
	if l == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 50071
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27635
	cB = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	bn = h + 6745
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	if l2 < 2 {
		goto B
	}
	bo = 9
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, h+124861, b)
	a = m.M
	j = 0
b:
	X = j
D:
	p = *(*int32)(unsafe.Add(a, uint32(b+112+X)))
	if p == 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto d
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	bv = X + 4
	if bv != 40 {
		X = bv
		goto D
	}
	bw = m.G1
	Fn2093(m, bw+50044, 278, bw+4405)
	a = m.M
	bx = 0
E:
	m.G0 = b + 160
	return bx
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 50071
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	cI = m.G15
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, o+124861, b+32)
	a = m.M
	j = g
	goto b
F:
	i = e + 2
	goto a
G:
	i = e + 3
	goto a
c:
	cF = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < bp {
		goto H
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = bp + 1
H:
	W = 0
I:
	n = *(*int32)(unsafe.Add(a, uint32(b+112+W)))
	if n == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	cH = m.G5
	bs = W + 4
	if bs != 40 {
		W = bs
		goto I
	}
	bx = cH
	goto E
f:
	c = 1
	switch l2 + -2 {
	case 0:
		a6 = c
		a7 = c
		a8 = c
		a9 = c
		ba = c
		bb = c
		bc = c
		goto p
	case 1:
		aZ = c
		a0 = c
		a1 = c
		a2 = c
		a3 = c
		a4 = c
		goto q
	case 2:
		aT = c
		aU = c
		aV = c
		aW = c
		aX = c
		goto r
	case 3:
		aO = c
		aP = c
		aQ = c
		aR = c
		goto s
	case 4:
		aK = c
		aL = c
		aM = c
		goto t
	case 5:
		aH = c
		aI = c
		goto u
	case 6:
		aF = c
		goto v
	case 7:
		goto J
	default:
		goto y
	}
g:
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+87)))
	if bB&4 == 0 {
		goto K
	}
	z = l2 << 2
	ai = l1 + z
	A = b + 64 + z
	B = 0
L:
	C = B << 2
	aj = *(*int32)(unsafe.Add(a, uint32(l3+16+C)))
	ak = *(*int32)(unsafe.Add(a, uint32(A)))
	if ak == 0 {
		goto M
	}
	D = A + 4
	E = b + 112 + z
	al = ak
N:
	bC = *(*int32)(unsafe.Add(a, uint32(al)))
	if bC == aj {
		goto O
	}
	am = 4
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	if an != 0 {
		D = D + am
		E = E + am
		al = an
		goto N
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	bD = m.G1
	bE = Fn2197(m, aj, b+64, A, b+156, bD+50071)
	a = m.M
	switch bE + 1 {
	case 0:
		j = g
		goto b
	default:
	case 2:
		goto P
	}
w:
	aq = B + 1
	if aq != l {
		B = aq
		goto L
	}
Q:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bI != 0 {
		goto R
	}
	bJ = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ar {
		goto S
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = ar + 1
S:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
R:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bM != 0 {
		goto T
	}
	H = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = as + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
T:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bN != 0 {
		goto V
	}
	bO = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < at {
		goto W
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = at + 1
W:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bQ
V:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bR != 0 {
		goto X
	}
	bS = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < au {
		goto Y
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = au + 1
Y:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
X:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bV != 0 {
		goto Z
	}
	bW = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < av {
		goto aa
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = av + 1
aa:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
Z:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bZ != 0 {
		goto ab
	}
	b0 = m.G18
	aw = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aw {
		goto ac
	}
	b1 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b1))) = aw + 1
ac:
	b2 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b2
ab:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b3 != 0 {
		goto ad
	}
	b4 = m.G18
	ax = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ax {
		goto ae
	}
	b5 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b5))) = ax + 1
ae:
	b6 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b6
ad:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b7 != 0 {
		goto af
	}
	b8 = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ay {
		goto ag
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = ay + 1
ag:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ca
af:
	if 1 < l2 {
		goto c
	}
	az = (2 - l2) & 3
	if az == 0 {
		K = l2
		goto ah
	}
	I = l2
	aA = az
	J = b + 112 + l2<<2
ai:
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if cb == 0 {
		i = I
		goto a
	}
	aB = I + 1
	aC = aA + -1
	if aC != 0 {
		I = aB
		aA = aC
		J = J + 4
		goto ai
	}
	K = aB
ah:
	if uint32(l2+1) < 3 {
		goto c
	}
	e = K
	f = b + 112 + K<<2
aj:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if cc == 0 {
		i = e
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if cd != 0 {
		goto ak
	}
	i = e + 1
	goto a
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ah {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ah + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	goto g
i:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	goto h
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	goto i
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ae {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ae + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	goto j
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ad + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	goto k
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ac + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	goto l
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ab + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = s
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aa + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	goto n
x:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Z + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q
	goto o
K:
	bG = m.G1
	bH = Fn2199(m, l3, b+64, b+112, l2, l, bG+50071, 1)
	a = m.M
	if bH < 0 {
		j = g
		goto b
	}
	goto Q
P:
	G = *(*int32)(unsafe.Add(a, uint32(ai+C)))
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
au:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+bF<<2))) = G
	goto w
O:
	F = *(*int32)(unsafe.Add(a, uint32(ai+C)))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ao {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ao + 1
av:
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	goto w
ak:
	ce = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ce == 0 {
		goto F
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if cf == 0 {
		goto G
	}
	aD = e + 4
	if aD != 2 {
		e = aD
		f = f + 16
		goto aj
	}
	goto c
p:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bd {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bd + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < be {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = be + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	if a9 == 0 {
		goto ay
	}
	cg = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < bf {
		goto az
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = bf + 1
az:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ci
ay:
	if bb == 0 {
		goto aA
	}
	V = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bg {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bg + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
aA:
	if ba == 0 {
		goto aC
	}
	cj = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < bh {
		goto aD
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = bh + 1
aD:
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
aC:
	if a6 == 0 {
		goto aE
	}
	cm = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < bi {
		goto aF
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = bi + 1
aF:
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = co
aE:
	if a7 == 0 {
		goto aG
	}
	cp = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < bj {
		goto aH
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = bj + 1
aH:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cr
aG:
	if a8 == 0 {
		goto aI
	}
	cs = m.G18
	bk = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < bk {
		goto aJ
	}
	ct = m.G18
	*(*int32)(unsafe.Add(a, uint32(ct))) = bk + 1
aJ:
	cu = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cu
aI:
	if bc == 0 {
		goto aK
	}
	cv = m.G18
	bl = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < bl {
		goto aL
	}
	cw = m.G18
	*(*int32)(unsafe.Add(a, uint32(cw))) = bl + 1
aL:
	cx = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cx
aK:
	cy = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < bm {
		goto aM
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = bm + 1
aM:
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cA
	goto c
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a5 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a5 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	a6 = aZ
	a7 = a2
	a8 = a0
	a9 = 0
	ba = a1
	bb = a3
	bc = a4
	goto p
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aY {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aY + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	aZ = aW
	a0 = aT
	a1 = aX
	a2 = aV
	a3 = 0
	a4 = aU
	goto q
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aS {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aS + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	aT = aP
	aU = aO
	aV = aQ
	aW = aR
	aX = 0
	goto r
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aN {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aN + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
	aO = aK
	aP = aL
	aQ = aM
	aR = 0
	goto s
u:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aJ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aJ + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = O
	aK = aH
	aL = aI
	aM = 0
	goto t
v:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aG {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aG + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	aH = aF
	aI = 0
	goto u
J:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aE {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aE + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = L
	aF = 0
	goto v
z:
	bn = h + 7219
	goto A
B:
	bo = 2
	goto C
}
func Fn2582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, b1, b, s, b2, al, e, n, am, b3, b4, b5, b6, an, b7, b8 int32
	var b9, ao, ca, cb, ap, cc, aq, ar, as, at, t, au, av, cd, ce, Q int32
	var R, aw, ax, cf, F, G, z, S, T, o, ay, az, cg, H, ch, aA int32
	var aB, I, ci, aC, aD, aE, cj, ck, cl, c, aF, cm, d, J, cn, co int32
	var cp, aG, cq, aH, aI, cr, cs, ct, cu, aJ, aK, cv, aL, aM, cw, aN int32
	var cx, aO, cy, aP, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, U, cJ int32
	var aQ, cK, aR, aS, aT, cL, aU, aV, cM, aW, cN, aX, aY, cO, cP, aZ int32
	var cQ, a0, a1, u, A, cR, cS, a2, a3, cT, a4, cU, a5, cV, a6, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, k, a7, a8, w, v, a9 int32
	var ba, c7, V, c8, c9, bb, bc, f, bd, be, bf, bg, K, bh, bi, L int32
	var bj, bk, da, B, W, db, g, dc, h, dd, de, df, dg, bl, dh, bm int32
	var X, bn, Y, Z, bo, bp, aa, bq, di, C, br, ab, ac, bs, dj, bt int32
	var ad, x, dk, dl, dm, N, ae, bu, af, bv, dn, bw, ag, bx, do, by int32
	var D, ah, dp, ai, dq, i, bz, bA, dr, bB, j, bC, l, bD, bE, bF int32
	var bG, E, bH, bI, bJ, bK, p, q, r, bL, bM, bN, bO, bP, bQ, bR int32
	var ds, dt, y, bS, bT, du, dv, bU, bV, bW, bX, O, bY int32
	var dw, dx, bZ, aj, dy, b0, ak, dz float64
	_, _, _, _ = b5, b9, cH, c4
	P = 0
	b1 = m.G0
	b = b1 - 96
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b2 != 0 {
		bY = P
		goto P
	}
	if l2 == 0 {
		goto d
	}
	al = 0
	e = m.Env.PyList_New(m, al)
	a = m.M
	if e == al {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if n != 0 {
		goto Q
	}
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am + 117444
	b3 = m.G41
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, am+9038, b+16)
	a = m.M
	f = 0
a:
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
	if f == 0 {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K == 0 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		goto q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	if bk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	da = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if da == 0 {
		goto R
	}
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(B)+88))
	if W != 0 {
		goto S
	}
	g = 0
T:
	dc = m.G25
	h = *(*int32)(unsafe.Add(a, uint32(dc)))
	if g == h {
		i = W
		goto U
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+84))
	if -1 < de {
		goto r
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if df&64 == 0 {
		goto r
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dg)+84))
	if -1 < bl {
		goto D
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if dh&64 == 0 {
		goto D
	}
	bm = 1
	if g == h {
		C = bm
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if X == 0 {
		goto V
	}
	bn = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if 1 <= bn {
		goto W
	}
	br = 0
X:
	ai = br
E:
	if ai == 0 {
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(B)+88))
	i = dq
U:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(B)+88)) = bz
	if i != 0 {
		goto Y
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)+92))
	dr = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	p = bz
	q = bB
	r = dr
f:
	if r == 0 {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bL {
		goto s
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bM
	if bM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if p == 0 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bN {
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bO
	if bO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if q == 0 {
		goto u
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto u
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bR + 48752
	ds = m.G6
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	y = m.Env.PyObject_CallFunction(m, dt, bR+27635, b)
	a = m.M
	if y != 0 {
		goto Z
	}
	if i == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bS {
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bT
	if bT == 0 {
		bW = i
		goto F
	}
c:
	bX = m.G1
	Fn2451(m, bX+35888, 379, bX+3214)
	a = m.M
R:
	O = 0
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2464(m, l0)
	a = m.M
	bY = O
P:
	m.G0 = b + 96
	return bY
Q:
	b6 = m.G5
	if n == b6 {
		an = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 20102
		b7 = m.G4
		b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
		b9 = m.Env.PyErr_Format(m, b8, an+125025, b+32)
		a = m.M
		f = 0
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ca = m.G16
	cb = m.G1
	if ao == ca {
		goto aa
	}
	ap = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[20])))
	cc = m.G35
	if ao != cc {
		goto ab
	}
aa:
	aq = m.Env.PyDict_Size(m, n)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		z = n
		S = 1
		T = aq
		goto G
	}
	as = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar + as
	z = n
	S = as
	T = aq
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	if z != 0 {
		o = z
		ay = S
		az = T
		goto k
	}
	f = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cg = Fn2573(m, o, az, b+88, b+84, b+80, ay)
	a = m.M
	switch cg + 1 {
	case 0:
		f = o
		goto a
	case 1:
		goto ac
	default:
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ch
	if H == 0 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	I = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ci
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	if I == aC {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[21])))
	c = m.Env.PyNumber_Add(m, ck, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	if c == 0 {
		f = o
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = m.G10
	d = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aF != cm {
		goto ad
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = m.G10
	if J != cn {
		goto ae
	}
	dw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dx = *(*float64)(unsafe.Add(a, uint32(c)+8))
	co = m.Env.PyFloat_FromDouble(m, base.F64_add(dw, dx))
	a = m.M
	k = co
b:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	if k == 0 {
		f = o
		goto a
	}
	v = k
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c7 <= V {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c8+V<<2))) = v
	goto k
J:
	o = t
	ay = at
	az = 0
	goto k
ab:
	if ap == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	at = 0
	t = m.Env.PyObject_VectorcallMethod(m, ap, b+92, int32(-2147483647), at)
	a = m.M
	if t != 0 {
		goto ah
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	f = au
	goto a
l:
	z = F
	S = 0
	T = G
	goto G
ag:
	cf = m.Env.PyObject_GetIter(m, n)
	a = m.M
	F = cf
	G = 0
	goto l
ah:
	av = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cd = m.G13
	if av == cd {
		goto J
	}
	ce = m.G14
	if av == ce {
		goto J
	}
	Q = m.Env.PyObject_GetIter(m, t)
	a = m.M
	R = 0
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		F = Q
		G = R
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		F = Q
		G = R
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	F = Q
	G = R
	goto l
ai:
	f = o
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	v = w
	goto H
ac:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		O = e
		goto v
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		O = e
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	O = e
	goto v
aj:
	c6 = m.Env.PyLong_FromSsize_t(m, aU+aR)
	a = m.M
	k = c6
	goto b
ak:
	c5 = m.Env.PyNumber_Add(m, c, d)
	a = m.M
	k = c5
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	f = o
	goto a
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(U)+48))
	if a2 == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 == 0 {
		goto n
	}
	cT = m.G33
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if cT != a4 {
		k = a4
		goto b
	}
	cU = m.G33
	a5 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < a5 {
		goto n
	}
	cV = m.G33
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = a6
	if a6 != 0 {
		goto n
	}
	cW = m.G33
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 43
	cX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cY
	c1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 92
	c2 = m.G15
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, c1+125165, b+64)
	a = m.M
	goto m
z:
	dz = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cS = m.Env.PyFloat_FromDouble(m, base.F64_add(ak, dz))
	a = m.M
	k = cS
	goto b
al:
	b0 = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(b0, float64(-1)) != 0 {
		ak = b0
		goto z
	}
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR != 0 {
		goto m
	}
	ak = float64(-1)
	goto z
am:
	ak = base.F64_convert_i32_s(a0)
	goto z
h:
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = u
	goto H
ad:
	cI = m.G26
	if aF != cI {
		goto ak
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = m.G26
	if U != cJ {
		goto an
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aQ) {
		goto ao
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = cK * (1 - aQ&3)
	if aR != 0 {
		goto ap
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aS {
		w = d
		goto g
	}
	u = d
	A = aS
	goto h
ae:
	cp = m.G26
	if J != cp {
		goto aq
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aG) {
		goto ar
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = cq * (1 - aG&3)
	if aH != 0 {
		goto as
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aI {
		w = c
		goto g
	}
	u = c
	A = aI
	goto h
aq:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	if ct&1 == 0 {
		goto A
	}
	cu = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(cu)+48))
	if aJ == 0 {
		goto A
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK == 0 {
		goto A
	}
	cv = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	k = cv
	goto b
B:
	dy = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cs = m.Env.PyFloat_FromDouble(m, base.F64_add(aj, dy))
	a = m.M
	k = cs
	goto b
ar:
	bZ = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(bZ, float64(-1)) != 0 {
		aj = bZ
		goto B
	}
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr != 0 {
		goto m
	}
	aj = float64(-1)
	goto B
as:
	aj = base.F64_convert_i32_s(aH)
	goto B
A:
	aL = *(*int32)(unsafe.Add(a, uint32(J)+48))
	if aL == 0 {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM == 0 {
		goto o
	}
	cw = m.G33
	aN = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if cw != aN {
		k = aN
		goto b
	}
	cx = m.G33
	aO = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aO {
		goto o
	}
	cy = m.G33
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = aP
	if aP != 0 {
		goto o
	}
	cz = m.G33
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 43
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cB
	cE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 92
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, cE+125165, b+48)
	a = m.M
	goto m
an:
	cP = m.G10
	if U != cP {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aZ) {
		goto al
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = cQ * (1 - aZ&3)
	if a0 != 0 {
		goto am
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= a1 {
		w = d
		goto g
	}
	u = d
	A = a1
	goto h
K:
	cN = m.G26
	aX = *(*int32)(unsafe.Add(a, uint32(cN)+48))
	if aX == 0 {
		goto y
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == 0 {
		goto y
	}
	cO = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	k = cO
	goto b
ao:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cM&1 == 0 {
		goto K
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aW {
		w = c
		goto g
	}
	u = c
	A = aW
	goto h
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aT) {
		goto K
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = cL * (1 - aT&3)
	if aU != 0 {
		goto aj
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV < 1073741824 {
		u = c
		A = aV
		goto h
	}
	w = c
	goto g
af:
	c9 = m.Env.PyList_Append(m, e, v)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	if c9 == 0 {
		goto k
	}
	goto ai
S:
	db = *(*int32)(unsafe.Add(a, uint32(W)+4))
	g = db
	goto T
r:
	dp = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	ai = dp
	goto E
D:
	if bl&67108864 == 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= ab {
		goto at
	}
	ah = 0
M:
	ai = ah
	goto E
e:
	br = C
	goto X
V:
	aa = g
au:
	if aa == 0 {
		goto av
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if bq != h {
		aa = bq
		goto au
	}
	C = bm
	goto e
W:
	Y = X + 16
	Z = bn + -1
aw:
	bo = *(*int32)(unsafe.Add(a, uint32(Y)))
	bp = base.B2i32(bo == h)
	if bo == h {
		C = bp
		goto e
	}
	if Z != 0 {
		Y = Y + 4
		Z = Z + -1
		goto aw
	}
	C = bp
	goto e
av:
	di = m.G24
	C = base.B2i32(h == di)
	goto e
at:
	ac = h + 16
	bs = ab
ax:
	dj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if g == dj {
		goto ay
	}
	bt = bs + -1
	if bt != 0 {
		ac = ac + 4
		bs = bt
		goto ax
	}
	ad = 0
az:
	x = *(*int32)(unsafe.Add(a, uint32(h+16+ad<<2)))
	dk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+84))
	if -1 < dl {
		goto i
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if dm&64 == 0 {
		goto i
	}
	N = 1
	if g == x {
		D = N
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if ae == 0 {
		goto aA
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if bu < 1 {
		goto i
	}
	af = ae + 16
	bv = bu
aB:
	dn = *(*int32)(unsafe.Add(a, uint32(af)))
	if dn == x {
		D = N
		goto j
	}
	bw = bv + -1
	if bw == 0 {
		goto i
	}
	af = af + 4
	bv = bw
	goto aB
ay:
	ah = 1
	goto M
j:
	ah = D
	goto M
aC:
	D = 0
	goto j
i:
	by = ad + 1
	if by != ab {
		ad = by
		goto az
	}
	goto aC
aA:
	ag = g
aD:
	if ag == 0 {
		goto aE
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	if bx != x {
		ag = bx
		goto aD
	}
	D = N
	goto j
aE:
	do = m.G24
	if x == do {
		D = N
		goto j
	}
	goto i
Y:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bC + 1
aF:
	l = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	if l == 0 {
		goto N
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bD + 1
N:
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bE + 1
aG:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bF + 1
aH:
	bG = *(*int32)(unsafe.Add(a, uint32(B)+92))
	E = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = i
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	if l == 0 {
		p = j
		q = 0
		r = E
		goto f
	}
aI:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		p = j
		q = l
		r = E
		goto f
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		p = j
		q = l
		r = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = j
	q = l
	r = E
	goto f
O:
	if l != 0 {
		goto aI
	}
	p = j
	q = 0
	r = E
	goto f
F:
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	goto c
Z:
	m.Env.PyException_SetCause(m, y, i)
	a = m.M
	du = m.G6
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	m.Env.PyErr_SetObject(m, dv, y)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bU {
		goto c
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bV
	if bV != 0 {
		goto c
	}
	bW = y
	goto F
}
func Fn4320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bG, b, ae, bH, z, af, R, ag, S, ah, bI, bJ, T, ai, U, aj int32
	var A, bK, bL, bM, bN, bO, ak, V, W, al, bP, am, an, X, l, n int32
	var bQ, bR, bS, bT, ao, bU, ap, f, c, bV, aq, bW, bX, d, ar, bY int32
	var bZ, b0, b1, as, at, au, av, B, aw, b2, Y, b3, p, ax, ay, b4 int32
	var b5, b6, az, o, b7, b8, C, aA, aB, aC, aD, aE, aF, aG, b9, Z int32
	var ca, q, aH, aI, cb, cc, cd, aJ, g, aK, ce, aa, cf, r, aL, aM int32
	var cg, ch, ci, aN, h, s, aO, aP, aQ, aR, cj, ck, D, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, cl, cm, E, a0, a1, a2, a3, a4, a5, a6, cn int32
	var co, t, a7, a8, cp, cq, F, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, G, H, I, u, bp, bq, J, K, L int32
	var br, bs, i, j, bt, bu, ab, ac, e, bv, ad, bw, v, w, bx, by int32
	var k, N, bz, bA, x, O, cr, cs, ct, P, bB, bC, Q, bD, bE, bF int32
	var y int32
	var cu int64
	_, _ = bM, ct
	bG = m.G0
	b = bG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ae = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
	cu = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cu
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
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto N
	case 1:
		goto n
	case 2:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 12316
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 27635
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, A+124861, b)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bE
	if bE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	bF = m.G1
	Fn4121(m, bF+12300, 1067, bF+3506)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 12316
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 27635
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, O+124861, b+32)
	a = m.M
	goto d
Q:
	x = l + 2
	goto b
R:
	x = l + 3
	goto b
g:
	bU = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[24])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aq == 0 {
		goto S
	}
	bW = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	d = bW
T:
	ar = 1068
	if d == 0 {
		e = ar
		goto a
	}
	bY = m.G18
	if d == bY {
		goto o
	}
	bZ = m.G17
	if d == bZ {
		goto o
	}
	b0 = m.G5
	if d != b0 {
		goto U
	}
o:
	b1 = m.G18
	at = base.B2i32(d == b1)
V:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if at == 0 {
		goto W
	}
	if 1073741823 < B {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
X:
	aw = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[25])))
	Y = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[26])))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, b2, Y, b3)
	a = m.M
	if p == 0 {
		goto Y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		o = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ax + 1
	o = p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.Env.PyObject_VectorcallMethod(m, b8, b+64, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if C != 0 {
		goto Z
	}
	e = 1069
a:
	bv = m.G1
	Fn4121(m, bv+12300, e, bv+3506)
	a = m.M
	ad = 0
	bw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bw == ad {
		k = ad
		goto j
	}
	v = ad
	w = bw
t:
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bx {
		k = v
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = by
	if by != 0 {
		k = v
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = v
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		y = k
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		y = k
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	if bA != 0 {
		y = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	y = k
	goto f
u:
	ak = (2 - l2) & 3
	if ak == 0 {
		X = l2
		goto aa
	}
	V = l2
	W = b + 56 + l2<<2
	al = ak
ab:
	bP = *(*int32)(unsafe.Add(a, uint32(W)))
	if bP == 0 {
		x = V
		goto b
	}
	am = V + 1
	an = al + -1
	if an != 0 {
		V = am
		W = W + 4
		al = an
		goto ab
	}
	X = am
aa:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = X
	n = b + 56 + X<<2
ac:
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if bQ == 0 {
		x = l
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bR != 0 {
		goto ad
	}
	x = l + 1
	goto b
N:
	bN = m.G1
	bO = Fn4214(m, l3, af, b+64, b+56, l2, z, bN+12316)
	a = m.M
	if bO < 0 {
		goto d
	}
	goto u
m:
	if l2 != 2 {
		goto P
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto g
n:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	bI = m.G1
	bJ = Fn4214(m, l3, af, b+64, b+56, l2, z, bI+12316)
	a = m.M
	if bJ < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
O:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto n
ad:
	bS = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bS == 0 {
		goto Q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bT == 0 {
		goto R
	}
	ao = l + 4
	if ao != 2 {
		l = ao
		n = n + 16
		goto ac
	}
	goto g
S:
	bX = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	d = bX
	goto T
k:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	e = ac
	goto a
h:
	if i == 0 {
		e = j
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		e = j
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		e = j
		goto a
	}
	ab = i
	ac = j
	goto k
v:
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		i = J
		j = K
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		i = J
		j = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	i = J
	j = K
	goto h
l:
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto w
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	if I == 0 {
		i = G
		j = H
		goto h
	}
	J = G
	K = H
	L = I
	goto v
x:
	bo = 0
	G = bo
	H = 1069
	I = bo
	u = c
	goto l
y:
	J = 0
	K = 1071
	L = c
	goto v
z:
	G = 0
	H = 1071
	I = c
	u = g
	goto l
ai:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if bl <= 1073741823 {
		goto aj
	}
	e = 1074
	goto a
ak:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		e = ar
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	bk = 1068
	if bj == 0 {
		ab = d
		ac = bk
		goto k
	}
	e = bk
	goto a
U:
	as = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if as < 0 {
		goto ak
	}
	at = as
	goto V
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	E = m.Env.PyObject_VectorcallMethod(m, cm, b+64, int32(-2147483646), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if E != 0 {
		goto am
	}
	e = 1073
	goto a
B:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto c
W:
	if 1073741823 < B {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
an:
	aG = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[25])))
	Z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[29])))
	ca = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, b9, Z, ca)
	a = m.M
	if q == 0 {
		goto ao
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		g = q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aH + 1
	g = q
C:
	aK = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[25])))
	aa = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[30])))
	cf = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, ce, aa, cf)
	a = m.M
	if r == 0 {
		goto ap
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		h = r
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aL + 1
	h = r
D:
	s = Fn4233(m, g, h, 0)
	a = m.M
	if s != 0 {
		goto aq
	}
	G = h
	H = 1071
	I = c
	u = g
	goto l
Y:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto ar
	}
	b4 = m.G22
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, ay, b5)
	a = m.M
	if b6 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	az = Fn4134(m, Y)
	a = m.M
	if az == 0 {
		goto x
	}
	o = az
	goto q
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aF
	if aF == 0 {
		aY = C
		goto B
	}
	goto c
ao:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto as
	}
	cb = m.G22
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aI, cc)
	a = m.M
	if cd == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aJ = Fn4134(m, Z)
	a = m.M
	if aJ == 0 {
		goto y
	}
	g = aJ
	goto C
ap:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto at
	}
	cg = m.G22
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aM, ch)
	a = m.M
	if ci == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aN = Fn4134(m, aa)
	a = m.M
	if aN == 0 {
		goto z
	}
	h = aN
	goto D
aq:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto F
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, ck, b+64, int32(-2147483646), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto G
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if D == 0 {
		e = 1071
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto c
	}
	aY = D
	goto B
am:
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a4 + 1
au:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a5 + 1
av:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	t = m.Env.PyObject_VectorcallMethod(m, co, b+64, int32(-2147483647), a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		goto J
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	if a8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if t == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, cq, b+64, int32(-2147483645), int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto K
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if F == 0 {
		e = 1074
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto M
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		v = bf
		w = c
		goto t
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	v = bh
	w = c
	goto t
aj:
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	bn = 1074
	if bm != 0 {
		e = bn
		goto a
	}
	ab = c
	ac = bn
	goto k
}
func Fn4331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, o, bI, K, L, ab, N, ac, bJ, bK, ad, bL, ae, bM, af int32
	var O, ag, bN, p, ah, P, ai, bO, q, aj, Q, ak, bP, al, bQ, am int32
	var R, bR, S, bS, bT, an, ao, ap, T, aq, U, ar, bU, as, bV, bW int32
	var bX, r, at, bY, s, au, bZ, av, b0, b1, b2, b3, b4, V, W, X int32
	var Y, Z, aw, ax, ay, t, c, e, f, u, v, b5, az, b6, aA, b7 int32
	var w, b8, b9, ca, cb, aB, aC, aD, cc, aE, cd, aF, ce, cf, g, cg int32
	var aG, ch, aH, ci, cj, aI, aJ, aK, ck, aL, cl, aM, cm, cn, h, co int32
	var aN, cp, aO, cq, cr, aP, aQ, aR, i, cs, aS, ct, aT, cu, cv, aU int32
	var aV, aW, cw, aX, cx, aY, cy, cz, aZ, cA, a0, cB, a1, cC, cD, a2 int32
	var a3, a4, a5, cE, a6, cF, cG, a7, cH, a8, cI, a9, cJ, cK, ba, bb int32
	var bc, bd, j, k, be, bf, d, bg, l, x, bh, bi, y, bj, bk, z int32
	var bl, bm, A, bn, bo, B, bp, bq, C, br, bs, bt, D, cL, cM, cN int32
	var E, bu, bv, F, bw, bx, G, by, bz, H, bA, bB, I, bC, bD, J int32
	var bE, bF, bG, n int32
	var aa, cO, cP, cQ int64
	_, _ = ca, cN
	bH = m.G0
	b = bH - 128
	m.G0 = b
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	o = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	cO = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cQ
	if l3 == 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto d
	}
	if K == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27635
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, w+124861, b)
	a = m.M
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	if bz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto g
	}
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
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if J == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bG = m.G1
	Fn4121(m, bG+91197, 1272, bG+3506)
	a = m.M
	n = 0
c:
	m.G0 = b + 128
	return n
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27635
	cL = m.G15
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, D+124861, b+32)
	a = m.M
	goto d
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if C == 0 {
		n = l
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < br {
		n = l
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	n = l
	goto c
a:
	bg = m.G1
	Fn4121(m, bg+91197, d, bg+3506)
	a = m.M
	l = 0
	goto j
v:
	if 0 <= aB {
		goto E
	}
	j = 1311
	k = f
p:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		d = j
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		d = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = j
	goto a
F:
	cb = m.Env.PyObject_SetAttr(m, c, az, f)
	a = m.M
	aB = cb
	goto v
q:
	b5 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[39])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b6)+76))
	if aA == 0 {
		goto F
	}
	b7 = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, c, az, f)
	a = m.M
	aB = b7
	goto v
w:
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		t = V
		c = W
		e = X
		f = aw
		u = Y
		v = Z
		goto q
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	t = V
	c = W
	e = X
	f = ay
	u = Y
	v = Z
	goto q
r:
	if l2 != 2 {
		goto D
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ar + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	bU = m.G18
	as = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < as {
		goto I
	}
	bV = m.G18
	*(*int32)(unsafe.Add(a, uint32(bV))) = as + 1
I:
	bW = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	bX = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[37])))
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = at + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	bY = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[38])))
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	bZ = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < av {
		goto L
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = av + 1
L:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b4 = m.G18
	V = r
	W = b2
	X = b3
	Y = s
	Z = b4
	goto w
s:
	bJ = m.G1
	bK = Fn4214(m, l3, l1+l2<<2, b+64, b+96, l2, K, bJ+94045)
	a = m.M
	if bK < 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad != 0 {
		O = ad
		goto M
	}
	bL = m.G18
	ae = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ae {
		goto N
	}
	bM = m.G18
	*(*int32)(unsafe.Add(a, uint32(bM))) = ae + 1
N:
	af = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	O = af
M:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ag != 0 {
		P = ag
		goto O
	}
	bN = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[37])))
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	P = p
O:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ai != 0 {
		Q = ai
		goto Q
	}
	bO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[38])))
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	Q = q
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ak != 0 {
		R = ak
		goto S
	}
	bP = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < al {
		goto T
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = al + 1
T:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	R = am
S:
	if 1 < uint32(l2) {
		goto x
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bR == 0 {
		bt = l2
		goto u
	}
	S = l2 + 1
	if S == 2 {
		goto x
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b+96+S<<2)))
	if bS == 0 {
		bt = S
		goto u
	}
x:
	bT = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if R == bT {
		V = P
		W = ao
		X = an
		Y = Q
		Z = O
		goto w
	}
	ap = m.Env.PyObject_GetIter(m, R)
	a = m.M
	if ap != 0 {
		t = P
		c = ao
		e = an
		f = ap
		u = Q
		v = O
		goto q
	}
	d = 1311
	goto a
t:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	goto s
C:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	goto t
E:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	cc = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[40])))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aF == 0 {
		goto W
	}
	ce = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, e, aE)
	a = m.M
	g = ce
X:
	if g != 0 {
		goto Y
	}
	d = 1312
	goto a
W:
	cf = m.Env.PyObject_GetAttr(m, e, aE)
	a = m.M
	g = cf
	goto X
Y:
	cg = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[41])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ch)+76))
	if aH == 0 {
		goto Z
	}
	ci = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, g)
	a = m.M
	aI = ci
aa:
	if 0 <= aI {
		goto ab
	}
	j = 1312
	k = g
	goto p
Z:
	cj = m.Env.PyObject_SetAttr(m, c, aG, g)
	a = m.M
	aI = cj
	goto aa
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	ck = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[42])))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aM == 0 {
		goto ac
	}
	cm = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, e, aL)
	a = m.M
	h = cm
ad:
	if h != 0 {
		goto ae
	}
	d = 1313
	goto a
ac:
	cn = m.Env.PyObject_GetAttr(m, e, aL)
	a = m.M
	h = cn
	goto ad
ae:
	co = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[43])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cp)+76))
	if aO == 0 {
		goto af
	}
	cq = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, h)
	a = m.M
	aP = cq
ag:
	if 0 <= aP {
		goto ah
	}
	j = 1313
	k = h
	goto p
af:
	cr = m.Env.PyObject_SetAttr(m, c, aN, h)
	a = m.M
	aP = cr
	goto ag
ah:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		d = 1314
		goto a
	}
	cs = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[44])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ct)+76))
	if aT == 0 {
		goto ai
	}
	cu = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, i)
	a = m.M
	aU = cu
aj:
	if 0 <= aU {
		goto ak
	}
	j = 1314
	k = i
	goto p
ai:
	cv = m.Env.PyObject_SetAttr(m, c, aS, i)
	a = m.M
	aU = cv
	goto aj
ak:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	cw = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[45])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cx)+76))
	if aY == 0 {
		goto al
	}
	cy = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aX, t)
	a = m.M
	aZ = cy
am:
	if 0 <= aZ {
		goto an
	}
	d = 1315
	goto a
al:
	cz = m.Env.PyObject_SetAttr(m, c, aX, t)
	a = m.M
	aZ = cz
	goto am
an:
	cA = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[46])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if a1 == 0 {
		goto ao
	}
	cC = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, u)
	a = m.M
	a2 = cC
ap:
	if 0 <= a2 {
		goto aq
	}
	d = 1316
	goto a
ao:
	cD = m.Env.PyObject_SetAttr(m, c, a0, u)
	a = m.M
	a2 = cD
	goto ap
aq:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[47])))
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[48])))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cE)+76))
	if a6 == 0 {
		goto ar
	}
	cF = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, a4)
	a = m.M
	a7 = cF
as:
	if 0 <= a7 {
		goto at
	}
	d = 1317
	goto a
ar:
	cG = m.Env.PyObject_SetAttr(m, c, a5, a4)
	a = m.M
	a7 = cG
	goto as
at:
	cH = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[49])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cI)+76))
	if a9 == 0 {
		goto au
	}
	cJ = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, c, a8, v)
	a = m.M
	ba = cJ
av:
	if 0 <= ba {
		goto aw
	}
	d = 1318
	goto a
au:
	cK = m.Env.PyObject_SetAttr(m, c, a8, v)
	a = m.M
	ba = cK
	goto av
aw:
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		l = bb
		goto j
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	l = bd
	goto j
}
func Fn4341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bM, b, bN, Q, R, af, bO, bP, l, K, bQ, bR, bS, L, ag int32
	var e, ah, bT, S, bU, A, ai, N, bV, bW, bX, aj, ak, al, bY, bZ int32
	var b0, am, h, an, ao, b1, b2, ap, B, aq, ar, b3, b4, T, U, as int32
	var at, au, av, aw, C, p, ax, b5, b6, c, ay, az, aA, aB, aC, aD int32
	var aE, b7, b8, aF, b9, V, aG, aH, W, ca, cb, cc, cd, aI, aJ, aK int32
	var aL, ce, cf, cg, X, aM, Y, aN, D, aO, aP, f, aQ, aR, ch, aS int32
	var E, aT, ci, cj, aU, aV, aW, aX, aY, aZ, ck, a0, cl, cm, cn, a1 int32
	var d, a2, co, Z, cp, F, a3, a4, cq, cr, cs, a5, i, ct, a6, cu int32
	var a7, cv, cw, n, a8, a9, ba, bb, bc, bd, cx, aa, cy, be, cz, cA int32
	var cB, cC, q, G, cD, cE, H, bf, bg, ab, bh, bi, cF, bj, cG, bk int32
	var cH, cI, g, bl, bm, cJ, cK, O, bn, ac, bo, bp, bq, br, bs, bt int32
	var bu, bv, j, bw, r, s, t, bx, by, u, v, I, w, bz, bA, bB int32
	var bC, bD, bE, bF, x, o, bG, ad, y, z, bH, bI, k, P, bJ, bK int32
	var bL, J int32
	var cL int64
	_, _, _, _, _ = bS, bX, cd, cg, cn
	ae = 0
	bM = m.G0
	b = bM - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	bN = m.G1
	cL = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cL
	if l3 == ae {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 63793
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N + 125320
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, N+124861, b+48)
	a = m.M
b:
	bL = m.G1
	Fn4121(m, bL+63775, 1369, bL+3506)
	a = m.M
	J = 0
g:
	m.G0 = b + 128
	return J
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P == 0 {
		J = k
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		J = k
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bK
	if bK != 0 {
		J = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	J = k
	goto g
h:
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bH {
		k = y
		goto d
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bI
	if bI != 0 {
		k = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = y
	goto d
c:
	bG = m.G1
	Fn4121(m, bG+63775, x, bG+3506)
	a = m.M
	ad = 0
	if o == ad {
		k = ad
		goto d
	}
	y = ad
	z = o
	goto h
q:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	x = bD
	o = bF
	goto c
j:
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	if v != 0 {
		goto M
	}
	x = u
	o = w
	goto c
i:
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bx {
		x = r
		o = t
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = by
	if by == 0 {
		bD = r
		bE = s
		bF = t
		goto q
	}
	x = r
	o = t
	goto c
e:
	a2 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[25])))
	Z = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[54])))
	cp = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, co, Z, cp)
	a = m.M
	if F == 0 {
		goto N
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		i = F
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a3 + 1
	i = F
s:
	ct = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[55])))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if a7 == 0 {
		goto O
	}
	cv = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, i, a6)
	a = m.M
	n = cv
P:
	if n != 0 {
		goto Q
	}
	r = 1371
	s = i
	t = d
	goto i
f:
	a1 = m.G1
	Fn4121(m, a1+63775, 1370, a1+3506)
	a = m.M
	k = 0
	goto d
k:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
R:
	ao = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	ap = 0
	B = m.Env.PyObject_VectorcallMethod(m, b2, b+112, int32(-2147483646), ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if B != 0 {
		goto S
	}
	u = 1370
	v = 0
	I = h
	w = ap
	goto j
T:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto U
	}
	bY = m.G22
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, al, bZ)
	a = m.M
	if b0 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	am = Fn4134(m, S)
	a = m.M
	if am == 0 {
		goto f
	}
	h = am
	goto k
V:
	if l == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
l:
	ah = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[25])))
	S = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[51])))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bT, S, bU)
	a = m.M
	if A == 0 {
		goto T
	}
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ai {
		h = A
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ai + 1
	h = A
	goto k
o:
	if l2 != 1 {
		goto L
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	e = L
	goto l
p:
	bO = m.G1
	bP = Fn4214(m, l3, l1+l2<<2, b+112, b+108, l2, Q, bO+63793)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bP < 0 {
		goto V
	}
	if l2 != 0 {
		e = l
		goto l
	}
	if l != 0 {
		e = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K + 63793
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K + 125320
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, K+124861, b+80)
	a = m.M
	goto b
K:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	goto p
S:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b4 = m.G12
	if b3 == b4 {
		goto Y
	}
	aw = b + 116
	C = h
	p = 0
	ax = -2147483646
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	c = Fn4130(m, C, aw, ax)
	a = m.M
	if p == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if c == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = m.G13
	if aE == b7 {
		goto aa
	}
	b8 = m.G14
	if aE != b8 {
		goto ab
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aF != 1 {
		W = aF
		goto w
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(b9)))
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if aG <= 1073741823 {
		Y = V
		aN = aG
		goto x
	}
	D = V
y:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		d = D
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP == 0 {
		aW = c
		aX = D
		goto z
	}
	d = D
	goto e
Y:
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ac:
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = at + 1
ad:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto A
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aw = b + 112
	C = T
	p = U
	ax = 3
	goto Z
ae:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	ck = Fn4263(m)
	a = m.M
	if ck != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0 + 27635
	cl = m.G9
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, a0+53039, b+32)
	a = m.M
	goto f
z:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	d = aX
	goto e
af:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	ch = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ch)+112))
	E = m.T0[aS].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if E == 0 {
		goto ae
	}
	aT = 0
	ci = m.T0[aS].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cj = Fn4268(m, ci, 1)
	a = m.M
	if aT <= cj {
		goto ag
	}
	u = 1370
	v = f
	I = E
	w = aT
	goto j
D:
	r = 1370
	s = c
	t = 0
	goto i
ab:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto af
	}
	goto D
x:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
	D = Y
	goto y
ah:
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741824 <= aM {
		D = X
		goto y
	}
	Y = X
	aN = aM
	goto x
w:
	if W < 2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	ca = m.G1
	cb = m.G9
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, ca+124945, b)
	a = m.M
	goto D
aa:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH == 1 {
		goto ah
	}
	W = aH
	goto w
ai:
	aI = 0
	aJ = 1370
	if W < aI {
		r = aJ
		s = c
		t = aI
		goto i
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + 27635
	ce = m.G9
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, aL+53039, b+16)
	a = m.M
	r = aJ
	s = c
	t = aK
	goto i
ag:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		d = E
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		d = E
		goto e
	}
	aW = f
	aX = E
	goto z
a:
	bw = m.G1
	Fn4121(m, bw+63775, j, bw+3506)
	a = m.M
	y = 0
	z = d
	goto h
N:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto E
	}
	cq = m.G22
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, a4, cr)
	a = m.M
	if cs != 0 {
		goto aj
	}
	j = 1371
	goto a
E:
	a5 = Fn4134(m, Z)
	a = m.M
	if a5 != 0 {
		i = a5
		goto s
	}
	j = 1371
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
O:
	cw = m.Env.PyObject_GetAttr(m, i, a6)
	a = m.M
	n = cw
	goto P
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	ba = 0
	bb = Fn4342(m, d, n)
	a = m.M
	if !(ba <= bb) {
		u = 1371
		v = ba
		I = n
		w = d
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	if bb == 0 {
		goto ak
	}
	cx = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[56])))
	cy = m.G5
	if aa == cy {
		goto al
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(be)+84))
	cA = m.G27
	if be == cA {
		goto H
	}
	if cz&268435456 == 0 {
		goto H
	}
al:
	cB = m.Env.PyNumber_Remainder(m, aa, d)
	a = m.M
	q = cB
am:
	G = 1372
	if q == 0 {
		j = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	cD = m.G9
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	H = Fn4130(m, cE, b+116, -2147483647)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	if H == 0 {
		j = G
		goto a
	}
	ab = 0
	Fn4169(m, H, ab, ab, ab)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bh {
		j = G
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bi
	if bi != 0 {
		j = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	j = G
	goto a
ak:
	cF = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[57])))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bk == 0 {
		goto an
	}
	cH = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, e, bj)
	a = m.M
	g = cH
ao:
	bl = 1373
	if g == 0 {
		j = bl
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bm + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	O = m.Env.PyObject_VectorcallMethod(m, cK, b+112, int32(-2147483646), int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto n
	}
	ac = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		bp = ac
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo
aq:
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if O == 0 {
		j = bl
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	bt = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < bu {
		y = bt
		z = d
		goto h
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu + 1
	y = bv
	z = d
	goto h
H:
	cC = m.Env.PyUnicode_Format(m, aa, d)
	a = m.M
	q = cC
	goto am
an:
	cI = m.Env.PyObject_GetAttr(m, e, bj)
	a = m.M
	g = cI
	goto ao
M:
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(bB <= 1073741823) {
		x = u
		o = w
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		x = u
		o = w
		goto c
	}
	bD = u
	bE = v
	bF = w
	goto q
}
func Fn4413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bQ, b, bR, ad, ae, at, bS, bT, p, L, bU, bV, bW, N, au int32
	var c, av, aw, bX, bY, h, ax, ay, az, aA, O, bZ, b0, b1, aB, aC int32
	var aD, aE, aF, b2, b3, b4, b5, b6, aG, b7, b8, f, aH, aI, aJ, aK int32
	var aL, b9, ca, af, aM, aN, ag, ah, cb, ai, d, aO, P, cc, aj, q int32
	var cd, aP, ak, aQ, al, aR, ce, u, v, w, cf, aS, cg, aT, ch, ci int32
	var g, z, aU, aV, aW, aX, cj, ck, cl, cm, e, aY, aZ, a0, cn, co int32
	var a1, Q, a2, cp, cq, cr, a3, R, a4, a5, a6, cs, S, a7, ct, cu int32
	var cv, cw, a8, am, cx, a9, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, T, r, cJ, cK, an, ba, bb, cL, cM, i, cN, cO, ao, ap, bc int32
	var bd, be, bf, A, aq, bg, bh, B, bi, bj, C, cP, bk, bl, U, D int32
	var E, F, bm, V, W, X, Y, Z, bn, bo, j, k, l, n, aa, bp int32
	var bq, G, o, x, y, ab, br, bs, bt, bu, bv, ar, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, H, I, J, bJ, bK, s, t int32
	var bL, bM, ac, bN, bO, bP, K int32
	var cQ int64
	_, _, _ = bW, b1, b6
	as = 0
	bQ = m.G0
	b = bQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	bR = m.G1
	cQ = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cQ
	if l3 == as {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto a
	}
	if ad == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O + 11639
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O + 125320
	bZ = m.G15
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, O+124861, b+16)
	a = m.M
a:
	bP = m.G1
	Fn4121(m, bP+11621, 1750, bP+3506)
	a = m.M
	K = 0
d:
	m.G0 = b + 96
	return K
e:
	if t == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto g
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		K = s
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bN {
		K = s
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bO
	if bO != 0 {
		K = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	K = s
	goto d
h:
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bJ {
		s = H
		t = J
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bK
	if bK != 0 {
		s = H
		t = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	s = H
	t = J
	goto e
b:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	if v == by {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	if u == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	bF = 0
	bG = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < bH {
		H = bG
		I = d
		J = bF
		goto h
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = bH + 1
	H = bI
	I = d
	J = bF
	goto h
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < br {
		goto l
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bs
	if bs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto m
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	bv = m.G1
	Fn4121(m, bv+11621, G, bv+3506)
	a = m.M
	ar = 0
	if x == ar {
		s = ar
		t = y
		goto e
	}
	H = ar
	I = x
	J = y
	goto h
I:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+56))
	if aE == 0 {
		goto J
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if aF != 0 {
		goto K
	}
J:
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	b3 = m.G1
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, b3+65850, b)
	a = m.M
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = 1751
	aI = aG
L:
	aJ = 0
	V = aH
	W = h
	X = aJ
	Y = aI
	Z = aJ
M:
	bn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bn {
		j = V
		k = X
		l = Y
		n = Z
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bo
	if bo != 0 {
		j = V
		k = X
		l = Y
		n = Z
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	j = V
	k = X
	l = Y
	n = Z
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aa == 0 {
		G = j
		o = k
		x = l
		y = n
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bp {
		G = j
		o = k
		x = l
		y = n
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bq
	if bq != 0 {
		G = j
		o = k
		x = l
		y = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	G = j
	o = k
	x = l
	y = n
	goto c
N:
	if p == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
O:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	h = m.Env.PyObject_VectorcallMethod(m, bY, b+88, int32(-2147483647), aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	if h != 0 {
		goto I
	}
	aA = 0
	G = 1751
	o = az
	x = aA
	y = aA
	goto c
r:
	if l2 != 1 {
		goto H
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < au {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = au + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	c = N
	goto n
s:
	bS = m.G1
	bT = Fn4214(m, l3, l1+l2<<2, b+88, b+72, l2, ad, bS+11639)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bT < 0 {
		goto N
	}
	if l2 != 0 {
		c = p
		goto n
	}
	if p != 0 {
		c = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 11639
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 125320
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, L+124861, b+48)
	a = m.M
	goto a
G:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < at {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = at + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	goto s
R:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ca = m.G26
	if b9 != ca {
		goto S
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		aN = af
		goto T
	}
	aM = af + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	aN = aM
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	ai = aN
	d = f
U:
	if 1073741823 < ai {
		goto w
	}
	aO = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(P)+92))
	aj = cc
V:
	q = *(*int32)(unsafe.Add(a, uint32(aj)))
	if q == 0 {
		goto W
	}
	cd = m.G5
	if q != cd {
		goto X
	}
W:
	aP = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if aP != 0 {
		aj = aP
		goto V
	}
	ak = 0
	u = ak
	v = ak
	w = ak
Y:
	cf = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[44])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aT == 0 {
		goto Z
	}
	ch = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	g = ch
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	z = 0
	if g == z {
		S = z
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+52))
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+56))
	if aW == 0 {
		goto x
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if aX == 0 {
		goto x
	}
	cj = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, g, d)
	a = m.M
	e = cj
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	if e != 0 {
		goto ab
	}
	S = g
o:
	Fn4106(m, S)
	a = m.M
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	ct = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn4106(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	cu = m.G36
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = Fn4120(m, P, cv)
	a = m.M
	if cw != 0 {
		goto ac
	}
	D = 1753
	E = 0
	F = z
p:
	Fn4123(m, P, v, u, w)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bm == 0 {
		j = D
		k = E
		l = d
		n = F
		goto f
	}
	V = D
	W = bm
	X = E
	Y = d
	Z = F
	goto M
K:
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[59])))
	f = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, h, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	if f != 0 {
		goto R
	}
	aH = 1751
	aI = 0
	goto L
S:
	ag = m.Env.PyNumber_Long(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	if ag == 0 {
		ah = 0
		j = 1751
		k = ah
		l = ah
		n = ah
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = cb
	d = ag
	goto U
X:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ + 1
ad:
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aR {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aR + 1
ae:
	ce = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	u = q
	v = al
	w = ce
	goto Y
Z:
	ci = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	g = ci
	goto aa
x:
	if aV == 0 {
		goto af
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if ck != 0 {
		cl = Fn4259(m, g, d)
		a = m.M
		e = cl
		goto y
	}
af:
	cm = Fn4260(m, g, d)
	a = m.M
	e = cm
	goto y
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = m.G14
	if cn != co {
		goto ag
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 <= Q {
		goto A
	}
	if Q <= a1>>1 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q + 1
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cp+Q<<2))) = e
	goto b
A:
	a6 = 0
	cs = m.Env.PyList_Append(m, c, e)
	a = m.M
	if a6 <= cs {
		goto b
	}
	S = a6
	goto o
ag:
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	a3 = 0
	R = m.Env.PyObject_VectorcallMethod(m, cr, b+88, int32(-2147483646), a3)
	a = m.M
	if R == a3 {
		S = a0
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto b
ac:
	a8 = m.G1
	Fn4121(m, a8+11621, 1753, a8+3506)
	a = m.M
	Fn4122(m, P, b+80, b+84, b+76)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = m.G27
	if am != cx {
		goto ai
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		r = d
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a9 + 1
	r = d
B:
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[61])))
	an = m.Env.PyUnicode_Concat(m, cK, r)
	a = m.M
	if an != 0 {
		goto aj
	}
	D = 1755
	E = r
	F = z
	goto p
ai:
	cy = m.G26
	if am != cy {
		goto ak
	}
	cz = m.G26
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+44))
	cB = m.T0[cA].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	T = cB
C:
	if T != 0 {
		r = T
		goto B
	}
	D = 1755
	E = 0
	F = z
	goto p
ak:
	cC = m.G10
	if am == cC {
		cD = m.G10
		cE = *(*int32)(unsafe.Add(a, uint32(cD)+44))
		cF = m.T0[cE].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		T = cF
		goto C
	}
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[62])))
	cI = m.Env.PyObject_Format(m, d, cH)
	a = m.M
	T = cI
	goto C
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[63])))
	i = Fn4118(m, cM)
	a = m.M
	if i == 0 {
		goto al
	}
	cN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cO = m.G12
	if cN == cO {
		goto am
	}
	A = i
	aq = 0
	bg = -2147483647
	bh = b + 92
an:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	B = Fn4130(m, A, bh, bg)
	a = m.M
	Fn4106(m, aq)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bi {
		goto E
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	if bj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	if B != 0 {
		goto ao
	}
al:
	U = 0
q:
	D = 1756
	E = U
	F = an
	goto p
ao:
	C = 0
	cP = m.G5
	Fn4169(m, B, C, C, cP)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		U = C
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	if bl != 0 {
		U = C
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	U = C
	goto q
am:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bc {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bc + 1
ap:
	bd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bd {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bd + 1
aq:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	A = ao
	aq = ap
	bg = 2
	bh = b + 88
	goto an
}
func Fn5247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, bD, b, ac, L, N, ad, O, ae, P, af, bE, bF, ag, bG, ah int32
	var bH, ai, B, bI, Q, bJ, C, aj, R, S, ak, T, al, bK, am, bL int32
	var an, t, bM, ao, ap, bN, bO, bP, d, c, aq, ar, U, bQ, bR, bS int32
	var n, bT, bU, j, u, as, at, bV, bW, au, bX, av, bY, bZ, q, b0 int32
	var b1, aw, ax, b2, ay, b3, az, b4, b5, V, aA, aB, h, aC, b6, W int32
	var b7, v, aD, X, aE, Y, b8, o, aF, b9, ca, aG, aH, aI, aJ, aK int32
	var aL, cb, cc, cd, aM, aN, aO, aP, aQ, g, ce, cf, cg, ch, aR, aS int32
	var aT, k, w, l, ci, cj, Z, aa, aU, aV, aW, aX, x, aY, r, aZ int32
	var i, a0, a1, a2, a3, a4, a5, a6, a7, ck, cl, a8, a9, ab, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, e, f, bj, y, z, bk, bl, bm, s int32
	var p, bn, bo, D, bp, bq, E, br, bs, F, bt, bu, bv, G, cm, cn int32
	var co, H, bw, bx, I, by, bz, J, bA, bB, bC, A int32
	var cp, cq int64
	_, _, _ = bM, bP, co
	K = 0
	bD = m.G0
	b = bD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ac = m.G1
	cp = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	if l3 == K {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto g
	}
	if L == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 36797
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27635
	bM = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto N
	}
	ao = t + 6745
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	if l2 < 2 {
		goto P
	}
	ap = 3
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, t+124861, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < by {
		goto h
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bz
	if bz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bA {
		goto i
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bB
	if bB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bC = m.G1
	Fn5199(m, bC+36757, 33, bC+3164)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bx
	if bx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 36797
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27635
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, G+124861, b+32)
	a = m.M
	goto g
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
R:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+80))
	U = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[67])))
	bS = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[68])))
	n = Fn5190(m, bR, b+64, 1, bS, 2)
	a = m.M
	if n == 0 {
		goto f
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[66])))
	j = Fn5191(m, n, bU)
	a = m.M
	if j == 0 {
		goto S
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	if u == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	if u != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	bV = m.Env.PyObject_IsInstance(m, c, j)
	a = m.M
	switch bV + 1 {
	case 0:
		e = c
		f = 63
		goto a
	case 1:
		h = c
		goto w
	default:
	}
	bW = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[69])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if av == 0 {
		goto T
	}
	bY = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	q = bY
U:
	if q != 0 {
		goto V
	}
	e = c
	f = 64
a:
	bj = m.G1
	Fn5199(m, bj+36757, f, bj+3164)
	a = m.M
	y = e
	z = 0
x:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		s = y
		p = z
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		s = y
		p = z
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = y
	p = z
k:
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto y
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		A = p
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		A = p
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		A = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	A = p
	goto e
q:
	switch l2 + -2 {
	case 0:
		R = K
		goto z
	case 1:
		goto W
	default:
		goto M
	}
r:
	bE = m.G1
	bF = Fn5240(m, l3, l1+l2<<2, b+64, b+80, l2, L, bE+36797)
	a = m.M
	if bF < 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag != 0 {
		B = ag
		goto X
	}
	bG = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ah {
		goto Y
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = ah + 1
Y:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	B = ai
X:
	if 1 < uint32(l2) {
		d = B
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bI == 0 {
		bv = l2
		goto u
	}
	Q = l2 + 1
	if Q == 2 {
		d = B
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+80+Q<<2)))
	if bJ == 0 {
		bv = Q
		goto u
	}
	d = B
	goto b
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	goto r
t:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	goto s
L:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	goto t
z:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	if R != 0 {
		d = R
		goto b
	}
	bK = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < am {
		goto ae
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = am + 1
ae:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	d = an
	goto b
W:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aj {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aj + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	R = C
	goto z
N:
	ao = t + 7219
	goto O
P:
	ap = 2
	goto Q
f:
	bm = m.G1
	Fn5199(m, bm+36757, 61, bm+3164)
	a = m.M
	s = c
	p = 0
	goto k
A:
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	e = bg
	f = bi
	goto a
n:
	ce = m.G18
	if d == ce {
		goto B
	}
	cf = m.G17
	if d == cf {
		goto B
	}
	cg = m.G5
	if d != cg {
		goto ag
	}
B:
	ch = m.G18
	aS = base.B2i32(d == ch)
ah:
	if aS == 0 {
		goto ai
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
	l = d
c:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cj = m.G12
	if ci == cj {
		goto aj
	}
	x = g
	aY = b + 68
	r = 0
	aZ = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	i = Fn5202(m, x, aY, aZ)
	a = m.M
	if r == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	a6 = 69
	if i == 0 {
		e = h
		f = a6
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a7 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	a8 = m.Env.PyObject_VectorcallMethod(m, cl, b+64, int32(-2147483646), int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto p
	}
	ab = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		bb = ab
		goto am
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba
am:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if a8 == 0 {
		e = h
		f = a6
		goto a
	}
	y = h
	z = a8
	goto x
an:
	if Y <= 1073741823 {
		goto ao
	}
	e = c
	f = 67
	goto a
S:
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto f
ap:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto E
	}
	cb = m.G22
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aL, cc)
	a = m.M
	if cd != 0 {
		goto aq
	}
	e = h
	f = 69
	goto a
ar:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		Y = X
		goto as
	}
	aE = X + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	Y = aE
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	b8 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[71])))
	if o == 0 {
		goto an
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aF + 1
at:
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[72])))
	aG = m.Env.PyObject_VectorcallMethod(m, ca, b+64, int32(-2147483646), o)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto F
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto G
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	if aG != 0 {
		y = c
		z = aG
		goto x
	}
	e = c
	f = 67
	goto a
w:
	aC = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[73])))
	W = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[74])))
	b7 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b6, W, b7)
	a = m.M
	if v == 0 {
		goto ap
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		g = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aD + 1
	g = v
	goto n
T:
	bZ = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	q = bZ
	goto U
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto H
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if b1&268435456 == 0 {
		goto ar
	}
	b2 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[69])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if az == 0 {
		goto au
	}
	b4 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	V = b4
av:
	if V != 0 {
		goto aw
	}
	e = c
	f = 65
	goto a
au:
	b5 = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	V = b5
	goto av
aw:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto I
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	h = V
	goto w
E:
	aM = Fn5201(m, W)
	a = m.M
	if aM != 0 {
		g = aM
		goto n
	}
	e = h
	f = 69
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ao:
	aP = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	aQ = 67
	if aP != 0 {
		e = c
		f = aQ
		goto a
	}
	bg = c
	bh = c
	bi = aQ
	goto A
J:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if bd <= 1073741823 {
		goto ax
	}
	e = h
	f = 69
	goto a
ag:
	aR = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aR < 0 {
		goto J
	}
	aS = aR
	goto ah
ai:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		goto J
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		l = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	if w == 1073741823 {
		l = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	if w != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = k
	goto c
aj:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aU {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aU + 1
ay:
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aV {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aV + 1
az:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto K
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	x = Z
	aY = b + 64
	r = aa
	aZ = 3
	goto ak
ax:
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	bf = 69
	if be != 0 {
		e = h
		f = bf
		goto a
	}
	bg = h
	bh = g
	bi = bf
	goto A
}
func Fn5283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, ai, bs, D, aj, N, ak, O, al, bt, bu, P, am, Q, an int32
	var E, bv, bw, bx, by, bz, ao, R, S, ap, bA, aq, ar, T, o, p int32
	var bB, bC, bD, bE, as, h, U, at, bF, bG, au, bH, bI, bJ, e, bK int32
	var av, bL, aw, bM, bN, d, V, ax, r, bO, ay, bP, bQ, bR, W, bS int32
	var bT, az, bU, bV, aA, bW, F, X, aB, aC, aD, aE, s, bX, aF, Y int32
	var Z, aa, bY, bZ, ab, aG, b0, ac, b1, b2, aH, b3, b4, b5, b6, b7 int32
	var b8, b9, aI, ca, cb, aJ, cc, ad, cd, ce, cf, cg, ch, aK, ci, cj int32
	var ck, cl, cm, cn, aL, co, cp, cq, cr, aM, cs, ct, aN, ae, cu, cv int32
	var q, aO, c, aP, aQ, cw, cx, cy, cz, aR, aS, aT, j, aU, cA, cB int32
	var aV, aW, aX, cC, aY, cD, aZ, cE, cF, k, t, a0, a1, a2, a3, a4 int32
	var a5, a6, cG, a7, cH, a8, cI, cJ, G, af, l, cK, a9, ba, bb, bc int32
	var cL, cM, u, bd, be, ag, ah, v, w, x, bf, f, g, bg, bh, n int32
	var i, H, bi, bj, I, bk, bl, y, J, cN, cO, cP, K, bm, bn, L int32
	var bo, bp, bq, z, A int32
	var cQ int64
	var cR, cS, B, C float64
	_, _ = bx, cP
	br = m.G0
	b = br - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ai = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	cQ = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
	if l3 == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto g
	}
	if D == 0 {
		goto r
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto s
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 71429
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27635
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, E+124861, b)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	bq = m.G1
	Fn5199(m, bq+71361, 309, bq+3164)
	a = m.M
	z = 0
	A = b
i:
	m.G0 = A + 80
	return z
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bn
	if bn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 71429
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 27635
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, J+124861, b+32)
	a = m.M
	goto g
D:
	y = o + 2
	goto e
E:
	y = o + 3
	goto e
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	at = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bF = m.G16
	bG = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[69])))
	if at == bF {
		goto F
	}
	bH = m.G35
	if at != bH {
		goto G
	}
F:
	bI = Fn5253(m, U, au)
	a = m.M
	e = bI
H:
	if e == 0 {
		goto I
	}
	bK = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[69])))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aw == 0 {
		goto J
	}
	bM = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, h, av)
	a = m.M
	d = bM
K:
	V = 316
	ax = 0
	if d == ax {
		be = V
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bO = m.G10
	if r != bO {
		goto L
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = m.G10
	if ay != bP {
		goto M
	}
	cR = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cS = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bQ = m.G18
	if base.F64_ne(cS, cR) != 0 {
		goto a
	}
	c = bQ
b:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	cw = m.G18
	if c == cw {
		goto v
	}
	cx = m.G17
	if c == cx {
		goto v
	}
	cy = m.G5
	if c != cy {
		goto N
	}
v:
	cz = m.G18
	aT = base.B2i32(c == cz)
O:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT != 0 {
		goto P
	}
	if 1073741823 < j {
		goto w
	}
	aU = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+87)))
	if cB&2 != 0 {
		goto Q
	}
	aV = m.G17
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		f = aV
		g = b
		goto c
	}
	aX = m.G17
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	f = aX
	g = b
c:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		n = f
		i = g
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		n = f
		i = g
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = f
	i = g
l:
	H = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if H == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(i)+76))
	if I == 0 {
		z = n
		A = i
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		z = n
		A = i
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		z = n
		A = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	z = n
	A = i
	goto i
x:
	ao = (2 - l2) & 3
	if ao == 0 {
		T = l2
		goto R
	}
	R = l2
	S = b + 72 + l2<<2
	ap = ao
S:
	bA = *(*int32)(unsafe.Add(a, uint32(S)))
	if bA == 0 {
		y = R
		goto e
	}
	aq = R + 1
	ar = ap + -1
	if ar != 0 {
		R = aq
		S = S + 4
		ap = ar
		goto S
	}
	T = aq
R:
	if uint32(l2+1) < 3 {
		goto j
	}
	o = T
	p = b + 72 + T<<2
T:
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if bB == 0 {
		y = o
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bC != 0 {
		goto U
	}
	y = o + 1
	goto e
A:
	by = m.G1
	bz = Fn5240(m, l3, aj, b+56, b+72, l2, D, by+71429)
	a = m.M
	if bz < 0 {
		goto g
	}
	goto x
r:
	if l2 != 2 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto j
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	bt = m.G1
	bu = Fn5240(m, l3, aj, b+56, b+72, l2, D, bt+71429)
	a = m.M
	if bu < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto x
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto s
U:
	bD = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bD == 0 {
		goto D
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bE == 0 {
		goto E
	}
	as = o + 4
	if as != 2 {
		o = as
		p = p + 16
		goto T
	}
	goto j
G:
	bJ = m.Env.PyObject_GetItem(m, U, au)
	a = m.M
	e = bJ
	goto H
f:
	Fn5183(m, w)
	a = m.M
	Fn5183(m, v)
	a = m.M
	bf = m.G1
	Fn5199(m, bf+71361, x, bf+3164)
	a = m.M
	f = ax
	g = b
	goto c
n:
	v = 0
	w = ag
	x = ah
	goto f
t:
	ag = 0
	ah = be
	goto n
o:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		c = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aO + 1
	c = q
	goto b
p:
	cv = m.G17
	q = cv
	goto o
q:
	cu = m.G18
	if ae == 0 {
		q = cu
		goto o
	}
	goto p
d:
	aN = m.Env.PyObject_RichCompare(m, e, d, int32(2))
	a = m.M
	if aN != 0 {
		c = aN
		goto b
	}
	ag = d
	ah = V
	goto n
Z:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = cs - ct
	goto q
I:
	aM = m.G1
	Fn5199(m, aM+71361, 315, aM+3164)
	a = m.M
	n = 0
	i = b
	goto l
J:
	bN = m.Env.PyObject_GetAttr(m, h, av)
	a = m.M
	d = bN
	goto K
aa:
	cm = m.G32
	if r != cm {
		goto d
	}
	cn = m.G18
	if e == d {
		c = cn
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G32
	if aL != co {
		goto ab
	}
	cp = Fn5285(m, e, d)
	a = m.M
	c = cp
	goto b
ac:
	ck = m.G32
	if aJ != ck {
		goto d
	}
	cl = Fn5284(m, e, d)
	a = m.M
	c = cl
	goto b
a:
	cj = m.G17
	c = cj
	goto b
L:
	bU = m.G26
	if r != bU {
		goto ad
	}
	bV = m.G18
	if e == d {
		c = bV
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = m.G26
	if aA != bW {
		goto ae
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F != X {
		goto af
	}
	s = int32(uint32(F) >> 3)
ag:
	bX = m.G18
	if s == 0 {
		q = bX
		goto o
	}
	if s == 1 {
		goto Z
	}
	aF = s<<2 + 8
	Y = e + aF
	Z = s
	aa = d + aF
ah:
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bY - bZ
	if uint32(Z) < 2 {
		ae = ab
		goto q
	}
	aG = -4
	if ab == 0 {
		Y = Y + aG
		Z = Z + -1
		aa = aa + aG
		goto ah
	}
	ae = ab
	goto q
M:
	bR = m.G26
	if ay != bR {
		goto d
	}
	B = *(*float64)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(W) {
		goto ai
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bT = m.G18
	if base.F64_ne(B, base.F64_convert_i32_s(bS*(1-W&3))) != 0 {
		goto a
	}
	c = bT
	goto b
ai:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(B)<<1) {
		goto a
	}
	az = W & 3
	if base.F64_ge(B, float64(0)) == 0 {
		goto aj
	}
	if 1 < uint32(az) {
		goto a
	}
	if base.F64_lt(B, float64(1.073741824e+09)) == 0 {
		goto d
	}
	goto a
aj:
	if az == 0 {
		goto a
	}
	if base.F64_gt(B, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	goto a
ad:
	b3 = m.G27
	if r != b3 {
		goto ak
	}
	b4 = m.G18
	if e == d {
		c = b4
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b6 = m.G27
	if b5 != b6 {
		goto d
	}
	b7 = m.G17
	b8 = m.G18
	b9 = m.Env.PyUnicode_Equal(m, e, d)
	a = m.M
	if b9 != 0 {
		goto al
	}
	aI = b7
am:
	c = aI
	goto b
ae:
	b0 = m.G10
	if aA != b0 {
		goto d
	}
	C = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(ac) {
		goto an
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b2 = m.G18
	if base.F64_ne(C, base.F64_convert_i32_s(b1*(1-ac&3))) != 0 {
		goto a
	}
	c = b2
	goto b
af:
	aB = 3
	aC = F & aB
	if aC != X&aB {
		goto p
	}
	aD = 3
	aE = int32(uint32(F) >> (uint(aD) % 32))
	if base.B2i32(aE-int32(uint32(X)>>(uint(aD)%32)) != 0)&base.B2i32(aC != 1) != 0 {
		goto p
	}
	s = aE
	goto ag
an:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(C)<<1) {
		goto a
	}
	aH = ac & 3
	if base.F64_ge(C, float64(0)) == 0 {
		goto ao
	}
	if 1 < uint32(aH) {
		goto a
	}
	if base.F64_lt(C, float64(1.073741824e+09)) != 0 {
		goto a
	}
	goto d
ao:
	if aH == 0 {
		goto a
	}
	if base.F64_gt(C, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	goto a
ak:
	ca = m.G31
	if r != ca {
		goto aa
	}
	cb = m.G18
	if e == d {
		c = cb
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = m.G31
	if aJ != cc {
		goto ac
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ad != cd {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ce != cf {
		goto a
	}
	cg = m.G18
	if ad == 1 {
		c = cg
		goto b
	}
	ch = m.G18
	aK = 16
	ci = m.Env.Memcmp(m, e+aK, d+aK, ad)
	a = m.M
	if ci == 0 {
		c = ch
		goto b
	}
	goto a
al:
	aI = b8
	goto am
ab:
	cq = m.G31
	if aL != cq {
		goto d
	}
	cr = Fn5286(m, e, d)
	a = m.M
	c = cr
	goto b
N:
	aR = 0
	aS = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aS < aR {
		v = c
		w = aR
		x = V
		goto f
	}
	aT = aS
	goto O
Q:
	cC = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[69])))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aZ == 0 {
		goto ap
	}
	cE = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, h, aY)
	a = m.M
	k = cE
aq:
	t = 318
	if k == 0 {
		be = t
		goto t
	}
	a0 = 0
	a1 = m.Env.PySequence_Contains(m, e, k)
	a = m.M
	if a1 < a0 {
		v = k
		w = a0
		x = t
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	if a1 != 1 {
		goto ar
	}
	a4 = m.G18
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		f = a4
		g = b
		goto c
	}
	a6 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	f = a6
	g = b
	goto c
P:
	if !(j <= 1073741823) {
		f = c
		g = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		f = c
		g = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		f = c
		g = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	g = b
	goto c
ap:
	cF = m.Env.PyObject_GetAttr(m, h, aY)
	a = m.M
	k = cF
	goto aq
ar:
	cG = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[69])))
	cH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if a8 == 0 {
		goto as
	}
	cI = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, h, a7)
	a = m.M
	G = cI
at:
	af = 0
	if G == af {
		ag = af
		ah = t
		goto n
	}
	l = m.Env.PyList_New(m, int32(1))
	a = m.M
	if l == 0 {
		v = G
		w = af
		x = t
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(cK))) = G
	a9 = 0
	ba = m.Env.PySequence_Contains(m, e, l)
	a = m.M
	if a9 <= ba {
		goto au
	}
	v = a9
	w = l
	x = t
	goto f
as:
	cJ = m.Env.PyObject_GetAttr(m, h, a7)
	a = m.M
	G = cJ
	goto at
au:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto z
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	cL = m.G17
	cM = m.G18
	if ba == 1 {
		goto av
	}
	u = cL
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		f = u
		g = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bd + 1
	f = u
	g = b
	goto c
av:
	u = cM
	goto aw
}
func Fn5548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bF, b, aj, C, ak, R, al, S, am, T, an, bG, bH, U, ao int32
	var V, ap, W, aq, D, bI, bJ, bK, bL, bM, ar, as, X, Y, bN, Z int32
	var aa, l, n, bO, bP, bQ, bR, at, bS, au, av, f, s, bT, aw, bU int32
	var bV, c, ax, bW, bX, bY, bZ, ay, az, aA, k, aB, b0, aC, b1, aD int32
	var b2, b3, g, aE, t, ab, d, b4, aF, b5, ac, b6, u, aG, aH, b7 int32
	var b8, b9, aI, h, ca, cb, ad, ae, aJ, aK, aL, aM, v, o, aN, aO int32
	var E, aP, aQ, aR, aS, aT, aU, cc, aV, cd, aW, ce, cf, p, aX, aY int32
	var cg, aZ, ch, af, ci, w, a0, a1, cj, ck, cl, a2, e, cm, a3, cn int32
	var a4, co, cp, q, cq, cr, ag, ah, a5, a6, a7, a8, r, x, a9, ba int32
	var F, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, G, H, I int32
	var bn, bo, i, j, bp, y, z, bq, br, J, bs, bt, K, bu, bv, L int32
	var bw, bx, A, N, cs, ct, cu, O, by, bz, P, bA, bB, Q, bC, bD int32
	var bE, B int32
	var cv, cw int64
	_, _ = bK, cu
	ai = 0
	bF = m.G0
	b = bF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aj = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	if l3 == ai {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto s
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 56433
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 27635
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, D+124861, b)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bA {
		goto i
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		goto j
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	bE = m.G1
	Fn5410(m, bE+56406, 222, bE+2478)
	a = m.M
	B = 0
f:
	m.G0 = b + 96
	return B
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto e
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 56433
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 27635
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, N+124861, b+32)
	a = m.M
	goto d
L:
	A = n + 2
	goto c
M:
	A = n + 3
	goto c
N:
	A = l2 + Y
	goto c
g:
	bS = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[79])))
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aw == 0 {
		goto O
	}
	bU = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, s, au)
	a = m.M
	c = bU
P:
	ax = 232
	if c != 0 {
		goto Q
	}
	i = 0
	j = ax
a:
	bp = m.G1
	Fn5410(m, bp+56406, j, bp+2478)
	a = m.M
	y = i
	z = 0
R:
	if y == 0 {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bq {
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		goto l
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bu {
		goto m
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bv
	if bv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		B = z
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		B = z
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		B = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = z
	goto f
v:
	ar = 3
	as = l2 & ar
	if as == ar {
		aa = l2
		goto S
	}
	X = b + 64 + l2<<2
	Y = 0
T:
	bN = *(*int32)(unsafe.Add(a, uint32(X)))
	if bN == 0 {
		goto N
	}
	Z = Y + 1
	if as^Z != 3 {
		X = X + 4
		Y = Z
		goto T
	}
	aa = l2 + Z
S:
	if uint32(l2) < 3 {
		goto g
	}
	l = b + 64 + aa<<2
	n = aa
U:
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if bO == 0 {
		A = n
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bP != 0 {
		goto V
	}
	A = n + 1
	goto c
I:
	bL = m.G1
	bM = Fn5520(m, l3, ak, b+80, b+64, l2, C, bL+56433)
	a = m.M
	if bM < 0 {
		goto d
	}
	goto v
s:
	if l2 != 3 {
		goto K
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	goto g
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	bG = m.G1
	bH = Fn5520(m, l3, ak, b+80, b+64, l2, C, bG+56433)
	a = m.M
	if bH < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto v
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	goto t
J:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	goto u
V:
	bQ = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bQ == 0 {
		goto L
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bR == 0 {
		goto M
	}
	at = n + 4
	if at != 3 {
		l = l + 16
		n = at
		goto U
	}
	goto g
O:
	bV = m.Env.PyObject_GetAttr(m, s, au)
	a = m.M
	c = bV
	goto P
Q:
	bW = m.G18
	if c == bW {
		goto w
	}
	bX = m.G17
	if c == bX {
		goto w
	}
	bY = m.G5
	if c != bY {
		goto ac
	}
w:
	bZ = m.G18
	aA = base.B2i32(c == bZ)
ad:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA != 0 {
		goto ae
	}
	if 1073741823 < k {
		goto x
	}
	aB = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	b0 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[79])))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aD == 0 {
		goto af
	}
	b2 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, f, aC)
	a = m.M
	g = b2
ag:
	aE = 0
	if g == aE {
		i = aE
		j = ax
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = t + 1
	if t == 1073741823 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t == 0 {
		ab = g
		goto y
	}
	d = g
b:
	b4 = m.G5
	if d == b4 {
		goto n
	}
	aF = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[80])))
	ac = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[81])))
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, b5, ac, b6)
	a = m.M
	if u == 0 {
		goto ah
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		h = u
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aG + 1
	h = u
z:
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cb = m.G12
	if ca == cb {
		goto ai
	}
	v = h
	o = 0
	aN = b + 80 | 4
	aO = -2147483645
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	E = Fn5407(m, v, aN, aO)
	a = m.M
	if o == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if E == 0 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto n
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	cc = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[82])))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aW == 0 {
		goto ak
	}
	ce = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, f, aV)
	a = m.M
	p = ce
al:
	if p != 0 {
		goto am
	}
	i = d
	j = 235
	goto a
B:
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		i = H
		j = I
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		i = H
		j = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = H
	j = I
	goto a
ac:
	ay = 0
	az = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ay <= az {
		aA = az
		goto ad
	}
	G = c
	H = ay
	I = 232
	goto B
y:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	d = ab
	goto b
ae:
	if 1073741823 < k {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	if k == 1073741823 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		d = c
		goto b
	}
	ab = c
	goto y
af:
	b3 = m.Env.PyObject_GetAttr(m, f, aC)
	a = m.M
	g = b3
	goto ag
p:
	i = d
	j = 234
	goto a
ah:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto an
	}
	b7 = m.G22
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aH, b8)
	a = m.M
	if b9 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aI = Fn5413(m, ac)
	a = m.M
	if aI == 0 {
		goto p
	}
	h = aI
	goto z
ai:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aJ + 1
ao:
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
ap:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto C
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	v = ad
	o = ae
	aN = b + 80
	aO = 4
	goto aj
ak:
	cf = m.Env.PyObject_GetAttr(m, f, aV)
	a = m.M
	p = cf
	goto al
am:
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	cg = m.G5
	if p == cg {
		goto h
	}
	aZ = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[80])))
	af = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[83])))
	ci = *(*int32)(unsafe.Add(a, uint32(af)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ch, af, ci)
	a = m.M
	if w == 0 {
		goto aq
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		e = w
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a0 + 1
	e = w
E:
	cm = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[82])))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a4 == 0 {
		goto ar
	}
	co = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, f, a3)
	a = m.M
	q = co
as:
	if q != 0 {
		goto at
	}
	G = e
	H = d
	I = 236
	goto B
q:
	i = d
	j = 236
	goto a
h:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		bm = bj
		goto au
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	bm = bl
au:
	y = d
	z = bm
	goto R
aq:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto av
	}
	cj = m.G22
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, a1, ck)
	a = m.M
	if cl == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	a2 = Fn5413(m, af)
	a = m.M
	if a2 == 0 {
		goto q
	}
	e = a2
	goto E
ar:
	cp = m.Env.PyObject_GetAttr(m, f, a3)
	a = m.M
	q = cp
	goto as
at:
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = m.G12
	if cq == cr {
		goto aw
	}
	r = 0
	x = e
	a9 = b + 80 | 4
	ba = -2147483645
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	F = Fn5407(m, x, a9, ba)
	a = m.M
	if r == 0 {
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		goto r
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bc
	if bc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	if F == 0 {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto h
aw:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a5 + 1
ay:
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a6 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6 + 1
az:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto H
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	r = ah
	x = ag
	a9 = b + 80
	ba = 4
	goto ax
}
func Fn6372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b1, b, at, I, au, Y, av, Z, aw, aa, ax, b2, b3, ab, ay int32
	var ac, az, ad, aA, J, b4, b5, b6, b7, b8, aB, aC, ae, af, b9, ag int32
	var ah, r, s, ca, cb, cc, cd, aD, t, aE, ce, cf, ai, cg, ch, u int32
	var aF, aG, v, aH, c, aI, aJ, aK, aL, aM, aN, aO, ci, cj, ck, cl int32
	var aP, aQ, cm, aR, K, cn, co, cp, aS, g, w, h, aT, cq, cr, aU int32
	var aV, aW, L, N, aj, cs, aX, ak, d, O, j, P, ct, cu, aY, cv int32
	var al, aZ, am, a0, an, a1, ao, a2, a3, cw, cx, cy, a4, a5, a6, cz int32
	var cA, i, ap, a7, a8, a9, cB, cC, ba, cD, cE, bb, bc, bd, be, bf int32
	var D, aq, bg, bh, bi, bj, bk, cF, cG, E, bl, bm, bn, bo, bp, bq int32
	var br, bs, F, cH, bt, Q, cI, cJ, cK, bu, ar, cL, bv, bw, bx, x int32
	var y, z, k, A, l, n, o, p, q, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, e, f, bL, B, C, bM, bN, R, bO, bP int32
	var S, bQ, bR, T, bS, bT, G, U, cM, cN, cO, V, bU, bV, W, bW int32
	var bX, X, bY, bZ, b0, H int32
	var cP, cQ int64
	_, _ = b6, cO
	as = 0
	b1 = m.G0
	b = b1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	at = m.G1
	cP = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	if l3 == as {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto d
	}
	if I == 0 {
		goto r
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 74651
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 27635
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, J+124861, b)
	a = m.M
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bW {
		goto i
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bX
	if bX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bY {
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bZ
	if bZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	b0 = m.G1
	Fn6245(m, b0+74606, 396, b0+3732)
	a = m.M
	H = 0
f:
	m.G0 = b + 96
	return H
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bU {
		goto e
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bV
	if bV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 74651
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 27635
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, U+124861, b+32)
	a = m.M
	goto d
N:
	G = s + 2
	goto b
O:
	G = s + 3
	goto b
P:
	G = l2 + af
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aE + 1
Q:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = m.Env.PyObject_VectorcallMethod(m, ch, b+80, int32(-2147483647), ai)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if u != 0 {
		goto R
	}
	e = ai
	f = 408
a:
	bL = m.G1
	Fn6245(m, bL+74606, f, bL+3732)
	a = m.M
	B = e
	C = 0
v:
	if B == 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	if bN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bO {
		goto l
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bP
	if bP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bR
	if bR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 0 {
		H = C
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bS {
		H = C
		goto f
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bT
	if bT != 0 {
		H = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	H = C
	goto f
w:
	aB = 3
	aC = l2 & aB
	if aC == aB {
		ah = l2
		goto S
	}
	ae = b + 56 + l2<<2
	af = 0
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if b9 == 0 {
		goto P
	}
	ag = af + 1
	if aC^ag != 3 {
		ae = ae + 4
		af = ag
		goto T
	}
	ah = l2 + ag
S:
	if uint32(l2) < 3 {
		goto g
	}
	r = b + 56 + ah<<2
	s = ah
U:
	ca = *(*int32)(unsafe.Add(a, uint32(r)))
	if ca == 0 {
		G = s
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cb != 0 {
		goto V
	}
	G = s + 1
	goto b
K:
	b7 = m.G1
	b8 = Fn6341(m, l3, au, b+80, b+56, l2, I, b7+74651)
	a = m.M
	if b8 < 0 {
		goto d
	}
	goto w
r:
	if l2 != 3 {
		goto M
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	goto g
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	b2 = m.G1
	b3 = Fn6341(m, l3, au, b+80, b+56, l2, I, b2+74651)
	a = m.M
	if b3 < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto w
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto s
L:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	goto t
V:
	cc = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cc == 0 {
		goto N
	}
	cd = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cd == 0 {
		goto O
	}
	aD = s + 4
	if aD != 3 {
		r = r + 16
		s = aD
		goto U
	}
	goto g
R:
	v = m.Env.PySet_New(m, cf)
	a = m.M
	if v != 0 {
		goto ac
	}
	aH = 0
	aI = aH
	aJ = aH
ad:
	aK = 0
	k = aI
	A = u
	l = aJ
	n = 408
	o = 0
	p = aK
	q = aK
n:
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bz
	if bz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if l == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bA {
		goto o
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	if bB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if q == 0 {
		goto p
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto p
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if p == 0 {
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if o == 0 {
		e = k
		f = n
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bG {
		e = k
		f = n
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bH
	if bH != 0 {
		e = k
		f = n
		goto a
	}
	bI = k
	bJ = n
	bK = o
ae:
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	e = bI
	f = bJ
	goto a
af:
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	ci = m.G18
	if c == ci {
		goto A
	}
	cj = m.G17
	if c == cj {
		goto A
	}
	ck = m.G5
	if c != ck {
		goto ag
	}
A:
	cl = m.G18
	aQ = base.B2i32(c == cl)
ah:
	if aQ == 0 {
		goto ai
	}
	cm = m.G1
	aR = 411
	K = m.Env.PyObject_Repr(m, ce)
	a = m.M
	if K == 0 {
		e = c
		f = aR
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[87])))
	co = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cp = m.G27
	if co == cp {
		g = K
		goto aj
	}
	aS = Fn6360(m, K, cn)
	a = m.M
	if aS == 0 {
		e = c
		f = aR
		goto a
	}
	g = aS
aj:
	w = 0
	h = m.Env.PyList_New(m, w)
	a = m.M
	if h == w {
		x = w
		y = w
		z = w
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = m.G14
	if aT == cq {
		goto ak
	}
	cr = m.G13
	if aT != cr {
		goto al
	}
ak:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		ak = aU
		d = c
		O = aU
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aV + 1
	aW = 0
	ak = aW
	d = c
	O = aW
B:
	j = ak
	P = 0
am:
	if O != 0 {
		goto an
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cu = m.G14
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ct != cu {
		goto ao
	}
	if aY <= j {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(cv+j<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if aZ < 1073741824 {
		an = al
		a1 = aZ
		goto C
	}
	ao = al
D:
	bs = j + 1
	F = ao
ap:
	Fn6225(m, P)
	a = m.M
	cH = m.G1
	bt = 0
	Q = m.Env.PyObject_Repr(m, F)
	a = m.M
	if Q == bt {
		goto E
	}
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[87])))
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cK = m.G27
	if cJ == cK {
		ar = Q
		goto aq
	}
	bu = Fn6360(m, Q, cI)
	a = m.M
	if bu == 0 {
		goto E
	}
	ar = bu
aq:
	cL = Fn6373(m, h, ar)
	a = m.M
	if cL == 0 {
		j = bs
		P = F
		goto am
	}
	x = ar
	y = d
	z = F
c:
	Fn6225(m, z)
	a = m.M
	k = c
	A = g
	l = w
	n = 411
	o = x
	p = y
	q = h
	goto n
ac:
	c = m.Env.PyNumber_Subtract(m, u, v)
	a = m.M
	if c != 0 {
		goto af
	}
	aI = 0
	aJ = v
	goto ad
ag:
	aP = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aP {
		aQ = aP
		goto ah
	}
	e = c
	f = 409
	goto a
E:
	x = bt
	y = d
	z = F
	goto c
ai:
	bv = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < bw {
		B = c
		C = bv
		goto v
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw + 1
	B = c
	C = bx
	goto v
al:
	L = 0
	N = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if N == L {
		x = L
		y = L
		z = L
		goto c
	}
	aj = 0
	cs = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cs)+112))
	if aX == aj {
		x = aj
		y = N
		z = aj
		goto c
	}
	ak = -1
	d = N
	O = aX
	goto B
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	Fn6225(m, P)
	a = m.M
	a6 = 411
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[88])))
	i = m.Env.PyUnicode_Join(m, cA, h)
	a = m.M
	if i != 0 {
		goto ar
	}
	ap = 0
	k = c
	A = g
	l = ap
	n = a6
	o = ap
	p = ap
	q = h
	goto n
an:
	a2 = m.T0[O].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if a2 != 0 {
		bs = j
		F = a2
		goto ap
	}
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto h
	}
	cw = m.G25
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = Fn6240(m, a3, cx)
	a = m.M
	if cy != 0 {
		goto as
	}
	x = 0
	y = d
	z = P
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(an))) = a1 + 1
	ao = an
	goto D
ao:
	if aY <= j {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16+j<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a0 {
		ao = am
		goto D
	}
	an = am
	a1 = a0
	goto C
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	a9 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	ba = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	cD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bc = 25
	bd = 31
	be = 2
	bf = 7
	D = Fn6364(m, b+80, 4, cD+cE+49, bb<<(uint(bc)%32)>>(uint(bd)%32)+int32(uint32(bb)>>(uint(be)%32))&bf|(ba<<(uint(bc)%32)>>(uint(bd)%32)+int32(uint32(ba)>>(uint(be)%32))&bf))
	a = m.M
	if D == 0 {
		aq = 0
		k = c
		A = g
		l = aq
		n = a6
		o = aq
		p = i
		q = aq
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	E = Fn6238(m, cG, b+76, -2147483647, bk)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	bn = 410
	if E == 0 {
		e = c
		f = bn
		goto a
	}
	bo = 0
	Fn6282(m, E, bo, bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		e = c
		f = bn
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	br = 410
	if bq != 0 {
		e = c
		f = br
		goto a
	}
	bI = c
	bJ = br
	bK = E
	goto ae
}
func Fn6380(m *base.Module) int32 {
	a := m.M
	var ay, b, J, c, q, az, aA, aB, aC, aD, K, k, aE, L, aF, aG int32
	var aH, aI, N, r, aJ, aK, aL, aM, aN, O, s, aO, aP, aQ, aR, aS int32
	var P, t, aT, aU, aV, aW, aX, Q, u, aY, aZ, a0, a1, a2, R, l int32
	var a3, S, a4, a5, a6, a7, T, v, a8, a9, ba, bb, bc, U, w, bd int32
	var be, bf, bg, bh, V, x, bi, bj, bk, bl, bm, W, y, bn, bo, bp int32
	var bq, br, X, n, bs, Y, bt, bu, bv, bw, Z, z, bx, by, bz, bA int32
	var bB, aa, A, bC, bD, bE, bF, bG, ab, B, bH, bI, bJ, bK, bL, ac int32
	var o, bM, bN, bO, bP, bQ, bR, ad, f, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, ae, p, b0, b1, b2, b3, b4, b5, af, C, b6, b7, b8, b9, ca int32
	var ag, D, cb, cc, cd, ce, cf, ah, E, cg, ch, ci, cj, ai, F, ck int32
	var cl, cm, cn, aj, d, co, cp, cq, cr, cs, ct, cu, cv, cw, ak, g int32
	var cx, cy, cz, cA, cB, cC, cD, cE, al, i, cF, cG, cH, cI, cJ, cK int32
	var cL, am, h, cM, cN, cO, an, cP, cQ, cR, cS, ao, j, cT, ap, cU int32
	var cV, cW, cX, aq, e, cY, cZ, c0, c1, ar, c2, c3, c4, c5, as, at int32
	var au, H, av, I, aw, ax, G int32
	var c6, c7, c8 int64
	ay = m.G0
	b = ay - 144
	m.G0 = b
	J = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		G = J
		goto b
	}
	q = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[93])))
	aC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[94])))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[95])))
	K = Fn6400(m, b+108, b+112, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[96]))) = K
	if K == 0 {
		goto a
	}
	k = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aE
	L = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	N = Fn6400(m, b+104, b+112, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101]))) = N
	if N == 0 {
		goto a
	}
	r = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[93])))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[104])))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	O = Fn6400(m, b+100, b+112, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106]))) = O
	if O == 0 {
		goto a
	}
	s = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[93])))
	aR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[104])))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[105])))
	P = Fn6400(m, b+96, b+112, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[108]))) = P
	if P == 0 {
		goto a
	}
	t = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[93])))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[104])))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[105])))
	Q = Fn6400(m, b+92, b+112, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[110]))) = Q
	if Q == 0 {
		goto a
	}
	u = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[93])))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[94])))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[112])))
	R = Fn6400(m, b+88, b+112, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[113]))) = R
	if R == 0 {
		goto a
	}
	l = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[93])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[115])))
	T = Fn6400(m, b+84, b+112, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[116]))) = T
	if T == 0 {
		goto a
	}
	v = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[93])))
	bb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104])))
	bc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[119])))
	U = Fn6400(m, b+80, b+112, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[120]))) = U
	if U == 0 {
		goto a
	}
	w = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[93])))
	bg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[104])))
	bh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[119])))
	V = Fn6400(m, b+76, b+112, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[122]))) = V
	if V == 0 {
		goto a
	}
	x = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[93])))
	bl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[104])))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[119])))
	W = Fn6400(m, b+72, b+112, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[124]))) = W
	if W == 0 {
		goto a
	}
	y = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[93])))
	bq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[94])))
	br = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[126])))
	X = Fn6400(m, b+68, b+112, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[127]))) = X
	if X == 0 {
		goto a
	}
	n = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bs
	Y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	bt = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93])))
	bv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99])))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	Z = Fn6400(m, b+64, b+112, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130]))) = Z
	if Z == 0 {
		goto a
	}
	z = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[93])))
	bA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[104])))
	bB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[119])))
	aa = Fn6400(m, b+60, b+112, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[132]))) = aa
	if aa == 0 {
		goto a
	}
	A = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[93])))
	bF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[104])))
	bG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[119])))
	ab = Fn6400(m, b+56, b+112, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[134]))) = ab
	if ab == 0 {
		goto a
	}
	B = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[93])))
	bK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[104])))
	bL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[119])))
	ac = Fn6400(m, b+52, b+112, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[136]))) = ac
	if ac == 0 {
		goto a
	}
	o = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	bR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	ad = Fn6400(m, b+48, b+112, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[141]))) = ad
	if ad == 0 {
		goto a
	}
	f = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	ae = Fn6400(m, b+44, b+112, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148]))) = ae
	if ae == 0 {
		goto a
	}
	p = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[93])))
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[151])))
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[152])))
	af = Fn6400(m, b+40, b+112, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153]))) = af
	if af == 0 {
		goto a
	}
	C = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[93])))
	b9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[155])))
	ca = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[156])))
	ag = Fn6400(m, b+36, b+112, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[157]))) = ag
	if ag == 0 {
		goto a
	}
	D = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[93])))
	ce = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[159])))
	cf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[160])))
	ah = Fn6400(m, b+32, b+112, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[161]))) = ah
	if ah == 0 {
		goto a
	}
	E = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cg
	c6 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(c6, int64(32))
	ch = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[93])))
	ci = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[164])))
	cj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[165])))
	ai = Fn6400(m, b+28, b+112, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[166]))) = ai
	if ai == 0 {
		goto a
	}
	F = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ck
	c7 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(c7, int64(32))
	cl = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[93])))
	cm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[168])))
	cn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[169])))
	aj = Fn6400(m, b+24, b+112, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[170]))) = aj
	if aj == 0 {
		goto a
	}
	d = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	ak = Fn6400(m, b+20, b+112, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174]))) = ak
	if ak == 0 {
		goto a
	}
	g = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[179])))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	al = Fn6400(m, b+16, b+112, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181]))) = al
	if al == 0 {
		goto a
	}
	i = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	cK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[183])))
	am = Fn6400(m, b+12, b+112, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184]))) = am
	if am == 0 {
		goto a
	}
	h = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cO
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	cP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	ao = Fn6400(m, b+8, b+112, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[191]))) = ao
	if ao == 0 {
		goto a
	}
	j = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cT
	c8 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = c8
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	cU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[195])))
	cX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[196])))
	aq = Fn6400(m, b+4, b+112, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[197]))) = aq
	if aq == 0 {
		goto a
	}
	e = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c1
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	as = Fn6400(m, b, b+112, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202]))) = as
	if as == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		G = 0
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	H = 0
	if au == H {
		ax = H
		goto c
	}
	G = H
b:
	m.G0 = b + 144
	return G
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	G = ax
	goto b
a:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		G = J
		goto b
	}
	I = -1
	aw = av + I
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		G = I
		goto b
	}
	ax = I
	goto c
}
func Fn7458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bC, c, bD, P, Q, ak, R, bE, bF, o, G, bG, bH, bI, H int32
	var al, b, am, bJ, S, bK, u, an, I, bL, bM, bN, ao, ap, aq, ar int32
	var bO, bP, bQ, T, bR, U, v, as, at, bS, V, bT, w, au, av, aw int32
	var bU, bV, bW, W, bX, X, x, ax, ay, bY, az, bZ, aA, b0, b1, d int32
	var aB, b2, Y, b3, y, aC, aD, b4, b5, b6, aE, l, aF, J, aG, aH int32
	var i, b7, Z, p, b8, aI, aa, aJ, ab, aK, b9, n, e, f, ca, cb int32
	var cc, cd, aL, aM, ac, aN, aO, aP, ce, ad, cf, z, aQ, aR, cg, ch int32
	var ci, aS, q, aT, aU, aV, cj, K, ae, ck, cl, aW, aX, aY, A, aZ int32
	var L, a0, a1, a2, a3, a4, a5, af, a6, a7, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, N, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, cv, ag int32
	var cw, B, bi, bj, cx, cy, cz, bk, j, cA, cB, ah, ai, bl, bm, bn int32
	var bo, t, C, bp, bq, br, bs, bt, bu, bv, g, h, bw, r, s, D int32
	var E, bx, by, k, O, bz, bA, bB, F int32
	var cC int64
	_, _ = bI, bN
	aj = 0
	bC = m.G0
	c = bC - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aj
	bD = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cC
	if l3 == aj {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto b
	}
	if P == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1135
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I + 125320
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, I+124861, c)
	a = m.M
b:
	bB = m.G1
	Fn7353(m, bB+1109, 334, bB+2057)
	a = m.M
	F = 0
g:
	m.G0 = c + 64
	return F
c:
	O = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if O == 0 {
		F = k
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		F = k
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		F = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	F = k
	goto g
i:
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		k = D
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	if by != 0 {
		k = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	k = D
	goto c
d:
	if s == 0 {
		k = r
		goto c
	}
	D = r
	E = s
	goto i
a:
	bw = m.G1
	Fn7353(m, bw+1109, h, bw+2057)
	a = m.M
	r = 0
	s = g
	goto d
h:
	g = 0
	h = 339
	goto a
j:
	bY = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[204])))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aA == 0 {
		goto R
	}
	b0 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, b, az)
	a = m.M
	d = b0
S:
	if d != 0 {
		goto T
	}
	g = 0
	h = 341
	goto a
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ay {
		k = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 1
	k = b
	goto c
k:
	at = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[205])))
	V = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[206])))
	bT = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bS, V, bT)
	a = m.M
	if w == 0 {
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if au < 1073741824 {
		goto V
	}
	if b == w {
		goto e
	}
	goto j
v:
	if 1073741823 < U {
		goto w
	}
	as = U + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	if b != v {
		goto k
	}
	goto e
W:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto X
	}
	bO = m.G22
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, ar, bP)
	a = m.M
	if bQ == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	T = Fn7355(m, S)
	a = m.M
	if T == 0 {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	U = bR
	v = T
	goto v
Y:
	aq = an + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	U = aq
	v = u
	goto v
Z:
	if o == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
l:
	am = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[205])))
	S = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[207])))
	bK = *(*int32)(unsafe.Add(a, uint32(S)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, S, bK)
	a = m.M
	if u == 0 {
		goto W
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if an < 1073741824 {
		goto Y
	}
	if b != u {
		goto k
	}
	goto e
t:
	if l2 != 1 {
		goto Q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = H
	b = H
	goto l
u:
	R = 0
	bE = m.G1
	bF = Fn7404(m, l3, l1+l2<<2, c+56, R, c+52, l2, P, bE+1135, R)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bF < R {
		goto Z
	}
	if l2 != 0 {
		b = o
		goto l
	}
	if o != 0 {
		b = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G + 1135
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G + 125320
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, G+124861, c+32)
	a = m.M
	goto b
P:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Q
	goto u
w:
	if b == v {
		goto e
	}
	goto k
x:
	if 1073741823 < X {
		goto y
	}
	ax = X + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	if b != x {
		goto j
	}
	goto e
U:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ac
	}
	bU = m.G22
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, aw, bV)
	a = m.M
	if bW == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	W = Fn7355(m, V)
	a = m.M
	if W == 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bX
	x = W
	goto x
V:
	av = au + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	X = av
	x = w
	goto x
y:
	if b != x {
		goto j
	}
	goto e
R:
	b1 = m.Env.PyObject_GetAttr(m, b, az)
	a = m.M
	d = b1
	goto S
T:
	aB = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[205])))
	Y = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[208])))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, b2, Y, b3)
	a = m.M
	if y == 0 {
		goto ad
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		l = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aC + 1
	l = y
z:
	aF = m.Env.PySequence_Contains(m, l, d)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if aF < 0 {
		goto ae
	}
	if 1073741823 < J {
		goto A
	}
	aG = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	if aF != 1 {
		goto af
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		D = b
		E = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	D = b
	E = d
	goto i
ad:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto B
	}
	b4 = m.G22
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, aD, b5)
	a = m.M
	if b6 != 0 {
		goto ag
	}
	g = d
	h = 342
	goto a
B:
	aE = Fn7355(m, Y)
	a = m.M
	if aE != 0 {
		l = aE
		goto z
	}
	g = d
	h = 342
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
f:
	bh = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[205])))
	ag = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[209])))
	cw = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cv, ag, cw)
	a = m.M
	if B == 0 {
		goto ah
	}
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		j = B
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bi + 1
	j = B
C:
	cA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cB = m.G12
	if cA == cB {
		goto ai
	}
	t = 0
	C = j
	bp = -2147483647
	bq = c + 60
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	br = Fn7346(m, C, bq, bp)
	a = m.M
	if t == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto D
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	if br != 0 {
		r = br
		s = d
		goto d
	}
	g = d
	h = 352
	goto a
E:
	if e == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if n == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if f == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto f
F:
	Fn7332(m, a6)
	a = m.M
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = Fn7418(m, i, cn)
	a = m.M
	if co != 0 {
		goto G
	}
	cp = m.G9
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = Fn7418(m, i, cq)
	a = m.M
	if cr != 0 {
		goto G
	}
	cs = m.G6
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = Fn7418(m, i, ct)
	a = m.M
	if cu == 0 {
		goto ak
	}
G:
	N = *(*int32)(unsafe.Add(a, uint32(i)+88))
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = a8
	if N == a8 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a9 {
		goto p
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ba
	if ba != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	Fn7419(m, i, e, n, f)
	a = m.M
	goto f
q:
	a6 = af
	a7 = 345
	goto F
H:
	if aO != 0 {
		goto E
	}
	aP = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[205])))
	ad = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[210])))
	cf = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, ce, ad, cf)
	a = m.M
	if z == 0 {
		goto al
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		q = z
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ + 1
	q = z
I:
	aT = m.Env.PySequence_Contains(m, q, d)
	a = m.M
	if aT < 0 {
		af = q
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto J
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if aT != 1 {
		goto E
	}
	cj = m.G13
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if d != cj {
		goto am
	}
	if 1073741823 < K {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 1
an:
	A = b
ao:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+92))
	L = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = n
	if L == 0 {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a0 {
		goto r
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a1
	if a1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	if e == 0 {
		goto s
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto s
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if f != 0 {
		goto ap
	}
	r = A
	s = d
	goto d
ae:
	ac = 342
	if 1073741823 < J {
		g = d
		h = ac
		goto a
	}
	aN = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		g = d
		h = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = d
	h = ac
	goto a
af:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	Z = b7
aq:
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	if p == 0 {
		goto ar
	}
	b8 = m.G5
	if p != b8 {
		goto as
	}
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aI != 0 {
		Z = aI
		goto aq
	}
	aa = 0
	n = aa
	e = aa
	f = aa
at:
	ca = m.G18
	if b == ca {
		goto K
	}
	cb = m.G17
	if b == cb {
		goto K
	}
	cc = m.G5
	if b != cc {
		goto au
	}
K:
	cd = m.G18
	aO = base.B2i32(b == cd)
	goto H
as:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ + 1
av:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aK {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aK + 1
aw:
	b9 = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	n = p
	e = ab
	f = b9
	goto at
au:
	aL = 0
	aM = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if aL <= aM {
		aO = aM
		goto H
	}
	af = aL
	goto q
L:
	af = 0
	goto q
al:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto ax
	}
	cg = m.G22
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aR, ch)
	a = m.M
	if ci == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	aS = Fn7355(m, ad)
	a = m.M
	if aS == 0 {
		goto L
	}
	q = aS
	goto I
am:
	if 1073741823 < K {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 1
ay:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ae
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	aW = m.Env.PyObject_VectorcallMethod(m, cl, c+56, int32(-2147483647), ae)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aX {
		goto M
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	if aY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
M:
	if aW != 0 {
		A = aW
		goto ao
	}
	a6 = ae
	a7 = 347
	goto F
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(a4 <= 1073741823) {
		r = A
		s = d
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		r = A
		s = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = A
	s = d
	goto d
ak:
	Fn7419(m, i, e, n, f)
	a = m.M
	g = d
	h = a7
	goto a
ah:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto N
	}
	cx = m.G22
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, bj, cy)
	a = m.M
	if cz != 0 {
		goto az
	}
	g = d
	h = 352
	goto a
N:
	bk = Fn7355(m, ag)
	a = m.M
	if bk != 0 {
		j = bk
		goto C
	}
	g = d
	h = 352
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
ai:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bl {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bl + 1
aA:
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bm {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bm + 1
aB:
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto O
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	t = ai
	C = ah
	bp = 2
	bq = c + 56
	goto aj
}
func Fn7612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bL, b, ar, bM, F, as, W, at, X, au, bN, bO, Y, av, Z, aw int32
	var G, bP, bQ, bR, bS, bT, ax, aa, ab, ay, bU, az, aA, ac, q, r int32
	var bV, bW, bX, bY, aB, aC, c, ad, aD, x, bZ, ae, h, b0, aE, af int32
	var aF, ag, aG, b1, ah, s, t, ai, aH, aI, i, b2, b3, d, aJ, f int32
	var b4, b5, g, b6, b7, aj, ak, aK, aL, aM, aN, aO, y, al, aP, u int32
	var aQ, aR, b8, b9, ca, aS, aT, cb, cc, H, am, aU, aV, aW, aX, aY int32
	var an, aZ, z, cd, ce, v, a0, a1, a2, a3, a4, I, a5, a6, a7, a8 int32
	var a9, J, ba, bb, bc, bd, be, bf, j, k, l, bg, ao, bh, bi, K int32
	var cf, cg, ch, bj, ap, ci, bk, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, L, n, A, cu, cv, B, bl, bm, bn, cw, cx, C, bo, bp int32
	var w, bq, br, o, e, N, bs, bt, O, bu, bv, P, bw, bx, by, bz int32
	var bA, aq, bB, Q, R, bC, bD, p, S, bE, bF, D, T, cy, cz, cA int32
	var U, bG, bH, V, bI, bJ, bK, E int32
	var cB int64
	_, _ = bR, cA
	bL = m.G0
	b = bL - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ar = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	cB = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cB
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
	as = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto r
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 37764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27635
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, G+124861, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	bK = m.G1
	Fn7487(m, bK+37733, 267, bK+1676)
	a = m.M
	E = 0
f:
	m.G0 = b + 96
	return E
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bG {
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bH
	if bH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 37764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 27635
	cy = m.G15
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, T+124861, b+32)
	a = m.M
	goto d
H:
	D = q + 2
	goto c
I:
	D = q + 3
	goto c
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	aD = b + 76
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+92))
	ae = bZ
J:
	h = *(*int32)(unsafe.Add(a, uint32(ae)))
	if h == 0 {
		goto K
	}
	b0 = m.G5
	if h != b0 {
		goto L
	}
K:
	aE = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aE != 0 {
		ae = aE
		goto J
	}
	af = 0
	ah = af
	s = af
	t = af
M:
	ai = 0
	aH = Fn7613(m, c, aC)
	a = m.M
	if ai <= aH {
		goto N
	}
	aI = 0
	j = 269
	k = aI
	l = aI
a:
	bg = 0
	ao = j
	bh = k
	bi = l
O:
	Fn7470(m, bg)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	Fn7470(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	Fn7470(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = Fn7588(m, x, cg)
	a = m.M
	if ch == K {
		o = ao
		e = ai
		goto b
	}
	bj = m.G1
	Fn7487(m, bj+37733, ao, bj+1676)
	a = m.M
	Fn7586(m, x, b+92, b+88, b+84)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = m.G27
	if ap != ci {
		goto P
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		n = c
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + 1
	n = c
s:
	A = 273
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[214])))
	B = m.Env.PyUnicode_Concat(m, cv, n)
	a = m.M
	if B != 0 {
		goto Q
	}
	o = A
	e = n
b:
	Fn7590(m, x, t, ah, s)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if N == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	if e == 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto l
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	bA = m.G1
	Fn7487(m, bA+37733, o, bA+1676)
	a = m.M
	aq = 0
	bB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bB == aq {
		p = aq
		goto m
	}
	Q = bB
	R = aq
R:
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		p = R
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		p = R
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	p = R
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		E = p
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		E = p
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		E = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	E = p
	goto f
t:
	ax = (2 - l2) & 3
	if ax == 0 {
		ac = l2
		goto S
	}
	aa = l2
	ab = b + 64 + l2<<2
	ay = ax
T:
	bU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bU == 0 {
		D = aa
		goto c
	}
	az = aa + 1
	aA = ay + -1
	if aA != 0 {
		aa = az
		ab = ab + 4
		ay = aA
		goto T
	}
	ac = az
S:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = ac
	r = b + 64 + ac<<2
U:
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if bV == 0 {
		D = q
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bW != 0 {
		goto V
	}
	D = q + 1
	goto c
E:
	bS = m.G1
	bT = Fn7579(m, l3, as, b+72, b+64, l2, F, bS+37764)
	a = m.M
	if bT < 0 {
		goto d
	}
	goto t
q:
	if l2 != 2 {
		goto G
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	goto g
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	bN = m.G1
	bO = Fn7579(m, l3, as, b+72, b+64, l2, F, bN+37764)
	a = m.M
	if bO < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
F:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto r
V:
	bX = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bX == 0 {
		goto H
	}
	bY = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bY == 0 {
		goto I
	}
	aB = q + 4
	if aB != 2 {
		q = aB
		r = r + 16
		goto U
	}
	goto g
L:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aF + 1
aa:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aG {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aG + 1
ab:
	b1 = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	ah = h
	s = b1
	t = ag
	goto M
N:
	if aH != 0 {
		goto ac
	}
	i = 270
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[215])))
	d = Fn7483(m, b3)
	a = m.M
	if d != 0 {
		goto ad
	}
	aJ = 0
	j = i
	k = aJ
	l = aJ
	goto a
ac:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
ae:
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ah
	if J == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	Q = c
	R = c
	goto R
ad:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		j = i
		k = 0
		l = d
		goto a
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[216])))
	g = Fn7483(m, b5)
	a = m.M
	if g == 0 {
		j = i
		k = f
		l = d
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = m.G12
	if b6 == b7 {
		goto af
	}
	aO = aD
	y = g
	al = 0
	aP = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	u = Fn7484(m, y, aO, aP)
	a = m.M
	Fn7470(m, al)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	if u == 0 {
		j = i
		k = f
		l = d
		goto a
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[217])))
	ca = m.Env.PyDict_SetItem(m, f, b9, u)
	a = m.M
	if ca < 0 {
		bg = u
		ao = i
		bh = f
		bi = d
		goto O
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = m.G12
	if cb == cc {
		goto ah
	}
	aY = -2147483646
	an = 0
	aZ = aD
	z = d
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	v = Fn7484(m, z, aZ, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	Fn7470(m, an)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if v != 0 {
		goto aj
	}
	j = i
	k = a2
	l = 0
	goto a
af:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
ak:
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL + 1
al:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aO = b + 72
	y = aj
	al = ak
	aP = 2
	goto ag
ah:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aU {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aU + 1
am:
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aV + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aY = 3
	an = am
	aZ = b + 72
	z = H
	goto ai
aj:
	I = 0
	Fn7520(m, v, I, I, I)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	j = i
	k = I
	l = a7
	goto a
P:
	cj = m.G26
	if ap != cj {
		goto ao
	}
	ck = m.G26
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+44))
	cm = m.T0[cl].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = cm
B:
	if L == 0 {
		o = 273
		e = ai
		goto b
	}
	n = L
	goto s
ao:
	cn = m.G10
	if ap == cn {
		co = m.G10
		cp = *(*int32)(unsafe.Add(a, uint32(co)+44))
		cq = m.T0[cp].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		L = cq
		goto B
	}
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[219])))
	ct = m.Env.PyObject_Format(m, c, cs)
	a = m.M
	L = ct
	goto B
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto C
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bm
	if bm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	C = Fn7484(m, cx, b+76, -2147483647)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	if C == 0 {
		o = A
		e = bn
		goto b
	}
	w = 0
	Fn7520(m, C, w, w, w)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		o = A
		e = w
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		o = A
		e = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = A
	e = w
	goto b
}
func Fn9261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, b, aa, bb, y, ab, J, ac, K, ad, bc, bd, L, ae, N, af int32
	var z, be, bf, bg, bh, bi, ag, O, P, ah, bj, ai, aj, Q, j, k int32
	var bk, bl, bm, bn, ak, bo, al, l, f, bp, am, bq, br, h, R, an int32
	var bs, ao, bt, ap, bu, bv, n, aq, ar, as, at, bw, A, au, bx, av int32
	var by, aw, bz, bA, d, B, bB, ax, bC, ay, bD, bE, c, s, bF, az int32
	var bG, bH, bI, S, bJ, bK, bL, aA, bM, bN, bO, bP, aB, bQ, t, T int32
	var bR, aC, U, aD, aE, aF, aG, u, bS, aH, V, W, X, bT, bU, Y int32
	var aI, bV, Z, bW, bX, bY, aJ, bZ, b0, b1, b2, b3, b4, aK, b5, b6 int32
	var b7, aL, b8, b9, aM, ca, cb, cc, cd, ce, cf, aN, cg, ch, ci, cj int32
	var ck, cl, aO, cm, v, cn, aP, aQ, co, cp, g, aR, e, aS, aT, aU int32
	var aV, aW, aX, aY, C, D, E, aZ, a0, o, p, a1, a2, i, F, a3 int32
	var a4, w, G, cq, cr, cs, H, a5, a6, I, a7, a8, a9, x int32
	var ct int64
	var cu, cv, q, r float64
	_, _ = bg, cs
	ba = m.G0
	b = ba - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aa = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	ct = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ct
	if l3 == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto f
	}
	if y == 0 {
		goto o
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto p
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 105715
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 27635
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+124861, b)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	a9 = m.G1
	Fn9155(m, a9+105644, 287, a9+2093)
	a = m.M
	x = 0
h:
	m.G0 = b + 80
	return x
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a6
	if a6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 105715
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27635
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, G+124861, b+32)
	a = m.M
	goto f
C:
	w = j + 2
	goto d
D:
	w = j + 3
	goto d
i:
	bo = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[222])))
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if am == 0 {
		goto E
	}
	bq = m.T0[am].(func(*base.Module, int32, int32) int32)(m, f, al)
	a = m.M
	h = bq
F:
	R = 0
	an = 288
	if h == R {
		aW = an
		goto q
	}
	bs = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[222])))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ap == 0 {
		goto G
	}
	bu = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l, ao)
	a = m.M
	n = bu
H:
	if n != 0 {
		goto I
	}
	C = 0
	D = h
	E = an
k:
	Fn9133(m, D)
	a = m.M
	Fn9133(m, C)
	a = m.M
	aZ = m.G1
	Fn9155(m, aZ+105644, E, aZ+2093)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a0 == 0 {
		i = R
		goto l
	}
	o = R
	p = a0
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		i = o
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		i = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = o
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		x = i
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		x = i
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		x = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = i
	goto h
r:
	ag = (2 - l2) & 3
	if ag == 0 {
		Q = l2
		goto J
	}
	O = l2
	P = b + 72 + l2<<2
	ah = ag
K:
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	if bj == 0 {
		w = O
		goto d
	}
	ai = O + 1
	aj = ah + -1
	if aj != 0 {
		O = ai
		P = P + 4
		ah = aj
		goto K
	}
	Q = ai
J:
	if uint32(l2+1) < 3 {
		goto i
	}
	j = Q
	k = b + 72 + Q<<2
L:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if bk == 0 {
		w = j
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bl != 0 {
		goto M
	}
	w = j + 1
	goto d
z:
	bh = m.G1
	bi = Fn9212(m, l3, ab, b+56, b+72, l2, y, bh+105715)
	a = m.M
	if bi < 0 {
		goto f
	}
	goto r
o:
	if l2 != 2 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto i
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	bc = m.G1
	bd = Fn9212(m, l3, ab, b+56, b+72, l2, y, bc+105715)
	a = m.M
	if bd < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto r
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto p
M:
	bm = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bm == 0 {
		goto C
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bn == 0 {
		goto D
	}
	ak = j + 4
	if ak != 2 {
		j = ak
		k = k + 16
		goto L
	}
	goto i
E:
	br = m.Env.PyObject_GetAttr(m, f, al)
	a = m.M
	h = br
	goto F
s:
	C = aX
	D = 0
	E = aY
	goto k
q:
	aX = 0
	aY = aW
	goto s
G:
	bv = m.Env.PyObject_GetAttr(m, l, ao)
	a = m.M
	n = bv
	goto H
I:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if h == n {
		goto R
	}
	bw = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[223])))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		o = A
		p = f
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au + 1
	o = A
	p = f
	goto m
R:
	bx = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[224])))
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aw == 0 {
		goto S
	}
	bz = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	d = bz
T:
	B = 290
	if d == 0 {
		aW = B
		goto q
	}
	bB = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[224])))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ay == 0 {
		goto U
	}
	bD = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, l, ax)
	a = m.M
	c = bD
V:
	if c == 0 {
		aX = d
		aY = B
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G10
	if s != bF {
		goto W
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = m.G10
	if az != bG {
		goto X
	}
	cu = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cv = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bH = m.G18
	if base.F64_le(cv, cu) == 0 {
		goto c
	}
	e = bH
a:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	o = e
	p = f
	goto m
S:
	bA = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	d = bA
	goto T
U:
	bE = m.Env.PyObject_GetAttr(m, l, ax)
	a = m.M
	c = bE
	goto V
e:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aR + 1
	e = g
	goto a
x:
	cp = m.G17
	g = cp
	goto e
y:
	co = m.G18
	if aQ < 1 {
		g = co
		goto e
	}
	goto x
n:
	cn = m.G18
	if v == 0 {
		g = cn
		goto e
	}
	if t&2 != 0 {
		goto Y
	}
	aP = v
Z:
	aQ = aP
	goto y
c:
	cm = m.G17
	e = cm
	goto a
b:
	aO = m.Env.PyObject_RichCompare(m, d, c, int32(1))
	a = m.M
	if aO == 0 {
		C = d
		D = c
		E = B
		goto k
	}
	e = aO
	goto a
W:
	bO = m.G26
	if s != bO {
		goto aa
	}
	bP = m.G18
	if d == c {
		e = bP
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G26
	if aB != bQ {
		goto ab
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != T {
		goto ac
	}
	u = int32(uint32(t) >> 3)
ad:
	bS = m.G18
	if u == 0 {
		g = bS
		goto e
	}
	if u == 1 {
		goto ae
	}
	aH = u<<2 + 8
	V = u
	W = d + aH
	X = c + aH
af:
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bT - bU
	if uint32(V) < 2 {
		v = Y
		goto n
	}
	aI = -4
	if Y == 0 {
		V = V + -1
		W = W + aI
		X = X + aI
		goto af
	}
	v = Y
	goto n
X:
	bI = m.G26
	if az != bI {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(S) {
		goto ag
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = m.G18
	if base.F64_le(q, base.F64_convert_i32_s(bJ*(1-S&3))) == 0 {
		goto c
	}
	e = bK
	goto a
ag:
	if uint64(base.I64_reinterpret_f64(q)<<1) < 18437736874454810624 {
		goto ah
	}
	bL = m.G18
	if base.F64_le(q, float64(0)) == 0 {
		goto c
	}
	e = bL
	goto a
ah:
	aA = S & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto ai
	}
	if 1 < uint32(aA) {
		goto c
	}
	bM = m.G18
	if base.F64_lt(q, float64(1.073741824e+09)) == 0 {
		goto b
	}
	e = bM
	goto a
ai:
	bN = m.G18
	if aA == 0 {
		e = bN
		goto a
	}
	if base.F64_gt(q, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto b
ae:
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = ck - cl
	goto n
aa:
	b1 = m.G27
	if s != b1 {
		goto aj
	}
	b2 = m.G18
	if d == c {
		e = b2
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = m.G27
	if b3 != b4 {
		goto b
	}
	aK = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aK != -1 {
		goto ak
	}
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 != 0 {
		C = d
		D = c
		E = B
		goto k
	}
ak:
	b6 = m.G17
	b7 = m.G18
	if aK < 1 {
		goto al
	}
	aL = b6
am:
	e = aL
	goto a
ab:
	bV = m.G10
	if aB != bV {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Z) {
		goto an
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bX = m.G18
	if base.F64_ge(r, base.F64_convert_i32_s(bW*(1-Z&3))) != 0 {
		e = bX
		goto a
	}
	goto c
ac:
	bR = m.G18
	aC = 3
	U = t & aC
	aD = T & aC
	if uint32(aD) < uint32(U) {
		g = bR
		goto e
	}
	if uint32(U) < uint32(aD) {
		goto x
	}
	aE = 3
	aF = int32(uint32(t) >> (uint(aE) % 32))
	aG = (aF - int32(uint32(T)>>(uint(aE)%32))) * (1 - U)
	if aG != 0 {
		aQ = aG
		goto y
	}
	u = aF
	goto ad
an:
	if uint64(base.I64_reinterpret_f64(r)<<1) < 18437736874454810624 {
		goto ao
	}
	bY = m.G18
	if base.F64_ge(r, float64(0)) == 0 {
		goto c
	}
	e = bY
	goto a
ao:
	aJ = Z & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto ap
	}
	bZ = m.G18
	if 1 < uint32(aJ) {
		e = bZ
		goto a
	}
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto b
ap:
	if aJ == 0 {
		goto c
	}
	b0 = m.G18
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = b0
	goto a
aj:
	b8 = m.G31
	if s != b8 {
		goto aq
	}
	b9 = m.G18
	if d == c {
		e = b9
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = m.G31
	if aM != ca {
		goto ar
	}
	cb = Fn9262(m, d, c)
	a = m.M
	e = cb
	goto a
al:
	aL = b7
	goto am
aq:
	ce = m.G32
	if s != ce {
		goto b
	}
	cf = m.G18
	if d == c {
		e = cf
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G32
	if aN != cg {
		goto as
	}
	ch = Fn9264(m, d, c)
	a = m.M
	e = ch
	goto a
ar:
	cc = m.G32
	if aM != cc {
		goto b
	}
	cd = Fn9263(m, d, c)
	a = m.M
	e = cd
	goto a
as:
	ci = m.G31
	if aN != ci {
		goto b
	}
	cj = Fn9265(m, d, c)
	a = m.M
	e = cj
	goto a
Y:
	aP = 0 - v
	goto Z
}
func Fn9830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, b, aj, bN, G, ak, R, al, S, am, bO, bP, T, an, U, ao int32
	var H, bQ, bR, bS, bT, bU, ap, V, W, aq, bV, ar, as, X, t, u int32
	var bW, bX, bY, bZ, at, b0, au, k, g, b1, av, b2, b3, i, aw, ax int32
	var I, ay, az, aA, aB, aC, b4, Y, b5, w, aD, aE, b6, b7, b8, aF int32
	var aG, aH, h, b9, aI, ca, aJ, cb, cc, c, aK, aL, aM, J, cd, ce int32
	var d, aN, aO, aP, aQ, aR, Z, cf, cg, l, aS, ch, ci, j, aT, aU int32
	var aV, aW, aX, aY, aa, aZ, a0, cj, ck, e, a1, a2, ab, a3, ac, cl int32
	var cm, n, a4, cn, co, x, a5, a6, a7, a8, a9, ba, cp, cq, ad, ae int32
	var bb, bc, bd, be, bf, v, bg, y, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, af, ag, K, z, ah, bq, br, ai, A, B, C, D, bs, bt, o int32
	var p, q, r, bu, bv, bw, bx, by, bz, bA, bB, f, bC, s, L, bD int32
	var bE, N, bF, bG, E, O, cr, cs, ct, P, bH, bI, Q, bJ, bK, bL int32
	var F int32
	var cu int64
	_, _ = bS, ct
	bM = m.G0
	b = bM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	cu = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cu
	if l3 == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto c
	}
	if G == 0 {
		goto o
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto p
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 100969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 27635
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, H+124861, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bJ {
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bK
	if bK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	bL = m.G1
	Fn9657(m, bL+100625, 1888, bL+2429)
	a = m.M
	F = 0
e:
	m.G0 = b + 80
	return F
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto d
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 100969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 27635
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, O+124861, b+32)
	a = m.M
	goto c
N:
	E = t + 2
	goto b
O:
	E = t + 3
	goto b
f:
	b0 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[227])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if av == 0 {
		goto P
	}
	b2 = m.T0[av].(func(*base.Module, int32, int32) int32)(m, g, au)
	a = m.M
	i = b2
Q:
	aw = 1889
	if i == 0 {
		f = aw
		goto a
	}
	ax = m.Env.PyObject_IsInstance(m, k, i)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if ax == -1 {
		goto R
	}
	if 1073741823 < I {
		goto q
	}
	ay = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if ax != 0 {
		goto S
	}
	az = m.G17
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		s = az
		goto h
	}
	aB = m.G17
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	s = aB
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		F = s
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bF {
		F = s
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bG
	if bG != 0 {
		F = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	F = s
	goto e
r:
	ap = (2 - l2) & 3
	if ap == 0 {
		X = l2
		goto T
	}
	V = l2
	W = b + 56 + l2<<2
	aq = ap
U:
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	if bV == 0 {
		E = V
		goto b
	}
	ar = V + 1
	as = aq + -1
	if as != 0 {
		V = ar
		W = W + 4
		aq = as
		goto U
	}
	X = ar
T:
	if uint32(l2+1) < 3 {
		goto f
	}
	t = X
	u = b + 56 + X<<2
V:
	bW = *(*int32)(unsafe.Add(a, uint32(u)))
	if bW == 0 {
		E = t
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if bX != 0 {
		goto W
	}
	E = t + 1
	goto b
K:
	bT = m.G1
	bU = Fn9762(m, l3, ak, b+64, b+56, l2, G, bT+100969)
	a = m.M
	if bU < 0 {
		goto c
	}
	goto r
o:
	if l2 != 2 {
		goto M
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto f
p:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	bO = m.G1
	bP = Fn9762(m, l3, ak, b+64, b+56, l2, G, bO+100969)
	a = m.M
	if bP < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
L:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto p
W:
	bY = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if bY == 0 {
		goto N
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if bZ == 0 {
		goto O
	}
	at = t + 4
	if at != 2 {
		t = at
		u = u + 16
		goto V
	}
	goto f
P:
	b3 = m.Env.PyObject_GetAttr(m, g, au)
	a = m.M
	i = b3
	goto Q
a:
	bC = m.G1
	Fn9657(m, bC+100625, f, bC+2429)
	a = m.M
	s = 0
	goto h
s:
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	f = bB
	goto a
j:
	b9 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[228])))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aJ == 0 {
		goto ab
	}
	cb = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, h, aI)
	a = m.M
	c = cb
ac:
	if c != 0 {
		goto ad
	}
	af = h
	ag = 1893
t:
	K = af
	z = 0
	ah = ag
ae:
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		goto u
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	ai = 0
	if c == ai {
		o = z
		p = z
		q = ai
		r = ah
		goto k
	}
	A = z
	B = z
	C = ai
	D = ah
v:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		o = A
		p = B
		q = C
		r = D
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		o = A
		p = B
		q = C
		r = D
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = A
	p = B
	q = C
	r = D
k:
	if o == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if q == 0 {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto m
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if p == 0 {
		f = r
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		f = r
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		f = r
		goto a
	}
	bA = p
	bB = r
	goto s
R:
	if 1073741823 < I {
		f = aw
		goto a
	}
	aG = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	aH = 1889
	if aG != 0 {
		f = aH
		goto a
	}
	bA = i
	bB = aH
	goto s
S:
	aC = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[229])))
	Y = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[230])))
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, b4, Y, b5)
	a = m.M
	if w == 0 {
		goto af
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		h = w
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aD + 1
	h = w
	goto j
af:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto w
	}
	b6 = m.G22
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aE, b7)
	a = m.M
	if b8 != 0 {
		goto ag
	}
	f = 1893
	goto a
w:
	aF = Fn9660(m, Y)
	a = m.M
	if aF != 0 {
		h = aF
		goto j
	}
	f = 1893
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
ab:
	cc = m.Env.PyObject_GetAttr(m, h, aI)
	a = m.M
	c = cc
	goto ac
ad:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aM + 1
ah:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = m.Env.PyObject_VectorcallMethod(m, ce, b+64, int32(-2147483647), J)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aP = 1894
	if d == 0 {
		aQ = 0
		A = aQ
		B = J
		C = aQ
		D = aP
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aR + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Z = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	l = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[234])))
	if l == 0 {
		aa = d
		goto aj
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aS + 1
ak:
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[235])))
	j = m.Env.PyObject_VectorcallMethod(m, ci, b+64, int32(-2147483646), l)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if j != 0 {
		goto al
	}
	aa = 0
aj:
	A = aa
	B = J
	C = aa
	D = aP
	goto v
al:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ + 1
am:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	e = m.Env.PyObject_VectorcallMethod(m, ck, b+64, int32(-2147483647), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	ab = 1895
	if e == 0 {
		af = j
		ag = ab
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a3 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ac = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cm
	n = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[234])))
	if n == 0 {
		K = j
		z = e
		ah = ab
		goto ae
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a4 + 1
ao:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[235])))
	x = m.Env.PyObject_VectorcallMethod(m, co, b+64, int32(-2147483646), n)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if x == 0 {
		af = j
		ag = ab
		goto t
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = m.G12
	if cp == cq {
		goto ap
	}
	bf = b + 68
	v = 0
	bg = -2147483646
	y = c
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	bh = Fn9643(m, y, bf, bg)
	a = m.M
	if v == 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	if bh != 0 {
		s = bh
		goto h
	}
	f = 1893
	goto a
ap:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bb {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bb + 1
ar:
	bc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bc {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bc + 1
as:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bf = b + 64
	v = ae
	bg = 3
	y = ad
	goto aq
}
func Fn10180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bR, b, n, I, J, af, K, ag, L, ah, N, ai, O, aj, P int32
	var ak, Q, al, bS, bT, am, bU, an, bV, ao, o, ap, bW, aq, bX, ar int32
	var p, as, bY, at, bZ, au, q, av, b0, aw, b1, ax, r, ay, b2, az int32
	var b3, aA, s, b4, R, b5, S, aB, T, aC, U, aD, V, aE, W, aF int32
	var X, aG, Y, aH, aI, b6, aJ, b7, aK, Z, aL, b8, aM, b9, aN, aa int32
	var aO, ca, aP, cb, aQ, ab, aR, cc, aS, cd, aT, ac, aU, ce, aV, cf int32
	var aW, k, cg, aX, aY, ch, ci, cj, d, e, f, g, h, ck, aZ, a0 int32
	var c, cl, a1, cm, cn, a2, a3, co, a4, cp, a5, cq, cr, a6, cs, a7 int32
	var ct, a8, cu, cv, a9, cw, ba, cx, bb, cy, cz, bc, cA, bd, cB, be int32
	var cC, cD, bf, cE, bg, cF, bh, cG, cH, bi, bj, bk, bl, i, bm, j int32
	var t, bn, bo, u, bp, bq, v, br, bs, w, bt, bu, x, bv, bw, y int32
	var bx, by, z, bz, bA, bB, A, cI, cJ, cK, B, bC, bD, C, bE, bF int32
	var D, bG, bH, E, bI, bJ, F, bK, bL, G, bM, bN, H, bO, bP, bQ int32
	var l int32
	var ad, cL, cM, cN, cO int64
	_, _, _ = cg, cj, cK
	ae = 0
	bR = m.G0
	b = bR - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	n = m.G1
	cL = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cO
	if l3 == ae {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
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
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27635
	cg = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	aX = k + 6745
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	if l2 < 2 {
		goto K
	}
	aY = 7
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, k+124861, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bE {
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bF
	if bF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if G == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bM {
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bN
	if bN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if H == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bO {
		goto k
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bP
	if bP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	bQ = m.G1
	Fn10060(m, bQ+89298, 19, bQ+1596)
	a = m.M
	l = 0
d:
	m.G0 = b + 128
	return l
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bD
	if bD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27635
	cI = m.G15
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, A+124861, b+32)
	a = m.M
	goto e
a:
	ck = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[240])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cl)+76))
	if a1 == 0 {
		goto M
	}
	cm = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, aZ, a0)
	a = m.M
	a2 = cm
N:
	a3 = 0
	if a3 <= a2 {
		goto O
	}
	i = 28
b:
	bm = m.G1
	Fn10060(m, bm+89298, i, bm+1596)
	a = m.M
	j = a3
A:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto n
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bv {
		goto p
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bw
	if bw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if y == 0 {
		goto q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto q
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if z == 0 {
		l = j
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		l = j
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bA
	if bA != 0 {
		l = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = j
	goto d
r:
	switch l2 + -2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto P
	default:
		goto H
	}
s:
	bS = m.G1
	bT = Fn10181(m, l3, l1+l2<<2, b+64, b+96, l2, I, bS+94045)
	a = m.M
	if bT < 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if am != 0 {
		o = am
		goto Q
	}
	bU = m.G17
	an = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < an {
		goto R
	}
	bV = m.G17
	*(*int32)(unsafe.Add(a, uint32(bV))) = an + 1
R:
	ao = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	o = ao
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ap != 0 {
		p = ap
		goto S
	}
	bW = m.G17
	aq = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aq {
		goto T
	}
	bX = m.G17
	*(*int32)(unsafe.Add(a, uint32(bX))) = aq + 1
T:
	ar = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	p = ar
S:
	as = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if as != 0 {
		q = as
		goto U
	}
	bY = m.G17
	at = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < at {
		goto V
	}
	bZ = m.G17
	*(*int32)(unsafe.Add(a, uint32(bZ))) = at + 1
V:
	au = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	q = au
U:
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if av != 0 {
		r = av
		goto W
	}
	b0 = m.G17
	aw = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aw {
		goto X
	}
	b1 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b1))) = aw + 1
X:
	ax = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	r = ax
W:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ay != 0 {
		s = ay
		goto Y
	}
	b2 = m.G17
	az = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < az {
		goto Z
	}
	b3 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b3))) = az + 1
Z:
	aA = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	s = aA
Y:
	if 1 < uint32(l2) {
		d = o
		e = p
		f = q
		g = r
		h = s
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if b4 == 0 {
		bB = l2
		goto z
	}
	R = l2 + 1
	if R == 2 {
		d = o
		e = p
		f = q
		g = r
		h = s
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if b5 == 0 {
		bB = R
		goto z
	}
	d = o
	e = p
	f = q
	g = r
	h = s
	goto a
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto s
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto t
v:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto u
w:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto v
x:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto w
y:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	goto x
G:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	goto y
B:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aG + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aH + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI != 0 {
		Z = aI
		goto aj
	}
	b6 = m.G17
	aJ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aJ {
		goto ak
	}
	b7 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b7))) = aJ + 1
ak:
	aK = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	Z = aK
aj:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aL != 0 {
		aa = aL
		goto al
	}
	b8 = m.G17
	aM = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aM {
		goto am
	}
	b9 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b9))) = aM + 1
am:
	aN = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	aa = aN
al:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aO != 0 {
		ab = aO
		goto an
	}
	ca = m.G17
	aP = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aP {
		goto ao
	}
	cb = m.G17
	*(*int32)(unsafe.Add(a, uint32(cb))) = aP + 1
ao:
	aQ = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aQ
	ab = aQ
an:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aR != 0 {
		ac = aR
		goto ap
	}
	cc = m.G17
	aS = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aS {
		goto aq
	}
	cd = m.G17
	*(*int32)(unsafe.Add(a, uint32(cd))) = aS + 1
aq:
	aT = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	ac = aT
ap:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aU != 0 {
		d = Z
		e = aa
		f = ab
		g = ac
		h = aU
		goto a
	}
	ce = m.G17
	aV = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aV {
		goto ar
	}
	cf = m.G17
	*(*int32)(unsafe.Add(a, uint32(cf))) = aV + 1
ar:
	aW = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	d = Z
	e = aa
	f = ab
	g = ac
	h = aW
	goto a
C:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aF {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aF + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	goto B
D:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aE {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aE + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	goto C
E:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	goto D
F:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	goto E
P:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aB {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aB + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	goto F
I:
	aX = k + 7219
	goto J
K:
	aY = 2
	goto L
M:
	cn = m.Env.PyObject_SetAttr(m, c, aZ, a0)
	a = m.M
	a2 = cn
	goto N
O:
	co = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[241])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cp)+76))
	if a5 == 0 {
		goto ax
	}
	cq = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, d)
	a = m.M
	a6 = cq
ay:
	if 0 <= a6 {
		goto az
	}
	i = 29
	goto b
ax:
	cr = m.Env.PyObject_SetAttr(m, c, a4, d)
	a = m.M
	a6 = cr
	goto ay
az:
	cs = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[242])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(ct)+76))
	if a8 == 0 {
		goto aA
	}
	cu = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, a7, e)
	a = m.M
	a9 = cu
aB:
	if 0 <= a9 {
		goto aC
	}
	i = 30
	goto b
aA:
	cv = m.Env.PyObject_SetAttr(m, c, a7, e)
	a = m.M
	a9 = cv
	goto aB
aC:
	cw = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[243])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cx)+76))
	if bb == 0 {
		goto aD
	}
	cy = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, ba, f)
	a = m.M
	bc = cy
aE:
	if 0 <= bc {
		goto aF
	}
	i = 31
	goto b
aD:
	cz = m.Env.PyObject_SetAttr(m, c, ba, f)
	a = m.M
	bc = cz
	goto aE
aF:
	cA = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[244])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if be == 0 {
		goto aG
	}
	cC = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, g)
	a = m.M
	bf = cC
aH:
	if 0 <= bf {
		goto aI
	}
	i = 32
	goto b
aG:
	cD = m.Env.PyObject_SetAttr(m, c, bd, g)
	a = m.M
	bf = cD
	goto aH
aI:
	cE = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[245])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cF)+76))
	if bh == 0 {
		goto aJ
	}
	cG = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, h)
	a = m.M
	bi = cG
aK:
	if 0 <= bi {
		goto aL
	}
	i = 33
	goto b
aJ:
	cH = m.Env.PyObject_SetAttr(m, c, bg, h)
	a = m.M
	bi = cH
	goto aK
aL:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		j = bj
		goto A
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	j = bl
	goto A
}
func Fn11030(m *base.Module) int32 {
	a := m.M
	var ak, b, D, c, u, al, am, an, ao, ap, E, v, aq, ar, as, at int32
	var au, F, w, av, aw, ax, ay, az, G, k, aA, aB, aC, aD, aE, aF int32
	var aG, aH, H, f, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, I, i, aV, aW, aX, aY, aZ, J, a0, a1, a2, a3, K, l, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, L, q, bc, bd, be, bf, bg, bh, bi int32
	var N, r, bj, bk, bl, bm, bn, bo, O, s, bp, bq, br, bs, bt, bu int32
	var P, x, bv, bw, bx, by, bz, Q, n, bA, bB, bC, bD, bE, bF, bG int32
	var R, d, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, S, j, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var T, o, b9, ca, cb, U, cc, cd, ce, cf, V, e, cg, ch, ci, cj int32
	var ck, W, cl, cm, cn, co, cp, X, cq, cr, cs, ct, Y, y, cu, cv int32
	var cw, cx, cy, Z, t, cz, cA, cB, cC, cD, cE, aa, g, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, ab, z, cS, cT, cU, cV int32
	var cW, ac, h, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, ad int32
	var p, c9, da, db, dc, dd, de, df, dg, ae, af, ag, B, ah, C, ai int32
	var aj, A int32
	var dh, di, dj, dk int64
	ak = m.G0
	b = ak - 160
	m.G0 = b
	D = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		A = D
		goto b
	}
	u = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	an = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[248])))
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[249])))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[250])))
	E = Fn11052(m, b+92, b+96, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[251]))) = E
	if E == 0 {
		goto a
	}
	v = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[248])))
	at = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[249])))
	au = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[254])))
	F = Fn11052(m, b+88, b+96, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[255]))) = F
	if F == 0 {
		goto a
	}
	w = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[248])))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[249])))
	az = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[258])))
	G = Fn11052(m, b+84, b+96, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[259]))) = G
	if G == 0 {
		goto a
	}
	k = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	dh = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dh
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[248])))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[266])))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[267])))
	H = Fn11052(m, b+80, b+96, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[268]))) = H
	if H == 0 {
		goto a
	}
	f = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	di = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = di
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[248])))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[277])))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[278])))
	I = Fn11052(m, b+76, b+96, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[279]))) = I
	if I == 0 {
		goto a
	}
	i = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	J = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[248])))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[286])))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[287])))
	K = Fn11052(m, b+72, b+96, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[288]))) = K
	if K == 0 {
		goto a
	}
	l = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[248])))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[290])))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[291])))
	L = Fn11052(m, b+68, b+96, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[292]))) = L
	if L == 0 {
		goto a
	}
	q = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[248])))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[296])))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[297])))
	N = Fn11052(m, b+64, b+96, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[298]))) = N
	if N == 0 {
		goto a
	}
	r = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[248])))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[266])))
	bo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[300])))
	O = Fn11052(m, b+60, b+96, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[301]))) = O
	if O == 0 {
		goto a
	}
	s = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[248])))
	bt = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[304])))
	bu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[305])))
	P = Fn11052(m, b+56, b+96, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[306]))) = P
	if P == 0 {
		goto a
	}
	x = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[248])))
	by = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[308])))
	bz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[309])))
	Q = Fn11052(m, b+52, b+96, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[310]))) = Q
	if Q == 0 {
		goto a
	}
	n = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	dj = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = dj
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[248])))
	bF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[266])))
	bG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[315])))
	R = Fn11052(m, b+48, b+96, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[316]))) = R
	if R == 0 {
		goto a
	}
	d = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[248])))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[304])))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[329])))
	S = Fn11052(m, b+44, b+96, bW, bX, bY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[330]))) = S
	if S == 0 {
		goto a
	}
	j = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[248])))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[335])))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[336])))
	T = Fn11052(m, b+40, b+96, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[337]))) = T
	if T == 0 {
		goto a
	}
	o = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cb
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	cc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[248])))
	ce = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[339])))
	cf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[340])))
	V = Fn11052(m, b+36, b+96, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[341]))) = V
	if V == 0 {
		goto a
	}
	e = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ck
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = W
	dk = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dk
	co = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cp
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[350])))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[351])))
	Y = Fn11052(m, b+32, b+96, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[352]))) = Y
	if Y == 0 {
		goto a
	}
	y = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[248])))
	cx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[308])))
	cy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[354])))
	Z = Fn11052(m, b+28, b+96, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[355]))) = Z
	if Z == 0 {
		goto a
	}
	t = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[248])))
	cD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[266])))
	cE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[358])))
	aa = Fn11052(m, b+24, b+96, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[359]))) = aa
	if aa == 0 {
		goto a
	}
	g = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[248])))
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[304])))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[365])))
	ab = Fn11052(m, b+20, b+96, cP, cQ, cR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[366]))) = ab
	if ab == 0 {
		goto a
	}
	z = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[248])))
	cV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[308])))
	cW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[368])))
	ac = Fn11052(m, b+16, b+96, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[369]))) = ac
	if ac == 0 {
		goto a
	}
	h = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[248])))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[374])))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[375])))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c8
	ad = Fn11052(m, b+12, b+96, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[377]))) = ad
	if ad == 0 {
		goto a
	}
	p = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = da
	db = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[248])))
	df = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[381])))
	dg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[382])))
	ae = Fn11052(m, b+8, b+96, de, df, dg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[383]))) = ae
	if ae == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		A = 0
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	B = 0
	if ag == B {
		aj = B
		goto c
	}
	A = B
b:
	m.G0 = b + 160
	return A
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = aj
	goto b
a:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		A = D
		goto b
	}
	C = -1
	ai = ah + C
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		A = C
		goto b
	}
	aj = C
	goto c
}
func Fn11207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, ca, b, aC, K, aD, ae, aE, af, aF, ag, aG, ah, cb, cc, ai int32
	var aH, aj, aI, ak, aJ, L, cd, ce, cf, al, cg, ch, aK, aL, am, an int32
	var ci, ao, ap, u, v, cj, ck, cl, cm, aM, w, aN, N, j, aq, cn int32
	var co, e, aO, aP, aQ, cp, cq, aR, aS, aT, aU, aV, O, aW, cr, aX int32
	var cs, P, ar, Q, R, aY, S, c, G, ct, cu, cv, aZ, h, i, cw int32
	var cx, a0, cy, as, a1, at, a2, au, a3, av, a4, a5, cz, cA, cB, a6 int32
	var a7, a8, a9, ba, bb, aw, d, bc, bd, cC, be, cD, bf, cE, cF, k int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, cG, bq, cH, br, cI, cJ int32
	var f, ax, bs, bt, bu, cK, cL, l, bv, ay, bw, bx, by, bz, bA, cM int32
	var cN, x, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, n, o, p int32
	var q, r, bM, bN, y, z, A, B, C, D, E, F, bO, bP, T, s int32
	var U, bQ, bR, bS, bT, bU, az, aA, V, W, bV, bW, t, g, X, bX int32
	var bY, Y, bZ, b0, Z, b1, b2, H, aa, cO, cP, cQ, ab, b3, b4, ac int32
	var b5, b6, ad, b7, b8, b9, I, J int32
	var cR, cS int64
	_, _ = cf, cQ
	aB = 0
	ca = m.G0
	b = ca - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aC = m.G1
	cR = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	if l3 == aB {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto u
	}
	aD = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 53593
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 27635
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, L+124861, b)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == 0 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b7 {
		goto k
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b8
	if b8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	b9 = m.G1
	Fn11051(m, b9+53568, 341, b9+2158)
	a = m.M
	I = 0
	J = b
g:
	m.G0 = J + 96
	return I
e:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab == 0 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b3 {
		goto f
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b4
	if b4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 53593
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 27635
	cO = m.G15
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, aa+124861, b+32)
	a = m.M
	goto e
O:
	H = v + 2
	goto a
P:
	H = v + 3
	goto a
Q:
	H = l2 + an
	goto a
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aN + 1
R:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	e = m.Env.PyObject_VectorcallMethod(m, co, b+64, int32(-2147483647), aq)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if e != 0 {
		goto S
	}
	bS = aq
	bT = 345
T:
	bU = m.G1
	Fn11051(m, bU+53568, bT, bU+2158)
	a = m.M
	az = 0
	aA = bS
U:
	if aA == 0 {
		t = az
		g = b
		goto l
	}
	V = az
	W = aA
V:
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bV {
		t = V
		g = b
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bW
	if bW != 0 {
		t = V
		g = b
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	t = V
	g = b
l:
	X = *(*int32)(unsafe.Add(a, uint32(g)+80))
	if X == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if Y == 0 {
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bZ {
		goto n
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b0
	if b0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if Z == 0 {
		I = t
		J = g
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b1 {
		I = t
		J = g
		goto g
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b2
	if b2 != 0 {
		I = t
		J = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	I = t
	J = g
	goto g
y:
	aK = 3
	aL = l2 & aK
	if aL == aK {
		ap = l2
		goto W
	}
	am = b + 80 + l2<<2
	an = 0
X:
	ci = *(*int32)(unsafe.Add(a, uint32(am)))
	if ci == 0 {
		goto Q
	}
	ao = an + 1
	if aL^ao != 3 {
		am = am + 4
		an = ao
		goto X
	}
	ap = l2 + ao
W:
	if uint32(l2) < 3 {
		goto h
	}
	u = b + 80 + ap<<2
	v = ap
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	if cj == 0 {
		H = v
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if ck != 0 {
		goto Z
	}
	H = v + 1
	goto a
L:
	al = 0
	cg = m.G1
	ch = Fn11157(m, l3, aD, b+64, al, b+80, l2, K, cg+53593, al)
	a = m.M
	if ch < al {
		goto e
	}
	goto y
u:
	if l2 != 3 {
		goto N
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aJ + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	goto h
v:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aG + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = 0
	cb = m.G1
	cc = Fn11157(m, l3, aD, b+64, ah, b+80, l2, K, cb+53593, ah)
	a = m.M
	if cc < ah {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto y
w:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aF {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aF + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	goto v
M:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	goto w
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cl == 0 {
		goto O
	}
	cm = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cm == 0 {
		goto P
	}
	aM = v + 4
	if aM != 3 {
		u = u + 16
		v = aM
		goto Y
	}
	goto h
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cp = m.G14
	if aQ == cp {
		goto ag
	}
	cq = m.G13
	if aQ != cq {
		goto ah
	}
ag:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR <= 1073741823 {
		goto ai
	}
	S = 0
	c = e
	G = 0
o:
	ct = m.G5
	cu = m.G17
	cv = m.G18
	aZ = base.B2i32(N == cv)
	h = 0
	i = S
z:
	if G != 0 {
		goto aj
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = m.G14
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cw != cx {
		goto ak
	}
	if a0 <= i {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(cy+i<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if a1 < 1073741824 {
		au = as
		a3 = a1
		goto A
	}
	av = as
B:
	aw = i + 1
	d = av
al:
	if h == 0 {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	cC = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[387])))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if bf == 0 {
		goto am
	}
	cE = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, d, be)
	a = m.M
	k = cE
an:
	if k != 0 {
		goto ao
	}
	C = d
	D = 0
	E = c
	F = 346
q:
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		T = C
		s = D
		U = F
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bP
	if bP != 0 {
		T = C
		s = D
		U = F
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	T = C
	s = D
	U = F
r:
	if s == 0 {
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bQ {
		goto s
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bR
	if bR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bS = T
	bT = U
	goto T
b:
	if A == 0 {
		T = y
		s = z
		U = B
		goto r
	}
	C = y
	D = z
	E = A
	F = B
	goto q
c:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		y = o
		z = p
		A = q
		B = r
		goto b
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bN
	if bN != 0 {
		y = o
		z = p
		A = q
		B = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	y = o
	z = p
	A = q
	B = r
	goto b
C:
	if 1073741823 < ar {
		S = P
		c = Q
		G = R
		goto o
	}
	aY = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		S = P
		c = Q
		G = R
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	S = P
	c = Q
	G = R
	goto o
ah:
	aU = 345
	aV = 0
	O = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if O != 0 {
		goto ap
	}
	aW = 0
	n = e
	o = aW
	p = aV
	q = aW
	r = aU
	goto c
ai:
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	aT = 0
	P = aT
	ar = aS
	Q = e
	R = aT
	goto C
ap:
	cr = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+112))
	if aX == 0 {
		n = e
		o = 0
		p = aV
		q = O
		r = aU
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	P = -1
	ar = cs
	Q = O
	R = aX
	goto C
d:
	V = d
	W = d
	goto V
D:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ + 1
aq:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto d
	}
	goto D
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		bb = a8
		goto ar
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	bb = ba
ar:
	az = bb
	aA = h
	goto U
aj:
	a4 = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if a4 != 0 {
		aw = i
		d = a4
		goto al
	}
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto i
	}
	cz = m.G25
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = Fn11075(m, a5, cA)
	a = m.M
	if cB != 0 {
		goto as
	}
	C = h
	D = 0
	E = c
	F = 345
	goto q
A:
	*(*int32)(unsafe.Add(a, uint32(au))) = a3 + 1
	av = au
	goto B
ak:
	if a0 <= i {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+16+i<<2)))
	a2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a2 {
		av = at
		goto B
	}
	au = at
	a3 = a2
	goto A
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
am:
	cF = m.Env.PyObject_GetAttr(m, d, be)
	a = m.M
	k = cF
	goto an
ao:
	bg = 0
	bh = Fn11208(m, k, j)
	a = m.M
	if !(bg <= bh) {
		n = k
		o = d
		p = bg
		q = c
		r = 346
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	if bh == 0 {
		goto at
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bk + 1
au:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto d
	}
	goto D
at:
	if aZ|(base.B2i32(N == cu)|base.B2i32(N == ct)) != 0 {
		bp = aZ
		goto H
	}
	bn = 0
	bo = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if bn <= bo {
		bp = bo
		goto H
	}
	C = d
	D = bn
	E = c
	F = 348
	goto q
H:
	if bp != 0 {
		h = d
		i = aw
		goto z
	}
	cG = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[387])))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if br == 0 {
		goto av
	}
	cI = m.T0[br].(func(*base.Module, int32, int32) int32)(m, d, bq)
	a = m.M
	f = cI
aw:
	ax = 0
	bs = 348
	if f == ax {
		y = d
		z = ax
		A = c
		B = bs
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bt + 1
ax:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	l = m.Env.PyObject_VectorcallMethod(m, cL, b+64, int32(-2147483647), bu)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto t
	}
	ay = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		bx = ay
		goto ay
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw
ay:
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if l == 0 {
		y = d
		z = ax
		A = c
		B = bs
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bz + 1
az:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	x = m.Env.PyObject_VectorcallMethod(m, cN, b+64, int32(-2147483647), bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bD = 348
	if x != 0 {
		goto aA
	}
	n = l
	o = d
	p = 0
	q = c
	r = bD
	goto c
av:
	cJ = m.Env.PyObject_GetAttr(m, d, bq)
	a = m.M
	f = cJ
	goto aw
aA:
	bE = Fn11208(m, l, x)
	a = m.M
	if bE < 0 {
		n = l
		o = d
		p = x
		q = c
		r = bD
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto J
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto K
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	if bE == 0 {
		h = d
		i = aw
		goto z
	}
	goto E
	goto E
}
func Fn11351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, bR, b, bS, X, Y, au, bT, bU, q, B, bV, bW, bX, C, av int32
	var g, aw, ax, bY, bZ, v, ay, az, D, E, b0, b1, b2, aA, aB, F int32
	var y, b3, aC, aD, aE, aF, G, b4, aG, aH, b5, Z, aI, aa, b6, H int32
	var i, aJ, I, r, J, aK, aL, b7, K, aM, L, N, O, b8, aN, b9 int32
	var aO, ca, aP, cb, ab, ac, ad, ae, aQ, cc, aR, aS, cd, aT, h, aU int32
	var af, aV, aW, ag, aX, aY, aZ, a0, ce, s, cf, cg, ch, f, a1, a2 int32
	var a3, ci, a4, cj, a5, ck, cl, k, P, a6, cm, a7, cn, a8, co, cp int32
	var c, a9, ba, ah, cq, bb, bc, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, Q, cC, R, ai, bd, d, be, cD, aj, cE, z, bf, bg, cF int32
	var cG, cH, bh, t, bi, bj, e, bk, bl, ak, cI, bm, bn, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, S, cU, T, al, bo, j, am, cV int32
	var cW, cX, bp, bq, br, cY, U, cZ, c0, c1, an, ao, ap, V, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, aq, ar, as, l, n, o, p, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, w, bL, x, bM, bN, u, W, bO int32
	var bP, bQ, A int32
	var c2 int64
	_, _, _ = bX, b2, b5
	at = 0
	bR = m.G0
	b = bR - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	bS = m.G1
	c2 = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[389])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c2
	if l3 == at {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto a
	}
	if X == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 98090
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 125320
	b0 = m.G15
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, E+124861, b)
	a = m.M
a:
	bQ = m.G1
	Fn11235(m, bQ+97634, 70, bQ+1772)
	a = m.M
	A = 0
d:
	m.G0 = b + 96
	return A
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		A = u
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bO {
		A = u
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bP
	if bP != 0 {
		A = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	A = u
	goto d
f:
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bM {
		u = x
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	if bN != 0 {
		u = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	u = x
	goto e
b:
	bL = m.G1
	Fn11235(m, bL+97634, w, bL+1772)
	a = m.M
	x = 0
	goto f
p:
	w = 74
	goto b
c:
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if l == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bE
	if bE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		goto r
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if n == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if o == 0 {
		w = p
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		w = p
		goto b
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		w = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	w = p
	goto b
i:
	l = aq
	n = 0
	o = ar
	p = as
	goto c
s:
	aq = d
	ar = P
	as = 75
	goto i
J:
	bA = m.G1
	Fn11235(m, bA+97634, 71, bA+1772)
	a = m.M
	u = 0
	goto e
K:
	F = D
	y = b + 79
L:
	b3 = m.G1
	aC = 100
	aD = base.I32_div_s(F, aC)
	aE = F - aD*aC
	aF = aE >> 31
	G = aE ^ aF - aF
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b3+745344+G<<1))))
	*(*uint16)(unsafe.Add(a, uint32(y+-3))) = uint16(b4)
	aG = y + -2
	if 198 < uint32(F+99) {
		F = aD
		y = aG
		goto L
	}
	aH = y + -3
	b5 = base.B2i32(uint32(G) < 10)
	if uint32(G) < 10 {
		goto M
	}
	Z = aH
N:
	aI = b + 78 - Z
	if -1 < D {
		H = Z
		i = aI
		goto O
	}
	if uint32(G) < 10 {
		goto P
	}
	aa = y + -4
Q:
	b6 = 45
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(b6)
	H = aa
	i = aI + 1
O:
	if i == 1 {
		goto R
	}
	aJ = 0
	if aJ < i {
		goto S
	}
	I = aJ
T:
	r = m.Env.PyUnicode_New(m, I, int32(127))
	a = m.M
	if r == 0 {
		goto p
	}
	J = I - i
	aK = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aK&32 == 0 {
		goto U
	}
	if aK&64 != 0 {
		goto V
	}
	aL = 28
W:
	K = r + aL
X:
	if J < 1 {
		goto t
	}
	if J == 0 {
		goto t
	}
	base.MemoryFill(m, K, int32(32), J)
t:
	if i < 1 {
		h = r
		goto j
	}
	aM = i & 3
	if uint32(i) < 4 {
		ac = 0
		goto Y
	}
	L = 0
Z:
	N = K + J + L
	O = H + L
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(b8)
	aN = 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(O+aN))))
	*(*uint8)(unsafe.Add(a, uint32(N+aN))) = uint8(b9)
	aO = 2
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(O+aO))))
	*(*uint8)(unsafe.Add(a, uint32(N+aO))) = uint8(ca)
	aP = 3
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(O+aP))))
	*(*uint8)(unsafe.Add(a, uint32(N+aP))) = uint8(cb)
	ab = L + 4
	if i&2147483644 != ab {
		L = ab
		goto Z
	}
	if aM == 0 {
		h = r
		goto j
	}
	ac = ab
Y:
	ad = K + (ac + I - i)
	ae = H + ac
	aQ = aM
aa:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(cc)
	aR = 1
	aS = aQ + -1
	if aS != 0 {
		ad = ad + aR
		ae = ae + aR
		aQ = aS
		goto aa
	}
	h = r
j:
	if D != 1 {
		goto ab
	}
	aU = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[392])))
	aV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741824 <= aV {
		s = af
		goto u
	}
	aY = aU + 1060844
	aZ = aV
	a0 = af
ac:
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	ce = *(*int32)(unsafe.Add(a, uint32(aY)))
	s = ce
u:
	cf = m.G5
	if s != cf {
		f = s
		goto ad
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[393])))
	f = ch
ad:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a1 + 1
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto v
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	ci = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[394])))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if a5 == 0 {
		goto af
	}
	ck = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, g, a4)
	a = m.M
	k = ck
ag:
	P = 0
	if k != 0 {
		goto ah
	}
	a6 = 0
	l = a6
	n = a6
	o = P
	p = 74
	goto c
ai:
	if q == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
k:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
aj:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	v = m.Env.PyObject_VectorcallMethod(m, bZ, b+64, int32(-2147483647), ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if v == 0 {
		goto J
	}
	D = m.Env.PyObject_Size(m, v)
	a = m.M
	if D != -1 {
		goto K
	}
	w = 72
	goto b
n:
	if l2 != 1 {
		goto I
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	g = C
	goto k
o:
	bT = m.G1
	bU = Fn11337(m, l3, l1+l2<<2, b+64, b+60, l2, X, bT+98090)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bU < 0 {
		goto ai
	}
	if l2 != 0 {
		g = q
		goto k
	}
	if q != 0 {
		g = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 98090
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 125320
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, B+124861, b+32)
	a = m.M
	goto a
H:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	goto o
M:
	Z = aG
	goto N
P:
	aa = aH
	goto Q
R:
	cd = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	aT = m.Env.PyUnicode_FromOrdinal(m, cd)
	a = m.M
	if aT == 0 {
		goto p
	}
	h = aT
	goto j
S:
	I = i
	goto T
U:
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+28))
	K = b7
	goto X
V:
	aL = 20
	goto W
ab:
	aW = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[391])))
	aX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aX {
		s = ag
		goto u
	}
	aY = aW + 1061440
	aZ = aX
	a0 = ag
	goto ac
af:
	cl = m.Env.PyObject_GetAttr(m, g, a4)
	a = m.M
	k = cl
	goto ag
ah:
	cm = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[395])))
	cn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a8 == 0 {
		goto am
	}
	co = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, k, a7)
	a = m.M
	c = co
an:
	if c != 0 {
		goto ao
	}
	aq = k
	ar = P
	as = 74
	goto i
am:
	cp = m.Env.PyObject_GetAttr(m, k, a7)
	a = m.M
	c = cp
	goto an
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto x
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = m.G27
	if ah != cq {
		goto ap
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb <= 1073741823 {
		goto aq
	}
	d = c
l:
	be = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[396])))
	aj = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[397])))
	cE = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cD, aj, cE)
	a = m.M
	if z == 0 {
		goto ar
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		t = z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bf + 1
	t = z
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = 75
	e = Fn11241(m, t, b+68, -2147483647, bi)
	a = m.M
	if e != 0 {
		goto as
	}
	l = d
	n = t
	o = 0
	p = bj
	goto c
z:
	if 1073741823 < ai {
		d = R
		goto l
	}
	bd = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		d = R
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = R
	goto l
ap:
	cr = m.G26
	if ah != cr {
		goto at
	}
	cs = m.G26
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+44))
	cu = m.T0[ct].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	Q = cu
A:
	if Q != 0 {
		goto au
	}
	l = 0
	n = c
	o = P
	p = 74
	goto c
aq:
	bc = bb + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	R = c
	ai = bc
	goto z
at:
	cv = m.G10
	if ah == cv {
		cw = m.G10
		cx = *(*int32)(unsafe.Add(a, uint32(cw)+44))
		cy = m.T0[cx].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		Q = cy
		goto A
	}
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[398])))
	cB = m.Env.PyObject_Format(m, c, cA)
	a = m.M
	Q = cB
	goto A
au:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	R = Q
	ai = cC
	goto z
ar:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto av
	}
	cF = m.G22
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, bg, cG)
	a = m.M
	if cH == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bh = Fn11238(m, aj)
	a = m.M
	if bh == 0 {
		goto s
	}
	t = bh
	goto y
as:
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
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cI = m.G27
	if ak != cI {
		goto aw
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if bm <= 1073741823 {
		goto ax
	}
	j = e
m:
	am = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bp = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	br = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	U = 7
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	an = 25
	ao = 31
	ap = 2
	V = Fn11352(m, b+64, U, cY+cZ+c0+c1+23, bq<<(uint(an)%32)>>(uint(ao)%32)+int32(uint32(bq)>>(uint(ap)%32))&U|(bp<<(uint(an)%32)>>(uint(ao)%32)+int32(uint32(bp)>>(uint(ap)%32))&U)|(br<<(uint(an)%32)>>(uint(ao)%32)+int32(uint32(br)>>(uint(ap)%32))&U))
	a = m.M
	if V != 0 {
		goto ay
	}
	l = d
	n = j
	o = 0
	p = 74
	goto c
C:
	if 1073741823 < al {
		j = T
		goto m
	}
	bo = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		j = T
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = T
	goto m
aw:
	cJ = m.G26
	if ak != cJ {
		goto az
	}
	cK = m.G26
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+44))
	cM = m.T0[cL].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	S = cM
D:
	if S == 0 {
		aq = d
		ar = e
		as = bj
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	T = S
	al = cU
	goto C
ax:
	bn = bm + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	T = e
	al = bn
	goto C
az:
	cN = m.G10
	if ak == cN {
		cO = m.G10
		cP = *(*int32)(unsafe.Add(a, uint32(cO)+44))
		cQ = m.T0[cP].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		S = cQ
		goto D
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[398])))
	cT = m.Env.PyObject_Format(m, e, cS)
	a = m.M
	S = cT
	goto D
ay:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto G
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		x = V
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		x = V
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = V
	goto f
}
