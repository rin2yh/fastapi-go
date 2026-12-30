//go:build !arm64 && !amd64

package p69

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p68"
	"unsafe"
)

func Fn447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, cf, b, ay, G, az, X, aA, Y, aB, Z, aC, aa, cg, ch, ab int32
	var aD, ac, aE, ad, aF, H, ci, cj, ck, ae, cl, cm, aG, aH, af, ag int32
	var cn, ah, ai, p, q, co, cp, cq, cr, aI, aJ, g, h, r, cs, aj int32
	var ct, v, aK, aL, cu, cv, cw, aM, j, cx, cy, ak, al, aN, aO, aP int32
	var aQ, w, s, aR, aS, I, aT, aU, aV, aW, aX, aY, am, cz, cA, cB int32
	var cC, aZ, cD, a0, cE, cF, i, a1, a2, cG, cH, d, a3, an, a4, a5 int32
	var a6, a7, a8, cI, cJ, c, a9, ba, x, cK, bb, cL, cM, ao, bc, cN int32
	var bd, k, cO, cP, cQ, cR, cS, J, be, bf, cT, bg, cU, K, ap, bh int32
	var bi, bj, bk, bl, y, bm, aq, ar, as, cV, cW, bn, bo, cX, at, bp int32
	var cY, bq, l, cZ, c0, c1, c2, c3, L, br, bs, c4, c5, c6, c7, c8 int32
	var bt, c9, da, db, dc, dd, bu, de, df, dg, dh, n, di, dj, dk, dl int32
	var dm, N, bv, bw, au, av, o, bx, by, bz, dn, do, e, bA, bB, bC int32
	var bD, O, bE, bF, dp, dq, bG, bH, dr, ds, t, bI, bJ, bK, bL, bM int32
	var bN, dt, du, bO, dv, dw, z, bP, bQ, bR, bS, bT, dx, dy, aw, bU int32
	var bV, P, bW, A, B, bX, bY, bZ, b0, f, b1, u, Q, b2, b3, R int32
	var b4, b5, S, b6, b7, C, T, dz, dA, dB, U, b8, b9, V, ca, cb int32
	var W, cc, cd, ce, D int32
	var dC, dD int64
	var dE, dF, E, F float64
	_, _ = ck, dB
	ax = 0
	cf = m.G0
	b = cf - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ay = m.G1
	dC = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dD
	if l3 == ax {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto h
	}
	if G == 0 {
		goto t
	}
	az = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 54005
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 24961
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, H+94797, b)
	a = m.M
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if V == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cc {
		goto m
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cd
	if cd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	ce = m.G1
	Fn346(m, ce+53980, 137, ce+903)
	a = m.M
	D = 0
j:
	m.G0 = b + 96
	return D
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if U == 0 {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b8 {
		goto i
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b9
	if b9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 54005
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 24961
	dz = m.G10
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, T+94797, b+32)
	a = m.M
	goto h
T:
	C = q + 2
	goto f
U:
	C = q + 3
	goto f
V:
	C = l2 + ag
	goto f
k:
	aJ = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cs = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[2])))
	aj = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[3])))
	ct = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cs, aj, ct)
	a = m.M
	if v == 0 {
		goto W
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		j = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
	j = v
w:
	cx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cy = m.G21
	if cx == cy {
		goto X
	}
	w = j
	s = 0
	aR = b + 68
	aS = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	I = Fn339(m, w, aR, aS)
	a = m.M
	if s == 0 {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto n
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if I != 0 {
		goto Z
	}
	f = 147
b:
	b1 = m.G1
	Fn346(m, b1+53980, f, b1+903)
	a = m.M
	u = 0
y:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Q == 0 {
		goto o
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b2 {
		goto o
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b3
	if b3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if R == 0 {
		goto p
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b4 {
		goto p
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b5
	if b5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S == 0 {
		D = u
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b6 {
		D = u
		goto j
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b7
	if b7 != 0 {
		D = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	D = u
	goto j
z:
	aG = 3
	aH = l2 & aG
	if aH == aG {
		ai = l2
		goto aa
	}
	af = b + 80 + l2<<2
	ag = 0
ab:
	cn = *(*int32)(unsafe.Add(a, uint32(af)))
	if cn == 0 {
		goto V
	}
	ah = ag + 1
	if aH^ah != 3 {
		af = af + 4
		ag = ah
		goto ab
	}
	ai = l2 + ah
aa:
	if uint32(l2) < 3 {
		goto k
	}
	p = b + 80 + ai<<2
	q = ai
ac:
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if co == 0 {
		C = q
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cp != 0 {
		goto ad
	}
	C = q + 1
	goto f
Q:
	ae = 0
	cl = m.G1
	cm = Fn430(m, l3, az, b+64, ae, b+80, l2, G, cl+54005, ae)
	a = m.M
	if cm < ae {
		goto h
	}
	goto z
t:
	if l2 != 3 {
		goto S
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aD + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aE {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aE + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	goto k
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aC {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aC + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = 0
	cg = m.G1
	ch = Fn430(m, l3, az, b+64, aa, b+80, l2, G, cg+54005, aa)
	a = m.M
	if ch < aa {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto z
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aB + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	goto u
R:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aA {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aA + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	goto v
ad:
	cq = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cq == 0 {
		goto T
	}
	cr = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cr == 0 {
		goto U
	}
	aI = q + 4
	if aI != 3 {
		p = p + 16
		q = aI
		goto ac
	}
	goto k
W:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto A
	}
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, aL, cv)
	a = m.M
	if cw != 0 {
		goto ak
	}
	f = 147
	goto b
A:
	aM = Fn349(m, aj)
	a = m.M
	if aM != 0 {
		j = aM
		goto w
	}
	f = 147
	goto b
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
X:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aN {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aN + 1
al:
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
am:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	w = ak
	s = al
	aR = b + 64
	aS = 2
	goto Y
Z:
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	am = 148
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[4])))
	cB = m.Env.PyObject_HasAttrWithError(m, g, cA)
	a = m.M
	switch cB + 1 {
	case 0:
		f = am
		goto b
	case 1:
		goto D
	default:
	}
	cC = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[4])))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a0 == 0 {
		goto an
	}
	cE = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, g, aZ)
	a = m.M
	i = cE
ao:
	if i == 0 {
		f = am
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 + 1
ap:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	d = m.Env.PyObject_VectorcallMethod(m, cH, b+64, int32(-2147483647), a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto q
	}
	an = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		a5 = an
		goto aq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto q
	}
	a5 = a4
aq:
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if d == 0 {
		f = am
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a7 + 1
ar:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = m.Env.PyObject_VectorcallMethod(m, cJ, b+64, int32(-2147483647), a8)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if c == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cK = m.G33
	if x != cK {
		goto as
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = m.G33
	if bb != cL {
		goto at
	}
	dE = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dF = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(dE, dF) != 0 {
		goto c
	}
	e = 1
a:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto F
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if e == 0 {
		goto D
	}
	O = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if O != 0 {
		goto au
	}
	f = 149
	goto b
H:
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	f = bZ
	goto b
r:
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bX {
		f = A
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bY
	if bY != 0 {
		f = A
		goto b
	}
	bZ = A
	b0 = B
	goto H
D:
	dp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+87)))
	if dq&16 == 0 {
		goto I
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bG + 1
av:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	t = m.Env.PyObject_VectorcallMethod(m, ds, b+64, int32(-2147483647), bH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto J
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if t != 0 {
		goto aw
	}
	f = 150
	goto b
an:
	cF = m.Env.PyObject_GetAttr(m, g, aZ)
	a = m.M
	i = cF
	goto ao
c:
	e = 0
	goto a
ax:
	dn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	do = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = base.B2i32(dn-do == 0)
	goto a
g:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	bz = 148
	if c == 0 {
		f = bz
		goto b
	}
	A = bz
	B = c
	goto r
d:
	if 0 <= o {
		e = o
		goto a
	}
	goto g
s:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	o = au
	goto d
e:
	n = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	di = m.G12
	if n == di {
		goto L
	}
	dj = m.G11
	if n == dj {
		goto L
	}
	dk = m.G5
	if n != dk {
		goto ay
	}
L:
	dl = m.G12
	N = base.B2i32(n == dl)
az:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		o = N
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		o = N
		goto d
	}
	au = N
	av = n
	goto s
as:
	cT = m.G34
	if x != cT {
		goto aA
	}
	if d == c {
		e = 1
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = m.G34
	if bg != cU {
		goto aB
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K != ap {
		goto aC
	}
	y = int32(uint32(K) >> 3)
aD:
	if y == 0 {
		e = 1
		goto a
	}
	if y == 1 {
		goto ax
	}
	bm = y<<2 + 8
	aq = d + bm
	ar = y
	as = c + bm
aE:
	cV = *(*int32)(unsafe.Add(a, uint32(aq)))
	cW = *(*int32)(unsafe.Add(a, uint32(as)))
	bn = cV - cW
	if uint32(ar) < 2 {
		goto aF
	}
	bo = -4
	if bn == 0 {
		aq = aq + bo
		ar = ar + -1
		as = as + bo
		goto aE
	}
aF:
	e = base.B2i32(bn == 0)
	goto a
at:
	cM = m.G34
	if bb != cM {
		goto e
	}
	E = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ao) {
		goto aG
	}
	bc = 1
	cN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(E, base.F64_convert_i32_s(cN*(bc-ao&3))) != 0 {
		goto c
	}
	e = bc
	goto a
aG:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(E)<<1) {
		goto c
	}
	bd = ao & 3
	if base.F64_ge(E, float64(0)) == 0 {
		goto aH
	}
	if 1 < uint32(bd) {
		goto c
	}
	if base.F64_lt(E, float64(1.073741824e+09)) != 0 {
		goto c
	}
aI:
	k = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if k == 0 {
		goto g
	}
	cO = m.G12
	if k == cO {
		goto M
	}
	cP = m.G11
	if k == cP {
		goto M
	}
	cQ = m.G5
	if k != cQ {
		goto aJ
	}
M:
	cR = m.G12
	J = base.B2i32(k == cR)
aK:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		o = J
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf == 0 {
		au = J
		av = k
		goto s
	}
	o = J
	goto d
aH:
	if bd == 0 {
		goto c
	}
	if base.F64_gt(E, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto aI
aJ:
	cS = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	J = cS
	goto aK
aA:
	c4 = m.G20
	if x != c4 {
		goto aL
	}
	if d != c {
		goto aM
	}
	e = 1
	goto a
aB:
	cX = m.G33
	if bg != cX {
		goto e
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(at) {
		goto aN
	}
	bp = 1
	cY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_eq(F, base.F64_convert_i32_s(cY*(bp-at&3))) != 0 {
		e = bp
		goto a
	}
	goto c
aC:
	bh = 3
	bi = K & bh
	if bi != ap&bh {
		e = 0
		goto a
	}
	bj = 0
	bk = 3
	bl = int32(uint32(K) >> (uint(bk) % 32))
	if base.B2i32(bl-int32(uint32(ap)>>(uint(bk)%32)) != bj)&base.B2i32(bi != 1) != 0 {
		e = bj
		goto a
	}
	y = bl
	goto aD
aN:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(F)<<1) {
		goto c
	}
	bq = at & 3
	if base.F64_ge(F, float64(0)) == 0 {
		goto aO
	}
	if 1 < uint32(bq) {
		goto c
	}
	if base.F64_lt(F, float64(1.073741824e+09)) != 0 {
		goto c
	}
aP:
	l = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if l == 0 {
		goto g
	}
	cZ = m.G12
	if l == cZ {
		goto N
	}
	c0 = m.G11
	if l == c0 {
		goto N
	}
	c1 = m.G5
	if l != c1 {
		goto aQ
	}
N:
	c2 = m.G12
	L = base.B2i32(l == c2)
aR:
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		o = L
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs == 0 {
		au = L
		av = l
		goto s
	}
	o = L
	goto d
aO:
	if bq == 0 {
		goto c
	}
	if base.F64_gt(F, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto aP
aQ:
	c3 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	L = c3
	goto aR
aL:
	c8 = m.G35
	if x != c8 {
		goto aS
	}
	if d != c {
		goto aT
	}
	e = 1
	goto a
aM:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = m.G20
	if c5 != c6 {
		goto e
	}
	c7 = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	e = base.B2i32(c7 != 0)
	goto a
aS:
	dd = m.G36
	if x != dd {
		goto e
	}
	if d != c {
		goto aU
	}
	e = 1
	goto a
aT:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = m.G35
	if bt == c9 {
		da = Fn448(m, d, c)
		a = m.M
		e = da
		goto a
	}
	db = m.G36
	if bt != db {
		goto e
	}
	dc = Fn449(m, d, c)
	a = m.M
	e = dc
	goto a
aU:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = m.G36
	if bu == de {
		df = Fn450(m, d, c)
		a = m.M
		e = df
		goto a
	}
	dg = m.G35
	if bu != dg {
		goto e
	}
	dh = Fn451(m, d, c)
	a = m.M
	e = dh
	goto a
ay:
	dm = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	N = dm
	goto az
au:
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bE + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = h
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bF {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bF + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = g
	u = O
	goto y
I:
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bT {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bT + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	aw = m.Env.PyObject_VectorcallMethod(m, dy, b+64, int32(-2147483645), int32(0))
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	if aw != 0 {
		goto aY
	}
	f = 155
	goto b
aw:
	bK = m.Env.PyObject_Size(m, t)
	a = m.M
	if bK == -1 {
		A = 150
		B = t
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto P
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	if bK < 2 {
		goto I
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = du
	bO = 153
	dv = m.G24
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	z = Fn339(m, dw, b+68, -2147483647)
	a = m.M
	if z == bN {
		f = bO
		goto b
	}
	bP = 0
	Fn379(m, z, bP, bP)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bQ {
		f = bO
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bR
	bS = 153
	if bR == 0 {
		bZ = bS
		b0 = z
		goto H
	}
	f = bS
	goto b
aY:
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if P == 0 {
		A = 155
		B = aw
		goto r
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bW + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = h
	u = P
	goto y
}
func Fn1109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, c2, b, c3, aq, ar, aN, c4, c5, v, ac, c6, c7, c8, ad, aO int32
	var c, aP, aQ, c9, da, aR, h, aS, aT, ae, db, dc, dd, aU, aV, de int32
	var L, df, dg, as, dh, di, dj, aW, q, dk, dl, dm, dn, do, at, aX int32
	var aY, aZ, dp, N, a0, a1, au, dq, dr, a2, ds, a3, dt, a4, du, dv int32
	var i, dw, a5, dx, a6, av, dy, dz, aw, a7, dA, dB, dC, dD, a8, a9 int32
	var af, ba, bb, bc, bd, be, bf, dE, dF, ax, d, bg, bh, O, ag, dG int32
	var dH, dI, dJ, dK, bi, bj, bk, ay, bl, ah, bm, dL, az, dM, P, bn int32
	var bo, dN, dO, dP, bp, r, dQ, dR, aA, aB, bq, br, bs, bt, bu, B int32
	var Q, bv, bw, ai, bx, by, bz, bA, bB, bC, dS, f, bD, aC, w, bE int32
	var C, bF, e, bG, bH, dT, dU, bI, dV, dW, dX, dY, bJ, bK, bL, bM int32
	var bN, R, S, dZ, d0, j, bO, bP, bQ, bR, T, bS, d1, d2, bT, bU int32
	var bV, aj, d3, bW, d4, ak, al, aD, am, bX, an, g, U, l, k, d5 int32
	var d6, bY, d7, aE, bZ, aF, b0, aG, b1, aH, b2, b3, d8, d9, ea, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, V, u, cc, cd, eb, ec, ce, ed, aI int32
	var ee, W, cf, cg, ef, eg, eh, ch, s, ei, ej, aJ, aK, ci, cj, ck int32
	var cl, X, D, cm, cn, co, ao, cp, cq, cr, cs, ct, cu, cv, cw, E int32
	var F, G, cx, cy, Y, Z, aa, aL, cz, cA, cB, cC, cD, cE, cF, x int32
	var y, n, z, t, A, o, p, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, H, I, J, K, cT, cU, cV, cW, cX, cY, ap, cZ int32
	var c0, c1, ab int32
	var ek int64
	_, _, _ = c8, dd, dY
	aM = 0
	c2 = m.G0
	b = c2 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	c3 = m.G1
	ek = *(*int64)(unsafe.Add(a, uint32(c3)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ek
	if l3 == aM {
		goto A
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto b
	}
	if aq == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae + 13348
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae + 95378
	db = m.G10
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, ae+94797, b+16)
	a = m.M
b:
	c1 = m.G1
	Fn969(m, c1+13329, 417, c1+4316)
	a = m.M
	ab = 0
f:
	m.G0 = b + 96
	return ab
l:
	if K == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	if H == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cV {
		goto n
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cW
	if cW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	if J == 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cX {
		goto o
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cY
	if cY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		ab = I
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cZ {
		ab = I
		goto f
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c0
	if c0 != 0 {
		ab = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ab = I
	goto f
C:
	cS = m.G1
	Fn969(m, cS+13329, cQ, cS+4316)
	a = m.M
	H = cO
	I = 0
	J = cP
	K = cR
	goto l
a:
	cG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if p == 0 {
		goto p
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cI {
		goto p
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	if cJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if o == 0 {
		goto q
	}
	cK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cK {
		goto q
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cL
	if cL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if n == 0 {
		goto r
	}
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cM {
		goto r
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cN
	if cN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	cO = y
	cP = z
	cQ = A
	cR = x
	goto C
E:
	cF = 0
	x = cz
	y = cA
	n = cF
	z = cB
	t = cC
	A = cD
	o = cF
	p = cE
	goto a
d:
	aL = 0
	cz = Y
	cA = aL
	cB = aL
	cC = Z
	cD = aa
	cE = aL
	goto E
F:
	Y = 0
	Z = cx
	aa = cy
	goto d
c:
	cO = E
	cP = F
	cQ = G
	cR = 0
	goto C
ag:
	de = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[10])))
	df = m.G5
	if L != df {
		goto ah
	}
	dg = m.G5
	if h != dg {
		goto g
	}
	N = 1
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto G
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if N == 0 {
		goto e
	}
	au = 0
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[11])))
	a2 = m.Env.PySequence_Contains(m, c, dr)
	a = m.M
	if au <= a2 {
		goto ai
	}
	E = 0
	F = au
	G = 422
	goto c
aj:
	if v == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
s:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + 1
ak:
	aQ = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aR = 0
	h = m.Env.PyObject_VectorcallMethod(m, da, b+80, int32(-2147483646), aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto H
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	if h != 0 {
		goto ag
	}
	E = 0
	F = aR
	G = 421
	goto c
A:
	if l2 != 1 {
		goto af
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	c = ad
	goto s
B:
	c4 = m.G1
	c5 = Fn1066(m, l3, l1+l2<<2, b+80, b+76, l2, aq, c4+13348)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if c5 < 0 {
		goto aj
	}
	if l2 != 0 {
		c = v
		goto s
	}
	if v != 0 {
		c = v
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 13348
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 95378
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, ac+94797, b+48)
	a = m.M
	goto b
ae:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aN {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aN + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto B
an:
	dp = m.Env.PyUnicode_Equal(m, h, L)
	a = m.M
	N = base.B2i32(dp != 0)
	goto h
g:
	aW = 421
	q = m.Env.PyObject_RichCompare(m, h, L, int32(2))
	a = m.M
	if q == 0 {
		cx = h
		cy = aW
		goto F
	}
	dk = m.G12
	if q == dk {
		goto I
	}
	dl = m.G11
	if q == dl {
		goto I
	}
	dm = m.G5
	if q != dm {
		goto ao
	}
I:
	dn = m.G12
	at = base.B2i32(q == dn)
ap:
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto J
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	aZ = 0
	if aZ <= at {
		N = at
		goto h
	}
	Y = aZ
	Z = h
	aa = aW
	goto d
ah:
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dh = m.G33
	if as == dh {
		goto g
	}
	di = m.G34
	if as != di {
		goto aq
	}
	if h != L {
		goto g
	}
	N = 1
	goto h
aq:
	dj = m.G20
	if as != dj {
		goto g
	}
	if h != L {
		goto an
	}
	N = 1
	goto h
ao:
	do = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	at = do
	goto ap
e:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
ar:
	bf = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	ax = 0
	d = m.Env.PyObject_VectorcallMethod(m, dF, b+80, int32(-2147483646), ax)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto K
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if d != 0 {
		goto as
	}
	E = ax
	F = 0
	G = 425
	goto c
ai:
	if a2 != 0 {
		goto e
	}
	ds = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[15])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if a4 == 0 {
		goto at
	}
	du = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	i = du
au:
	if i != 0 {
		goto av
	}
	E = 0
	F = au
	G = 424
	goto c
at:
	dv = m.Env.PyObject_GetAttr(m, c, a3)
	a = m.M
	i = dv
	goto au
av:
	dw = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[16])))
	dx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dx)+64))
	if a6 == 0 {
		goto aw
	}
	av = 424
	dy = m.G1
	dz = m.Env.Py_EnterRecursiveCall(m, dy+12646)
	a = m.M
	if dz != 0 {
		cx = i
		cy = av
		goto F
	}
	aw = 0
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, i, a5, aw)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a7 != 0 {
		af = a7
		goto L
	}
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA != 0 {
		Y = aw
		Z = i
		aa = av
		goto d
	}
	dB = m.G1
	dC = m.G14
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+45831)
	a = m.M
	Y = aw
	Z = i
	aa = av
	goto d
L:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto M
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	bc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bc {
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bd
	if bd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto e
aw:
	a8 = 0
	a9 = m.Env.PyObject_Call(m, i, a5, a8)
	a = m.M
	if a9 != 0 {
		af = a9
		goto L
	}
	Y = a8
	Z = i
	aa = 424
	goto d
as:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto t
	}
	ag = O + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if O == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 2
	if 1073741821 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		goto ax
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+84))
	bk = ag
	ay = dH
ay:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		ah = ay
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ah = ay
u:
	if ah&536870912 == 0 {
		goto i
	}
	bm = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[17])))
	az = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[18])))
	dM = *(*int32)(unsafe.Add(a, uint32(az)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dL, az, dM)
	a = m.M
	if P == 0 {
		goto az
	}
	bn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bn {
		r = P
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bn + 1
	r = P
N:
	dQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dR = m.G21
	if dQ == dR {
		goto aA
	}
	bu = b + 84
	B = 0
	Q = r
	bv = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	bw = 0
	ai = Fn965(m, Q, bu, bv, bw)
	a = m.M
	if B == bw {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bx {
		goto v
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = by
	if by != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bz {
		goto O
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bA
	if bA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	if ai != 0 {
		goto aC
	}
	E = 0
	F = d
	G = 426
	goto c
ax:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dK)+84))
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		ah = bi
		goto u
	}
	bk = bj
	ay = bi
	goto ay
t:
	dI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+84))
	ah = dJ
	goto u
P:
	E = ax
	F = d
	G = 426
	goto c
i:
	dS = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[19])))
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bD + 1
aD:
	aC = 0
	w = aC
	bE = aC
	C = aC
	bF = 1
aE:
	e = *(*int32)(unsafe.Add(a, uint32(f+16+bE<<2)))
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bG + 1
aF:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dT = m.G20
	if bH == dT {
		goto Q
	}
	dU = m.G5
	if e == dU {
		goto Q
	}
	bI = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bI + 25192
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dV
	dW = m.G10
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, bI+24732, b)
	a = m.M
	bJ = 0
	x = C
	y = w
	n = bJ
	z = d
	t = f
	A = 427
	o = e
	p = bJ
	goto a
az:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto aG
	}
	dN = m.G15
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bo, dO)
	a = m.M
	if dP == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bp = Fn972(m, az)
	a = m.M
	if bp == 0 {
		goto P
	}
	r = bp
	goto N
aA:
	aA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bq {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bq + 1
aH:
	br = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < br {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = br + 1
aI:
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		goto R
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	bu = b + 80
	B = aB
	Q = aA
	bv = 2
	goto aB
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto i
S:
	x = e
	y = u
	n = g
	z = d
	t = f
	A = cv
	o = 0
	p = cw
	goto a
aJ:
	cv = 430
	cw = T
	goto S
Q:
	if C == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 1
aK:
	bN = 0
	R = 428
	S = m.Env.PyList_New(m, bN)
	a = m.M
	if S == 0 {
		x = e
		y = w
		n = bN
		z = d
		t = f
		A = R
		o = 0
		p = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	j = m.Env.PyObject_VectorcallMethod(m, d0, b+80, int32(-2147483645), int32(0))
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto T
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	bQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bQ {
		goto U
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bR
	if bR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
U:
	T = 0
	if j == 0 {
		cz = e
		cA = w
		cB = d
		cC = f
		cD = R
		cE = T
		goto E
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d1 = m.G30
	if bS == d1 {
		goto aL
	}
	d2 = m.G31
	if bS != d2 {
		goto aM
	}
aL:
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if bT <= 1073741823 {
		goto aN
	}
	an = 0
	g = j
	U = 0
x:
	l = an
	k = w
j:
	if U != 0 {
		goto aO
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d6 = m.G30
	bY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d5 != d6 {
		goto aP
	}
	if bY <= l {
		goto k
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(d7+l<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bZ < 1073741824 {
		aG = aE
		b1 = bZ
		goto V
	}
	aH = aE
W:
	V = l + 1
	u = aH
aQ:
	if k == 0 {
		goto y
	}
	cc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cc {
		goto y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cd
	if cd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	eb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+87)))
	if ec&32 == 0 {
		l = V
		k = u
		goto j
	}
	ce = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[17])))
	aI = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[18])))
	ee = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ed, aI, ee)
	a = m.M
	if W == 0 {
		goto aR
	}
	cf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cf {
		s = W
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cf + 1
	s = W
X:
	ei = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ej = m.G21
	if ei == ej {
		goto aS
	}
	X = s
	D = 0
	cm = -2147483647
	cn = b + 84
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	co = 0
	ao = Fn965(m, X, cn, cm, co)
	a = m.M
	if D == co {
		goto z
	}
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cp {
		goto z
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cq
	if cq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		goto Y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cs
	if cs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Y:
	if ao != 0 {
		goto aU
	}
	cv = 430
	cw = 0
	goto S
Z:
	if 1073741823 < aD {
		an = ak
		g = al
		U = am
		goto x
	}
	bX = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	if bX != 0 {
		an = ak
		g = al
		U = am
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	an = ak
	g = al
	U = am
	goto x
aM:
	aj = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if aj != 0 {
		goto aV
	}
	x = e
	y = w
	n = 0
	z = d
	t = f
	A = R
	o = j
	p = T
	goto a
aN:
	bU = bT + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	bV = 0
	ak = bV
	al = j
	aD = bU
	am = bV
	goto Z
aV:
	d3 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(d3)+112))
	if bW == 0 {
		x = e
		y = w
		n = aj
		z = d
		t = f
		A = R
		o = j
		p = T
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = -1
	al = aj
	aD = d4
	am = bW
	goto Z
k:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto aa
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	b6 = 1
	if bF&b6 != 0 {
		w = k
		bE = b6
		C = e
		bF = 0
		goto aE
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto ab
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ab:
	b9 = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ca {
		H = k
		I = b9
		J = d
		K = e
		goto l
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = ca + 1
	H = k
	I = cb
	J = d
	K = e
	goto l
aO:
	b2 = m.T0[U].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if b2 != 0 {
		V = l
		u = b2
		goto aQ
	}
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto k
	}
	d8 = m.G25
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = Fn993(m, b3, d9)
	a = m.M
	if ea != 0 {
		goto aW
	}
	x = e
	y = k
	n = g
	z = d
	t = f
	A = R
	o = 0
	p = T
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(aG))) = b1 + 1
	aH = aG
	goto W
aP:
	if bY <= l {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+16+l<<2)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b0 {
		aH = aF
		goto W
	}
	aG = aF
	b1 = b0
	goto V
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ac:
	goto aJ
aR:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aX
	}
	ef = m.G15
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, cg, eg)
	a = m.M
	if eh == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	ch = Fn972(m, aI)
	a = m.M
	if ch == 0 {
		goto ac
	}
	s = ch
	goto X
aS:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ci {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ci + 1
aY:
	cj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cj {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cj + 1
aZ:
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	X = aJ
	D = aK
	cm = 2
	cn = b + 80
	goto aT
aU:
	ct = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ct {
		l = V
		k = u
		goto j
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cu
	if cu != 0 {
		l = V
		k = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	l = V
	k = u
	goto j
}
func Fn2071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, du, b, dv, aD, aE, bi, dw, dx, r, al, dy, dz, dA, am, bj int32
	var e, bk, bl, dB, aF, dC, R, bm, an, dD, dE, dF, bn, bo, bp, dG int32
	var dH, dI, bq, j, dJ, dK, aG, aH, br, bs, bt, bu, bv, S, E, bw int32
	var bx, F, by, bz, bA, bB, bC, dL, aI, dM, T, bD, bE, dN, dO, dP int32
	var bF, G, bG, bH, bI, bJ, bK, dQ, aJ, dR, U, bL, bM, dS, dT, dU int32
	var bN, k, dV, dW, aK, aL, bO, bP, bQ, bR, H, V, bS, bT, bU, I int32
	var bV, bW, bX, bY, g, aM, bZ, b0, dX, dY, f, c, b1, b2, aN, b3 int32
	var b4, dZ, d0, d1, ao, b5, b6, b7, b8, b9, d2, d3, d4, ca, cb, cc int32
	var cd, ce, aO, J, ap, aP, d5, d6, d, cf, cg, ch, ci, d7, aQ, d8 int32
	var W, cj, ck, d9, ea, eb, cl, l, ec, cm, ed, cn, ee, ef, h, co int32
	var cp, cq, eg, aR, eh, X, cr, cs, ei, ej, ek, ct, n, el, cu, em int32
	var cv, en, eo, i, cw, cx, cy, ep, aS, eq, Y, cz, cA, er, es, et int32
	var cB, o, eu, cC, ev, cD, ew, ex, p, cE, cF, ey, ez, eA, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, K, cS, cT, cU, aT, cV int32
	var cW, cX, cY, aU, cZ, c0, c1, L, aV, aW, aq, c2, eB, c3, eC, eD int32
	var c4, c5, c6, c7, c8, c9, aX, ar, aY, aZ, a0, a1, a2, da, db, as int32
	var at, au, av, aw, ax, dc, dd, N, O, P, s, Q, Z, aa, ab, ac int32
	var ad, ae, de, df, t, u, v, w, x, dg, dh, di, y, z, A, B int32
	var dj, a3, a4, a5, a6, a7, a8, a9, ba, bb, dk, bc, dl, bd, be, bf int32
	var bg, dm, af, ag, ah, ai, ay, az, aA, aB, dn, do, C, D, q, dp int32
	var dq, aC, dr, ds, dt, aj, ak int32
	var eE int64
	_, _, _ = dA, dF, d4
	bh = 0
	du = m.G0
	b = du - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	dv = m.G1
	eE = *(*int64)(unsafe.Add(a, uint32(dv)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eE
	if l3 == bh {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto b
	}
	if aD == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an + 40895
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an + 95378
	dD = m.G10
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, an+94797, b+16)
	a = m.M
b:
	dt = m.G1
	Fn1806(m, dt+40868, 154, dt+2056)
	a = m.M
	aj = 0
	ak = b
e:
	m.G0 = ak + 80
	return aj
f:
	if C == 0 {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dp {
		goto k
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dq
	if dq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if aC == 0 {
		aj = D
		ak = q
		goto e
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dr {
		aj = D
		ak = q
		goto e
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ds
	if ds != 0 {
		aj = D
		ak = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	aj = D
	ak = q
	goto e
u:
	dn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dn {
		C = ay
		D = az
		q = aA
		goto f
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = do
	if do != 0 {
		C = ay
		D = az
		q = aA
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	C = ay
	D = az
	q = aA
	goto f
g:
	if ai == 0 {
		C = af
		D = ag
		q = ah
		goto f
	}
	ay = af
	az = ag
	aA = ah
	aB = ai
	goto u
v:
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dm
	if dm != 0 {
		af = bc
		ag = bd
		ah = be
		ai = bf
		goto g
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	af = bc
	ag = bd
	ah = be
	ai = bf
	goto g
w:
	dk = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dk {
		af = a7
		ag = a8
		ah = a9
		ai = ba
		goto g
	}
	bc = a7
	dl = dk
	bd = a8
	be = a9
	bf = ba
	bg = bb
	goto v
x:
	if a6 == 0 {
		af = a3
		ag = a4
		ah = b
		ai = a5
		goto g
	}
	a7 = a3
	a8 = a4
	a9 = b
	ba = a5
	bb = a6
	goto w
a:
	dj = m.G1
	Fn1806(m, dj+40868, B, dj+2056)
	a = m.M
	a3 = y
	a4 = 0
	a5 = z
	a6 = A
	goto x
l:
	di = 0
	y = e
	z = di
	A = di
	B = 157
	goto a
m:
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dK = m.G21
	if dJ == dK {
		goto am
	}
	bv = b + 76
	S = j
	E = 0
	bw = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	bx = 0
	F = Fn1802(m, S, bv, bw, bx)
	a = m.M
	if E == bx {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto n
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	if bz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	bA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bA {
		goto y
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bB
	if bB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	if F == 0 {
		goto l
	}
	bC = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[21])))
	aI = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[22])))
	dM = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aI, dM)
	a = m.M
	if T == 0 {
		goto ao
	}
	bD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bD {
		G = T
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bD + 1
	G = T
z:
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto A
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	bI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bI {
		goto B
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ
	if bJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	if F == G {
		goto ap
	}
	L = e
	aV = 0
	aW = 0
aq:
	aq = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aq != 0 {
		goto ar
	}
	y = L
	z = aV
	A = aW
	B = 162
	goto a
as:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto at
	}
	dG = m.G15
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bp, dH)
	a = m.M
	if dI == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bq = Fn1813(m, aF)
	a = m.M
	if bq == 0 {
		goto l
	}
	j = bq
	goto m
au:
	if r == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bn {
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bo
	if bo != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
o:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bk + 1
av:
	bl = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[21])))
	aF = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[23])))
	dC = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dB, aF, dC)
	a = m.M
	if R == 0 {
		goto as
	}
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bm {
		j = R
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bm + 1
	j = R
	goto m
s:
	if l2 != 1 {
		goto al
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bj {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bj + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	e = am
	goto o
t:
	dw = m.G1
	dx = Fn2072(m, l3, l1+l2<<2, b+72, b+68, l2, aD, dw+40895)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dx < 0 {
		goto au
	}
	if l2 != 0 {
		e = r
		goto o
	}
	if r != 0 {
		e = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al + 40895
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al + 95378
	dy = m.G10
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, al+94797, b+48)
	a = m.M
	goto b
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bi + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	goto t
am:
	aG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < br {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = br + 1
ay:
	bs = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bs {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bs + 1
az:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto C
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	bv = b + 72
	S = aG
	E = aH
	bw = 2
	goto an
h:
	if u == 0 {
		y = t
		z = v
		A = w
		B = x
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dg {
		y = t
		z = v
		A = w
		B = x
		goto a
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dh
	if dh != 0 {
		y = t
		z = v
		A = w
		B = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	y = t
	z = v
	A = w
	B = x
	goto a
p:
	de = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < de {
		t = Z
		u = aa
		v = ab
		w = ac
		x = ae
		goto h
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = df
	if df != 0 {
		t = Z
		u = aa
		v = ab
		w = ac
		x = ae
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	t = Z
	u = aa
	v = ab
	w = ac
	x = ae
	goto h
c:
	if s == 0 {
		goto aA
	}
	Z = N
	aa = O
	ab = P
	ac = s
	ad = s
	ae = Q
	goto p
D:
	dc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dc {
		N = as
		O = at
		P = au
		s = av
		Q = ax
		goto c
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dd
	if dd != 0 {
		N = as
		O = at
		P = au
		s = av
		Q = ax
		goto c
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	N = as
	O = at
	P = au
	s = av
	Q = ax
	goto c
E:
	da = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < da {
		goto F
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = db
	if db != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
F:
	if a1 == 0 {
		N = aX
		O = aY
		P = aZ
		s = a0
		Q = a2
		goto c
	}
	as = aX
	at = aY
	au = aZ
	av = a0
	aw = a1
	ax = a2
	goto D
G:
	c9 = 0
	aX = e
	ar = c5
	aY = c6
	aZ = c9
	a0 = c9
	a1 = c7
	a2 = c8
	goto E
H:
	c4 = 0
	c5 = F
	c6 = c4
	c7 = c4
	c8 = 157
	goto G
ao:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aB
	}
	dN = m.G15
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bE, dO)
	a = m.M
	if dP == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bF = Fn1813(m, aI)
	a = m.M
	if bF == 0 {
		goto H
	}
	G = bF
	goto z
ap:
	bK = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[21])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[24])))
	dR = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aJ, dR)
	a = m.M
	if U == 0 {
		goto aC
	}
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		k = U
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bL + 1
	k = U
I:
	dV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dW = m.G21
	if dV == dW {
		goto aD
	}
	H = 0
	V = k
	bS = b + 76
	bT = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	bU = 0
	I = Fn1802(m, V, bS, bT, bU)
	a = m.M
	if H == bU {
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bX {
		goto J
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bY
	if bY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
J:
	if I == 0 {
		goto i
	}
	g = m.Env.PyObject_GetIter(m, I)
	a = m.M
	if g != 0 {
		goto aF
	}
	aM = 0
	Z = e
	aa = aM
	ab = aM
	ac = aM
	ad = I
	ae = 158
	goto p
K:
	y = e
	z = c1
	A = 0
	B = 158
	goto a
i:
	c1 = 0
	goto K
aC:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aG
	}
	dS = m.G15
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bM, dT)
	a = m.M
	if dU == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bN = Fn1813(m, aJ)
	a = m.M
	if bN == 0 {
		goto i
	}
	k = bN
	goto I
aD:
	aK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bO {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bO + 1
aH:
	bP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bP {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bP + 1
aI:
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto L
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	if bR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	H = aL
	V = aK
	bS = b + 72
	bT = 2
	goto aE
aF:
	bZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bZ {
		goto M
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b0
	if b0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
M:
	dX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+112))
	f = m.T0[dY].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if f == 0 {
		goto aJ
	}
	c = m.Env.PySequence_List(m, g)
	a = m.M
	if c == 0 {
		c5 = g
		c6 = 0
		c7 = f
		c8 = 158
		goto G
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto N
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		goto O
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ce + 1
aK:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= aO {
		goto aL
	}
	aU = 0
P:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		goto Q
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	L = f
	aV = aU
	aW = c
	goto aq
aJ:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto R
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	aN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	if b3 == 0 {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if b4 == 0 {
		goto d
	}
	dZ = m.G25
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = Fn1841(m, b4, d0)
	a = m.M
	if d1 == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+88)) = b5
	if ao == b5 {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b6 {
		goto d
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b7
	if b7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
d:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b8
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9 + 24961
	d2 = m.G24
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, b9+48057, b)
	a = m.M
	c1 = b8
	goto K
aL:
	J = 0
	ap = aO
	aP = aO<<2 + -4
aM:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap <= d5 {
		goto aN
	}
	aU = J
	goto P
S:
	Z = f
	aa = cX
	ab = d
	ac = c
	ad = c
	ae = cY
	goto p
T:
	cX = 0
	cY = 160
	goto S
U:
	as = f
	at = cW
	au = d
	av = c
	aw = h
	ax = 160
	goto D
V:
	cW = 0
	goto U
W:
	aX = f
	ar = i
	aY = cV
	aZ = d
	a0 = c
	a1 = h
	a2 = 160
	goto E
X:
	cV = 0
	goto W
j:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K != 0 {
		goto aO
	}
	N = f
	O = 0
	P = d
	s = c
	Q = 161
	goto c
aP:
	cM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cM {
		goto Y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cN
	if cN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	cO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cO {
		goto Z
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cP
	if cP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cQ {
		goto j
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	if cR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto j
aN:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(d6+aP)))
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cf + 1
aQ:
	if J == 0 {
		goto r
	}
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto r
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ch
	if ch != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	ci = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[21])))
	aQ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[25])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, d7, aQ, d8)
	a = m.M
	if W == 0 {
		goto aR
	}
	cj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cj {
		l = W
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cj + 1
	l = W
aa:
	ec = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[26])))
	ed = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if cn == 0 {
		goto aS
	}
	ee = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, l, cm)
	a = m.M
	h = ee
aT:
	if h != 0 {
		goto aU
	}
	cX = l
	cY = 160
	goto S
aR:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto aV
	}
	d9 = m.G15
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, ck, ea)
	a = m.M
	if eb == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	cl = Fn1813(m, aQ)
	a = m.M
	if cl == 0 {
		goto T
	}
	l = cl
	goto aa
aS:
	ef = m.Env.PyObject_GetAttr(m, l, cm)
	a = m.M
	h = ef
	goto aT
aU:
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < co {
		goto ab
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cp
	if cp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	cq = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[21])))
	aR = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[25])))
	eh = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aR, eh)
	a = m.M
	if X == 0 {
		goto aW
	}
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		n = X
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cr + 1
	n = X
ac:
	el = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[27])))
	em = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if cv == 0 {
		goto aX
	}
	en = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, n, cu)
	a = m.M
	i = en
aY:
	if i == 0 {
		cW = n
		goto U
	}
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cw {
		goto ad
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cx
	if cx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	cy = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[21])))
	aS = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[25])))
	eq = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, ep, aS, eq)
	a = m.M
	if Y == 0 {
		goto aZ
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cz {
		o = Y
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cz + 1
	o = Y
ae:
	eu = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[28])))
	ev = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if cD == 0 {
		goto a0
	}
	ew = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, o, cC)
	a = m.M
	p = ew
a1:
	if p == 0 {
		cV = o
		goto W
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cE {
		goto af
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cF
	if cF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	ey = m.Env.PyObject_IsInstance(m, d, h)
	a = m.M
	if ey != 0 {
		goto ag
	}
	ez = m.Env.PyObject_IsInstance(m, d, i)
	a = m.M
	if ez != 0 {
		goto ag
	}
	eA = m.Env.PyObject_IsInstance(m, d, p)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cG {
		goto ah
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cH
	if cH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto ai
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ai:
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cK {
		goto aj
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cL
	if cL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aj:
	if eA != 0 {
		goto j
	}
	if ap < 2 {
		aU = d
		goto P
	}
	J = d
	ap = ap + -1
	aP = aP + -4
	goto aM
aW:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto a2
	}
	ei = m.G15
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, cs, ej)
	a = m.M
	if ek == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	ct = Fn1813(m, aR)
	a = m.M
	if ct == 0 {
		goto V
	}
	n = ct
	goto ac
aX:
	eo = m.Env.PyObject_GetAttr(m, n, cu)
	a = m.M
	i = eo
	goto aY
aZ:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto a3
	}
	er = m.G15
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_GivenExceptionMatches(m, cA, es)
	a = m.M
	if et == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cB = Fn1813(m, aS)
	a = m.M
	if cB == 0 {
		goto X
	}
	o = cB
	goto ae
a0:
	ex = m.Env.PyObject_GetAttr(m, o, cC)
	a = m.M
	p = ex
	goto a1
ag:
	goto aP
aO:
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cS {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cS + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = f
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cT + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = d
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(cU <= 1073741823) {
		ay = f
		az = K
		aA = b
		aB = d
		goto u
	}
	aT = cU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		bc = f
		dl = aT
		bd = K
		be = b
		bf = d
		bg = c
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a7 = f
	a8 = K
	a9 = b
	ba = d
	bb = c
	goto w
ar:
	c2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c2 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = c2 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = L
	eB = m.G5
	c3 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < c3 {
		goto a7
	}
	eC = m.G5
	*(*int32)(unsafe.Add(a, uint32(eC))) = c3 + 1
a7:
	eD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = eD
	a3 = L
	a4 = aq
	a5 = aV
	a6 = aW
	goto x
aA:
	t = N
	u = O
	v = P
	w = 0
	x = Q
	goto h
}
func Fn2515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, k, l, c, d, n, e, o, p, q, r, f, s, t, u int32
	var v, g, w, x, h, y, z, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G17
	if b == j {
		goto d
	}
	k = m.G17
	l = m.Env.PyType_IsSubtype(m, b, k)
	a = m.M
	if l == 0 {
		goto a
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d&8 == 0 {
		goto a
	}
	if d&32 != 0 {
		e = 0
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = m.G1
	r = m.Env.Py_EnterRecursiveCall(m, q+12646)
	a = m.M
	if r == 0 {
		goto f
	}
	return 0
b:
	return i
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+85)))
	if w&8 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+28))
	h = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	if h == 0 {
		goto c
	}
	y = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, -2147483647, 0)
	a = m.M
	return y
f:
	f = m.T0[o].(func(*base.Module, int32, int32) int32)(m, e, p)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if f != 0 {
		i = f
		goto b
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		return 0
	}
	t = m.G1
	u = m.G14
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetString(m, v, t+45831)
	a = m.M
	return 0
c:
	z = m.Env.PyObject_VectorcallDict(m, l0, l1, int32(-2147483647), int32(0))
	a = m.M
	i = z
	goto b
}
func Fn4419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, cH, b, aM, Z, aN, cI, cJ, e, i, H, aa, aO, cK, cL, cM int32
	var cN, cO, aP, aQ, ab, cP, cQ, cR, cS, aR, aS, cT, ac, cU, B, aT int32
	var aU, cV, cW, cX, aV, j, cY, aW, cZ, aX, c0, c1, g, aY, ad, aZ int32
	var a0, a1, c2, ae, c3, C, a2, a3, c4, c5, c6, a4, s, c7, c8, af int32
	var ag, a5, a6, a7, a8, x, t, a9, ba, ah, c9, da, u, bb, db, bc int32
	var bd, be, bf, bg, bh, bi, bj, I, ai, bk, bl, bm, bn, bo, aj, dc int32
	var bp, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, J, bq, K, do int32
	var dp, dq, ak, dr, br, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var L, v, n, al, bs, bt, bu, bv, bw, dD, am, dE, D, bx, by, dF int32
	var dG, dH, an, N, dI, bz, dJ, bA, dK, dL, k, bB, O, ao, bC, bD int32
	var bE, dM, dN, ap, aq, bF, bG, bH, bI, bJ, y, E, bK, bL, dO, dP int32
	var c, bM, bN, bO, bP, ar, as, bQ, bR, at, dQ, bS, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, P, bT, f, d2, bU, d3, bV, d4, d5 int32
	var w, au, d, bW, bX, av, d6, bY, bZ, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, eg, eh, Q, aw, ax, ay, ei, R, az, b0, h, ej, ek, b1 int32
	var el, em, b2, b3, b4, b5, b6, z, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, aA, aB, aC, cj, aD, aE, aF, aG, aH, o, p, A int32
	var q, F, r, S, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, aI int32
	var en, aJ, T, aK, cv, l, U, cw, cx, V, cy, cz, W, cA, cB, X int32
	var cC, cD, Y, cE, cF, cG, G int32
	var eo, ep int64
	_, _, _ = cO, cS, dq
	aL = 0
	cH = m.G0
	b = cH - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aM = m.G1
	eo = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ep
	if l3 == aL {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto a
	}
	if Z == 0 {
		goto s
	}
	if l2 != 0 {
		goto t
	}
	aN = 0
	cI = m.G1
	cJ = Fn4402(m, l3, l1+l2<<2, b+80, b+64, aN, Z, cI+48718)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cJ < aN {
		goto ae
	}
	if e != 0 {
		goto af
	}
	aa = b + 80
u:
	aO = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aa)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO + 48718
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	cM = m.G10
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, aO+84514, b+48)
	a = m.M
ae:
	if e == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X == 0 {
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cC {
		goto f
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cD
	if cD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cE {
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cF
	if cF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
g:
	cG = m.G1
	Fn4355(m, cG+48704, 80, cG+2115)
	a = m.M
	G = 0
d:
	m.G0 = b + 112
	return G
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cw {
		goto h
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cx
	if cx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cy {
		goto i
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cz
	if cz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		G = l
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cA {
		G = l
		goto d
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cB
	if cB != 0 {
		G = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	G = l
	goto d
v:
	if 1073741823 < aJ {
		l = T
		goto b
	}
	cv = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cv
	if cv != 0 {
		l = T
		goto b
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	l = T
	goto b
w:
	en = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = en
	T = 0
	aK = aI
	goto v
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S == 0 {
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		goto j
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cl
	if cl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cm {
		goto k
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	if cn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < co {
		goto l
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cp
	if cp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cq {
		goto m
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cr
	if cr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	cs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cs {
		goto n
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ct
	if ct != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	cu = m.G1
	Fn4355(m, cu+48704, F, cu+2115)
	a = m.M
	if A != 0 {
		aI = A
		goto w
	}
	l = 0
	goto b
o:
	o = aD
	p = aE
	A = 0
	q = aF
	F = aG
	r = aH
	goto c
p:
	cj = 0
	aD = aA
	aE = cj
	aF = cj
	aG = aB
	aH = aC
	goto o
x:
	aA = 0
	aB = ch
	aC = ci
	goto p
y:
	ch = 83
	ci = 0
	goto x
z:
	aA = g
	aB = 86
	aC = 0
	goto p
A:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dr = m.G20
	if ak != dr {
		goto ag
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		v = i
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = br + 1
	v = i
B:
	n = Fn4420(m, b+108, v)
	a = m.M
	if n != 0 {
		goto ah
	}
	aA = v
	aB = 89
	aC = 0
	goto p
t:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K + 48718
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K + 24961
	do = m.G10
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, K+94797, b+16)
	a = m.M
	goto a
ai:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	aS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[32])))
	ac = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[33])))
	cU = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cT, ac, cU)
	a = m.M
	if B == aR {
		goto aj
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		j = B
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aT + 1
	j = B
C:
	cY = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[34])))
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if aX == 0 {
		goto ak
	}
	c0 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, j, aW)
	a = m.M
	g = c0
al:
	aY = 83
	if g != 0 {
		goto am
	}
	ad = 0
	aD = ad
	aE = j
	aF = ad
	aG = aY
	aH = ad
	goto o
s:
	if l2 != 0 {
		goto t
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 48718
	cP = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cP
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, ab+84514, b)
	a = m.M
	goto a
af:
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if i == 0 {
		aa = b + 80 | 4
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H != 0 {
		goto ai
	}
	aa = b + 80 | 8
	goto u
aj:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto an
	}
	cV = m.G15
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, aU, cW)
	a = m.M
	if cX == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aV = Fn4357(m, ac)
	a = m.M
	if aV == 0 {
		goto y
	}
	j = aV
	goto C
ak:
	c1 = m.Env.PyObject_GetAttr(m, j, aW)
	a = m.M
	g = c1
	goto al
am:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	a1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[32])))
	ae = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[35])))
	c3 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, c2, ae, c3)
	a = m.M
	if C == 0 {
		goto ao
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		s = C
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a2 + 1
	s = C
E:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c8 = m.G21
	if c7 == c8 {
		goto ap
	}
	x = g
	t = 0
	a9 = b + 80 | 4
	ba = -2147483648
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	ah = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = da
	u = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[38])))
	if u == 0 {
		bk = x
		bl = s
		bm = t
		goto ar
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bb + 1
as:
	db = m.Env.PyObject_Vectorcall(m, x, a9, ba, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = db
	if t == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I != 0 {
		goto at
	}
	ai = 0
	bk = ai
	bl = ai
	bm = ai
ar:
	aD = bk
	aE = bl
	aF = bm
	aG = aY
	aH = 0
	goto o
ao:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto au
	}
	c4 = m.G15
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, a3, c5)
	a = m.M
	if c6 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a4 = Fn4357(m, ae)
	a = m.M
	if a4 == 0 {
		goto z
	}
	s = a4
	goto E
ap:
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a5 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a5 + 1
av:
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a6 + 1
aw:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto I
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	x = af
	t = ag
	a9 = b + 80
	ba = 1
	goto aq
at:
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dc = m.G20
	if aj != dc {
		goto ax
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bp + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	goto A
ax:
	dd = m.G34
	if aj != dd {
		goto az
	}
	de = m.G34
	df = *(*int32)(unsafe.Add(a, uint32(de)+44))
	dg = m.T0[df].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	J = dg
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	if J != 0 {
		goto A
	}
	bq = m.G1
	Fn4355(m, bq+48704, 89, bq+2115)
	a = m.M
	l = 0
	goto b
az:
	dh = m.G33
	if aj == dh {
		di = m.G33
		dj = *(*int32)(unsafe.Add(a, uint32(di)+44))
		dk = m.T0[dj].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		J = dk
		goto K
	}
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[39])))
	dn = m.Env.PyObject_Format(m, e, dm)
	a = m.M
	J = dn
	goto K
ag:
	ds = m.G34
	if ak != ds {
		goto aA
	}
	dt = m.G34
	du = *(*int32)(unsafe.Add(a, uint32(dt)+44))
	dv = m.T0[du].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	L = dv
L:
	if L != 0 {
		v = L
		goto B
	}
	ch = 89
	ci = 0
	goto x
aA:
	dw = m.G33
	if ak == dw {
		dx = m.G33
		dy = *(*int32)(unsafe.Add(a, uint32(dx)+44))
		dz = m.T0[dy].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		L = dz
		goto L
	}
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[39])))
	dC = m.Env.PyObject_Format(m, i, dB)
	a = m.M
	L = dC
	goto L
ah:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bs {
		goto M
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bt
	if bt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto N
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	bw = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[32])))
	am = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[40])))
	dE = *(*int32)(unsafe.Add(a, uint32(am)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dD, am, dE)
	a = m.M
	if D == 0 {
		goto aB
	}
	bx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bx {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bx + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	N = D
aD:
	dI = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[41])))
	dJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bA == 0 {
		goto aE
	}
	dK = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, N, bz)
	a = m.M
	k = dK
aF:
	bB = 90
	if k != 0 {
		goto aG
	}
	O = 0
	o = O
	p = O
	A = n
	q = O
	F = bB
	r = O
	goto c
O:
	cg = m.G1
	Fn4355(m, cg+48704, 90, cg+2115)
	a = m.M
	aI = n
	goto w
aB:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto P
	}
	dF = m.G15
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, by, dG)
	a = m.M
	if dH != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto O
P:
	an = Fn4357(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	if an == 0 {
		goto O
	}
	N = an
	goto aD
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aE:
	dL = m.Env.PyObject_GetAttr(m, N, bz)
	a = m.M
	k = dL
	goto aF
aG:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Q:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
	dM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dN = m.G21
	if dM == dN {
		goto aI
	}
	bJ = b + 80 | 4
	y = bE
	E = k
	bK = -2147483645
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	bL = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dP
	c = Fn4382(m, E, bJ, bK)
	a = m.M
	if y == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bM {
		goto r
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	if bN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	ar = 0
	if c != 0 {
		goto aK
	}
	as = 0
	o = as
	p = as
	A = n
	q = ar
	F = bB
	r = as
	goto c
aI:
	ap = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bF {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bF + 1
aL:
	bG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bG {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bG + 1
aM:
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto S
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	bJ = b + 80
	y = aq
	E = ap
	bK = 4
	goto aJ
aK:
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto T
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	if bR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = m.G20
	if at != dQ {
		goto aN
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		f = c
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
	f = c
U:
	d2 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[44])))
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bV == 0 {
		goto aO
	}
	d4 = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, H, bU)
	a = m.M
	w = d4
aP:
	au = 91
	if w != 0 {
		goto aQ
	}
	aw = 0
	ax = au
	ay = f
V:
	o = aw
	p = 0
	A = c
	q = ar
	F = ax
	r = ay
	goto c
W:
	o = 0
	p = cf
	A = c
	q = ar
	F = au
	r = f
	goto c
e:
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	el = *(*int32)(unsafe.Add(a, uint32(f)+8))
	em = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b3 = 25
	b4 = 31
	b5 = 2
	b6 = 7
	z = Fn4414(m, b+80, el+em+1, b2<<(uint(b3)%32)>>(uint(b4)%32)+int32(uint32(b2)>>(uint(b5)%32))&b6|(b1<<(uint(b3)%32)>>(uint(b4)%32)+int32(uint32(b1)>>(uint(b5)%32))&b6))
	a = m.M
	if z == 0 {
		cf = h
		goto W
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		goto Y
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ca
	if ca != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto Z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	cd = *(*int32)(unsafe.Add(a, uint32(z)))
	if cd <= 1073741823 {
		goto aR
	}
	l = z
	goto b
aa:
	if 1073741823 < az {
		h = R
		goto e
	}
	b0 = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		h = R
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = R
	goto e
aS:
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	R = Q
	az = ei
	goto aa
aN:
	dR = m.G34
	if at != dR {
		goto aT
	}
	dS = m.G34
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+44))
	dU = m.T0[dT].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	P = dU
ab:
	if P != 0 {
		f = P
		goto U
	}
	bT = 0
	aw = bT
	ax = 91
	ay = bT
	goto V
aT:
	dV = m.G33
	if at == dV {
		dW = m.G33
		dX = *(*int32)(unsafe.Add(a, uint32(dW)+44))
		dY = m.T0[dX].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		P = dY
		goto ab
	}
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[39])))
	d1 = m.Env.PyObject_Format(m, c, d0)
	a = m.M
	P = d1
	goto ab
aO:
	d5 = m.Env.PyObject_GetAttr(m, H, bU)
	a = m.M
	w = d5
	goto aP
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	d = Fn4382(m, w, b+80|4, -2147483648)
	a = m.M
	if d == 0 {
		cf = w
		goto W
	}
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		goto ac
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d6 = m.G20
	if av != d6 {
		goto aU
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if bY <= 1073741823 {
		goto aV
	}
	h = d
	goto e
aU:
	d7 = m.G34
	if av != d7 {
		goto aW
	}
	d8 = m.G34
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+44))
	ea = m.T0[d9].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	Q = ea
ad:
	if Q != 0 {
		goto aS
	}
	aw = d
	ax = au
	ay = f
	goto V
aV:
	bZ = bY + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	R = d
	az = bZ
	goto aa
aW:
	eb = m.G33
	if av == eb {
		ec = m.G33
		ed = *(*int32)(unsafe.Add(a, uint32(ec)+44))
		ee = m.T0[ed].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		Q = ee
		goto ad
	}
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[39])))
	eh = m.Env.PyObject_Format(m, d, eg)
	a = m.M
	Q = eh
	goto ad
aR:
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ce
	aJ = ce
	T = z
	aK = z
	goto v
}
func Fn4445(m *base.Module) int32 {
	a := m.M
	var aH, b, N, c, l, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, O, d int32
	var aR, aS, aT, aU, aV, aW, aX, P, Q, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, R, B, a6, a7, a8, a9, ba, S, n, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, T, i, bk, bl, bm, bn, bo, U, V, bp, W, bq, br int32
	var bs, bt, X, s, bu, bv, bw, bx, by, bz, Y, C, bA, bB, bC, bD int32
	var bE, Z, aa, J, bF, bG, bH, bI, ab, p, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, ac, t, bR, bS, bT, bU, bV, bW, ad, f, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, ae, b7, b8, b9, ca, af, D, cb, cc, cd int32
	var ce, cf, ag, o, cg, ch, ci, cj, ck, cl, cm, cn, co, ah, E, cp int32
	var cq, cr, cs, ct, ai, q, cu, cv, cw, cx, cy, cz, cA, aj, F, cB int32
	var cC, cD, cE, cF, ak, u, cG, cH, cI, cJ, cK, cL, al, v, cM, cN int32
	var cO, cP, cQ, am, G, cR, cS, cT, cU, cV, an, k, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, ao, w, c6, ap, c7, c8, c9, da, aq, H int32
	var db, dc, dd, de, df, ar, x, dg, dh, di, dj, dk, dl, as, g, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, at, y, dA int32
	var dB, dC, dD, dE, dF, au, r, dG, dH, dI, dJ, dK, dL, dM, av, j int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, aw, e, dZ, d0 int32
	var d1, ax, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ay, h int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, az, z int32
	var es, et, eu, ev, ew, ex, aA, A, ey, ez, eA, eB, eC, eD, aB, aC int32
	var aD, K, aE, L, aF, aG, I int32
	var eE, eF int64
	aH = m.G0
	b = aH - 192
	m.G0 = b
	N = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		I = N
		goto b
	}
	l = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[51])))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53])))
	O = Fn4471(m, b+124, b+128, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54]))) = O
	if O == 0 {
		goto a
	}
	d = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aX
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Q
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	R = Fn4471(m, b+120, b+128, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71]))) = R
	if R == 0 {
		goto a
	}
	B = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[51])))
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[62])))
	ba = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[74])))
	S = Fn4471(m, b+116, b+128, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[75]))) = S
	if S == 0 {
		goto a
	}
	n = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[51])))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[74])))
	T = Fn4471(m, b+112, b+128, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[79]))) = T
	if T == 0 {
		goto a
	}
	i = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bo
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = V
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bp
	W = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = W
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70])))
	X = Fn4471(m, b+108, b+128, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89]))) = X
	if X == 0 {
		goto a
	}
	s = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[51])))
	by = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[63])))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[74])))
	Y = Fn4471(m, b+104, b+128, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[92]))) = Y
	if Y == 0 {
		goto a
	}
	C = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[51])))
	bD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[84])))
	bE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[74])))
	Z = Fn4471(m, b+100, b+128, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[95]))) = Z
	if Z == 0 {
		goto a
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	J = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[51])))
	bH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[86])))
	bI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[74])))
	ab = Fn4471(m, b+96, b+128, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[97]))) = ab
	if ab == aa {
		goto a
	}
	p = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[51])))
	bP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[84])))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[70])))
	ac = Fn4471(m, b+92, b+128, bO, bP, bQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99]))) = ac
	if ac == 0 {
		goto a
	}
	t = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[51])))
	bV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[101])))
	bW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[102])))
	ad = Fn4471(m, b+88, b+128, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[103]))) = ad
	if ad == 0 {
		goto a
	}
	f = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b6
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ae
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	af = Fn4471(m, b+84, b+128, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114]))) = af
	if af == 0 {
		goto a
	}
	D = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[51])))
	ce = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[116])))
	cf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[74])))
	ag = Fn4471(m, b+80, b+128, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[117]))) = ag
	if ag == 0 {
		goto a
	}
	o = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51])))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
	co = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	ah = Fn4471(m, b+76, b+128, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122]))) = ah
	if ah == 0 {
		goto a
	}
	E = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[51])))
	cs = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[124])))
	ct = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[125])))
	ai = Fn4471(m, b+72, b+128, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[126]))) = ai
	if ai == 0 {
		goto a
	}
	q = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
	eE = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = base.I64_rotl(eE, int64(32))
	cy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[51])))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[131])))
	cA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[132])))
	aj = Fn4471(m, b+68, b+128, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[133]))) = aj
	if aj == 0 {
		goto a
	}
	F = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[51])))
	cE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[135])))
	cF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[136])))
	ak = Fn4471(m, b+64, b+128, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[137]))) = ak
	if ak == 0 {
		goto a
	}
	u = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[51])))
	cK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[124])))
	cL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[140])))
	al = Fn4471(m, b+60, b+128, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[141]))) = al
	if al == 0 {
		goto a
	}
	v = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cN
	eF = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = base.I64_rotl(eF, int64(32))
	cO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[51])))
	cP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[143])))
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[144])))
	am = Fn4471(m, b+56, b+128, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[145]))) = am
	if am == 0 {
		goto a
	}
	G = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[51])))
	cU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[147])))
	cV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[136])))
	an = Fn4471(m, b+52, b+128, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[148]))) = an
	if an == 0 {
		goto a
	}
	k = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[151])))
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	ao = Fn4471(m, b+48, b+128, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153]))) = ao
	if ao == 0 {
		goto a
	}
	w = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c6
	ap = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	c9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[156])))
	da = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[157])))
	aq = Fn4471(m, b+44, b+128, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[158]))) = aq
	if aq == 0 {
		goto a
	}
	H = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[51])))
	de = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[124])))
	df = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[160])))
	ar = Fn4471(m, b+40, b+128, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[161]))) = ar
	if ar == 0 {
		goto a
	}
	x = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[51])))
	dk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[124])))
	dl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[164])))
	as = Fn4471(m, b+36, b+128, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[165]))) = as
	if as == 0 {
		goto a
	}
	g = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	dy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	dz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	at = Fn4471(m, b+32, b+128, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169]))) = at
	if at == 0 {
		goto a
	}
	y = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[51])))
	dE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[124])))
	dF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[172])))
	au = Fn4471(m, b+28, b+128, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[173]))) = au
	if au == 0 {
		goto a
	}
	r = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[51])))
	dL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[176])))
	dM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[177])))
	av = Fn4471(m, b+24, b+128, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[178]))) = av
	if av == 0 {
		goto a
	}
	j = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
	dW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	dX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187])))
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dY
	aw = Fn4471(m, b+20, b+128, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[189]))) = aw
	if aw == 0 {
		goto a
	}
	e = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d1
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	ec = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	ed = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	ay = Fn4471(m, b+16, b+128, eb, ec, ed, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200]))) = ay
	if ay == 0 {
		goto a
	}
	h = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = el
	em = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = em
	en = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	eq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
	er = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	az = Fn4471(m, b+12, b+128, ep, eq, er, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210]))) = az
	if az == 0 {
		goto a
	}
	z = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = es
	et = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[51])))
	ew = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[208])))
	ex = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[212])))
	aA = Fn4471(m, b+8, b+128, ev, ew, ex, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[213]))) = aA
	if aA == 0 {
		goto a
	}
	A = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[51])))
	eC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[217])))
	eD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[218])))
	aB = Fn4471(m, b+4, b+128, eB, eC, eD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[219]))) = aB
	if aB == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		I = 0
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	K = 0
	if aD == K {
		aG = K
		goto c
	}
	I = K
b:
	m.G0 = b + 192
	return I
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = aG
	goto b
a:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		I = N
		goto b
	}
	L = -1
	aF = aE + L
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		I = L
		goto b
	}
	aG = L
	goto c
}
func Fn4641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, cE, b, aD, aE, g, aF, ae, af, aG, ag, aH, ah, aI, aJ, aK int32
	var cF, cG, aL, aM, ai, aj, cH, ak, al, t, u, cI, cJ, cK, cL, aN int32
	var am, aO, an, aP, ao, aQ, F, cM, cN, cO, ap, n, G, aR, aS, cP int32
	var cQ, c, aT, aU, aV, w, cR, aq, o, cS, aW, ar, aX, as, aY, cT int32
	var p, d, f, aZ, cU, a0, cV, cW, a1, at, cX, cY, cZ, c0, a2, a3 int32
	var x, c1, c2, H, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, q, bi, c3, I, r, i, c4, bj, c5, c6, c7, c8, c9, au int32
	var bk, av, bl, da, bm, aw, bn, db, dc, ax, bo, e, bp, bq, dd, de int32
	var J, br, bs, bt, bu, bv, bw, K, bx, by, bz, bA, L, bB, bC, bD int32
	var N, bE, bF, bG, bH, bI, bJ, y, bK, h, ay, df, bL, bM, az, bN int32
	var z, bO, aA, bP, A, B, bQ, bR, bS, bT, O, bU, bV, bW, bX, bY int32
	var bZ, v, P, Q, dg, dh, R, b0, b1, b2, b3, b4, b5, aB, j, k int32
	var b6, S, b7, b8, b9, ca, cb, cc, l, C, T, cd, ce, U, cf, cg int32
	var ch, ci, cj, di, ck, cl, aC, V, cm, s, W, cn, co, X, cp, cq int32
	var Y, cr, cs, ct, cu, D, Z, dj, dk, dl, aa, cv, cw, ab, cx, cy int32
	var ac, cz, cA, cB, cC, cD, E int32
	var dm, dn int64
	_, _, _ = cO, dh, dl
	ad = 0
	cE = m.G0
	b = cE - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aD = 3
	if aD < l2 {
		goto aa
	}
	aE = aD
ab:
	g = m.Env.PyTuple_FromArray(m, l1+12, aE+-3)
	a = m.M
	if g == 0 {
		E = ad
		goto c
	}
	aF = m.G1
	dm = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dn
	if l3 == 0 {
		goto J
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto K
	}
	if ae == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	default:
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
ae:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
ad:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
ac:
	aJ = 3
	if l2 < aJ {
		goto ai
	}
	aK = aJ
aj:
	cF = m.G1
	cG = Fn4623(m, l3, l1+l2<<2, b+64, b+88, aK, ae, cF+32060)
	a = m.M
	if cG < 0 {
		goto K
	}
	if 2 < l2 {
		goto d
	}
	aL = 3
	aM = l2 & aL
	if aM == aL {
		al = l2
		goto ak
	}
	ai = b + 88 + l2<<2
	aj = 0
al:
	cH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cH == 0 {
		goto am
	}
	ak = aj + 1
	if aM^ak != 3 {
		ai = ai + 4
		aj = ak
		goto al
	}
	al = l2 + ak
ak:
	if uint32(l2) < 3 {
		goto d
	}
	t = al
	u = b + 88 + al<<2
an:
	cI = *(*int32)(unsafe.Add(a, uint32(u)))
	if cI == 0 {
		D = t
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cJ != 0 {
		goto ao
	}
	D = t + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 32060
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 24961
	dj = m.G10
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, Z+94797, b+32)
	a = m.M
K:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aa == 0 {
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cv {
		goto f
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cw
	if cw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ab == 0 {
		goto l
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cx {
		goto l
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cy
	if cy != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ac == 0 {
		goto m
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cz {
		goto m
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cA
	if cA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
m:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= cB {
		goto L
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	cD = m.G1
	Fn4470(m, cD+32035, 77, cD+1187)
	a = m.M
	E = ad
c:
	m.G0 = b + 128
	return E
aa:
	aE = l2
	goto ab
ap:
	D = t + 2
	goto e
aq:
	D = t + 3
	goto e
am:
	D = l2 + aj
	goto e
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+96))
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aR + 1
ar:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	c = m.Env.PyObject_VectorcallMethod(m, cQ, b+64, int32(-2147483647), aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto M
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	if c != 0 {
		goto as
	}
	l = aV
	C = 79
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if T == 0 {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cd {
		goto n
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ce
	if ce != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if U == 0 {
		goto o
	}
	cf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cf {
		goto o
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cg
	if cg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	if l == 0 {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ch {
		goto p
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ci
	if ci != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	cj = m.G1
	Fn4470(m, cj+32035, C, cj+1187)
	a = m.M
	if c != 0 {
		goto at
	}
	s = 0
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cn {
		goto q
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = co
	if co != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if X == 0 {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cp {
		goto r
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cq
	if cq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Y == 0 {
		goto s
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		goto s
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs
	if cs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= ct {
		E = s
		goto c
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cu
	if cu != 0 {
		E = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	E = s
	goto c
J:
	if l2 < 3 {
		goto au
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aO {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aO + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aP {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aP + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aQ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aQ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	goto d
ai:
	aK = l2
	goto aj
ao:
	cK = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cK == 0 {
		goto ap
	}
	cL = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cL == 0 {
		goto aq
	}
	aN = t + 4
	if aN != 3 {
		t = aN
		u = u + 16
		goto an
	}
	goto d
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 32060
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 24961
	cM = m.G10
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, F+94797, b)
	a = m.M
	goto f
N:
	if 1073741823 < aC {
		s = V
		goto h
	}
	cm = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		s = V
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = V
	goto h
a:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if ck <= 1073741823 {
		goto ay
	}
	s = c
	goto h
O:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(w)+92))
	aq = cR
az:
	o = *(*int32)(unsafe.Add(a, uint32(aq)))
	if o == 0 {
		goto aA
	}
	cS = m.G5
	if o != cS {
		goto aB
	}
aA:
	aW = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if aW != 0 {
		aq = aW
		goto az
	}
	ar = 0
	p = ar
	d = ar
	f = ar
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ + 1
aD:
	cU = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cU)+64))
	if a0 == 0 {
		goto aE
	}
	cV = m.G1
	cW = m.Env.Py_EnterRecursiveCall(m, cV+12646)
	a = m.M
	if cW != 0 {
		goto i
	}
	a1 = 0
	at = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, ap, g, a1)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if at == a1 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	x = at
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.Env.PyObject_VectorcallMethod(m, c2, b+64, int32(-2147483646), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto P
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		goto Q
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	if H == 0 {
		goto aH
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		goto R
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a9
	if a9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	if d == 0 {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto t
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if p == 0 {
		goto u
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto u
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if f == 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto a
	}
	goto O
aB:
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aX + 1
aI:
	as = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aY {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aY + 1
aJ:
	cT = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	p = o
	d = as
	f = cT
	goto aC
j:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	bi = *(*int32)(unsafe.Add(a, uint32(w)+88))
	c3 = m.G15
	I = 81
	if bi == q {
		j = q
		k = I
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c3)))
	if r == i {
		goto v
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(c4)+84))
	if bj&67108864 == 0 {
		goto aK
	}
	c5 = Fn4632(m, r, i)
	a = m.M
	ax = c5
S:
	if ax == 0 {
		j = q
		k = I
		goto b
	}
v:
	bo = m.G1
	Fn4470(m, bo+32035, 81, bo+1187)
	a = m.M
	Fn4633(m, w, b+124, b+116, b+120)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bp + 1
aL:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	J = m.Env.PyObject_VectorcallMethod(m, de, b+64, int32(-2147483646), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto T
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if J == 0 {
		goto aN
	}
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bt {
		goto U
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bu
	if bu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
U:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto V
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if K == 0 {
		goto w
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		goto w
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = by
	if by != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto W
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	L = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if L == 0 {
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bB {
		goto x
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bC
	if bC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	bD = *(*int32)(unsafe.Add(a, uint32(w)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = p
	if N == 0 {
		goto y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		goto y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bF
	if bF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	if d == 0 {
		goto z
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		goto z
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if f == 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ == 0 {
		goto O
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto j
aE:
	a2 = 0
	a3 = m.Env.PyObject_Call(m, ap, g, a2)
	a = m.M
	if a3 == a2 {
		goto i
	}
	x = a3
	goto aG
aF:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX != 0 {
		goto i
	}
	cY = m.G1
	cZ = m.G14
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	m.Env.PyErr_SetString(m, c0, cY+45831)
	a = m.M
	goto i
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto j
b:
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	S = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = p
	if S == 0 {
		goto A
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b7 {
		goto A
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b8
	if b8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if d == 0 {
		goto B
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		goto B
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ca
	if ca != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if f == 0 {
		l = j
		C = k
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		l = j
		C = k
		goto g
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		l = j
		C = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = j
	C = k
	goto g
aK:
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+84))
	if -1 < c7 {
		goto k
	}
	if -1 < bj {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if c8&1073741824 == 0 {
		goto k
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if c9&64 == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if au == 0 {
		goto aO
	}
	bk = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if bk < 1 {
		j = q
		k = I
		goto b
	}
	av = au + 16
	bl = bk
aP:
	da = *(*int32)(unsafe.Add(a, uint32(av)))
	if da == i {
		goto v
	}
	bm = bl + -1
	if bm == 0 {
		j = q
		k = I
		goto b
	}
	av = av + 4
	bl = bm
	goto aP
k:
	dc = m.Env.PyErr_GivenExceptionMatches(m, r, i)
	a = m.M
	ax = dc
	goto S
aO:
	aw = r
aQ:
	if aw == 0 {
		goto aR
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aw)+128))
	if bn != i {
		aw = bn
		goto aQ
	}
	goto v
aR:
	db = m.G18
	ax = base.B2i32(i == db)
	goto S
aN:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(y)+92))
	h = *(*int32)(unsafe.Add(a, uint32(bK)))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(bK))) = ay
	if h == ay {
		goto aS
	}
	df = m.G5
	if h != df {
		goto aT
	}
aS:
	if h == 0 {
		goto C
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto C
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	bP = 0
	A = bP
	B = bP
	bQ = ay
aU:
	Fn4633(m, y, b+112, b+108, b+104)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto X
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	bT = *(*int32)(unsafe.Add(a, uint32(y)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bQ
	if O == 0 {
		goto D
	}
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bU {
		goto D
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bV
	if bV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	if B == 0 {
		goto E
	}
	bW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bW {
		goto E
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bX
	if bX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	if A == 0 {
		goto F
	}
	bY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bY {
		goto F
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bZ
	if bZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		goto Y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if dg == v {
		goto Y
	}
	dh = m.Env.PyException_SetTraceback(m, Q, v)
	a = m.M
Y:
	R = *(*int32)(unsafe.Add(a, uint32(y)+88))
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = Q
	if R == 0 {
		goto G
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b0 {
		goto G
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b1
	if b1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	if P == 0 {
		goto H
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b2 {
		goto H
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b3
	if b3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	if v == 0 {
		goto I
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b4 {
		goto I
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b5
	if b5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	j = e
	k = 83
	goto b
aT:
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bN {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bN + 1
aV:
	z = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if z != 0 {
		goto aW
	}
	aA = 0
Z:
	A = aA
	B = az
	bQ = h
	goto aU
aW:
	bO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bO {
		aA = z
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bO + 1
	aA = z
	goto Z
at:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = di
	V = 0
	goto N
ay:
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	aC = cl
	V = c
	goto N
}
func Fn5041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, b, a1, dc, ad, a2, aH, a3, aI, a4, dd, de, aJ, a5, aK, a6 int32
	var ae, df, dg, dh, di, dj, a7, aL, aM, a8, dk, a9, ba, aN, B, C int32
	var dl, dm, dn, do, bb, dp, bc, D, E, dq, bd, dr, ds, d, dt, be int32
	var du, bf, dv, dw, c, dx, bg, dy, bh, dz, dA, e, af, dB, bi, dC int32
	var bj, dD, dE, f, K, bk, dF, aO, dG, L, bl, bm, dH, dI, dJ, bn int32
	var p, dK, bo, dL, bp, dM, dN, u, ag, bq, dO, dP, aP, aQ, br, bs int32
	var bt, bu, N, F, bv, bw, g, bx, by, bz, bA, G, dQ, dR, bB, O int32
	var bC, bD, ah, bE, bF, q, r, bG, dS, aR, dT, P, bH, bI, dU, dV int32
	var dW, bJ, v, dX, bK, dY, bL, dZ, d0, w, bM, bN, bO, d1, d2, aS int32
	var aT, bP, bQ, bR, bS, H, bT, Q, bU, s, bV, bW, bX, bY, d3, d4 int32
	var bZ, R, b0, b1, ai, b2, b3, y, z, b4, d5, aU, d6, S, b5, b6 int32
	var d7, d8, d9, b7, x, ea, b8, eb, b9, ec, ed, t, ca, cb, aV, I int32
	var cc, T, ee, ef, aW, aX, cd, ce, cf, cg, U, J, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, aj, cx, cy, cz int32
	var cA, cB, aY, aZ, a0, cC, ak, V, al, am, an, ao, ap, aq, ar, cD int32
	var cE, as, at, au, av, aw, ax, ay, az, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, h, i, j, k, l, n, o, cP, W, aA, X, Y, aB int32
	var Z, aa, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, A, aC int32
	var c2, c3, aD, c4, c5, ab, aE, eg, eh, ei, aF, c6, c7, aG, c8, c9 int32
	var da, ac int32
	var ej int64
	_, _ = dh, ei
	db = m.G0
	b = db - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	a1 = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dc
	ej = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ej
	if l3 == 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto x
	}
	a2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto y
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 45219
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 24961
	df = m.G10
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, ae+94797, b)
	a = m.M
d:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aG == 0 {
		goto i
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c8 {
		goto i
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c9
	if c9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
i:
	da = m.G1
	Fn4859(m, da+45200, 826, da+1878)
	a = m.M
	ac = 0
e:
	m.G0 = b + 80
	return ac
c:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aF == 0 {
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c6 {
		goto d
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c7
	if c7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE + 45219
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE + 24961
	eg = m.G10
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, aE+94797, b+32)
	a = m.M
	goto c
aa:
	ab = B + 2
	goto b
ab:
	ab = B + 3
	goto b
f:
	dp = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[227])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if bd == 0 {
		goto ac
	}
	dr = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, E, bc)
	a = m.M
	d = dr
ad:
	if d == 0 {
		goto g
	}
	dt = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[228])))
	du = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bf == 0 {
		goto ae
	}
	dv = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, E, be)
	a = m.M
	c = dv
af:
	if c == 0 {
		goto ag
	}
	dx = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[227])))
	dy = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bh == 0 {
		goto ah
	}
	dz = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, D, bg)
	a = m.M
	e = dz
ai:
	if e != 0 {
		goto aj
	}
	af = 0
	h = af
	i = d
	j = af
	k = af
	l = c
	n = 829
	o = af
a:
	cP = m.G1
	Fn4859(m, cP+45200, n, cP+1878)
	a = m.M
	W = h
	aA = i
	X = j
	Y = k
	aB = l
	Z = 0
	aa = o
ak:
	cQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cQ {
		goto z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cR
	if cR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
z:
	cS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cS {
		goto A
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cT
	if cT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
A:
	if X == 0 {
		goto j
	}
	cU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cU {
		goto j
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cV
	if cV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	if W == 0 {
		goto k
	}
	cW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cW {
		goto k
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cX
	if cX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	if Y == 0 {
		goto l
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cY {
		goto l
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cZ
	if cZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
l:
	if aa == 0 {
		A = Z
		goto h
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c0 {
		A = Z
		goto h
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c1
	if c1 != 0 {
		A = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	A = Z
h:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC == 0 {
		goto m
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c2 {
		goto m
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c3
	if c3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD == 0 {
		ac = A
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c4 {
		ac = A
		goto e
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c5
	if c5 != 0 {
		ac = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ac = A
	goto e
B:
	a7 = (2 - l2) & 3
	if a7 == 0 {
		aN = l2
		goto al
	}
	aL = l2
	aM = b + 56 + l2<<2
	a8 = a7
am:
	dk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if dk == 0 {
		ab = aL
		goto b
	}
	a9 = aL + 1
	ba = a8 + -1
	if ba != 0 {
		aL = a9
		aM = aM + 4
		a8 = ba
		goto am
	}
	aN = a9
al:
	if uint32(l2+1) < 3 {
		goto f
	}
	B = aN
	C = b + 56 + aN<<2
an:
	dl = *(*int32)(unsafe.Add(a, uint32(C)))
	if dl == 0 {
		ab = B
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if dm != 0 {
		goto ao
	}
	ab = B + 1
	goto b
X:
	di = m.G1
	dj = Fn4959(m, l3, a2, b+64, b+56, l2, ad, di+45219)
	a = m.M
	if dj < 0 {
		goto c
	}
	goto B
x:
	if l2 != 2 {
		goto Z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a5 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a5 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < a6 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = a6 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	goto f
y:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a4 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a4 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	dd = m.G1
	de = Fn4959(m, l3, a2, b+64, b+56, l2, ad, dd+45219)
	a = m.M
	if de < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto B
Y:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a3 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a3 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	goto y
ao:
	dn = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if dn == 0 {
		goto aa
	}
	do = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if do == 0 {
		goto ab
	}
	bb = B + 4
	if bb != 2 {
		B = bb
		C = C + 16
		goto an
	}
	goto f
ac:
	ds = m.Env.PyObject_GetAttr(m, E, bc)
	a = m.M
	d = ds
	goto ad
C:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	h = cH
	i = cK
	j = cL
	k = cM
	l = cN
	n = cO
	o = cI
	goto a
D:
	cF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cF {
		h = as
		i = au
		j = av
		k = aw
		l = ax
		n = ay
		o = az
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cG
	if cG != 0 {
		h = as
		i = au
		j = av
		k = aw
		l = ax
		n = ay
		o = az
		goto a
	}
	cH = as
	cI = az
	cJ = at
	cK = au
	cL = av
	cM = aw
	cN = ax
	cO = ay
	goto C
n:
	cD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cD {
		goto E
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cE
	if cE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	if al == 0 {
		h = ak
		i = am
		j = an
		k = ao
		l = ap
		n = aq
		o = ar
		goto a
	}
	as = ak
	at = al
	au = am
	av = an
	aw = ao
	ax = ap
	ay = aq
	az = ar
	goto D
o:
	cC = 0
	h = f
	i = d
	j = e
	k = cC
	l = c
	n = 830
	o = cC
	goto a
p:
	h = r
	i = q
	j = e
	k = g
	l = c
	n = aZ
	o = a0
	goto a
q:
	aZ = 834
	a0 = aY
	goto p
F:
	h = r
	i = q
	j = cB
	k = g
	l = cz
	n = cA
	o = s
	goto a
r:
	cz = z
	cA = 838
	cB = y
	goto F
G:
	ak = r
	V = t
	al = cy
	am = q
	an = y
	ao = g
	ap = z
	aq = 838
	ar = s
	goto n
at:
	if ag <= 1073741823 {
		goto au
	}
	cv = 0
	h = f
	i = d
	j = e
	k = cv
	l = c
	n = 830
	o = cv
	goto a
g:
	cu = m.G1
	Fn4859(m, cu+45200, 828, cu+1878)
	a = m.M
	A = 0
	goto h
ae:
	dw = m.Env.PyObject_GetAttr(m, E, be)
	a = m.M
	c = dw
	goto af
ag:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cs {
		goto g
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	if ct != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
ah:
	dA = m.Env.PyObject_GetAttr(m, D, bg)
	a = m.M
	e = dA
	goto ai
aj:
	dB = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[228])))
	dC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bj == 0 {
		goto av
	}
	dD = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, D, bi)
	a = m.M
	f = dD
aw:
	if f != 0 {
		goto ax
	}
	K = 0
	ak = K
	V = e
	al = K
	am = d
	an = K
	ao = K
	ap = c
	aq = 829
	ar = K
	goto n
av:
	dE = m.Env.PyObject_GetAttr(m, D, bi)
	a = m.M
	f = dE
	goto aw
ax:
	bk = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[229])))
	aO = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[230])))
	dG = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aO, dG)
	a = m.M
	if L == 0 {
		goto ay
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bl {
		p = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bl + 1
	p = L
H:
	dK = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[231])))
	dL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bp == 0 {
		goto az
	}
	dM = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, p, bo)
	a = m.M
	u = dM
aA:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if u == 0 {
		goto at
	}
	if 1073741823 < ag {
		goto I
	}
	bq = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	dO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dP = m.G21
	if dO == dP {
		goto aB
	}
	N = u
	F = 0
	bv = b + 68
	bw = -2147483646
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	g = Fn4845(m, N, bv, bw)
	a = m.M
	if F == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bx {
		goto s
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = by
	if by != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	if g == 0 {
		goto o
	}
	G = 0
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[232])))
	bB = Fn5020(m, g, dR)
	a = m.M
	if G <= bB {
		goto aD
	}
	h = f
	i = d
	j = e
	k = g
	l = c
	n = 831
	o = G
	goto a
ay:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aE
	}
	dH = m.G15
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, bm, dI)
	a = m.M
	if dJ == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bn = Fn4855(m, aO)
	a = m.M
	if bn == 0 {
		goto o
	}
	p = bn
	goto H
az:
	dN = m.Env.PyObject_GetAttr(m, p, bo)
	a = m.M
	u = dN
	goto aA
aB:
	aP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < br {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = br + 1
aF:
	bs = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bs + 1
aG:
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	N = aP
	F = aQ
	bv = b + 64
	bw = 3
	goto aC
aD:
	if bB != 0 {
		goto aH
	}
	q = d
	r = f
t:
	bG = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[229])))
	aR = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[230])))
	dT = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aR, dT)
	a = m.M
	if P == 0 {
		goto aI
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		v = P
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bH + 1
	v = P
L:
	dX = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[231])))
	dY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bL == 0 {
		goto aJ
	}
	dZ = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, v, bK)
	a = m.M
	w = dZ
aK:
	if w != 0 {
		goto aL
	}
	bM = 0
	ak = r
	V = v
	al = bM
	am = q
	an = e
	ao = g
	ap = c
	aq = 834
	ar = bM
	goto n
aH:
	O = m.Env.PyNumber_InPlaceFloorDivide(m, d, g)
	a = m.M
	if O == 0 {
		h = f
		i = d
		j = e
		k = g
		l = c
		n = 832
		o = G
		goto a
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
	ah = m.Env.PyNumber_InPlaceFloorDivide(m, f, g)
	a = m.M
	if ah == 0 {
		h = f
		i = O
		j = e
		k = g
		l = c
		n = 833
		o = G
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		q = O
		r = ah
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		q = O
		r = ah
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = O
	r = ah
	goto t
aI:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aM
	}
	dU = m.G15
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bI, dV)
	a = m.M
	if dW == 0 {
		aY = G
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bJ = Fn4855(m, aR)
	a = m.M
	if bJ == 0 {
		aY = G
		goto q
	}
	v = bJ
	goto L
aJ:
	d0 = m.Env.PyObject_GetAttr(m, v, bK)
	a = m.M
	w = d0
	goto aK
aL:
	bN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bN {
		goto N
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bO
	if bO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	d1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d2 = m.G21
	if d1 == d2 {
		goto aN
	}
	H = 0
	bT = -2147483646
	Q = w
	bU = b + 68
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	s = Fn4845(m, Q, bU, bT)
	a = m.M
	if H == 0 {
		goto u
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto u
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	bX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bX {
		goto O
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY
	if bY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	if s != 0 {
		goto aP
	}
	aY = 0
	goto q
aN:
	aS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bP {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bP + 1
aQ:
	bQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bQ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bQ + 1
aR:
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	H = aT
	bT = 3
	Q = aS
	bU = b + 64
	goto aO
aP:
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[232])))
	bZ = Fn5020(m, s, d4)
	a = m.M
	if !(0 <= bZ) {
		aZ = 835
		a0 = s
		goto p
	}
	if bZ != 0 {
		goto aS
	}
	y = e
	z = c
v:
	b4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[229])))
	aU = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[233])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aU, d6)
	a = m.M
	if S == 0 {
		goto aT
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b5 {
		x = S
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b5 + 1
	x = S
Q:
	ea = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[234])))
	eb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if b9 == 0 {
		goto aU
	}
	ec = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, x, b8)
	a = m.M
	t = ec
aV:
	if t != 0 {
		goto aW
	}
	as = r
	at = x
	au = q
	av = y
	aw = g
	ax = z
	ay = 838
	az = s
	goto D
aS:
	R = m.Env.PyNumber_InPlaceFloorDivide(m, e, s)
	a = m.M
	if R == 0 {
		aZ = 836
		a0 = s
		goto p
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto R
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	ai = m.Env.PyNumber_InPlaceFloorDivide(m, c, s)
	a = m.M
	if ai == 0 {
		cz = c
		cA = 837
		cB = R
		goto F
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		y = R
		z = ai
		goto v
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		y = R
		z = ai
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = R
	z = ai
	goto v
aT:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto aX
	}
	d7 = m.G15
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, b6, d8)
	a = m.M
	if d9 == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b7 = Fn4855(m, aU)
	a = m.M
	if b7 == 0 {
		goto r
	}
	x = b7
	goto Q
aU:
	ed = m.Env.PyObject_GetAttr(m, x, b8)
	a = m.M
	t = ed
	goto aV
aW:
	ca = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	aV = 0
	I = Fn4975(m, q, y, aV)
	a = m.M
	if I == aV {
		cy = aV
		goto G
	}
	cc = 0
	T = Fn4975(m, r, z, cc)
	a = m.M
	if T == 0 {
		cy = I
		goto G
	}
	ee = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ef = m.G21
	if ee == ef {
		goto aY
	}
	U = t
	J = cc
	ch = b + 68
	ci = -2147483646
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	cj = Fn4845(m, U, ch, ci)
	a = m.M
	if J == 0 {
		goto w
	}
	ck = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ck {
		goto w
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cl
	if cl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	cm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < co {
		goto U
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cp
	if cp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
U:
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cq {
		goto V
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cr
	if cr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
V:
	if cj == 0 {
		goto r
	}
	W = r
	aA = q
	X = y
	Y = g
	aB = z
	Z = cj
	aa = s
	goto ak
aY:
	aW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cd {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cd + 1
a0:
	ce = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ce {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ce + 1
a1:
	cf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cf {
		goto W
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cg
	if cg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	U = aW
	J = aX
	ch = b + 64
	ci = 3
	goto aZ
au:
	cw = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cw
	aj = 0
	cx = 830
	if cw != 0 {
		h = f
		i = d
		j = e
		k = aj
		l = c
		n = cx
		o = aj
		goto a
	}
	cH = f
	cI = aj
	cJ = p
	cK = d
	cL = e
	cM = aj
	cN = c
	cO = cx
	goto C
}
func Fn5336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, ci, c, cj, af, ag, az, ah, ck, cl, y, X, cm, cn, co, Y int32
	var aA, H, aB, Z, aC, cp, aD, aE, I, cq, aa, cr, cs, ct, aF, aG int32
	var cu, aH, aI, aJ, aK, aL, aM, e, aN, cv, t, aO, aP, aQ, u, k int32
	var ab, cw, cx, cy, cz, cA, J, cB, cC, r, aR, aS, cD, cE, cF, cG int32
	var cH, aT, aU, v, aV, K, aW, cI, aX, ai, aY, cJ, aj, aZ, ak, a0 int32
	var cK, a1, al, a2, q, a3, cL, a4, a5, cM, G, am, a6, a7, n, a8 int32
	var a9, ba, bb, bc, l, bd, L, an, be, cN, ac, cO, cP, ad, bf, ao int32
	var cQ, d, bg, ap, aq, ar, cR, cS, cT, b, cU, bh, cV, cW, w, cX int32
	var as, bi, cY, cZ, bj, c0, c1, c2, c3, bk, c4, c5, bl, bm, bn, at int32
	var N, c6, c7, c8, c9, z, da, db, dc, bo, dd, de, bp, bq, br, bs int32
	var O, df, dg, dh, di, A, dj, dk, dl, bt, dm, dn, bu, bv, bw, bx int32
	var P, do, dp, dq, dr, B, ds, dt, du, by, dv, dw, bz, bA, bB, bC int32
	var Q, dx, dy, dz, dA, C, dB, dC, dD, bD, dE, dF, bE, bF, bG, bH int32
	var R, dG, dH, dI, dJ, D, dK, dL, dM, bI, dN, dO, bJ, bK, bL, bM int32
	var S, dP, dQ, dR, dS, E, dT, dU, dV, bN, dW, dX, bO, bP, bQ, dY int32
	var dZ, d0, bR, d1, d2, d3, d4, bS, bT, bU, d5, bV, au, d6, d7, d8 int32
	var bW, bX, d9, ea, j, T, bY, bZ, b0, b1, b2, b3, U, eb, ec, ed int32
	var b4, av, aw, ax, f, g, h, i, b5, b6, b7, b8, b9, ca, cb, cc int32
	var o, p, cd, x, s, F, ce, cf, ae, cg, ch, V, W int32
	var ee int64
	_, _, _, _ = co, cq, ct, cA
	ay = 0
	ci = m.G0
	c = ci - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ay
	cj = m.G1
	ee = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ee
	if l3 == ay {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto c
	}
	if af == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 4533
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa + 95378
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, aa+94797, c)
	a = m.M
c:
	aM = m.G1
	Fn5134(m, aM+4523, 206, aM+2003)
	a = m.M
	V = 0
	W = c
h:
	m.G0 = W + 80
	return V
e:
	ce = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ce {
		goto q
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cf
	if cf != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if ae == 0 {
		V = x
		W = s
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		V = x
		W = s
		goto h
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		V = x
		W = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	V = x
	W = s
	goto h
b:
	cd = m.G1
	Fn5134(m, cd+4523, o, cd+2003)
	a = m.M
	x = 0
	s = c
	F = p
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN + 1
L:
	cv = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[236])))
	aO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aO < 1 {
		goto M
	}
	aP = t + 16
	aQ = 0
	u = aQ
	k = aQ
N:
	ab = *(*int32)(unsafe.Add(a, uint32(aP+u<<2)))
	cw = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+84))
	if -1 < cx {
		goto O
	}
	if k != 0 {
		goto P
	}
	n = 0
d:
	a8 = u + 1
	if a8 != aO {
		u = a8
		k = n
		goto N
	}
	if n != 0 {
		goto Q
	}
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		l = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a9 + 1
	l = t
s:
	bd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= bd {
		goto R
	}
	ao = 0
S:
	cQ = m.G8
	if ao != 0 {
		goto T
	}
	d = cQ
U:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bg + 1
V:
	ap = 208
	aq = 0
	ar = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[237])))
	cS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[238])))
	cT = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[239])))
	b = Fn5127(m, d, l, cR, cS, cT, aq)
	a = m.M
	if b != 0 {
		goto W
	}
	f = d
	g = aq
	h = 0
	i = ap
a:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto t
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if f == 0 {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto j
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if h == 0 {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		goto k
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ca
	if ca != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if g == 0 {
		o = i
		p = e
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cb {
		o = i
		p = e
		goto b
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cc
	if cc != 0 {
		o = i
		p = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = i
	p = e
	goto b
u:
	cu = *(*int32)(unsafe.Add(a, uint32(Z)+152))
	aH = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, Z, 0)
	a = m.M
	if aH != 0 {
		e = aH
		goto r
	}
	aI = 206
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		o = aI
		p = aJ
		goto b
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	o = aI
	p = aL
	goto b
X:
	if y == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
l:
	aB = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[240])))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[241])))
	if aC < 1 {
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if cp != 12 {
		goto u
	}
	aD = m.G1
	aE = aC + -1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[241]))) = aE
	I = *(*int32)(unsafe.Add(a, uint32(aD+855796+aE<<2)+2580))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(I))) = 0
	cq = m.Env.PyObject_Init(m, I, Z)
	a = m.M
	m.Env.PyObject_GC_Track(m, I)
	a = m.M
	e = I
	goto r
o:
	if l2 != 1 {
		goto K
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Y
	H = Y
	goto l
p:
	ah = 0
	ck = m.G1
	cl = Fn5294(m, l3, l1+l2<<2, c+64, ah, c+60, l2, af, ck+4533, ah)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if cl < ah {
		goto X
	}
	if l2 != 0 {
		H = y
		goto l
	}
	if y != 0 {
		H = y
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X + 4533
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = X + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X + 95378
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, X+94797, c+32)
	a = m.M
	goto c
J:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = az + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ag
	goto p
Q:
	ba = m.Env.PyList_AsTuple(m, n)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto v
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if ba != 0 {
		l = ba
		goto s
	}
	o = 208
	p = e
	goto b
i:
	am = 208
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a6 {
		o = am
		p = e
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a7
	if a7 != 0 {
		o = am
		p = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	o = am
	p = e
	goto b
P:
	cM = m.Env.PyList_Append(m, k, ab)
	a = m.M
	if 0 <= cM {
		n = k
		goto d
	}
	G = k
	goto i
O:
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[242])))
	cA = m.Env.PyObject_GetOptionalAttr(m, ab, cz, c+64)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if J != 0 {
		goto aa
	}
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB != 0 {
		goto f
	}
	if k != 0 {
		goto ab
	}
	n = 0
	goto d
ac:
	if k != 0 {
		q = k
		goto g
	}
	v = m.Env.PyList_New(m, u)
	a = m.M
	if v != 0 {
		goto ad
	}
	o = 208
	p = e
	goto b
f:
	if k != 0 {
		G = k
		goto i
	}
	o = 208
	p = e
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	r = Fn5122(m, J, c+68, -2147483647)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	if r == 0 {
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+87)))
	if cE&4 != 0 {
		goto ac
	}
	cF = m.G1
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	m.Env.PyErr_SetString(m, cH, cF+57708)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto f
ab:
	cC = m.Env.PyList_Append(m, k, ab)
	a = m.M
	if 0 <= cC {
		n = k
		goto d
	}
	G = k
	goto i
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cL = m.Env.PyList_SetSlice(m, q, a3, a3, r)
	a = m.M
	if cL < 0 {
		G = q
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		n = q
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		n = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	n = q
	goto d
ad:
	if u == 0 {
		q = v
		goto g
	}
	if u == 1 {
		a0 = 0
		goto ae
	}
	aV = 0
	K = aV
	aW = aV
af:
	cI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aX = t + K
	ai = *(*int32)(unsafe.Add(a, uint32(aX+16)))
	*(*int32)(unsafe.Add(a, uint32(cI+K))) = ai
	aY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aY {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aY + 1
ag:
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(aX+20)))
	*(*int32)(unsafe.Add(a, uint32(cJ+K+4))) = aj
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aZ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aZ + 1
ah:
	ak = aW + 2
	if u&-2 != ak {
		K = K + 8
		aW = ak
		goto af
	}
	if u&1 == 0 {
		q = v
		goto g
	}
	a0 = ak
ae:
	cK = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a1 = a0 << 2
	al = *(*int32)(unsafe.Add(a, uint32(aP+a1)))
	*(*int32)(unsafe.Add(a, uint32(cK+a1))) = al
	a2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a2 {
		q = v
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a2 + 1
	q = v
	goto g
m:
	f = av
	g = 0
	h = aw
	i = ax
	goto a
ai:
	eb = m.G1
	ec = m.G10
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	m.Env.PyErr_SetString(m, ed, eb+21428)
	a = m.M
	b4 = 0
	av = b4
	aw = b4
	ax = 208
	goto m
R:
	L = 0
	an = l + 16
	be = bd
aj:
	cN = *(*int32)(unsafe.Add(a, uint32(an)))
	ac = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if L != 0 {
		goto ak
	}
	ad = ac
x:
	bf = be + -1
	if bf != 0 {
		L = ad
		an = an + 4
		be = bf
		goto aj
	}
	ao = ad
	goto S
ak:
	cO = m.Env.PyType_IsSubtype(m, L, ac)
	a = m.M
	if cO != 0 {
		ad = L
		goto x
	}
	cP = m.Env.PyType_IsSubtype(m, ac, L)
	a = m.M
	if cP == 0 {
		goto ai
	}
	ad = ac
	goto x
T:
	d = ao
	goto U
W:
	cU = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[236])))
	if l == bh {
		goto al
	}
	cV = m.G1
	cW = m.Env.PyDict_SetItemString(m, b, cV+76538, bh)
	a = m.M
	if cW < 0 {
		av = d
		aw = b
		ax = ap
		goto m
	}
al:
	w = m.Env.PyList_New(m, int32(1))
	a = m.M
	if w == 0 {
		f = d
		g = aq
		h = b
		i = 209
		goto a
	}
	cX = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[243])))
	bi = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bi {
		bj = as
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bi + 1
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[243])))
	bj = cZ
am:
	c0 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(c0))) = bj
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c2 = m.G9
	c3 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[244])))
	if c1 != c2 {
		goto an
	}
	c4 = m.Env.PyDict_SetItem(m, b, bk, w)
	a = m.M
	bl = c4
ao:
	if 0 <= bl {
		goto ap
	}
	f = d
	g = w
	h = b
	i = 209
	goto a
an:
	c5 = m.Env.PyObject_SetItem(m, b, bk, w)
	a = m.M
	bl = c5
	goto ao
ap:
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto y
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	at = 0
	N = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[245])))
	c7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[239])))
	c8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[246])))
	c9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[247])))
	z = Fn5118(m, N+716136, at, c6, at, c7, c8, c9)
	a = m.M
	if z == 0 {
		f = d
		g = at
		h = b
		i = 210
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+4))
	db = m.G9
	dc = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[248])))
	if da != db {
		goto aq
	}
	dd = m.Env.PyDict_SetItem(m, b, bo, z)
	a = m.M
	bp = dd
ar:
	if 0 <= bp {
		goto as
	}
	f = d
	g = z
	h = b
	i = 210
	goto a
aq:
	de = m.Env.PyObject_SetItem(m, b, bo, z)
	a = m.M
	bp = de
	goto ar
as:
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	bs = 0
	O = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[249])))
	dg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[239])))
	dh = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[246])))
	di = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[250])))
	A = Fn5118(m, O+716152, bs, df, e, dg, dh, di)
	a = m.M
	if A == 0 {
		f = d
		g = bs
		h = b
		i = 212
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dk = m.G9
	dl = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[251])))
	if dj != dk {
		goto at
	}
	dm = m.Env.PyDict_SetItem(m, b, bt, A)
	a = m.M
	bu = dm
au:
	if 0 <= bu {
		goto av
	}
	f = d
	g = A
	h = b
	i = 212
	goto a
at:
	dn = m.Env.PyObject_SetItem(m, b, bt, A)
	a = m.M
	bu = dn
	goto au
av:
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bv {
		goto A
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bw
	if bw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	bx = 0
	P = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[252])))
	dp = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[239])))
	dq = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[246])))
	dr = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[253])))
	B = Fn5118(m, P+716168, bx, do, e, dp, dq, dr)
	a = m.M
	if B == 0 {
		f = d
		g = bx
		h = b
		i = 214
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dt = m.G9
	du = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[254])))
	if ds != dt {
		goto aw
	}
	dv = m.Env.PyDict_SetItem(m, b, by, B)
	a = m.M
	bz = dv
ax:
	if 0 <= bz {
		goto ay
	}
	f = d
	g = B
	h = b
	i = 214
	goto a
aw:
	dw = m.Env.PyObject_SetItem(m, b, by, B)
	a = m.M
	bz = dw
	goto ax
ay:
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		goto B
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	bC = 0
	Q = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[255])))
	dy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[239])))
	dz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[246])))
	dA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[256])))
	C = Fn5118(m, Q+716184, bC, dx, e, dy, dz, dA)
	a = m.M
	if C == 0 {
		f = d
		g = bC
		h = b
		i = 216
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dC = m.G9
	dD = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[257])))
	if dB != dC {
		goto az
	}
	dE = m.Env.PyDict_SetItem(m, b, bD, C)
	a = m.M
	bE = dE
aA:
	if 0 <= bE {
		goto aB
	}
	f = d
	g = C
	h = b
	i = 216
	goto a
az:
	dF = m.Env.PyObject_SetItem(m, b, bD, C)
	a = m.M
	bE = dF
	goto aA
aB:
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bF {
		goto C
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bG
	if bG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	bH = 0
	R = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[258])))
	dH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[239])))
	dI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[246])))
	dJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[259])))
	D = Fn5118(m, R+716200, bH, dG, e, dH, dI, dJ)
	a = m.M
	if D == 0 {
		f = d
		g = bH
		h = b
		i = 218
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dL = m.G9
	dM = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[260])))
	if dK != dL {
		goto aC
	}
	dN = m.Env.PyDict_SetItem(m, b, bI, D)
	a = m.M
	bJ = dN
aD:
	if 0 <= bJ {
		goto aE
	}
	f = d
	g = D
	h = b
	i = 218
	goto a
aC:
	dO = m.Env.PyObject_SetItem(m, b, bI, D)
	a = m.M
	bJ = dO
	goto aD
aE:
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto D
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	bM = 0
	S = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[261])))
	dQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[239])))
	dR = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[246])))
	dS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[262])))
	E = Fn5118(m, S+716216, bM, dP, e, dQ, dR, dS)
	a = m.M
	if E == 0 {
		f = d
		g = bM
		h = b
		i = 220
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dU = m.G9
	dV = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[263])))
	if dT != dU {
		goto aF
	}
	dW = m.Env.PyDict_SetItem(m, b, bN, E)
	a = m.M
	bO = dW
aG:
	if 0 <= bO {
		goto aH
	}
	f = d
	g = E
	h = b
	i = 220
	goto a
aF:
	dX = m.Env.PyObject_SetItem(m, b, bN, E)
	a = m.M
	bO = dX
	goto aG
aH:
	bP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bP {
		goto E
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bQ
	if bQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dZ = m.G9
	d0 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[264])))
	if dY != dZ {
		goto aI
	}
	d1 = m.G5
	d2 = m.Env.PyDict_SetItem(m, b, bR, d1)
	a = m.M
	bS = d2
aJ:
	bT = 0
	if bT <= bS {
		goto aK
	}
	f = d
	g = bT
	h = b
	i = 222
	goto a
aI:
	d3 = m.G5
	d4 = m.Env.PyObject_SetItem(m, b, bR, d3)
	a = m.M
	bS = d4
	goto aJ
aK:
	bU = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d5
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	bV = c + 64 | 4
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[265])))
	if au != d6 {
		goto aL
	}
	bW = 24
aM:
	bX = *(*int32)(unsafe.Add(a, uint32(d+bW)))
	if bX == 0 {
		goto F
	}
	d9 = m.T0[bX].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, bV, -2147483645, 0)
	a = m.M
	j = d9
aN:
	if j == 0 {
		av = d
		aw = b
		ax = ap
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
	if T == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bY {
		goto G
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	if bZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
G:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto H
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		goto I
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= U {
		x = j
		s = c
		F = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	if U == 1073741823 {
		x = j
		s = c
		F = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		x = j
		s = c
		F = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = j
	s = c
	F = e
	goto e
F:
	ea = m.Env.PyObject_VectorcallDict(m, d, bV, int32(-2147483645), int32(0))
	a = m.M
	j = ea
	goto aN
aL:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+85)))
	if d7&8 == 0 {
		goto F
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(au)+28))
	bW = d8
	goto aM
}
func Fn5382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cK, b, aO, cL, ap, aq, aP, ar, aQ, as, cM, cN, u, cO, aa, aR int32
	var ab, aS, cP, aT, cQ, ac, aU, at, B, aV, cR, ad, aW, au, cS, aX int32
	var cT, C, cU, aY, aZ, cV, cW, cX, a0, a1, ae, a2, a3, a4, af, a5 int32
	var D, E, a6, ag, a7, cY, a8, a9, F, cZ, c0, ba, bb, bc, bd, be int32
	var c, bf, bg, v, G, c1, c2, c3, av, ah, d, c4, e, c5, bh, c6 int32
	var aw, c7, bi, j, c8, c9, da, db, dc, ai, bj, bk, dd, H, ax, bl int32
	var ay, bm, bn, bo, bp, I, bq, az, aA, aB, de, df, aC, br, dg, dh int32
	var J, K, di, dj, dk, dl, dm, dn, do, w, L, dp, dq, bs, bt, dr int32
	var bu, ds, bv, k, bw, dt, aD, bx, aE, by, bz, bA, du, aF, dv, N int32
	var bB, bC, dw, dx, dy, bD, g, bE, dz, aG, dA, O, bF, bG, dB, dC int32
	var dD, bH, x, dE, dF, aH, aI, bI, bJ, bK, bL, bM, P, y, bN, dG int32
	var dH, f, bO, bP, bQ, bR, bS, bT, bU, Q, bV, dI, dJ, dK, dL, s int32
	var dM, bW, dN, bX, dO, dP, bY, aj, bZ, b0, dQ, aJ, dR, R, b1, b2 int32
	var dS, dT, dU, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, l, dV, dW int32
	var aK, aL, cd, ce, cf, cg, ch, S, z, ci, cj, ck, cl, cm, cn, n int32
	var o, co, T, U, cp, cq, cr, cs, ak, dX, ct, dY, dZ, al, d0, d1 int32
	var V, aM, cu, cv, W, cw, am, cx, d2, d3, t, cy, d4, d5, cz, aN int32
	var cA, cB, X, d6, d7, d8, d9, p, Y, q, r, cC, i, h, cD, cE int32
	var an, cF, cG, ao, cH, cI, Z int32
	var ea, cJ int64
	var A float64
	_, _, _ = cU, cX, cZ
	cK = m.G0
	b = cK - 64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	aO = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cL
	ea = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ea
	if l3 == 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap <= -1 {
		goto e
	}
	if ap == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 58822
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 24961
	cU = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto Y
	}
	aY = C + 7248
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 0 {
		goto aa
	}
	aZ = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	cV = m.G10
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, C+94797, b)
	a = m.M
e:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ae == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
m:
	a4 = m.G1
	Fn5134(m, a4+58812, 555, a4+2003)
	a = m.M
	Z = 0
f:
	m.G0 = b + 64
	return Z
n:
	a6 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[268])))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[269])))
	if a7 < 1 {
		goto w
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if cY != 16 {
		goto w
	}
	a8 = m.G1
	a9 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[269]))) = a9
	F = *(*int32)(unsafe.Add(a, uint32(a8+855796+a9<<2)+2688))
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cJ
	*(*int64)(unsafe.Add(a, uint32(F))) = cJ
	cZ = m.Env.PyObject_Init(m, F, ag)
	a = m.M
	m.Env.PyObject_GC_Track(m, F)
	a = m.M
	c = F
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bf + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bg + 1
ae:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if G < 1073741824 {
		goto af
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+84))
	ah = c2
o:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah&16777216 == 0 {
		goto ag
	}
	c4 = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[270])))
	c5 = m.G5
	if e == c5 {
		goto x
	}
	if d == e {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = m.G33
	if bh != c6 {
		goto ah
	}
	A = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aw) {
		goto ai
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_lt(A, base.F64_convert_i32_s(c7*(1-aw&3))) == 0 {
		goto a
	}
	t = e
g:
	cy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cy {
		cz = t
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cy + 1
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[270])))
	cz = d5
aj:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cA {
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = cB
	if cB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a:
	X = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[271])))
	d7 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[239])))
	d8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[246])))
	d9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[272])))
	p = Fn5118(m, X+716400, 0, d6, c, d7, d8, d9)
	a = m.M
	if p != 0 {
		goto ak
	}
	q = c
	r = 597
b:
	cC = m.G1
	Fn5134(m, cC+58812, r, cC+2003)
	a = m.M
	i = q
	h = 0
c:
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto y
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if an == 0 {
		goto p
	}
	cF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cF {
		goto p
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cG
	if cG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ao == 0 {
		Z = h
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cH {
		Z = h
		goto f
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cI
	if cI != 0 {
		Z = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	Z = h
	goto f
h:
	a5 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5
	D = af
	E = a5
	goto n
al:
	if u == 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto e
t:
	switch l2 {
	case 0:
		goto am
	case 1:
		at = 0
		goto z
	case 2:
		goto an
	default:
		goto X
	}
u:
	as = 0
	cM = m.G1
	cN = Fn5294(m, l3, l1+l2<<2, b+32, as, b+24, l2, ap, cM+58822, as)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cN < as {
		goto al
	}
	if u != 0 {
		ab = u
		goto ao
	}
	cO = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[273])))
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aR + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = aa
ao:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aS != 0 {
		D = ab
		E = aS
		goto n
	}
	cP = m.G11
	aT = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aT {
		af = ab
		goto h
	}
	cQ = m.G11
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aT + 1
	af = ab
	goto h
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	goto u
W:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aP {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aP + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq
	goto v
A:
	cS = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < aX {
		af = au
		goto h
	}
	cT = m.G11
	*(*int32)(unsafe.Add(a, uint32(cT))) = aX + 1
	af = au
	goto h
am:
	cR = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[273])))
	aW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aW + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	au = ad
	goto A
z:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aV + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if at != 0 {
		D = B
		E = at
		goto n
	}
	au = B
	goto A
an:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aU + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	at = ac
	goto z
Y:
	aY = C + 7675
	goto Z
aa:
	aZ = 0
	goto ab
w:
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)+152))
	ba = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, ag, 0)
	a = m.M
	if ba != 0 {
		c = ba
		goto ac
	}
	bb = 555
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		q = bc
		r = bb
		goto b
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	q = be
	r = bb
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	av = *(*int32)(unsafe.Add(a, uint32(c3)+84))
	if G == 1073741823 {
		ah = av
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G
	if G != 0 {
		ah = av
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ah = av
	goto o
B:
	if cx == 0 {
		goto a
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[270])))
	t = d3
	goto g
i:
	cx = int32(uint32(am) >> 31)
	goto B
q:
	if W == 0 {
		goto a
	}
	if H&2 != 0 {
		goto av
	}
	cw = W
aw:
	am = cw
	goto i
j:
	dX = m.G5
	if ak == dX {
		goto a
	}
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ct
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dZ
	al = 594
	d0 = m.G10
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	V = Fn5122(m, d1, b+36, -2147483647)
	a = m.M
	if V == ct {
		q = c
		r = al
		goto b
	}
	aM = 0
	Fn5167(m, V, aM, aM, aM)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cu {
		q = c
		r = al
		goto b
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cv
	if cv != 0 {
		q = c
		r = al
		goto b
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	q = c
	r = al
	goto b
C:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if L < 1073741824 {
		goto ax
	}
	dp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dq = m.G43
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dp != dq {
		ak = bs
		goto j
	}
	k = bs
D:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bw + 1
ay:
	dt = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[273])))
	bx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bx {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bx + 1
az:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD
	by = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < by {
		goto E
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bz
	if bz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
E:
	bA = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[246])))
	aF = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[275])))
	dv = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, du, aF, dv)
	a = m.M
	if N == 0 {
		goto aA
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		g = N
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bB + 1
	g = N
F:
	bE = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[246])))
	aG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[276])))
	dA = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dz, aG, dA)
	a = m.M
	if O == 0 {
		goto aB
	}
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		x = O
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bF + 1
	x = O
G:
	dE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dF = m.G21
	if dE == dF {
		goto aC
	}
	bM = b + 32 | 4
	P = g
	y = 0
	bN = -2147483644
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	dG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dG
	f = Fn5122(m, P, bM, bN)
	a = m.M
	if y == 0 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto H
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		goto I
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
I:
	if f == 0 {
		goto k
	}
	bU = 590
	Q = m.G1
	bV = 0
	dI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[277])))
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[239])))
	dK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[246])))
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[278])))
	s = Fn5118(m, Q+716384, bV, dI, c, dJ, dK, dL)
	a = m.M
	if s == bV {
		n = f
		o = bU
		goto d
	}
	dM = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[279])))
	dN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(dN)+76))
	if bX == 0 {
		goto aE
	}
	dO = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, f, bW, s)
	a = m.M
	bY = dO
aF:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if bY < 0 {
		goto aG
	}
	if 1073741823 < aj {
		goto J
	}
	bZ = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bZ
	if bZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	b0 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[246])))
	aJ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[280])))
	dR = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aJ, dR)
	a = m.M
	if R == 0 {
		goto aH
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b1 {
		l = R
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b1 + 1
	l = R
K:
	dV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dW = m.G21
	if dV == dW {
		goto aI
	}
	ch = b + 36
	S = l
	z = 0
	ci = -2147483646
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	cj = Fn5122(m, S, ch, ci)
	a = m.M
	if z == 0 {
		goto s
	}
	ck = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ck {
		goto s
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cl
	if cl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cm {
		goto L
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cn
	if cn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
L:
	if cj != 0 {
		T = f
		U = cj
		goto aK
	}
	n = f
	o = 591
d:
	co = m.G1
	Fn5134(m, co+58812, o, co+2003)
	a = m.M
	T = n
	U = 0
aK:
	cp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cp {
		goto M
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cq
	if cq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	if T == 0 {
		i = c
		h = U
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cr {
		i = c
		h = U
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cs
	if cs != 0 {
		i = c
		h = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	i = c
	h = U
	goto c
aL:
	dn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	do = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = dn - do
	goto q
ag:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K < 1073741824 {
		goto aM
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+64))
	if dj == 0 {
		goto N
	}
	goto C
l:
	if 0 <= J {
		cx = J
		goto B
	}
	q = c
	r = 583
	goto b
x:
	dg = m.Env.PyObject_RichCompare(m, d, e, int32(0))
	a = m.M
	dh = Fn5358(m, dg)
	a = m.M
	J = dh
	goto l
ah:
	dd = m.G34
	if bh != dd {
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H != ax {
		goto aN
	}
	I = int32(uint32(H) >> 3)
aO:
	if I == 0 {
		goto a
	}
	if I == 1 {
		goto aL
	}
	bq = I<<2 + 8
	az = e + bq
	aA = d + bq
	aB = I
aP:
	de = *(*int32)(unsafe.Add(a, uint32(aA)))
	df = *(*int32)(unsafe.Add(a, uint32(az)))
	aC = de - df
	if uint32(aB) < 2 {
		W = aC
		goto q
	}
	br = -4
	if aC == 0 {
		az = az + br
		aA = aA + br
		aB = aB + -1
		goto aP
	}
	W = aC
	goto q
ai:
	if uint64(base.I64_reinterpret_f64(A)<<1) < 18437736874454810624 {
		goto aQ
	}
	if base.F64_lt(A, float64(0)) != 0 {
		t = e
		goto g
	}
	goto a
aQ:
	bi = aw & 3
	if base.F64_ge(A, float64(0)) == 0 {
		goto aR
	}
	if 1 < uint32(bi) {
		goto a
	}
	if base.F64_lt(A, float64(1.073741824e+09)) != 0 {
		t = e
		goto g
	}
aS:
	j = m.Env.PyObject_RichCompare(m, d, e, int32(0))
	a = m.M
	if j != 0 {
		goto aT
	}
	q = c
	r = 583
	goto b
aR:
	if bi == 0 {
		t = e
		goto g
	}
	if base.F64_gt(A, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aS
aT:
	c8 = m.G12
	if j == c8 {
		goto O
	}
	c9 = m.G11
	if j == c9 {
		goto O
	}
	da = m.G5
	if j != da {
		goto aU
	}
O:
	db = m.G12
	ai = base.B2i32(j == db)
aV:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		J = ai
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		J = ai
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	J = ai
	goto l
aU:
	dc = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	ai = dc
	goto aV
aN:
	bl = 3
	ay = H & bl
	bm = ax & bl
	if !(uint32(ay) <= uint32(bm)) {
		am = -1
		goto i
	}
	if !(uint32(bm) <= uint32(ay)) {
		am = 1
		goto i
	}
	bn = 3
	bo = int32(uint32(H) >> (uint(bn) % 32))
	bp = (bo - int32(uint32(ax)>>(uint(bn)%32))) * (1 - ay)
	if bp != 0 {
		am = bp
		goto i
	}
	I = bo
	goto aO
N:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = dm
	goto j
aM:
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+64))
	if K == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	if dl != 0 {
		goto C
	}
	goto N
ax:
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
	bt = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if L == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	if L != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	dr = m.G43
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bt != dr {
		ak = bu
		goto j
	}
	k = bu
	goto D
Q:
	ds = m.G43
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bt != ds {
		ak = bv
		goto j
	}
	k = bv
	goto D
k:
	n = 0
	o = 589
	goto d
aA:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto aW
	}
	dw = m.G15
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bC, dx)
	a = m.M
	if dy == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bD = Fn5132(m, aF)
	a = m.M
	if bD == 0 {
		goto k
	}
	g = bD
	goto F
R:
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	n = ca
	o = cc
	goto d
S:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto k
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	b8 = 0
	b9 = 589
	if b7 != 0 {
		n = b8
		o = b9
		goto d
	}
	ca = b8
	cb = g
	cc = b9
	goto R
aB:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto aX
	}
	dB = m.G15
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bG, dC)
	a = m.M
	if dD == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bH = Fn5132(m, aG)
	a = m.M
	if bH == 0 {
		goto S
	}
	x = bH
	goto G
aC:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bI {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bI + 1
aY:
	bJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bJ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bJ + 1
aZ:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto T
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	bM = b + 32
	P = aH
	y = aI
	bN = 5
	goto aD
aE:
	dP = m.Env.PyObject_SetAttr(m, f, bW, s)
	a = m.M
	bY = dP
	goto aF
aG:
	if 1073741823 < aj {
		n = f
		o = bU
		goto d
	}
	b4 = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b4
	b5 = 590
	if b4 == 0 {
		ca = f
		cb = s
		cc = b5
		goto R
	}
	n = f
	o = b5
	goto d
aH:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto U
	}
	dS = m.G15
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, b2, dT)
	a = m.M
	if dU != 0 {
		goto a0
	}
	n = f
	o = 591
	goto d
U:
	b3 = Fn5132(m, aJ)
	a = m.M
	if b3 != 0 {
		l = b3
		goto K
	}
	n = f
	o = 591
	goto d
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aI:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cd {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cd + 1
a1:
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ce {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ce + 1
a2:
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	ch = b + 32
	S = aK
	z = aL
	ci = 3
	goto aJ
av:
	cw = 0 - W
	goto aw
ak:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= Y {
		i = c
		h = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
	if Y == 1073741823 {
		i = c
		h = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		i = c
		h = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = c
	h = p
	goto c
}
func Fn5787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, dd, b, de, au, av, a1, aw, df, dg, v, aa, dh, di, dj, ab int32
	var a2, w, ac, dk, dl, dm, dn, do, dp, dq, dr, ad, ds, dt, du, a3 int32
	var a4, a5, dv, ax, dw, J, a6, a7, dx, dy, dz, a8, ay, K, a9, ba int32
	var bb, bc, bd, be, dA, az, dB, L, bf, bg, dC, dD, dE, bh, l, dF int32
	var dG, ae, aA, bi, bj, bk, bl, bm, N, bn, bo, dH, af, bp, bq, br int32
	var bs, bt, bu, bv, D, dI, aB, x, dJ, bw, aC, bx, aD, by, dK, ag int32
	var e, f, bz, dL, aE, dM, O, bA, bB, dN, dO, dP, aF, n, bC, dQ int32
	var dR, q, dS, dT, dU, bD, dV, dW, c, bE, bF, bG, bH, bI, bJ, dX int32
	var dY, E, P, bK, bL, aG, aH, bM, bN, r, o, ah, ai, dZ, d0, s int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, aI, bX, bY, bZ, b0, aj, b1 int32
	var b2, b3, b4, b5, b6, Q, R, S, T, b7, b8, b9, g, t, F, ca int32
	var ak, cb, cc, cd, ce, cf, al, cg, ch, aJ, ci, d1, d, d2, y, d3 int32
	var i, d4, d5, d6, U, aK, aL, cj, ck, aM, aN, cl, aO, d7, aP, cm int32
	var d8, cn, aQ, co, aR, aS, cp, cq, aT, cr, d9, h, am, ea, eb, cs int32
	var an, ec, aU, ed, V, ct, cu, ee, ef, eg, cv, p, eh, ei, aV, aW int32
	var cw, cx, cy, cz, cA, W, G, cB, X, cC, cD, cE, cF, aX, cG, cH int32
	var aY, cI, cJ, aZ, cK, cL, cM, ao, cN, cO, cP, cQ, cR, cS, cT, Y int32
	var cU, ap, cV, cW, cX, cY, cZ, c0, c1, j, k, aq, c2, c3, z, A int32
	var ar, c4, c5, as, c6, c7, c8, H, I, B, C, c9, da, u, at, db int32
	var dc, Z int32
	var ej int64
	_, _ = dj, du
	a0 = 0
	dd = m.G0
	b = dd - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	de = m.G1
	ej = *(*int64)(unsafe.Add(a, uint32(de)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ej
	if l3 == a0 {
		goto C
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto d
	}
	if au == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 32197
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 95378
	ds = m.G10
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, ad+94797, b)
	a = m.M
d:
	c1 = m.G1
	Fn5726(m, c1+32189, 132, c1+3406)
	a = m.M
	Z = 0
h:
	m.G0 = b + 80
	return Z
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if at == 0 {
		Z = u
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < db {
		Z = u
		goto h
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dc
	if dc != 0 {
		Z = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	Z = u
	goto h
f:
	c9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c9 {
		u = B
		goto e
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = da
	if da != 0 {
		u = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = B
	goto e
g:
	if I == 0 {
		u = H
		goto e
	}
	B = H
	C = I
	goto f
b:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ar == 0 {
		goto j
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c4 {
		goto j
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c5
	if c5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as == 0 {
		goto k
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c6 {
		goto k
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c7
	if c7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
k:
	c8 = m.G1
	Fn5726(m, c8+32189, A, c8+3406)
	a = m.M
	H = 0
	I = z
	goto g
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		z = j
		A = k
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c2 {
		z = j
		A = k
		goto b
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c3
	if c3 != 0 {
		z = j
		A = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	z = j
	A = k
	goto b
E:
	a5 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[282])))
	ax = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[283])))
	dw = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dv, ax, dw)
	a = m.M
	if J == 0 {
		goto ad
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a6 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a6 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	K = J
af:
	a9 = 0
	ba = m.Env.PySequence_Contains(m, K, w)
	a = m.M
	if a9 <= ba {
		goto ag
	}
	j = a9
	k = 135
	goto c
ah:
	if v == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
l:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[284])))
	if dl == ac {
		goto E
	}
	dm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+87)))
	if dn&16 != 0 {
		goto E
	}
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[285])))
	dq = m.G51
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	Fn5779(m, dr, dp)
	a = m.M
	j = 0
	k = 134
	goto c
C:
	if l2 != 1 {
		goto ac
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a2 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	w = ab
	goto l
D:
	aw = 0
	df = m.G1
	dg = Fn5778(m, l3, l1+l2<<2, b+56, aw, b+52, l2, au, df+32197, aw)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dg < aw {
		goto ah
	}
	if l2 != 0 {
		w = v
		goto l
	}
	if v != 0 {
		w = v
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 32197
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 95378
	dh = m.G10
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, aa+94797, b+32)
	a = m.M
	goto d
ab:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a1 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a1 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	goto D
ad:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto F
	}
	dx = m.G15
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, a7, dy)
	a = m.M
	if dz != 0 {
		goto ak
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8
	z = a8
	A = 135
	goto b
F:
	ay = Fn5735(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	if ay != 0 {
		K = ay
		goto af
	}
	z = 0
	A = 135
	goto b
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if ba != 1 {
		goto al
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	be = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[282])))
	az = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[286])))
	dB = *(*int32)(unsafe.Add(a, uint32(az)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dA, az, dB)
	a = m.M
	if L == bd {
		goto am
	}
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		l = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bf + 1
	l = L
H:
	dF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dG = m.G21
	if dF == dG {
		goto an
	}
	bm = b + 60
	N = l
	bn = 0
	bo = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bn
	dH = Fn5724(m, N, bm, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dH
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bu != 0 {
		u = bu
		goto e
	}
	z = br
	A = 137
	goto b
J:
	j = 0
	k = 137
	goto c
al:
	bv = b + 60
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aB = dI
ap:
	x = *(*int32)(unsafe.Add(a, uint32(aB)))
	if x == 0 {
		goto aq
	}
	dJ = m.G5
	if x != dJ {
		goto ar
	}
aq:
	bw = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if bw != 0 {
		aB = bw
		goto ap
	}
	aC = 0
	ag = aC
	e = aC
	f = aC
as:
	bz = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[282])))
	aE = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[287])))
	dM = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aE, dM)
	a = m.M
	if O == 0 {
		goto at
	}
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bA {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bA + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	n = O
av:
	bC = 141
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[288])))
	q = m.Env.PyNumber_Add(m, dR, w)
	a = m.M
	if q != 0 {
		goto aw
	}
	Q = n
	R = 0
	S = 0
	T = bC
K:
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b7 {
		g = R
		t = S
		F = T
		goto i
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b8
	if b8 != 0 {
		g = R
		t = S
		F = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	g = R
	t = S
	F = T
i:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ca
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == ca {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cb {
		goto n
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cc
	if cc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cd
	if t == cd {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if al == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
p:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	ci = *(*int32)(unsafe.Add(a, uint32(D)+88))
	if ci == aJ {
		d = aJ
		goto ax
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	d = d1
ax:
	d2 = m.G4
	y = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = m.G24
	if d == y {
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(d3)))
	if d == i {
		goto q
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+84))
	if -1 < d5 {
		goto L
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if d6&64 == 0 {
		goto L
	}
	if y == 0 {
		goto ay
	}
	U = 1
	if d == y {
		h = U
		goto a
	}
	if d == i {
		h = U
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aK != 0 {
		goto az
	}
	aL = d
aA:
	if aL == 0 {
		goto aB
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aL)+128))
	if cj != y {
		aL = cj
		goto aA
	}
	h = U
a:
	am = h
r:
	cs = am
aC:
	if cs == 0 {
		Y = F
		goto M
	}
q:
	an = m.G1
	Fn5726(m, an+32189, F, an+3406)
	a = m.M
	Fn5727(m, D, b+72, b+76, b+68)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[282])))
	aU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[286])))
	ed = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aU, ed)
	a = m.M
	if V == 0 {
		goto aD
	}
	ct = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ct {
		p = V
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ct + 1
	p = V
N:
	eh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ei = m.G21
	if eh == ei {
		goto aE
	}
	cA = -2147483647
	W = p
	G = 0
	cB = bv
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	X = Fn5724(m, W, cB, cA)
	a = m.M
	if G == 0 {
		goto s
	}
	cC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cC {
		goto s
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cD
	if cD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	cE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cE {
		goto O
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cF
	if cF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
O:
	if X == 0 {
		goto t
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cG {
		goto P
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cH
	if cH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cI {
		goto Q
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = cJ
	if cJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cK {
		goto R
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cL
	if cL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
R:
	cM = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = ag
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	if ao == cN {
		goto u
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cO {
		goto u
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cP
	if cP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
u:
	if e == 0 {
		goto v
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto v
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cR
	if cR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if f == 0 {
		H = X
		I = g
		goto g
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cS {
		H = X
		I = g
		goto g
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cT
	if cT != 0 {
		H = X
		I = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	H = X
	I = g
	goto g
am:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aG
	}
	dC = m.G15
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bg, dD)
	a = m.M
	if dE == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bh = Fn5735(m, az)
	a = m.M
	if bh == 0 {
		goto J
	}
	l = bh
	goto H
an:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	aA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bi {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bi + 1
aH:
	bj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bj {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bj + 1
aI:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto S
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	bm = b + 56
	N = aA
	bn = ae
	bo = 2
	goto ao
ar:
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bx + 1
aJ:
	aD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < by {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = by + 1
aK:
	dK = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	ag = x
	e = aD
	f = dK
	goto as
T:
	b9 = 0
	g = b9
	t = b9
	F = 141
	goto i
at:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto aL
	}
	dN = m.G15
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bB, dO)
	a = m.M
	if dP == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	aF = Fn5735(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	if aF == 0 {
		goto T
	}
	n = aF
	goto av
aw:
	dS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+87)))
	if dT&16 == 0 {
		goto U
	}
	dU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bD == 0 {
		goto U
	}
	dV = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, n, q)
	a = m.M
	c = dV
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	if c != 0 {
		goto aN
	}
	Q = n
	R = 0
	S = q
	T = bC
	goto K
U:
	dW = m.Env.PyObject_GetAttr(m, n, q)
	a = m.M
	c = dW
	goto aM
aN:
	bE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bE {
		goto V
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bF
	if bF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto W
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dY = m.G21
	if dX != dY {
		r = c
		o = bI
		ah = -2147483648
		ai = bv
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bK {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bK + 1
aP:
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bL {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bL + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	aG = 1
	aH = b + 56
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		r = E
		o = P
		ah = aG
		ai = aH
		goto w
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		r = E
		o = P
		ah = aG
		ai = aH
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = E
	o = P
	ah = aG
	ai = aH
w:
	dZ = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	d0 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	if s == 0 {
		goto aR
	}
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bO {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bO + 1
aS:
	bP = m.Env.PyObject_Vectorcall(m, r, ai, ah, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	if o == 0 {
		goto x
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto x
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bS {
		goto X
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bT
	if bT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bV {
		goto Y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bW
	if bW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if bP != 0 {
		goto aT
	}
	g = c
	t = bU
	F = 155
	goto i
aR:
	Q = r
	R = c
	S = o
	T = 155
	goto K
aT:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bX {
		goto Z
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = bY
	if bY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
aU:
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ag
	if aj == 0 {
		goto y
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b1 {
		goto y
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b2
	if b2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
y:
	if e == 0 {
		goto z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if f == 0 {
		B = c
		C = c
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(b5 <= 1073741823) {
		B = c
		C = c
		goto f
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b6
	if b6 != 0 {
		B = c
		C = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	B = c
	C = c
	goto f
M:
	cU = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = ag
	if ap == 0 {
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cV {
		goto A
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cW
	if cW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
A:
	if e == 0 {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if f == 0 {
		j = g
		k = Y
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cZ {
		j = g
		k = Y
		goto c
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c0
	if c0 != 0 {
		j = g
		k = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = g
	k = Y
	goto c
L:
	ea = m.Env.PyErr_GivenExceptionMatches(m, d, y)
	a = m.M
	if ea != 0 {
		goto q
	}
	eb = m.Env.PyErr_GivenExceptionMatches(m, d, i)
	a = m.M
	cs = eb
	goto aC
ay:
	cn = 1
	if d == i {
		h = cn
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aQ == 0 {
		goto aV
	}
	co = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if 1 <= co {
		goto aW
	}
	am = 0
	goto r
aB:
	d7 = m.G18
	if y == d7 {
		h = U
		goto a
	}
	aP = d
aX:
	if aP == 0 {
		goto aY
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	if cm != i {
		aP = cm
		goto aX
	}
	h = U
	goto a
az:
	ck = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if !(1 <= ck) {
		am = 0
		goto r
	}
	aM = aK + 16
	aN = ck + -1
aZ:
	cl = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = base.B2i32(cl == y) | base.B2i32(cl == i)
	if aO != 0 {
		h = aO
		goto a
	}
	if aN != 0 {
		aM = aM + 4
		aN = aN + -1
		goto aZ
	}
	h = aO
	goto a
aY:
	d8 = m.G18
	am = base.B2i32(i == d8)
	goto r
aV:
	aT = d
a0:
	if aT == 0 {
		goto a1
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aT)+128))
	if cr != i {
		aT = cr
		goto a0
	}
	h = cn
	goto a
aW:
	aR = aQ + 16
	aS = co + -1
a2:
	cp = *(*int32)(unsafe.Add(a, uint32(aR)))
	cq = base.B2i32(cp == i)
	if cp == i {
		h = cq
		goto a
	}
	if aS != 0 {
		aR = aR + 4
		aS = aS + -1
		goto a2
	}
	h = cq
	goto a
a1:
	d9 = m.G18
	h = base.B2i32(i == d9)
	goto a
t:
	Y = 159
	goto M
aD:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto a3
	}
	ee = m.G15
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, cu, ef)
	a = m.M
	if eg == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cv = Fn5735(m, aU)
	a = m.M
	if cv == 0 {
		goto t
	}
	p = cv
	goto N
aE:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cw {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cw + 1
a4:
	cx = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cx {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cx + 1
a5:
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		goto aa
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cz
	if cz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	cA = 2
	W = aV
	G = aW
	cB = b + 56
	goto aF
}
func Fn6080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, c4, b, bf, aH, aI, bg, aJ, bh, aK, bi, c5, c6, bj, c7, ag int32
	var bk, ah, c8, aL, c9, ai, bl, aM, aN, bm, aO, bn, da, aj, bo, D int32
	var db, bp, bq, dc, dd, de, t, df, d, ak, dg, dh, di, br, dj, bs int32
	var dk, dl, c, dm, i, dn, p, bt, do, aP, dp, bu, bv, j, dq, dr int32
	var ds, dt, du, al, bw, bx, dv, E, aQ, by, aR, bz, bA, bB, bC, F int32
	var bD, aS, aT, aU, dw, dx, aV, bE, dy, dz, G, dA, dB, bF, e, bG int32
	var aW, dC, bH, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, am, bI int32
	var dO, dP, k, bJ, dQ, dR, dS, bK, u, bL, bM, dT, dU, dV, q, bN int32
	var dW, dX, an, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, H, b2, ao, b3, n, dY, dZ, d0, b4, f, b5, b6, b7, aX, d1 int32
	var b8, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ap, aY, h, aZ int32
	var ed, b9, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, aq, ca, l int32
	var a0, ep, eq, er, cb, es, et, cc, cd, ce, cf, cg, v, a1, a2, a3 int32
	var a4, ch, ci, cj, ck, eu, ev, ew, r, cl, ex, ey, ar, cm, cn, co int32
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, ez, a5, a6, a7, a8 int32
	var a9, ba, as, at, w, cA, I, J, K, L, au, N, O, cB, cC, cD int32
	var cE, x, y, z, A, B, P, Q, R, S, T, U, cF, cG, V, av int32
	var s, W, X, cH, cI, cJ, cK, cL, bb, eA, aw, ax, ay, bc, bd, cM int32
	var Y, Z, aa, ab, ac, ad, cN, cO, be, cP, o, g, az, cQ, cR, aA int32
	var cS, cT, aB, cU, cV, cW, aC, eB, eC, eD, aD, cX, cY, aE, cZ, c0 int32
	var aF, c1, c2, c3, ae, af int32
	var eE, eF int64
	var C float64
	_, _, _ = db, de, eD
	aG = 0
	c4 = m.G0
	b = c4 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bf = m.G1
	eE = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eF
	if l3 == aG {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto l
	}
	if aH == 0 {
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
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 51168
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 24961
	db = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ah
	}
	bp = D + 7248
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	if l2 < 2 {
		goto aj
	}
	bq = 3
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	dc = m.G10
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, D+94797, b)
	a = m.M
e:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aE == 0 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cZ {
		goto m
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c0
	if c0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF == 0 {
		goto n
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c1 {
		goto n
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c2
	if c2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
n:
	c3 = m.G1
	Fn5971(m, c3+51163, 52, c3+3376)
	a = m.M
	ae = 0
	af = b
f:
	m.G0 = af + 128
	return ae
l:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aD == 0 {
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cX {
		goto e
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cY
	if cY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 51168
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 24961
	eB = m.G10
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, aC+94797, b+32)
	a = m.M
	goto l
b:
	df = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[292])))
	dh = m.Env.PyObject_HasAttrWithError(m, ak, dg)
	a = m.M
	switch dh + 1 {
	case 0:
		be = 53
		goto B
	case 1:
		goto al
	default:
	}
	di = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[292])))
	dj = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bs == 0 {
		goto am
	}
	dk = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, ak, br)
	a = m.M
	c = dk
an:
	if c != 0 {
		goto ao
	}
	be = 54
B:
	cP = m.G1
	Fn5971(m, cP+51163, be, cP+3376)
	a = m.M
	o = 0
	g = b
g:
	az = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if az == 0 {
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cQ {
		goto o
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cR
	if cR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
o:
	aA = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if aA == 0 {
		goto p
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cS {
		goto p
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cT
	if cT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if aB == 0 {
		ae = o
		af = g
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cU {
		ae = o
		af = g
		goto f
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cV
	if cV != 0 {
		ae = o
		af = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ae = o
	af = g
	goto f
w:
	switch l2 + -2 {
	case 0:
		aM = aG
		goto C
	case 1:
		goto ap
	default:
		goto ag
	}
x:
	c5 = m.G1
	c6 = Fn6072(m, l3, l1+l2<<2, b+96, b+64, l2, aH, c5+51168)
	a = m.M
	if c6 < 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bj != 0 {
		ah = bj
		goto aq
	}
	c7 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[293])))
	bk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bk {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bk + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = ag
aq:
	if 1 < uint32(l2) {
		t = ah
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if c8 == 0 {
		cW = l2
		goto A
	}
	aL = l2 + 1
	if aL == 2 {
		t = ah
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b+64+aL<<2)))
	if c9 == 0 {
		cW = aL
		goto A
	}
	t = ah
	goto b
y:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bi {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bi + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	goto x
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bh {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bh + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	goto y
af:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bg {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bg + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	goto z
C:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bm {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bm + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bn {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bn + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	if aM != 0 {
		t = aM
		goto b
	}
	da = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[293])))
	bo = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bo {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bo + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	t = aj
	goto b
ap:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bl {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bl + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aM = ai
	goto C
ah:
	bp = D + 7675
	goto ai
aj:
	bq = 2
	goto ak
q:
	cN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cN {
		o = ac
		g = ad
		goto g
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cO
	if cO != 0 {
		o = ac
		g = ad
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	o = ac
	g = ad
	goto g
h:
	if Y == 0 {
		o = Z
		g = aa
		goto g
	}
	ab = Y
	ac = Z
	ad = aa
	goto q
D:
	if 1073741823 < bc {
		Y = aw
		Z = ax
		aa = ay
		goto h
	}
	cM = bc + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = cM
	if cM != 0 {
		Y = aw
		Z = ax
		aa = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	Y = aw
	Z = ax
	aa = ay
	goto h
E:
	eA = *(*int32)(unsafe.Add(a, uint32(bb)))
	aw = cK
	ax = 0
	ay = cL
	bc = eA
	bd = bb
	goto D
i:
	if s == 0 {
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cH {
		goto r
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cI
	if cI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	cJ = m.G1
	Fn5971(m, cJ+51163, av, cJ+3376)
	a = m.M
	if X != 0 {
		cK = V
		cL = W
		bb = X
		goto E
	}
	ab = V
	ac = 0
	ad = W
	goto q
s:
	cF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cF {
		V = P
		av = Q
		s = R
		W = S
		X = T
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cG
	if cG != 0 {
		V = P
		av = Q
		s = R
		W = S
		X = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	V = P
	av = Q
	s = R
	W = S
	X = T
	goto i
c:
	if B == 0 {
		V = x
		av = y
		s = z
		W = b
		X = A
		goto i
	}
	P = x
	Q = y
	R = z
	S = b
	T = A
	U = B
	goto s
F:
	cB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cB {
		goto G
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cC
	if cC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
G:
	if O == 0 {
		x = I
		y = J
		z = K
		A = L
		B = N
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cD {
		x = I
		y = J
		z = K
		A = L
		B = N
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cE
	if cE != 0 {
		x = I
		y = J
		z = K
		A = L
		B = N
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	x = I
	y = J
	z = K
	A = L
	B = N
	goto c
t:
	if at <= 1073741823 {
		goto az
	}
	Y = as
	Z = w
	aa = b
	goto h
H:
	if a9 == 0 {
		x = a5
		y = a6
		z = a7
		A = a8
		B = ba
		goto c
	}
	I = a5
	J = a6
	K = a7
	L = a8
	au = a9
	N = ba
	O = 0
	goto F
aA:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b7 + 1
aB:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d1 = m.G20
	if aX != d1 {
		goto aC
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		h = c
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b8 + 1
	h = c
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ed = m.G20
	if aZ != ed {
		goto aD
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		l = d
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b9 + 1
	l = d
J:
	a0 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	cb = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	es = *(*int32)(unsafe.Add(a, uint32(h)+8))
	et = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cd = 25
	ce = 31
	cf = 2
	cg = 7
	v = Fn6082(m, b+96, 5, es+et+54, cc<<(uint(cd)%32)>>(uint(ce)%32)+int32(uint32(cc)>>(uint(cf)%32))&cg|(cb<<(uint(cd)%32)>>(uint(ce)%32)+int32(uint32(cb)>>(uint(cf)%32))&cg))
	a = m.M
	if v != 0 {
		goto aE
	}
	a1 = 58
	a2 = 0
	a3 = l
	a4 = h
K:
	I = f
	J = a1
	K = a2
	L = c
	au = f
	N = a3
	O = a4
	goto F
L:
	b6 = m.G1
	Fn5971(m, b6+51163, b5, b6+3376)
	a = m.M
	cK = 0
	cL = b
	bb = c
	goto E
d:
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[297])))
	b4 = 0
	f = Fn5968(m, d0, b4, b4)
	a = m.M
	if f != 0 {
		goto aA
	}
	b5 = 56
	goto L
M:
	b5 = 55
	goto L
a:
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	as = n
	at = dY
	w = c
	goto t
N:
	if b3 != 0 {
		goto d
	}
	n = 0
	goto a
j:
	b3 = int32(uint32(ao) >> 31)
	goto N
u:
	if H == 0 {
		n = p
		goto a
	}
	if E&2 != 0 {
		goto aF
	}
	b2 = H
aG:
	ao = b2
	goto j
v:
	bJ = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	dS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	u = Fn6082(m, b+80, 3, dS+58, bK<<25>>31+int32(uint32(bK)>>2)&7)
	a = m.M
	if u != 0 {
		goto aH
	}
	P = e
	Q = 65
	R = k
	S = b
	T = 0
	U = e
	goto s
aI:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	H = dO - dP
	goto u
al:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[297])))
	bF = 0
	e = Fn5968(m, dB, bF, bF)
	a = m.M
	if e != 0 {
		goto aJ
	}
	be = 63
	goto B
am:
	dl = m.Env.PyObject_GetAttr(m, ak, br)
	a = m.M
	c = dl
	goto an
ao:
	dm = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[299])))
	dn = m.G5
	if i == dn {
		goto O
	}
	p = 0
	if c == i {
		n = p
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = m.G33
	if bt != do {
		goto aK
	}
	C = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(aP) {
		goto aL
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if base.F64_lt(C, base.F64_convert_i32_s(dp*(1-aP&3))) == 0 {
		n = p
		goto a
	}
	goto d
k:
	if G < 0 {
		goto M
	}
	b3 = G
	goto N
O:
	dy = m.Env.PyObject_RichCompare(m, c, i, int32(0))
	a = m.M
	dz = Fn6081(m, dy)
	a = m.M
	G = dz
	goto k
aK:
	dv = m.G34
	if bt != dv {
		goto O
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if E != aQ {
		goto aM
	}
	F = int32(uint32(E) >> 3)
aN:
	if F == 0 {
		n = p
		goto a
	}
	if F == 1 {
		goto aI
	}
	bD = F<<2 + 8
	aS = F
	aT = c + bD
	aU = i + bD
aO:
	dw = *(*int32)(unsafe.Add(a, uint32(aT)))
	dx = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = dw - dx
	if uint32(aS) < 2 {
		H = aV
		goto u
	}
	bE = -4
	if aV == 0 {
		aS = aS + -1
		aT = aT + bE
		aU = aU + bE
		goto aO
	}
	H = aV
	goto u
aL:
	if uint64(base.I64_reinterpret_f64(C)<<1) < 18437736874454810624 {
		goto aP
	}
	if base.F64_lt(C, float64(0)) != 0 {
		goto d
	}
	n = p
	goto a
aP:
	bu = aP & 3
	if base.F64_ge(C, float64(0)) == 0 {
		goto aQ
	}
	if 1 < uint32(bu) {
		n = p
		goto a
	}
	if base.F64_lt(C, float64(1.073741824e+09)) != 0 {
		goto d
	}
aR:
	bv = 0
	j = m.Env.PyObject_RichCompare(m, c, i, bv)
	a = m.M
	if j == bv {
		goto M
	}
	dq = m.G12
	if j == dq {
		goto P
	}
	dr = m.G11
	if j == dr {
		goto P
	}
	ds = m.G5
	if j != ds {
		goto aS
	}
P:
	dt = m.G12
	al = base.B2i32(j == dt)
aT:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		G = al
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		G = al
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	G = al
	goto k
aQ:
	if bu == 0 {
		goto d
	}
	if base.F64_gt(C, float64(-1.073741824e+09)) != 0 {
		n = p
		goto a
	}
	goto aR
aS:
	du = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	al = du
	goto aT
aM:
	by = 3
	aR = E & by
	bz = aQ & by
	if !(uint32(aR) <= uint32(bz)) {
		ao = -1
		goto j
	}
	if !(uint32(bz) <= uint32(aR)) {
		ao = 1
		goto j
	}
	bA = 3
	bB = int32(uint32(E) >> (uint(bA) % 32))
	bC = (bB - int32(uint32(aQ)>>(uint(bA)%32))) * (1 - aR)
	if bC != 0 {
		ao = bC
		goto j
	}
	F = bB
	goto aN
aJ:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bG + 1
aU:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dC = m.G20
	if aW != dC {
		goto aV
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		k = d
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bH + 1
	k = d
	goto v
aV:
	dD = m.G34
	if aW != dD {
		goto aW
	}
	dE = m.G34
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+44))
	dG = m.T0[dF].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	am = dG
Q:
	if am != 0 {
		k = am
		goto v
	}
	bI = 0
	P = e
	Q = 66
	R = bI
	S = b
	T = bI
	U = e
	goto s
aW:
	dH = m.G33
	if aW == dH {
		dI = m.G33
		dJ = *(*int32)(unsafe.Add(a, uint32(dI)+44))
		dK = m.T0[dJ].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		am = dK
		goto Q
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[300])))
	dN = m.Env.PyObject_Format(m, d, dM)
	a = m.M
	am = dN
	goto Q
aH:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto R
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	dT = m.G19
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dU
	dV = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[301])))
	if q != 0 {
		goto aX
	}
	bV = u
	bW = e
aY:
	bX = 0
	a5 = e
	a6 = 65
	a7 = bX
	a8 = bX
	a9 = bV
	ba = bW
	goto H
aZ:
	bY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		ab = e
		ac = d
		ad = b
		goto q
	}
	b1 = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	as = e
	at = b1
	w = d
	goto t
aX:
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bN + 1
a0:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[302])))
	an = m.Env.PyObject_VectorcallMethod(m, dX, b+96, int32(-2147483645), q)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bO {
		goto T
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bP
	if bP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto U
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto V
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	if an != 0 {
		goto aZ
	}
	bU = 0
	bV = bU
	bW = bU
	goto aY
aF:
	b2 = 0 - H
	goto aG
aE:
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ch {
		goto W
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	if ci != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	eu = m.G19
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ev
	ew = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[301])))
	if r != 0 {
		goto a1
	}
	ct = v
	cu = f
a2:
	a5 = f
	a6 = 58
	a7 = ct
	a8 = c
	a9 = cu
	ba = 0
	goto H
aC:
	d2 = m.G34
	if aX != d2 {
		goto a3
	}
	d3 = m.G34
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+44))
	d5 = m.T0[d4].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ap = d5
Y:
	if ap != 0 {
		h = ap
		goto I
	}
	aY = 0
	a1 = 58
	a2 = aY
	a3 = aY
	a4 = aY
	goto K
a3:
	d6 = m.G33
	if aX == d6 {
		d7 = m.G33
		d8 = *(*int32)(unsafe.Add(a, uint32(d7)+44))
		d9 = m.T0[d8].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ap = d9
		goto Y
	}
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[300])))
	ec = m.Env.PyObject_Format(m, c, eb)
	a = m.M
	ap = ec
	goto Y
aD:
	ee = m.G34
	if aZ != ee {
		goto a4
	}
	ef = m.G34
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+44))
	eh = m.T0[eg].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aq = eh
Z:
	if aq != 0 {
		l = aq
		goto J
	}
	ca = 0
	a1 = 59
	a2 = ca
	a3 = ca
	a4 = h
	goto K
a4:
	ei = m.G33
	if aZ == ei {
		ej = m.G33
		ek = *(*int32)(unsafe.Add(a, uint32(ej)+44))
		el = m.T0[ek].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		aq = el
		goto Z
	}
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[300])))
	eo = m.Env.PyObject_Format(m, d, en)
	a = m.M
	aq = eo
	goto Z
a5:
	cv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cv {
		goto aa
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cw
	if cw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aa:
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cx {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cx + 1
a6:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto ab
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	ez = *(*int32)(unsafe.Add(a, uint32(d)))
	as = f
	at = ez
	w = d
	goto t
a1:
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cl {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cl + 1
a7:
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[302])))
	ar = m.Env.PyObject_VectorcallMethod(m, ey, b+80, int32(-2147483645), r)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto ac
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	co = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < co {
		goto ad
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cp
	if cp != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cq {
		goto ae
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cr
	if cr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	if ar != 0 {
		goto a5
	}
	cs = 0
	ct = cs
	cu = cs
	goto a2
az:
	cA = at + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = cA
	aw = as
	ax = w
	ay = b
	bc = cA
	bd = w
	goto D
}
func Fn6489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, c, ar, cu, ab, ac, as, ad, at, ae, cv, cw, au, cx, J, av int32
	var af, cy, K, cz, cA, cB, L, aw, ax, N, ay, ag, ah, az, cC, O int32
	var aA, d, b, aB, cD, aC, cE, aD, cF, A, cG, aE, aF, aG, cH, cI int32
	var cJ, P, aH, aI, aJ, cK, B, aK, aL, aM, cL, cM, aN, cN, aO, cO int32
	var cP, i, cQ, G, cR, cS, ai, cT, cU, cV, aP, s, cW, cX, cY, cZ int32
	var c0, aj, aQ, aR, aS, c1, H, aT, aU, c2, ak, aV, c3, c4, c5, aW int32
	var c6, aX, c7, c8, l, c9, da, db, dc, aY, aZ, a0, a1, a2, a3, dd int32
	var de, a4, a5, a6, df, a7, dg, a8, dh, di, C, al, a9, ba, dj, dk int32
	var dl, bb, dm, bc, dn, bd, do, dp, u, be, bf, bg, bh, dq, bi, dr int32
	var bj, ds, dt, am, bk, bl, e, du, bm, dv, bn, dw, dx, n, bo, bp int32
	var dy, dz, f, bq, an, br, bs, bt, dA, dB, dC, dD, bu, bv, dE, dF int32
	var dG, dH, bw, bx, by, bz, dI, dJ, Q, bA, bB, bC, bD, dK, bE, dL int32
	var bF, dM, dN, D, bG, bH, dO, dP, bI, dQ, bJ, dR, dS, t, bK, ao int32
	var bL, E, v, bM, bN, bO, bP, dT, bQ, dU, bR, dV, dW, bS, bT, bU int32
	var dX, bV, dY, bW, dZ, d0, o, d1, d2, d3, d4, bX, bY, bZ, b0, b1 int32
	var b2, d5, d6, R, b3, b4, b5, b6, b7, b8, b9, S, T, ca, cb, q int32
	var r, cc, U, V, W, F, w, x, y, z, cd, ce, cf, cg, ch, ci int32
	var cj, ck, h, g, j, cl, d7, X, ap, Y, aq, cm, k, p, cn, co int32
	var Z, cp, cq, aa, cr, cs, I int32
	var d8 int64
	_, _, _ = cB, cG, cJ
	ct = m.G0
	c = ct - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	ar = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cu
	d8 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d8
	if l3 == 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto l
	}
	if ab == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 85612
	cG = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Z
	}
	aE = A + 7248
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aE
	if l2 < 1 {
		goto ab
	}
	aF = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF
	if l2 < 1 {
		goto ad
	}
	aG = A + 24961
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aG
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, A+94797, c)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if P == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	aJ = m.G1
	Fn6298(m, aJ+85587, 705, aJ+1266)
	a = m.M
	I = 0
f:
	m.G0 = c + 80
	return I
t:
	aK = 709
	if B == 0 {
		q = d
		r = aK
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	cL = m.G5
	if B == cL {
		goto af
	}
	cM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[308])))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aO == 0 {
		goto ag
	}
	cO = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, b, aN)
	a = m.M
	i = cO
ah:
	if i == 0 {
		q = d
		r = aK
		goto b
	}
	cQ = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[309])))
	cR = m.G5
	if G != cR {
		goto ai
	}
	cS = m.G5
	if i != cS {
		goto g
	}
	H = 1
h:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if H == 0 {
		goto aj
	}
af:
	c2 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[307])))
	aV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aV {
		k = ak
		p = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aV + 1
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[307])))
	k = c4
	p = d
c:
	cn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cn {
		goto w
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = co
	if co != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if Z == 0 {
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cp {
		goto n
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cq
	if cq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aa == 0 {
		I = k
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cr {
		I = k
		goto f
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cs
	if cs != 0 {
		I = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	I = k
	goto f
ak:
	cK = m.Env.PyObject_GetAttr(m, b, aC)
	a = m.M
	B = cK
	goto t
i:
	b = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aB + 1
al:
	cD = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[306])))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aD == 0 {
		goto ak
	}
	cF = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, b, aC)
	a = m.M
	B = cF
	goto t
q:
	switch l2 + -1 {
	case 0:
		ag = 0
		goto x
	case 1:
		goto am
	default:
		goto Y
	}
l:
	L = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if L == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
r:
	ae = 0
	cv = m.G1
	cw = Fn6398(m, l3, l1+l2<<2, c+56, ae, c+72, l2, ab, cv+85612, ae)
	a = m.M
	if cw < ae {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if au != 0 {
		af = au
		goto an
	}
	cx = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[305])))
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < av {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = av + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = J
	af = J
an:
	if l2 != 0 {
		d = af
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if cy != 0 {
		d = af
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K + 85612
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = K + 7675
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = K + 95378
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, K+94797, c+32)
	a = m.M
	goto l
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < at {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = at + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ad
	goto r
X:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < as {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = as + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ac
	goto s
x:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < az {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = az + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ah
	if ag != 0 {
		d = ag
		goto i
	}
	cC = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[305])))
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aA {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aA + 1
as:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = O
	d = O
	goto i
am:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
at:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = N
	ag = N
	goto x
Z:
	aE = A + 7675
	goto aa
ab:
	aF = 1
	goto ac
ad:
	aG = A + 95378
	goto ae
y:
	if 1073741823 < ap {
		k = X
		p = Y
		goto c
	}
	cm = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cm
	if cm != 0 {
		k = X
		p = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	k = X
	p = Y
	goto c
a:
	cl = m.G1
	Fn6298(m, cl+85587, j, cl+1266)
	a = m.M
	if g != 0 {
		goto au
	}
	k = 0
	p = h
	goto c
z:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	h = ch
	g = ci
	j = ck
	goto a
j:
	cd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cd {
		goto A
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ce
	if ce != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	if y == 0 {
		h = w
		g = x
		j = z
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cf {
		h = w
		g = x
		j = z
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cg
	if cg != 0 {
		h = w
		g = x
		j = z
		goto a
	}
	ch = w
	ci = x
	cj = y
	ck = z
	goto z
k:
	F = U
	w = d
	x = V
	y = 0
	z = W
	goto j
b:
	cc = m.G1
	Fn6298(m, cc+85587, r, cc+1266)
	a = m.M
	k = 0
	p = q
	goto c
aj:
	c5 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[310])))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if aX == 0 {
		goto av
	}
	c7 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, b, aW)
	a = m.M
	l = c7
aw:
	if l != 0 {
		goto ax
	}
	q = d
	r = 711
	goto b
ag:
	cP = m.Env.PyObject_GetAttr(m, b, aN)
	a = m.M
	i = cP
	goto ah
ay:
	c1 = m.Env.PyUnicode_Equal(m, i, G)
	a = m.M
	H = base.B2i32(c1 != 0)
	goto h
g:
	aP = 709
	s = m.Env.PyObject_RichCompare(m, i, G, int32(2))
	a = m.M
	if s != 0 {
		goto az
	}
	U = i
	V = 0
	W = aP
	goto k
ai:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cT = m.G33
	if ai == cT {
		goto g
	}
	cU = m.G34
	if ai != cU {
		goto aA
	}
	if i != G {
		goto g
	}
	H = 1
	goto h
aA:
	cV = m.G20
	if ai != cV {
		goto g
	}
	if i != G {
		goto ay
	}
	H = 1
	goto h
az:
	cW = m.G12
	if s == cW {
		goto B
	}
	cX = m.G11
	if s == cX {
		goto B
	}
	cY = m.G5
	if s != cY {
		goto aB
	}
B:
	cZ = m.G12
	aj = base.B2i32(s == cZ)
aC:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	aS = 0
	if aj < aS {
		U = i
		V = aS
		W = aP
		goto k
	}
	H = aj
	goto h
aB:
	c0 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	aj = c0
	goto aC
av:
	c8 = m.Env.PyObject_GetAttr(m, b, aW)
	a = m.M
	l = c8
	goto aw
ax:
	c9 = m.G12
	if l == c9 {
		goto D
	}
	da = m.G11
	if l == da {
		goto D
	}
	db = m.G5
	if l != db {
		goto aD
	}
D:
	dc = m.G12
	a0 = base.B2i32(l == dc)
aE:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if a0 == 0 {
		goto aF
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a3 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a3 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	a4 = m.Env.PyObject_VectorcallMethod(m, de, c+56, int32(-2147483646), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
F:
	if a4 != 0 {
		k = a4
		p = d
		goto c
	}
	q = d
	r = 712
	goto b
aD:
	aY = 0
	aZ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if aY <= aZ {
		a0 = aZ
		goto aE
	}
	U = l
	V = aY
	W = 711
	goto k
aF:
	df = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[312])))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if a8 == 0 {
		goto aH
	}
	dh = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, b, a7)
	a = m.M
	C = dh
aI:
	al = 713
	if C == 0 {
		q = d
		r = al
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	dj = m.G5
	if C == dj {
		e = d
		goto o
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[313])))
	bb = Fn6429(m, d, dl)
	a = m.M
	if bb < 0 {
		q = d
		r = al
		goto b
	}
	if bb != 0 {
		goto H
	}
	dm = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[312])))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bd == 0 {
		goto aJ
	}
	do = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, b, bc)
	a = m.M
	u = do
aK:
	if u == 0 {
		q = d
		r = al
		goto b
	}
	be = 0
	bf = Fn6451(m, d, u)
	a = m.M
	if be <= bf {
		goto aL
	}
	U = u
	V = be
	W = 713
	goto k
aH:
	di = m.Env.PyObject_GetAttr(m, b, a7)
	a = m.M
	C = di
	goto aI
o:
	du = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[306])))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bn == 0 {
		goto aM
	}
	dw = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, b, bm)
	a = m.M
	n = dw
aN:
	bo = 715
	if n == 0 {
		q = e
		r = bo
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bp + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = e
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	f = m.Env.PyObject_VectorcallMethod(m, dz, c+56, int32(-2147483646), int32(0))
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		goto p
	}
	an = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		bs = an
		goto aP
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto p
	}
	bs = br
aP:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if f == 0 {
		q = e
		r = bo
		goto b
	}
	dA = m.G12
	if f == dA {
		goto I
	}
	dB = m.G11
	if f == dB {
		goto I
	}
	dC = m.G5
	if f != dC {
		goto aQ
	}
I:
	dD = m.G12
	bv = base.B2i32(f == dD)
aR:
	if bv != 0 {
		goto J
	}
	dE = m.G12
	if e == dE {
		goto K
	}
	dF = m.G11
	if e == dF {
		goto K
	}
	dG = m.G5
	if e != dG {
		goto aS
	}
K:
	dH = m.G12
	bx = base.B2i32(e == dH)
aT:
	if bx == 0 {
		goto J
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = by + 1
aU:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bz
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	Q = m.Env.PyObject_VectorcallMethod(m, dJ, c+56, int32(-2147483647), bz)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
L:
	if Q != 0 {
		goto aV
	}
	h = e
	g = f
	j = 717
	goto a
H:
	dq = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[312])))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bj == 0 {
		goto aW
	}
	ds = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, b, bi)
	a = m.M
	am = ds
aX:
	if am != 0 {
		goto aY
	}
	q = d
	r = 714
	goto b
aJ:
	dp = m.Env.PyObject_GetAttr(m, b, bc)
	a = m.M
	u = dp
	goto aK
aL:
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto M
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	if bf == 0 {
		e = d
		goto o
	}
	goto H
aW:
	dt = m.Env.PyObject_GetAttr(m, b, bi)
	a = m.M
	am = dt
	goto aX
aY:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto N
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	e = am
	goto o
aM:
	dx = m.Env.PyObject_GetAttr(m, b, bm)
	a = m.M
	n = dx
	goto aN
aQ:
	bu = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bu {
		bv = bu
		goto aR
	}
	h = e
	g = f
	j = 716
	goto a
O:
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ca {
		h = e
		g = f
		j = T
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cb
	if cb != 0 {
		h = e
		g = f
		j = T
		goto a
	}
	ch = e
	ci = f
	cj = S
	ck = T
	goto z
d:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b8 <= 1073741823 {
		goto aZ
	}
	k = f
	p = e
	goto c
P:
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	goto d
J:
	dK = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[312])))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bF == 0 {
		goto a0
	}
	dM = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, b, bE)
	a = m.M
	D = dM
a1:
	if D != 0 {
		goto a2
	}
	h = e
	g = f
	j = 718
	goto a
aS:
	bw = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bw {
		bx = bw
		goto aT
	}
	h = e
	g = f
	j = 716
	goto a
aV:
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD == 0 {
		b7 = Q
		goto P
	}
	goto d
a0:
	dN = m.Env.PyObject_GetAttr(m, b, bE)
	a = m.M
	D = dN
	goto a1
a2:
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	dO = m.G5
	if D == dO {
		goto d
	}
	dP = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[312])))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bJ == 0 {
		goto a3
	}
	dR = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, b, bI)
	a = m.M
	t = dR
a4:
	if t != 0 {
		goto a5
	}
	h = e
	g = f
	j = 719
	goto a
a3:
	dS = m.Env.PyObject_GetAttr(m, b, bI)
	a = m.M
	t = dS
	goto a4
a5:
	bK = 0
	ao = 719
	bL = m.Env.PyObject_Size(m, f)
	a = m.M
	if bL == -1 {
		F = t
		w = e
		x = f
		y = bK
		z = ao
		goto j
	}
	E = m.Env.PyLong_FromSsize_t(m, bL)
	a = m.M
	if E == 0 {
		F = t
		w = e
		x = f
		y = bK
		z = ao
		goto j
	}
	v = Fn6452(m, t, E, 1)
	a = m.M
	if v == 0 {
		F = t
		w = e
		x = f
		y = E
		z = ao
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto S
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	dT = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[312])))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dU)+76))
	if bR == 0 {
		goto a6
	}
	dV = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, b, bQ, v)
	a = m.M
	bS = dV
a7:
	if 0 <= bS {
		goto a8
	}
	S = v
	T = 719
	goto O
a6:
	dW = m.Env.PyObject_SetAttr(m, b, bQ, v)
	a = m.M
	bS = dW
	goto a7
a8:
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	dX = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[312])))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bW == 0 {
		goto a9
	}
	dZ = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, b, bV)
	a = m.M
	o = dZ
ba:
	if o != 0 {
		goto bb
	}
	h = e
	g = f
	j = 720
	goto a
a9:
	d0 = m.Env.PyObject_GetAttr(m, b, bV)
	a = m.M
	o = d0
	goto ba
bb:
	d1 = m.G12
	if o == d1 {
		goto U
	}
	d2 = m.G11
	if o == d2 {
		goto U
	}
	d3 = m.G5
	if o != d3 {
		goto bc
	}
U:
	d4 = m.G12
	bY = base.B2i32(o == d4)
bd:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto V
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	if bY != 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b1 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b1 + 1
be:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b2
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	R = m.Env.PyObject_VectorcallMethod(m, d6, c+56, int32(-2147483647), b2)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b3 {
		goto W
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	if b4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
W:
	if R != 0 {
		goto bf
	}
	h = e
	g = f
	j = 721
	goto a
bc:
	bX = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bX {
		bY = bX
		goto bd
	}
	S = o
	T = 720
	goto O
bf:
	b5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b5 {
		goto d
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b6
	if b6 != 0 {
		goto d
	}
	b7 = R
	goto P
aZ:
	b9 = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	X = f
	ap = b9
	Y = e
	aq = f
	goto y
au:
	d7 = *(*int32)(unsafe.Add(a, uint32(g)))
	X = 0
	ap = d7
	Y = h
	aq = g
	goto y
}
func Fn7338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, df, b, dg, aM, aN, a8, aO, dh, di, z, ak, dj, dk, dl, al int32
	var a9, aP, ba, dm, aQ, dn, J, bb, am, do, dp, dq, bc, bd, be, dr int32
	var ds, dt, bf, p, du, bg, dv, bh, dw, dx, n, an, bi, bj, bk, dy int32
	var dz, f, bl, aR, bm, bn, bo, bp, dA, dB, bq, br, ao, bs, dC, bt int32
	var aS, bu, bv, K, dD, dE, dF, dG, bw, bx, by, dH, dI, dJ, ap, bz int32
	var aT, bA, aU, bB, bC, L, N, bD, bE, h, bF, bG, bH, dK, aV, A int32
	var O, bI, dL, dM, bJ, bK, bL, bM, bN, bO, c, d, aW, bP, aq, dN int32
	var P, dO, dP, aX, dQ, dR, dS, dT, bQ, bR, q, dU, dV, dW, dX, dY int32
	var aY, bS, bT, bU, dZ, d0, Q, d1, d2, aZ, d3, d4, d5, bV, r, d6 int32
	var d7, d8, d9, ea, a0, bW, bX, eb, R, bY, bZ, b0, b1, b2, b3, b4 int32
	var S, b5, b6, b7, ec, ed, e, b8, b9, ca, ee, ef, cb, cc, ar, cd int32
	var eg, a1, as, ce, eh, cf, a2, cg, ch, T, ei, ej, ek, el, ci, cj int32
	var ck, em, en, eo, at, cl, au, cm, a3, cn, a4, co, cp, cq, U, V int32
	var W, cr, cs, g, ct, cu, ep, eq, av, B, cv, er, F, es, X, et int32
	var eu, cw, cx, cy, cz, cA, cB, G, o, H, cC, cD, aw, a5, a6, ax int32
	var cE, cF, ev, ew, ex, ey, ez, ay, cG, az, aA, aB, aC, Y, aD, aE int32
	var cH, cI, aF, aG, aH, aI, aJ, aK, cJ, cK, i, j, k, l, cL, cM int32
	var cN, cO, cP, eA, cQ, cR, eB, eC, eD, cS, s, t, u, v, w, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, C, D, I, c1, x, Z, aa, E, ab int32
	var ac, ad, c2, c3, ae, af, ag, ah, ai, c4, c5, c6, c7, c8, c9, da int32
	var db, y, aL, dc, dd, de, aj int32
	var eE int64
	_, _, _, _, _, _, _, _ = dl, dq, dG, dJ, el, eo, ez, eD
	a7 = 0
	df = m.G0
	b = df - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a7
	dg = m.G1
	eE = *(*int64)(unsafe.Add(a, uint32(dg)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eE
	if l3 == a7 {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto b
	}
	if aM == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am + 44770
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am + 95378
	do = m.G10
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, am+94797, b+96)
	a = m.M
b:
	de = m.G1
	Fn7008(m, de+44734, 1049, de+4278)
	a = m.M
	aj = 0
g:
	m.G0 = b + 160
	return aj
e:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aL == 0 {
		aj = y
		goto g
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dc {
		aj = y
		goto g
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dd
	if dd != 0 {
		aj = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	aj = y
	goto g
A:
	if ae == 0 {
		goto o
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c4 {
		goto o
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c5
	if c5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	if ag == 0 {
		goto p
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c6 {
		goto p
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c7
	if c7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	if ah == 0 {
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c8 {
		goto q
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c9
	if c9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
q:
	if ai == 0 {
		y = af
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < da {
		y = af
		goto e
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = db
	if db != 0 {
		y = af
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	y = af
	goto e
f:
	c2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c2 {
		goto B
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c3
	if c3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	ae = Z
	af = ad
	ag = ab
	ah = ac
	ai = aa
	goto A
c:
	c1 = m.G1
	Fn7008(m, c1+44734, I, c1+4278)
	a = m.M
	x = 0
	if D == x {
		ae = C
		af = x
		ag = x
		ah = x
		ai = x
		goto A
	}
	Z = C
	aa = x
	E = D
	ab = x
	ac = x
	ad = x
	goto f
C:
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	C = cX
	D = cZ
	I = c0
	goto c
d:
	if w == 0 {
		goto r
	}
	cT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cT {
		goto r
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cU
	if cU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if t == 0 {
		C = s
		D = u
		I = v
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cV {
		C = s
		D = u
		I = v
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cW
	if cW != 0 {
		C = s
		D = u
		I = v
		goto c
	}
	cX = s
	cY = t
	cZ = u
	c0 = v
	goto C
D:
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cO {
		goto E
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cP
	if cP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	eA = Fn7204(m)
	a = m.M
	if eA != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cN
	cQ = m.G1
	if A != 0 {
		goto ae
	}
	cR = 24961
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cQ + cR
	eB = m.G24
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, cQ+48057, b+80)
	a = m.M
ad:
	cS = 0
	s = cS
	t = cS
	u = 0
	v = 1060
	w = A
	goto d
a:
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cL {
		C = i
		D = k
		I = l
		goto c
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	if cM != 0 {
		C = i
		D = k
		I = l
		goto c
	}
	cX = i
	cY = j
	cZ = k
	c0 = l
	goto C
F:
	cJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cJ {
		s = aF
		t = aH
		u = aI
		v = aJ
		w = aK
		goto d
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cK
	if cK != 0 {
		s = aF
		t = aH
		u = aI
		v = aJ
		w = aK
		goto d
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	s = aF
	t = aH
	u = aI
	v = aJ
	w = aK
	goto d
s:
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cH {
		goto G
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cI
	if cI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
G:
	if aA == 0 {
		s = az
		t = aB
		u = aC
		v = aD
		w = aE
		goto d
	}
	aF = az
	aG = aA
	aH = aB
	aI = aC
	aJ = aD
	aK = aE
	goto F
h:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b6 + 1
ag:
	b7 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	e = m.Env.PyObject_VectorcallMethod(m, ed, b+152, int32(-2147483646), int32(0))
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto H
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if e == 0 {
		goto ah
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ee = m.G31
	if ca == ee {
		goto ai
	}
	ef = m.G30
	if ca != ef {
		goto aj
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cb != 3 {
		T = cb
		goto I
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cd {
		a1 = cc
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cd + 1
	eg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a1 = eg
ak:
	as = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ce {
		cf = a1
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ce + 1
	eh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cf = eh
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cg <= 1073741823 {
		a4 = a2
		co = ar
		cp = cg
		cq = as
		goto J
	}
	U = a2
	V = ar
	W = as
K:
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cr {
		G = U
		o = V
		H = W
		goto i
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cs
	if cs == 0 {
		cy = U
		cz = e
		cA = V
		cB = W
		goto L
	}
	G = U
	o = V
	H = W
i:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if cC <= 1073741823 {
		goto am
	}
	Z = c
	aa = G
	E = d
	ab = o
	ac = H
	ad = o
	goto f
j:
	if 1073741823 < S {
		goto h
	}
	b5 = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	if b5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto h
M:
	if bU != 0 {
		goto an
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	S = dZ
	goto j
k:
	bR = 1061
	q = m.Env.PyObject_RichCompare(m, c, P, int32(3))
	a = m.M
	if q != 0 {
		goto ao
	}
	i = c
	j = c
	k = d
	l = bR
	goto a
t:
	bQ = m.G1
	Fn7008(m, bQ+44734, 1060, bQ+4278)
	a = m.M
	y = 0
	goto e
u:
	du = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[319])))
	dv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bh == 0 {
		goto ap
	}
	dw = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, p, bg)
	a = m.M
	n = dw
aq:
	if n != 0 {
		goto ar
	}
	an = 0
	aF = an
	aG = p
	aH = an
	aI = an
	aJ = 1060
	aK = an
	goto F
as:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto at
	}
	dr = m.G15
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, be, ds)
	a = m.M
	if dt == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bf = Fn7015(m, aQ)
	a = m.M
	if bf == 0 {
		goto t
	}
	p = bf
	goto u
au:
	if z == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
v:
	ba = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[317])))
	aQ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[318])))
	dn = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dm, aQ, dn)
	a = m.M
	if J == 0 {
		goto as
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		p = J
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
	p = J
	goto u
y:
	if l2 != 1 {
		goto ac
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a9 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = al
	aP = al
	goto v
z:
	aO = 0
	dh = m.G1
	di = Fn7196(m, l3, l1+l2<<2, b+152, aO, b+148, l2, aM, dh+44770, aO)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if di < aO {
		goto au
	}
	if l2 != 0 {
		aP = z
		goto v
	}
	if z != 0 {
		aP = z
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak + 44770
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak + 95378
	dj = m.G10
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, ak+94797, b+128)
	a = m.M
	goto b
ab:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < a8 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = a8 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aN
	goto z
ap:
	dx = m.Env.PyObject_GetAttr(m, p, bg)
	a = m.M
	n = dx
	goto aq
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto N
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bk + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aP
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = n
	f = m.Env.PyObject_VectorcallMethod(m, dz, b+152, int32(-2147483646), int32(0))
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto w
	}
	aR = bl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		bn = aR
		goto ay
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bm {
		goto w
	}
	bn = bm
ay:
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if f == 0 {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dA = m.G31
	if bp == dA {
		goto az
	}
	dB = m.G30
	if bp != dB {
		goto aA
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bq != 2 {
		K = bq
		goto O
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bs {
		bt = br
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bs + 1
	dC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bt = dC
aB:
	aS = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if bu <= 1073741823 {
		aU = aS
		bB = bu
		bC = ao
		goto P
	}
	L = aS
	N = ao
Q:
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		c = L
		d = N
		goto l
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	if bE == 0 {
		bM = L
		bN = f
		bO = N
		goto R
	}
	c = L
	d = N
l:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		aq = aW
		goto aC
	}
	bP = aW + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	aq = bP
aC:
	dN = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[323])))
	dO = m.G5
	if P != dO {
		goto aD
	}
	dP = m.G5
	if c != dP {
		goto k
	}
	S = aq
	goto j
R:
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	c = bM
	d = bO
	goto l
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto S
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	dK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(dK)+112))
	A = m.T0[aV].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if A != 0 {
		goto aF
	}
	cN = 0
	goto D
T:
	bF = 0
	i = bF
	j = f
	k = bF
	l = 1060
	goto a
aA:
	h = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if h != 0 {
		goto aE
	}
	goto T
P:
	*(*int32)(unsafe.Add(a, uint32(aU))) = bB + 1
	L = aU
	N = bC
	goto Q
aG:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bz {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bz + 1
aH:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741824 <= bA {
		L = aT
		N = ap
		goto Q
	}
	aU = aT
	bB = bA
	bC = ap
	goto P
O:
	if K < 3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	dD = m.G1
	dE = m.G24
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, dD+94881, b+48)
	a = m.M
	goto T
az:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bv == 2 {
		goto aG
	}
	K = bv
	goto O
aI:
	bw = 0
	if K < bw {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	bx = m.G1
	if K == 1 {
		goto aK
	}
	by = 24961
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx + by
	dH = m.G24
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, bx+48057, b+64)
	a = m.M
aJ:
	i = 0
	j = f
	k = bw
	l = 1060
	goto a
aK:
	by = 95378
	goto aL
aF:
	O = m.T0[aV].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if O == 0 {
		cN = 1
		goto D
	}
	bI = 0
	dL = m.T0[aV].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dM = Fn7203(m, dL, 2)
	a = m.M
	if !(bI <= dM) {
		bJ = 0
		az = bJ
		aA = h
		aB = bJ
		aC = bI
		Y = O
		aD = 1060
		aE = A
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(bK <= 1073741823) {
		c = O
		d = A
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		c = O
		d = A
		goto l
	}
	bM = O
	bN = h
	bO = A
	goto R
aD:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = m.G33
	if aX == dQ {
		goto k
	}
	dR = m.G34
	if aX != dR {
		goto aM
	}
	if c == P {
		S = aq
		goto j
	}
	goto k
aM:
	dS = m.G20
	if aX != dS {
		goto k
	}
	if c == P {
		S = aq
		goto j
	}
	dT = m.Env.PyUnicode_Equal(m, c, P)
	a = m.M
	bU = base.B2i32(dT == 0)
	goto M
ao:
	dU = m.G12
	if q == dU {
		goto U
	}
	dV = m.G11
	if q == dV {
		goto U
	}
	dW = m.G5
	if q != dW {
		goto aN
	}
U:
	dX = m.G12
	aY = base.B2i32(q == dX)
aO:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto V
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	if 0 <= aY {
		bU = aY
		goto M
	}
	i = c
	j = c
	k = d
	l = bR
	goto a
aN:
	dY = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	aY = dY
	goto aO
an:
	d0 = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[324])))
	d1 = m.G5
	if Q != d1 {
		goto aP
	}
	d2 = m.G5
	if c != d2 {
		goto m
	}
	R = 0
n:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto W
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if R == 0 {
		goto h
	}
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		b3 = b0
		goto aQ
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 + 1
	b3 = b2
aQ:
	b4 = 0
	Z = c
	aa = b4
	E = d
	ab = 0
	ac = b4
	ad = b3
	goto f
aR:
	eb = m.Env.PyUnicode_Equal(m, c, Q)
	a = m.M
	R = base.B2i32(eb == 0)
	goto n
m:
	bV = 1061
	r = m.Env.PyObject_RichCompare(m, c, Q, int32(3))
	a = m.M
	if r != 0 {
		goto aS
	}
	i = c
	j = c
	k = d
	l = bV
	goto a
aP:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d3 = m.G33
	if aZ == d3 {
		goto m
	}
	d4 = m.G34
	if aZ != d4 {
		goto aT
	}
	if c != Q {
		goto m
	}
	R = 0
	goto n
aT:
	d5 = m.G20
	if aZ != d5 {
		goto m
	}
	if c != Q {
		goto aR
	}
	R = 0
	goto n
aS:
	d6 = m.G12
	if r == d6 {
		goto X
	}
	d7 = m.G11
	if r == d7 {
		goto X
	}
	d8 = m.G5
	if r != d8 {
		goto aU
	}
X:
	d9 = m.G12
	a0 = base.B2i32(r == d9)
aV:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto Y
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	if 0 <= a0 {
		R = a0
		goto n
	}
	i = c
	j = c
	k = d
	l = bV
	goto a
aU:
	ea = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	a0 = ea
	goto aV
x:
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto Z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	ev = Fn7204(m)
	a = m.M
	if ev != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5
	ew = m.G1
	ex = m.G24
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, ew+48057, b+32)
	a = m.M
aW:
	ay = 0
	cG = 1063
	if B == ay {
		s = c
		t = ay
		u = d
		v = cG
		w = ax
		goto d
	}
	az = c
	aA = ay
	aB = ay
	aC = d
	Y = B
	aD = cG
	aE = ax
	goto s
ah:
	cD = m.G1
	Fn7008(m, cD+44734, 1063, cD+4278)
	a = m.M
	aw = 0
	Z = c
	aa = aw
	E = d
	ab = aw
	ac = aw
	ad = aw
	goto f
L:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	G = cy
	o = cA
	H = cB
	goto i
aj:
	g = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if g != 0 {
		goto aX
	}
	i = c
	j = e
	k = d
	l = 1063
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(a4))) = cp + 1
	U = a4
	V = co
	W = cq
	goto K
aY:
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cl {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cl + 1
aZ:
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cm {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cm + 1
a0:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741824 <= cn {
		U = a3
		V = at
		W = au
		goto K
	}
	a4 = a3
	co = at
	cp = cn
	cq = au
	goto J
I:
	if T < 4 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	ei = m.G1
	ej = m.G24
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ei+94881, b)
	a = m.M
	i = c
	j = e
	k = d
	l = 1063
	goto a
ai:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ch == 3 {
		goto aY
	}
	T = ch
	goto I
a1:
	ci = 1063
	if T < 0 {
		i = c
		j = e
		k = d
		l = ci
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	cj = m.G1
	if T == 1 {
		goto a2
	}
	ck = 24961
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cj + ck
	em = m.G24
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, cj+48057, b+16)
	a = m.M
	i = c
	j = e
	k = d
	l = ci
	goto a
a2:
	ck = 95378
	goto a3
aX:
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		goto aa
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = *(*int32)(unsafe.Add(a, uint32(eq)+112))
	B = m.T0[av].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if B == 0 {
		cv = 0
		a5 = ep + 24961
		a6 = cv
		ax = cv
		goto x
	}
	er = m.G1
	F = m.T0[av].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if F == 0 {
		a5 = er + 95378
		a6 = 1
		ax = 0
		goto x
	}
	es = m.G1
	X = m.T0[av].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if X == 0 {
		a5 = es + 24961
		a6 = 2
		ax = F
		goto x
	}
	et = m.T0[av].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	eu = Fn7203(m, et, 3)
	a = m.M
	if !(0 <= eu) {
		az = c
		aA = X
		aB = g
		aC = d
		Y = B
		aD = 1063
		aE = F
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		G = X
		o = B
		H = F
		goto i
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx
	if cx != 0 {
		G = X
		o = B
		H = F
		goto i
	}
	cy = X
	cz = g
	cA = B
	cB = F
	goto L
am:
	*(*int32)(unsafe.Add(a, uint32(o))) = cC + 1
	Z = c
	aa = G
	E = d
	ab = o
	ac = H
	ad = o
	goto f
ae:
	cR = 95378
	goto af
}
func Fn8429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cu, b, aG, cv, P, aH, aa, aI, ab, aJ, cw, cx, ac, aK, ad, aL int32
	var Q, cy, cz, cA, cB, cC, aM, ae, af, aN, cD, aO, aP, ag, p, q int32
	var cE, cF, cG, cH, aQ, cI, c, cJ, cK, cL, aR, aS, aT, cM, cN, R int32
	var cO, cP, w, ah, aU, aV, aW, aX, cQ, cR, j, aY, aZ, a0, cS, cT int32
	var cU, cV, a1, a2, a3, a4, a5, a6, cW, cX, k, a7, a8, cY, cZ, c0 int32
	var c1, a9, ba, bb, bc, bd, c2, ai, be, c3, c4, l, c5, bf, c6, c7 int32
	var c8, c9, r, aj, da, db, x, bg, bh, ak, bi, bj, bk, bl, dc, al int32
	var bm, dd, de, n, df, bn, dg, dh, di, dj, s, am, dk, dl, y, bo int32
	var bp, an, bq, br, bs, dm, bt, dn, do, dp, dq, z, ao, bu, bv, dr int32
	var bw, ds, dt, du, dv, dw, bx, dx, by, dy, A, dz, bz, bA, d, dA int32
	var bB, ap, dB, dC, dD, dE, B, aq, bC, bD, dF, bE, dG, dH, dI, dJ int32
	var dK, bF, dL, bG, dM, C, dN, bH, D, bI, bJ, dO, ar, bK, dP, dQ int32
	var o, dR, bL, dS, dT, dU, dV, t, as, dW, dX, E, bM, bN, at, bO int32
	var bP, bQ, au, av, aw, bR, dY, bS, dZ, d0, ax, d1, d2, bT, d3, bU int32
	var d4, d5, d6, d7, e, d8, d9, u, ea, F, ay, bV, az, bW, bX, bY int32
	var bZ, G, b0, aA, aB, aC, eb, ec, aD, b1, ed, b2, ee, ef, H, b3 int32
	var S, b4, I, eg, eh, J, ei, ej, K, b5, b6, aE, b7, b8, v, b9 int32
	var ek, ca, cb, aF, T, cc, f, g, cd, L, ce, cf, U, cg, ch, ci int32
	var cj, i, ck, h, V, cl, cm, W, cn, co, N, X, el, em, en, Y int32
	var cp, cq, Z, cr, cs, ct, O int32
	var eo int64
	_, _ = cA, en
	cu = m.G0
	b = cu - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aG = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	eo = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eo
	if l3 == 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
		goto s
	}
	aH = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto t
	case 2:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 11124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 24961
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, Q+94797, b)
	a = m.M
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cr {
		goto p
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cs
	if cs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
p:
	ct = m.G1
	Fn8063(m, ct+11106, 1205, ct+1558)
	a = m.M
	O = 0
h:
	m.G0 = b + 80
	return O
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cp {
		goto g
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cq
	if cq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 11124
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 24961
	el = m.G10
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, X+94797, b+32)
	a = m.M
	goto f
V:
	N = p + 2
	goto d
W:
	N = p + 3
	goto d
i:
	cI = m.G12
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cI == c {
		goto u
	}
	cJ = m.G11
	if c == cJ {
		goto u
	}
	cK = m.G5
	if c != cK {
		goto X
	}
u:
	cL = m.G12
	aS = base.B2i32(c == cL)
Y:
	if aS != 0 {
		goto Z
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	R = 1220
	cO = m.G24
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	w = Fn8056(m, cP, b+68, -2147483647)
	a = m.M
	if w == aT {
		i = R
		goto b
	}
	ah = 0
	Fn8097(m, w, ah, ah, ah)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		i = R
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		i = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	i = R
b:
	ck = m.G1
	Fn8063(m, ck+11106, i, ck+1558)
	a = m.M
	h = 0
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		O = h
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cn {
		O = h
		goto h
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = co
	if co != 0 {
		O = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	O = h
	goto h
v:
	aM = (2 - l2) & 3
	if aM == 0 {
		ag = l2
		goto aa
	}
	ae = l2
	af = b + 56 + l2<<2
	aN = aM
ab:
	cD = *(*int32)(unsafe.Add(a, uint32(af)))
	if cD == 0 {
		N = ae
		goto d
	}
	aO = ae + 1
	aP = aN + -1
	if aP != 0 {
		ae = aO
		af = af + 4
		aN = aP
		goto ab
	}
	ag = aO
aa:
	if uint32(l2+1) < 3 {
		goto i
	}
	p = ag
	q = b + 56 + ag<<2
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(q)))
	if cE == 0 {
		N = p
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cF != 0 {
		goto ad
	}
	N = p + 1
	goto d
S:
	cB = m.G1
	cC = Fn8248(m, l3, aH, b+64, b+56, l2, P, cB+11124)
	a = m.M
	if cC < 0 {
		goto f
	}
	goto v
s:
	if l2 != 2 {
		goto U
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aK + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aL {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aL + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	goto i
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	cw = m.G1
	cx = Fn8248(m, l3, aH, b+64, b+56, l2, P, cw+11124)
	a = m.M
	if cx < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto v
T:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aI {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto t
ad:
	cG = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cG == 0 {
		goto V
	}
	cH = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cH == 0 {
		goto W
	}
	aQ = p + 4
	if aQ != 2 {
		p = aQ
		q = q + 16
		goto ac
	}
	goto i
X:
	aR = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aR {
		aS = aR
		goto Y
	}
	i = 1219
	goto b
Z:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
ai:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, cR, b+64, int32(-2147483647), aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	a0 = 1222
	if j == 0 {
		i = a0
		goto b
	}
	cS = m.G12
	if j == cS {
		goto x
	}
	cT = m.G11
	if j == cT {
		goto x
	}
	cU = m.G5
	if j != cU {
		goto aj
	}
x:
	cV = m.G12
	a2 = base.B2i32(j == cV)
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if a2 == 0 {
		goto al
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 1
am:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, cX, b+64, int32(-2147483647), a6)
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
	if k == 0 {
		i = a0
		goto b
	}
	cY = m.G12
	if k == cY {
		goto A
	}
	cZ = m.G11
	if k == cZ {
		goto A
	}
	c0 = m.G5
	if k != c0 {
		goto an
	}
A:
	c1 = m.G12
	bb = base.B2i32(k == c1)
ao:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if bb != 0 {
		goto ap
	}
al:
	c2 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[330])))
	be = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < be {
		l = ai
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = be + 1
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[330])))
	l = c4
aq:
	c5 = m.G5
	if l == c5 {
		goto ar
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(bf)+84))
	c7 = m.G20
	if bf == c7 {
		goto C
	}
	if c6&268435456 == 0 {
		goto C
	}
ar:
	c8 = m.Env.PyNumber_Remainder(m, l, c)
	a = m.M
	r = c8
as:
	aj = 1224
	if r == 0 {
		f = l
		g = aj
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	da = m.G24
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	x = Fn8056(m, db, b+68, -2147483647)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if x == 0 {
		f = l
		g = aj
		goto a
	}
	ak = 0
	Fn8097(m, x, ak, ak, ak)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		f = l
		g = aj
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	bk = 1224
	if bj != 0 {
		f = l
		g = bk
		goto a
	}
	au = l
	av = bk
	aw = x
E:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	f = au
	g = av
a:
	cd = m.G1
	Fn8063(m, cd+11106, g, cd+1558)
	a = m.M
	L = 0
	if f == L {
		h = L
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		h = L
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		h = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = L
	goto c
F:
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		goto G
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ci
	if ci != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	cj = m.G1
	Fn8063(m, cj+11106, cg, cj+1558)
	a = m.M
	h = 0
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bR = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dY
	bS = b + 68
	dZ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[332])))
	d0 = m.G34
	ax = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	if dZ != ax {
		goto at
	}
	bT = 24
au:
	d3 = m.G34
	bU = *(*int32)(unsafe.Add(a, uint32(d3+bT)))
	if bU == 0 {
		goto H
	}
	d4 = m.G34
	d5 = m.T0[bU].(func(*base.Module, int32, int32, int32, int32) int32)(m, d4, bS, -2147483646, 0)
	a = m.M
	e = d5
av:
	if e != 0 {
		goto aw
	}
	i = 1236
	goto b
ap:
	bl = m.Env.PyObject_Size(m, c)
	a = m.M
	if bl != -1 {
		goto ax
	}
	i = 1227
	goto b
I:
	U = ba
	cg = 1222
	goto F
aj:
	a1 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if a1 < 0 {
		ba = j
		goto I
	}
	a2 = a1
	goto ak
an:
	a9 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= a9 {
		bb = a9
		goto ao
	}
	ba = k
	goto I
C:
	c9 = m.Env.PyUnicode_Format(m, l, c)
	a = m.M
	r = c9
	goto as
ax:
	if bl < 4 {
		goto ay
	}
	dc = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[333])))
	bm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bm {
		n = al
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bm + 1
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[333])))
	n = de
az:
	df = m.G5
	if n == df {
		goto aA
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(bn)+84))
	dh = m.G20
	if bn == dh {
		goto J
	}
	if dg&268435456 == 0 {
		goto J
	}
aA:
	di = m.Env.PyNumber_Remainder(m, n, c)
	a = m.M
	s = di
aB:
	am = 1229
	if s == 0 {
		f = n
		g = am
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	dk = m.G24
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	y = Fn8056(m, dl, b+68, -2147483647)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	if y == 0 {
		f = n
		g = am
		goto a
	}
	an = 0
	Fn8097(m, y, an, an, an)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bq {
		f = n
		g = am
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = br
	bs = 1229
	if br == 0 {
		au = n
		av = bs
		aw = y
		goto E
	}
	f = n
	g = bs
	goto a
ay:
	dm = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[334])))
	if c == bt {
		goto j
	}
	dn = m.G5
	if c == dn {
		goto k
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = m.G20
	if do != dp {
		goto aC
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dq != 1 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = z & 32
	bu = int32(uint32(z)>>2) & 7
	if bu == 1 {
		goto aD
	}
	if bu != 2 {
		goto aE
	}
	if ao == 0 {
		goto aF
	}
	if z&64 != 0 {
		goto aG
	}
	bv = 28
aH:
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(c+bv))))
	A = dr
l:
	if A != 48 {
		goto k
	}
	goto j
J:
	dj = m.Env.PyUnicode_Format(m, n, c)
	a = m.M
	s = dj
	goto aB
k:
	bA = 0
	d = Fn8344(m, c, bA, bA)
	a = m.M
	if d != 0 {
		goto aI
	}
	i = 1232
	goto b
aC:
	dz = m.Env.PyObject_RichCompare(m, c, bt, int32(3))
	a = m.M
	bz = Fn8277(m, dz)
	a = m.M
	if 0 <= bz {
		goto aJ
	}
	i = 1232
	goto b
aE:
	if ao == 0 {
		goto aK
	}
	if z&64 != 0 {
		goto aL
	}
	bx = 28
aM:
	by = c + bx
aN:
	dy = *(*int32)(unsafe.Add(a, uint32(by)))
	A = dy
	goto l
aF:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(dv))))
	A = dw
	goto l
aD:
	if ao == 0 {
		goto aO
	}
	if z&64 != 0 {
		goto aP
	}
	bw = 28
aQ:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(c+bw))))
	A = ds
	goto l
aG:
	bv = 20
	goto aH
aO:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	A = du
	goto l
aP:
	bw = 20
	goto aQ
aK:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	by = dx
	goto aN
aL:
	bx = 20
	goto aM
aJ:
	if bz == 0 {
		goto j
	}
	goto k
aI:
	dA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[334])))
	if d == bB {
		goto L
	}
	ap = 0
	dB = m.G5
	if d == dB {
		D = ap
		goto m
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dD = m.G20
	if dC != dD {
		goto aR
	}
	dE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dE != 1 {
		D = ap
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = B & 32
	bC = int32(uint32(B)>>2) & 7
	if bC == 1 {
		goto aS
	}
	if bC != 2 {
		goto aT
	}
	if aq == 0 {
		goto aU
	}
	if B&64 != 0 {
		goto aV
	}
	bD = 28
aW:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(d+bD))))
	C = dF
n:
	if C == 48 {
		goto L
	}
	D = ap
m:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if D == 0 {
		goto j
	}
	dO = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[335])))
	bK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bK {
		o = ar
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bK + 1
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[335])))
	o = dQ
aX:
	dR = m.G5
	if o == dR {
		goto aY
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(bL)+84))
	dT = m.G20
	if bL == dT {
		goto N
	}
	if dS&268435456 == 0 {
		goto N
	}
aY:
	dU = m.Env.PyNumber_Remainder(m, o, c)
	a = m.M
	t = dU
aZ:
	as = 1234
	if t == 0 {
		f = o
		g = as
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	dW = m.G24
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	E = Fn8056(m, dX, b+68, -2147483647)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	if E == 0 {
		f = o
		g = as
		goto a
	}
	at = 0
	Fn8097(m, E, at, at, at)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		f = o
		g = as
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bP
	bQ = 1234
	if bP != 0 {
		f = o
		g = bQ
		goto a
	}
	au = o
	av = bQ
	aw = E
	goto E
L:
	D = 1
	goto m
aR:
	dN = m.Env.PyObject_RichCompare(m, d, bB, int32(2))
	a = m.M
	bH = Fn8277(m, dN)
	a = m.M
	if 0 <= bH {
		D = bH
		goto m
	}
	U = d
	cg = 1232
	goto F
aT:
	if aq == 0 {
		goto a0
	}
	if B&64 != 0 {
		goto a1
	}
	bF = 28
a2:
	bG = d + bF
a3:
	dM = *(*int32)(unsafe.Add(a, uint32(bG)))
	C = dM
	goto n
aU:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(dJ))))
	C = dK
	goto n
aS:
	if aq == 0 {
		goto a4
	}
	if B&64 != 0 {
		goto a5
	}
	bE = 28
a6:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(d+bE))))
	C = dG
	goto n
aV:
	bD = 20
	goto aW
a4:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	C = dI
	goto n
a5:
	bE = 20
	goto a6
a0:
	dL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bG = dL
	goto a3
a1:
	bF = 20
	goto a2
N:
	dV = m.Env.PyUnicode_Format(m, o, c)
	a = m.M
	t = dV
	goto aZ
H:
	d6 = m.G34
	d7 = m.Env.PyObject_VectorcallDict(m, d6, bS, int32(-2147483646), int32(0))
	a = m.M
	e = d7
	goto av
at:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+85)))
	if d1&8 == 0 {
		goto H
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	bT = d2
	goto au
aw:
	d8 = m.G5
	d9 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[336])))
	if e == d8 {
		goto P
	}
	ea = m.G5
	if u == ea {
		goto P
	}
	if e == u {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if F != ay {
		goto a7
	}
	G = int32(uint32(F) >> 3)
a8:
	if G == 0 {
		goto o
	}
	if G == 1 {
		goto a9
	}
	b0 = G<<2 + 8
	aA = e + b0
	aB = G
	aC = u + b0
ba:
	eb = *(*int32)(unsafe.Add(a, uint32(aA)))
	ec = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = eb - ec
	if uint32(aB) < 2 {
		H = aD
		goto Q
	}
	b1 = -4
	if aD == 0 {
		aA = aA + b1
		aB = aB + -1
		aC = aC + b1
		goto ba
	}
	H = aD
Q:
	if H == 0 {
		goto o
	}
	if F&2 != 0 {
		goto bb
	}
	b3 = H
bc:
	S = b3
r:
	b4 = base.B2i32(0 < S)
bd:
	if b4 == 0 {
		goto o
	}
	I = 1238
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[337])))
	J = m.Env.PyUnicode_Format(m, eh, e)
	a = m.M
	if J == 0 {
		v = I
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	ei = m.G24
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	K = Fn8056(m, ej, b+68, -2147483647)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto R
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
R:
	if K == 0 {
		v = I
		goto e
	}
	aE = 0
	Fn8097(m, K, aE, aE, aE)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b7 {
		v = I
		goto e
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b8
	if b8 != 0 {
		v = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	v = I
e:
	b9 = m.G1
	Fn8063(m, b9+11106, v, b9+1558)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = ek
	T = 0
be:
	if 1073741823 < aF {
		h = T
		goto c
	}
	cc = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		h = T
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = T
	goto c
o:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if ca <= 1073741823 {
		goto bf
	}
	h = e
	goto c
a9:
	ee = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(u)+12))
	H = ee - ef
	goto Q
P:
	ed = m.Env.PyObject_RichCompare(m, e, u, int32(4))
	a = m.M
	b2 = Fn8277(m, ed)
	a = m.M
	if b2 < 0 {
		v = 1237
		goto e
	}
	b4 = b2
	goto bd
a7:
	bV = 3
	az = F & bV
	bW = ay & bV
	if !(uint32(az) <= uint32(bW)) {
		S = -1
		goto r
	}
	if !(uint32(bW) <= uint32(az)) {
		S = 1
		goto r
	}
	bX = 3
	bY = int32(uint32(F) >> (uint(bX) % 32))
	bZ = (bY - int32(uint32(ay)>>(uint(bX)%32))) * (1 - az)
	if bZ != 0 {
		S = bZ
		goto r
	}
	G = bY
	goto a8
bb:
	b3 = 0 - H
	goto bc
bf:
	cb = ca + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	aF = cb
	T = e
	goto be
}
func Fn9473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, cD, b, aE, N, aF, af, aG, ag, aH, ah, aI, cE, cF, ai, aJ int32
	var aj, aK, ak, aL, O, cG, cH, cI, cJ, cK, aM, aN, al, am, cL, an int32
	var ao, v, w, cM, cN, cO, cP, aO, cQ, aP, cR, ap, c, cS, aQ, cT int32
	var cU, o, P, aR, aS, aT, cV, Q, cW, aU, cX, cY, p, aV, cZ, aW int32
	var aX, c0, aY, c1, c2, x, aZ, a0, a1, c3, c4, a2, c5, a3, c6, c7 int32
	var q, a4, a5, a6, f, c8, a7, c9, a8, da, db, g, a9, dc, ba, bb int32
	var dd, B, aq, bc, ar, bd, be, bf, bg, C, bh, as, at, au, de, df int32
	var av, bi, dg, dh, di, dj, aw, dk, dl, D, bj, R, E, bk, bl, bm int32
	var bn, dm, bo, dn, bp, do, dp, h, dq, dr, ds, dt, bq, br, bs, bt int32
	var du, bu, dv, bv, dw, dx, dy, dz, bw, bx, dA, ax, dB, F, by, bz int32
	var dC, dD, dE, bA, j, dF, bB, dG, bC, dH, dI, k, S, bD, dJ, dK int32
	var ay, az, bE, bF, bG, bH, G, y, bI, bJ, dL, dM, T, bK, bL, bM int32
	var bN, bO, bP, dN, bQ, dO, bR, dP, dQ, e, bS, dR, dS, z, aA, bT int32
	var bU, bV, dT, dU, dV, dW, dX, dY, dZ, d0, bW, bX, bY, bZ, d1, A int32
	var l, b0, b1, d2, b2, d3, b3, d4, d5, b4, b5, b6, b7, b8, b9, d6 int32
	var ca, d7, cb, d8, d9, r, ea, cc, cd, ce, cf, cg, U, V, ch, ci int32
	var s, t, u, cj, ck, H, I, W, X, cl, cm, aB, aC, d, cn, n int32
	var i, Y, co, cp, Z, cq, cr, aa, cs, ct, J, ab, eb, ec, ed, ac int32
	var cu, cv, ad, cw, cx, ae, cy, cz, cA, K, L int32
	var ee, ef, eg, eh, cB, cC int64
	var ei float64
	_, _ = cI, ed
	aD = 0
	cD = m.G0
	b = cD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aE = m.G1
	ee = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ef
	if l3 == aD {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto u
	}
	aF = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 64940
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 24961
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, O+94797, b)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cw {
		goto n
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cx
	if cx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cy {
		goto o
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cz
	if cz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	cA = m.G1
	Fn9351(m, cA+64897, 206, cA+3646)
	a = m.M
	K = 0
	L = b
g:
	m.G0 = L + 96
	return K
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cu {
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cv
	if cv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 64940
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 24961
	eb = m.G10
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, ab+94797, b+32)
	a = m.M
	goto e
V:
	J = w + 2
	goto b
W:
	J = w + 3
	goto b
X:
	J = l2 + am
	goto b
h:
	cQ = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[340])))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if aQ == 0 {
		goto Y
	}
	cT = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	o = cT
Z:
	if o != 0 {
		goto aa
	}
	d = 207
a:
	cn = m.G1
	Fn9351(m, cn+64897, d, cn+3646)
	a = m.M
	n = 0
	i = b
i:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+80))
	if Y == 0 {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < co {
		goto p
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp
	if cp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if Z == 0 {
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto q
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if aa == 0 {
		K = n
		L = i
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cs {
		K = n
		L = i
		goto g
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ct
	if ct != 0 {
		K = n
		L = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	K = n
	L = i
	goto g
x:
	aM = 3
	aN = l2 & aM
	if aN == aM {
		ao = l2
		goto ab
	}
	al = b + 80 + l2<<2
	am = 0
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(al)))
	if cL == 0 {
		goto X
	}
	an = am + 1
	if aN^an != 3 {
		al = al + 4
		am = an
		goto ac
	}
	ao = l2 + an
ab:
	if uint32(l2) < 3 {
		goto h
	}
	v = b + 80 + ao<<2
	w = ao
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if cM == 0 {
		J = w
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cN != 0 {
		goto ae
	}
	J = w + 1
	goto b
S:
	cJ = m.G1
	cK = Fn9438(m, l3, aF, b+64, b+80, l2, N, cJ+64940)
	a = m.M
	if cK < 0 {
		goto e
	}
	goto x
u:
	if l2 != 3 {
		goto U
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aK {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aK + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aL {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aL + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	goto h
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	cE = m.G1
	cF = Fn9438(m, l3, aF, b+64, b+80, l2, N, cE+64940)
	a = m.M
	if cF < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto x
w:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	goto v
T:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	goto w
ae:
	cO = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cO == 0 {
		goto V
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cP == 0 {
		goto W
	}
	aO = w + 4
	if aO != 3 {
		v = v + 16
		w = aO
		goto ad
	}
	goto h
Y:
	cU = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	o = cU
	goto Z
aa:
	P = 0
	aR = m.Env.PySequence_Contains(m, o, ap)
	a = m.M
	if P <= aR {
		goto al
	}
	s = o
	t = P
	u = 207
j:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		H = t
		I = u
		goto r
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	if ck != 0 {
		H = t
		I = u
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	H = t
	I = u
r:
	if H == 0 {
		d = I
		goto a
	}
	W = H
	X = I
am:
	cl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cl {
		d = X
		goto a
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cm
	if cm != 0 {
		d = X
		goto a
	}
	aB = W
	aC = X
y:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	d = aC
	goto a
al:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aR != 1 {
		goto an
	}
	cW = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[340])))
	if Q == 0 {
		goto ao
	}
	cX = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	p = cX
ap:
	if p != 0 {
		goto aq
	}
	d = 208
	goto a
A:
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		d = V
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ci
	if ci == 0 {
		aB = U
		aC = V
		goto y
	}
	d = V
	goto a
c:
	d6 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[340])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if cb == 0 {
		goto ar
	}
	d8 = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	r = d8
as:
	if r != 0 {
		goto at
	}
	d = 218
	goto a
an:
	c0 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[341])))
	if Q == 0 {
		goto au
	}
	c1 = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	x = c1
av:
	aZ = 209
	if x == 0 {
		d = aZ
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	c3 = m.G5
	if x == c3 {
		goto c
	}
	c4 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[340])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a3 == 0 {
		goto aw
	}
	c6 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, a2)
	a = m.M
	q = c6
ax:
	if q == 0 {
		d = aZ
		goto a
	}
	a4 = m.Env.PyObject_Size(m, q)
	a = m.M
	if a4 != -1 {
		goto ay
	}
	s = q
	t = P
	u = 209
	goto j
ao:
	cY = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	p = cY
	goto ap
aq:
	aV = 0
	cZ = m.Env.PyObject_DelItem(m, p, ap)
	a = m.M
	if !(aV <= cZ) {
		s = p
		t = aV
		u = 208
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
au:
	c2 = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	x = c2
	goto av
aw:
	c7 = m.Env.PyObject_GetAttr(m, c, a2)
	a = m.M
	q = c7
	goto ax
ay:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	f = m.Env.PyLong_FromSsize_t(m, a4)
	a = m.M
	if f == 0 {
		d = 209
		goto a
	}
	c8 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[341])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if a8 == 0 {
		goto az
	}
	da = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, a7)
	a = m.M
	g = da
aA:
	a9 = 209
	if g == 0 {
		s = f
		t = P
		u = a9
		goto j
	}
	dc = m.G5
	if f == dc {
		goto D
	}
	ba = 1
	if f == g {
		E = ba
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dd = m.G34
	if bb != dd {
		goto aB
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if B != aq {
		goto aC
	}
	C = int32(uint32(B) >> 3)
aD:
	if C == 0 {
		E = ba
		goto k
	}
	if C == 1 {
		goto aE
	}
	bh = C<<2 + 8
	as = C
	at = f + bh
	au = g + bh
aF:
	de = *(*int32)(unsafe.Add(a, uint32(at)))
	df = *(*int32)(unsafe.Add(a, uint32(au)))
	av = de - df
	if uint32(as) < 2 {
		D = av
		goto E
	}
	bi = -4
	if av == 0 {
		as = as + -1
		at = at + bi
		au = au + bi
		goto aF
	}
	D = av
E:
	if D != 0 {
		goto aG
	}
	E = 1
k:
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
	if E == 0 {
		goto c
	}
	dm = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[342])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bp == 0 {
		goto aH
	}
	do = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, c, bo)
	a = m.M
	h = do
aI:
	if h != 0 {
		goto aJ
	}
	d = 210
	goto a
az:
	db = m.Env.PyObject_GetAttr(m, c, a7)
	a = m.M
	g = db
	goto aA
l:
	E = int32(uint32(R^-1) >> 31)
	goto k
aE:
	dk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	D = dk - dl
	goto E
H:
	if 0 <= aw {
		E = aw
		goto k
	}
	s = f
	t = g
	u = a9
	goto j
D:
	di = m.Env.PyObject_RichCompare(m, f, g, int32(5))
	a = m.M
	dj = Fn9452(m, di)
	a = m.M
	aw = dj
	goto H
aB:
	dg = m.G33
	if bb != dg {
		goto D
	}
	dh = Fn9474(m, f, g)
	a = m.M
	aw = dh
	goto H
aC:
	bc = 3
	ar = B & bc
	bd = aq & bc
	if !(uint32(ar) <= uint32(bd)) {
		R = -1
		goto l
	}
	if !(uint32(bd) <= uint32(ar)) {
		R = 1
		goto l
	}
	be = 3
	bf = int32(uint32(B) >> (uint(be) % 32))
	bg = (bf - int32(uint32(aq)>>(uint(be)%32))) * (1 - ar)
	if bg != 0 {
		R = bg
		goto l
	}
	C = bf
	goto aD
aG:
	if B&2 != 0 {
		goto aK
	}
	bj = D
aL:
	R = bj
	goto l
aK:
	bj = 0 - D
	goto aL
aH:
	dp = m.Env.PyObject_GetAttr(m, c, bo)
	a = m.M
	h = dp
	goto aI
aJ:
	dq = m.G12
	if h == dq {
		goto I
	}
	dr = m.G11
	if h == dr {
		goto I
	}
	ds = m.G5
	if h != ds {
		goto aM
	}
I:
	dt = m.G12
	br = base.B2i32(h == dt)
aN:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto J
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if br != 0 {
		goto m
	}
	du = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[342])))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dv)+76))
	if bv == 0 {
		goto aO
	}
	dw = m.G12
	dx = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, dw)
	a = m.M
	bw = dx
aP:
	if 0 <= bw {
		goto aQ
	}
	d = 211
	goto a
aM:
	bq = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bq {
		br = bq
		goto aN
	}
	H = h
	I = 210
	goto r
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto K
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	d2 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[343])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(d3)+76))
	if b3 == 0 {
		goto aR
	}
	d4 = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, c, b2, l)
	a = m.M
	b4 = d4
aS:
	if 0 <= b4 {
		goto aT
	}
	U = l
	V = 215
	goto A
d:
	if A != 0 {
		l = A
		goto s
	}
	W = e
	X = 215
	goto am
aU:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bU != 0 {
		goto aV
	}
	bZ = bY
aW:
	d1 = m.Env.PyLong_FromLong(m, bZ+1)
	a = m.M
	A = d1
	goto d
aX:
	if S <= 1073741823 {
		goto aY
	}
	d = 212
	goto a
m:
	dN = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[343])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bR == 0 {
		goto aZ
	}
	dP = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	e = dP
a0:
	if e != 0 {
		goto a1
	}
	d = 215
	goto a
aO:
	dy = m.G12
	dz = m.Env.PyObject_SetAttr(m, c, bu, dy)
	a = m.M
	bw = dz
	goto aP
aQ:
	bx = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[344])))
	ax = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[345])))
	dB = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dA, ax, dB)
	a = m.M
	if F == 0 {
		goto a2
	}
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		j = F
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = by + 1
	j = F
L:
	dF = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[346])))
	dG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bC == 0 {
		goto a3
	}
	dH = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, j, bB)
	a = m.M
	k = dH
a4:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto aX
	}
	if 1073741823 < S {
		goto M
	}
	bD = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	dJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dK = m.G21
	if dJ == dK {
		goto a5
	}
	G = k
	y = 0
	bI = b + 68
	bJ = -2147483647
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dM
	T = Fn9344(m, G, bI, bJ)
	a = m.M
	if y == 0 {
		goto t
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bK {
		goto t
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bL
	if bL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bM {
		goto N
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bN
	if bN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	if T != 0 {
		goto a7
	}
	d = 212
	goto a
a2:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto O
	}
	dC = m.G15
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bz, dD)
	a = m.M
	if dE != 0 {
		goto a8
	}
	d = 212
	goto a
O:
	bA = Fn9354(m, ax)
	a = m.M
	if bA != 0 {
		j = bA
		goto L
	}
	d = 212
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
a3:
	dI = m.Env.PyObject_GetAttr(m, j, bB)
	a = m.M
	k = dI
	goto a4
a5:
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bE {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bE + 1
a9:
	bF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bF {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bF + 1
ba:
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto P
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	G = ay
	y = az
	bI = b + 64
	bJ = 2
	goto a6
a7:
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
	goto m
aZ:
	dQ = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	e = dQ
	goto a0
a1:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dR = m.G34
	dS = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[348])))
	if bS != dR {
		goto bb
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aA&1 == 0 {
		goto bc
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		l = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bT + 1
	l = z
	goto s
bb:
	dY = m.G33
	if bS != dY {
		goto bd
	}
	ei = *(*float64)(unsafe.Add(a, uint32(e)+8))
	dZ = m.Env.PyFloat_FromDouble(m, base.F64_add(ei, float64(1)))
	a = m.M
	A = dZ
	goto d
bc:
	bU = aA & 2
	bV = int32(uint32(aA) >> 3)
	if bV == 1 {
		goto aU
	}
	if bV != 2 {
		goto be
	}
	eg = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	eh = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	cB = eg<<30 | eh
	if bU != 0 {
		goto bf
	}
	cC = cB
bg:
	dT = m.Env.PyLong_FromLongLong(m, cC+1)
	a = m.M
	A = dT
	goto d
be:
	dU = m.G34
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+48))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, e, z)
	a = m.M
	A = dX
	goto d
bf:
	cC = 0 - cB
	goto bg
bd:
	d0 = m.Env.PyNumber_InPlaceAdd(m, e, z)
	a = m.M
	A = d0
	goto d
aY:
	bW = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	bX = 212
	if bW != 0 {
		d = bX
		goto a
	}
	aB = j
	aC = bX
	goto y
aV:
	bZ = 0 - bY
	goto aW
aR:
	d5 = m.Env.PyObject_SetAttr(m, c, b2, l)
	a = m.M
	b4 = d5
	goto aS
aT:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto Q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	b7 = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < b8 {
		n = b7
		i = b
		goto i
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8 + 1
	n = b9
	i = b
	goto i
ar:
	d9 = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	r = d9
	goto as
at:
	ea = m.Env.PyObject_SetItem(m, r, ap, cR)
	a = m.M
	if !(0 <= ea) {
		U = r
		V = 218
		goto A
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		goto R
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	ce = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < cf {
		n = ce
		i = b
		goto i
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = cf + 1
	n = cg
	i = b
	goto i
}
