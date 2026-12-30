//go:build !arm64 && !amd64

package p104

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p103"
	"unsafe"
)

func Fn713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, bO, b, K, s, L, an, N, ao, O, ap, P, aq, Q, ar, bP int32
	var bQ, R, as, S, T, U, at, au, av, V, W, bR, aw, ax, bS, bT int32
	var X, ay, Y, az, bU, aA, bV, bW, aB, bX, aC, bY, aD, t, aE, bZ int32
	var aF, b0, aG, u, aH, b1, aI, b2, aJ, v, aK, Z, aa, aL, b3, aM int32
	var aN, ab, g, h, b4, b5, b6, b7, aO, ac, w, aP, aQ, x, aR, aS int32
	var aT, y, aU, ad, ae, af, ag, aV, ah, aW, b8, aX, b9, aY, ai, ca int32
	var aZ, cb, a0, aj, cc, a1, cd, a2, j, k, l, a3, ce, cf, ak, cg int32
	var n, a4, o, ch, a5, a6, ci, cj, ck, a7, cl, cm, cn, a8, d, co int32
	var cp, al, am, a9, ba, bb, bc, e, c, bd, be, cq, f, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, p, z, bs, bt, A, bu int32
	var bv, B, bw, bx, C, by, bz, D, bA, bB, q, E, cr, cs, ct, F int32
	var bC, bD, G, bE, bF, H, bG, bH, I, bI, bJ, J, bK, bL, bM, r int32
	var bN, cu, cv, cw int64
	_, _, _ = ch, ck, ct
	i = 0
	bO = m.G0
	b = bO - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	K = m.G1
	cu = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	if l3 == i {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 42603
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	ch = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto H
	}
	a5 = o + 6388
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	if l2 < 2 {
		goto J
	}
	a6 = 5
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, o+122245, b)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bE {
		goto g
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto h
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bI {
		goto i
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bJ
	if bJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bL
	if bL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	bM = m.G1
	Fn646(m, bM+42460, 420, bM+3939)
	a = m.M
	r = 0
f:
	m.G0 = b + 128
	return r
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 42603
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27185
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, E+122245, b+32)
	a = m.M
	goto d
L:
	q = h + 2
	goto b
M:
	q = h + 3
	goto b
x:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto m
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < by {
		goto n
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bz
	if bz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		r = p
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bA {
		r = p
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	if bB != 0 {
		r = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	r = p
	goto f
a:
	br = m.G1
	Fn646(m, br+42460, 429, br+3939)
	a = m.M
	p = 0
	goto x
o:
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = m.G27
	if co == cp {
		goto N
	}
	e = d
	c = 0
	bd = b + 64 | 4
	be = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cq = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[3])))
	if f == 0 {
		goto P
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bf + 1
Q:
	bg = m.Env.PyObject_Vectorcall(m, e, bd, be, f)
	a = m.M
	if c == 0 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto y
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto z
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if bg == 0 {
		goto a
	}
	p = bg
	goto x
R:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto S
	}
	cl = m.G13
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, a7, cm)
	a = m.M
	if cn == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	a8 = Fn648(m, ak)
	a = m.M
	if a8 == 0 {
		goto a
	}
	d = a8
	goto o
c:
	a3 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cf = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[4])))
	ak = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[5])))
	cg = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, cf, ak, cg)
	a = m.M
	if n == 0 {
		goto R
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		d = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a4 + 1
	d = n
	goto o
r:
	ac = 0
	switch l2 + -2 {
	case 0:
		ad = i
		ae = ac
		af = ac
		goto A
	case 1:
		aS = ac
		aT = i
		goto B
	case 2:
		aQ = i
		goto C
	case 3:
		goto T
	default:
		goto G
	}
s:
	bP = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+87)))
	if bQ&4 == 0 {
		goto U
	}
	R = l2 << 2
	as = l1 + R
	S = b + 64 + R
	T = 0
V:
	U = T << 2
	at = *(*int32)(unsafe.Add(a, uint32(l3+16+U)))
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if au == 0 {
		goto W
	}
	av = au
	V = S + 4
	W = b + 96 + R
X:
	bR = *(*int32)(unsafe.Add(a, uint32(av)))
	if bR == at {
		goto Y
	}
	aw = 4
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if ax != 0 {
		av = ax
		V = V + aw
		W = W + aw
		goto X
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bS = m.G1
	bT = Fn693(m, at, b+64, S, b+124, bS+42603)
	a = m.M
	switch bT + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto Z
	}
D:
	aA = T + 1
	if aA != s {
		T = aA
		goto V
	}
aa:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aB != 0 {
		t = aB
		goto ab
	}
	bX = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aC {
		goto ac
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aC + 1
ac:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	t = aD
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aE != 0 {
		u = aE
		goto ad
	}
	bZ = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aF {
		goto ae
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aF + 1
ae:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	u = aG
ad:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aH != 0 {
		v = aH
		goto af
	}
	b1 = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aI {
		goto ag
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = aI + 1
ag:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	v = aJ
af:
	if 1 < l2 {
		j = v
		k = t
		l = u
		goto c
	}
	aK = (2 - l2) & 3
	if aK == 0 {
		ab = l2
		goto ah
	}
	Z = b + 96 + l2<<2
	aa = l2
	aL = aK
ai:
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if b3 == 0 {
		q = aa
		goto b
	}
	aM = aa + 1
	aN = aL + -1
	if aN != 0 {
		Z = Z + 4
		aa = aM
		aL = aN
		goto ai
	}
	ab = aM
ah:
	if uint32(l2+1) < 3 {
		j = v
		k = t
		l = u
		goto c
	}
	g = b + 96 + ab<<2
	h = ab
aj:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b4 == 0 {
		q = h
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if b5 != 0 {
		goto ak
	}
	q = h + 1
	goto b
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto s
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto t
v:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto u
w:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto v
F:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < an {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = an + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto w
U:
	bV = m.G1
	bW = Fn694(m, l3, b+64, b+96, l2, s, bV+42603, 1)
	a = m.M
	if bW < 0 {
		goto d
	}
	goto aa
Z:
	Y = *(*int32)(unsafe.Add(a, uint32(as+U)))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
aq:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bU<<2))) = Y
	goto D
Y:
	X = *(*int32)(unsafe.Add(a, uint32(as+U)))
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ay {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ay + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	goto D
ak:
	b6 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if b6 == 0 {
		goto L
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if b7 == 0 {
		goto M
	}
	aO = h + 4
	if aO != 2 {
		g = g + 16
		h = aO
		goto aj
	}
	j = v
	k = t
	l = u
	goto c
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aV {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aV + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aW {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aW + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	if ae != 0 {
		ai = ae
		goto au
	}
	b8 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aX {
		goto av
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = aX + 1
av:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	ai = aY
au:
	if af != 0 {
		aj = af
		goto aw
	}
	ca = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aZ {
		goto ax
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = aZ + 1
ax:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	aj = a0
aw:
	if ad != 0 {
		j = ad
		k = ai
		l = aj
		goto c
	}
	cc = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < a1 {
		goto ay
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = a1 + 1
ay:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
	j = a2
	k = ai
	l = aj
	goto c
B:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aU + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	ad = aT
	ae = y
	af = aS
	goto A
C:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	aS = x
	aT = aQ
	goto B
T:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aP + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	aQ = w
	goto C
H:
	a5 = o + 6849
	goto I
J:
	a6 = 2
	goto K
N:
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a9 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ba {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ba + 1
aD:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	e = al
	c = am
	bd = b + 64
	be = 2
	goto O
P:
	if c == 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, bP, b, N, O, P, am, Q, an, R, ao, S, ap, T, aq, bQ int32
	var ar, bR, as, bS, at, bT, au, U, av, bU, aw, bV, ax, V, ay, bW int32
	var az, bX, aA, W, aB, bY, aC, bZ, aD, X, b0, p, b1, b2, b3, q int32
	var aE, aF, h, r, aG, aH, s, aI, aJ, aK, t, aL, aM, aN, aO, u int32
	var aP, Y, Z, aa, ab, ac, aQ, b4, aR, b5, aS, ad, b6, aT, b7, aU int32
	var ae, b8, aV, b9, aW, af, ca, aX, cb, aY, v, w, e, x, cc, aZ int32
	var cd, a0, ce, ag, cf, k, a1, i, cg, a2, a3, a4, ch, ci, cj, y int32
	var a5, a6, z, a7, a8, A, a9, ba, B, bb, bc, bd, be, ck, cl, cm int32
	var cn, co, bf, d, cp, cq, ah, ai, bg, bh, bi, bj, j, l, bk, bl int32
	var bm, C, bn, bo, bp, bq, cr, cs, br, ct, bs, cu, c, aj, bt, ak int32
	var cv, f, bu, cw, cx, bv, bw, bx, by, bz, al, bA, D, E, F, bB int32
	var G, n, bC, bD, H, bE, bF, I, bG, bH, J, bI, bJ, K, bK, bL int32
	var L, bM, bN, o int32
	var bO, cy, cz, cA int64
	_, _, _ = b3, cg, cj
	g = 0
	bP = m.G0
	b = bP - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	N = m.G1
	cy = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cA
	if l3 == g {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto g
	}
	if O == 0 {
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
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 42603
	cg = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	a2 = i + 6388
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	if l2 < 1 {
		goto M
	}
	a3 = 5
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	if l2 < 1 {
		goto O
	}
	a4 = i + 27185
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, i+122245, b)
	a = m.M
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	bd = m.G1
	Fn646(m, bd+42574, 497, bd+3939)
	a = m.M
	o = 0
b:
	m.G0 = b + 128
	return o
x:
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bC {
		goto y
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bD
	if bD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bG {
		goto m
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bH
	if bH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bI {
		goto n
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ
	if bJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bK {
		goto o
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bL
	if bL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == 0 {
		o = n
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bM {
		o = n
		goto b
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bN
	if bN != 0 {
		o = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	o = n
	goto b
c:
	bB = m.G1
	Fn646(m, bB+42574, F, bB+3939)
	a = m.M
	G = E
	n = 0
	goto x
d:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		ak = aj
		goto Q
	}
	bt = aj + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	ak = bt
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cv = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[3])))
	if f == 0 {
		goto R
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bu + 1
S:
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[9])))
	bv = m.Env.PyObject_VectorcallMethod(m, cx, b+64, int32(-2147483646), f)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto z
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto A
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if bv == 0 {
		goto T
	}
	G = c
	n = bv
	goto x
p:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cq = m.G27
	if cp == cq {
		goto U
	}
	j = 0
	l = d
	bk = b + 68
	bl = -2147483648
V:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	C = Fn639(m, l, bk, bl)
	a = m.M
	if j == bm {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto B
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	cr = m.G5
	if C != 0 {
		goto W
	}
	E = cr
	F = 512
	goto c
X:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto C
	}
	ck = m.G13
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.G5
	cn = m.Env.PyErr_GivenExceptionMatches(m, be, cl)
	a = m.M
	if cn != 0 {
		goto Y
	}
	E = cm
	F = 512
	goto c
e:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ + 1
Z:
	cd = m.G5
	if e != cd {
		c = e
		goto d
	}
	a0 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[4])))
	ag = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[10])))
	cf = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ce, ag, cf)
	a = m.M
	if k == 0 {
		goto X
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		d = k
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a1 + 1
	d = k
	goto p
r:
	h = 0
	switch l2 + -1 {
	case 0:
		Y = h
		Z = g
		aa = h
		ab = h
		goto D
	case 1:
		aM = g
		aN = h
		aO = h
		goto E
	case 2:
		aJ = g
		aK = h
		goto F
	case 3:
		aH = g
		goto G
	case 4:
		goto aa
	default:
		goto J
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
s:
	bQ = m.G1
	ar = 0
	bR = Fn692(m, l3, l1+l2<<2, b+64, b+96, l2, O, bQ+42603, ar)
	a = m.M
	if bR < ar {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if as != 0 {
		U = as
		goto ab
	}
	bS = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < at {
		goto ac
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = at + 1
ac:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	U = au
ab:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av != 0 {
		V = av
		goto ad
	}
	bU = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aw {
		goto ae
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = aw + 1
ae:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	V = ax
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay != 0 {
		W = ay
		goto af
	}
	bW = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < az {
		goto ag
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = az + 1
ag:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	W = aA
af:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB != 0 {
		X = aB
		goto ah
	}
	bY = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aC {
		goto ai
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aC + 1
ai:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	X = aD
ah:
	if l2 != 0 {
		v = U
		w = X
		e = V
		x = W
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b0 != 0 {
		v = U
		w = X
		e = V
		x = W
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 42603
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 122704
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, p+122245, b+32)
	a = m.M
	goto g
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	goto s
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	goto u
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	goto v
I:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	goto w
D:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	if Y != 0 {
		ad = Y
		goto ap
	}
	b4 = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aR {
		goto aq
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = aR + 1
aq:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	ad = aS
ap:
	if aa != 0 {
		ae = aa
		goto ar
	}
	b6 = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aT {
		goto as
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = aT + 1
as:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	ae = aU
ar:
	if ab != 0 {
		af = ab
		goto at
	}
	b8 = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aV {
		goto au
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = aV + 1
au:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	af = aW
at:
	if Z != 0 {
		v = ad
		w = Z
		e = ae
		x = af
		goto e
	}
	ca = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aX {
		goto av
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = aX + 1
av:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY
	v = ad
	w = aY
	e = ae
	x = af
	goto e
E:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aP + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	Y = u
	Z = aM
	aa = aO
	ab = aN
	goto D
F:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aL + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	aM = aJ
	aN = aK
	aO = t
	goto E
G:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aI + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	aJ = aH
	aK = s
	goto F
aa:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aG + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	aH = r
	goto G
K:
	a2 = i + 6849
	goto L
M:
	a3 = 1
	goto N
O:
	a4 = i + 122704
	goto P
C:
	co = m.G5
	bf = Fn648(m, ag)
	a = m.M
	if bf != 0 {
		d = bf
		goto p
	}
	E = co
	F = 512
	goto c
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
U:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bg + 1
aA:
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bh + 1
aB:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	j = ai
	l = ah
	bk = b + 64
	bl = 1
	goto V
W:
	cs = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < br {
		c = C
		goto d
	}
	ct = m.G5
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = bs
	if bs != 0 {
		c = C
		goto d
	}
	cu = m.G5
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	c = C
	goto d
f:
	E = c
	F = D
	goto c
R:
	al = 513
	if 1073741823 < ak {
		D = al
		goto f
	}
	bA = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		D = al
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = al
	goto f
T:
	D = 513
	goto f
}
func Fn802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, bJ, b, H, r, I, ak, J, al, K, am, L, an, N, ao, bK int32
	var bL, O, ap, P, Q, R, aq, ar, as, S, T, bM, at, au, bN, bO int32
	var U, av, V, aw, bP, ax, bQ, bR, ay, bS, az, bT, aA, s, aB, bU int32
	var aC, bV, aD, t, bW, bX, aE, bY, bZ, aF, W, X, aG, b0, aH, aI int32
	var Y, g, h, b1, b2, b3, b4, aJ, Z, aa, aK, aL, u, aM, aN, aO int32
	var v, aP, ab, aQ, ac, ad, aR, ae, aS, b5, aT, b6, aU, af, b7, aV int32
	var b8, aW, ag, b9, aX, ca, cb, i, j, aY, cc, cd, ah, ce, k, aZ int32
	var l, cf, a0, a1, cg, ch, ci, a2, cj, ck, cl, a3, d, cm, cn, ai int32
	var aj, a4, a5, a6, a7, e, c, a8, a9, co, f, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, n, w, bn, bo, x, bp, bq, y int32
	var br, bs, z, bt, bu, A, bv, bw, o, B, cp, cq, cr, C, bx, by int32
	var D, bz, bA, E, bB, bC, F, bD, bE, G, bF, bG, bH, p int32
	var bI, cs, ct, cu int64
	_, _, _ = cf, ci, cr
	q = 0
	bJ = m.G0
	b = bJ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	H = m.G1
	cs = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cu
	if l3 == q {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 40702
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27185
	cf = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto H
	}
	a0 = l + 6388
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	if l2 < 2 {
		goto J
	}
	a1 = 5
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, l+122245, b)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bB {
		goto h
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bC
	if bC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bF {
		goto j
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bG
	if bG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	bH = m.G1
	Fn750(m, bH+40554, 142, bH+3987)
	a = m.M
	p = 0
f:
	m.G0 = b + 128
	return p
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 40702
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27185
	cp = m.G10
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, B+122245, b+32)
	a = m.M
	goto d
L:
	o = h + 2
	goto b
M:
	o = h + 3
	goto b
x:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bn {
		goto k
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bo
	if bo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		p = n
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bv {
		p = n
		goto f
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bw
	if bw != 0 {
		p = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = n
	goto f
a:
	bm = m.G1
	Fn750(m, bm+40554, 151, bm+3987)
	a = m.M
	n = 0
	goto x
o:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = m.G27
	if cm == cn {
		goto N
	}
	e = d
	c = 0
	a8 = -2147483647
	a9 = b + 64 | 4
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	co = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[14])))
	if f == 0 {
		goto P
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ba + 1
Q:
	bb = m.Env.PyObject_Vectorcall(m, e, a9, a8, f)
	a = m.M
	if c == 0 {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto y
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto z
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if bb == 0 {
		goto a
	}
	n = bb
	goto x
R:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto S
	}
	cj = m.G13
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, a2, ck)
	a = m.M
	if cl == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	a3 = Fn752(m, ah)
	a = m.M
	if a3 == 0 {
		goto a
	}
	d = a3
	goto o
c:
	aY = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cd = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[15])))
	ah = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[16])))
	ce = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, cd, ah, ce)
	a = m.M
	if k == 0 {
		goto R
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		d = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ + 1
	d = k
	goto o
r:
	Z = 1
	switch l2 + -2 {
	case 0:
		ab = q
		aQ = Z
		ac = 0
		goto A
	case 1:
		aN = q
		aO = Z
		goto B
	case 2:
		aL = Z
		goto C
	case 3:
		goto T
	default:
		goto G
	}
s:
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+87)))
	if bL&4 == 0 {
		goto U
	}
	O = l2 << 2
	ap = l1 + O
	P = b + 64 + O
	Q = 0
V:
	R = Q << 2
	aq = *(*int32)(unsafe.Add(a, uint32(l3+16+R)))
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if ar == 0 {
		goto W
	}
	as = ar
	S = P + 4
	T = b + 96 + O
X:
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	if bM == aq {
		goto Y
	}
	at = 4
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if au != 0 {
		as = au
		S = S + at
		T = T + at
		goto X
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bN = m.G1
	bO = Fn797(m, aq, b+64, P, b+124, bN+40702)
	a = m.M
	switch bO + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto Z
	}
D:
	ax = Q + 1
	if ax != r {
		Q = ax
		goto V
	}
aa:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay != 0 {
		s = ay
		goto ab
	}
	bS = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < az {
		goto ac
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = az + 1
ac:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	s = aA
ab:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aB != 0 {
		t = aB
		goto ad
	}
	bU = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aC {
		goto ae
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = aC + 1
ae:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	t = aD
ad:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bW != 0 {
		goto af
	}
	bX = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aE {
		goto ag
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aE + 1
ag:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bZ
af:
	if 1 < l2 {
		i = t
		j = s
		goto c
	}
	aF = (2 - l2) & 3
	if aF == 0 {
		Y = l2
		goto ah
	}
	W = b + 96 + l2<<2
	X = l2
	aG = aF
ai:
	b0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if b0 == 0 {
		o = X
		goto b
	}
	aH = X + 1
	aI = aG + -1
	if aI != 0 {
		W = W + 4
		X = aH
		aG = aI
		goto ai
	}
	Y = aH
ah:
	if uint32(l2+1) < 3 {
		i = t
		j = s
		goto c
	}
	g = b + 96 + Y<<2
	h = Y
aj:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b1 == 0 {
		o = h
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if b2 != 0 {
		goto ak
	}
	o = h + 1
	goto b
t:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	goto s
u:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < an {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = an + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	goto t
v:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	goto u
w:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	goto v
F:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ak {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ak + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	goto w
U:
	bQ = m.G1
	bR = Fn798(m, l3, b+64, b+96, l2, r, bQ+40702, 1)
	a = m.M
	if bR < 0 {
		goto d
	}
	goto aa
Z:
	V = *(*int32)(unsafe.Add(a, uint32(ap+R)))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
aq:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bP<<2))) = V
	goto D
Y:
	U = *(*int32)(unsafe.Add(a, uint32(ap+R)))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	goto D
ak:
	b3 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if b3 == 0 {
		goto L
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if b4 == 0 {
		goto M
	}
	aJ = h + 4
	if aJ != 2 {
		g = g + 16
		h = aJ
		goto aj
	}
	i = t
	j = s
	goto c
A:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aR {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aR + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aS {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aS + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	if ac != 0 {
		af = ac
		goto au
	}
	b5 = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aT {
		goto av
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aT + 1
av:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	af = aU
au:
	if ab != 0 {
		ag = ab
		goto aw
	}
	b7 = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aV {
		goto ax
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = aV + 1
ax:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	ag = aW
aw:
	if aQ == 0 {
		i = ag
		j = af
		goto c
	}
	b9 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aX {
		goto ay
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aX + 1
ay:
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cb
	i = ag
	j = af
	goto c
B:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aP + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	ab = aN
	aQ = aO
	ac = v
	goto A
C:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aM + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	aN = u
	aO = aL
	goto B
T:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aK {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aK + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	aL = 0
	goto C
H:
	a0 = l + 6849
	goto I
J:
	a1 = 2
	goto K
N:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a4 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a4 + 1
aC:
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a5 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5 + 1
aD:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	e = ai
	c = aj
	a8 = 2
	a9 = b + 64
	goto O
P:
	if c == 0 {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, by, b, C, o, D, ag, E, ah, F, ai, G, aj, bz, bA, H int32
	var ak, I, J, K, al, am, an, L, N, bB, ao, ap, bC, bD, O, aq int32
	var P, ar, bE, as, bF, bG, bH, bI, Q, at, bJ, bK, R, au, bL, bM int32
	var av, bN, bO, aw, S, T, ax, bP, ay, az, U, e, f, bQ, bR, bS int32
	var bT, aA, V, W, aB, aC, X, aD, aE, aF, Y, aG, Z, aH, bU, aa int32
	var aI, bV, ab, aJ, bW, aK, bX, bY, i, bZ, aL, aM, b0, b1, b2, aN int32
	var b3, ac, b4, j, aO, aP, b5, b6, b7, aQ, c, b8, aR, b9, aS, ca int32
	var cb, d, p, aT, cc, cd, ad, ae, aU, aV, aW, aX, g, k, aY, aZ int32
	var ce, cf, a0, q, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, h int32
	var r, bc, bd, s, be, bf, t, bg, bh, u, bi, bj, v, bk, bl, l int32
	var w, cg, ch, ci, x, bm, bn, y, bo, bp, z, bq, br, A, bs, bt int32
	var B, bu, bv, bw, n int32
	var bx, cj, ck, cl int64
	_, _, _ = bZ, b2, ci
	af = 0
	by = m.G0
	b = by - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	C = m.G1
	cj = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	if l3 == af {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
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
		goto t
	case 4:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 65147
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27185
	bZ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto F
	}
	aL = i + 6388
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	if l2 < 2 {
		goto H
	}
	aM = 4
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, i+122245, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bq {
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = br
	if br != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	bw = m.G1
	Fn750(m, bw+65109, 498, bw+3987)
	a = m.M
	n = 0
e:
	m.G0 = b + 128
	return n
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 65147
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27185
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, w+122245, b+32)
	a = m.M
	goto c
J:
	l = f + 2
	goto b
K:
	l = f + 3
	goto b
f:
	aN = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[15])))
	ac = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[20])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, b3, ac, b4)
	a = m.M
	if j == 0 {
		goto L
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		c = j
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aO + 1
	c = j
u:
	b8 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[21])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aS == 0 {
		goto M
	}
	ca = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, c, aR)
	a = m.M
	d = ca
N:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto O
	}
	if 1073741823 < p {
		goto v
	}
	aT = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = m.G27
	if cc == cd {
		goto P
	}
	g = 0
	k = d
	aY = b + 68
	aZ = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	a0 = 0
	q = Fn742(m, k, aY, aZ, a0)
	a = m.M
	if g == a0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if q == 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		h = a7
		goto y
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	h = a9
y:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		n = h
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		n = h
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		n = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = h
	goto e
p:
	V = 1
	switch l2 + -2 {
	case 0:
		aE = V
		aF = V
		goto z
	case 1:
		aC = V
		goto A
	case 2:
		goto R
	default:
		goto E
	}
q:
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+87)))
	if bA&4 == 0 {
		goto S
	}
	H = l2 << 2
	ak = l1 + H
	I = b + 64 + H
	J = 0
T:
	K = J << 2
	al = *(*int32)(unsafe.Add(a, uint32(l3+16+K)))
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	if am == 0 {
		goto U
	}
	an = am
	L = I + 4
	N = b + 96 + H
V:
	bB = *(*int32)(unsafe.Add(a, uint32(an)))
	if bB == al {
		goto W
	}
	ao = 4
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if ap != 0 {
		an = ap
		L = L + ao
		N = N + ao
		goto V
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bC = m.G1
	bD = Fn797(m, al, b+64, I, b+124, bC+65147)
	a = m.M
	switch bD + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto X
	}
B:
	as = J + 1
	if as != o {
		J = as
		goto T
	}
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bH != 0 {
		goto Z
	}
	bI = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[23])))
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
Z:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bJ != 0 {
		goto ab
	}
	bK = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[23])))
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
ab:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bL != 0 {
		goto ad
	}
	bM = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < av {
		goto ae
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = av + 1
ae:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
ad:
	if 1 < l2 {
		goto f
	}
	aw = (2 - l2) & 3
	if aw == 0 {
		U = l2
		goto af
	}
	S = b + 96 + l2<<2
	T = l2
	ax = aw
ag:
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if bP == 0 {
		l = T
		goto b
	}
	ay = T + 1
	az = ax + -1
	if az != 0 {
		S = S + 4
		T = ay
		ax = az
		goto ag
	}
	U = ay
af:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = b + 96 + U<<2
	f = U
ah:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bQ == 0 {
		l = f
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bR != 0 {
		goto ai
	}
	l = f + 1
	goto b
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aj {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aj + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	goto q
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto r
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ah {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ah + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto s
D:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ag {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto t
S:
	bF = m.G1
	bG = Fn798(m, l3, b+64, b+96, l2, o, bF+65147, 1)
	a = m.M
	if bG < 0 {
		goto c
	}
	goto Y
X:
	P = *(*int32)(unsafe.Add(a, uint32(ak+K)))
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
an:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bE<<2))) = P
	goto B
W:
	O = *(*int32)(unsafe.Add(a, uint32(ak+K)))
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	goto B
ai:
	bS = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bS == 0 {
		goto J
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bT == 0 {
		goto K
	}
	aA = f + 4
	if aA != 2 {
		e = e + 16
		f = aA
		goto ah
	}
	goto f
z:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aG {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aH {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aH + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	if aE == 0 {
		goto ar
	}
	bU = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[23])))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aI {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
ar:
	if aF == 0 {
		goto at
	}
	bV = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[23])))
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
at:
	bW = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aK {
		goto av
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aK + 1
av:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bY
	goto f
A:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aD {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aD + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	aE = 0
	aF = aC
	goto z
R:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aB {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aB + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	aC = 0
	goto A
F:
	aL = i + 6849
	goto G
H:
	aM = 2
	goto I
a:
	bb = m.G1
	Fn750(m, bb+65109, 515, bb+3987)
	a = m.M
	h = 0
	goto y
L:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto ay
	}
	b5 = m.G13
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aP, b6)
	a = m.M
	if b7 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	aQ = Fn752(m, ac)
	a = m.M
	if aQ == 0 {
		goto a
	}
	c = aQ
	goto u
M:
	cb = m.Env.PyObject_GetAttr(m, c, aR)
	a = m.M
	d = cb
	goto N
O:
	if 1073741823 < p {
		goto a
	}
	ba = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
P:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aU {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aU + 1
az:
	aV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aV {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV + 1
aA:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	g = ae
	k = ad
	aY = b + 64
	aZ = 2
	goto Q
}
func Fn981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, n, bK, T, U, ak, V, al, W, am, X, an, Y, ao, bL int32
	var bM, ap, bN, aq, bO, ar, o, as, bP, p, at, q, au, bQ, r, av int32
	var s, aw, bR, ax, bS, ay, t, bT, Z, bU, g, u, az, aA, v, aB int32
	var aC, aD, w, aE, aa, ab, ac, ad, aF, ae, aG, bV, aH, bW, aI, aJ int32
	var bX, x, aK, aL, bY, y, aM, aN, bZ, aO, b0, aP, j, b1, aQ, aR int32
	var b2, b3, b4, z, k, A, B, e, b5, b6, b7, C, aS, b8, aT, aU int32
	var D, af, b9, ca, cb, aV, aW, cc, cd, c, aX, aY, h, ag, aZ, ah int32
	var ce, f, a0, cf, cg, E, a1, a2, a3, a4, a5, a6, a7, a8, ch, a9 int32
	var ci, ba, cj, ck, bb, bc, bd, be, ai, bf, bg, bh, d, bi, i, F int32
	var bj, bk, G, bl, bm, H, bn, bo, I, bp, bq, J, br, bs, K, bt int32
	var bu, bv, L, cl, cm, cn, N, bw, bx, O, by, bz, P, bA, bB, Q int32
	var bC, bD, R, bE, bF, S, bG, bH, bI, l int32
	var aj, co, cp, cq int64
	_, _, _ = b1, b4, cn
	bJ = m.G0
	b = bJ - 128
	m.G0 = b
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	n = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	co = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	if l3 == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto e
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
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	b1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	aQ = j + 6388
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	if l2 < 2 {
		goto K
	}
	aR = 5
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, j+122245, b)
	a = m.M
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if R == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if S == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	bI = m.G1
	Fn874(m, bI+86401, 194, bI+1234)
	a = m.M
	l = 0
c:
	m.G0 = b + 128
	return l
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if N == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bw {
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bx
	if bx != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 27185
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, L+122245, b+32)
	a = m.M
	goto e
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto M
	}
	b5 = m.G1
	b6 = m.G6
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	m.Env.PyErr_SetString(m, b7, b5+50908)
	a = m.M
	d = 203
a:
	bi = m.G1
	Fn874(m, bi+86401, d, bi+1234)
	a = m.M
	i = 0
w:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto o
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if K == 0 {
		l = i
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		l = i
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	l = i
	goto c
p:
	g = 0
	switch l2 + -2 {
	case 0:
		aa = g
		ab = g
		ac = g
		goto x
	case 1:
		aC = g
		aD = g
		goto y
	case 2:
		aA = g
		goto z
	case 3:
		goto N
	default:
		goto H
	}
q:
	bL = m.G1
	bM = Fn959(m, l3, l1+l2<<2, b+64, b+96, l2, T, bL+92332)
	a = m.M
	if bM < 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap != 0 {
		o = ap
		goto O
	}
	bN = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aq {
		goto P
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aq + 1
P:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	o = ar
O:
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if as != 0 {
		q = as
		goto Q
	}
	bP = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[28])))
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = at + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	q = p
Q:
	au = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if au != 0 {
		s = au
		goto S
	}
	bQ = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[28])))
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = av + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	s = r
S:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aw != 0 {
		t = aw
		goto U
	}
	bR = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ax {
		goto V
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = ax + 1
V:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	t = ay
U:
	if 1 < uint32(l2) {
		z = q
		k = o
		A = s
		B = t
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bT == 0 {
		bv = l2
		goto v
	}
	Z = l2 + 1
	if Z == 2 {
		z = q
		k = o
		A = s
		B = t
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+Z<<2)))
	if bU == 0 {
		bv = Z
		goto v
	}
	z = q
	k = o
	A = s
	B = t
	goto d
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ao + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	goto q
s:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	goto r
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	goto s
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	goto t
G:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	goto u
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	if ab != 0 {
		aJ = ab
		goto ad
	}
	bV = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < aH {
		goto ae
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = aH + 1
ae:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = aI
ad:
	if aa != 0 {
		aL = aa
		goto af
	}
	bX = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[28])))
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aK + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	aL = x
af:
	if ac != 0 {
		aN = ac
		goto ah
	}
	bY = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[28])))
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aM + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	aN = y
ah:
	bZ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aO {
		goto aj
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aO + 1
aj:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	z = aL
	k = aJ
	A = aN
	B = aP
	goto d
y:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aE + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	aa = aD
	ab = w
	ac = aC
	goto x
z:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	aC = aA
	aD = v
	goto y
N:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	aA = u
	goto z
I:
	aQ = j + 6849
	goto J
K:
	aR = 2
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aS + 1
an:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aT = b + 68
	aU = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[29])))
	af = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[30])))
	if af != b9 {
		goto ao
	}
	aV = 24
ap:
	aW = *(*int32)(unsafe.Add(a, uint32(D+aV)))
	if aW == 0 {
		goto A
	}
	cc = m.T0[aW].(func(*base.Module, int32, int32, int32, int32) int32)(m, D, aT, -2147483646, 0)
	a = m.M
	c = cc
aq:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	h = 203
	if c == 0 {
		d = h
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		ah = ag
		goto ar
	}
	aZ = ag + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	ah = aZ
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ce = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[31])))
	if f == 0 {
		goto as
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a0 + 1
at:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[32])))
	E = m.Env.PyObject_VectorcallMethod(m, cg, b+64, int32(-2147483644), f)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if E == 0 {
		d = h
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	ch = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[33])))
	ci = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if ba == 0 {
		goto au
	}
	cj = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, C, a9, k)
	a = m.M
	bb = cj
av:
	if 0 <= bb {
		goto aw
	}
	d = 204
	goto a
A:
	cd = m.Env.PyObject_VectorcallDict(m, D, aT, int32(-2147483646), int32(0))
	a = m.M
	c = cd
	goto aq
ao:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(af)+85)))
	if ca&8 == 0 {
		goto A
	}
	cb = *(*int32)(unsafe.Add(a, uint32(af)+28))
	aV = cb
	goto ap
as:
	if 1073741823 < ah {
		d = h
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		bg = ai
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		d = h
		goto a
	}
	bg = bf
ax:
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		d = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = h
	goto a
au:
	ck = m.Env.PyObject_SetAttr(m, C, a9, k)
	a = m.M
	bb = ck
	goto av
aw:
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		i = bc
		goto w
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	i = be
	goto w
}
func Fn1001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, n, bK, T, U, ak, V, al, W, am, X, an, Y, ao, bL int32
	var bM, ap, bN, o, aq, p, ar, bO, q, as, r, at, bP, au, bQ, av int32
	var s, aw, bR, ax, bS, ay, t, bT, Z, bU, g, u, az, aA, v, aB int32
	var aC, aD, w, aE, aa, ab, ac, ad, aF, ae, aG, bV, x, aH, aI, bW int32
	var y, aJ, aK, bX, aL, bY, aM, aN, bZ, aO, b0, aP, j, b1, aQ, aR int32
	var b2, b3, b4, z, A, k, B, e, b5, b6, b7, C, aS, b8, aT, aU int32
	var D, af, b9, ca, cb, aV, aW, cc, cd, c, aX, aY, h, ag, aZ, ah int32
	var ce, f, a0, cf, cg, E, a1, a2, a3, a4, a5, a6, a7, a8, ch, a9 int32
	var ci, ba, cj, ck, bb, bc, bd, be, ai, bf, bg, bh, d, bi, i, F int32
	var bj, bk, G, bl, bm, H, bn, bo, I, bp, bq, J, br, bs, K, bt int32
	var bu, bv, L, cl, cm, cn, N, bw, bx, O, by, bz, P, bA, bB, Q int32
	var bC, bD, R, bE, bF, S, bG, bH, bI, l int32
	var aj, co, cp, cq int64
	_, _, _ = b1, b4, cn
	bJ = m.G0
	b = bJ - 128
	m.G0 = b
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	n = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	co = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	if l3 == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto e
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
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	b1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	aQ = j + 6388
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	if l2 < 2 {
		goto K
	}
	aR = 5
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, j+122245, b)
	a = m.M
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if R == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if S == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	bI = m.G1
	Fn874(m, bI+90552, 487, bI+1234)
	a = m.M
	l = 0
c:
	m.G0 = b + 128
	return l
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if N == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bw {
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bx
	if bx != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 27185
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, L+122245, b+32)
	a = m.M
	goto e
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto M
	}
	b5 = m.G1
	b6 = m.G6
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	m.Env.PyErr_SetString(m, b7, b5+50908)
	a = m.M
	d = 496
a:
	bi = m.G1
	Fn874(m, bi+90552, d, bi+1234)
	a = m.M
	i = 0
w:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto o
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if K == 0 {
		l = i
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		l = i
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	l = i
	goto c
p:
	g = 0
	switch l2 + -2 {
	case 0:
		aa = g
		ab = g
		ac = g
		goto x
	case 1:
		aC = g
		aD = g
		goto y
	case 2:
		aA = g
		goto z
	case 3:
		goto N
	default:
		goto H
	}
q:
	bL = m.G1
	bM = Fn959(m, l3, l1+l2<<2, b+64, b+96, l2, T, bL+92332)
	a = m.M
	if bM < 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap != 0 {
		p = ap
		goto O
	}
	bN = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[28])))
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aq + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	p = o
O:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar != 0 {
		r = ar
		goto Q
	}
	bO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[28])))
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	r = q
Q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if at != 0 {
		s = at
		goto S
	}
	bP = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < au {
		goto T
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = au + 1
T:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	s = av
S:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aw != 0 {
		t = aw
		goto U
	}
	bR = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ax {
		goto V
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = ax + 1
V:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	t = ay
U:
	if 1 < uint32(l2) {
		z = r
		A = p
		k = s
		B = t
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bT == 0 {
		bv = l2
		goto v
	}
	Z = l2 + 1
	if Z == 2 {
		z = r
		A = p
		k = s
		B = t
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+Z<<2)))
	if bU == 0 {
		bv = Z
		goto v
	}
	z = r
	A = p
	k = s
	B = t
	goto d
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ao + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	goto q
s:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	goto r
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	goto s
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	goto t
G:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	goto u
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	if ab != 0 {
		aI = ab
		goto ad
	}
	bV = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[28])))
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aH + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	aI = x
ad:
	if aa != 0 {
		aK = aa
		goto af
	}
	bW = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[28])))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	aK = y
af:
	if ac != 0 {
		aN = ac
		goto ah
	}
	bX = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aL {
		goto ai
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aL + 1
ai:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = aM
ah:
	bZ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aO {
		goto aj
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aO + 1
aj:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	z = aK
	A = aI
	k = aN
	B = aP
	goto d
y:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aE + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	aa = aD
	ab = w
	ac = aC
	goto x
z:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	aC = aA
	aD = v
	goto y
N:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	aA = u
	goto z
I:
	aQ = j + 6849
	goto J
K:
	aR = 2
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aS + 1
an:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aT = b + 68
	aU = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[29])))
	af = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[30])))
	if af != b9 {
		goto ao
	}
	aV = 24
ap:
	aW = *(*int32)(unsafe.Add(a, uint32(D+aV)))
	if aW == 0 {
		goto A
	}
	cc = m.T0[aW].(func(*base.Module, int32, int32, int32, int32) int32)(m, D, aT, -2147483646, 0)
	a = m.M
	c = cc
aq:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	h = 496
	if c == 0 {
		d = h
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		ah = ag
		goto ar
	}
	aZ = ag + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	ah = aZ
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ce = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[38])))
	if f == 0 {
		goto as
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a0 + 1
at:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[32])))
	E = m.Env.PyObject_VectorcallMethod(m, cg, b+64, int32(-2147483646), f)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if E == 0 {
		d = h
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	ch = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[39])))
	ci = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if ba == 0 {
		goto au
	}
	cj = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, C, a9, k)
	a = m.M
	bb = cj
av:
	if 0 <= bb {
		goto aw
	}
	d = 497
	goto a
A:
	cd = m.Env.PyObject_VectorcallDict(m, D, aT, int32(-2147483646), int32(0))
	a = m.M
	c = cd
	goto aq
ao:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(af)+85)))
	if ca&8 == 0 {
		goto A
	}
	cb = *(*int32)(unsafe.Add(a, uint32(af)+28))
	aV = cb
	goto ap
as:
	if 1073741823 < ah {
		d = h
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		bg = ai
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		d = h
		goto a
	}
	bg = bf
ax:
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		d = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = h
	goto a
au:
	ck = m.Env.PyObject_SetAttr(m, C, a9, k)
	a = m.M
	bb = ck
	goto av
aw:
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		i = bc
		goto w
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	i = be
	goto w
}
func Fn2066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bL, b, bM, W, X, ag, Y, bN, bO, o, I, bP, bQ, bR, J int32
	var ah, x, ai, bS, Z, bT, y, aj, K, bU, bV, bW, ak, al, am, bX int32
	var bY, bZ, an, ao, f, b0, ap, b1, aq, b2, b3, g, ar, as, at, b4 int32
	var b5, h, b6, b7, b8, b9, ca, aa, au, av, aw, ax, ay, cb, L, cc int32
	var e, az, aA, cd, ce, cf, aB, aC, aD, cg, ch, ci, aE, aF, aG, aH int32
	var i, cj, aI, ck, aJ, cl, cm, j, aK, aL, cn, co, ab, ac, aM, aN int32
	var aO, aP, z, s, aQ, aR, aS, aT, aU, aV, aW, k, cp, aX, cq, aY int32
	var cr, cs, d, aZ, a0, a1, a2, ct, ad, cu, A, a3, a4, cv, cw, cx int32
	var a5, l, cy, a6, cz, a7, cA, cB, n, a8, a9, cC, cD, N, B, ba int32
	var bb, bc, bd, cE, be, ae, cF, bf, bg, C, p, D, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, O, P, Q, R, bs, bt, bu, E, F int32
	var G, bv, bw, bx, by, bz, bA, bB, t, u, v, S, T, U, bC, bD int32
	var q, r, bE, bF, bG, bH, c, bI, w, V, bJ, bK, H int32
	var cG int64
	_, _ = bR, bW
	af = 0
	bL = m.G0
	b = bL - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	bM = m.G1
	cG = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	if l3 == af {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto b
	}
	if W == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 60547
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 122704
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, K+122245, b)
	a = m.M
b:
	ao = m.G1
	Fn1979(m, ao+60485, 21, ao+1287)
	a = m.M
	H = 0
c:
	m.G0 = b + 80
	return H
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		H = w
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bJ {
		H = w
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bK
	if bK != 0 {
		H = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	H = w
	goto c
a:
	bI = m.G1
	Fn1979(m, bI+60485, c, bI+1287)
	a = m.M
	w = 0
	goto e
f:
	b0 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[43])))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aq == 0 {
		goto M
	}
	b2 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, f, ap)
	a = m.M
	g = b2
N:
	if g != 0 {
		goto O
	}
	ar = 0
	O = ar
	P = f
	Q = ar
	R = 22
P:
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bs {
		t = O
		u = Q
		v = R
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bt
	if bt == 0 {
		by = O
		bz = P
		bA = Q
		bB = R
		goto o
	}
	t = O
	u = Q
	v = R
d:
	if u == 0 {
		q = t
		r = v
		goto g
	}
	S = t
	T = u
	U = v
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bC {
		q = S
		r = U
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bD
	if bD != 0 {
		q = S
		r = U
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	q = S
	r = U
g:
	if q == 0 {
		c = r
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bE {
		c = r
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bF
	if bF != 0 {
		c = r
		goto a
	}
	bG = q
	bH = r
R:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	c = bH
	goto a
S:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto p
	}
	bX = m.G13
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, am, bY)
	a = m.M
	if bZ != 0 {
		goto T
	}
	c = 22
	goto a
U:
	if o == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
h:
	ai = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[41])))
	Z = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[42])))
	bT = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bS, Z, bT)
	a = m.M
	if y == 0 {
		goto S
	}
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aj {
		f = y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aj + 1
	f = y
	goto f
m:
	if l2 != 1 {
		goto L
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	x = J
	goto h
n:
	Y = 0
	bN = m.G1
	bO = Fn2067(m, l3, l1+l2<<2, b+64, Y, b+60, l2, W, bN+60547, Y)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bO < Y {
		goto U
	}
	if l2 != 0 {
		x = o
		goto h
	}
	if o != 0 {
		x = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 60547
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 122704
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, I+122245, b+32)
	a = m.M
	goto b
K:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	goto n
p:
	an = Fn1982(m, Z)
	a = m.M
	if an != 0 {
		f = an
		goto f
	}
	c = 22
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
M:
	b3 = m.Env.PyObject_GetAttr(m, f, ap)
	a = m.M
	g = b3
	goto N
o:
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	t = by
	u = bA
	v = bB
	goto d
i:
	bv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bv {
		t = 0
		u = F
		v = G
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	bx = 0
	if bw != 0 {
		t = bx
		u = F
		v = G
		goto d
	}
	by = bx
	bz = E
	bA = F
	bB = G
	goto o
q:
	S = bu
	T = d
	U = 26
	goto Q
r:
	bu = 0
	goto q
O:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[44])))
	h = m.Env.PyObject_RichCompare(m, g, b5, int32(5))
	a = m.M
	if h == 0 {
		goto t
	}
	b6 = m.G22
	if h == b6 {
		goto u
	}
	b7 = m.G21
	if h == b7 {
		goto u
	}
	b8 = m.G5
	if h != b8 {
		goto X
	}
u:
	b9 = m.G22
	aa = base.B2i32(h == b9)
Y:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aa < 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	ay = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[41])))
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[45])))
	cc = *(*int32)(unsafe.Add(a, uint32(L)+12))
	e = m.Env.X_PyDict_GetItem_KnownHash(m, cb, L, cc)
	a = m.M
	if aa == 0 {
		goto Z
	}
	if e == 0 {
		goto aa
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		k = e
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = az + 1
	k = e
x:
	cp = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[46])))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aY == 0 {
		goto ab
	}
	cr = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, k, aX)
	a = m.M
	d = cr
ac:
	aZ = 26
	if d != 0 {
		goto ad
	}
	E = k
	F = 0
	G = aZ
	goto i
j:
	cj = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[46])))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aJ == 0 {
		goto ae
	}
	cl = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, i, aI)
	a = m.M
	j = cl
af:
	if j != 0 {
		goto ag
	}
	E = i
	F = 0
	G = 27
	goto i
t:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if aF <= 1073741823 {
		goto ah
	}
	c = 22
	goto a
X:
	ca = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aa = ca
	goto Y
Z:
	if e == 0 {
		goto ai
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		i = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 1
	i = e
	goto j
aa:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto y
	}
	cd = m.G13
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aA, ce)
	a = m.M
	if cf != 0 {
		goto aj
	}
	c = 26
	goto a
y:
	aB = Fn1982(m, L)
	a = m.M
	if aB != 0 {
		k = aB
		goto x
	}
	c = 26
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ai:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto z
	}
	cg = m.G13
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aD, ch)
	a = m.M
	if ci != 0 {
		goto ak
	}
	c = 27
	goto a
z:
	aE = Fn1982(m, L)
	a = m.M
	if aE != 0 {
		i = aE
		goto j
	}
	c = 27
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
ah:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	aH = 22
	if aG != 0 {
		c = aH
		goto a
	}
	bG = g
	bH = aH
	goto R
ae:
	cm = m.Env.PyObject_GetAttr(m, i, aI)
	a = m.M
	j = cm
	goto af
ag:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto A
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	cn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	co = m.G27
	if cn == co {
		goto al
	}
	z = j
	s = 0
	aQ = b + 68
	aR = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aS = Fn1970(m, z, aQ, aR)
	a = m.M
	if s == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	if aS != 0 {
		w = aS
		goto e
	}
	c = 27
	goto a
al:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aM + 1
an:
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN + 1
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	z = ab
	s = ac
	aQ = b + 64
	aR = 2
	goto am
ab:
	cs = m.Env.PyObject_GetAttr(m, k, aX)
	a = m.M
	d = cs
	goto ac
ad:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a0 {
		goto D
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	a2 = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[41])))
	ad = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[47])))
	cu = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ct, ad, cu)
	a = m.M
	if A == 0 {
		goto ap
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		l = A
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a3 + 1
	l = A
E:
	cy = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[48])))
	cz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if a7 == 0 {
		goto aq
	}
	cA = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, l, a6)
	a = m.M
	n = cA
ar:
	if n == 0 {
		E = l
		F = d
		G = aZ
		goto i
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
	cC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = m.G27
	if cC != cD {
		goto as
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ba + 1
at:
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bb {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bb + 1
au:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	cE = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[49])))
	if be == 0 {
		goto av
	}
	bg = b + 64
	C = B
	p = be
	D = N
	bh = 2
aw:
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bi + 1
ax:
	bj = m.Env.PyObject_Vectorcall(m, D, bg, bh, p)
	a = m.M
	if C == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	if bj != 0 {
		w = bj
		goto e
	}
	c = 26
	goto a
ap:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto ay
	}
	cv = m.G13
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, a4, cw)
	a = m.M
	if cx == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	a5 = Fn1982(m, ad)
	a = m.M
	if a5 == 0 {
		goto r
	}
	l = a5
	goto E
aq:
	cB = m.Env.PyObject_GetAttr(m, l, a6)
	a = m.M
	n = cB
	goto ar
av:
	O = n
	P = B
	Q = N
	R = 26
	goto P
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	cF = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[49])))
	if bf == ae {
		bu = n
		goto q
	}
	bg = b + 68
	C = ae
	p = bf
	D = d
	bh = -2147483647
	goto aw
}
func Fn2877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, ah, bm, D, ai, L, aj, N, ak, O, bn, bo, P, al, Q int32
	var am, E, bp, bq, br, R, bs, bt, an, S, T, ao, bu, ap, aq, U int32
	var q, r, bv, bw, bx, by, ar, as, k, f, bz, V, bA, w, at, au int32
	var bB, bC, bD, av, l, W, aw, ax, ay, bE, az, bF, aA, bG, bH, n int32
	var X, bI, aB, bJ, aC, bK, bL, s, aD, aE, aF, aG, bM, F, aH, bN int32
	var aI, bO, aJ, bP, bQ, d, G, bR, aK, bS, aL, bT, bU, c, x, bV int32
	var aM, bW, bX, bY, Y, bZ, b0, b1, aN, b2, b3, b4, aO, b5, y, Z int32
	var b6, aP, aa, aQ, aR, aS, aT, z, aU, ab, ac, ad, b7, b8, ae, aV int32
	var b9, af, ca, cb, cc, aW, cd, ce, cf, cg, ch, aX, ci, cj, aY, ck int32
	var cl, cm, cn, co, aZ, cp, cq, cr, cs, ct, cu, a0, cv, cw, a1, cx int32
	var A, a2, a3, cy, cz, t, a4, e, a5, a6, a7, a8, a9, g, h, i int32
	var ba, ag, bb, o, p, bc, bd, j, H, be, bf, B, I, cA, cB, cC int32
	var J, bg, bh, K, bi, bj, bk, C int32
	var cD int64
	var cE, cF, u, v float64
	_, _ = br, cC
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	cD = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cD
	if l3 == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto f
	}
	if D == 0 {
		goto p
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto q
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 85886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27185
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+122245, b)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	bk = m.G1
	Fn2709(m, bk+85869, 231, bk+4148)
	a = m.M
	C = 0
h:
	m.G0 = b + 80
	return C
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 85886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 27185
	cA = m.G10
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, I+122245, b+32)
	a = m.M
	goto f
E:
	B = q + 2
	goto e
F:
	B = q + 3
	goto e
i:
	as = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[52])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[53])))
	bA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bz, V, bA)
	a = m.M
	if w == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		l = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = at + 1
	l = w
r:
	W = 232
	aw = m.Env.PyObject_IsInstance(m, k, l)
	a = m.M
	if aw != -1 {
		goto H
	}
	g = l
	h = 0
	i = W
d:
	Fn2690(m, g)
	a = m.M
	Fn2690(m, h)
	a = m.M
	ba = m.G1
	Fn2709(m, ba+85869, i, ba+4148)
	a = m.M
	ag = 0
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bb == ag {
		j = ag
		goto j
	}
	o = bb
	p = ag
k:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		j = p
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		j = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = p
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		C = j
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		C = j
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		C = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	C = j
	goto h
s:
	an = (2 - l2) & 3
	if an == 0 {
		U = l2
		goto I
	}
	S = l2
	T = b + 72 + l2<<2
	ao = an
J:
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	if bu == 0 {
		B = S
		goto e
	}
	ap = S + 1
	aq = ao + -1
	if aq != 0 {
		S = ap
		T = T + 4
		ao = aq
		goto J
	}
	U = ap
I:
	if uint32(l2+1) < 3 {
		goto i
	}
	q = U
	r = b + 72 + U<<2
K:
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if bv == 0 {
		B = q
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bw != 0 {
		goto L
	}
	B = q + 1
	goto e
B:
	R = 0
	bs = m.G1
	bt = Fn2835(m, l3, ai, b+56, R, b+72, l2, D, bs+85886, R)
	a = m.M
	if bt < R {
		goto f
	}
	goto s
p:
	if l2 != 2 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto i
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = 0
	bn = m.G1
	bo = Fn2835(m, l3, ai, b+56, O, b+72, l2, D, bn+85886, O)
	a = m.M
	if bo < O {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto s
C:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto q
L:
	bx = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bx == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if by == 0 {
		goto F
	}
	ar = q + 4
	if ar != 2 {
		q = ar
		r = r + 16
		goto K
	}
	goto i
t:
	a9 = 0
	g = a9
	h = a9
	i = 232
	goto d
G:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto Q
	}
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, au, bC)
	a = m.M
	if bD == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	av = Fn2728(m, V)
	a = m.M
	if av == 0 {
		goto t
	}
	l = av
	goto r
H:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if aw == 0 {
		goto v
	}
	bE = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[54])))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aA == 0 {
		goto R
	}
	bG = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, f, az)
	a = m.M
	n = bG
S:
	X = 0
	if n != 0 {
		goto T
	}
	g = X
	h = 0
	i = W
	goto d
U:
	bN = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[55])))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aJ == 0 {
		goto V
	}
	bP = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, f, aI)
	a = m.M
	d = bP
W:
	G = 234
	if d != 0 {
		goto X
	}
	g = X
	h = 0
	i = G
	goto d
v:
	bM = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[56])))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
Y:
	if f != 0 {
		o = f
		p = F
		goto k
	}
	j = F
	goto j
R:
	bH = m.Env.PyObject_GetAttr(m, f, az)
	a = m.M
	n = bH
	goto S
T:
	bI = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[54])))
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aC == 0 {
		goto Z
	}
	bK = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, k, aB)
	a = m.M
	s = bK
aa:
	if s != 0 {
		goto ab
	}
	g = n
	h = 0
	i = W
	goto d
Z:
	bL = m.Env.PyObject_GetAttr(m, k, aB)
	a = m.M
	s = bL
	goto aa
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if n == s {
		goto U
	}
	goto v
V:
	bQ = m.Env.PyObject_GetAttr(m, f, aI)
	a = m.M
	d = bQ
	goto W
X:
	bR = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[55])))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aL == 0 {
		goto ac
	}
	bT = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, k, aK)
	a = m.M
	c = bT
ad:
	if c == 0 {
		g = X
		h = d
		i = G
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G25
	if x != bV {
		goto ae
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G25
	if aM != bW {
		goto af
	}
	cE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cF = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bX = m.G22
	if base.F64_lt(cF, cE) == 0 {
		goto b
	}
	e = bX
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		o = f
		p = e
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		o = f
		p = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = f
	p = e
	goto k
ac:
	bU = m.Env.PyObject_GetAttr(m, k, aK)
	a = m.M
	c = bU
	goto ad
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		e = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a4 + 1
	e = t
	goto a
l:
	cz = m.G21
	t = cz
	goto n
z:
	cy = m.G22
	if a3 < 0 {
		t = cy
		goto n
	}
	goto l
o:
	if A == 0 {
		goto l
	}
	if y&2 != 0 {
		goto ag
	}
	a2 = A
ah:
	a3 = a2
	goto z
b:
	cx = m.G21
	e = cx
	goto a
c:
	a1 = m.Env.PyObject_RichCompare(m, d, c, int32(0))
	a = m.M
	if a1 != 0 {
		e = a1
		goto a
	}
	g = c
	h = d
	i = G
	goto d
ae:
	b4 = m.G24
	if x != b4 {
		goto ai
	}
	if d == c {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G24
	if aO != b5 {
		goto aj
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != Z {
		goto ak
	}
	z = int32(uint32(y) >> 3)
al:
	if z == 0 {
		goto l
	}
	if z == 1 {
		goto am
	}
	aU = z<<2 + 8
	ab = d + aU
	ac = z
	ad = c + aU
an:
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = b7 - b8
	if uint32(ac) < 2 {
		A = ae
		goto o
	}
	aV = -4
	if ae == 0 {
		ab = ab + aV
		ac = ac + -1
		ad = ad + aV
		goto an
	}
	A = ae
	goto o
af:
	bY = m.G24
	if aM != bY {
		goto c
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(Y) {
		goto ao
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = m.G22
	if base.F64_lt(u, base.F64_convert_i32_s(bZ*(1-Y&3))) == 0 {
		goto b
	}
	e = b0
	goto a
ao:
	if uint64(base.I64_reinterpret_f64(u)<<1) < 18437736874454810624 {
		goto ap
	}
	b1 = m.G22
	if base.F64_lt(u, float64(0)) == 0 {
		goto b
	}
	e = b1
	goto a
ap:
	aN = Y & 3
	if base.F64_ge(u, float64(0)) == 0 {
		goto aq
	}
	if 1 < uint32(aN) {
		goto b
	}
	b2 = m.G22
	if base.F64_lt(u, float64(1.073741824e+09)) == 0 {
		goto c
	}
	e = b2
	goto a
aq:
	b3 = m.G22
	if aN == 0 {
		e = b3
		goto a
	}
	if base.F64_gt(u, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto c
am:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = cv - cw
	goto o
ai:
	cf = m.G26
	if x != cf {
		goto ar
	}
	if d == c {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = m.G26
	if cg != ch {
		goto c
	}
	aX = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aX != -1 {
		goto A
	}
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto A
	}
	g = c
	h = d
	i = G
	goto d
aj:
	b9 = m.G25
	if aO != b9 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(af) {
		goto as
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cb = m.G22
	if base.F64_gt(v, base.F64_convert_i32_s(ca*(1-af&3))) != 0 {
		e = cb
		goto a
	}
	goto b
ak:
	b6 = m.G22
	aP = 3
	aa = y & aP
	aQ = Z & aP
	if uint32(aQ) < uint32(aa) {
		t = b6
		goto n
	}
	if uint32(aa) < uint32(aQ) {
		goto l
	}
	aR = 3
	aS = int32(uint32(y) >> (uint(aR) % 32))
	aT = (aS - int32(uint32(Z)>>(uint(aR)%32))) * (1 - aa)
	if aT != 0 {
		a3 = aT
		goto z
	}
	z = aS
	goto al
as:
	if uint64(base.I64_reinterpret_f64(v)<<1) < 18437736874454810624 {
		goto at
	}
	cc = m.G22
	if base.F64_gt(v, float64(0)) == 0 {
		goto b
	}
	e = cc
	goto a
at:
	aW = af & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto au
	}
	cd = m.G22
	if 1 < uint32(aW) {
		e = cd
		goto a
	}
	if base.F64_lt(v, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
au:
	if aW == 0 {
		goto b
	}
	ce = m.G22
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = ce
	goto a
A:
	ct = m.G21
	cu = m.G22
	if aX < 0 {
		goto av
	}
	a0 = ct
aw:
	e = a0
	goto a
ar:
	cj = m.G30
	if x != cj {
		goto ax
	}
	if d == c {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = m.G30
	if aY != ck {
		goto ay
	}
	cl = Fn2878(m, d, c)
	a = m.M
	e = cl
	goto a
ax:
	co = m.G31
	if x != co {
		goto c
	}
	if d == c {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G31
	if aZ != cp {
		goto az
	}
	cq = Fn2880(m, d, c)
	a = m.M
	e = cq
	goto a
ay:
	cm = m.G31
	if aY != cm {
		goto c
	}
	cn = Fn2879(m, d, c)
	a = m.M
	e = cn
	goto a
az:
	cr = m.G30
	if aZ != cr {
		goto c
	}
	cs = Fn2881(m, d, c)
	a = m.M
	e = cs
	goto a
av:
	a0 = cu
	goto aw
ag:
	a2 = 0 - A
	goto ah
}
func Fn2887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, ah, bm, D, ai, L, aj, N, ak, O, bn, bo, P, al, Q int32
	var am, E, bp, bq, br, R, bs, bt, an, S, T, ao, bu, ap, aq, U int32
	var q, r, bv, bw, bx, by, ar, as, k, f, bz, V, bA, w, at, au int32
	var bB, bC, bD, av, l, W, aw, ax, ay, bE, az, bF, aA, bG, bH, n int32
	var X, bI, aB, bJ, aC, bK, bL, s, aD, aE, aF, aG, bM, F, aH, bN int32
	var aI, bO, aJ, bP, bQ, d, G, bR, aK, bS, aL, bT, bU, c, x, bV int32
	var aM, bW, bX, bY, Y, bZ, b0, b1, aN, b2, b3, b4, aO, b5, y, Z int32
	var aP, aa, aQ, b6, aR, aS, aT, z, aU, ab, ac, ad, b7, b8, ae, aV int32
	var b9, af, ca, cb, cc, aW, cd, ce, cf, cg, ch, aX, ci, cj, aY, ck int32
	var cl, cm, cn, co, aZ, cp, cq, cr, cs, ct, cu, a0, cv, cw, cx, a1 int32
	var A, a2, a3, cy, cz, t, a4, e, a5, a6, a7, a8, a9, g, h, i int32
	var ba, ag, bb, o, p, bc, bd, j, H, be, bf, B, I, cA, cB, cC int32
	var J, bg, bh, K, bi, bj, bk, C int32
	var cD int64
	var cE, cF, u, v float64
	_, _ = br, cC
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	cD = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cD
	if l3 == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto f
	}
	if D == 0 {
		goto p
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto q
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 92392
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27185
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+122245, b)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	bk = m.G1
	Fn2709(m, bk+92375, 241, bk+4148)
	a = m.M
	C = 0
h:
	m.G0 = b + 80
	return C
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 92392
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 27185
	cA = m.G10
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, I+122245, b+32)
	a = m.M
	goto f
E:
	B = q + 2
	goto e
F:
	B = q + 3
	goto e
i:
	as = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[52])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[53])))
	bA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bz, V, bA)
	a = m.M
	if w == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		l = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = at + 1
	l = w
r:
	W = 242
	aw = m.Env.PyObject_IsInstance(m, k, l)
	a = m.M
	if aw != -1 {
		goto H
	}
	g = l
	h = 0
	i = W
d:
	Fn2690(m, g)
	a = m.M
	Fn2690(m, h)
	a = m.M
	ba = m.G1
	Fn2709(m, ba+92375, i, ba+4148)
	a = m.M
	ag = 0
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bb == ag {
		j = ag
		goto j
	}
	o = bb
	p = ag
k:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		j = p
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		j = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = p
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		C = j
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		C = j
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		C = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	C = j
	goto h
s:
	an = (2 - l2) & 3
	if an == 0 {
		U = l2
		goto I
	}
	S = l2
	T = b + 72 + l2<<2
	ao = an
J:
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	if bu == 0 {
		B = S
		goto e
	}
	ap = S + 1
	aq = ao + -1
	if aq != 0 {
		S = ap
		T = T + 4
		ao = aq
		goto J
	}
	U = ap
I:
	if uint32(l2+1) < 3 {
		goto i
	}
	q = U
	r = b + 72 + U<<2
K:
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if bv == 0 {
		B = q
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bw != 0 {
		goto L
	}
	B = q + 1
	goto e
B:
	R = 0
	bs = m.G1
	bt = Fn2835(m, l3, ai, b+56, R, b+72, l2, D, bs+92392, R)
	a = m.M
	if bt < R {
		goto f
	}
	goto s
p:
	if l2 != 2 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto i
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = 0
	bn = m.G1
	bo = Fn2835(m, l3, ai, b+56, O, b+72, l2, D, bn+92392, O)
	a = m.M
	if bo < O {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto s
C:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto q
L:
	bx = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bx == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if by == 0 {
		goto F
	}
	ar = q + 4
	if ar != 2 {
		q = ar
		r = r + 16
		goto K
	}
	goto i
t:
	a9 = 0
	g = a9
	h = a9
	i = 242
	goto d
G:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto Q
	}
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, au, bC)
	a = m.M
	if bD == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	av = Fn2728(m, V)
	a = m.M
	if av == 0 {
		goto t
	}
	l = av
	goto r
H:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if aw == 0 {
		goto v
	}
	bE = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[54])))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aA == 0 {
		goto R
	}
	bG = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, f, az)
	a = m.M
	n = bG
S:
	X = 0
	if n != 0 {
		goto T
	}
	g = X
	h = 0
	i = W
	goto d
U:
	bN = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[55])))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aJ == 0 {
		goto V
	}
	bP = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, f, aI)
	a = m.M
	d = bP
W:
	G = 244
	if d != 0 {
		goto X
	}
	g = X
	h = 0
	i = G
	goto d
v:
	bM = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[56])))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
Y:
	if f != 0 {
		o = f
		p = F
		goto k
	}
	j = F
	goto j
R:
	bH = m.Env.PyObject_GetAttr(m, f, az)
	a = m.M
	n = bH
	goto S
T:
	bI = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[54])))
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aC == 0 {
		goto Z
	}
	bK = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, k, aB)
	a = m.M
	s = bK
aa:
	if s != 0 {
		goto ab
	}
	g = n
	h = 0
	i = W
	goto d
Z:
	bL = m.Env.PyObject_GetAttr(m, k, aB)
	a = m.M
	s = bL
	goto aa
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if n == s {
		goto U
	}
	goto v
V:
	bQ = m.Env.PyObject_GetAttr(m, f, aI)
	a = m.M
	d = bQ
	goto W
X:
	bR = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[55])))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aL == 0 {
		goto ac
	}
	bT = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, k, aK)
	a = m.M
	c = bT
ad:
	if c == 0 {
		g = X
		h = d
		i = G
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G25
	if x != bV {
		goto ae
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G25
	if aM != bW {
		goto af
	}
	cE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cF = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bX = m.G22
	if base.F64_gt(cF, cE) == 0 {
		goto b
	}
	e = bX
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		o = f
		p = e
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		o = f
		p = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = f
	p = e
	goto k
ac:
	bU = m.Env.PyObject_GetAttr(m, k, aK)
	a = m.M
	c = bU
	goto ad
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		e = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a4 + 1
	e = t
	goto a
l:
	cz = m.G21
	t = cz
	goto n
z:
	cy = m.G22
	if 0 < a3 {
		t = cy
		goto n
	}
	goto l
o:
	if A == 0 {
		goto l
	}
	if y&2 != 0 {
		goto ag
	}
	a2 = A
ah:
	a3 = a2
	goto z
c:
	a1 = m.Env.PyObject_RichCompare(m, d, c, int32(4))
	a = m.M
	if a1 != 0 {
		e = a1
		goto a
	}
	g = c
	h = d
	i = G
	goto d
b:
	cx = m.G21
	e = cx
	goto a
ae:
	b4 = m.G24
	if x != b4 {
		goto ai
	}
	if d == c {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G24
	if aO != b5 {
		goto aj
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != Z {
		goto ak
	}
	z = int32(uint32(y) >> 3)
al:
	if z == 0 {
		goto l
	}
	if z == 1 {
		goto am
	}
	aU = z<<2 + 8
	ab = d + aU
	ac = z
	ad = c + aU
an:
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = b7 - b8
	if uint32(ac) < 2 {
		A = ae
		goto o
	}
	aV = -4
	if ae == 0 {
		ab = ab + aV
		ac = ac + -1
		ad = ad + aV
		goto an
	}
	A = ae
	goto o
af:
	bY = m.G24
	if aM != bY {
		goto c
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(Y) {
		goto ao
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = m.G22
	if base.F64_gt(u, base.F64_convert_i32_s(bZ*(1-Y&3))) == 0 {
		goto b
	}
	e = b0
	goto a
ao:
	if uint64(base.I64_reinterpret_f64(u)<<1) < 18437736874454810624 {
		goto ap
	}
	b1 = m.G22
	if base.F64_gt(u, float64(0)) == 0 {
		goto b
	}
	e = b1
	goto a
ap:
	aN = Y & 3
	if base.F64_ge(u, float64(0)) == 0 {
		goto aq
	}
	b2 = m.G22
	if 1 < uint32(aN) {
		e = b2
		goto a
	}
	if base.F64_lt(u, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aq:
	if aN == 0 {
		goto b
	}
	b3 = m.G22
	if base.F64_gt(u, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = b3
	goto a
am:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = cv - cw
	goto o
ai:
	cf = m.G26
	if x != cf {
		goto ar
	}
	if d == c {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = m.G26
	if cg != ch {
		goto c
	}
	aX = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aX != -1 {
		goto A
	}
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto A
	}
	g = c
	h = d
	i = G
	goto d
aj:
	b9 = m.G25
	if aO != b9 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(af) {
		goto as
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cb = m.G22
	if base.F64_lt(v, base.F64_convert_i32_s(ca*(1-af&3))) == 0 {
		goto b
	}
	e = cb
	goto a
ak:
	aP = 3
	aa = y & aP
	aQ = Z & aP
	if uint32(aQ) < uint32(aa) {
		goto l
	}
	b6 = m.G22
	if uint32(aa) < uint32(aQ) {
		t = b6
		goto n
	}
	aR = 3
	aS = int32(uint32(y) >> (uint(aR) % 32))
	aT = (aS - int32(uint32(Z)>>(uint(aR)%32))) * (1 - aa)
	if aT != 0 {
		a3 = aT
		goto z
	}
	z = aS
	goto al
as:
	if uint64(base.I64_reinterpret_f64(v)<<1) < 18437736874454810624 {
		goto at
	}
	cc = m.G22
	if base.F64_lt(v, float64(0)) == 0 {
		goto b
	}
	e = cc
	goto a
at:
	aW = af & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto au
	}
	if 1 < uint32(aW) {
		goto b
	}
	cd = m.G22
	if base.F64_lt(v, float64(1.073741824e+09)) != 0 {
		e = cd
		goto a
	}
	goto c
au:
	ce = m.G22
	if aW == 0 {
		e = ce
		goto a
	}
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
A:
	ct = m.G21
	cu = m.G22
	if 0 < aX {
		goto av
	}
	a0 = ct
aw:
	e = a0
	goto a
ar:
	cj = m.G30
	if x != cj {
		goto ax
	}
	if d == c {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = m.G30
	if aY != ck {
		goto ay
	}
	cl = Fn2888(m, d, c)
	a = m.M
	e = cl
	goto a
ax:
	co = m.G31
	if x != co {
		goto c
	}
	if d == c {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G31
	if aZ != cp {
		goto az
	}
	cq = Fn2890(m, d, c)
	a = m.M
	e = cq
	goto a
ay:
	cm = m.G31
	if aY != cm {
		goto c
	}
	cn = Fn2889(m, d, c)
	a = m.M
	e = cn
	goto a
az:
	cr = m.G30
	if aZ != cr {
		goto c
	}
	cs = Fn2891(m, d, c)
	a = m.M
	e = cs
	goto a
av:
	a0 = cu
	goto aw
ag:
	a2 = 0 - A
	goto ah
}
func Fn3319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, am, bI, y, an, P, ao, Q, ap, R, bJ, bK, S, aq, T int32
	var ar, z, bL, bM, bN, U, bO, bP, as, V, W, at, bQ, au, av, X int32
	var l, n, bR, bS, bT, bU, aw, bV, A, ax, o, bW, Y, i, bX, ay int32
	var Z, az, aa, aA, bY, B, c, d, aB, aC, bZ, ab, b0, r, aD, aE int32
	var b1, b2, b3, aF, f, b4, b5, s, t, aG, aH, ac, ad, aI, aJ, g int32
	var j, C, D, aK, b6, aL, aM, aN, aO, u, v, b7, b8, aP, p, aQ int32
	var aR, aS, aT, aU, aV, E, aW, aX, aY, aZ, a0, a1, F, a2, a3, G int32
	var a4, a5, a6, b9, k, h, ca, a7, cb, cc, cd, ce, cf, ae, a8, af int32
	var a9, cg, ba, ag, bb, ch, ci, ah, ai, q, bc, aj, bd, be, ak, bf int32
	var bg, al, bh, bi, bj, H, bk, bl, bm, bn, bo, bp, bq, I, br, bs int32
	var bt, bu, bv, bw, bx, e, J, by, bz, K, bA, bB, w, L, cj, ck int32
	var cl, N, bC, bD, O, bE, bF, bG, x int32
	var cm int64
	_, _ = bN, cl
	bH = m.G0
	b = bH - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	am = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	cm = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	if l3 == 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
	}
	if y == 0 {
		goto x
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto y
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 85823
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 27185
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, z+122245, b)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	bG = m.G1
	Fn3186(m, bG+85795, 203, bG+2222)
	a = m.M
	x = 0
f:
	m.G0 = b + 96
	return x
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 85823
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 27185
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, L+122245, b+32)
	a = m.M
	goto d
K:
	w = l + 2
	goto c
L:
	w = l + 3
	goto c
g:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(o)+92))
	Y = bW
M:
	i = *(*int32)(unsafe.Add(a, uint32(Y)))
	if i == 0 {
		goto N
	}
	bX = m.G5
	if i != bX {
		goto O
	}
N:
	ay = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if ay != 0 {
		Y = ay
		goto M
	}
	Z = 0
	B = Z
	c = Z
	d = Z
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aB + 1
Q:
	aC = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[59])))
	ab = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[60])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, ab, b0)
	a = m.M
	if r == 0 {
		goto R
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		f = r
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
	f = r
z:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b5 = m.G27
	if b4 == b5 {
		goto S
	}
	g = 0
	j = f
	C = b + 76
	D = -2147483647
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	aK = 0
	b6 = Fn3185(m, j, C, D, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	if g == aK {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[61])))
	aP = 0
	p = m.Env.PyObject_VectorcallMethod(m, b8, b+72, int32(-2147483645), aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	if v == aP {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	if p == aU {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = B
	if E == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if c == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if d == 0 {
		e = p
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		e = p
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		e = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = p
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		x = e
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		x = e
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bB
	if bB != 0 {
		x = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = e
	goto f
C:
	as = (2 - l2) & 3
	if as == 0 {
		X = l2
		goto U
	}
	V = l2
	W = b + 64 + l2<<2
	at = as
V:
	bQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if bQ == 0 {
		w = V
		goto c
	}
	au = V + 1
	av = at + -1
	if av != 0 {
		V = au
		W = W + 4
		at = av
		goto V
	}
	X = au
U:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = X
	n = b + 64 + X<<2
W:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if bR == 0 {
		w = l
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bS != 0 {
		goto X
	}
	w = l + 1
	goto c
H:
	U = 0
	bO = m.G1
	bP = Fn3269(m, l3, an, b+72, U, b+64, l2, y, bO+85823, U)
	a = m.M
	if bP < U {
		goto d
	}
	goto C
x:
	if l2 != 2 {
		goto J
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	goto g
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	R = 0
	bJ = m.G1
	bK = Fn3269(m, l3, an, b+72, R, b+64, l2, y, bJ+85823, R)
	a = m.M
	if bK < R {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto C
I:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	goto y
X:
	bT = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bT == 0 {
		goto K
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bU == 0 {
		goto L
	}
	aw = l + 4
	if aw != 2 {
		l = aw
		n = n + 16
		goto W
	}
	goto g
O:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = az + 1
ac:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ad:
	bY = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	B = i
	c = aa
	d = bY
	goto P
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		goto q
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+88))
	b9 = m.G10
	if a6 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	h = *(*int32)(unsafe.Add(a, uint32(b9)))
	if k == h {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ca)+84))
	if a7&67108864 == 0 {
		goto ae
	}
	cb = Fn3320(m, k, h)
	a = m.M
	ah = cb
D:
	if ah == 0 {
		goto h
	}
r:
	ai = m.G1
	Fn3186(m, ai+85795, 205, ai+2222)
	a = m.M
	Fn3294(m, o, b+92, b+84, b+88)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[62])))
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bc {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bc + 1
af:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bd {
		goto E
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = be
	if be != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
F:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
G:
	bj = *(*int32)(unsafe.Add(a, uint32(o)+92))
	H = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = B
	if H == 0 {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	if c == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto t
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if d == 0 {
		e = q
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		e = q
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = q
	goto a
R:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto ag
	}
	b1 = m.G13
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aE, b2)
	a = m.M
	if b3 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aF = Fn3193(m, ab)
	a = m.M
	if aF == 0 {
		goto b
	}
	f = aF
	goto z
S:
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aG + 1
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aH + 1
ai:
	ac = 2
	ad = b + 72
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		g = t
		j = s
		C = ad
		D = ac
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		g = t
		j = s
		C = ad
		D = ac
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = t
	j = s
	C = ad
	D = ac
	goto k
T:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if F == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a3
	if a3 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
h:
	bq = *(*int32)(unsafe.Add(a, uint32(o)+92))
	I = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = B
	if I == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto u
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	if c == 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto v
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if d == 0 {
		goto w
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto w
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	bx = m.G1
	Fn3186(m, bx+85795, 205, bx+2222)
	a = m.M
	e = 0
	goto a
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+84))
	if -1 < cd {
		goto i
	}
	if -1 < a7 {
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if ce&1073741824 == 0 {
		goto i
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if cf&64 == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if ae == 0 {
		goto aj
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if a8 < 1 {
		goto h
	}
	af = ae + 16
	a9 = a8
ak:
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if cg == h {
		goto r
	}
	ba = a9 + -1
	if ba == 0 {
		goto h
	}
	af = af + 4
	a9 = ba
	goto ak
i:
	ci = m.Env.PyErr_GivenExceptionMatches(m, k, h)
	a = m.M
	ah = ci
	goto D
aj:
	ag = k
al:
	if ag == 0 {
		goto am
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	if bb != h {
		ag = bb
		goto al
	}
	goto r
am:
	ch = m.G15
	ah = base.B2i32(h == ch)
	goto D
}
func Fn3321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, am, bI, y, an, P, ao, Q, ap, R, bJ, bK, S, aq, T int32
	var ar, z, bL, bM, bN, U, bO, bP, as, V, W, at, bQ, au, av, X int32
	var l, n, bR, bS, bT, bU, aw, bV, A, ax, o, bW, Y, i, bX, ay int32
	var Z, az, aa, aA, bY, B, c, d, aB, aC, bZ, ab, b0, r, aD, aE int32
	var b1, b2, b3, aF, f, b4, b5, s, t, aG, aH, ac, ad, aI, aJ, g int32
	var j, C, D, aK, b6, aL, aM, aN, aO, u, v, b7, b8, aP, p, aQ int32
	var aR, aS, aT, aU, aV, E, aW, aX, aY, aZ, a0, a1, F, a2, a3, G int32
	var a4, a5, a6, b9, k, h, ca, a7, cb, cc, cd, ce, cf, ae, a8, af int32
	var a9, cg, ba, ag, bb, ch, ci, ah, ai, q, bc, aj, bd, be, ak, bf int32
	var bg, al, bh, bi, bj, H, bk, bl, bm, bn, bo, bp, bq, I, br, bs int32
	var bt, bu, bv, bw, bx, e, J, by, bz, K, bA, bB, w, L, cj, ck int32
	var cl, N, bC, bD, O, bE, bF, bG, x int32
	var cm int64
	_, _ = bN, cl
	bH = m.G0
	b = bH - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	am = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	cm = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	if l3 == 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
	}
	if y == 0 {
		goto x
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto y
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 85753
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 27185
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, z+122245, b)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	bG = m.G1
	Fn3186(m, bG+85725, 209, bG+2222)
	a = m.M
	x = 0
f:
	m.G0 = b + 96
	return x
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 85753
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 27185
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, L+122245, b+32)
	a = m.M
	goto d
K:
	w = l + 2
	goto c
L:
	w = l + 3
	goto c
g:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(o)+92))
	Y = bW
M:
	i = *(*int32)(unsafe.Add(a, uint32(Y)))
	if i == 0 {
		goto N
	}
	bX = m.G5
	if i != bX {
		goto O
	}
N:
	ay = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if ay != 0 {
		Y = ay
		goto M
	}
	Z = 0
	B = Z
	c = Z
	d = Z
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aB + 1
Q:
	aC = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[59])))
	ab = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[60])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, ab, b0)
	a = m.M
	if r == 0 {
		goto R
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		f = r
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
	f = r
z:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b5 = m.G27
	if b4 == b5 {
		goto S
	}
	g = 0
	j = f
	C = b + 76
	D = -2147483647
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	aK = 0
	b6 = Fn3185(m, j, C, D, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	if g == aK {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[61])))
	aP = 0
	p = m.Env.PyObject_VectorcallMethod(m, b8, b+72, int32(-2147483645), aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	if v == aP {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	if p == aU {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = B
	if E == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if c == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if d == 0 {
		e = p
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		e = p
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		e = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = p
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		x = e
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		x = e
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bB
	if bB != 0 {
		x = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = e
	goto f
C:
	as = (2 - l2) & 3
	if as == 0 {
		X = l2
		goto U
	}
	V = l2
	W = b + 64 + l2<<2
	at = as
V:
	bQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if bQ == 0 {
		w = V
		goto c
	}
	au = V + 1
	av = at + -1
	if av != 0 {
		V = au
		W = W + 4
		at = av
		goto V
	}
	X = au
U:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = X
	n = b + 64 + X<<2
W:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if bR == 0 {
		w = l
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bS != 0 {
		goto X
	}
	w = l + 1
	goto c
H:
	U = 0
	bO = m.G1
	bP = Fn3269(m, l3, an, b+72, U, b+64, l2, y, bO+85753, U)
	a = m.M
	if bP < U {
		goto d
	}
	goto C
x:
	if l2 != 2 {
		goto J
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	goto g
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	R = 0
	bJ = m.G1
	bK = Fn3269(m, l3, an, b+72, R, b+64, l2, y, bJ+85753, R)
	a = m.M
	if bK < R {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto C
I:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	goto y
X:
	bT = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bT == 0 {
		goto K
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bU == 0 {
		goto L
	}
	aw = l + 4
	if aw != 2 {
		l = aw
		n = n + 16
		goto W
	}
	goto g
O:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = az + 1
ac:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ad:
	bY = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	B = i
	c = aa
	d = bY
	goto P
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		goto q
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+88))
	b9 = m.G10
	if a6 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	h = *(*int32)(unsafe.Add(a, uint32(b9)))
	if k == h {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ca)+84))
	if a7&67108864 == 0 {
		goto ae
	}
	cb = Fn3320(m, k, h)
	a = m.M
	ah = cb
D:
	if ah == 0 {
		goto h
	}
r:
	ai = m.G1
	Fn3186(m, ai+85725, 211, ai+2222)
	a = m.M
	Fn3294(m, o, b+92, b+84, b+88)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[62])))
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bc {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bc + 1
af:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bd {
		goto E
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = be
	if be != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
F:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
G:
	bj = *(*int32)(unsafe.Add(a, uint32(o)+92))
	H = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = B
	if H == 0 {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	if c == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto t
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if d == 0 {
		e = q
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		e = q
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = q
	goto a
R:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto ag
	}
	b1 = m.G13
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aE, b2)
	a = m.M
	if b3 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aF = Fn3193(m, ab)
	a = m.M
	if aF == 0 {
		goto b
	}
	f = aF
	goto z
S:
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aG + 1
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aH + 1
ai:
	ac = 2
	ad = b + 72
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		g = t
		j = s
		C = ad
		D = ac
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		g = t
		j = s
		C = ad
		D = ac
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = t
	j = s
	C = ad
	D = ac
	goto k
T:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if F == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a3
	if a3 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
h:
	bq = *(*int32)(unsafe.Add(a, uint32(o)+92))
	I = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = B
	if I == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto u
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	if c == 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto v
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if d == 0 {
		goto w
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto w
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	bx = m.G1
	Fn3186(m, bx+85725, 211, bx+2222)
	a = m.M
	e = 0
	goto a
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+84))
	if -1 < cd {
		goto i
	}
	if -1 < a7 {
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if ce&1073741824 == 0 {
		goto i
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if cf&64 == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if ae == 0 {
		goto aj
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if a8 < 1 {
		goto h
	}
	af = ae + 16
	a9 = a8
ak:
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if cg == h {
		goto r
	}
	ba = a9 + -1
	if ba == 0 {
		goto h
	}
	af = af + 4
	a9 = ba
	goto ak
i:
	ci = m.Env.PyErr_GivenExceptionMatches(m, k, h)
	a = m.M
	ah = ci
	goto D
aj:
	ag = k
al:
	if ag == 0 {
		goto am
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	if bb != h {
		ag = bb
		goto al
	}
	goto r
am:
	ch = m.G15
	ah = base.B2i32(h == ch)
	goto D
}
func Fn3492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, bB, b, bC, P, Q, an, bD, bE, r, E, bF, bG, bH, F, ao int32
	var d, bI, ap, bJ, aq, bK, G, bL, bM, bN, ar, as, bO, h, bP, bQ int32
	var bR, bS, at, au, av, aw, ax, bT, ay, bU, az, bV, bW, i, aA, aB int32
	var R, bX, bY, c, aC, S, aD, aE, aF, bZ, b0, b1, b2, aG, aH, T int32
	var b3, b4, aI, aJ, aK, aL, b5, aM, b6, aN, b7, b8, b9, ca, aO, aP int32
	var aQ, cb, cc, aR, aS, aT, e, cd, aU, ce, cf, cg, ch, U, ci, f int32
	var cj, ck, aV, cl, V, aW, cm, W, aX, X, l, cn, co, cp, cq, cr int32
	var H, aY, aZ, cs, I, Y, a0, a1, a2, a3, a4, x, a5, a6, Z, aa int32
	var ab, ct, cu, ac, a7, cv, cw, y, cx, cy, ad, g, a8, a9, ba, bb int32
	var ae, cz, cA, n, cB, cC, af, ag, bc, bd, be, bf, ah, z, bg, bh int32
	var cD, cE, A, bi, bj, ai, bk, bl, bm, bn, bo, o, s, p, q, bp int32
	var bq, br, bs, bt, bu, bv, u, v, j, k, bw, J, aj, cF, ak, al int32
	var K, bx, L, N, w, t, O, by, bz, bA, B, C int32
	var cG int64
	var D float64
	_, _ = bH, bN
	am = 0
	bB = m.G0
	b = bB - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	bC = m.G1
	cG = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cG
	if l3 == am {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto c
	}
	if P == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 62420
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 122704
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, G+122245, b)
	a = m.M
c:
	bA = m.G1
	Fn3370(m, bA+62403, 297, bA+3301)
	a = m.M
	B = 0
	C = b
f:
	m.G0 = C + 64
	return B
n:
	if h != 0 {
		goto F
	}
	j = 0
	k = 298
b:
	bw = m.G1
	Fn3370(m, bw+62403, k, bw+3301)
	a = m.M
	J = j
	aj = 0
G:
	if J == 0 {
		L = b
		N = aj
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(J)))
	ak = J
	al = cF
	K = aj
H:
	if 1073741823 < al {
		L = b
		N = K
		goto h
	}
	bx = al + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bx
	if bx != 0 {
		L = b
		N = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	L = b
	N = K
h:
	w = N
	t = L
o:
	O = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if O == 0 {
		B = w
		C = t
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		B = w
		C = t
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		B = w
		C = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	B = w
	C = t
	goto f
I:
	bO = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	h = bO
	goto n
J:
	if r == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
i:
	bI = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[64])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aq == 0 {
		goto I
	}
	bK = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	h = bK
	goto n
l:
	if l2 != 1 {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ao {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ao + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	d = F
	goto i
m:
	bD = m.G1
	bE = Fn3462(m, l3, l1+l2<<2, b+56, b+52, l2, P, bD+62420)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bE < 0 {
		goto J
	}
	if l2 != 0 {
		d = r
		goto i
	}
	if r != 0 {
		d = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 62420
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 122704
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, E+122245, b+32)
	a = m.M
	goto c
D:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	goto m
F:
	bP = m.G22
	if h == bP {
		goto p
	}
	bQ = m.G21
	if h == bQ {
		goto p
	}
	bR = m.G5
	if h != bR {
		goto M
	}
p:
	bS = m.G22
	av = base.B2i32(h == bS)
N:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if av == 0 {
		goto O
	}
	bT = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[64])))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if az == 0 {
		goto P
	}
	bV = m.T0[az].(func(*base.Module, int32, int32) int32)(m, d, ay)
	a = m.M
	i = bV
Q:
	aA = 299
	if i != 0 {
		goto R
	}
	j = 0
	k = aA
	goto b
d:
	j = u
	k = v
	goto b
r:
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	u = bt
	v = bu
	goto d
e:
	bp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if q == 0 {
		u = o
		v = p
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		u = o
		v = p
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		j = o
		k = p
		goto b
	}
	bt = o
	bu = p
	bv = q
	goto r
M:
	at = 0
	au = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if at <= au {
		av = au
		goto N
	}
	o = at
	s = h
	p = 298
	q = 0
	goto e
t:
	if aL != 0 {
		goto S
	}
	b5 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[64])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(b6)+76))
	if aN == 0 {
		goto T
	}
	b7 = m.G5
	b8 = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, d, aM, b7)
	a = m.M
	aO = b8
U:
	if 0 <= aO {
		goto V
	}
	j = c
	k = 301
	goto b
O:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + 1
W:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aI = m.Env.PyObject_VectorcallMethod(m, b4, b+56, int32(-2147483647), T)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if aI != 0 {
		w = aI
		t = b
		goto o
	}
	j = T
	k = 308
	goto b
P:
	bW = m.Env.PyObject_GetAttr(m, d, ay)
	a = m.M
	i = bW
	goto Q
R:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aB + 1
X:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	c = m.Env.PyObject_VectorcallMethod(m, bY, b+56, int32(-2147483647), R)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto j
	}
	S = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		aE = S
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD
Y:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if c == 0 {
		j = R
		k = aA
		goto b
	}
	bZ = m.G22
	if c == bZ {
		goto v
	}
	b0 = m.G21
	if c == b0 {
		goto v
	}
	b1 = m.G5
	if c != b1 {
		goto Z
	}
v:
	b2 = m.G22
	aL = base.B2i32(c == b2)
	goto t
Z:
	aG = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aG {
		aL = aG
		goto t
	}
	j = c
	k = 300
	goto b
S:
	e = Fn3380(m, c, -1, 1)
	a = m.M
	if e != 0 {
		goto aa
	}
	j = c
	k = 303
	goto b
T:
	b9 = m.G5
	ca = m.Env.PyObject_SetAttr(m, d, aM, b9)
	a = m.M
	aO = ca
	goto U
V:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 1
ab:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aR = m.Env.PyObject_VectorcallMethod(m, cc, b+56, int32(-2147483647), aQ)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if aR != 0 {
		J = c
		aj = aR
		goto G
	}
	j = c
	k = 302
	goto b
aa:
	cd = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[67])))
	ce = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if ce == 0 {
		cf = m.G1
		cg = m.G38
		ch = *(*int32)(unsafe.Add(a, uint32(cg)))
		m.Env.PyErr_SetString(m, ch, cf+65428)
		a = m.M
		o = c
		s = e
		p = 303
		q = 0
		goto e
	}
	U = 303
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+16)))
	f = m.Env.PyLong_FromLong(m, ci)
	a = m.M
	if f == 0 {
		o = c
		s = e
		p = U
		q = 0
		goto e
	}
	cj = m.G5
	if f != cj {
		goto ac
	}
	ck = m.G5
	if e != ck {
		goto x
	}
	g = 0
a:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if g == 0 {
		goto ad
	}
	ae = 304
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[68])))
	n = Fn3367(m, cA)
	a = m.M
	if n == 0 {
		u = c
		v = ae
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cC = m.G27
	if cB == cC {
		goto ae
	}
	ah = 0
	z = n
	bg = b + 60
	bh = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cE
	A = Fn3379(m, z, bg, bh)
	a = m.M
	Fn3355(m, ah)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto A
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	if A == 0 {
		u = c
		v = ae
		goto d
	}
	ai = 0
	Fn3418(m, A, ai, ai, ai)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		u = c
		v = ae
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	bm = 304
	if bl != 0 {
		j = c
		k = bm
		goto b
	}
	bt = c
	bu = bm
	bv = A
	goto r
k:
	g = base.B2i32(ad != 0)
	goto a
ag:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ad = cx - cy
	goto k
g:
	if y < 0 {
		o = c
		s = e
		p = U
		q = f
		goto e
	}
	g = y
	goto a
x:
	cv = m.Env.PyObject_RichCompare(m, e, f, int32(3))
	a = m.M
	cw = Fn3472(m, cv)
	a = m.M
	y = cw
	goto g
ac:
	if e == f {
		g = 0
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = m.G25
	if aV != cl {
		goto ah
	}
	D = *(*float64)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(V) {
		goto ai
	}
	aW = 1
	cm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_ne(D, base.F64_convert_i32_s(cm*(aW-V&3))) != 0 {
		g = aW
		goto a
	}
	g = 0
	goto a
ah:
	cs = m.G24
	if aV != cs {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if I != Y {
		goto aj
	}
	x = int32(uint32(I) >> 3)
ak:
	a5 = 0
	if x == a5 {
		g = a5
		goto a
	}
	if x == 1 {
		goto ag
	}
	a6 = x<<2 + 8
	Z = x
	aa = e + a6
	ab = f + a6
al:
	ct = *(*int32)(unsafe.Add(a, uint32(aa)))
	cu = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = ct - cu
	if uint32(Z) < 2 {
		ad = ac
		goto k
	}
	a7 = -4
	if ac == 0 {
		Z = Z + -1
		aa = aa + a7
		ab = ab + a7
		goto al
	}
	ad = ac
	goto k
ai:
	W = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(D)<<1) {
		g = W
		goto a
	}
	aX = V & 3
	if base.F64_ge(D, float64(0)) == 0 {
		goto am
	}
	X = 1
	if uint32(X) < uint32(aX) {
		g = X
		goto a
	}
	if base.F64_lt(D, float64(1.073741824e+09)) != 0 {
		g = X
		goto a
	}
an:
	l = m.Env.PyObject_RichCompare(m, e, f, int32(3))
	a = m.M
	if l == 0 {
		o = c
		s = e
		p = U
		q = f
		goto e
	}
	cn = m.G22
	if l == cn {
		goto B
	}
	co = m.G21
	if l == co {
		goto B
	}
	cp = m.G5
	if l != cp {
		goto ao
	}
B:
	cq = m.G22
	H = base.B2i32(l == cq)
ap:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		y = H
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		y = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	y = H
	goto g
am:
	if aX == 0 {
		g = W
		goto a
	}
	if base.F64_gt(D, float64(-1.073741824e+09)) != 0 {
		g = W
		goto a
	}
	goto an
ao:
	cr = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	H = cr
	goto ap
aj:
	a0 = 3
	a1 = I & a0
	if a1 != Y&a0 {
		g = 1
		goto a
	}
	a2 = 1
	a3 = 3
	a4 = int32(uint32(I) >> (uint(a3) % 32))
	if base.B2i32(a4-int32(uint32(Y)>>(uint(a3)%32)) != 0)&base.B2i32(a1 != a2) != 0 {
		g = a2
		goto a
	}
	x = a4
	goto ak
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		w = c
		t = b
		goto o
	}
	bo = bn + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	ak = c
	al = bo
	K = c
	goto H
ae:
	af = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bc {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bc + 1
aq:
	bd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bd {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bd + 1
ar:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	ah = ag
	z = af
	bg = b + 56
	bh = 2
	goto af
}
func Fn3666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bC, b, bD, O, P, ad, bE, bF, i, G, bG, bH, bI, H, ae int32
	var d, af, bJ, Q, bK, y, ag, I, bL, bM, bN, ah, ai, aj, bO, bP int32
	var bQ, ak, g, al, am, bR, bS, an, z, ao, ap, bT, bU, R, S, aq int32
	var ar, as, at, A, au, r, av, bV, bW, c, aw, ax, ay, az, aA, aB int32
	var aC, bX, bY, aD, bZ, T, aE, aF, U, b0, b1, b2, b3, aG, aH, aI int32
	var b4, b5, b6, aJ, V, aK, aL, W, B, aM, aN, f, aO, aP, aQ, b7 int32
	var aR, C, aS, b8, b9, aT, aU, aV, aW, aX, aY, ca, aZ, cb, cc, cd int32
	var a0, e, a1, ce, X, cf, D, a2, a3, cg, ch, ci, a4, j, Y, a5 int32
	var a6, a7, a8, cj, ck, J, cl, cm, E, Z, a9, ba, cn, bb, co, bc int32
	var cp, cq, k, l, bd, be, cr, bf, cs, bg, ct, cu, n, cv, bh, bi int32
	var bj, bk, bl, bm, bn, o, bo, s, p, t, u, bp, bq, K, v, L int32
	var q, br, bs, bt, bu, bv, aa, bw, ab, w, x, bx, by, h, N, bz int32
	var bA, bB, F int32
	var cw int64
	_, _, _, _, _ = bI, bN, b3, b6, cd
	ac = 0
	bC = m.G0
	b = bC - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	bD = m.G1
	cw = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cw
	if l3 == ac {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto b
	}
	if O == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 6294
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 122704
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, I+122245, b+48)
	a = m.M
b:
	bB = m.G1
	Fn3370(m, bB+6276, 1791, bB+3301)
	a = m.M
	F = 0
g:
	m.G0 = b + 128
	return F
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		F = h
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		F = h
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	if bA != 0 {
		F = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	F = h
	goto g
h:
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		h = w
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		h = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = w
	goto c
p:
	bw = m.G1
	Fn3370(m, bw+6276, bv, bw+3301)
	a = m.M
	ab = 0
	if aa == ab {
		h = ab
		goto c
	}
	w = ab
	x = aa
	goto h
i:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if q == 0 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	bv = K
	aa = L
	goto p
d:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto r
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if u == 0 {
		bv = s
		aa = t
		goto p
	}
	K = s
	v = u
	L = t
	q = 0
	goto i
e:
	a1 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[70])))
	X = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[75])))
	cf = *(*int32)(unsafe.Add(a, uint32(X)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, ce, X, cf)
	a = m.M
	if D == 0 {
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		j = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a2 + 1
	j = D
s:
	Y = 0
	a5 = Fn3590(m, e, j)
	a = m.M
	if Y <= a5 {
		goto M
	}
	s = 1793
	p = j
	t = e
	u = Y
	goto d
f:
	a0 = m.G1
	Fn3370(m, a0+6276, 1792, a0+3301)
	a = m.M
	h = 0
	goto c
k:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
N:
	am = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	an = 0
	z = m.Env.PyObject_VectorcallMethod(m, bS, b+112, int32(-2147483646), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if z != 0 {
		goto O
	}
	K = 1792
	v = g
	L = 0
	q = an
	goto i
P:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto Q
	}
	bO = m.G13
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, aj, bP)
	a = m.M
	if bQ == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ak = Fn3383(m, Q)
	a = m.M
	if ak == 0 {
		goto f
	}
	g = ak
	goto k
R:
	if i == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
l:
	af = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[70])))
	Q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[71])))
	bK = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, Q, bK)
	a = m.M
	if y == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		g = y
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
	g = y
	goto k
n:
	if l2 != 1 {
		goto K
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	d = H
	goto l
o:
	bE = m.G1
	bF = Fn3462(m, l3, l1+l2<<2, b+112, b+108, l2, O, bE+6294)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bF < 0 {
		goto R
	}
	if l2 != 0 {
		d = i
		goto l
	}
	if i != 0 {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G + 6294
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G + 122704
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, G+122245, b+80)
	a = m.M
	goto b
J:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	goto o
O:
	bT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bU = m.G27
	if bT == bU {
		goto U
	}
	A = g
	au = b + 116
	r = 0
	av = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bW
	c = Fn3379(m, A, au, av)
	a = m.M
	if r == 0 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto m
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	if c == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = m.G29
	if aC == bX {
		goto W
	}
	bY = m.G28
	if aC != bY {
		goto X
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aD != 1 {
		U = aD
		goto w
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	if aE <= 1073741823 {
		aL = aE
		W = T
		goto x
	}
	B = T
y:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		e = B
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN == 0 {
		aV = c
		aW = B
		goto z
	}
	e = B
	goto e
U:
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
Z:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto A
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	A = R
	au = b + 112
	r = S
	av = 3
	goto V
aa:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	ca = Fn3511(m)
	a = m.M
	if ca != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ + 27185
	cb = m.G17
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, aZ+52540, b+32)
	a = m.M
	goto f
z:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	e = aW
	goto e
ab:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b7)+112))
	C = m.T0[aR].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if C == 0 {
		goto aa
	}
	aS = 0
	b8 = m.T0[aR].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b9 = Fn3516(m, b8, 1)
	a = m.M
	if aS <= b9 {
		goto ac
	}
	K = 1792
	v = C
	L = aS
	q = f
	goto i
D:
	aO = 0
	s = 1792
	p = c
	t = aO
	u = aO
	goto d
X:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto ab
	}
	goto D
x:
	*(*int32)(unsafe.Add(a, uint32(W))) = aL + 1
	B = W
	goto y
ad:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741824 <= aK {
		B = V
		goto y
	}
	aL = aK
	W = V
	goto x
w:
	if U < 2 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	b0 = m.G1
	b1 = m.G17
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, b0+122329, b)
	a = m.M
	goto D
W:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aF == 1 {
		goto ad
	}
	U = aF
	goto w
ae:
	aG = 0
	if U < aG {
		aJ = aG
		goto af
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI + 27185
	b4 = m.G17
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, aI+52540, b+16)
	a = m.M
	aJ = aH
af:
	s = 1792
	p = c
	t = aJ
	u = 0
	goto d
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		e = C
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		e = C
		goto e
	}
	aV = f
	aW = C
	goto z
a:
	bo = m.G1
	Fn3370(m, bo+6276, o, bo+3301)
	a = m.M
	w = 0
	x = e
	goto h
L:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto E
	}
	cg = m.G13
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, a3, ch)
	a = m.M
	if ci != 0 {
		goto ag
	}
	o = 1793
	goto a
E:
	a4 = Fn3383(m, X)
	a = m.M
	if a4 != 0 {
		j = a4
		goto s
	}
	o = 1793
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
M:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if a5 == 0 {
		goto ah
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ck
	J = 1794
	cl = m.G17
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	E = Fn3379(m, cm, b+116, -2147483647)
	a = m.M
	if E == a8 {
		o = J
		goto a
	}
	Z = 0
	Fn3418(m, E, Z, Z, Z)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		o = J
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	if ba != 0 {
		o = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	o = J
	goto a
ah:
	cn = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[77])))
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if bc == 0 {
		goto ai
	}
	cp = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, d, bb)
	a = m.M
	k = cp
aj:
	if k != 0 {
		goto ak
	}
	o = 1795
	goto a
ai:
	cq = m.Env.PyObject_GetAttr(m, d, bb)
	a = m.M
	k = cq
	goto aj
ak:
	l = Fn3380(m, k, -1, 1)
	a = m.M
	if l == 0 {
		s = 1795
		p = k
		t = e
		u = Y
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto G
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	cr = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[78])))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if bg == 0 {
		goto al
	}
	ct = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, d, bf)
	a = m.M
	n = ct
am:
	if n != 0 {
		goto an
	}
	K = 1795
	v = l
	L = e
	q = 0
	goto i
al:
	cu = m.Env.PyObject_GetAttr(m, d, bf)
	a = m.M
	n = cu
	goto am
an:
	cv = m.Env.PyObject_SetItem(m, n, e, l)
	a = m.M
	if !(0 <= cv) {
		s = 1795
		p = n
		t = e
		u = l
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto H
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	if bi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		w = bl
		x = e
		goto h
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	w = bn
	x = e
	goto h
}
func Fn3855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, b, am, bw, G, an, V, ao, W, ap, bx, by, X, aq, Y, ar int32
	var H, bz, bA, bB, bC, bD, as, Z, aa, at, bE, au, av, ab, s, t int32
	var bF, bG, bH, bI, aw, w, g, f, n, bJ, ac, o, bK, ax, ad, ay int32
	var ae, az, bL, x, h, i, bM, aA, bN, aB, bO, bP, e, aC, aD, aE int32
	var aF, bQ, bR, bS, bT, p, aG, aH, aI, I, aJ, aK, aL, aM, aN, aO int32
	var af, bU, bV, bW, ag, y, bX, u, aP, aQ, aR, ah, aS, aT, ai, aU int32
	var aV, aj, aW, aX, bY, bZ, b0, z, b1, b2, b3, ak, q, J, b4, b5 int32
	var b6, aY, v, b7, b8, A, aZ, a0, a1, b9, ca, B, a2, a3, C, cb int32
	var a4, a5, c, d, cc, cd, ce, K, a6, a7, j, D, L, a8, a9, N int32
	var ba, bb, O, bc, bd, P, be, bf, Q, bg, bh, bi, bj, bk, al, bl int32
	var k, l, bm, bn, r, R, bo, bp, E, S, cf, cg, ch, T, bq, br int32
	var U, bs, bt, bu, F int32
	var ci int64
	_, _ = bB, ch
	bv = m.G0
	b = bv - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	am = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bw
	ci = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	if l3 == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto s
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto t
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 95727
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 27185
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, H+122245, b)
	a = m.M
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	bu = m.G1
	Fn3766(m, bu+95564, 194, bu+3044)
	a = m.M
	F = 0
f:
	m.G0 = b + 128
	return F
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = br
	if br != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 95727
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 27185
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, S+122245, b+32)
	a = m.M
	goto d
J:
	E = s + 2
	goto b
K:
	E = s + 3
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ac = bJ
L:
	o = *(*int32)(unsafe.Add(a, uint32(ac)))
	if o == 0 {
		goto M
	}
	bK = m.G5
	if o != bK {
		goto N
	}
M:
	ax = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ax != 0 {
		ac = ax
		goto L
	}
	ad = 0
	x = ad
	h = ad
	i = ad
O:
	bM = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[81])))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aB == 0 {
		goto P
	}
	bO = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, g, aA)
	a = m.M
	e = bO
Q:
	if e == 0 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+52))
	aE = *(*int32)(unsafe.Add(a, uint32(aC)+56))
	if aE == 0 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if aF == 0 {
		goto v
	}
	bQ = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, e, w)
	a = m.M
	p = bQ
w:
	if p == 0 {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	aI = *(*int32)(unsafe.Add(a, uint32(n)+92))
	I = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = x
	if I == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	if h == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if i == 0 {
		k = p
		l = g
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		k = p
		l = g
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		k = p
		l = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = p
	l = g
c:
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bm {
		r = k
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bn
	if bn != 0 {
		r = k
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	r = k
l:
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if R == 0 {
		F = r
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bo {
		F = r
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bp
	if bp != 0 {
		F = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	F = r
	goto f
y:
	as = (2 - l2) & 3
	if as == 0 {
		ab = l2
		goto R
	}
	Z = l2
	aa = b + 80 + l2<<2
	at = as
S:
	bE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bE == 0 {
		E = Z
		goto b
	}
	au = Z + 1
	av = at + -1
	if av != 0 {
		Z = au
		aa = aa + 4
		at = av
		goto S
	}
	ab = au
R:
	if uint32(l2+1) < 3 {
		goto g
	}
	s = ab
	t = b + 80 + ab<<2
T:
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	if bF == 0 {
		E = s
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bG != 0 {
		goto U
	}
	E = s + 1
	goto b
G:
	bC = m.G1
	bD = Fn3849(m, l3, an, b+64, b+80, l2, G, bC+95727)
	a = m.M
	if bD < 0 {
		goto d
	}
	goto y
s:
	if l2 != 2 {
		goto I
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aq {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aq + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ar {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	goto g
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	bx = m.G1
	by = Fn3849(m, l3, an, b+64, b+80, l2, G, bx+95727)
	a = m.M
	if by < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto y
H:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	goto t
U:
	bH = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if bH == 0 {
		goto J
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if bI == 0 {
		goto K
	}
	aw = s + 4
	if aw != 2 {
		s = aw
		t = t + 16
		goto T
	}
	goto g
N:
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ay + 1
Z:
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = az + 1
aa:
	bL = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	x = o
	h = ae
	i = bL
	goto O
P:
	bP = m.Env.PyObject_GetAttr(m, g, aA)
	a = m.M
	e = bP
	goto Q
u:
	Fn3749(m, e)
	a = m.M
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	bU = m.G39
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = Fn3858(m, n, bV)
	a = m.M
	if bW != 0 {
		goto ab
	}
	Fn3859(m, n, h, x, i)
	a = m.M
	j = af
	D = 196
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if L == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if N == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if P == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Q == 0 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bg {
		goto q
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh
	if bh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if j == 0 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto r
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	bk = m.G1
	Fn3766(m, bk+95564, D, bk+3044)
	a = m.M
	al = 0
	bl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bl == al {
		r = al
		goto l
	}
	k = al
	l = bl
	goto c
v:
	if aD == 0 {
		goto ac
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if bR != 0 {
		bS = Fn3856(m, e, w)
		a = m.M
		p = bS
		goto w
	}
ac:
	bT = Fn3857(m, e, w)
	a = m.M
	p = bT
	goto w
ab:
	ag = m.G1
	Fn3766(m, ag+95564, 196, ag+3044)
	a = m.M
	Fn3860(m, n, b+120, b+124, b+116)
	a = m.M
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3861(m, y, b+112, b+108, b+104)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[82])))
	u = Fn3760(m, bX)
	a = m.M
	if u == 0 {
		goto z
	}
	aP = Fn3862(m, u, w)
	a = m.M
	if aP == 0 {
		goto z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
B:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
C:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
D:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn3859(m, y, bY, bZ, b0)
	a = m.M
	Fn3859(m, n, h, x, i)
	a = m.M
	k = aP
	l = g
	goto c
z:
	Fn3749(m, u)
	a = m.M
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	b1 = m.G39
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = Fn3858(m, y, b2)
	a = m.M
	if b3 != 0 {
		goto ad
	}
	c = z
	d = 199
a:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn3859(m, y, cc, cd, ce)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3859(m, n, h, x, i)
	a = m.M
	if K == 0 {
		j = c
		D = d
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		j = c
		D = d
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	if a7 != 0 {
		j = c
		D = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	j = c
	D = d
	goto h
ad:
	ak = m.G1
	Fn3766(m, ak+95564, 199, ak+3044)
	a = m.M
	Fn3860(m, y, b+96, b+100, b+92)
	a = m.M
	q = 201
	J = m.Env.PyObject_Repr(m, w)
	a = m.M
	if J == 0 {
		c = z
		d = q
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[83])))
	b5 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b6 = m.G26
	if b5 == b6 {
		v = J
		goto ae
	}
	aY = Fn3863(m, J, b4)
	a = m.M
	if aY == 0 {
		c = z
		d = q
		goto a
	}
	v = aY
ae:
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[84])))
	A = m.Env.PyUnicode_Concat(m, b8, v)
	a = m.M
	if A == 0 {
		c = v
		d = q
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto E
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	b9 = m.G4
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	B = Fn3765(m, ca, b+68, -2147483647)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if B == 0 {
		c = a1
		d = q
		goto a
	}
	C = 0
	cb = m.G5
	Fn3799(m, B, C, C, cb)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		c = C
		d = q
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		c = C
		d = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = C
	d = q
	goto a
}
func Fn4394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, b, aq, bR, J, ar, aa, as, ab, at, bS, bT, ac, au, ad, av int32
	var K, bU, bV, bW, bX, bY, aw, ae, af, ax, bZ, ay, az, ag, t, u int32
	var b0, b1, b2, b3, aA, aB, l, L, b4, ah, b5, A, aC, aD, b6, b7 int32
	var b8, aE, i, b9, ca, ai, aj, aF, aG, aH, aI, v, aJ, B, aK, C int32
	var aL, aM, aN, aO, aP, ak, cb, cc, e, aQ, aR, aS, cd, ce, aT, aU int32
	var aV, aW, aX, N, cf, aY, cg, al, O, P, Q, aZ, R, c, D, f int32
	var n, ch, ci, a0, cj, am, a1, an, a2, ao, a3, ap, a4, a5, ck, cl int32
	var cm, a6, a7, cn, a8, co, a9, cp, cq, g, ba, bb, bc, bd, cr, cs int32
	var ct, cu, w, be, bf, d, bg, bh, bi, cv, bj, cw, bk, cx, cy, o int32
	var bl, bm, bn, cz, bo, cA, bp, cB, cC, h, bq, br, bs, bt, cD, cE int32
	var cF, cG, x, bu, bv, bw, bx, by, bz, S, E, T, U, bA, bB, p int32
	var q, r, bC, bD, j, k, bE, F, G, y, z, bF, bG, s, V, bH int32
	var bI, W, bJ, bK, H, X, cH, cI, cJ, Y, bL, bM, Z, bN, bO, bP int32
	var I int32
	var cK int64
	_, _ = bW, cJ
	bQ = m.G0
	b = bQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aq = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR
	cK = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cK
	if l3 == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto c
	}
	if J == 0 {
		goto r
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto s
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 15962
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27185
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, K+122245, b)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bN {
		goto i
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bO
	if bO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	bP = m.G1
	Fn4266(m, bP+15931, 392, bP+1361)
	a = m.M
	I = 0
e:
	m.G0 = b + 80
	return I
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bL {
		goto d
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bM
	if bM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 15962
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 27185
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, X+122245, b+32)
	a = m.M
	goto c
O:
	H = t + 2
	goto b
P:
	H = t + 3
	goto b
f:
	aB = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b4 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[87])))
	ah = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[88])))
	b5 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b4, ah, b5)
	a = m.M
	if A == 0 {
		goto Q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		i = A
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
	i = A
t:
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ca = m.G27
	if b9 == ca {
		goto R
	}
	v = 0
	aJ = -2147483647
	B = i
	aK = b + 60
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	C = Fn4260(m, B, aK, aJ)
	a = m.M
	if v == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	aP = 407
	ak = 0
	if C == ak {
		j = ak
		k = aP
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	e = Fn4260(m, cc, b+60, -2147483647)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if e == 0 {
		j = ak
		k = aP
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = m.G28
	if aS == cd {
		goto T
	}
	ce = m.G29
	if aS != ce {
		goto U
	}
T:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if aT <= 1073741823 {
		goto V
	}
	R = 0
	c = e
	D = 0
k:
	f = 0
	n = R
W:
	if D != 0 {
		goto X
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = m.G28
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ch != ci {
		goto Y
	}
	if a0 <= n {
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(cj+n<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a1 < 1073741824 {
		ao = am
		a3 = a1
		goto w
	}
	ap = am
x:
	d = ap
	bg = n + 1
Z:
	if f == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	cv = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[90])))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if bk == 0 {
		goto aa
	}
	cx = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, d, bj)
	a = m.M
	o = cx
ab:
	if o != 0 {
		goto ac
	}
	p = d
	q = c
	r = 408
h:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		j = p
		k = r
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		j = p
		k = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = p
	k = r
a:
	bE = m.G1
	Fn4266(m, bE+15931, k, bE+1361)
	a = m.M
	F = j
	G = 0
m:
	if F == 0 {
		s = G
		goto n
	}
	y = F
	z = G
o:
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		s = z
		goto n
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bG
	if bG != 0 {
		s = z
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = z
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		I = s
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bJ {
		I = s
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bK
	if bK != 0 {
		I = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	I = s
	goto e
y:
	aw = (2 - l2) & 3
	if aw == 0 {
		ag = l2
		goto ad
	}
	ae = l2
	af = b + 72 + l2<<2
	ax = aw
ae:
	bZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if bZ == 0 {
		H = ae
		goto b
	}
	ay = ae + 1
	az = ax + -1
	if az != 0 {
		ae = ay
		af = af + 4
		ax = az
		goto ae
	}
	ag = ay
ad:
	if uint32(l2+1) < 3 {
		goto f
	}
	t = ag
	u = b + 72 + ag<<2
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if b0 == 0 {
		H = t
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if b1 != 0 {
		goto ag
	}
	H = t + 1
	goto b
L:
	bX = m.G1
	bY = Fn4368(m, l3, ar, b+56, b+72, l2, J, bX+15962)
	a = m.M
	if bY < 0 {
		goto c
	}
	goto y
r:
	if l2 != 2 {
		goto N
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = au + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = av + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	goto f
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < at {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = at + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	bS = m.G1
	bT = Fn4368(m, l3, ar, b+56, b+72, l2, J, bS+15962)
	a = m.M
	if bT < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto y
M:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < as {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = as + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	goto s
ag:
	b2 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if b2 == 0 {
		goto O
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if b3 == 0 {
		goto P
	}
	aA = t + 4
	if aA != 2 {
		t = aA
		u = u + 16
		goto af
	}
	goto f
z:
	j = 0
	k = 407
	goto a
Q:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto al
	}
	b6 = m.G13
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aD, b7)
	a = m.M
	if b8 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aE = Fn4269(m, ah)
	a = m.M
	if aE == 0 {
		goto z
	}
	i = aE
	goto t
R:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
am:
	aG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aG + 1
an:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	v = aj
	aJ = 2
	B = ai
	aK = b + 56
	goto S
q:
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto B
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	if T == 0 {
		j = S
		k = U
		goto a
	}
	p = S
	q = T
	r = U
	goto h
C:
	if 1073741823 < al {
		R = O
		c = P
		D = Q
		goto k
	}
	aZ = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		R = O
		c = P
		D = Q
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	R = O
	c = P
	D = Q
	goto k
U:
	aW = 0
	aX = 407
	N = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if N != 0 {
		goto ao
	}
	S = aW
	E = e
	T = 0
	U = aX
	goto q
V:
	aU = aT + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	aV = 0
	al = aU
	O = aV
	P = e
	Q = aV
	goto C
ao:
	cf = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cf)+112))
	if aY == 0 {
		S = aW
		E = e
		T = N
		U = aX
		goto q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	al = cg
	O = -1
	P = N
	Q = aY
	goto C
D:
	S = d
	E = by
	T = c
	U = bz
	goto q
ap:
	cz = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[90])))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if bp == 0 {
		goto aq
	}
	cB = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, d, bo)
	a = m.M
	h = cB
ar:
	if h != 0 {
		goto as
	}
	p = d
	q = c
	r = 409
	goto h
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	cn = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[90])))
	co = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if a9 == 0 {
		goto at
	}
	cp = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, L, a8)
	a = m.M
	g = cp
au:
	if g != 0 {
		goto av
	}
	j = f
	k = 410
	goto a
X:
	a4 = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if a4 != 0 {
		d = a4
		bg = n
		goto Z
	}
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto g
	}
	ck = m.G18
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = Fn4290(m, a5, cl)
	a = m.M
	if cm != 0 {
		goto aw
	}
	p = f
	q = c
	r = 407
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(ao))) = a3 + 1
	ap = ao
	goto x
Y:
	if a0 <= n {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+16+n<<2)))
	a2 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a2 {
		ap = an
		goto x
	}
	ao = an
	a3 = a2
	goto w
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
at:
	cq = m.Env.PyObject_GetAttr(m, L, a8)
	a = m.M
	g = cq
	goto au
av:
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+52))
	bc = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	if bc == 0 {
		goto F
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if bd == 0 {
		goto F
	}
	cr = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, g, l)
	a = m.M
	w = cr
G:
	if w != 0 {
		goto ax
	}
	p = f
	q = g
	r = 410
	goto h
F:
	if bb == 0 {
		goto ay
	}
	cs = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if cs != 0 {
		ct = Fn4270(m, g, l)
		a = m.M
		w = ct
		goto G
	}
ay:
	cu = Fn4271(m, g, l)
	a = m.M
	w = cu
	goto G
ax:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		F = f
		G = w
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		F = f
		G = w
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	F = f
	G = w
	goto m
aa:
	cy = m.Env.PyObject_GetAttr(m, d, bj)
	a = m.M
	o = cy
	goto ab
ac:
	bl = m.Env.PySequence_Contains(m, o, l)
	a = m.M
	if !(0 <= bl) {
		by = o
		bz = 408
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if bl != 1 {
		f = d
		n = bg
		goto W
	}
	goto ap
aq:
	cC = m.Env.PyObject_GetAttr(m, d, bo)
	a = m.M
	h = cC
	goto ar
as:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+56))
	if bs == 0 {
		goto I
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt == 0 {
		goto I
	}
	cD = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, h, l)
	a = m.M
	x = cD
J:
	if x != 0 {
		goto az
	}
	by = h
	bz = 409
	goto D
I:
	if br == 0 {
		goto aA
	}
	cE = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if cE != 0 {
		cF = Fn4270(m, h, l)
		a = m.M
		x = cF
		goto J
	}
aA:
	cG = Fn4271(m, h, l)
	a = m.M
	x = cG
	goto J
az:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bw <= 1073741823) {
		y = d
		z = x
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		y = d
		z = x
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = d
	z = x
	goto o
}
func Fn4788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bx, b, ai, A, aj, P, ak, Q, al, R, am, by, bz, S, an int32
	var T, ao, U, ap, B, bA, bB, bC, bD, bE, aq, ar, V, W, bF, X int32
	var Y, n, o, bG, bH, bI, bJ, as, bK, at, bL, c, k, bM, au, bN int32
	var bO, p, av, aw, bP, ax, bQ, bR, u, v, ay, az, Z, aa, aA, aB int32
	var j, C, l, D, d, aC, aD, aE, aF, bS, bT, ab, bU, aG, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, E, f, b6, aH, b7, aI, b8 int32
	var b9, e, aJ, ac, ca, aK, aL, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, F, cm, G, ad, aM, g, aN, cn, co, aO, cp, cq, aP, aQ int32
	var aR, aS, aT, w, aU, aV, aW, aX, cr, cs, x, aY, aZ, ae, a0, a1 int32
	var a2, ct, a3, cu, a4, cv, cw, a5, af, a6, a7, a8, q, r, a9, ba int32
	var bb, bc, ag, bd, be, bf, bg, h, i, bh, s, t, bi, bj, H, bk int32
	var bl, I, bm, bn, J, bo, bp, y, K, cx, cy, cz, L, bq, br, N int32
	var bs, bt, O, bu, bv, bw, z int32
	var cA, cB int64
	_, _ = bC, cz
	ah = 0
	bx = m.G0
	b = bx - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ai = m.G1
	cA = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	if l3 == ah {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto q
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 46091
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27185
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, B+122245, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	bw = m.G1
	Fn4655(m, bw+46064, 159, bw+2246)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 46091
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 27185
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, K+122245, b+32)
	a = m.M
	goto c
L:
	y = o + 2
	goto b
M:
	y = o + 3
	goto b
N:
	y = l2 + W
	goto b
f:
	bK = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[93])))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if au == 0 {
		goto O
	}
	bN = m.T0[au].(func(*base.Module, int32, int32) int32)(m, k, at)
	a = m.M
	p = bN
P:
	if p != 0 {
		goto Q
	}
	bg = 164
R:
	h = bg
	i = 0
a:
	bh = m.G1
	Fn4655(m, bh+46064, h, bh+2246)
	a = m.M
	s = 0
	t = i
t:
	if t == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		z = s
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		z = s
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		z = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = s
	goto e
u:
	aq = 3
	ar = l2 & aq
	if ar == aq {
		Y = l2
		goto S
	}
	V = b + 56 + l2<<2
	W = 0
T:
	bF = *(*int32)(unsafe.Add(a, uint32(V)))
	if bF == 0 {
		goto N
	}
	X = W + 1
	if ar^X != 3 {
		V = V + 4
		W = X
		goto T
	}
	Y = l2 + X
S:
	if uint32(l2) < 3 {
		goto f
	}
	n = b + 56 + Y<<2
	o = Y
U:
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if bG == 0 {
		y = o
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bH != 0 {
		goto V
	}
	y = o + 1
	goto b
I:
	bD = m.G1
	bE = Fn4764(m, l3, aj, b+80, b+56, l2, A, bD+46091)
	a = m.M
	if bE < 0 {
		goto c
	}
	goto u
q:
	if l2 != 3 {
		goto K
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	goto f
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	by = m.G1
	bz = Fn4764(m, l3, aj, b+80, b+56, l2, A, by+46091)
	a = m.M
	if bz < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto r
J:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	goto s
V:
	bI = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bI == 0 {
		goto L
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bJ == 0 {
		goto M
	}
	as = o + 4
	if as != 3 {
		n = n + 16
		o = as
		goto U
	}
	goto f
O:
	bO = m.Env.PyObject_GetAttr(m, k, at)
	a = m.M
	p = bO
	goto P
Q:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	bP = m.G5
	if p != bP {
		af = 0
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
ac:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = m.G27
	if bQ == bR {
		goto ad
	}
	j = 0
	C = b + 84
	l = c
	D = -2147483646
l:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	d = Fn4652(m, l, C, D)
	a = m.M
	if j == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if d != 0 {
		goto ae
	}
	bg = 165
	goto R
y:
	h = 167
	i = d
	goto a
z:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto y
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if q == 0 {
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bc
	if bc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	ag = 167
	if r == 0 {
		h = ag
		i = d
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		h = ag
		i = d
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = be
	if be != 0 {
		h = ag
		i = d
		goto a
	}
	bf = r
	goto z
w:
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		s = a6
		t = af
		goto t
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	s = a8
	t = af
	goto t
ad:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ay + 1
af:
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = az + 1
ag:
	Z = 3
	aa = b + 80
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		j = v
		C = aa
		l = u
		D = Z
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		j = v
		C = aa
		l = u
		D = Z
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = v
	C = aa
	l = u
	D = Z
	goto l
ae:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+87)))
	if bT&16 != 0 {
		goto ah
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = m.G26
	if ab != bU {
		goto ai
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		f = c
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
	f = c
B:
	b6 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[94])))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aI == 0 {
		goto aj
	}
	b8 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, d, aH)
	a = m.M
	e = b8
ak:
	aJ = 0
	if e != 0 {
		goto al
	}
	q = 0
	r = aJ
	goto n
ah:
	ct = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[93])))
	cu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cu)+76))
	if a4 == 0 {
		goto am
	}
	cv = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, k, a3, d)
	a = m.M
	a5 = cv
an:
	if 0 <= a5 {
		af = d
		goto w
	}
	h = 169
	i = d
	goto a
ai:
	bV = m.G24
	if ab != bV {
		goto ao
	}
	bW = m.G24
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+44))
	bY = m.T0[bX].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = bY
C:
	if E == 0 {
		goto y
	}
	f = E
	goto B
ao:
	bZ = m.G25
	if ab == bZ {
		b0 = m.G25
		b1 = *(*int32)(unsafe.Add(a, uint32(b0)+44))
		b2 = m.T0[b1].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		E = b2
		goto C
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[95])))
	b5 = m.Env.PyObject_Format(m, c, b4)
	a = m.M
	E = b5
	goto C
aj:
	b9 = m.Env.PyObject_GetAttr(m, d, aH)
	a = m.M
	e = b9
	goto ak
al:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = m.G26
	if ac != ca {
		goto ap
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK <= 1073741823 {
		goto aq
	}
	g = e
p:
	aN = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	aO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	cp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aQ = 25
	aR = 31
	aS = 2
	aT = 7
	w = Fn4770(m, b+80, 4, cp+cq+44, aP<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(aP)>>(uint(aS)%32))&aT|(aO<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(aO)>>(uint(aS)%32))&aT))
	a = m.M
	if w != 0 {
		goto ar
	}
	q = 0
	r = g
	goto n
D:
	if 1073741823 < ad {
		g = G
		goto p
	}
	aM = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		g = G
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = G
	goto p
ap:
	cb = m.G24
	if ac != cb {
		goto as
	}
	cc = m.G24
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+44))
	ce = m.T0[cd].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = ce
E:
	if F == 0 {
		q = e
		r = aJ
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	G = F
	ad = cm
	goto D
aq:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	G = e
	ad = aL
	goto D
as:
	cf = m.G25
	if ac == cf {
		cg = m.G25
		ch = *(*int32)(unsafe.Add(a, uint32(cg)+44))
		ci = m.T0[ch].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		F = ci
		goto E
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[95])))
	cl = m.Env.PyObject_Format(m, e, ck)
	a = m.M
	F = cl
	goto E
ar:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	x = Fn4652(m, cs, b+76, -2147483647)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto H
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	ae = 167
	if x == 0 {
		h = ae
		i = d
		goto a
	}
	a0 = 0
	Fn4688(m, x, a0, a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		h = ae
		i = d
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		h = ae
		i = d
		goto a
	}
	bf = x
	goto z
am:
	cw = m.Env.PyObject_SetAttr(m, k, a3, d)
	a = m.M
	a5 = cw
	goto an
}
func Fn5951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, b, ab, bC, z, ac, H, ad, I, ae, J, bD, bE, K, af, L int32
	var ag, A, bF, bG, bH, N, bI, bJ, ah, O, P, ai, bK, aj, ak, Q int32
	var p, q, bL, bM, bN, bO, al, am, bP, B, bQ, R, bR, t, an, ao int32
	var bS, bT, bU, ap, e, bV, bW, S, T, aq, ar, as, at, au, u, r int32
	var av, bX, bY, aw, c, ax, ay, az, aA, aB, bZ, U, b0, v, aC, aD int32
	var b1, b2, b3, aE, f, b4, b5, V, W, aF, aG, aH, aI, s, w, aJ int32
	var aK, aL, d, aM, aN, aO, aP, aQ, X, b6, aR, aS, aT, Y, b7, aU int32
	var b8, b9, i, aV, aW, aX, aY, aZ, ca, cb, cc, cd, a0, ce, cf, a1 int32
	var a2, a3, a4, j, cg, a5, ch, a6, ci, cj, k, a7, a8, a9, ba, bb int32
	var ck, bc, cl, bd, cm, cn, be, bf, bg, bh, g, l, bi, bj, bk, bl int32
	var bm, Z, aa, bn, n, o, bo, bp, bq, br, h, C, bs, bt, D, bu int32
	var bv, x, E, co, cp, cq, F, bw, bx, G, by, bz, bA, y int32
	var cr int64
	_, _ = bH, cq
	bB = m.G0
	b = bB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ab = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	cr = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	if l3 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto r
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto s
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 71853
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 27185
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, A+122245, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		goto i
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	if bz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	bA = m.G1
	Fn5788(m, bA+71814, 499, bA+2753)
	a = m.M
	y = 0
e:
	m.G0 = b + 80
	return y
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 71853
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27185
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, E+122245, b+32)
	a = m.M
	goto c
L:
	x = p + 2
	goto a
M:
	x = p + 3
	goto a
f:
	am = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bQ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[100])))
	R = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[101])))
	bR = *(*int32)(unsafe.Add(a, uint32(R)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, R, bR)
	a = m.M
	if t == 0 {
		goto N
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		e = t
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
	e = t
t:
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bW = m.G27
	if bV == bW {
		goto O
	}
	au = b + 68
	u = e
	r = 0
	av = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	aw = 0
	c = Fn5779(m, u, au, av, aw)
	a = m.M
	if r == aw {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if c == 0 {
		goto k
	}
	aB = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[100])))
	U = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[103])))
	b0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, U, b0)
	a = m.M
	if v == 0 {
		goto Q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		f = v
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aC + 1
	f = v
v:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b5 = m.G27
	if b4 == b5 {
		goto R
	}
	s = 0
	w = f
	aJ = b + 68
	aK = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aL = 0
	d = Fn5779(m, w, aJ, aK, aL)
	a = m.M
	if s == aL {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if d == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
T:
	X = 0
	b6 = m.G5
	aR = Fn5944(m, c, b6)
	a = m.M
	if X <= aR {
		goto U
	}
	g = X
	l = c
g:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto x
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if g == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	bm = m.G1
	Fn5788(m, bm+71814, 502, bm+2753)
	a = m.M
	n = 0
	o = d
o:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto y
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if o == 0 {
		h = n
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		h = n
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if br != 0 {
		h = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = n
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		y = h
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		y = h
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	if bv != 0 {
		y = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	y = h
	goto e
z:
	ah = (2 - l2) & 3
	if ah == 0 {
		Q = l2
		goto V
	}
	O = l2
	P = b + 56 + l2<<2
	ai = ah
W:
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if bK == 0 {
		x = O
		goto a
	}
	aj = O + 1
	ak = ai + -1
	if ak != 0 {
		O = aj
		P = P + 4
		ai = ak
		goto W
	}
	Q = aj
V:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = Q
	q = b + 56 + Q<<2
X:
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if bL == 0 {
		x = p
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bM != 0 {
		goto Y
	}
	x = p + 1
	goto a
I:
	N = 0
	bI = m.G1
	bJ = Fn5889(m, l3, ac, b+64, N, b+56, l2, z, bI+71853, N)
	a = m.M
	if bJ < N {
		goto c
	}
	goto z
r:
	if l2 != 2 {
		goto K
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	goto f
s:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = 0
	bD = m.G1
	bE = Fn5889(m, l3, ac, b+64, J, b+56, l2, z, bD+71853, J)
	a = m.M
	if bE < J {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
J:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto s
Y:
	bN = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bN == 0 {
		goto L
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bO == 0 {
		goto M
	}
	al = p + 4
	if al != 2 {
		p = al
		q = q + 16
		goto X
	}
	goto f
q:
	bn = m.G1
	Fn5788(m, bn+71814, Z, bn+2753)
	a = m.M
	n = 0
	o = aa
	goto o
m:
	Z = 501
	aa = 0
	goto q
A:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		n = bf
		o = d
		goto o
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	n = bh
	o = d
	goto o
b:
	ck = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[102])))
	cl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cl)+76))
	if bd == 0 {
		goto ad
	}
	cm = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, B, bc, d)
	a = m.M
	be = cm
ae:
	if 0 <= be {
		goto A
	}
	Z = 509
	aa = d
	goto q
B:
	cg = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[104])))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if a6 == 0 {
		goto af
	}
	ci = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	k = ci
ag:
	if k != 0 {
		goto ah
	}
	g = 0
	l = j
	goto g
k:
	a4 = m.G1
	Fn5788(m, a4+71814, 500, a4+2753)
	a = m.M
	h = 0
	goto h
N:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto ai
	}
	bS = m.G13
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, ao, bT)
	a = m.M
	if bU == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	ap = Fn5791(m, R)
	a = m.M
	if ap == 0 {
		goto k
	}
	e = ap
	goto t
O:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
aj:
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
ak:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto C
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	au = b + 64
	u = S
	r = T
	av = 3
	goto P
Q:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto al
	}
	b1 = m.G13
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aD, b2)
	a = m.M
	if b3 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aE = Fn5791(m, U)
	a = m.M
	if aE == 0 {
		goto m
	}
	f = aE
	goto v
R:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aF + 1
am:
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
an:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto D
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	s = W
	w = V
	aJ = b + 64
	aK = 2
	goto S
U:
	if aR != 0 {
		goto ao
	}
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[102])))
	Y = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[105])))
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aU == 0 {
		goto ap
	}
	b8 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, Y, aT)
	a = m.M
	i = b8
aq:
	if i == 0 {
		g = X
		l = c
		goto g
	}
	aV = Fn5944(m, c, i)
	a = m.M
	if 0 <= aV {
		goto ar
	}
	g = i
	l = c
	goto g
as:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a3 != 0 {
		j = a3
		goto B
	}
	Z = 502
	aa = d
	goto q
ao:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
ap:
	b9 = m.Env.PyObject_GetAttr(m, Y, aT)
	a = m.M
	i = b9
	goto aq
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto E
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if aV != 0 {
		goto b
	}
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[104])))
	cc = m.Env.PyObject_GetOptionalAttr(m, c, cb, b+64)
	a = m.M
	if cc != 0 {
		goto as
	}
	cd = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < a0 {
		goto at
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = a0 + 1
at:
	cf = m.G5
	j = cf
	goto B
af:
	cj = m.Env.PyObject_GetAttr(m, d, a5)
	a = m.M
	k = cj
	goto ag
ah:
	a7 = Fn5944(m, j, k)
	a = m.M
	if a7 < 0 {
		g = k
		l = j
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto H
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if a7 == 0 {
		goto A
	}
	goto b
ad:
	cn = m.Env.PyObject_SetAttr(m, B, bc, d)
	a = m.M
	be = cn
	goto ae
}
func Fn7748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, a6, b, a7, d, c, a8, a9, ac, h, i, ad, ae, j, k, af int32
	var ba, ag, ah, ai, bb, bc, l, aj, n, ak, bd, al, am, be, bf, bg int32
	var o, an, bh, p, ao, bi, q, ap, bj, r, aq, bk, s, ar, bl, t int32
	var as, bm, u, at, bn, v, au, bo, w, av, bp, x, aw, bq, y, ax int32
	var br, z, ay, bs, A, az, bt, B, aA, bu, C, aB, bv, D, aC, bw int32
	var E, aD, bx, F, aE, by, G, aF, bz, H, aG, bA, I, aH, bB, J int32
	var aI, bC, K, aJ, bD, L, aK, bE, N, aL, bF, O, aM, bG, P, aN int32
	var bH, Q, aO, bI, R, aP, bJ, S, aQ, bK, T, aR, bL, U, aS, bM int32
	var V, aT, bN, W, aU, bO, aV, bP, bQ, bR, bS, bT, X, bU, bV, bW int32
	var bX, aW, e, bY, bZ, b0, Y, Z, f, aX, aY, aZ, a0, b1, a1, b2 int32
	var aa, g, a2, a3, b3, a4, a5 int32
	_, _, _ = bT, bX, b0
	ab = 0
	a6 = m.G0
	b = a6 - 352
	m.G0 = b
	base.MemoryFill(m, b+208, ab, int32(140))
	a7 = m.G1
	base.MemoryCopy(m, b+64, a7+843856, int32(144))
	if l3 == ab {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if a9&4 == 0 {
		goto h
	}
	ac = l1 + l2<<2
	h = 0
i:
	i = h << 2
	ad = *(*int32)(unsafe.Add(a, uint32(l3+16+i)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ae == 0 {
		goto j
	}
	j = b + 208
	k = b + 64 | 4
	af = ae
k:
	ba = *(*int32)(unsafe.Add(a, uint32(af)))
	if ba == ad {
		goto l
	}
	ag = 4
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if ah != 0 {
		j = j + ag
		k = k + ag
		af = ah
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	ai = b + 64
	bb = m.G1
	bc = Fn7689(m, ad, ai, ai, b+348, bb+69320)
	a = m.M
	switch bc + 1 {
	case 0:
		goto a
	default:
	case 2:
		goto m
	}
f:
	al = h + 1
	if al != d {
		h = al
		goto i
	}
n:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bg != 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o
o:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bh != 0 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = p
q:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bi != 0 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = q
s:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bj != 0 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = r
u:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bk != 0 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ar + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = s
w:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bl != 0 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = as + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = t
y:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bm != 0 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+32))
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = u
A:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bn != 0 {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+36))
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = v
C:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bo != 0 {
		goto E
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+40))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = w
E:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bp != 0 {
		goto G
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aw + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = x
G:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bq != 0 {
		goto I
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
I:
	br = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if br != 0 {
		goto K
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ay + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = z
K:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if bs != 0 {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+56))
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = az + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = A
M:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if bt != 0 {
		goto O
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aA + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = B
O:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if bu != 0 {
		goto Q
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aB {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aB + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = C
Q:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if bv != 0 {
		goto S
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = D
S:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if bw != 0 {
		goto U
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = E
U:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if bx != 0 {
		goto W
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aE + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = F
W:
	by = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if by != 0 {
		goto Y
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aF {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aF + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = G
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bz != 0 {
		goto aa
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aG {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aG + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = H
aa:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bA != 0 {
		goto ac
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aH + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = I
ac:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bB != 0 {
		goto ae
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aI {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aI + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = J
ae:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bC != 0 {
		goto ag
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aJ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = K
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if bD != 0 {
		goto ai
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aK {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aK + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = L
ai:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if bE != 0 {
		goto ak
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aL + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = N
ak:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if bF != 0 {
		goto am
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aM + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = O
am:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if bG != 0 {
		goto ao
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aN + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = P
ao:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if bH != 0 {
		goto aq
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+116))
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aO {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aO + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = Q
aq:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if bI != 0 {
		goto as
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aP {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aP + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = R
as:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if bJ != 0 {
		goto au
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aQ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = S
au:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if bK != 0 {
		goto aw
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aR + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = T
aw:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if bL != 0 {
		goto ay
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+132))
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aS {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aS + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = U
ay:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if bM != 0 {
		goto aA
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+136))
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aT {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aT + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = V
aA:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if bN != 0 {
		goto aC
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+140))
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aU {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aU + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = W
aC:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bO != 0 {
		goto aE
	}
	aV = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV + 69320
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bQ
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, aV+107563, b+48)
	a = m.M
	Y = 0
g:
	Z = Y
aF:
	f = *(*int32)(unsafe.Add(a, uint32(b+208+Z)))
	if f == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	aZ = Z + 4
	if aZ != 140 {
		Z = aZ
		goto aF
	}
	a0 = m.G1
	Fn7562(m, a0+69279, 1245, a0+2283)
	a = m.M
	a5 = 0
aG:
	m.G0 = b + 352
	return a5
aE:
	b1 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < a1 {
		goto aH
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = a1 + 1
aH:
	aa = 0
aI:
	g = *(*int32)(unsafe.Add(a, uint32(b+208+aa)))
	if g == 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	b3 = m.G5
	a4 = aa + 4
	if a4 != 140 {
		aa = a4
		goto aI
	}
	a5 = b3
	goto aG
e:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + 69320
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e + 27185
	bY = m.G10
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, e+122245, b+16)
	a = m.M
	Y = aW
	goto g
a:
	Y = 0
	goto g
d:
	if l2 != 0 {
		goto e
	}
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 69320
	bU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, X+107563, b)
	a = m.M
	goto a
h:
	am = 0
	be = m.G1
	bf = Fn7691(m, l3, b+64, b+208, am, d, be+69320, 1)
	a = m.M
	if bf < am {
		goto a
	}
	goto n
m:
	n = *(*int32)(unsafe.Add(a, uint32(ac+i)))
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
aJ:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(b+208+bd<<2))) = n
	goto f
l:
	l = *(*int32)(unsafe.Add(a, uint32(ac+i)))
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aj + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	goto f
}
func Fn9003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bP, b, ad, L, ae, bQ, bR, q, bS, af, bT, ag, N, ah, bU int32
	var ai, bV, aj, O, ak, bW, al, bX, am, bY, r, bZ, an, b0, ao, b1 int32
	var D, E, b2, b3, b4, ap, aq, F, ar, as, G, at, au, av, d, H int32
	var P, aw, b5, Q, b6, x, ax, ay, b7, b8, b9, az, c, ca, aA, cb int32
	var R, cc, y, aB, aC, cd, ce, cf, aD, g, cg, ch, S, T, aE, aF int32
	var aG, aH, z, aI, s, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, o, aS int32
	var ci, U, cj, A, aT, aU, ck, cl, cm, aV, h, cn, aW, co, aX, cp int32
	var cq, e, V, aY, aZ, cr, cs, ct, cu, a0, a1, a2, a3, a4, a5, t int32
	var cv, cw, W, X, a6, a7, a8, a9, B, u, ba, bb, Y, bc, bd, be int32
	var bf, bg, bh, Z, bi, f, cx, bj, cy, cz, bk, bl, bm, bn, cA, cB int32
	var cC, cD, v, aa, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, ab, i int32
	var j, k, l, n, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, w, bI int32
	var p, I, bJ, bK, J, bL, bM, K, bN, bO, C int32
	var cE, cF int64
	_ = b4
	ac = 0
	bP = m.G0
	b = bP - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ad = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cF
	if l3 == ac {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L <= -1 {
		goto a
	}
	if L == 0 {
		goto p
	}
	if l2 != 0 {
		goto q
	}
	ae = 0
	bQ = m.G1
	bR = Fn8994(m, l3, l1+l2<<2, b+32, b+48, ae, L, bQ+22743)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bR < ae {
		goto O
	}
	if q != 0 {
		N = q
		goto P
	}
	bS = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < af {
		goto Q
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = af + 1
Q:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	N = ag
P:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah != 0 {
		O = ah
		goto R
	}
	bU = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ai {
		goto S
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = ai + 1
S:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	O = aj
R:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak != 0 {
		d = N
		H = ak
		P = O
		goto r
	}
	bW = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < al {
		goto T
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = al + 1
T:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	d = N
	H = am
	P = O
r:
	aw = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[109])))
	Q = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[110])))
	b6 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b5, Q, b6)
	a = m.M
	if x == 0 {
		goto U
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		c = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
	c = x
s:
	ca = m.G5
	if H == ca {
		goto V
	}
	aA = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[109])))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[111])))
	cc = *(*int32)(unsafe.Add(a, uint32(R)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cb, R, cc)
	a = m.M
	if y == 0 {
		goto W
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		g = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
	g = y
t:
	cg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ch = m.G27
	if cg == ch {
		goto X
	}
	z = g
	aI = -2147483647
	s = 0
	aJ = b + 36
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	aK = Fn8876(m, z, aJ, aI)
	a = m.M
	if s == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if aK == 0 {
		goto f
	}
	o = aK
v:
	aS = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[109])))
	U = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[112])))
	cj = *(*int32)(unsafe.Add(a, uint32(U)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ci, U, cj)
	a = m.M
	if A == 0 {
		goto Z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		h = A
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aT + 1
	h = A
w:
	cn = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[113])))
	co = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aX == 0 {
		goto aa
	}
	cp = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, h, aW)
	a = m.M
	e = cp
ab:
	V = 688
	if e == 0 {
		bs = h
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	cr = m.G22
	if d == cr {
		goto z
	}
	cs = m.G21
	if d == cs {
		goto z
	}
	ct = m.G5
	if d != ct {
		goto ac
	}
z:
	cu = m.G22
	a2 = base.B2i32(d == cu)
ad:
	if a2 == 0 {
		goto ae
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		t = d
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a3 + 1
	t = d
A:
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cw = m.G27
	if cv == cw {
		goto af
	}
	B = e
	u = 0
	ba = b + 36
	bb = -2147483646
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	Y = Fn8876(m, B, ba, bb)
	a = m.M
	if u == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto B
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	if bf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	Z = 0
	if Y == Z {
		bs = Z
		goto x
	}
	bi = 685
	f = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if f == 0 {
		bt = Z
		bu = bi
		bv = Y
		goto D
	}
	cx = m.G30
	bj = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < bj {
		goto ah
	}
	cy = m.G30
	*(*int32)(unsafe.Add(a, uint32(cy))) = bj + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	cz = m.G30
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cz
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+52))
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+56))
	if bm == 0 {
		goto E
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if bn == 0 {
		goto E
	}
	cA = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	v = cA
F:
	if v != 0 {
		goto ai
	}
	aa = 0
	i = f
	j = aa
	k = bi
	l = aa
	n = aa
c:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if n == 0 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto h
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if l == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if j == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if i == 0 {
		w = k
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		w = k
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		w = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	w = k
b:
	bI = m.G1
	Fn8890(m, bI+22728, w, bI+2197)
	a = m.M
	p = 0
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if I == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bK
	if bK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bL {
		goto m
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bM
	if bM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		C = p
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		C = p
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bO
	if bO != 0 {
		C = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	C = p
d:
	m.G0 = b + 64
	return C
a:
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if F == 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	av = m.G1
	Fn8890(m, av+22728, 669, av+2197)
	a = m.M
	C = 0
	goto d
O:
	if q == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 22743
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27185
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, E+122245, b)
	a = m.M
	goto a
p:
	if l2 != 0 {
		goto q
	}
	bY = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(bY)))
	if r < 1073741824 {
		goto aj
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bZ
ak:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b0
H:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	d = D
	H = D
	P = D
	goto r
al:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = r + 2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	if 1073741821 < r {
		goto H
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = r + 3
	goto H
aj:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	if r != 1073741823 {
		goto al
	}
	goto ak
U:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto I
	}
	b7 = m.G13
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, ay, b8)
	a = m.M
	if b9 != 0 {
		goto am
	}
	w = 685
	goto b
I:
	az = Fn8893(m, Q)
	a = m.M
	if az != 0 {
		c = az
		goto s
	}
	w = 685
	goto b
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
J:
	ab = 0
	i = ab
	j = ab
	k = bw
	l = ab
	n = bx
	goto c
f:
	bw = 687
	bx = 0
	goto J
V:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		o = aP
		goto v
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	o = aR
	goto v
W:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto an
	}
	cd = m.G13
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aC, ce)
	a = m.M
	if cf == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aD = Fn8893(m, R)
	a = m.M
	if aD == 0 {
		goto f
	}
	g = aD
	goto t
X:
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aE {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aE + 1
ao:
	aF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aF {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aF + 1
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto K
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	z = S
	aI = 2
	s = T
	aJ = b + 32
	goto Y
L:
	bw = 688
	bx = o
	goto J
Z:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto aq
	}
	ck = m.G13
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, aU, cl)
	a = m.M
	if cm == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aV = Fn8893(m, U)
	a = m.M
	if aV == 0 {
		goto L
	}
	h = aV
	goto w
aa:
	cq = m.Env.PyObject_GetAttr(m, h, aW)
	a = m.M
	e = cq
	goto ab
D:
	i = 0
	j = bt
	k = bu
	l = bv
	n = o
	goto c
x:
	bt = bs
	bu = V
	bv = 0
	goto D
ac:
	a0 = 0
	a1 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if a0 <= a1 {
		a2 = a1
		goto ad
	}
	i = e
	j = 0
	k = V
	l = a0
	n = o
	goto c
ae:
	a4 = 0
	a5 = m.Env.PyLong_FromLong(m, a4)
	a = m.M
	if a5 != 0 {
		t = a5
		goto A
	}
	i = e
	j = 0
	k = V
	l = a4
	n = o
	goto c
af:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a6 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a6 + 1
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a7 + 1
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto M
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	B = W
	u = X
	ba = b + 32
	bb = 3
	goto ag
E:
	if bl == 0 {
		goto at
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if cB != 0 {
		cC = Fn8898(m, c, f)
		a = m.M
		v = cC
		goto F
	}
at:
	cD = Fn8899(m, c, f)
	a = m.M
	v = cD
	goto F
ai:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto N
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		p = v
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		p = v
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = v
	goto k
}
func Fn9020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bw, b, af, w, ag, K, ah, L, ai, N, aj, bx, by, O, ak int32
	var P, al, Q, am, x, bz, bA, bB, bC, bD, an, ao, R, S, bE, T int32
	var U, o, p, bF, bG, bH, bI, ap, f, aq, bJ, V, bK, bL, W, X int32
	var ar, as, at, au, q, t, av, aw, c, ax, ay, az, aA, aB, bM, aC int32
	var bN, aD, bO, bP, e, bQ, aE, bR, aF, Y, bS, bT, Z, aG, bU, bV int32
	var bW, bX, aH, aI, y, aJ, aK, aL, aM, aN, bY, aO, bZ, aP, b0, b1 int32
	var d, aa, ab, b2, aQ, aR, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, z, ce, ac, A, aS, j, cf, cg, r, aT, aU, aV, ch, n, aW int32
	var ci, cj, B, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, k, g, h, i, bb, bc, bd, be, bf, bg, s, bh, ck, ad, C int32
	var bi, l, D, bj, bk, E, bl, bm, F, bn, bo, u, G, cl, cm, cn int32
	var H, bp, bq, I, br, bs, J, bt, bu, bv, v int32
	var co, cp int64
	_, _ = bB, cn
	ae = 0
	bw = m.G0
	b = bw - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	af = m.G1
	co = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	if l3 == ae {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto p
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27185
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, x+122245, b)
	a = m.M
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto i
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bt {
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bu
	if bu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	bv = m.G1
	Fn8890(m, bv+104460, 1172, bv+2197)
	a = m.M
	v = 0
f:
	m.G0 = b + 96
	return v
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bq
	if bq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27185
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, G+122245, b+32)
	a = m.M
	goto d
L:
	u = p + 2
	goto a
M:
	u = p + 3
	goto a
N:
	u = l2 + S
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aq + 1
O:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = m.G27
	if bK == bL {
		goto P
	}
	q = 0
	t = f
	av = b + 68
	aw = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	c = Fn8876(m, t, av, aw)
	a = m.M
	if q == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if c != 0 {
		goto R
	}
	aB = m.G1
	Fn8890(m, aB+104460, 1175, aB+2197)
	a = m.M
	l = 0
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		v = l
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		v = l
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		v = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = l
	goto f
t:
	an = 3
	ao = l2 & an
	if ao == an {
		U = l2
		goto S
	}
	R = b + 80 + l2<<2
	S = 0
T:
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if bE == 0 {
		goto N
	}
	T = S + 1
	if ao^T != 3 {
		R = R + 4
		S = T
		goto T
	}
	U = l2 + T
S:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + U<<2
	p = U
U:
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	if bF == 0 {
		u = p
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bG != 0 {
		goto V
	}
	u = p + 1
	goto a
I:
	bC = m.G1
	bD = Fn8994(m, l3, ag, b+64, b+80, l2, w, bC+105029)
	a = m.M
	if bD < 0 {
		goto d
	}
	goto t
p:
	if l2 != 3 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	goto g
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	bx = m.G1
	by = Fn8994(m, l3, ag, b+64, b+80, l2, w, bx+105029)
	a = m.M
	if by < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto t
r:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto q
J:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto r
V:
	bH = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bH == 0 {
		goto L
	}
	bI = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bI == 0 {
		goto M
	}
	ap = p + 4
	if ap != 3 {
		o = o + 16
		p = ap
		goto U
	}
	goto g
P:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
ac:
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
ad:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	q = X
	t = W
	av = b + 64
	aw = 2
	goto Q
R:
	bM = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[116])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aD == 0 {
		goto ae
	}
	bO = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	e = bO
af:
	if e != 0 {
		goto ag
	}
	s = 1176
b:
	bh = m.G1
	Fn8890(m, bh+104460, s, bh+2197)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = ck
	C = 0
ah:
	if 1073741823 < ad {
		l = C
		goto h
	}
	bi = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		l = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = C
	goto h
ae:
	bP = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	e = bP
	goto af
ag:
	bQ = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[117])))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bR)+64))
	if aF == 0 {
		goto ai
	}
	Y = 1176
	bS = m.G1
	bT = m.Env.Py_EnterRecursiveCall(m, bS+12537)
	a = m.M
	if bT != 0 {
		a8 = e
		a9 = Y
		goto v
	}
	Z = 0
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, e, aE, Z)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aG != 0 {
		y = aG
		goto w
	}
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto aj
	}
	k = e
	g = 0
	h = Z
	i = Y
c:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto x
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if g == 0 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if h == 0 {
		s = i
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		s = i
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		s = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	s = i
	goto b
v:
	ba = 0
	k = a8
	g = ba
	h = ba
	i = a9
	goto c
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
ak:
	bY = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[118])))
	bZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aP == 0 {
		goto al
	}
	b0 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, V, aO)
	a = m.M
	d = b0
am:
	aa = 1177
	if d != 0 {
		goto an
	}
	a8 = c
	a9 = aa
	goto v
ai:
	aH = 0
	aI = m.Env.PyObject_Call(m, e, aE, aH)
	a = m.M
	if aI != 0 {
		y = aI
		goto w
	}
	k = e
	g = 0
	h = aH
	i = 1176
	goto c
aj:
	bV = m.G1
	bW = m.G16
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	m.Env.PyErr_SetString(m, bX, bV+50997)
	a = m.M
	k = e
	g = 0
	h = Z
	i = Y
	goto c
al:
	b1 = m.Env.PyObject_GetAttr(m, V, aO)
	a = m.M
	d = b1
	goto am
an:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b2 = m.G26
	if ab != b2 {
		goto ao
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ <= 1073741823 {
		goto ap
	}
	j = d
o:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[119])))
	r = m.Env.PyUnicode_Concat(m, cg, j)
	a = m.M
	if r != 0 {
		goto aq
	}
	k = c
	g = 0
	h = j
	i = aa
	goto c
A:
	k = c
	g = a7
	h = 0
	i = aa
	goto c
B:
	if 1073741823 < ac {
		j = A
		goto o
	}
	aS = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		j = A
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = A
	goto o
ao:
	b3 = m.G24
	if ab != b3 {
		goto ar
	}
	b4 = m.G24
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+44))
	b6 = m.T0[b5].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	z = b6
C:
	if z == 0 {
		a7 = d
		goto A
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = ce
	A = z
	goto B
ap:
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	ac = aR
	A = d
	goto B
ar:
	b7 = m.G25
	if ab == b7 {
		b8 = m.G25
		b9 = *(*int32)(unsafe.Add(a, uint32(b8)+44))
		ca = m.T0[b9].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		z = ca
		goto C
	}
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[120])))
	cd = m.Env.PyObject_Format(m, d, cc)
	a = m.M
	z = cd
	goto C
aq:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	aV = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	n = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[122])))
	if n == 0 {
		a7 = r
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aW + 1
as:
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[123])))
	B = m.Env.PyObject_VectorcallMethod(m, cj, b+64, int32(-2147483647), n)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	if B == 0 {
		s = 1177
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(a5 <= 1073741823) {
		l = c
		goto h
	}
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	ad = a6
	C = c
	goto ah
}
func Fn9032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bu, b, ab, w, ac, J, ad, K, ae, L, af, bv, bw, N, ag int32
	var O, ah, P, ai, x, bx, by, bz, bA, bB, aj, ak, Q, R, bC, S int32
	var T, j, k, bD, bE, bF, bG, al, am, bH, an, g, bI, y, bJ, d int32
	var ao, ap, bK, bL, bM, aq, ar, as, bN, bO, bP, at, e, bQ, au, bR int32
	var av, bS, bT, f, z, aw, ax, bU, bV, U, V, ay, az, aA, aB, l int32
	var q, aC, aD, r, aE, aF, aG, aH, bW, bX, W, X, aI, aJ, aK, aL int32
	var aM, s, n, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, h, bY, aX int32
	var bZ, aY, b0, b1, i, A, B, aZ, a0, a1, a2, b2, b3, Y, Z, a3 int32
	var a4, a5, a6, a7, o, t, a8, b4, a9, ba, bb, bc, bd, be, bf, c int32
	var bg, p, C, bh, bi, D, bj, bk, E, bl, bm, u, F, b5, b6, b7 int32
	var G, bn, bo, H, bp, bq, I, br, bs, bt, v int32
	var b8, b9 int64
	_, _ = bz, b7
	aa = 0
	bu = m.G0
	b = bu - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ab = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	if l3 == aa {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto n
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27185
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, x+122245, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	bt = m.G1
	Fn8890(m, bt+106402, 1526, bt+2197)
	a = m.M
	v = 0
e:
	m.G0 = b + 96
	return v
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 27185
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, F+122245, b+32)
	a = m.M
	goto c
J:
	u = k + 2
	goto b
K:
	u = k + 3
	goto b
L:
	u = l2 + R
	goto b
f:
	am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	an = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bI = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[109])))
	y = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[126])))
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	d = m.Env.X_PyDict_GetItem_KnownHash(m, bI, y, bJ)
	a = m.M
	if bH != am {
		goto M
	}
	if d == 0 {
		goto N
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		h = d
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
	h = d
q:
	bY = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[127])))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aY == 0 {
		goto O
	}
	b0 = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, h, aX)
	a = m.M
	i = b0
P:
	if i != 0 {
		goto Q
	}
	A = h
	B = 1529
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		c = B
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 == 0 {
		be = A
		bf = B
		goto r
	}
	c = B
a:
	bg = m.G1
	Fn8890(m, bg+106402, c, bg+2197)
	a = m.M
	p = 0
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		v = p
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		v = p
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		v = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	v = p
	goto e
t:
	aj = 3
	ak = l2 & aj
	if ak == aj {
		T = l2
		goto S
	}
	Q = b + 80 + l2<<2
	R = 0
T:
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bC == 0 {
		goto L
	}
	S = R + 1
	if ak^S != 3 {
		Q = Q + 4
		R = S
		goto T
	}
	T = l2 + S
S:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + T<<2
	k = T
U:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if bD == 0 {
		u = k
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bE != 0 {
		goto V
	}
	u = k + 1
	goto b
G:
	bA = m.G1
	bB = Fn8994(m, l3, ac, b+64, b+80, l2, w, bA+107534)
	a = m.M
	if bB < 0 {
		goto c
	}
	goto t
n:
	if l2 != 3 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto f
o:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	bv = m.G1
	bw = Fn8994(m, l3, ac, b+64, b+80, l2, w, bv+107534)
	a = m.M
	if bw < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto t
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	goto o
H:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	goto p
V:
	bF = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bF == 0 {
		goto J
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bG == 0 {
		goto K
	}
	al = k + 4
	if al != 3 {
		j = j + 16
		k = al
		goto U
	}
	goto f
r:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	c = bf
	goto a
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b3 = m.G27
	if b2 == b3 {
		goto ac
	}
	a7 = b + 68
	o = 0
	t = i
	a8 = -2147483647
ad:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	a9 = Fn8876(m, t, a7, a8)
	a = m.M
	if o == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		goto v
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	if a9 != 0 {
		p = a9
		goto s
	}
	c = 1529
	goto a
M:
	if d == 0 {
		goto ae
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		e = d
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
	e = d
w:
	bQ = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[127])))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if av == 0 {
		goto af
	}
	bS = m.T0[av].(func(*base.Module, int32, int32) int32)(m, e, au)
	a = m.M
	f = bS
ag:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto ah
	}
	if 1073741823 < z {
		goto x
	}
	aw = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
ai:
	bU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bV = m.G27
	if bU == bV {
		goto aj
	}
	l = 0
	q = g
	aC = b + 68
	aD = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	r = Fn8876(m, q, aC, aD)
	a = m.M
	if l == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if r != 0 {
		goto al
	}
	A = f
	B = 1531
	goto R
N:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto z
	}
	bK = m.G13
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, ap, bL)
	a = m.M
	if bM != 0 {
		goto am
	}
	c = 1529
	goto a
z:
	aq = Fn8893(m, y)
	a = m.M
	if aq != 0 {
		h = aq
		goto q
	}
	c = 1529
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
ae:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto A
	}
	bN = m.G13
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, as, bO)
	a = m.M
	if bP != 0 {
		goto an
	}
	c = 1531
	goto a
A:
	at = Fn8893(m, y)
	a = m.M
	if at != 0 {
		e = at
		goto w
	}
	c = 1531
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
af:
	bT = m.Env.PyObject_GetAttr(m, e, au)
	a = m.M
	f = bT
	goto ag
ah:
	if z <= 1073741823 {
		goto ao
	}
	c = 1531
	goto a
aj:
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ay {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ay + 1
ap:
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
aq:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto B
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	l = V
	q = U
	aC = b + 64
	aD = 2
	goto ak
al:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bX = m.G27
	if bW == bX {
		goto ar
	}
	aM = b + 68
	s = f
	n = 0
	aN = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aO = Fn8876(m, s, aM, aN)
	a = m.M
	if n == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	if aO != 0 {
		p = aO
		goto s
	}
	c = 1531
	goto a
ar:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aI {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aI + 1
at:
	aJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aJ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ + 1
au:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto E
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	aM = b + 64
	s = W
	n = X
	aN = 2
	goto as
ao:
	aV = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	aW = 1531
	if aV != 0 {
		c = aW
		goto a
	}
	be = e
	bf = aW
	goto r
O:
	b1 = m.Env.PyObject_GetAttr(m, h, aX)
	a = m.M
	i = b1
	goto P
ac:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a3 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a3 + 1
av:
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a4 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4 + 1
aw:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	a7 = b + 64
	o = Z
	t = Y
	a8 = 2
	goto ad
}
func Fn10065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, aj, bs, A, ak, T, al, U, am, bt, bu, V, an, W, ao int32
	var B, bv, bw, bx, by, bz, ap, X, Y, aq, bA, ar, as, Z, q, r int32
	var bB, bC, bD, bE, at, j, d, au, aa, bF, bG, bH, bI, av, e, bJ int32
	var ab, l, bK, aw, ac, ax, ad, ay, bL, f, C, g, bM, bN, az, D int32
	var bO, bP, bQ, s, n, aA, E, aB, aC, aD, aE, aF, aG, aH, aI, F int32
	var t, bR, o, k, bS, aJ, bT, bU, bV, bW, bX, ae, aK, af, aL, bY int32
	var aM, ag, aN, bZ, b0, ah, b1, G, aO, H, aP, aQ, b2, aR, b3, aS int32
	var I, aT, aU, aV, aW, b4, aX, b5, aY, b6, b7, b8, b9, ca, aZ, ai int32
	var cb, a0, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, J, i, a1 int32
	var cn, co, u, cp, a2, v, a3, a4, w, cq, cr, x, a5, a6, a7, a8 int32
	var p, h, K, a9, ba, L, bb, bc, N, bd, be, bf, bg, bh, c, O int32
	var bi, bj, P, bk, bl, y, Q, cs, ct, cu, R, bm, bn, S, bo, bp int32
	var bq, z int32
	var cv int64
	_, _ = bx, cu
	br = m.G0
	b = br - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	cv = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	if l3 == 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto w
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto x
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 72376
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27185
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, B+122245, b)
	a = m.M
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	bq = m.G1
	Fn10019(m, bq+72349, 66, bq+3224)
	a = m.M
	z = 0
g:
	m.G0 = b + 96
	return z
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bm {
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bn
	if bn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 72376
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27185
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, Q+122245, b+32)
	a = m.M
	goto e
J:
	y = q + 2
	goto c
K:
	y = q + 3
	goto c
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	bG = m.G25
	if aa == bG {
		goto y
	}
	if bF&16777216 != 0 {
		goto y
	}
	bH = m.G25
	bI = m.Env.PyType_IsSubtype(m, aa, bH)
	a = m.M
	if bI == 0 {
		goto L
	}
y:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	c = d
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bj
	if bj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		z = c
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bk {
		z = c
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bl
	if bl != 0 {
		z = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	z = c
	goto g
z:
	ap = (2 - l2) & 3
	if ap == 0 {
		Z = l2
		goto M
	}
	X = l2
	Y = b + 56 + l2<<2
	aq = ap
N:
	bA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bA == 0 {
		y = X
		goto c
	}
	ar = X + 1
	as = aq + -1
	if as != 0 {
		X = ar
		Y = Y + 4
		aq = as
		goto N
	}
	Z = ar
M:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = Z
	r = b + 56 + Z<<2
O:
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if bB == 0 {
		y = q
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bC != 0 {
		goto P
	}
	y = q + 1
	goto c
G:
	by = m.G1
	bz = Fn10066(m, l3, ak, b+72, b+56, l2, A, by+72376)
	a = m.M
	if bz < 0 {
		goto e
	}
	goto z
w:
	if l2 != 2 {
		goto I
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto h
x:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	bt = m.G1
	bu = Fn10066(m, l3, ak, b+72, b+56, l2, A, bt+72376)
	a = m.M
	if bu < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto z
H:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto x
P:
	bD = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bD == 0 {
		goto J
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bE == 0 {
		goto K
	}
	at = q + 4
	if at != 2 {
		q = at
		r = r + 16
		goto O
	}
	goto h
L:
	e = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+92))
	ab = bJ
U:
	l = *(*int32)(unsafe.Add(a, uint32(ab)))
	if l == 0 {
		goto V
	}
	bK = m.G5
	if l != bK {
		goto W
	}
V:
	aw = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if aw != 0 {
		ab = aw
		goto U
	}
	ac = 0
	f = ac
	C = ac
	g = ac
X:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G25
	if bM != bN {
		goto Y
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		n = d
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
	n = d
m:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = C
	if E == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto o
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		c = n
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		c = n
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = n
	goto a
W:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ax + 1
Z:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ay + 1
aa:
	bL = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	f = ad
	C = l
	g = bL
	goto X
d:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	t = *(*int32)(unsafe.Add(a, uint32(e)+88))
	bR = m.G17
	if t == F {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(t)+4))
	k = *(*int32)(unsafe.Add(a, uint32(bR)))
	if o != k {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = 0
	H = t
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	b2 = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < aR {
		goto ad
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = aR + 1
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+92))
	I = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = C
	if I == 0 {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aT {
		goto q
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	if f == 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto r
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	b4 = m.G5
	if g == 0 {
		c = b4
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	b5 = m.G5
	if 1073741823 < aX {
		c = b5
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	b6 = m.G5
	if aY != 0 {
		c = b6
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b7 = m.G5
	c = b7
	goto a
ae:
	if s == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
Y:
	D = Fn10067(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	if D == 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bP = m.G25
	if bO == bP {
		n = D
		goto m
	}
	bQ = Fn10068(m, b+92)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bQ < 0 {
		goto ae
	}
	n = s
	goto m
i:
	b8 = m.G10
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = Fn10070(m, e, b9)
	a = m.M
	if ca != 0 {
		goto af
	}
	p = 70
	h = F
b:
	Fn10073(m, e, f, C, g)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K == 0 {
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a9 {
		goto s
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ba
	if ba != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == 0 {
		goto t
	}
	bb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bb {
		goto t
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bc
	if bc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto u
	}
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = be
	if be != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	if h == 0 {
		goto v
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto v
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	bh = m.G1
	Fn10019(m, bh+72349, p, bh+3224)
	a = m.M
	c = 0
	goto a
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bS)+84))
	if aJ&67108864 == 0 {
		goto ag
	}
	bT = Fn10069(m, o, k)
	a = m.M
	ah = bT
A:
	if ah == 0 {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	G = b1
B:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = aO
	if G == aO {
		goto p
	}
	H = G
	goto ac
ag:
	bU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+84))
	if -1 < bV {
		goto j
	}
	if -1 < aJ {
		goto j
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if bW&1073741824 == 0 {
		goto j
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if bX&64 == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if ae == 0 {
		goto ah
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if aK < 1 {
		goto i
	}
	af = ae + 16
	aL = aK
ai:
	bY = *(*int32)(unsafe.Add(a, uint32(af)))
	if bY == k {
		G = t
		goto B
	}
	aM = aL + -1
	if aM == 0 {
		goto i
	}
	af = af + 4
	aL = aM
	goto ai
j:
	b0 = m.Env.PyErr_GivenExceptionMatches(m, o, k)
	a = m.M
	ah = b0
	goto A
ah:
	ag = o
aj:
	if ag == 0 {
		goto ak
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	if aN != k {
		ag = aN
		goto aj
	}
	G = t
	goto B
ak:
	bZ = m.G15
	ah = base.B2i32(k == bZ)
	goto A
af:
	aZ = m.G1
	Fn10019(m, aZ+72349, 70, aZ+3224)
	a = m.M
	Fn10071(m, e, b+92, b+88, b+84)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cb = m.G26
	if ai != cb {
		goto al
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		i = j
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a0 + 1
	i = j
C:
	a1 = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	u = 74
	cp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	v = Fn10015(m, b+72, cp+52, a2<<25>>31+int32(uint32(a2)>>2)&7)
	a = m.M
	if v != 0 {
		goto am
	}
	p = u
	h = i
	goto b
al:
	cc = m.G24
	if ai != cc {
		goto an
	}
	cd = m.G24
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
	cf = m.T0[ce].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	J = cf
D:
	if J != 0 {
		i = J
		goto C
	}
	p = 74
	h = F
	goto b
an:
	cg = m.G25
	if ai == cg {
		ch = m.G25
		ci = *(*int32)(unsafe.Add(a, uint32(ch)+44))
		cj = m.T0[ci].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		J = cj
		goto D
	}
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[132])))
	cm = m.Env.PyObject_Format(m, j, cl)
	a = m.M
	J = cm
	goto D
am:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	cq = m.G10
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	x = Fn10014(m, cr, b+68, -2147483647)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if x == 0 {
		p = u
		h = w
		goto b
	}
	Fn10072(m, x)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		p = u
		h = w
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		p = u
		h = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = u
	h = w
	goto b
}
