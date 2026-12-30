//go:build !arm64 && !amd64

package p98

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p97"
	"unsafe"
)

func Fn681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, bO, b, n, D, E, as, F, at, G, au, H, av, I, aw, J int32
	var ax, K, ay, L, az, N, aA, O, aB, P, aC, Q, bP, bQ, aD, bR int32
	var aE, bS, aF, g, aG, bT, aH, bU, aI, h, aJ, bV, aK, bW, aL, i int32
	var bX, R, bY, S, bZ, T, b0, U, b1, V, b2, W, b3, X, b4, Y int32
	var w, aM, aN, x, aO, aP, aQ, y, aR, Z, aa, ab, ac, aS, ad, aT int32
	var ae, aU, af, aV, ag, aW, ah, aX, ai, aY, aj, aZ, b5, a0, b6, a1 int32
	var ak, b7, a2, b8, a3, al, b9, a4, ca, a5, q, cb, a6, a7, cc, cd int32
	var ce, d, e, f, a8, cf, cg, ch, ci, cj, ck, cl, z, cm, am, cn int32
	var r, a9, ba, co, cp, cq, bb, c, bc, cr, an, cs, s, bd, be, ct int32
	var cu, cv, bf, j, bg, bh, bi, bj, cw, cx, cy, cz, l, bk, bl, cA int32
	var cB, ao, ap, bm, bn, bo, bp, t, o, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, u, bA, bB, bC, bD, bE, bF, aq, A, bG, bH, bI, k int32
	var B, cC, cD, cE, ar, C, bJ, bK, bL, bM, bN int32
	var v, cF, cG, cH, cI, cJ, cK int64
	_, _, _ = cb, ce, cE
	p = 0
	bO = m.G0
	b = bO - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	n = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cK
	if l3 == p {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 9:
		goto r
	case 10:
		goto s
	case 11:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 63356
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 26280
	cb = base.B2i32(l2 < 8)
	if l2 < 8 {
		goto I
	}
	a6 = q + 7019
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	if l2 < 8 {
		goto K
	}
	a7 = 11
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	cc = m.G26
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, q+98397, b)
	a = m.M
d:
	ar = 0
M:
	C = *(*int32)(unsafe.Add(a, uint32(b+64+ar)))
	if C == 0 {
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bK
	if bK != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
e:
	bL = ar + 4
	if bL != 44 {
		ar = bL
		goto M
	}
	bM = m.G1
	Fn508(m, bM+63340, 382, bM+2099)
	a = m.M
	bN = 0
N:
	m.G0 = b + 176
	return bN
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 63356
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 26280
	cC = m.G26
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, B+98397, b+32)
	a = m.M
	goto d
a:
	a8 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cm = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[6])))
	am = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[7])))
	cn = *(*int32)(unsafe.Add(a, uint32(am)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cm, am, cn)
	a = m.M
	if r == 0 {
		goto O
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		c = r
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a9 + 1
	c = r
t:
	bc = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[6])))
	an = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[8])))
	cs = *(*int32)(unsafe.Add(a, uint32(an)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cr, an, cs)
	a = m.M
	if s == 0 {
		goto P
	}
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bd {
		j = s
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bd + 1
	j = s
u:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+52))
	bi = *(*int32)(unsafe.Add(a, uint32(bg)+56))
	if bi == 0 {
		goto v
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if bj == 0 {
		goto v
	}
	cw = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, j, z)
	a = m.M
	l = cw
w:
	if l == 0 {
		u = j
		goto x
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto y
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = m.G32
	if cA == cB {
		goto Q
	}
	t = c
	o = 0
	bq = b + 112 | 4
	br = -2147483636
R:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	bs = 0
	bt = Fn492(m, t, bq, br, bs)
	a = m.M
	if o == bs {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		goto z
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto A
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	if bt != 0 {
		bF = bt
		goto S
	}
c:
	bE = m.G1
	Fn508(m, bE+63340, 387, bE+2099)
	a = m.M
	bF = 0
S:
	aq = 0
T:
	A = *(*int32)(unsafe.Add(a, uint32(b+64+aq)))
	if A == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	bI = aq + 4
	if bI != 44 {
		aq = bI
		goto T
	}
	bN = bF
	goto N
h:
	Y = 0
	switch l2 + -8 {
	case 0:
		Z = Y
		aa = p
		ab = Y
		goto B
	case 1:
		aP = p
		aQ = Y
		goto C
	case 2:
		aN = p
		goto D
	case 3:
		goto U
	default:
		goto H
	}
i:
	Q = 0
	bP = m.G1
	bQ = Fn641(m, l3, l1+l2<<2, b+112, Q, b+64, l2, D, bP+63356, Q)
	a = m.M
	if bQ < Q {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aD != 0 {
		g = aD
		goto V
	}
	bR = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aE {
		goto W
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = aE + 1
W:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	g = aF
V:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aG != 0 {
		h = aG
		goto X
	}
	bT = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aH {
		goto Y
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = aH + 1
Y:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	h = aI
X:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aJ != 0 {
		i = aJ
		goto Z
	}
	bV = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < aK {
		goto aa
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = aK + 1
aa:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	i = aL
Z:
	if 7 < uint32(l2) {
		d = g
		e = i
		f = h
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bX != 0 {
		goto ab
	}
	k = l2
	goto b
j:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aC {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aC + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	goto i
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	goto j
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aA {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aA + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	goto k
m:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = az + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto l
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ay + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	goto m
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ax {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ax + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	goto n
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aw {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aw + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = av + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	goto p
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = au + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	goto q
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < at {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = at + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto r
G:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < as {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = as + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto s
ab:
	R = l2 + 1
	if R == 8 {
		d = g
		e = i
		f = h
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b+64+R<<2)))
	if bY == 0 {
		k = R
		goto b
	}
	S = l2 + 2
	if S == 8 {
		d = g
		e = i
		f = h
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b+64+S<<2)))
	if bZ == 0 {
		k = S
		goto b
	}
	T = l2 + 3
	if T == 8 {
		d = g
		e = i
		f = h
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b+64+T<<2)))
	if b0 == 0 {
		k = T
		goto b
	}
	U = l2 + 4
	if U == 8 {
		d = g
		e = i
		f = h
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b+64+U<<2)))
	if b1 == 0 {
		k = U
		goto b
	}
	V = l2 + 5
	if V == 8 {
		d = g
		e = i
		f = h
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b+64+V<<2)))
	if b2 == 0 {
		k = V
		goto b
	}
	W = l2 + 6
	if W == 8 {
		d = g
		e = i
		f = h
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+64+W<<2)))
	if b3 == 0 {
		k = W
		goto b
	}
	X = l2 + 7
	if X == 8 {
		d = g
		e = i
		f = h
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b+64+X<<2)))
	if b4 == 0 {
		k = X
		goto b
	}
	d = g
	e = i
	f = h
	goto a
B:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aS + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aU {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aU + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aV {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aV + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aW + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aX + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aY {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aY + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aZ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aZ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	if Z != 0 {
		ak = Z
		goto av
	}
	b5 = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < a0 {
		goto aw
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = a0 + 1
aw:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1
	ak = a1
av:
	if ab != 0 {
		al = ab
		goto ax
	}
	b7 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < a2 {
		goto ay
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = a2 + 1
ay:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	al = a3
ax:
	if aa != 0 {
		d = ak
		e = aa
		f = al
		goto a
	}
	b9 = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < a4 {
		goto az
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = a4 + 1
az:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	d = ak
	e = a5
	f = al
	goto a
C:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	Z = y
	aa = aP
	ab = aQ
	goto B
D:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aO + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	aP = aN
	aQ = x
	goto C
U:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aM + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	aN = w
	goto D
I:
	a6 = q + 7679
	goto J
K:
	a7 = 8
	goto L
O:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto aD
	}
	co = m.G8
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, ba, cp)
	a = m.M
	if cq == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bb = Fn509(m, am)
	a = m.M
	if bb == 0 {
		goto c
	}
	c = bb
	goto t
x:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if u == 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bC {
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bD
	if bD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
P:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto aE
	}
	ct = m.G8
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, be, cu)
	a = m.M
	if cv == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bf = Fn509(m, an)
	a = m.M
	if bf != 0 {
		j = bf
		goto u
	}
aF:
	u = 0
	goto x
v:
	if bh == 0 {
		goto aG
	}
	cx = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if cx != 0 {
		cy = Fn660(m, j, z)
		a = m.M
		l = cy
		goto w
	}
aG:
	cz = Fn661(m, j, z)
	a = m.M
	l = cz
	goto w
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bm {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bm + 1
aH:
	bn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bn {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bn + 1
aI:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	t = ao
	o = ap
	bq = b + 112
	br = 13
	goto R
}
func Fn1281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, b, ag, bQ, U, V, ah, W, ai, X, bR, bS, aj, bT, H, ak int32
	var Y, bU, I, bV, bW, bX, J, al, am, K, an, Z, aa, ao, bY, L int32
	var ap, N, bZ, d, p, aq, b0, ar, b1, as, b2, x, b3, at, au, av int32
	var b4, b5, b6, O, aw, ax, ay, b7, q, az, P, aA, b8, aB, b9, aC int32
	var ca, cb, c, aD, aE, cc, aF, cd, aG, ce, cf, e, r, cg, ch, ci int32
	var aH, aI, aJ, Q, ab, cj, ck, cl, aK, aL, cm, cn, f, aM, aN, aO int32
	var z, A, B, C, aP, aQ, D, co, cp, h, aR, ac, aS, aT, aU, aV int32
	var cq, aW, cr, aX, cs, ct, g, E, cu, cv, cw, cx, aY, aZ, a0, a1 int32
	var a2, cy, ad, a3, cz, cA, cB, s, a4, cC, a5, cD, a6, cE, cF, y int32
	var cG, cH, F, a7, a8, a9, ba, bb, bc, cI, bd, be, cJ, cK, cL, cM int32
	var i, j, k, l, n, o, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, t, cN, cO, u, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, cP, cQ, bD, cR, cS, cT, cU, ae, cV, bE, bF, bG, bH, bI int32
	var v, bJ, af, bK, R, S, bL, bM, w, T, bN, bO, G int32
	var cW int64
	_, _, _, _, _ = bX, b3, b6, cM, cU
	bP = m.G0
	b = bP - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ag = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bQ
	cW = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cW
	if l3 == 0 {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto h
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
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 41096
	b3 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto L
	}
	at = x + 7019
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	if l2 < 1 {
		goto N
	}
	au = 2
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	if l2 < 1 {
		goto P
	}
	av = x + 26280
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	b4 = m.G26
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, x+98397, b)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if O == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	ay = m.G1
	Fn1009(m, ay+41060, 927, ay+2354)
	a = m.M
	G = 0
d:
	m.G0 = b + 128
	return G
s:
	az = 930
	P = 0
	if q != 0 {
		goto R
	}
	aA = 0
	z = P
	A = aA
	B = aA
	C = az
e:
	aP = 0
	i = aP
	j = z
	k = A
	l = B
	n = C
	o = aP
a:
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto t
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if k == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if i == 0 {
		v = n
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		v = n
		goto b
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq == 0 {
		bH = i
		bI = n
		goto u
	}
	v = n
b:
	bJ = m.G1
	Fn1009(m, bJ+41060, v, bJ+2354)
	a = m.M
	af = 0
	bK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bK == af {
		w = af
		goto n
	}
	R = af
	S = bK
S:
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bL {
		w = R
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bM
	if bM != 0 {
		w = R
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	w = R
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if T == 0 {
		G = w
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bN {
		G = w
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bO
	if bO != 0 {
		G = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	G = w
	goto d
T:
	b7 = m.Env.PyObject_GetAttr(m, d, ar)
	a = m.M
	q = b7
	goto s
f:
	bZ = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	p = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[12])))
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + 1
U:
	b0 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[13])))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if as == 0 {
		goto T
	}
	b2 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, d, ar)
	a = m.M
	q = b2
	goto s
p:
	switch l2 + -1 {
	case 0:
		Z = 0
		goto v
	case 1:
		goto V
	default:
		goto K
	}
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
q:
	X = 0
	bR = m.G1
	bS = Fn1155(m, l3, l1+l2<<2, b+96, X, b+88, l2, U, bR+41096, X)
	a = m.M
	if bS < X {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj != 0 {
		Y = aj
		goto W
	}
	bT = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[11])))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	Y = H
W:
	if l2 != 0 {
		N = Y
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bU != 0 {
		N = Y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I + 41096
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I + 99017
	bV = m.G26
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, I+98397, b+64)
	a = m.M
	goto h
r:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	goto q
J:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ah {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ah + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	goto r
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	if Z != 0 {
		N = Z
		goto f
	}
	bY = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[11])))
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	N = L
	goto f
V:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = an + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	Z = K
	goto v
L:
	at = x + 7679
	goto M
N:
	au = 1
	goto O
P:
	av = x + 99017
	goto Q
u:
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	v = bI
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	u = m.Env.PyObject_VectorcallMethod(m, cO, b+96, int32(-2147483642), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto w
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto x
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto z
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bz {
		goto A
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bA
	if bA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	bB = 928
	if u == 0 {
		v = bB
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cP = m.G15
	if bC == cP {
		goto B
	}
	cQ = m.G5
	if u == cQ {
		goto B
	}
	bD = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cR
	cS = m.G26
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, bD+26051, b+32)
	a = m.M
ad:
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bE {
		v = bB
		goto b
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bF
	bG = 928
	if bF != 0 {
		v = bG
		goto b
	}
	bH = u
	bI = bG
	goto u
ae:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
af:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	h = m.Env.PyObject_VectorcallMethod(m, cp, b+96, int32(-2147483647), D)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto o
	}
	ac = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		aT = ac
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS
ag:
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if h != 0 {
		goto ah
	}
	aV = 0
	i = aV
	j = aV
	k = e
	l = c
	n = aO
	o = D
	goto a
R:
	b8 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[14])))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aC == 0 {
		goto ai
	}
	ca = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, q, aB)
	a = m.M
	c = ca
aj:
	if c != 0 {
		goto ak
	}
	z = P
	A = q
	B = 0
	C = az
	goto e
ai:
	cb = m.Env.PyObject_GetAttr(m, q, aB)
	a = m.M
	c = cb
	goto aj
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto C
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	cc = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[15])))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aG == 0 {
		goto al
	}
	ce = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, aF)
	a = m.M
	e = ce
am:
	if e != 0 {
		goto an
	}
	z = P
	A = 0
	B = c
	C = 931
	goto e
al:
	cf = m.Env.PyObject_GetAttr(m, d, aF)
	a = m.M
	e = cf
	goto am
an:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == 0 {
		cg = m.G1
		ch = m.G6
		ci = *(*int32)(unsafe.Add(a, uint32(ch)))
		m.Env.PyErr_SetString(m, ci, cg+46945)
		a = m.M
		z = P
		A = e
		B = c
		C = 932
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aH + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aI = b + 100
	aJ = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[16])))
	ab = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[17])))
	if ab != cj {
		goto ap
	}
	aK = 24
aq:
	aL = *(*int32)(unsafe.Add(a, uint32(Q+aK)))
	if aL == 0 {
		goto D
	}
	cm = m.T0[aL].(func(*base.Module, int32, int32, int32, int32) int32)(m, Q, aI, -2147483646, 0)
	a = m.M
	f = cm
ar:
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto E
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	aO = 932
	if f != 0 {
		goto ae
	}
	z = 0
	A = e
	B = c
	C = aO
	goto e
D:
	cn = m.Env.PyObject_VectorcallDict(m, Q, aI, int32(-2147483646), int32(0))
	a = m.M
	f = cn
	goto ar
ap:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+85)))
	if ck&8 == 0 {
		goto D
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	aK = cl
	goto aq
ah:
	cq = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[20])))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aX == 0 {
		goto as
	}
	cs = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, d, aW)
	a = m.M
	g = cs
at:
	E = 933
	if g != 0 {
		goto au
	}
	i = 0
	j = h
	k = e
	l = c
	n = E
	o = D
	goto a
as:
	ct = m.Env.PyObject_GetAttr(m, d, aW)
	a = m.M
	g = ct
	goto at
au:
	cu = m.G33
	if g == cu {
		goto F
	}
	cv = m.G34
	if g == cv {
		goto F
	}
	cw = m.G5
	if g != cw {
		goto av
	}
F:
	cx = m.G33
	a0 = base.B2i32(g == cx)
aw:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	if a0 != 0 {
		goto ax
	}
	cy = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[11])))
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a3 {
		t = ad
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a3 + 1
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[11])))
	t = cA
	goto g
av:
	aY = 0
	aZ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aY <= aZ {
		a0 = aZ
		goto aw
	}
	i = aY
	j = h
	k = e
	l = c
	n = E
	o = g
	goto a
ax:
	cB = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[21])))
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a4 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a4 + 1
ay:
	cC = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[20])))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a6 == 0 {
		goto az
	}
	cE = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	y = cE
aA:
	if y == 0 {
		i = s
		j = h
		k = e
		l = c
		n = E
		o = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	F = m.Env.PyObject_VectorcallMethod(m, cH, b+96, int32(-2147483646), int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto H
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	bb = 0
	if F != 0 {
		goto aB
	}
	i = bb
	j = h
	k = e
	l = c
	n = E
	o = 0
	goto a
az:
	cF = m.Env.PyObject_GetAttr(m, d, a5)
	a = m.M
	y = cF
	goto aA
aB:
	bc = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cI = m.G15
	if bc == cI {
		t = F
		goto g
	}
	bd = m.G5
	if F == bd {
		t = bd
		goto g
	}
	be = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cJ
	cK = m.G26
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, be+26051, b+48)
	a = m.M
	i = bb
	j = h
	k = e
	l = c
	n = E
	o = F
	goto a
B:
	ae = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ae == 0 {
		goto ad
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(cV))) = u
	R = ae
	S = d
	goto S
}
func Fn1668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bL, b, af, A, ag, K, ah, L, ai, N, aj, O, bM, bN, P int32
	var ak, Q, al, R, am, B, bO, bP, bQ, S, bR, bS, an, ao, T, U int32
	var bT, V, W, r, s, bU, bV, bW, bX, ap, f, bY, bZ, aq, b0, ar int32
	var b1, X, b2, u, as, at, b3, b4, b5, au, j, b6, b7, Y, Z, av int32
	var aw, ax, ay, v, az, t, aA, aB, e, aC, aD, aE, aF, aG, b8, b9 int32
	var ca, cb, aH, aI, aJ, aK, aL, cc, aa, cd, w, aM, aN, ce, cf, cg int32
	var aO, aP, aQ, aR, aS, k, ch, aT, ci, aU, cj, ck, c, aV, aW, aX int32
	var cl, ab, cm, x, aY, aZ, cn, co, cp, a0, l, cq, a1, cr, a2, cs int32
	var ct, g, a3, a4, cu, cv, ac, ad, a5, a6, a7, a8, n, h, a9, ba int32
	var cw, q, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, C, bl, bm, bn int32
	var bo, i, o, bp, bq, br, bs, bt, bu, bv, bw, d, bx, p, D, by int32
	var bz, E, bA, bB, F, bC, bD, y, G, cx, cy, cz, H, bE, bF, I int32
	var bG, bH, J, bI, bJ, bK, z int32
	var cA, cB int64
	_, _ = bQ, cz
	ae = 0
	bL = m.G0
	b = bL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	af = m.G1
	cA = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	if l3 == ae {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto o
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 39997
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 26280
	bO = m.G26
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, B+98397, b)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bG {
		goto i
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bH
	if bH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ
	if bJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	bK = m.G1
	Fn1560(m, bK+39970, 298, bK+2901)
	a = m.M
	z = 0
g:
	m.G0 = b + 96
	return z
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bE {
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bF
	if bF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 39997
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 26280
	cx = m.G26
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, G+98397, b+32)
	a = m.M
	goto e
P:
	y = s + 2
	goto c
Q:
	y = s + 3
	goto c
R:
	y = l2 + U
	goto c
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+87)))
	if bZ&16 != 0 {
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		p = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aq + 1
	p = f
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		z = p
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		z = p
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		z = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	z = p
	goto g
r:
	an = 3
	ao = l2 & an
	if ao == an {
		W = l2
		goto T
	}
	T = b + 64 + l2<<2
	U = 0
U:
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if bT == 0 {
		goto R
	}
	V = U + 1
	if ao^V != 3 {
		T = T + 4
		U = V
		goto U
	}
	W = l2 + V
T:
	if uint32(l2) < 3 {
		goto h
	}
	r = b + 64 + W<<2
	s = W
V:
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	if bU == 0 {
		y = s
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bV != 0 {
		goto W
	}
	y = s + 1
	goto c
M:
	S = 0
	bR = m.G1
	bS = Fn1635(m, l3, ag, b+80, S, b+64, l2, A, bR+39997, S)
	a = m.M
	if bS < S {
		goto e
	}
	goto r
o:
	if l2 != 3 {
		goto O
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	goto h
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = 0
	bM = m.G1
	bN = Fn1635(m, l3, ag, b+80, O, b+64, l2, A, bM+39997, O)
	a = m.M
	if bN < O {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto r
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	goto p
N:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	goto q
W:
	bW = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bW == 0 {
		goto P
	}
	bX = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bX == 0 {
		goto Q
	}
	ap = s + 4
	if ap != 3 {
		r = r + 16
		s = ap
		goto V
	}
	goto h
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ar = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[24])))
	X = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[25])))
	b2 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, b1, X, b2)
	a = m.M
	if u == 0 {
		goto ad
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		j = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = as + 1
	j = u
s:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b7 = m.G32
	if b6 == b7 {
		goto ae
	}
	v = j
	az = b + 84
	t = 0
	aA = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	aB = 0
	e = Fn1554(m, v, az, aA, aB)
	a = m.M
	if t == aB {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	aG = 304
	if e == 0 {
		d = aG
		goto a
	}
	b8 = m.G33
	if e == b8 {
		goto u
	}
	b9 = m.G34
	if e == b9 {
		goto u
	}
	ca = m.G5
	if e != ca {
		goto ag
	}
u:
	cb = m.G33
	aI = base.B2i32(e == cb)
ah:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if aI == 0 {
		goto ai
	}
	aL = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[24])))
	aa = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[26])))
	cd = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cc, aa, cd)
	a = m.M
	if w == 0 {
		goto aj
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		k = w
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aM + 1
	k = w
w:
	ch = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[27])))
	ci = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aU == 0 {
		goto ak
	}
	cj = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, k, aT)
	a = m.M
	c = cj
al:
	if c == 0 {
		C = k
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	aX = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[24])))
	ab = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[28])))
	cm = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cl, ab, cm)
	a = m.M
	if x == 0 {
		goto am
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		l = x
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aY + 1
	l = x
z:
	cq = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[29])))
	cr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if a2 == 0 {
		goto an
	}
	cs = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, l, a1)
	a = m.M
	g = cs
ao:
	if g == 0 {
		C = l
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = m.G32
	if cu == cv {
		goto ap
	}
	n = c
	h = 0
	a9 = b + 80 | 4
	ba = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	cw = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[30])))
	if q == 0 {
		goto ar
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bb + 1
as:
	bc = m.Env.PyObject_Vectorcall(m, n, a9, ba, q)
	a = m.M
	if h == 0 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto B
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto C
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if bc != 0 {
		p = bc
		goto d
	}
	d = 305
a:
	bx = m.G1
	Fn1560(m, bx+39970, d, bx+2901)
	a = m.M
	p = 0
	goto d
ad:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto E
	}
	b3 = m.G8
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, at, b4)
	a = m.M
	if b5 != 0 {
		goto at
	}
	d = 304
	goto a
E:
	au = Fn1562(m, X)
	a = m.M
	if au != 0 {
		j = au
		goto s
	}
	d = 304
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ae:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
au:
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
av:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto F
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	v = Y
	az = b + 80
	t = Z
	aA = 2
	goto af
aw:
	d = 305
	goto a
G:
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	d = bv
	goto a
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		d = aG
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	aS = 304
	if aR == 0 {
		bv = aS
		bw = e
		goto G
	}
	d = aS
	goto a
ag:
	aH = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aH < 0 {
		goto ax
	}
	aI = aH
	goto ah
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		p = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aP + 1
	p = f
	goto d
aj:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto H
	}
	ce = m.G8
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aN, cf)
	a = m.M
	if cg != 0 {
		goto ay
	}
	d = 305
	goto a
H:
	aO = Fn1562(m, aa)
	a = m.M
	if aO != 0 {
		k = aO
		goto w
	}
	d = 305
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
ak:
	ck = m.Env.PyObject_GetAttr(m, k, aT)
	a = m.M
	c = ck
	goto al
b:
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto I
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	br = 305
	if i == 0 {
		d = br
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		d = br
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	bu = 305
	if bt != 0 {
		d = bu
		goto a
	}
	bv = bu
	bw = i
	goto G
ar:
	if h == 0 {
		i = g
		o = n
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		i = g
		o = n
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		i = g
		o = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = g
	o = n
	goto b
x:
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	if c == 0 {
		goto aw
	}
	i = 0
	o = c
	goto b
am:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto K
	}
	cn = m.G8
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aZ, co)
	a = m.M
	if cp != 0 {
		goto az
	}
	i = 0
	o = c
	goto b
K:
	a0 = Fn1562(m, ab)
	a = m.M
	if a0 != 0 {
		l = a0
		goto z
	}
	i = 0
	o = c
	goto b
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
an:
	ct = m.Env.PyObject_GetAttr(m, l, a1)
	a = m.M
	g = ct
	goto ao
ap:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a5 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a5 + 1
aA:
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a6 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a6 + 1
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto L
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	n = ac
	h = ad
	a9 = b + 80
	ba = 2
	goto aq
}
func Fn2598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, bD, b, bE, V, W, ap, X, bF, bG, q, I, bH, bI, bJ, J int32
	var aq, h, bK, ar, bL, as, bM, K, bN, bO, bP, at, au, bQ, c, av int32
	var aw, bR, Y, bS, y, ax, ay, bT, bU, bV, az, n, bW, aA, bX, aB int32
	var bY, bZ, j, aC, aD, aE, b0, b1, r, k, aF, Z, aG, aH, aI, b2 int32
	var b3, b4, b5, aJ, aK, aL, aM, aN, b6, aa, b7, z, aO, aP, b8, b9 int32
	var ca, aQ, l, cb, aR, cc, aS, cd, ce, o, L, aT, cf, cg, ab, ac int32
	var aU, aV, aW, aX, aY, s, A, aZ, a0, N, a1, a2, a3, a4, a5, a6 int32
	var d, ch, ci, cj, ck, a7, a8, a9, ad, ba, cl, O, cm, P, cn, co int32
	var i, cp, B, cq, cr, ae, cs, ct, cu, bb, p, cv, cw, cx, cy, cz int32
	var af, bc, bd, cA, C, be, bf, cB, ag, bg, cC, cD, cE, bh, cF, bi int32
	var cG, cH, ah, t, cI, u, bj, cJ, cK, D, bk, bl, bm, cL, bn, cM int32
	var cN, ai, aj, bo, cO, cP, cQ, cR, Q, R, S, T, bp, bq, br, E int32
	var F, G, bs, bt, bu, ak, al, am, an, e, f, g, bv, v, w, x int32
	var bw, bx, by, bz, U, bA, bB, bC, H int32
	var cS int64
	_, _, _ = bJ, bP, cR
	ao = 0
	bD = m.G0
	b = bD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	bE = m.G1
	cS = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cS
	if l3 == ao {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto b
	}
	if V == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K + 80712
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K + 99017
	bN = m.G26
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, K+98397, b+16)
	a = m.M
b:
	bC = m.G1
	Fn2491(m, bC+80120, 85, bC+843)
	a = m.M
	H = 0
c:
	m.G0 = b + 96
	return H
o:
	if c != 0 {
		goto M
	}
	av = 0
	e = av
	f = av
	g = 86
a:
	bv = m.G1
	Fn2491(m, bv+80120, g, bv+843)
	a = m.M
	v = e
	w = f
	x = 0
p:
	if v == 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	if w == 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		H = x
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bA {
		H = x
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bB
	if bB != 0 {
		H = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	H = x
	goto c
N:
	bQ = m.Env.PyObject_GetAttr(m, h, ar)
	a = m.M
	c = bQ
	goto o
O:
	if q == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
h:
	bK = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[32])))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if as == 0 {
		goto N
	}
	bM = m.T0[as].(func(*base.Module, int32, int32) int32)(m, h, ar)
	a = m.M
	c = bM
	goto o
m:
	if l2 != 1 {
		goto L
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aq + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	h = J
	goto h
n:
	X = 0
	bF = m.G1
	bG = Fn2580(m, l3, l1+l2<<2, b+80, X, b+76, l2, V, bF+80712, X)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bG < X {
		goto O
	}
	if l2 != 0 {
		h = q
		goto h
	}
	if q != 0 {
		h = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 80712
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 99017
	bH = m.G26
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, I+98397, b+48)
	a = m.M
	goto b
K:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto n
M:
	aw = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[33])))
	Y = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[34])))
	bS = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bR, Y, bS)
	a = m.M
	if y == 0 {
		goto R
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		n = y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
	n = y
q:
	bW = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[35])))
	bX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aB == 0 {
		goto S
	}
	bY = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, n, aA)
	a = m.M
	j = bY
T:
	if j != 0 {
		goto U
	}
	E = c
	F = n
	G = 87
r:
	bs = *(*int32)(unsafe.Add(a, uint32(F)))
	if bs <= 1073741823 {
		goto V
	}
	e = E
	f = 0
	g = G
	goto a
s:
	e = c
	f = 0
	g = 87
	goto a
R:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto W
	}
	bT = m.G8
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, ay, bU)
	a = m.M
	if bV == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	az = Fn2498(m, Y)
	a = m.M
	if az == 0 {
		goto s
	}
	n = az
	goto q
S:
	bZ = m.Env.PyObject_GetAttr(m, n, aA)
	a = m.M
	j = bZ
	goto T
i:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	e = ak
	f = am
	g = an
	goto a
U:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aE + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	r = 0
	k = m.Env.PyObject_VectorcallMethod(m, b1, b+80, int32(-2147483646), r)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto j
	}
	Z = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		aH = Z
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG
Y:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if k == 0 {
		e = c
		f = r
		g = 87
		goto a
	}
	b2 = m.G33
	if k == b2 {
		goto u
	}
	b3 = m.G34
	if k == b3 {
		goto u
	}
	b4 = m.G5
	if k != b4 {
		goto Z
	}
u:
	b5 = m.G33
	aK = base.B2i32(k == b5)
aa:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if aK == 0 {
		goto ab
	}
	d = c
k:
	ch = m.G33
	if d == ch {
		goto w
	}
	ci = m.G34
	if d == ci {
		goto w
	}
	cj = m.G5
	if d != cj {
		goto ac
	}
w:
	ck = m.G33
	ba = base.B2i32(d == ck)
ad:
	cl = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[37])))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if ba == 0 {
		goto ae
	}
	if P == 0 {
		goto af
	}
	cn = m.T0[P].(func(*base.Module, int32, int32) int32)(m, h, O)
	a = m.M
	i = cn
ag:
	if i == 0 {
		goto x
	}
	cp = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[38])))
	cq = m.G5
	if B != cq {
		goto ah
	}
	cr = m.G5
	if i != cr {
		goto d
	}
	C = 1
e:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto y
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if C == 0 {
		goto ai
	}
	cB = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[39])))
	bg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bg {
		t = ag
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bg + 1
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[39])))
	t = cD
z:
	cI = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[40])))
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bj {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bj + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	D = m.Env.PyObject_VectorcallMethod(m, cK, b+80, int32(-2147483645), int32(0))
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto A
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if D != 0 {
		goto ak
	}
	e = d
	f = t
	g = 91
	goto a
x:
	e = d
	f = r
	g = 90
	goto a
B:
	v = d
	w = t
	x = br
	goto p
C:
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bp {
		e = Q
		f = S
		g = T
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bq
	if bq == 0 {
		ak = Q
		al = R
		am = S
		an = T
		goto i
	}
	e = Q
	f = S
	g = T
	goto a
Z:
	aJ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= aJ {
		aK = aJ
		goto aa
	}
	Q = c
	R = k
	S = 0
	T = 87
	goto C
al:
	if L <= 1073741823 {
		goto am
	}
	e = c
	f = r
	g = 88
	goto a
ab:
	aN = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[33])))
	aa = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[34])))
	b7 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b6, aa, b7)
	a = m.M
	if z == 0 {
		goto an
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		l = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aO + 1
	l = z
D:
	cb = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[42])))
	cc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aS == 0 {
		goto ao
	}
	cd = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, l, aR)
	a = m.M
	o = cd
ap:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if o == 0 {
		goto al
	}
	if 1073741823 < L {
		goto E
	}
	aT = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	cf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cg = m.G32
	if cf == cg {
		goto aq
	}
	aY = b + 84
	s = 0
	A = o
	aZ = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	a0 = 0
	N = Fn2482(m, A, aY, aZ, a0)
	a = m.M
	if s == a0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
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
	if N != 0 {
		goto as
	}
	e = c
	f = 0
	g = 88
	goto a
an:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto G
	}
	b8 = m.G8
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, aP, b9)
	a = m.M
	if ca != 0 {
		goto at
	}
	e = c
	f = r
	g = 88
	goto a
G:
	aQ = Fn2498(m, aa)
	a = m.M
	if aQ != 0 {
		l = aQ
		goto D
	}
	e = c
	f = r
	g = 88
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ao:
	ce = m.Env.PyObject_GetAttr(m, l, aR)
	a = m.M
	o = ce
	goto ap
aq:
	ab = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aU + 1
au:
	aV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aV {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aV + 1
av:
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aW {
		goto H
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	if aX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	aY = b + 80
	s = ac
	A = ab
	aZ = 2
	goto ar
as:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		d = N
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		d = N
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = N
	goto k
ac:
	a7 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= a7 {
		ba = a7
		goto ad
	}
	e = d
	f = 0
	g = 89
	goto a
am:
	a8 = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	a9 = 88
	ad = 0
	if a8 == ad {
		ak = c
		al = l
		am = ad
		an = a9
		goto i
	}
	e = c
	f = ad
	g = a9
	goto a
aw:
	bo = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cO
	cP = m.G26
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, bo+26051, b)
	a = m.M
	Q = d
	R = D
	S = t
	T = 91
	goto C
ae:
	if P == 0 {
		goto ax
	}
	cM = m.T0[P].(func(*base.Module, int32, int32) int32)(m, h, O)
	a = m.M
	ai = cM
ay:
	aj = 0
	if ai == aj {
		goto az
	}
	v = d
	w = aj
	x = ai
	goto p
af:
	co = m.Env.PyObject_GetAttr(m, h, O)
	a = m.M
	i = co
	goto ag
aA:
	cA = m.Env.PyUnicode_Equal(m, i, B)
	a = m.M
	C = base.B2i32(cA != 0)
	goto e
d:
	bb = 90
	p = m.Env.PyObject_RichCompare(m, i, B, int32(2))
	a = m.M
	if p != 0 {
		goto aB
	}
	E = d
	F = i
	G = bb
	goto r
ah:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cs = m.G12
	if ae == cs {
		goto d
	}
	ct = m.G11
	if ae != ct {
		goto aC
	}
	if i != B {
		goto d
	}
	C = 1
	goto e
aC:
	cu = m.G15
	if ae != cu {
		goto d
	}
	if i != B {
		goto aA
	}
	C = 1
	goto e
aB:
	cv = m.G33
	if p == cv {
		goto I
	}
	cw = m.G34
	if p == cw {
		goto I
	}
	cx = m.G5
	if p != cx {
		goto aD
	}
I:
	cy = m.G33
	af = base.B2i32(p == cy)
aE:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	if 0 <= af {
		C = af
		goto e
	}
	E = d
	F = i
	G = bb
	goto r
aD:
	cz = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	af = cz
	goto aE
ai:
	cE = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[37])))
	cF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if bi == 0 {
		goto aF
	}
	cG = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, h, bh)
	a = m.M
	ah = cG
aG:
	if ah == 0 {
		goto x
	}
	t = ah
	goto z
aF:
	cH = m.Env.PyObject_GetAttr(m, h, bh)
	a = m.M
	ah = cH
	goto aG
ak:
	bm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cL = m.G15
	if bm == cL {
		br = D
		goto B
	}
	bn = m.G5
	if D != bn {
		goto aw
	}
	br = bn
	goto B
ax:
	cN = m.Env.PyObject_GetAttr(m, h, O)
	a = m.M
	ai = cN
	goto ay
az:
	e = d
	f = aj
	g = 92
	goto a
V:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bt
	bu = 0
	if bt != 0 {
		e = E
		f = bu
		g = G
		goto a
	}
	ak = E
	al = F
	am = bu
	an = G
	goto i
}
func Fn3271(m *base.Module) int32 {
	a := m.M
	var ao, b, F, c, k, ap, aq, ar, as, at, au, av, aw, G, w, ax int32
	var ay, az, aA, aB, H, x, aC, aD, aE, aF, aG, I, y, aH, aI, aJ int32
	var aK, aL, J, z, aM, aN, aO, aP, aQ, K, t, aR, aS, aT, aU, aV int32
	var aW, L, h, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, N, i int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, O, e, bi, bj, bk, bl int32
	var bm, bn, bo, P, Q, bp, bq, br, bs, R, l, bt, bu, bv, bw, bx int32
	var by, bz, bA, S, p, bB, bC, bD, bE, bF, bG, bH, T, q, bI, bJ int32
	var bK, bL, bM, bN, bO, U, u, bP, bQ, bR, bS, bT, bU, V, n, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, W, o, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, X, f, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, Y int32
	var j, cn, co, cp, cq, cr, cs, ct, cu, cv, Z, r, cw, cx, cy, cz int32
	var cA, cB, cC, aa, A, cD, cE, cF, cG, cH, ab, v, cI, cJ, cK, cL int32
	var cM, cN, ac, s, cO, cP, cQ, cR, cS, cT, cU, ad, d, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, ae, af, c9, da, db int32
	var dc, ag, g, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, ah int32
	var B, dp, dq, dr, ds, dt, ai, aj, ak, D, al, E, am, an, C int32
	ao = m.G0
	b = ao - 176
	m.G0 = b
	F = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		C = F
		goto b
	}
	k = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	G = Fn3283(m, b+92, b+96, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51]))) = G
	if G == 0 {
		goto a
	}
	w = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[48])))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[54])))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[55])))
	H = Fn3283(m, b+88, b+96, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[56]))) = H
	if H == 0 {
		goto a
	}
	x = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[48])))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[54])))
	aG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[59])))
	I = Fn3283(m, b+84, b+96, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[60]))) = I
	if I == 0 {
		goto a
	}
	y = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[48])))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[62])))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[63])))
	J = Fn3283(m, b+80, b+96, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[64]))) = J
	if J == 0 {
		goto a
	}
	z = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[48])))
	aP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[67])))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[68])))
	K = Fn3283(m, b+76, b+96, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[69]))) = K
	if K == 0 {
		goto a
	}
	t = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[48])))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[73])))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[74])))
	L = Fn3283(m, b+72, b+96, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[75]))) = L
	if L == 0 {
		goto a
	}
	h = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	N = Fn3283(m, b+68, b+96, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86]))) = N
	if N == 0 {
		goto a
	}
	i = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48])))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	O = Fn3283(m, b+64, b+96, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93]))) = O
	if O == 0 {
		goto a
	}
	e = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	R = Fn3283(m, b+60, b+96, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102]))) = R
	if R == 0 {
		goto a
	}
	l = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[48])))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106])))
	S = Fn3283(m, b+56, b+96, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[107]))) = S
	if S == 0 {
		goto a
	}
	p = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48])))
	bG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[111])))
	bH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[112])))
	T = Fn3283(m, b+52, b+96, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113]))) = T
	if T == 0 {
		goto a
	}
	q = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[48])))
	bN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[116])))
	bO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[117])))
	U = Fn3283(m, b+48, b+96, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[118]))) = U
	if U == 0 {
		goto a
	}
	u = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[48])))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[122])))
	bU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[123])))
	V = Fn3283(m, b+44, b+96, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[124]))) = V
	if V == 0 {
		goto a
	}
	n = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[48])))
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	W = Fn3283(m, b+40, b+96, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132]))) = W
	if W == 0 {
		goto a
	}
	o = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[48])))
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	X = Fn3283(m, b+36, b+96, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137]))) = X
	if X == 0 {
		goto a
	}
	f = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cm
	Y = Fn3283(m, b+32, b+96, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148]))) = Y
	if Y == 0 {
		goto a
	}
	j = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	cu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	cv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	Z = Fn3283(m, b+28, b+96, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157]))) = Z
	if Z == 0 {
		goto a
	}
	r = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[48])))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[160])))
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[161])))
	aa = Fn3283(m, b+24, b+96, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[162]))) = aa
	if aa == 0 {
		goto a
	}
	A = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[48])))
	cG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[165])))
	cH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[166])))
	ab = Fn3283(m, b+20, b+96, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[167]))) = ab
	if ab == 0 {
		goto a
	}
	v = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[48])))
	cM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[170])))
	cN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[171])))
	ac = Fn3283(m, b+16, b+96, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[172]))) = ac
	if ac == 0 {
		goto a
	}
	s = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[48])))
	cT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[175])))
	cU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[176])))
	ad = Fn3283(m, b+12, b+96, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[177]))) = ad
	if ad == 0 {
		goto a
	}
	d = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c8
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = af
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	da = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	db = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dc
	ag = Fn3283(m, b+8, b+96, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191]))) = ag
	if ag == 0 {
		goto a
	}
	g = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = de
	df = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = do
	ah = Fn3283(m, b+4, b+96, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200]))) = ah
	if ah == 0 {
		goto a
	}
	B = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[48])))
	ds = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[126])))
	dt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[202])))
	ai = Fn3283(m, b, b+96, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[203]))) = ai
	if ai == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		C = 0
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	D = 0
	if ak == D {
		an = D
		goto c
	}
	C = D
b:
	m.G0 = b + 176
	return C
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = an
	goto b
a:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		C = F
		goto b
	}
	E = -1
	am = al + E
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		C = E
		goto b
	}
	an = E
	goto c
}
func Fn3412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, ab, bK, O, P, ac, Q, ad, bL, bM, ae, bN, af, bO, ag int32
	var R, bP, E, bQ, bR, bS, F, ah, ai, G, aj, S, T, ak, bT, al int32
	var bU, am, j, c, an, ao, bV, bW, v, ap, aq, bX, bY, bZ, b0, o int32
	var b1, ar, as, at, b2, b3, b4, H, au, av, aw, ax, ay, az, aA, b5 int32
	var I, b6, J, b7, b8, p, q, K, aB, aC, b9, ca, aD, cb, aE, cc int32
	var cd, f, aF, ce, U, cf, w, aG, aH, cg, ch, ci, aI, g, cj, aJ int32
	var ck, aK, cl, cm, h, aL, aM, cn, aN, co, aO, cp, cq, l, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, V, cr, cs, aX, ct, cu, x, y, aY, aZ int32
	var a0, cv, W, a1, cw, cx, cy, cz, r, a2, a3, cA, cB, X, a4, cC int32
	var cD, a5, a6, cE, cF, a7, a8, a9, ba, n, bb, cG, Y, cH, z, bc int32
	var bd, cI, cJ, cK, be, i, cL, cM, Z, aa, bf, bg, bh, bi, bj, A int32
	var s, bk, bl, bm, bn, bo, bp, bq, t, u, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, d, e, bA, B, C, bB, bC, bD, bE, k, L, bF, bG int32
	var N, bH, bI, D int32
	var cN int64
	_, _, _ = bS, b1, b4
	bJ = m.G0
	b = bJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ab = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	cN = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cN
	if l3 == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto g
	}
	if O == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 60549
	b1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto N
	}
	ar = o + 7019
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	if l2 < 1 {
		goto P
	}
	as = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	if l2 < 1 {
		goto R
	}
	at = o + 26280
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at
	b2 = m.G26
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, o+98397, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	aw = m.G1
	Fn3282(m, aw+60537, 268, aw+1950)
	a = m.M
	D = 0
e:
	m.G0 = b + 80
	return D
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		goto i
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bG
	if bG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		D = k
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bH {
		D = k
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bI
	if bI != 0 {
		D = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	D = k
	goto e
p:
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if C == 0 {
		k = B
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bD {
		k = B
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		k = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	k = B
	goto b
a:
	bA = m.G1
	Fn3282(m, bA+60537, e, bA+1950)
	a = m.M
	B = 0
	C = d
	goto p
r:
	b5 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[206])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aA == 0 {
		goto T
	}
	if J == 0 {
		goto U
	}
	b7 = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	p = b7
V:
	q = 0
	K = 277
	if p == q {
		d = q
		e = K
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	b9 = m.G5
	if p == b9 {
		goto t
	}
	ca = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[206])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aE == 0 {
		goto W
	}
	cc = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	f = cc
X:
	if f == 0 {
		d = q
		e = K
		goto a
	}
	aF = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[209])))
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[210])))
	cf = *(*int32)(unsafe.Add(a, uint32(U)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ce, U, cf)
	a = m.M
	if w == 0 {
		goto Y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		g = w
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aG + 1
	g = w
u:
	cj = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[211])))
	ck = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aK == 0 {
		goto Z
	}
	cl = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, g, aJ)
	a = m.M
	h = cl
aa:
	if h == 0 {
		bq = g
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	cn = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[212])))
	co = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aO == 0 {
		goto ab
	}
	cp = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, h, aN)
	a = m.M
	l = cp
ac:
	if l != 0 {
		goto ad
	}
	t = 0
	u = h
x:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if t == 0 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bt {
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bu
	if bu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	if u == 0 {
		d = q
		e = K
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		d = q
		e = K
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bw
	bx = 277
	if bw != 0 {
		d = q
		e = bx
		goto a
	}
	by = u
	bz = bx
ae:
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	d = 0
	e = bz
	goto a
af:
	az = m.G1
	Fn3282(m, az+60537, 275, az+1950)
	a = m.M
	k = 0
	goto b
ag:
	ax = 0
	ay = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if ax <= ay {
		aA = ay
		goto r
	}
	d = ax
	e = 276
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
ah:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bW, b+64, int32(-2147483647), ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto z
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if v == 0 {
		goto af
	}
	bX = m.G33
	if j == bX {
		goto A
	}
	bY = m.G34
	if j == bY {
		goto A
	}
	bZ = m.G5
	if j != bZ {
		goto ag
	}
A:
	b0 = m.G33
	aA = base.B2i32(j == b0)
	goto r
m:
	switch l2 + -1 {
	case 0:
		S = 0
		goto B
	case 1:
		goto ai
	default:
		goto M
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
n:
	bL = m.G1
	bM = Fn3370(m, l3, l1+l2<<2, b+64, b+56, l2, O, bL+60549)
	a = m.M
	if bM < 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae != 0 {
		R = ae
		goto aj
	}
	bN = m.G34
	af = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < af {
		goto ak
	}
	bO = m.G34
	*(*int32)(unsafe.Add(a, uint32(bO))) = af + 1
ak:
	ag = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	R = ag
aj:
	if l2 != 0 {
		j = R
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bP != 0 {
		j = R
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 60549
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 99017
	bQ = m.G26
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, E+98397, b+32)
	a = m.M
	goto g
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ad {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	goto n
L:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ac {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ac + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto o
B:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	if S != 0 {
		j = S
		goto f
	}
	bT = m.G34
	al = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < al {
		goto ao
	}
	bU = m.G34
	*(*int32)(unsafe.Add(a, uint32(bU))) = al + 1
ao:
	am = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	j = am
	goto f
ai:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aj {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aj + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	S = G
	goto B
N:
	ar = o + 7679
	goto O
P:
	as = 1
	goto Q
R:
	at = o + 99017
	goto S
v:
	t = bq
	u = 0
	goto x
C:
	bq = 0
	goto v
c:
	bb = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[209])))
	Y = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[122])))
	cH = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cG, Y, cH)
	a = m.M
	if z == 0 {
		goto aq
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		i = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bc + 1
	i = z
D:
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cM = m.G32
	if cL == cM {
		goto ar
	}
	bj = b + 68
	A = i
	s = 0
	bk = -2147483646
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bl = Fn3280(m, A, bj, bk)
	a = m.M
	if s == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	if bl == 0 {
		goto l
	}
	B = bl
	C = n
	goto p
T:
	if J == 0 {
		goto at
	}
	cy = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	r = cy
au:
	if r != 0 {
		goto av
	}
	d = 0
	e = 280
	goto a
U:
	b8 = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	p = b8
	goto V
aw:
	cv = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[213])))
	a1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a1 {
		n = W
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a1 + 1
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[213])))
	n = cx
	goto c
t:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cs
	aX = 278
	ct = m.G39
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	x = Fn3280(m, cu, b+68, -2147483647)
	a = m.M
	if x == V {
		d = V
		e = aX
		goto a
	}
	y = 0
	Fn3315(m, x, y, y, y)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		d = y
		e = aX
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	a0 = 278
	if aZ == 0 {
		by = x
		bz = a0
		goto ae
	}
	d = y
	e = a0
	goto a
W:
	cd = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	f = cd
	goto X
Y:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto ax
	}
	cg = m.G8
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aH, ch)
	a = m.M
	if ci == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	aI = Fn3285(m, U)
	a = m.M
	if aI == 0 {
		goto C
	}
	g = aI
	goto u
Z:
	cm = m.Env.PyObject_GetAttr(m, g, aJ)
	a = m.M
	h = cm
	goto aa
ab:
	cq = m.Env.PyObject_GetAttr(m, h, aN)
	a = m.M
	l = cq
	goto ac
ad:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto F
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	aR = 0
	aS = Fn3390(m, f, l)
	a = m.M
	if aS < aR {
		t = l
		u = aR
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto G
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto H
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if aS == 0 {
		goto aw
	}
	goto t
at:
	cz = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	r = cz
	goto au
av:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	cA = m.G5
	if r != cA {
		goto ay
	}
	cB = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[215])))
	a4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a4 {
		n = X
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a4 + 1
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[215])))
	n = cD
	goto c
ay:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 1
az:
	a6 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a7 = 0
	a8 = m.Env.PyObject_VectorcallMethod(m, cF, b+64, int32(-2147483646), a7)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if a8 != 0 {
		n = a8
		goto c
	}
	d = a7
	e = 283
	goto a
l:
	d = n
	e = 284
	goto a
aq:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto aA
	}
	cI = m.G8
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, bd, cJ)
	a = m.M
	if cK == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	be = Fn3285(m, Y)
	a = m.M
	if be == 0 {
		goto l
	}
	i = be
	goto D
ar:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bf {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bf + 1
aB:
	bg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bg {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bg + 1
aC:
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	bj = b + 64
	A = Z
	s = aa
	bk = 3
	goto as
}
func Fn3503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn3468(m, b, l1, l2)
	a = m.M
	return c
}
func Fn4568(m *base.Module) int32 {
	a := m.M
	var a1, b, F, a2, G, f, a3, a4, a5, a6, a7, a8, H, u, a9, ba int32
	var I, J, bb, K, L, N, O, bc, P, j, bd, be, bf, bg, Q, R int32
	var bh, S, v, bi, bj, T, d, bk, bl, bm, bn, bo, bp, bq, br, U int32
	var k, bs, bt, bu, bv, V, W, bw, X, p, bx, by, bz, Y, e, bA int32
	var bB, bC, bD, bE, bF, bG, bH, Z, q, bI, bJ, bK, aa, w, bL, bM int32
	var ab, x, bN, bO, ac, ad, bP, ae, y, bQ, bR, af, z, bS, bT, ag int32
	var h, bU, bV, bW, bX, bY, ah, ai, bZ, aj, r, b0, b1, b2, ak, g int32
	var b3, b4, b5, b6, b7, b8, al, c, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, am, l, cj, ck, cl, cm, an, A, cn, ao, s, co, cp, cq int32
	var ap, aq, cr, ar, i, cs, ct, cu, cv, cw, as, at, cx, au, B, cy int32
	var cz, av, aw, cA, ax, ay, cB, az, n, cC, cD, cE, cF, aA, cG, aB int32
	var cH, aC, aD, cI, aE, aF, aG, cJ, aH, aI, cK, aJ, aK, C, cL, cM int32
	var aL, aM, cN, aN, cO, aO, cP, aP, cQ, aQ, cR, aR, aS, cS, aT, D int32
	var cT, cU, aU, E, cV, cW, aV, t, cX, cY, cZ, aW, o, c0, c1, c2 int32
	var c3, aX, c4, aY, c5, aZ, a0 int32
	var c6, c7 int64
	a1 = m.G0
	b = a1 - 48
	m.G0 = b
	F = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[217]))) = G
	if G == 0 {
		goto a
	}
	f = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a8
	H = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224]))) = H
	if H == 0 {
		goto a
	}
	u = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[227]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[229]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	c6 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b))) = c6
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[231]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	P = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[233]))) = P
	if P == 0 {
		goto a
	}
	j = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bg
	Q = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[238]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	S = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[240]))) = S
	if S == 0 {
		goto a
	}
	v = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[243]))) = T
	if T == 0 {
		goto a
	}
	d = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = br
	U = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245]))) = U
	if U == 0 {
		goto a
	}
	k = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bv
	V = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[249]))) = V
	if V == 0 {
		goto a
	}
	W = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	X = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[250]))) = X
	if X == 0 {
		goto a
	}
	p = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz
	Y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[252]))) = Y
	if Y == 0 {
		goto a
	}
	e = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bH
	Z = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[253]))) = Z
	if Z == 0 {
		goto a
	}
	q = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	aa = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[255]))) = aa
	if aa == 0 {
		goto a
	}
	w = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	ab = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[257]))) = ab
	if ab == 0 {
		goto a
	}
	x = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO
	ac = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[259]))) = ac
	if ac == 0 {
		goto a
	}
	ad = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bP
	ae = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[260]))) = ae
	if ae == 0 {
		goto a
	}
	y = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	af = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[261]))) = af
	if af == 0 {
		goto a
	}
	z = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bT
	ag = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[264]))) = ag
	if ag == 0 {
		goto a
	}
	h = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bY
	ah = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[267]))) = ah
	if ah == 0 {
		goto a
	}
	ai = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	aj = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[268]))) = aj
	if aj == 0 {
		goto a
	}
	r = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	ak = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[270]))) = ak
	if ak == 0 {
		goto a
	}
	g = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b8
	al = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[271]))) = al
	if al == 0 {
		goto a
	}
	c = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci
	am = m.Env.PyTuple_FromArray(m, b, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[281]))) = am
	if am == 0 {
		goto a
	}
	l = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm
	an = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[284]))) = an
	if an == 0 {
		goto a
	}
	A = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cn
	c7 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b))) = c7
	ao = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[287]))) = ao
	if ao == 0 {
		goto a
	}
	s = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq
	ap = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[290]))) = ap
	if ap == 0 {
		goto a
	}
	aq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cr
	ar = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[292]))) = ar
	if ar == 0 {
		goto a
	}
	i = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cw
	as = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[295]))) = as
	if as == 0 {
		goto a
	}
	at = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cx
	au = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[297]))) = au
	if au == 0 {
		goto a
	}
	B = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cz
	av = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[299]))) = av
	if av == 0 {
		goto a
	}
	aw = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cA
	ax = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[301]))) = ax
	if ax == 0 {
		goto a
	}
	ay = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cB
	az = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[302]))) = az
	if az == 0 {
		goto a
	}
	n = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cF
	aA = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[303]))) = aA
	if aA == 0 {
		goto a
	}
	cG = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cG
	aB = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	aC = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[305]))) = aC
	if aC == 0 {
		goto a
	}
	aD = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[306])))
	aE = m.G5
	aF = m.Env.PySlice_New(m, cI, aE, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[307]))) = aF
	if aF == 0 {
		goto a
	}
	aG = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ
	aH = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[309]))) = aH
	if aH == 0 {
		goto a
	}
	aI = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[310])))
	aJ = m.G5
	aK = m.Env.PySlice_New(m, cK, aJ, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[311]))) = aK
	if aK == 0 {
		goto a
	}
	C = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cM
	aL = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[312]))) = aL
	if aL == 0 {
		goto a
	}
	aM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cN
	aN = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[313]))) = aN
	if aN == 0 {
		goto a
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cO
	aO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cP
	aP = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[315]))) = aP
	if aP == 0 {
		goto a
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cQ
	aQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cR
	aR = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[316]))) = aR
	if aR == 0 {
		goto a
	}
	aS = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cS
	aT = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[318]))) = aT
	if aT == 0 {
		goto a
	}
	D = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	aU = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[320]))) = aU
	if aU == 0 {
		goto a
	}
	E = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cW
	aV = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[321]))) = aV
	if aV == 0 {
		goto a
	}
	t = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cZ
	aW = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[325]))) = aW
	if aW == 0 {
		goto a
	}
	o = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c3
	aX = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[326]))) = aX
	if aX == 0 {
		goto a
	}
	c4 = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c4
	aY = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c5
	aZ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[328]))) = aZ
	if aZ != 0 {
		a0 = 0
		goto b
	}
a:
	a0 = -1
b:
	m.G0 = b + 48
	return a0
}
func Fn4910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b4, b, b5, Z, aa, aq, b6, b7, r, Q, b8, b9, ca, R, ar int32
	var S, as, cb, ab, cc, G, at, T, cd, ce, cf, au, av, aw, cg, ch int32
	var ci, ax, g, cj, ck, ac, ad, ay, az, aA, aB, A, H, aC, aD, aE int32
	var s, aF, aG, aH, aI, aJ, cl, ae, cm, I, aK, aL, cn, co, cp, aM int32
	var e, cq, aN, cr, aO, cs, ct, h, U, aP, cu, cv, af, ag, aQ, aR int32
	var aS, aT, J, B, aU, aV, aW, d, aX, aY, aZ, a0, C, cw, a1, cx int32
	var a2, cy, cz, c, a3, cA, ah, cB, K, a4, a5, cC, cD, cE, a6, a7 int32
	var a8, a9, L, ba, i, cF, bb, cG, bc, cH, cI, f, bd, be, cJ, bf int32
	var cK, bg, cL, cM, D, V, bh, bi, bj, bk, bl, bm, bn, k, cN, cO int32
	var cP, bo, bp, bq, br, E, bs, bt, bu, cQ, ai, cR, N, bv, bw, cS int32
	var cT, cU, bx, j, cV, cW, aj, ak, by, bz, bA, bB, bC, O, F, bD int32
	var bE, bF, bG, bH, bI, bJ, W, X, bK, bL, al, am, an, ao, t, u int32
	var v, bM, bN, bO, l, n, o, p, bP, bQ, bR, bS, w, x, y, z int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, q, Y, b1, b2, b3, P int32
	var cX int64
	_, _ = ca, cf
	ap = 0
	b4 = m.G0
	b = b4 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	b5 = m.G1
	cX = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cX
	if l3 == ap {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto c
	}
	if Z == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 43626
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 99017
	cd = m.G26
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, T+98397, b)
	a = m.M
c:
	b3 = m.G1
	Fn4607(m, b3+43599, 307, b3+1913)
	a = m.M
	P = 0
e:
	m.G0 = b + 80
	return P
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		P = q
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b1 {
		P = q
		goto e
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b2
	if b2 != 0 {
		P = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	P = q
	goto e
f:
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		goto s
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bU
	if bU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if w == 0 {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bV {
		goto g
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bW
	if bW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	if x == 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bX {
		goto h
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bY
	if bY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	if z == 0 {
		q = y
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bZ {
		q = y
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b0
	if b0 != 0 {
		q = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = y
	goto d
t:
	w = bQ
	x = bR
	y = 0
	z = bS
	goto f
a:
	bP = m.G1
	Fn4607(m, bP+43599, p, bP+1913)
	a = m.M
	bQ = l
	bR = n
	bS = o
	goto t
u:
	bO = 0
	l = bO
	n = bO
	o = bN
	p = 309
	goto a
v:
	bN = 0
	goto u
b:
	bM = m.G1
	Fn4607(m, bM+43599, v, bM+1913)
	a = m.M
	bQ = t
	bR = u
	bS = 0
	goto t
i:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	t = al
	u = am
	v = ao
	goto b
j:
	cF = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[332])))
	cG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bc == 0 {
		goto O
	}
	cH = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, i, bb)
	a = m.M
	f = cH
P:
	if f != 0 {
		goto Q
	}
	W = i
	X = 312
R:
	bK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bK {
		t = d
		u = c
		v = X
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bL
	if bL != 0 {
		t = d
		u = c
		v = X
		goto b
	}
	al = d
	am = c
	an = W
	ao = X
	goto i
k:
	ba = m.G1
	Fn4607(m, ba+43599, 308, ba+1913)
	a = m.M
	q = 0
	goto d
l:
	cj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ck = m.G32
	if cj == ck {
		goto S
	}
	A = 0
	H = g
	aC = b + 68
	aD = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	aE = 0
	s = Fn4603(m, H, aC, aD, aE)
	a = m.M
	if A == aE {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	if s == 0 {
		goto k
	}
	aJ = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[330])))
	ae = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[333])))
	cm = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, cl, ae, cm)
	a = m.M
	if I == 0 {
		goto U
	}
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aK {
		e = I
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aK + 1
	e = I
x:
	cq = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[334])))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aO == 0 {
		goto V
	}
	cs = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, e, aN)
	a = m.M
	h = cs
W:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto X
	}
	if 1073741823 < U {
		goto y
	}
	aP = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cv = m.G32
	if cu == cv {
		goto Y
	}
	J = h
	B = 0
	aU = b + 68
	aV = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	aW = 0
	d = Fn4603(m, J, aU, aV, aW)
	a = m.M
	if B == aW {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	C = 0
	if d == C {
		bN = C
		goto u
	}
	cw = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[335])))
	cx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if a2 == 0 {
		goto aa
	}
	cy = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, s, a1)
	a = m.M
	c = cy
ab:
	if c != 0 {
		goto ac
	}
	l = d
	n = 0
	o = C
	p = 310
	goto a
ad:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ae
	}
	cg = m.G8
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aw, ch)
	a = m.M
	if ci == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	ax = Fn4614(m, ab)
	a = m.M
	if ax == 0 {
		goto k
	}
	g = ax
	goto l
af:
	if r == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
o:
	as = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[330])))
	ab = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[331])))
	cc = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cb, ab, cc)
	a = m.M
	if G == 0 {
		goto ad
	}
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		g = G
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = at + 1
	g = G
	goto l
q:
	if l2 != 1 {
		goto N
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	S = R
	goto o
r:
	b6 = m.G1
	b7 = Fn4873(m, l3, l1+l2<<2, b+64, b+60, l2, Z, b6+43626)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b7 < 0 {
		goto af
	}
	if l2 != 0 {
		S = r
		goto o
	}
	if r != 0 {
		S = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 43626
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 99017
	b8 = m.G26
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, Q+98397, b+32)
	a = m.M
	goto c
M:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aq {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aq + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto r
S:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ay {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ay + 1
ai:
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < az {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = az + 1
aj:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	A = ad
	H = ac
	aC = b + 64
	aD = 2
	goto T
U:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto ak
	}
	cn = m.G8
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aL, co)
	a = m.M
	if cp == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aM = Fn4614(m, ae)
	a = m.M
	if aM == 0 {
		goto v
	}
	e = aM
	goto x
V:
	ct = m.Env.PyObject_GetAttr(m, e, aN)
	a = m.M
	h = ct
	goto W
X:
	if U <= 1073741823 {
		goto al
	}
	a7 = 0
	t = a7
	u = a7
	v = 309
	goto b
Y:
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aQ + 1
am:
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
an:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	J = af
	B = ag
	aU = b + 64
	aV = 2
	goto Z
aa:
	cz = m.Env.PyObject_GetAttr(m, s, a1)
	a = m.M
	c = cz
	goto ab
ac:
	a3 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[330])))
	ah = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[333])))
	cB = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ah, cB)
	a = m.M
	if K == 0 {
		goto ao
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a4 {
		i = K
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a4 + 1
	i = K
	goto j
ao:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto C
	}
	cC = m.G8
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, a5, cD)
	a = m.M
	if cE != 0 {
		goto ap
	}
	l = d
	n = c
	o = C
	p = 312
	goto a
C:
	a6 = Fn4614(m, ah)
	a = m.M
	if a6 != 0 {
		i = a6
		goto j
	}
	l = d
	n = c
	o = C
	p = 312
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
al:
	a8 = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	a9 = 309
	L = 0
	if a8 == L {
		al = L
		am = L
		an = e
		ao = a9
		goto i
	}
	t = L
	u = L
	v = a9
	goto b
O:
	cI = m.Env.PyObject_GetAttr(m, i, bb)
	a = m.M
	f = cI
	goto P
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto D
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	cJ = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[336])))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bg == 0 {
		goto aq
	}
	cL = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, f, bf)
	a = m.M
	D = cL
ar:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if D == 0 {
		goto as
	}
	if 1073741823 < V {
		goto E
	}
	bh = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	if c != D {
		goto at
	}
	bk = 0
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		w = d
		x = c
		y = bl
		z = bk
		goto f
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	w = d
	x = c
	y = bn
	z = bk
	goto f
aq:
	cM = m.Env.PyObject_GetAttr(m, f, bf)
	a = m.M
	D = cM
	goto ar
G:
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
	bu = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[330])))
	ai = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[337])))
	cR = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, ai, cR)
	a = m.M
	if N == 0 {
		goto au
	}
	bv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bv {
		j = N
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bv + 1
	j = N
I:
	cV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cW = m.G32
	if cV == cW {
		goto av
	}
	bC = b + 68
	O = j
	F = 0
	bD = -2147483646
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	bE = 0
	bF = Fn4603(m, O, bC, bD, bE)
	a = m.M
	if F == bE {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bI {
		goto J
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ
	if bJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	if bF != 0 {
		w = d
		x = c
		y = bF
		z = E
		goto f
	}
	l = d
	n = c
	o = E
	p = 316
	goto a
as:
	if V <= 1073741823 {
		goto ax
	}
	t = d
	u = c
	v = 312
	goto b
at:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		l = d
		n = c
		o = C
		p = 315
		goto a
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[338])))
	cP = m.Env.PyObject_GetOptionalAttr(m, d, cO, b+64)
	a = m.M
	if cP != 0 {
		goto ay
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bo + 1
az:
	E = k
	goto G
ay:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bp != 0 {
		E = bp
		goto G
	}
	W = k
	X = 315
	goto R
ax:
	bq = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	br = 312
	if bq != 0 {
		t = d
		u = c
		v = br
		goto b
	}
	al = d
	am = c
	an = f
	ao = br
	goto i
au:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto K
	}
	cS = m.G8
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, bw, cT)
	a = m.M
	if cU != 0 {
		goto aA
	}
	l = d
	n = c
	o = E
	p = 316
	goto a
K:
	bx = Fn4614(m, ai)
	a = m.M
	if bx != 0 {
		j = bx
		goto I
	}
	l = d
	n = c
	o = E
	p = 316
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
av:
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+12))
	by = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < by {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = by + 1
aB:
	bz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bz {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bz + 1
aC:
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
	bC = b + 64
	O = aj
	F = ak
	bD = 3
	goto aw
}
func Fn5098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, cc, b, d, L, N, au, O, av, P, aw, Q, ax, R, ay, S int32
	var az, T, aA, U, aB, V, aC, cd, ce, aD, cf, aE, cg, aF, W, aG int32
	var ch, aH, ci, aI, X, aJ, cj, aK, ck, aL, Y, aM, cl, aN, cm, aO int32
	var Z, aP, cn, aQ, co, aR, aa, aS, cp, aT, cq, aU, ab, aV, cr, aW int32
	var cs, aX, ac, aY, ct, aZ, cu, a0, ad, cv, f, cw, cx, cy, g, a1 int32
	var a2, ae, a3, af, a4, ag, a5, ah, a6, ai, a7, aj, a8, ak, a9, h int32
	var ba, bb, al, bc, cz, am, cA, bd, cB, be, an, bf, cC, bg, cD, bh int32
	var ao, bi, cE, bj, cF, bk, ap, bl, cG, bm, cH, bn, aq, bo, cI, bp int32
	var cJ, bq, ar, br, cK, bs, cL, bt, as, bu, cM, bv, cN, bw, at, bx int32
	var cO, by, cP, bz, i, j, k, l, n, o, p, q, cQ, r, s, bA int32
	var bB, t, bC, bD, u, bE, bF, v, bG, bH, w, bI, bJ, x, bK, bL int32
	var y, bM, bN, z, bO, bP, A, bQ, bR, c, cR, bS, bT, bU, cS, cT int32
	var cU, B, bV, bW, C, bX, bY, D, bZ, b0, E, b1, b2, F, b3, b4 int32
	var G, b5, b6, H, b7, b8, I, b9, ca, cb, e int32
	var J, cV, cW, cX, cY, cZ int64
	_, _, _ = cy, cR, cU
	K = 0
	cc = m.G0
	b = cc - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	d = m.G1
	cV = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cZ
	if l3 == K {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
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
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8:
		goto D
	case 9:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 39601
	cR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto O
	}
	bS = c + 7019
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	if l2 < 1 {
		goto Q
	}
	bT = 9
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT
	if l2 < 1 {
		goto S
	}
	bU = c + 26280
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU
	cS = m.G26
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, c+98397, b)
	a = m.M
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if B == 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bV {
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bW
	if bW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if C == 0 {
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bX {
		goto f
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bY
	if bY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if D == 0 {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bZ {
		goto g
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b0
	if b0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if E == 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b1 {
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b2
	if b2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if F == 0 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		goto i
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if G == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if H == 0 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b7 {
		goto k
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b8
	if b8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if I == 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b9 {
		goto l
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ca
	if ca != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	cb = m.G1
	Fn5018(m, cb+39584, 129, cb+1563)
	a = m.M
	e = 0
b:
	m.G0 = b + 160
	return e
c:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	r = Fn5099(m, cQ, k, i, l, j, n, o, p, q)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bE {
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bF
	if bF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if v == 0 {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bG {
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bH
	if bH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bI {
		goto q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bJ
	if bJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	x = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if x == 0 {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bK {
		goto r
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bL
	if bL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if y == 0 {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bM {
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	if bN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if z == 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bO {
		goto t
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bP
	if bP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if A == 0 {
		e = r
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		e = r
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bR
	if bR != 0 {
		e = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = r
	goto b
u:
	switch l2 + -1 {
	case 0:
		bb = K
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto K
	case 7:
		goto L
	case 8:
		goto U
	default:
		goto N
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if g == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
v:
	cd = m.G1
	ce = Fn5070(m, l3, l1+l2<<2, b+64, b+112, l2, L, cd+39601)
	a = m.M
	if ce < 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aD != 0 {
		W = aD
		goto V
	}
	cf = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < aE {
		goto W
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = aE + 1
W:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	W = aF
V:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG != 0 {
		X = aG
		goto X
	}
	ch = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aH {
		goto Y
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = aH + 1
Y:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	X = aI
X:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ != 0 {
		Y = aJ
		goto Z
	}
	cj = m.G33
	aK = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < aK {
		goto aa
	}
	ck = m.G33
	*(*int32)(unsafe.Add(a, uint32(ck))) = aK + 1
aa:
	aL = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	Y = aL
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aM != 0 {
		Z = aM
		goto ab
	}
	cl = m.G34
	aN = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aN {
		goto ac
	}
	cm = m.G34
	*(*int32)(unsafe.Add(a, uint32(cm))) = aN + 1
ac:
	aO = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	Z = aO
ab:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP != 0 {
		aa = aP
		goto ad
	}
	cn = m.G34
	aQ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aQ {
		goto ae
	}
	co = m.G34
	*(*int32)(unsafe.Add(a, uint32(co))) = aQ + 1
ae:
	aR = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	aa = aR
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aS != 0 {
		ab = aS
		goto af
	}
	cp = m.G34
	aT = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aT {
		goto ag
	}
	cq = m.G34
	*(*int32)(unsafe.Add(a, uint32(cq))) = aT + 1
ag:
	aU = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	ab = aU
af:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aV != 0 {
		ac = aV
		goto ah
	}
	cr = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aW {
		goto ai
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = aW + 1
ai:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX
	ac = aX
ah:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aY != 0 {
		ad = aY
		goto aj
	}
	ct = m.G33
	aZ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aZ {
		goto ak
	}
	cu = m.G33
	*(*int32)(unsafe.Add(a, uint32(cu))) = aZ + 1
ak:
	a0 = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a0
	ad = a0
aj:
	if l2 != 0 {
		i = X
		j = Z
		k = W
		l = Y
		n = aa
		o = ab
		p = ac
		q = ad
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cv != 0 {
		i = X
		j = Z
		k = W
		l = Y
		n = aa
		o = ab
		p = ac
		q = ad
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 39601
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 99017
	cw = m.G26
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, f+98397, b+32)
	a = m.M
	goto d
w:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aC {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aC + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	goto v
x:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	goto w
y:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aA {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aA + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	goto x
z:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < az {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = az + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	goto y
A:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ay {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ay + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	goto z
B:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ax {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ax + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	goto A
C:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
	goto B
D:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < av {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = av + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = O
	goto C
M:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < au {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = au + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = N
	goto D
E:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bc {
		am = bb
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bc + 1
	cz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	am = cz
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	if am != 0 {
		an = am
		goto av
	}
	cA = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < bd {
		goto aw
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = bd + 1
aw:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	an = be
av:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bf != 0 {
		ao = bf
		goto ax
	}
	cC = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < bg {
		goto ay
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = bg + 1
ay:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bh
	ao = bh
ax:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bi != 0 {
		ap = bi
		goto az
	}
	cE = m.G33
	bj = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < bj {
		goto aA
	}
	cF = m.G33
	*(*int32)(unsafe.Add(a, uint32(cF))) = bj + 1
aA:
	bk = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	ap = bk
az:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bl != 0 {
		aq = bl
		goto aB
	}
	cG = m.G34
	bm = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < bm {
		goto aC
	}
	cH = m.G34
	*(*int32)(unsafe.Add(a, uint32(cH))) = bm + 1
aC:
	bn = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	aq = bn
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bo != 0 {
		ar = bo
		goto aD
	}
	cI = m.G34
	bp = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < bp {
		goto aE
	}
	cJ = m.G34
	*(*int32)(unsafe.Add(a, uint32(cJ))) = bp + 1
aE:
	bq = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	ar = bq
aD:
	br = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if br != 0 {
		as = br
		goto aF
	}
	cK = m.G34
	bs = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < bs {
		goto aG
	}
	cL = m.G34
	*(*int32)(unsafe.Add(a, uint32(cL))) = bs + 1
aG:
	bt = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	as = bt
aF:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bu != 0 {
		at = bu
		goto aH
	}
	cM = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < bv {
		goto aI
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = bv + 1
aI:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bw
	at = bw
aH:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bx != 0 {
		i = ao
		j = aq
		k = an
		l = ap
		n = ar
		o = as
		p = at
		q = bx
		goto c
	}
	cO = m.G33
	by = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < by {
		goto aJ
	}
	cP = m.G33
	*(*int32)(unsafe.Add(a, uint32(cP))) = by + 1
aJ:
	bz = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bz
	i = ao
	j = aq
	k = an
	l = ap
	n = ar
	o = as
	p = at
	q = bz
	goto c
F:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ba + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	bb = h
	goto E
G:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a9 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a9 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	goto F
H:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a8 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a8 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	goto G
I:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a7 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a7 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
	goto H
J:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a6 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a6 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	goto I
K:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a5 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a5 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ag
	goto J
L:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a4 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a4 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = af
	goto K
U:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a3 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a3 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	goto L
O:
	bS = c + 7679
	goto P
Q:
	bT = 1
	goto R
S:
	bU = c + 99017
	goto T
}
func Fn7759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, b, av, bR, N, aw, aa, ax, ab, ay, bS, bT, ac, az, ad, aA int32
	var O, bU, bV, bW, bX, bY, aB, ae, af, aC, bZ, aD, aE, ag, u, v int32
	var b0, b1, b2, b3, aF, b4, g, ah, r, b5, ai, s, b6, aG, aj, aH int32
	var ak, aI, b7, h, i, j, aJ, b8, al, b9, y, aK, aL, ca, cb, cc int32
	var aM, t, cd, ce, c, aN, aO, cf, cg, ch, aP, aQ, am, ci, cj, ck int32
	var cl, an, cm, aR, aS, P, cn, co, cp, Q, z, ao, aT, aU, aV, d int32
	var cq, ap, aq, ar, aW, cr, cs, ct, aX, cu, aY, aZ, a0, cv, a1, a2 int32
	var cw, a3, cx, a4, a5, cy, cz, cA, cB, cC, k, a6, w, a7, a8, a9 int32
	var ba, R, bb, bc, bd, be, bf, x, bg, bh, bi, bj, bk, bl, bm, l int32
	var f, bn, cD, cE, bo, bp, as, e, cF, bq, br, cG, cH, cI, cJ, cK int32
	var bs, at, cL, au, bt, cM, cN, bu, S, A, B, bv, n, o, p, q int32
	var T, bw, bx, C, D, E, F, U, by, bz, bA, G, H, I, J, bB int32
	var bC, bD, bE, bF, bG, V, bH, bI, W, bJ, bK, K, X, cO, cP, cQ int32
	var Y, bL, bM, Z, bN, bO, bP, L int32
	var cR int64
	var cS float64
	_, _ = bW, cQ
	bQ = m.G0
	b = bQ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	av = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	cR = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	if l3 == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto v
	}
	aw = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto w
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 46200
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 26280
	bU = m.G26
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, O+98397, b)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Z == 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bN {
		goto k
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bO
	if bO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	bP = m.G1
	Fn7660(m, bP+46190, 23, bP+1735)
	a = m.M
	L = 0
g:
	m.G0 = b + 96
	return L
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Y == 0 {
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bL {
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bM
	if bM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 46200
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 26280
	cO = m.G26
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, X+98397, b+32)
	a = m.M
	goto e
P:
	K = u + 2
	goto a
Q:
	K = u + 3
	goto a
h:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	ai = b5
R:
	s = *(*int32)(unsafe.Add(a, uint32(ai)))
	if s == 0 {
		goto S
	}
	b6 = m.G5
	if s != b6 {
		goto T
	}
S:
	aG = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aG != 0 {
		ai = aG
		goto R
	}
	aj = 0
	h = aj
	i = aj
	j = aj
U:
	aJ = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[346])))
	al = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[347])))
	b9 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, b8, al, b9)
	a = m.M
	if y == 0 {
		goto V
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		t = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	t = y
x:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[348])))
	c = m.Env.PyNumber_Power(m, b4, ce, t)
	a = m.M
	if c == 0 {
		aQ = t
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cg = m.G11
	if cf != cg {
		goto W
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ch&2 != 0 {
		goto X
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aP + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	z = g
Z:
	ao = 52
	aT = m.Env.PyObject_Hash(m, z)
	a = m.M
	if aT == -1 {
		A = c
		B = ao
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto A
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	d = m.Env.PyLong_FromSsize_t(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if d != 0 {
		goto aa
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ap = c
	aq = cq
	ar = 52
ab:
	Fn7764(m, r, i, h, j)
	a = m.M
	if aq != 0 {
		ba = ap
		R = aq
		bb = ar
		goto B
	}
	aW = 0
	n = ap
	o = aW
	p = aW
	q = ar
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if T == 0 {
		C = n
		D = o
		E = p
		F = q
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bw {
		C = n
		D = o
		E = p
		F = q
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bx
	if bx != 0 {
		C = n
		D = o
		E = p
		F = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	C = n
	D = o
	E = p
	F = q
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		goto l
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	if bz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	bA = m.G1
	Fn7660(m, bA+46190, F, bA+1735)
	a = m.M
	G = 0
	H = C
	I = D
	J = E
ac:
	if H == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	if J == 0 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bD {
		goto n
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bE
	if bE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	if I == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if W == 0 {
		L = G
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bJ {
		L = G
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bK
	if bK != 0 {
		L = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	L = G
	goto g
C:
	aB = (2 - l2) & 3
	if aB == 0 {
		ag = l2
		goto ad
	}
	ae = l2
	af = b + 80 + l2<<2
	aC = aB
ae:
	bZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if bZ == 0 {
		K = ae
		goto a
	}
	aD = ae + 1
	aE = aC + -1
	if aE != 0 {
		ae = aD
		af = af + 4
		aC = aE
		goto ae
	}
	ag = aD
ad:
	if uint32(l2+1) < 3 {
		goto h
	}
	u = ag
	v = b + 80 + ag<<2
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b0 == 0 {
		K = u
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if b1 != 0 {
		goto ag
	}
	K = u + 1
	goto a
M:
	bX = m.G1
	bY = Fn7760(m, l3, aw, b+64, b+80, l2, N, bX+46200)
	a = m.M
	if bY < 0 {
		goto e
	}
	goto C
v:
	if l2 != 2 {
		goto O
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = az + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	goto h
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	bS = m.G1
	bT = Fn7760(m, l3, aw, b+64, b+80, l2, N, bS+46200)
	a = m.M
	if bT < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto C
N:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	goto w
ag:
	b2 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if b2 == 0 {
		goto P
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if b3 == 0 {
		goto Q
	}
	aF = u + 4
	if aF != 2 {
		u = aF
		v = v + 16
		goto af
	}
	goto h
T:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aH + 1
al:
	ak = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aI {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aI + 1
am:
	b7 = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	h = s
	i = ak
	j = b7
	goto U
b:
	Fn7764(m, r, i, h, j)
	a = m.M
	bv = 0
	n = A
	o = bv
	p = bv
	q = B
	goto i
c:
	bn = 0
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[349])))
	bo = Fn7766(m, g, cE)
	a = m.M
	if bn <= bo {
		goto an
	}
	n = l
	o = bn
	p = f
	q = 53
	goto i
ao:
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	x = m.Env.PyLong_FromSsize_t(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	if x == 0 {
		A = c
		B = ao
		goto b
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	if i == bg {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if h == 0 {
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if j == 0 {
		l = c
		f = x
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		l = c
		f = x
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		l = c
		f = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = c
	f = x
	goto c
B:
	bc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
E:
	n = ba
	o = 0
	p = 0
	q = bb
	goto i
aa:
	cr = m.G5
	if d == cr {
		goto ap
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = m.G11
	if cs != ct {
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aX) {
		goto aq
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = cu * (1 - aX&3)
	if aY != 0 {
		goto ar
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		k = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
	k = d
d:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	if k == 0 {
		A = c
		B = ao
		goto b
	}
	w = k
as:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a9 = m.Env.PyObject_Hash(m, w)
	a = m.M
	if a9 != -1 {
		goto ao
	}
	Fn7764(m, r, i, h, j)
	a = m.M
	ba = c
	R = w
	bb = 52
	goto B
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	if Q != 0 {
		z = Q
		goto Z
	}
	A = c
	B = 52
	goto b
W:
	cp = m.Env.PyNumber_Absolute(m, g)
	a = m.M
	Q = cp
	goto G
at:
	an = m.G1
	Fn7660(m, an+46190, 32, an+1735)
	a = m.M
	Fn7763(m, r, b+64, b+92, b+88)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[350])))
	aR = Fn7644(m, cm)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aR != 0 {
		goto au
	}
	ap = 0
	aq = aS
	ar = 35
	goto ab
X:
	cl = Fn7762(m, g)
	a = m.M
	Q = cl
	goto G
y:
	Fn7631(m, aQ)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	ci = m.G39
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = Fn7761(m, r, cj)
	a = m.M
	if ck != 0 {
		goto at
	}
	A = am
	B = 32
	goto b
V:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto av
	}
	ca = m.G8
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aL, cb)
	a = m.M
	if cc == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aM = Fn7656(m, al)
	a = m.M
	if aM != 0 {
		t = aM
		goto x
	}
aw:
	aQ = 0
	goto y
au:
	Fn7631(m, aS)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	cn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn7631(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	co = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn7631(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	Fn7764(m, r, i, h, j)
	a = m.M
	l = P
	f = aR
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = c
	goto as
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + 1
	goto t
ax:
	cC = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(a1)*base.I64_extend_i32_s(aY))
	a = m.M
	k = cC
	goto d
ap:
	cA = m.G5
	cB = m.Env.PyNumber_Multiply(m, cA, c)
	a = m.M
	k = cB
	goto d
s:
	cz = Fn7765(m, d, c, 0)
	a = m.M
	k = cz
	goto d
I:
	cx = m.G11
	a4 = *(*int32)(unsafe.Add(a, uint32(cx)+48))
	if a4 == 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if a5 == 0 {
		goto s
	}
	cy = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	k = cy
	goto d
aq:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cw&1 == 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3 < 1073741824 {
		a6 = a3
		goto H
	}
	goto t
ar:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(a0) {
		goto I
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = cv * (1 - a0&3)
	if a1 != 0 {
		goto ax
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a2 {
		goto t
	}
	a6 = a2
	goto H
an:
	if bo == 0 {
		goto ay
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		e = f
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bp + 1
	e = f
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cF = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[348])))
	if e == bq {
		goto az
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cG = m.G11
	if br != cG {
		goto aA
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cH&-6 != 10 {
		goto K
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = base.B2i32(cI == 1)
L:
	if at == 0 {
		goto K
	}
az:
	cL = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[351])))
	bt = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bt {
		S = au
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bt + 1
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[351])))
	S = cN
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	G = S
	H = l
	I = e
	J = f
	goto ac
ay:
	as = m.Env.PyNumber_Negative(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	if as == 0 {
		C = l
		D = 0
		E = f
		F = 53
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	e = as
	goto J
K:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		S = e
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bu + 1
	S = e
	goto u
aA:
	cJ = m.G12
	if br == cJ {
		cS = *(*float64)(unsafe.Add(a, uint32(e)+8))
		at = base.F64_eq(cS, float64(-1))
		goto L
	}
	cK = m.Env.PyObject_RichCompare(m, e, bq, int32(2))
	a = m.M
	bs = Fn7767(m, cK)
	a = m.M
	if 0 <= bs {
		at = bs
		goto L
	}
	n = l
	o = e
	p = f
	q = 54
	goto i
}
func Fn9244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bJ, c, bK, N, O, aa, P, bL, bM, r, C, bN, bO, bP, D int32
	var ab, e, bQ, ac, bR, ad, bS, E, bT, bU, bV, ae, af, bW, j, ag int32
	var ah, ai, aj, bX, bY, F, b, ak, Q, al, am, an, bZ, ao, b0, ap int32
	var b1, b2, i, b3, aq, ar, b4, b5, b6, as, b7, at, b8, y, au, av int32
	var b9, ca, cb, cc, aw, ax, cd, ay, ce, az, cf, cg, k, aA, aB, aC int32
	var ch, ci, n, aD, R, aE, aF, aG, cj, ck, cl, cm, aH, aI, aJ, aK int32
	var aL, S, aM, cn, co, cp, cq, aN, aO, aP, aQ, T, cr, cs, v, aR int32
	var aS, aT, ct, cu, aU, aV, aW, U, aX, cv, aY, cw, aZ, cx, cy, l int32
	var a0, a1, a2, cz, cA, d, a3, V, a4, a5, a6, cB, cC, cD, cE, a7 int32
	var a8, a9, ba, cF, cG, w, bb, bc, cH, cI, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, W, cJ, cK, x, bo, bp, bq, cL, cM, br, s int32
	var z, A, bs, bt, bu, bv, X, bw, Y, G, H, bx, by, bz, bA, f int32
	var g, h, bB, o, p, q, I, J, K, bC, bD, t, u, bE, bF, L int32
	var bG, bH, bI, B int32
	var cN int64
	var cO float64
	_, _ = bP, bV
	Z = 0
	bJ = m.G0
	c = bJ - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Z
	bK = m.G1
	cN = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cN
	if l3 == Z {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto b
	}
	if N == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 57303
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E + 99017
	bT = m.G26
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, E+98397, c)
	a = m.M
b:
	bI = m.G1
	Fn9099(m, bI+57278, 420, bI+1117)
	a = m.M
	B = 0
e:
	m.G0 = c + 64
	return B
q:
	ag = 421
	if j != 0 {
		goto J
	}
	ah = 0
	f = ah
	g = ah
	h = ag
a:
	bB = m.G1
	Fn9099(m, bB+57278, h, bB+1117)
	a = m.M
	o = f
	p = g
	q = 0
c:
	if o == 0 {
		t = p
		u = q
		goto h
	}
	I = o
	J = p
	K = q
K:
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		t = J
		u = K
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	if bD != 0 {
		t = J
		u = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	t = J
	u = K
h:
	if t == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if L == 0 {
		B = u
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		B = u
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bH
	if bH != 0 {
		B = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = u
	goto e
L:
	bW = m.Env.PyObject_GetAttr(m, e, ac)
	a = m.M
	j = bW
	goto q
M:
	if r == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
j:
	bQ = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[353])))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ad == 0 {
		goto L
	}
	bS = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, e, ac)
	a = m.M
	j = bS
	goto q
o:
	if l2 != 1 {
		goto I
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = D
	e = D
	goto j
p:
	P = 0
	bL = m.G1
	bM = Fn9199(m, l3, l1+l2<<2, c+56, P, c+52, l2, N, bL+57303, P)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bM < P {
		goto M
	}
	if l2 != 0 {
		e = r
		goto j
	}
	if r != 0 {
		e = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C + 57303
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C + 99017
	bN = m.G26
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, C+98397, c+32)
	a = m.M
	goto b
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = O
	goto p
J:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ai + 1
P:
	aj = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	F = 0
	b = m.Env.PyObject_VectorcallMethod(m, bY, c+56, int32(-2147483646), F)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto k
	}
	Q = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		am = Q
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto k
	}
	am = al
Q:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if b == 0 {
		f = 0
		g = F
		h = ag
		goto a
	}
	bZ = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[356])))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if ap == 0 {
		goto R
	}
	b1 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, e, ao)
	a = m.M
	i = b1
S:
	if i != 0 {
		goto T
	}
	f = b
	g = F
	h = 422
	goto a
R:
	b2 = m.Env.PyObject_GetAttr(m, e, ao)
	a = m.M
	i = b2
	goto S
T:
	b3 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[357])))
	if i != aq {
		goto U
	}
	y = 1
f:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if y == 0 {
		goto V
	}
	b9 = m.G33
	if b == b9 {
		goto s
	}
	ca = m.G34
	if b == ca {
		goto s
	}
	cb = m.G5
	if b != cb {
		goto W
	}
s:
	cc = m.G33
	bm = base.B2i32(b == cc)
X:
	if bm == 0 {
		goto t
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bn {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bn + 1
Y:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = W
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	x = m.Env.PyObject_VectorcallMethod(m, cK, c+56, int32(-2147483647), W)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	if x != 0 {
		goto Z
	}
	f = b
	g = W
	h = 425
	goto a
t:
	bx = 0
	by = m.G34
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < bz {
		o = b
		p = bx
		q = by
		goto c
	}
	bA = m.G34
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz + 1
	o = b
	p = bx
	q = bA
	goto c
g:
	I = b
	J = 0
	K = H
	goto K
l:
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
	H = G
	goto g
aa:
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bu {
		goto v
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bv
	if bv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if br != 1 {
		goto t
	}
	X = m.G33
	bw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741824 <= bw {
		H = X
		goto g
	}
	Y = bw
	G = X
	goto l
d:
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bs {
		goto w
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bt
	if bt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	f = b
	g = A
	h = z
	goto a
U:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b4 = m.G11
	if ar != b4 {
		goto ab
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if b5&-6 != 8 {
		y = 0
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	y = base.B2i32(b8 == 11)
	goto f
ab:
	b6 = m.G12
	if ar == b6 {
		cO = *(*float64)(unsafe.Add(a, uint32(i)+8))
		y = base.F64_eq(cO, float64(11))
		goto f
	}
	as = 0
	b7 = m.Env.PyObject_RichCompare(m, i, aq, int32(2))
	a = m.M
	at = Fn9218(m, b7)
	a = m.M
	if as <= at {
		y = at
		goto f
	}
	s = i
	z = 422
	A = as
	goto d
V:
	cd = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[353])))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if az == 0 {
		goto ac
	}
	cf = m.T0[az].(func(*base.Module, int32, int32) int32)(m, e, ay)
	a = m.M
	k = cf
ad:
	aA = 433
	if k == 0 {
		f = b
		g = F
		h = aA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aB + 1
ae:
	aC = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	n = m.Env.PyObject_VectorcallMethod(m, ci, c+56, int32(-2147483646), int32(0))
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto m
	}
	R = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		aF = R
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE
af:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if n != 0 {
		goto ag
	}
	f = b
	g = 0
	h = aA
	goto a
W:
	aw = 0
	ax = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if aw <= ax {
		bm = ax
		goto X
	}
	f = b
	g = aw
	h = 425
	goto a
ac:
	cg = m.Env.PyObject_GetAttr(m, e, ay)
	a = m.M
	k = cg
	goto ad
ag:
	cj = m.G33
	if n == cj {
		goto x
	}
	ck = m.G34
	if n == ck {
		goto x
	}
	cl = m.G5
	if n != cl {
		goto ah
	}
x:
	cm = m.G33
	aJ = base.B2i32(n == cm)
ai:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if aJ == 0 {
		goto aj
	}
	S = m.G34
	aM = *(*int32)(unsafe.Add(a, uint32(S)))
	if aM < 1073741824 {
		Y = aM
		G = S
		goto l
	}
	H = S
	goto g
ah:
	aH = 0
	aI = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if aH <= aI {
		aJ = aI
		goto ai
	}
	s = n
	z = 433
	A = aH
	goto d
aj:
	cn = m.G33
	if b == cn {
		goto z
	}
	co = m.G34
	if b == co {
		goto z
	}
	cp = m.G5
	if b != cp {
		goto ak
	}
z:
	cq = m.G33
	aP = base.B2i32(b == cq)
al:
	if aP == 0 {
		goto A
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ + 1
am:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = T
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	v = m.Env.PyObject_VectorcallMethod(m, cs, c+56, int32(-2147483647), T)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	if v != 0 {
		goto an
	}
	f = b
	g = T
	h = 438
	goto a
ak:
	aN = 0
	aO = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if aN <= aO {
		aP = aO
		goto al
	}
	f = b
	g = aN
	h = 438
	goto a
A:
	cv = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[353])))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aZ == 0 {
		goto ao
	}
	cx = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, e, aY)
	a = m.M
	l = cx
ap:
	a0 = 442
	if l != 0 {
		goto aq
	}
	f = b
	g = 0
	h = a0
	goto a
an:
	aT = 0
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[359])))
	aU = m.Env.PySequence_Contains(m, v, cu)
	a = m.M
	if !(aT <= aU) {
		s = v
		z = 438
		A = aT
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto C
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if aU != 1 {
		goto A
	}
	U = m.G34
	aX = *(*int32)(unsafe.Add(a, uint32(U)))
	if aX < 1073741824 {
		Y = aX
		G = U
		goto l
	}
	H = U
	goto g
ao:
	cy = m.Env.PyObject_GetAttr(m, e, aY)
	a = m.M
	l = cy
	goto ap
aq:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a1 + 1
ar:
	a2 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l
	d = m.Env.PyObject_VectorcallMethod(m, cA, c+56, int32(-2147483646), int32(0))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto n
	}
	V = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		a5 = V
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4
as:
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if d == 0 {
		f = b
		g = 0
		h = a0
		goto a
	}
	cB = m.G33
	if d == cB {
		goto D
	}
	cC = m.G34
	if d == cC {
		goto D
	}
	cD = m.G5
	if d != cD {
		goto at
	}
D:
	cE = m.G33
	a8 = base.B2i32(d == cE)
au:
	if a8 == 0 {
		goto E
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a9 + 1
av:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ba
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	w = m.Env.PyObject_VectorcallMethod(m, cG, c+56, int32(-2147483647), ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto F
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if w != 0 {
		goto aw
	}
	f = b
	g = d
	h = 443
	goto a
at:
	a7 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= a7 {
		a8 = a7
		goto au
	}
	f = b
	g = d
	h = 443
	goto a
E:
	bj = m.G33
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		o = b
		p = d
		q = bj
		goto c
	}
	bl = m.G33
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	o = b
	p = d
	q = bl
	goto c
aw:
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[359])))
	bd = m.Env.PySequence_Contains(m, w, cI)
	a = m.M
	if !(0 <= bd) {
		s = w
		z = 443
		A = d
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	if bd != 1 {
		goto E
	}
	bg = m.G34
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
		o = b
		p = d
		q = bg
		goto c
	}
	bi = m.G34
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh + 1
	o = b
	p = d
	q = bi
	goto c
Z:
	bq = 0
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[361])))
	br = m.Env.PySequence_Contains(m, x, cM)
	a = m.M
	if bq <= br {
		goto aa
	}
	s = x
	z = 425
	A = bq
	goto d
}
func Fn9498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, af, bz, I, ag, V, ah, W, ai, bA, bB, X, aj, Y, ak int32
	var J, bC, bD, bE, bF, bG, al, Z, aa, am, bH, an, ao, ab, C, D int32
	var bI, bJ, bK, bL, ap, aq, j, c, bM, ac, bN, E, ar, as, bO, bP int32
	var bQ, at, k, au, K, av, bR, L, aw, bS, ax, bT, bU, bV, ay, d int32
	var az, bW, aA, bX, bY, bZ, b0, b1, aB, aC, aD, aE, aF, t, aG, b2 int32
	var aH, b3, aI, b4, b5, l, b6, aJ, b7, aK, b8, b9, u, aL, e, aM int32
	var aN, aO, aP, ca, cb, cc, cd, aQ, aR, v, aS, ce, aT, cf, aU, cg int32
	var ch, n, ci, aV, cj, aW, ck, cl, w, f, aX, aY, aZ, a0, cm, cn int32
	var co, cp, a1, a2, a3, x, a4, cq, a5, cr, a6, cs, ct, o, cu, a7 int32
	var cv, a8, cw, cx, y, a9, p, ba, bb, bc, bd, F, N, z, q, A int32
	var be, bf, O, bg, bh, bi, bj, ad, ae, P, Q, bk, bl, bm, bn, g int32
	var bo, cy, r, s, h, i, bp, bq, B, R, br, bs, G, S, cz, cA int32
	var cB, T, bt, bu, U, bv, bw, bx, H int32
	var cC int64
	_, _ = bE, cB
	by = m.G0
	b = by - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	af = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	cC = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cC
	if l3 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto f
	}
	if I == 0 {
		goto m
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto n
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 82867
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 26280
	bC = m.G26
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, J+98397, b)
	a = m.M
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if U == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	bx = m.G1
	Fn9379(m, bx+82682, 319, bx+2242)
	a = m.M
	H = 0
h:
	m.G0 = b + 80
	return H
f:
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if T == 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bt {
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bu
	if bu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 82867
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 26280
	cz = m.G26
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, S+98397, b+32)
	a = m.M
	goto f
P:
	G = C + 2
	goto e
Q:
	G = C + 3
	goto e
i:
	aq = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[364])))
	ac = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[365])))
	bN = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, bM, ac, bN)
	a = m.M
	if E == 0 {
		goto R
	}
	ar = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ar {
		k = E
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ar + 1
	k = E
o:
	au = m.Env.PyObject_IsInstance(m, j, k)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if au == -1 {
		goto S
	}
	if 1073741823 < K {
		goto p
	}
	av = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if au != 0 {
		goto T
	}
	bR = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[366])))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		r = c
		s = L
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aw + 1
	r = c
	s = L
c:
	if r == 0 {
		B = s
		goto k
	}
	h = r
	i = s
b:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		B = i
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		B = i
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	B = i
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		H = B
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < br {
		H = B
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bs
	if bs != 0 {
		H = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	H = B
	goto h
q:
	al = (2 - l2) & 3
	if al == 0 {
		ab = l2
		goto U
	}
	Z = l2
	aa = b + 56 + l2<<2
	am = al
V:
	bH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bH == 0 {
		G = Z
		goto e
	}
	an = Z + 1
	ao = am + -1
	if ao != 0 {
		Z = an
		aa = aa + 4
		am = ao
		goto V
	}
	ab = an
U:
	if uint32(l2+1) < 3 {
		goto i
	}
	C = ab
	D = b + 56 + ab<<2
W:
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if bI == 0 {
		G = C
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if bJ != 0 {
		goto X
	}
	G = C + 1
	goto e
M:
	bF = m.G1
	bG = Fn9470(m, l3, ag, b+64, b+56, l2, I, bF+82867)
	a = m.M
	if bG < 0 {
		goto f
	}
	goto q
m:
	if l2 != 2 {
		goto O
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	goto i
n:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	bA = m.G1
	bB = Fn9470(m, l3, ag, b+64, b+56, l2, I, bA+82867)
	a = m.M
	if bB < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto q
N:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ah + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto n
X:
	bK = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if bK == 0 {
		goto P
	}
	bL = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if bL == 0 {
		goto Q
	}
	ap = C + 4
	if ap != 2 {
		C = ap
		D = D + 16
		goto W
	}
	goto i
a:
	bo = m.G1
	Fn9379(m, bo+82682, g, bo+2242)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = cy
	s = 0
	goto c
R:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto r
	}
	bO = m.G8
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, as, bP)
	a = m.M
	if bQ != 0 {
		goto ac
	}
	g = 320
	goto a
r:
	at = Fn9372(m, ac)
	a = m.M
	if at != 0 {
		k = at
		goto o
	}
	g = 320
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
s:
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	g = bn
	goto a
t:
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bk {
		g = Q
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bl
	if bl != 0 {
		g = Q
		goto a
	}
	bm = P
	bn = Q
	goto s
u:
	if ad == 0 {
		g = ae
		goto a
	}
	P = ad
	Q = ae
	goto t
v:
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	ad = bg
	ae = bh
	goto u
d:
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto x
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if z == 0 {
		g = A
		goto a
	}
	O = z
	bg = 0
	bh = A
	goto v
y:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if aF == 0 {
		goto ad
	}
	if 1073741823 < t {
		goto z
	}
	aG = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	b2 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[367])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aI == 0 {
		goto ae
	}
	b4 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	l = b4
af:
	if l != 0 {
		goto ag
	}
	g = 323
	goto a
S:
	if K <= 1073741823 {
		goto ah
	}
	g = 320
	goto a
T:
	bS = m.G23
	ax = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ax {
		goto ai
	}
	bT = m.G23
	*(*int32)(unsafe.Add(a, uint32(bT))) = ax + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[368])))
	ay = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	d = m.Env.PyObject_VectorcallMethod(m, bV, b+64, int32(-2147483645), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		goto A
	}
	bW = m.G23
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = aA
	if aA != 0 {
		goto A
	}
	bX = m.G23
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
A:
	if d == 0 {
		g = 322
		goto a
	}
	bY = m.G33
	if d == bY {
		goto B
	}
	bZ = m.G34
	if d == bZ {
		goto B
	}
	b0 = m.G5
	if d != b0 {
		goto aj
	}
B:
	b1 = m.G33
	aF = base.B2i32(d == b1)
	goto y
aj:
	aB = 0
	aC = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aB <= aC {
		aF = aC
		goto y
	}
	z = aB
	q = d
	A = 322
	goto d
ah:
	aD = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	aE = 320
	if aD != 0 {
		g = aE
		goto a
	}
	bm = k
	bn = aE
	goto s
ag:
	b6 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[367])))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aK == 0 {
		goto ak
	}
	b8 = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, j, aJ)
	a = m.M
	u = b8
al:
	aL = 323
	if u != 0 {
		goto am
	}
	z = 0
	q = l
	A = aL
	goto d
ad:
	if 1073741823 < t {
		r = c
		s = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	if t == 1073741823 {
		r = c
		s = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		r = c
		s = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = c
	s = d
	goto c
ae:
	b5 = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	l = b5
	goto af
ak:
	b9 = m.Env.PyObject_GetAttr(m, j, aJ)
	a = m.M
	u = b9
	goto al
am:
	e = Fn9499(m, l, u)
	a = m.M
	if e == 0 {
		z = u
		q = l
		A = aL
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	ca = m.G33
	if e == ca {
		goto E
	}
	cb = m.G34
	if e == cb {
		goto E
	}
	cc = m.G5
	if e != cc {
		goto an
	}
E:
	cd = m.G33
	aR = base.B2i32(e == cd)
ao:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR == 0 {
		goto ap
	}
	if 1073741823 < v {
		goto F
	}
	aS = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	ce = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[369])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aU == 0 {
		goto aq
	}
	cg = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	n = cg
ar:
	if n != 0 {
		goto as
	}
	g = 324
	goto a
an:
	aQ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aQ {
		aR = aQ
		goto ao
	}
	ad = e
	ae = 323
	goto u
l:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	h = c
	i = N
	goto b
as:
	ci = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[369])))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aW == 0 {
		goto at
	}
	ck = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, j, aV)
	a = m.M
	w = ck
au:
	if w != 0 {
		goto av
	}
	P = n
	Q = 324
	goto t
ap:
	if 1073741823 < v {
		h = c
		i = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	if v == 1073741823 {
		h = c
		i = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v == 0 {
		N = e
		goto l
	}
	h = c
	i = e
	goto b
aq:
	ch = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	n = ch
	goto ar
at:
	cl = m.Env.PyObject_GetAttr(m, j, aV)
	a = m.M
	w = cl
	goto au
av:
	f = Fn9499(m, n, w)
	a = m.M
	if f == 0 {
		O = w
		bg = n
		bh = 324
		goto v
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto G
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto H
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	cm = m.G33
	if f == cm {
		goto I
	}
	cn = m.G34
	if f == cn {
		goto I
	}
	co = m.G5
	if f != co {
		goto aw
	}
I:
	cp = m.G33
	a3 = base.B2i32(f == cp)
ax:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 == 0 {
		goto ay
	}
	if 1073741823 < x {
		goto J
	}
	a4 = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	cq = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[370])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if a6 == 0 {
		goto az
	}
	cs = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	o = cs
aA:
	if o != 0 {
		goto aB
	}
	g = 325
	goto a
aw:
	a1 = 0
	a2 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if a1 <= a2 {
		a3 = a2
		goto ax
	}
	z = a1
	q = f
	A = 324
	goto d
aB:
	cu = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[370])))
	cv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if a8 == 0 {
		goto aC
	}
	cw = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, j, a7)
	a = m.M
	y = cw
aD:
	a9 = 325
	if y != 0 {
		goto aE
	}
	z = 0
	q = o
	A = a9
	goto d
ay:
	if 1073741823 < x {
		h = c
		i = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
	if x == 1073741823 {
		h = c
		i = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x == 0 {
		N = f
		goto l
	}
	h = c
	i = f
	goto b
az:
	ct = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	o = ct
	goto aA
aC:
	cx = m.Env.PyObject_GetAttr(m, j, a7)
	a = m.M
	y = cx
	goto aD
aE:
	p = Fn9499(m, o, y)
	a = m.M
	if p == 0 {
		z = y
		q = o
		A = a9
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto K
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		goto L
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bd
	if bd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		h = c
		i = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	if F == 1073741823 {
		h = c
		i = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	if F != 0 {
		h = c
		i = p
		goto b
	}
	N = p
	goto l
}
func Fn9524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b7, b, ap, E, aq, X, ar, Y, as, Z, at, b8, b9, aa, au int32
	var ab, av, ac, aw, F, ca, cb, cc, cd, ce, ax, ay, ad, ae, cf, af int32
	var ag, p, q, cg, ch, ci, cj, az, aA, ah, aB, d, ck, ai, cl, r int32
	var aC, aD, cm, cn, co, aE, i, aF, aG, aH, cp, aI, cq, cr, cs, aJ int32
	var aK, G, aL, ct, aM, cu, aN, aO, aP, s, aQ, cv, cw, aR, c, aS int32
	var aT, aU, cx, cy, aV, aW, H, aX, cz, aY, aj, aZ, a0, t, cA, cB int32
	var cC, cD, a1, a2, a3, cE, cF, cG, I, a4, ak, a5, al, a6, a7, u int32
	var v, a8, a9, e, ba, bb, cH, am, f, w, cI, cJ, bc, bd, be, bf int32
	var bg, g, h, bh, cK, cL, J, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var K, L, br, bs, bt, bu, bv, bw, bx, cM, by, bz, cN, cO, cP, an int32
	var x, y, bA, bB, bC, bD, N, bE, bF, bG, bH, j, k, bI, bJ, bK int32
	var bL, bM, O, P, bN, bO, l, n, o, bP, z, A, B, bQ, bR, bS int32
	var bT, Q, bU, bV, R, bW, bX, S, bY, bZ, C, T, cQ, cR, cS, U int32
	var b0, b1, V, b2, b3, W, b4, b5, b6, D int32
	var cT, cU int64
	_, _, _, _, _ = cc, cD, cG, cP, cS
	ao = 0
	b7 = m.G0
	b = b7 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	ap = m.G1
	cT = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cU
	if l3 == ao {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto c
	}
	if E == 0 {
		goto r
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto N
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 83240
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 26280
	ca = m.G26
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, F+98397, b+48)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if V == 0 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b2 {
		goto j
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b3
	if b3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if W == 0 {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b4 {
		goto k
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b5
	if b5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	b6 = m.G1
	Fn9379(m, b6+83182, 523, b6+2242)
	a = m.M
	D = 0
e:
	m.G0 = b + 144
	return D
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if U == 0 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b0 {
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b1
	if b1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T + 83240
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T + 26280
	cQ = m.G26
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, T+98397, b+80)
	a = m.M
	goto c
Q:
	C = q + 2
	goto b
R:
	C = q + 3
	goto b
S:
	C = l2 + ae
	goto b
f:
	aA = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ck = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[364])))
	ai = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[365])))
	cl = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ai, cl)
	a = m.M
	if r == 0 {
		goto T
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		i = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aC + 1
	i = r
u:
	aF = m.Env.PyObject_IsInstance(m, ah, i)
	a = m.M
	if aF != -1 {
		goto U
	}
	j = i
	k = 525
g:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		O = k
		P = bI
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		l = k
		n = bI
		o = 0
		goto a
	}
	bL = j
	bM = k
V:
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	O = bM
	P = 0
l:
	l = O
	n = P
	o = 0
a:
	bP = m.G1
	Fn9379(m, bP+83182, l, bP+2242)
	a = m.M
	z = 0
	A = n
	B = o
W:
	if B == 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bR
	if bR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	if A == 0 {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bS {
		goto n
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	if bT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bU {
		goto o
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bV
	if bV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if R == 0 {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bW {
		goto p
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bX
	if bX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if S == 0 {
		D = z
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bY {
		D = z
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bZ
	if bZ != 0 {
		D = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	D = z
	goto e
v:
	ax = 3
	ay = l2 & ax
	if ay == ax {
		ag = l2
		goto X
	}
	ad = b + 112 + l2<<2
	ae = 0
Y:
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cf == 0 {
		goto S
	}
	af = ae + 1
	if ay^af != 3 {
		ad = ad + 4
		ae = af
		goto Y
	}
	ag = l2 + af
X:
	if uint32(l2) < 3 {
		goto f
	}
	p = b + 112 + ag<<2
	q = ag
Z:
	cg = *(*int32)(unsafe.Add(a, uint32(p)))
	if cg == 0 {
		C = q
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if ch != 0 {
		goto aa
	}
	C = q + 1
	goto b
N:
	cd = m.G1
	ce = Fn9470(m, l3, aq, b+128, b+112, l2, E, cd+83240)
	a = m.M
	if ce < 0 {
		goto c
	}
	goto v
r:
	if l2 != 3 {
		goto P
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	goto f
s:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	b8 = m.G1
	b9 = Fn9470(m, l3, aq, b+128, b+112, l2, E, b8+83240)
	a = m.M
	if b9 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto v
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	goto s
O:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	goto t
aa:
	ci = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if ci == 0 {
		goto Q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cj == 0 {
		goto R
	}
	az = q + 4
	if az != 3 {
		p = p + 16
		q = az
		goto Z
	}
	goto f
w:
	bO = 0
	l = 525
	n = bO
	o = bO
	goto a
T:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto ah
	}
	cm = m.G8
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aD, cn)
	a = m.M
	if co == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aE = Fn9372(m, ai)
	a = m.M
	if aE == 0 {
		goto w
	}
	i = aE
	goto u
x:
	l = 529
	n = bN
	o = 0
	goto a
U:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if aF == 0 {
		goto ai
	}
	cp = m.G23
	aI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aI {
		goto aj
	}
	cq = m.G23
	*(*int32)(unsafe.Add(a, uint32(cq))) = aI + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[373])))
	aJ = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = 0
	G = m.Env.PyObject_VectorcallMethod(m, cs, b+128, int32(-2147483644), aK)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aL {
		goto z
	}
	ct = m.G23
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = aM
	if aM != 0 {
		goto z
	}
	cu = m.G23
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
z:
	if G != 0 {
		goto ak
	}
	l = 527
	n = aK
	o = 0
	goto a
A:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto B
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if y == 0 {
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	N = 0
	bE = 529
	if x == N {
		O = bE
		P = N
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bF {
		O = bE
		P = N
		goto l
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bG
	bH = 529
	if bG != 0 {
		l = bH
		n = N
		o = 0
		goto a
	}
	bL = x
	bM = bH
	goto V
C:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto D
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	cM = Fn9490(m)
	a = m.M
	if cM != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	by = m.G1
	if f != 0 {
		goto am
	}
	bz = 26280
an:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + bz
	cN = m.G39
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, by+49410, b+32)
	a = m.M
al:
	an = 0
	if f == an {
		bN = an
		goto x
	}
	x = 0
	y = an
	goto A
h:
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		bu = br
		goto ao
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	bu = bt
ao:
	z = bu
	A = L
	B = K
	goto W
E:
	K = bq
	L = bp
	goto h
F:
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	bp = bn
	bq = bo
	goto E
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	aR = 0
	c = m.Env.PyObject_VectorcallMethod(m, cw, b+128, int32(-2147483646), aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto G
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if c == 0 {
		bN = aR
		goto x
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = m.G16
	if aU == cx {
		goto aq
	}
	cy = m.G22
	if aU != cy {
		goto ar
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aV != 2 {
		t = aV
		goto H
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aX {
		aY = aW
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aX + 1
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = cz
as:
	aj = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aZ <= 1073741823 {
		al = aj
		a6 = H
		a7 = aZ
		goto I
	}
	u = aj
	v = H
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		g = u
		h = v
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 == 0 {
		be = c
		bf = u
		bg = v
		goto K
	}
	g = u
	h = v
i:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bh + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	J = m.Env.PyObject_VectorcallMethod(m, cL, b+128, int32(-2147483644), int32(0))
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto L
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if J != 0 {
		goto au
	}
	l = 530
	n = g
	o = h
	goto a
ak:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		K = aN
		L = aN
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	s = 0
	if aP == s {
		bm = G
		bn = s
		bo = s
		goto F
	}
	K = s
	L = s
	goto h
K:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	g = bf
	h = bg
	goto i
ar:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto av
	}
	j = c
	k = 529
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(al))) = a7 + 1
	u = al
	v = a6
	goto J
aw:
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a4 + 1
ax:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741824 <= a5 {
		u = ak
		v = I
		goto J
	}
	al = ak
	a6 = I
	a7 = a5
	goto I
H:
	if t < 3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cA = m.G1
	cB = m.G39
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, cA+98481, b)
	a = m.M
	j = c
	k = 529
	goto g
aq:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a0 == 2 {
		goto aw
	}
	t = a0
	goto H
ay:
	a1 = 529
	if t < 0 {
		j = c
		k = a1
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	a2 = m.G1
	if t == 1 {
		goto az
	}
	a3 = 26280
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2 + a3
	cE = m.G39
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, a2+49410, b+16)
	a = m.M
	j = c
	k = a1
	goto g
az:
	a3 = 99017
	goto aA
av:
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
	cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(cH)+112))
	f = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if f == 0 {
		bv = 0
		goto C
	}
	w = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if w == 0 {
		bv = 1
		goto C
	}
	cI = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cJ = Fn9485(m, cI, 2)
	a = m.M
	if !(0 <= cJ) {
		x = e
		y = w
		goto A
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		g = w
		h = f
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		g = w
		h = f
		goto i
	}
	be = e
	bf = w
	bg = f
	goto K
au:
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bk {
		bp = g
		bq = h
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bl
	if bl != 0 {
		K = h
		L = g
		goto h
	}
	bm = J
	bn = g
	bo = h
	goto F
am:
	bz = 99017
	goto an
}
func Fn10099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cM, c, cN, aQ, cO, cP, cQ, cR, aR, aS, aT, aU, aV, aW, cS, an int32
	var aX, cT, cU, aY, cV, ao, z, aZ, a0, f, a1, cW, cX, A, d, a2 int32
	var a3, ap, a4, cY, cZ, a5, a6, N, a7, c0, aq, O, a8, c1, a9, ar int32
	var ba, bb, B, c2, c3, c4, c5, as, bc, bd, be, c6, c7, c8, P, bf int32
	var Q, bg, at, bh, au, bi, bj, bk, C, D, E, bl, bm, g, bn, bo int32
	var c9, da, R, l, bp, db, q, dc, F, dd, de, bq, br, bs, bt, bu int32
	var bv, b, e, i, df, dg, dh, di, bw, bx, dj, dk, dl, dm, by, bz int32
	var av, dn, bA, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, S, k int32
	var bB, dz, dA, dB, bC, bD, T, bE, bF, bG, bH, j, dC, bI, dD, dE int32
	var dF, aw, r, bJ, bK, bL, dG, bM, bN, U, ax, dH, dI, dJ, bO, bP int32
	var dK, dL, h, bQ, bR, dM, dN, dO, bS, bT, bU, bV, dP, ay, V, bW int32
	var n, dQ, dR, dS, s, dT, dU, W, bX, bY, bZ, b0, b1, b2, dV, az int32
	var b3, dW, dX, G, aA, aB, aC, X, aD, b4, b5, dY, dZ, d0, d1, d2 int32
	var H, b6, b7, b8, b9, ca, aE, aF, aG, cb, o, cc, cd, ce, Y, cf int32
	var cg, ch, ci, cj, aH, aI, aJ, aK, aL, aM, aN, Z, aa, ab, ac, ad int32
	var ae, af, ck, cl, ag, p, ah, ai, aj, ak, cm, cn, aO, aP, co, cp int32
	var al, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, t, u, v, w, x int32
	var y, cA, I, am, cB, J, K, L, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL int32
	_, _, _, _ = c5, c8, dF, d2
	cM = m.G0
	c = cM - 80
	m.G0 = c
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aQ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aQ + 1
W:
	cO = m.G33
	if l1 == cO {
		goto n
	}
	cP = m.G34
	if l1 == cP {
		goto n
	}
	cQ = m.G5
	if l1 != cQ {
		goto X
	}
n:
	cR = m.G33
	aU = base.B2i32(l1 == cR)
Y:
	if aU == 0 {
		goto Z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aV <= 1073741823 {
		goto aa
	}
	f = l1
o:
	a1 = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	A = 0
	d = m.Env.PyObject_VectorcallMethod(m, cX, c+68, int32(-2147483646), A)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if d != 0 {
		goto ab
	}
	ap = 0
	t = ap
	u = f
	v = 710
	w = ap
	x = ap
	y = A
a:
	cA = m.G1
	Fn9809(m, cA+39151, v, cA+3661)
	a = m.M
	I = t
	am = u
	cB = 0
	J = w
	K = x
	L = y
ac:
	if J == 0 {
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cC {
		goto f
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cD
	if cD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	if K == 0 {
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cE {
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cF
	if cF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	if I == 0 {
		goto h
	}
	cG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cG {
		goto h
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cH
	if cH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	if L == 0 {
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cI {
		goto i
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cJ
	if cJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	cK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cK {
		goto q
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cL
	if cL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
q:
	m.G0 = c + 80
	return cB
r:
	t = cv
	u = cw
	v = cx
	w = cy
	x = cz
	y = 0
	goto a
X:
	aR = 0
	aS = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if aR <= aS {
		aU = aS
		goto Y
	}
	aT = 0
	cv = aT
	cw = l1
	cx = 709
	cy = aR
	cz = aT
	goto r
s:
	if 1073741823 < ao {
		goto t
	}
	aZ = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aZ
	if aZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		f = z
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a0 + 1
	f = z
	goto o
Z:
	cS = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[376])))
	aX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aX {
		aY = an
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aX + 1
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[376])))
	aY = cU
ad:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = cV
	z = aY
	goto s
aa:
	aW = aV + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aW
	ao = aW
	z = l1
	goto s
ab:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cY = m.G16
	if a4 == cY {
		goto ae
	}
	cZ = m.G22
	if a4 != cZ {
		goto af
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a5 != 3 {
		B = a5
		goto u
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a7 {
		aq = a6
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a7 + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = c0
ag:
	O = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a8 {
		a9 = aq
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a8 + 1
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = c1
ah:
	ar = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(ar)))
	if ba <= 1073741823 {
		au = ar
		bi = N
		bj = O
		bk = ba
		goto v
	}
	C = ar
	D = N
	E = O
w:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		b = C
		e = D
		i = E
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm == 0 {
		bs = C
		bt = d
		bu = D
		bv = E
		goto x
	}
	b = C
	e = D
	i = E
c:
	df = m.G33
	if e == df {
		goto y
	}
	dg = m.G34
	if e == dg {
		goto y
	}
	dh = m.G5
	if e != dh {
		goto ai
	}
y:
	di = m.G33
	bx = base.B2i32(e == di)
aj:
	if bx != 0 {
		goto ak
	}
	j = b
d:
	dC = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	if dC != 0 {
		goto al
	}
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI + 43209
	dD = m.G9
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, bI+59457, c)
	a = m.M
am:
	aA = 713
	aB = A
z:
	t = j
	u = f
	v = aA
	w = e
	x = i
	y = aB
	goto a
A:
	ct = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ct {
		goto B
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cu
	if cu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	t = cp
	u = f
	v = cq
	w = cr
	x = cs
	y = A
	goto a
j:
	co = 0
	cp = co
	al = d
	cq = aO
	cr = aP
	cs = co
	goto A
e:
	if p == 0 {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cm {
		goto k
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cn
	if cn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	t = ag
	u = f
	v = ah
	w = ai
	x = ak
	y = aj
	goto a
C:
	ck = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ck {
		ag = Z
		p = aa
		ah = ab
		ai = ac
		aj = ad
		ak = af
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cl
	if cl != 0 {
		ag = Z
		p = aa
		ah = ab
		ai = ac
		aj = ad
		ak = af
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ag = Z
	p = aa
	ah = ab
	ai = ac
	aj = ad
	ak = af
	goto e
D:
	aN = 0
	if aL == aN {
		ag = aH
		p = aI
		ah = aJ
		ai = aK
		aj = aN
		ak = aM
		goto e
	}
	Z = aH
	aa = aI
	ab = aJ
	ac = aK
	ad = aN
	ae = aL
	af = aM
	goto C
E:
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ci {
		goto F
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cj
	if cj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
F:
	aH = ch
	aI = cc
	aJ = cd
	aK = ce
	aL = cg
	aM = cf
	goto D
G:
	cb = 710
	o = 0
	if aF == o {
		aH = o
		aI = aE
		aJ = cb
		aK = o
		aL = aG
		aM = o
		goto D
	}
	cc = aE
	cd = cb
	ce = o
	Y = aF
	cf = o
	cg = aG
	ch = o
	goto E
H:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto I
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	aE = b8
	aF = b7
	aG = b6
	goto G
l:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto J
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	dY = Fn10005(m)
	a = m.M
	if dY != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aC
	dZ = m.G1
	d0 = m.G39
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, dZ+49410, c+48)
	a = m.M
an:
	H = 0
	if l == H {
		aE = H
		aF = X
		aG = H
		goto G
	}
	b6 = H
	b7 = X
	b8 = H
	goto H
x:
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	b = bs
	e = bu
	i = bv
	goto c
ao:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto K
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = *(*int32)(unsafe.Add(a, uint32(da)+112))
	l = m.T0[R].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if l != 0 {
		goto ap
	}
	bp = 0
	aC = c9 + 26280
	X = bp
	aD = bp
	goto l
L:
	aO = 710
	aP = 0
	goto j
af:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto ao
	}
	goto L
v:
	*(*int32)(unsafe.Add(a, uint32(au))) = bk + 1
	C = au
	D = bi
	E = bj
	goto w
aq:
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bf {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bf + 1
ar:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bg {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bg + 1
as:
	at = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741824 <= bh {
		C = at
		D = P
		E = Q
		goto w
	}
	au = at
	bi = P
	bj = Q
	bk = bh
	goto v
u:
	if B < 4 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 3
	c2 = m.G1
	c3 = m.G39
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, c2+98481, c+16)
	a = m.M
	goto L
ae:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bb == 3 {
		goto aq
	}
	B = bb
	goto u
at:
	as = 0
	bc = 710
	if B < as {
		aO = bc
		aP = as
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	bd = m.G1
	if B == 1 {
		goto au
	}
	be = 26280
av:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bd + be
	c6 = m.G39
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, bd+49410, c+32)
	a = m.M
	aO = bc
	aP = as
	goto j
au:
	be = 99017
	goto av
ap:
	db = m.G1
	q = m.T0[R].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if q == 0 {
		aC = db + 99017
		X = 0
		aD = 1
		goto l
	}
	dc = m.G1
	F = m.T0[R].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if F == 0 {
		aC = dc + 26280
		X = q
		aD = 2
		goto l
	}
	dd = m.T0[R].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	de = Fn10004(m, dd, 3)
	a = m.M
	if de < 0 {
		b6 = F
		b7 = q
		b8 = g
		goto H
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		b = F
		e = l
		i = q
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		b = F
		e = l
		i = q
		goto c
	}
	bs = F
	bt = g
	bu = l
	bv = q
	goto x
M:
	cv = b
	cw = f
	cx = 711
	cy = e
	cz = i
	goto r
ai:
	bw = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bw < 0 {
		goto M
	}
	bx = bw
	goto aj
ak:
	dj = m.G33
	if b == dj {
		goto N
	}
	dk = m.G34
	if b == dk {
		goto N
	}
	dl = m.G5
	if b != dl {
		goto aw
	}
N:
	dm = m.G33
	bz = base.B2i32(b == dm)
ax:
	if bz != 0 {
		goto ay
	}
	j = b
	goto d
aw:
	by = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if by < 0 {
		goto M
	}
	bz = by
	goto ax
ay:
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dn = m.G15
	if av != dn {
		goto az
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bA {
		k = b
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bA + 1
	k = b
O:
	bB = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dA
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = k
	dB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bC = 2
	bD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	T = Fn10041(m, c+68, 3, dB+bC, bD<<25>>31+int32(uint32(bD)>>(uint(bC)%32))&7)
	a = m.M
	if T != 0 {
		goto aA
	}
	cp = b
	al = k
	cq = 712
	cr = e
	cs = i
	goto A
az:
	do = m.G11
	if av != do {
		goto aB
	}
	dp = m.G11
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+44))
	dr = m.T0[dq].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	S = dr
P:
	if S != 0 {
		k = S
		goto O
	}
	t = b
	u = f
	v = 712
	w = e
	x = i
	y = A
	goto a
aB:
	ds = m.G12
	if av == ds {
		dt = m.G12
		du = *(*int32)(unsafe.Add(a, uint32(dt)+44))
		dv = m.T0[du].(func(*base.Module, int32) int32)(m, b)
		a = m.M
		S = dv
		goto P
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[381])))
	dy = m.Env.PyObject_Format(m, b, dx)
	a = m.M
	S = dy
	goto P
aA:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bG {
		j = T
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bH
	if bH != 0 {
		j = T
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	j = T
	goto d
aC:
	r = m.Env.PyList_New(m, int32(2))
	a = m.M
	if r != 0 {
		goto aD
	}
	bJ = 0
	cc = bJ
	cd = 713
	ce = e
	Y = aw
	cf = i
	cg = bJ
	ch = j
	goto E
al:
	aw = Fn10100(m, e)
	a = m.M
	if aw != 0 {
		goto aC
	}
	goto am
aD:
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bK {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bK + 1
aE:
	bL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(bL))) = j
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = r
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dG
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	bM = c + 60
	bN = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[382])))
	ax = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[383])))
	if ax != dH {
		goto aF
	}
	bO = 24
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(U+bO)))
	if bP == 0 {
		goto R
	}
	dK = m.T0[bP].(func(*base.Module, int32, int32, int32, int32) int32)(m, U, bM, -2147483646, 0)
	a = m.M
	h = dK
aH:
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bQ {
		goto S
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bR
	if bR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	if h != 0 {
		goto aI
	}
	aA = 713
	aB = 0
	goto z
R:
	dL = m.Env.PyObject_VectorcallDict(m, U, bM, int32(-2147483646), int32(0))
	a = m.M
	h = dL
	goto aH
aF:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+85)))
	if dI&8 == 0 {
		goto R
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	bO = dJ
	goto aG
aI:
	dM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dN = m.G22
	if dM != dN {
		goto T
	}
	dO = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, h)
	a = m.M
	if dO == 0 {
		goto T
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if bS <= 1073741823 {
		goto aJ
	}
	n = h
m:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dQ == 0 {
		goto aK
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[384])))
	s = m.Env.PyUnicode_Join(m, dS, n)
	a = m.M
	if s != 0 {
		goto aL
	}
	aA = 714
	aB = n
	goto z
b:
	I = j
	am = f
	cB = G
	J = e
	K = i
	L = n
	goto ac
aK:
	dV = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[376])))
	b3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b3 {
		G = az
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b3 + 1
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[376])))
	G = dX
	goto b
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		G = W
		goto b
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		G = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	G = W
	goto b
U:
	Z = j
	aa = bX
	ab = bY
	ac = e
	ad = bZ
	ae = b0
	af = i
	goto C
V:
	if 1073741823 < ay {
		n = V
		goto m
	}
	bW = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		n = V
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = V
	goto m
T:
	bU = m.Env.PySequence_List(m, h)
	a = m.M
	if bU != 0 {
		goto aN
	}
	bV = 0
	bX = bV
	bY = 713
	bZ = bV
	b0 = h
	goto U
aJ:
	bT = bS + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	ay = bT
	V = h
	goto V
aN:
	dP = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = dP
	V = bU
	goto V
aL:
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[385])))
	W = m.Env.PyUnicode_Concat(m, dU, s)
	a = m.M
	if W != 0 {
		goto aM
	}
	bX = 0
	bY = 714
	bZ = n
	b0 = s
	goto U
}
func Fn10811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, bR, b, ak, R, S, al, T, am, U, an, bS, bT, ao, bU, z int32
	var ap, V, aq, bV, A, ar, W, bW, B, bX, bY, bZ, C, as, at, D int32
	var au, av, E, aw, X, Y, Z, ax, b0, F, ay, aa, b1, G, az, H int32
	var I, aA, b2, b3, ab, b4, q, aB, l, b5, aC, aD, aE, b6, b7, b8 int32
	var J, aF, aG, K, aH, aI, aJ, aK, b9, ca, cb, aL, e, cc, aM, cd int32
	var aN, ce, cf, c, aO, aP, aQ, cg, ac, ch, r, aR, aS, ci, cj, ck int32
	var aT, f, cl, aU, cm, aV, cn, co, g, aW, aX, cp, cq, ad, ae, aY int32
	var aZ, a0, a1, a2, s, n, a3, i, a4, a5, a6, a7, a8, cr, af, cs int32
	var t, a9, ba, ct, cu, cv, bb, h, cw, bc, cx, bd, cy, cz, o, be int32
	var bf, cA, cB, ag, ah, bg, bh, bi, bj, u, bk, p, bl, d, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, cC, cD, L, bv, bw, bx, by, bz, bA int32
	var bB, ai, N, aj, bC, bD, v, w, bE, bF, bG, bH, j, bI, bJ, bK int32
	var k, O, bL, bM, P, bN, bO, Q, bP, bQ, x int32
	var cE, cF int64
	_, _, _ = bZ, b5, b8
	y = 0
	bR = m.G0
	b = bR - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ak = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[386])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cF
	if l3 == y {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto f
	}
	if R == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 11329
	b5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Q
	}
	aC = l + 7019
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 1 {
		goto S
	}
	aD = 3
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	if l2 < 1 {
		goto U
	}
	aE = l + 26280
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	b6 = m.G26
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, l+98397, b)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	aJ = m.G1
	Fn10742(m, aJ+11293, 97, aJ+1015)
	a = m.M
	x = 0
d:
	m.G0 = b + 96
	return x
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bN {
		goto j
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bO
	if bO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q == 0 {
		x = k
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		x = k
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		x = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	x = k
	goto d
b:
	if j == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bK = m.G1
	Fn10742(m, bK+11293, 98, bK+1015)
	a = m.M
	k = 0
	goto a
v:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto w
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if v == 0 {
		j = w
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bG {
		j = w
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bH
	if bH != 0 {
		j = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = w
	goto b
x:
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto y
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	if c == 0 {
		j = aj
		goto b
	}
	v = 0
	w = aj
	goto v
l:
	N = ai
	aj = 0
	goto x
z:
	v = bB
	w = 0
	goto v
m:
	bB = 0
	goto z
n:
	bA = m.G1
	Fn10742(m, bA+11293, 98, bA+1015)
	a = m.M
	k = 0
	goto a
o:
	cc = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[392])))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aN == 0 {
		goto W
	}
	ce = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	c = ce
X:
	if c == 0 {
		ai = e
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aQ = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[390])))
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[391])))
	ch = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ac, ch)
	a = m.M
	if r == 0 {
		goto Y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		f = r
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aR + 1
	f = r
B:
	cl = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[393])))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aV == 0 {
		goto Z
	}
	cn = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, f, aU)
	a = m.M
	g = cn
aa:
	if g == 0 {
		bB = f
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cq = m.G32
	if cp == cq {
		goto ab
	}
	a2 = b + 68
	s = g
	n = 0
	a3 = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	i = Fn10739(m, s, a2, a3)
	a = m.M
	if n == 0 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	if i == 0 {
		goto m
	}
	a8 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[390])))
	af = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[391])))
	cs = *(*int32)(unsafe.Add(a, uint32(af)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cr, af, cs)
	a = m.M
	if t == 0 {
		goto ad
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		h = t
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a9 + 1
	h = t
E:
	cw = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[394])))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if bd == 0 {
		goto ae
	}
	cy = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, h, bc)
	a = m.M
	o = cy
af:
	if o == 0 {
		N = i
		aj = h
		goto x
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = m.G32
	if cA == cB {
		goto ag
	}
	u = c
	bk = b + 68
	p = 0
	bl = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	d = Fn10739(m, u, bk, bl)
	a = m.M
	if p == 0 {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		goto q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	bs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	if d == 0 {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bu + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	L = m.Env.PyObject_VectorcallMethod(m, cD, b+64, int32(-2147483645), int32(0))
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	if L != 0 {
		goto aj
	}
	bx = m.G1
	Fn10742(m, bx+11293, 99, bx+1015)
	a = m.M
aj:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		k = L
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		k = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = L
	goto a
ak:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto al
	}
	b9 = m.G8
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aK, ca)
	a = m.M
	if cb == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aL = Fn10748(m, ab)
	a = m.M
	if aL == 0 {
		goto n
	}
	e = aL
	goto o
e:
	aA = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b3 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[390])))
	ab = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[391])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, b3, ab, b4)
	a = m.M
	if q == 0 {
		goto ak
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		e = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aB + 1
	e = q
	goto o
r:
	switch l2 + -1 {
	case 0:
		X = y
		Y = 0
		goto K
	case 1:
		av = y
		goto L
	case 2:
		goto am
	default:
		goto P
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
s:
	bS = m.G1
	bT = Fn10782(m, l3, l1+l2<<2, b+64, b+80, l2, R, bS+11329)
	a = m.M
	if bT < 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao != 0 {
		V = ao
		goto an
	}
	bU = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[388])))
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ap {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ap + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	V = z
an:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq != 0 {
		W = aq
		goto ap
	}
	bV = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[389])))
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ar {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ar + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	W = A
ap:
	if l2 != 0 {
		H = W
		I = V
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bW != 0 {
		H = W
		I = V
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 11329
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 99017
	bX = m.G26
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, B+98397, b+32)
	a = m.M
	goto f
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	goto s
u:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto t
O:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto u
K:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	if Y != 0 {
		aa = Y
		goto av
	}
	b0 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[388])))
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ay {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ay + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	aa = F
av:
	if X != 0 {
		H = X
		I = aa
		goto e
	}
	b1 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[389])))
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < az {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = az + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	H = G
	I = aa
	goto e
L:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aw + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	X = av
	Y = E
	goto K
am:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	av = D
	goto L
Q:
	aC = l + 7679
	goto R
S:
	aD = 1
	goto T
U:
	aE = l + 99017
	goto V
W:
	cf = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	c = cf
	goto X
Y:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto aA
	}
	ci = m.G8
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aS, cj)
	a = m.M
	if ck == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	aT = Fn10748(m, ac)
	a = m.M
	if aT == 0 {
		goto m
	}
	f = aT
	goto B
Z:
	co = m.Env.PyObject_GetAttr(m, f, aU)
	a = m.M
	g = co
	goto aa
ab:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aY {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aY + 1
aB:
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aZ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aZ + 1
aC:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto M
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	a2 = b + 64
	s = ad
	n = ae
	a3 = 2
	goto ac
ad:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto aD
	}
	ct = m.G8
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, ba, cu)
	a = m.M
	if cv == 0 {
		ai = i
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bb = Fn10748(m, af)
	a = m.M
	if bb == 0 {
		ai = i
		goto l
	}
	h = bb
	goto E
ae:
	cz = m.Env.PyObject_GetAttr(m, h, bc)
	a = m.M
	o = cz
	goto af
ag:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bg {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bg + 1
aE:
	bh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bh {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bh + 1
aF:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto N
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	u = ag
	bk = b + 64
	p = ah
	bl = 3
	goto ah
}
func Fn11249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, b, at, bQ, P, au, ac, av, ad, aw, bR, bS, ae, ax, af, ay int32
	var Q, bT, bU, bV, bW, bX, az, ag, ah, aA, bY, aB, aC, ai, y, z int32
	var bZ, b0, b1, b2, aD, aE, k, l, b3, aj, b4, F, aF, aG, b5, b6 int32
	var b7, aH, g, b8, aI, b9, aJ, ca, cb, h, R, aK, cc, cd, ak, al int32
	var aL, aM, aN, aO, G, A, aP, aQ, e, aR, aS, aT, aU, ce, H, aV int32
	var n, cf, am, o, cg, aW, an, aX, ao, aY, ch, S, p, q, ci, aZ int32
	var cj, a0, ck, cl, i, ap, T, cm, a1, cn, a2, co, cp, r, c, a3 int32
	var a4, a5, a6, cq, cr, cs, ct, a7, a8, aq, ar, a9, ba, s, bb, cu int32
	var bc, cv, bd, cw, cx, j, U, cy, be, cz, bf, cA, cB, t, d, bg int32
	var bh, bi, bj, cC, cD, cE, cF, bk, bl, bm, u, bn, bo, as, f, bp int32
	var V, bq, br, bs, bt, bu, bv, bw, bx, by, B, C, D, E, cG, cH int32
	var cI, W, bz, bA, bB, cJ, bC, cK, cL, I, J, bD, v, w, K, L int32
	var bE, bF, x, X, bG, bH, Y, bI, bJ, N, Z, cM, cN, cO, aa, bK int32
	var bL, ab, bM, bN, bO, O int32
	var cP int64
	_, _ = bV, cO
	bP = m.G0
	b = bP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	at = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	cP = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	if l3 == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
		goto r
	}
	au = l1 + l2<<2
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
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 73563
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 26280
	bT = m.G26
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, Q+98397, b)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bM {
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bN
	if bN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	bO = m.G1
	Fn10864(m, bO+73509, 1443, bO+1359)
	a = m.M
	O = 0
h:
	m.G0 = b + 80
	return O
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa == 0 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bK {
		goto g
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bL
	if bL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 73563
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 26280
	cM = m.G26
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, Z+98397, b+32)
	a = m.M
	goto f
O:
	N = y + 2
	goto d
P:
	N = y + 3
	goto d
i:
	aE = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[398])))
	aj = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[399])))
	b4 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, b3, aj, b4)
	a = m.M
	if F == 0 {
		goto Q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aF {
		g = F
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aF + 1
	g = F
t:
	b8 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[400])))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aJ == 0 {
		goto R
	}
	ca = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, g, aI)
	a = m.M
	h = ca
S:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto T
	}
	if 1073741823 < R {
		goto u
	}
	aK = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	cc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cd = m.G32
	if cc == cd {
		goto U
	}
	G = h
	A = 0
	aP = b + 68
	aQ = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	e = Fn10857(m, G, aP, aQ)
	a = m.M
	if A == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	if e == 0 {
		goto l
	}
	ce = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[401])))
	if e != H {
		goto W
	}
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aV {
		K = H
		L = e
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aV + 1
	K = H
	L = e
w:
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bE {
		x = K
		goto m
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	if bF != 0 {
		x = K
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	x = K
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bG {
		goto n
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bH
	if bH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		O = x
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bI {
		O = x
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bJ
	if bJ != 0 {
		O = x
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	O = x
	goto h
x:
	az = (2 - l2) & 3
	if az == 0 {
		ai = l2
		goto X
	}
	ag = l2
	ah = b + 56 + l2<<2
	aA = az
Y:
	bY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bY == 0 {
		N = ag
		goto d
	}
	aB = ag + 1
	aC = aA + -1
	if aC != 0 {
		ag = aB
		ah = ah + 4
		aA = aC
		goto Y
	}
	ai = aB
X:
	if uint32(l2+1) < 3 {
		goto i
	}
	y = ai
	z = b + 56 + ai<<2
Z:
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if bZ == 0 {
		N = y
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if b0 != 0 {
		goto aa
	}
	N = y + 1
	goto d
L:
	bW = m.G1
	bX = Fn11049(m, l3, au, b+64, b+56, l2, P, bW+73563)
	a = m.M
	if bX < 0 {
		goto f
	}
	goto x
r:
	if l2 != 2 {
		goto N
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ay {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ay + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	bR = m.G1
	bS = Fn11049(m, l3, au, b+64, b+56, l2, P, bR+73563)
	a = m.M
	if bS < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto x
M:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	goto s
aa:
	b1 = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if b1 == 0 {
		goto O
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if b2 == 0 {
		goto P
	}
	aD = y + 4
	if aD != 2 {
		y = aD
		z = z + 16
		goto Z
	}
	goto i
b:
	if w == 0 {
		x = v
		goto m
	}
	K = v
	L = w
	goto w
e:
	bD = m.G1
	Fn10864(m, bD+73509, J, bD+1359)
	a = m.M
	v = 0
	w = I
	goto b
l:
	I = 0
	J = 1444
	goto e
Q:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto af
	}
	b5 = m.G8
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aG, b6)
	a = m.M
	if b7 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aH = Fn10871(m, aj)
	a = m.M
	if aH == 0 {
		goto l
	}
	g = aH
	goto t
R:
	cb = m.Env.PyObject_GetAttr(m, g, aI)
	a = m.M
	h = cb
	goto S
c:
	Fn10823(m, D)
	a = m.M
	Fn10823(m, B)
	a = m.M
	Fn10823(m, C)
	a = m.M
	cG = m.G4
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = Fn11063(m, n, cH)
	a = m.M
	if cI == 0 {
		goto ag
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+88))
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = bz
	if W == bz {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bA {
		goto o
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bB
	if bB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	cJ = m.G34
	bC = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < bC {
		goto ah
	}
	cK = m.G34
	*(*int32)(unsafe.Add(a, uint32(cK))) = bC + 1
ah:
	Fn11057(m, n, p, S, q)
	a = m.M
	cL = m.G34
	v = cL
	w = e
	goto b
y:
	B = 0
	C = bx
	D = ap
	E = by
	goto c
z:
	bx = 0
	by = bw
	goto y
A:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if ba != 0 {
		goto ai
	}
	if 1073741823 < s {
		goto B
	}
	bb = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	cu = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[402])))
	cv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if bd == 0 {
		goto aj
	}
	cw = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, l, bc)
	a = m.M
	j = cw
ak:
	U = 1449
	if j == 0 {
		bw = U
		goto z
	}
	cy = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[402])))
	cz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if bf == 0 {
		goto al
	}
	cA = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, k, be)
	a = m.M
	t = cA
am:
	if t != 0 {
		goto an
	}
	B = j
	C = 0
	D = ap
	E = U
	goto c
T:
	aq = 1444
	ar = 0
	if 1073741823 < R {
		I = ar
		J = aq
		goto e
	}
	a9 = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		I = ar
		J = aq
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	I = ar
	J = aq
	goto e
U:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aL {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aL + 1
ao:
	aM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aM {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aM + 1
ap:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	G = ak
	A = al
	aP = b + 64
	aQ = 3
	goto V
W:
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(n)+92))
	am = cf
aq:
	o = *(*int32)(unsafe.Add(a, uint32(am)))
	if o == 0 {
		goto ar
	}
	cg = m.G5
	if o != cg {
		goto as
	}
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if aW != 0 {
		am = aW
		goto aq
	}
	an = 0
	S = an
	p = an
	q = an
at:
	ci = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[402])))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if a0 == 0 {
		goto au
	}
	ck = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, l, aZ)
	a = m.M
	i = ck
av:
	ap = 0
	T = 1448
	if i == ap {
		bw = T
		goto z
	}
	cm = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[402])))
	cn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a2 == 0 {
		goto aw
	}
	co = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, k, a1)
	a = m.M
	r = co
ax:
	if r == 0 {
		bx = i
		by = T
		goto y
	}
	c = Fn11157(m, i, r)
	a = m.M
	if c != 0 {
		goto ay
	}
	B = 0
	C = i
	D = r
	E = T
	goto c
as:
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aX + 1
az:
	ao = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aY {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aY + 1
aA:
	ch = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	S = o
	p = ao
	q = ch
	goto at
au:
	cl = m.Env.PyObject_GetAttr(m, l, aZ)
	a = m.M
	i = cl
	goto av
aw:
	cp = m.Env.PyObject_GetAttr(m, k, a1)
	a = m.M
	r = cp
	goto ax
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	cq = m.G33
	if c == cq {
		goto F
	}
	cr = m.G34
	if c == cr {
		goto F
	}
	cs = m.G5
	if c != cs {
		goto aB
	}
F:
	ct = m.G33
	ba = base.B2i32(c == ct)
	goto A
aB:
	a7 = 0
	a8 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if a7 <= a8 {
		ba = a8
		goto A
	}
	B = c
	C = a7
	D = 0
	E = T
	goto c
a:
	bp = *(*int32)(unsafe.Add(a, uint32(n)+92))
	V = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = S
	if V == 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bq {
		goto p
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = br
	if br != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	if p == 0 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if q == 0 {
		v = f
		w = e
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		v = f
		w = e
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		v = f
		w = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	v = f
	w = e
	goto b
G:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	f = as
	goto a
al:
	cB = m.Env.PyObject_GetAttr(m, k, be)
	a = m.M
	t = cB
	goto am
ai:
	if 1073741823 < s {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
	if s == 1073741823 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s == 0 {
		as = c
		goto G
	}
	f = c
	goto a
aj:
	cx = m.Env.PyObject_GetAttr(m, l, bc)
	a = m.M
	j = cx
	goto ak
an:
	d = Fn11151(m, j, t)
	a = m.M
	if d == 0 {
		B = j
		C = 0
		D = t
		E = U
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	cC = m.G33
	if d == cC {
		goto J
	}
	cD = m.G34
	if d == cD {
		goto J
	}
	cE = m.G5
	if d != cE {
		goto aC
	}
J:
	cF = m.G33
	bm = base.B2i32(d == cF)
aD:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if bm == 0 {
		goto aE
	}
	if 1073741823 < u {
		goto K
	}
	bn = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bo + 1
	f = e
	goto a
aC:
	bk = 0
	bl = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if bk <= bl {
		bm = bl
		goto aD
	}
	B = bk
	C = d
	D = 0
	E = U
	goto c
aE:
	if 1073741823 < u {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
	if u == 1073741823 {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		f = d
		goto a
	}
	as = d
	goto G
ag:
	Fn11057(m, n, p, S, q)
	a = m.M
	I = e
	J = E
	goto e
}
func Fn11261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, b, ah, bT, I, ai, W, aj, X, ak, bU, bV, Y, al, Z, am int32
	var J, bW, bX, bY, bZ, b0, an, aa, ab, ao, b1, ap, aq, ac, q, r int32
	var b2, b3, b4, b5, ar, b6, as, d, c, b7, at, b8, b9, n, au, av int32
	var aw, ax, ay, az, aA, ca, cb, aB, ad, aC, cc, cd, aD, ce, aE, cf int32
	var aF, cg, ch, o, aG, aH, aI, aJ, aK, ci, cj, aL, K, aM, aN, aO int32
	var aP, aQ, ck, cl, aR, aS, aT, aU, e, aV, cm, ae, cn, w, aW, aX int32
	var co, cp, cq, aY, i, aZ, cr, cs, a0, x, a1, a2, ct, cu, af, ag int32
	var a3, a4, a5, a6, a7, y, s, a8, j, a9, ba, bb, bc, bd, be, l int32
	var bf, bg, cv, bh, cw, bi, cx, cy, p, bj, cz, bk, bl, bm, bn, t int32
	var u, cA, bo, cB, bp, cC, cD, k, bq, br, bs, bt, cE, cF, cG, cH int32
	var L, bu, bv, bw, bx, by, bz, z, A, v, B, C, bA, bB, N, O int32
	var P, Q, bC, bD, f, g, h, bE, D, E, F, bF, bG, bH, bI, R int32
	var bJ, bK, S, bL, bM, G, T, cI, cJ, cK, U, bN, bO, V, bP, bQ int32
	var bR, H int32
	var cL int64
	_, _ = bY, cK
	bS = m.G0
	b = bS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ah = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	cL = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cL
	if l3 == 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto d
	}
	if I == 0 {
		goto p
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto q
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 48981
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 26280
	bW = m.G26
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, J+98397, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bP {
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bQ
	if bQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	bR = m.G1
	Fn10864(m, bR+48931, 1628, bR+1359)
	a = m.M
	H = 0
f:
	m.G0 = b + 80
	return H
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		goto e
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bO
	if bO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 48981
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 26280
	cI = m.G26
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, T+98397, b+32)
	a = m.M
	goto d
L:
	G = q + 2
	goto b
M:
	G = q + 3
	goto b
g:
	b6 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[405])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if at == 0 {
		goto N
	}
	b8 = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	n = b8
O:
	if n != 0 {
		goto P
	}
	au = 0
	f = au
	g = au
	h = 1637
a:
	bE = m.G1
	Fn10864(m, bE+48931, h, bE+1359)
	a = m.M
	D = f
	E = g
	F = 0
Q:
	if D == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bF {
		goto j
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	if E == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bH {
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bI
	if bI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bK
	if bK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		H = F
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bL {
		H = F
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bM
	if bM != 0 {
		H = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	H = F
	goto f
r:
	an = (2 - l2) & 3
	if an == 0 {
		ac = l2
		goto R
	}
	aa = l2
	ab = b + 72 + l2<<2
	ao = an
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b1 == 0 {
		G = aa
		goto b
	}
	ap = aa + 1
	aq = ao + -1
	if aq != 0 {
		aa = ap
		ab = ab + 4
		ao = aq
		goto S
	}
	ac = ap
R:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = ac
	r = b + 72 + ac<<2
T:
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b2 == 0 {
		G = q
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b3 != 0 {
		goto U
	}
	G = q + 1
	goto b
I:
	bZ = m.G1
	b0 = Fn11049(m, l3, ai, b+56, b+72, l2, I, bZ+48981)
	a = m.M
	if b0 < 0 {
		goto d
	}
	goto r
p:
	if l2 != 2 {
		goto K
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = al + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	goto g
q:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	bU = m.G1
	bV = Fn11049(m, l3, ai, b+56, b+72, l2, I, bU+48981)
	a = m.M
	if bV < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
J:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto q
U:
	b4 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b4 == 0 {
		goto L
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b5 == 0 {
		goto M
	}
	ar = q + 4
	if ar != 2 {
		q = ar
		r = r + 16
		goto T
	}
	goto g
N:
	b9 = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	n = b9
	goto O
P:
	av = 0
	aw = m.Env.PySequence_Contains(m, n, d)
	a = m.M
	if av <= aw {
		goto Z
	}
	ax = 0
	z = ax
	A = ax
	v = n
	B = av
	C = 1637
m:
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bA {
		goto s
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bB
	if bB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if B == 0 {
		f = z
		g = A
		h = C
		goto a
	}
	N = z
	O = A
	P = B
	Q = C
aa:
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bC {
		f = N
		g = O
		h = Q
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bD
	if bD != 0 {
		f = N
		g = O
		h = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	f = N
	g = O
	h = Q
	goto a
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aA = 0
	if aw != 0 {
		t = aA
		u = aA
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+87)))
	if cb&1 == 0 {
		goto ab
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aB + 1
ac:
	ad = 0
	aC = 1640
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[406])))
	aD = Fn11142(m, cd, d)
	a = m.M
	if aD < ad {
		f = d
		g = ad
		h = aC
		goto a
	}
	if aD == 0 {
		goto u
	}
	ce = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[407])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aF == 0 {
		goto ad
	}
	cg = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	o = cg
ae:
	if o == 0 {
		f = d
		g = ad
		h = aC
		goto a
	}
	aG = 0
	aH = Fn11095(m, d, o)
	a = m.M
	if aG <= aH {
		goto af
	}
	z = d
	A = 0
	v = o
	B = aG
	C = 1640
	goto m
n:
	f = e
	g = 0
	h = 1644
	goto a
v:
	z = by
	A = bw
	v = bx
	B = 0
	C = bz
	goto m
h:
	cA = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[405])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if bp == 0 {
		goto ag
	}
	cC = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, c, bo)
	a = m.M
	k = cC
ah:
	if k != 0 {
		goto ai
	}
	f = u
	g = t
	h = 1646
	goto a
c:
	aV = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[398])))
	ae = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[408])))
	cn = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cm, ae, cn)
	a = m.M
	if w == 0 {
		goto aj
	}
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		i = w
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aW + 1
	i = w
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	a0 = 0
	x = m.Env.PyObject_VectorcallMethod(m, cs, b+56, int32(-2147483646), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto x
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if x != 0 {
		goto al
	}
	N = e
	O = a0
	P = i
	Q = 1644
	goto aa
ab:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aR = 0
	aS = m.Env.PyObject_VectorcallMethod(m, cl, b+56, int32(-2147483646), aR)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if aS != 0 {
		e = aS
		goto c
	}
	f = 0
	g = aR
	h = 1643
	goto a
u:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aL = 0
	K = m.Env.PyObject_VectorcallMethod(m, cj, b+56, int32(-2147483646), aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if K != 0 {
		goto ao
	}
	f = d
	g = aL
	h = 1641
	goto a
ad:
	ch = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	o = ch
	goto ae
af:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if aH != 0 {
		e = d
		goto c
	}
	goto u
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aO {
		e = d
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aP
	if aP != 0 {
		e = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	e = d
	goto c
aj:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto ap
	}
	co = m.G8
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, aX, cp)
	a = m.M
	if cq == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aY = Fn10871(m, ae)
	a = m.M
	if aY == 0 {
		goto n
	}
	i = aY
	goto w
al:
	ct = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cu = m.G32
	if ct == cu {
		goto aq
	}
	a7 = b + 60
	y = i
	s = 0
	a8 = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	j = Fn10857(m, y, a7, a8)
	a = m.M
	if s == 0 {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a9 {
		goto o
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ba
	if ba != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto B
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	if j == 0 {
		goto n
	}
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l != 0 {
		goto as
	}
	f = e
	g = j
	h = 1645
	goto a
aq:
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a3 + 1
at:
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a4 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a4 + 1
au:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	a7 = b + 56
	y = af
	s = ag
	a8 = 2
	goto ar
as:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bf + 1
av:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = j
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bg + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = e
	cv = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[405])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if bi == 0 {
		goto ax
	}
	cx = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, c, bh)
	a = m.M
	p = cx
ay:
	bj = 1645
	if p == 0 {
		bw = j
		bx = l
		by = e
		bz = bj
		goto v
	}
	cz = m.Env.PyObject_SetItem(m, p, d, l)
	a = m.M
	if 0 <= cz {
		goto az
	}
	z = e
	A = j
	v = l
	B = p
	C = bj
	goto m
ax:
	cy = m.Env.PyObject_GetAttr(m, c, bh)
	a = m.M
	p = cy
	goto ay
az:
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bm {
		t = j
		u = e
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bn
	if bn != 0 {
		t = j
		u = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = j
	u = e
	goto h
ag:
	cD = m.Env.PyObject_GetAttr(m, c, bo)
	a = m.M
	k = cD
	goto ah
ai:
	bq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+56))
	if bs == 0 {
		goto F
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt == 0 {
		goto F
	}
	cE = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, k, d)
	a = m.M
	L = cE
G:
	if L != 0 {
		goto aA
	}
	bw = t
	bx = k
	by = u
	bz = 1646
	goto v
F:
	if br == 0 {
		goto aB
	}
	cF = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if cF != 0 {
		cG = Fn11224(m, k, d)
		a = m.M
		L = cG
		goto G
	}
aB:
	cH = Fn11225(m, k, d)
	a = m.M
	L = cH
	goto G
aA:
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	D = u
	E = t
	F = L
	goto Q
}
func Fn11303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, b, at, bQ, L, au, aa, av, ab, aw, bR, bS, ac, ax, ad, ay int32
	var N, bT, bU, bV, bW, bX, az, ae, af, aA, bY, aB, aC, ag, y, z int32
	var bZ, b0, b1, b2, aD, aE, n, o, b3, ah, b4, F, aF, aG, b5, b6 int32
	var b7, aH, g, b8, aI, b9, aJ, ca, cb, h, O, aK, cc, cd, ai, aj int32
	var aL, aM, aN, aO, G, A, aP, aQ, c, aR, aS, aT, aU, ce, cf, aV int32
	var aW, p, cg, ak, q, ch, aX, al, aY, am, aZ, ci, P, r, s, cj int32
	var a0, ck, a1, cl, cm, i, an, Q, cn, a2, co, a3, cp, cq, t, d int32
	var a4, a5, a6, a7, cr, cs, ct, cu, a8, a9, ao, ap, ba, bb, u, bc int32
	var cv, bd, cw, be, cx, cy, j, R, cz, bf, cA, bg, cB, cC, v, e int32
	var bh, bi, bj, bk, cD, cE, cF, cG, bl, bm, bn, w, bo, bp, aq, f int32
	var bq, S, br, bs, bt, bu, bv, bw, bx, by, bz, B, C, D, E, cH int32
	var cI, cJ, T, bA, bB, bC, cK, bD, cL, cM, H, I, bE, x, k, cN int32
	var ar, U, as, bF, l, V, bG, bH, W, bI, bJ, J, X, cO, cP, cQ int32
	var Y, bK, bL, Z, bM, bN, bO, K int32
	var cR int64
	_, _ = bV, cQ
	bP = m.G0
	b = bP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	at = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	cR = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	if l3 == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto f
	}
	if L == 0 {
		goto r
	}
	au = l1 + l2<<2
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
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 73563
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 26280
	bT = m.G26
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, N+98397, b)
	a = m.M
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bN
	if bN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	bO = m.G1
	Fn10864(m, bO+73478, 2237, bO+1359)
	a = m.M
	K = 0
h:
	m.G0 = b + 80
	return K
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bK {
		goto g
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bL
	if bL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 73563
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 26280
	cO = m.G26
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, X+98397, b+32)
	a = m.M
	goto f
O:
	J = y + 2
	goto d
P:
	J = y + 3
	goto d
i:
	aE = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[398])))
	ah = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[408])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, b3, ah, b4)
	a = m.M
	if F == 0 {
		goto Q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aF {
		g = F
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aF + 1
	g = F
t:
	b8 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[400])))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aJ == 0 {
		goto R
	}
	ca = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, g, aI)
	a = m.M
	h = ca
S:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto T
	}
	if 1073741823 < O {
		goto u
	}
	aK = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	cc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cd = m.G32
	if cc == cd {
		goto U
	}
	G = h
	A = 0
	aP = b + 68
	aQ = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	c = Fn10857(m, G, aP, aQ)
	a = m.M
	if A == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	if c == 0 {
		goto m
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[401])))
	if c != cf {
		goto W
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV <= 1073741823 {
		goto X
	}
	l = c
j:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bG {
		goto n
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bH
	if bH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		K = l
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bI {
		K = l
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bJ
	if bJ != 0 {
		K = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	K = l
	goto h
w:
	az = (2 - l2) & 3
	if az == 0 {
		ag = l2
		goto Y
	}
	ae = l2
	af = b + 56 + l2<<2
	aA = az
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(af)))
	if bY == 0 {
		J = ae
		goto d
	}
	aB = ae + 1
	aC = aA + -1
	if aC != 0 {
		ae = aB
		af = af + 4
		aA = aC
		goto Z
	}
	ag = aB
Y:
	if uint32(l2+1) < 3 {
		goto i
	}
	y = ag
	z = b + 56 + ag<<2
aa:
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if bZ == 0 {
		J = y
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if b0 != 0 {
		goto ab
	}
	J = y + 1
	goto d
L:
	bW = m.G1
	bX = Fn11049(m, l3, au, b+64, b+56, l2, L, bW+73563)
	a = m.M
	if bX < 0 {
		goto f
	}
	goto w
r:
	if l2 != 2 {
		goto N
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ay + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	goto i
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	bR = m.G1
	bS = Fn11049(m, l3, au, b+64, b+56, l2, L, bR+73563)
	a = m.M
	if bS < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto w
M:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto s
ab:
	b1 = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if b1 == 0 {
		goto O
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if b2 == 0 {
		goto P
	}
	aD = y + 4
	if aD != 2 {
		y = aD
		z = z + 16
		goto aa
	}
	goto i
x:
	if 1073741823 < ar {
		l = U
		goto j
	}
	bF = ar + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bF
	if bF != 0 {
		l = U
		goto j
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	l = U
	goto j
b:
	if k == 0 {
		l = x
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = cN
	U = x
	as = k
	goto x
e:
	bE = m.G1
	Fn10864(m, bE+73478, I, bE+1359)
	a = m.M
	x = 0
	k = H
	goto b
m:
	H = 0
	I = 2238
	goto e
Q:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto ag
	}
	b5 = m.G8
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aG, b6)
	a = m.M
	if b7 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aH = Fn10871(m, ah)
	a = m.M
	if aH == 0 {
		goto m
	}
	g = aH
	goto t
R:
	cb = m.Env.PyObject_GetAttr(m, g, aI)
	a = m.M
	h = cb
	goto S
c:
	Fn10823(m, D)
	a = m.M
	Fn10823(m, B)
	a = m.M
	Fn10823(m, C)
	a = m.M
	cH = m.G4
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = Fn11063(m, p, cI)
	a = m.M
	if cJ == 0 {
		goto ah
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+88))
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = bA
	if T == bA {
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bB {
		goto o
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bC
	if bC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	cK = m.G34
	bD = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < bD {
		goto ai
	}
	cL = m.G34
	*(*int32)(unsafe.Add(a, uint32(cL))) = bD + 1
ai:
	Fn11057(m, p, r, P, s)
	a = m.M
	cM = m.G34
	x = cM
	k = c
	goto b
y:
	B = 0
	C = by
	D = an
	E = bz
	goto c
z:
	by = 0
	bz = bx
	goto y
A:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if bb != 0 {
		goto aj
	}
	if 1073741823 < u {
		goto B
	}
	bc = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	cv = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[402])))
	cw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if be == 0 {
		goto ak
	}
	cx = m.T0[be].(func(*base.Module, int32, int32) int32)(m, o, bd)
	a = m.M
	j = cx
al:
	R = 2243
	if j == 0 {
		bx = R
		goto z
	}
	cz = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[402])))
	cA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if bg == 0 {
		goto am
	}
	cB = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, n, bf)
	a = m.M
	v = cB
an:
	if v != 0 {
		goto ao
	}
	B = j
	C = 0
	D = an
	E = R
	goto c
T:
	ao = 2238
	ap = 0
	if 1073741823 < O {
		H = ap
		I = ao
		goto e
	}
	ba = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		H = ap
		I = ao
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	H = ap
	I = ao
	goto e
U:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aL {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL + 1
ap:
	aM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aM {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aM + 1
aq:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	G = ai
	A = aj
	aP = b + 64
	aQ = 3
	goto V
W:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(p)+92))
	ak = cg
ar:
	q = *(*int32)(unsafe.Add(a, uint32(ak)))
	if q == 0 {
		goto as
	}
	ch = m.G5
	if q != ch {
		goto at
	}
as:
	aX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aX != 0 {
		ak = aX
		goto ar
	}
	al = 0
	P = al
	r = al
	s = al
au:
	cj = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[402])))
	ck = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if a1 == 0 {
		goto av
	}
	cl = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, o, a0)
	a = m.M
	i = cl
aw:
	an = 0
	Q = 2242
	if i == an {
		bx = Q
		goto z
	}
	cn = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[402])))
	co = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if a3 == 0 {
		goto ax
	}
	cp = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, n, a2)
	a = m.M
	t = cp
ay:
	if t == 0 {
		by = i
		bz = Q
		goto y
	}
	d = Fn11157(m, i, t)
	a = m.M
	if d != 0 {
		goto az
	}
	B = 0
	C = i
	D = t
	E = Q
	goto c
X:
	aW = aV + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	ar = aW
	U = c
	as = c
	goto x
at:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aY + 1
aA:
	am = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aZ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aZ + 1
aB:
	ci = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	P = q
	r = am
	s = ci
	goto au
av:
	cm = m.Env.PyObject_GetAttr(m, o, a0)
	a = m.M
	i = cm
	goto aw
ax:
	cq = m.Env.PyObject_GetAttr(m, n, a2)
	a = m.M
	t = cq
	goto ay
az:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	cr = m.G33
	if d == cr {
		goto F
	}
	cs = m.G34
	if d == cs {
		goto F
	}
	ct = m.G5
	if d != ct {
		goto aC
	}
F:
	cu = m.G33
	bb = base.B2i32(d == cu)
	goto A
aC:
	a8 = 0
	a9 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if a8 <= a9 {
		bb = a9
		goto A
	}
	B = d
	C = a8
	D = 0
	E = Q
	goto c
a:
	bq = *(*int32)(unsafe.Add(a, uint32(p)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = P
	if S == 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto q
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if s == 0 {
		x = f
		k = c
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bv {
		x = f
		k = c
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bw
	if bw != 0 {
		x = f
		k = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	x = f
	k = c
	goto b
G:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	f = aq
	goto a
am:
	cC = m.Env.PyObject_GetAttr(m, n, bf)
	a = m.M
	v = cC
	goto an
aj:
	if 1073741823 < u {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
	if u == 1073741823 {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u == 0 {
		aq = d
		goto G
	}
	f = d
	goto a
ak:
	cy = m.Env.PyObject_GetAttr(m, o, bd)
	a = m.M
	j = cy
	goto al
ao:
	e = Fn11151(m, j, v)
	a = m.M
	if e == 0 {
		B = j
		C = 0
		D = v
		E = R
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto H
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	cD = m.G33
	if e == cD {
		goto J
	}
	cE = m.G34
	if e == cE {
		goto J
	}
	cF = m.G5
	if e != cF {
		goto aD
	}
J:
	cG = m.G33
	bn = base.B2i32(e == cG)
aE:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if bn == 0 {
		goto aF
	}
	if 1073741823 < w {
		goto K
	}
	bo = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
	f = c
	goto a
aD:
	bl = 0
	bm = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bl <= bm {
		bn = bm
		goto aE
	}
	B = bl
	C = e
	D = 0
	E = R
	goto c
aF:
	if 1073741823 < w {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	if w == 1073741823 {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		f = e
		goto a
	}
	aq = e
	goto G
ah:
	Fn11057(m, p, r, P, s)
	a = m.M
	H = c
	I = E
	goto e
}
func Fn11788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b0, b, ai, b1, N, b2, s, aj, ak, b3, b4, b5, al, c, am, b6 int32
	var O, b7, t, an, ao, b8, b9, ca, ap, l, cb, cc, P, Q, aq, ar int32
	var as, at, u, n, au, av, cd, ce, G, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, cf, R, cg, v, aF, aG, ch, ci, cj, aH, S, aI, aJ, e int32
	var ck, aK, cl, aL, cm, cn, aM, co, cp, cq, cr, aN, aO, d, aP, aQ int32
	var aR, cs, T, ct, w, aS, aT, cu, cv, cw, aU, f, cx, cy, U, V int32
	var aV, aW, aX, aY, x, o, aZ, a0, y, a1, a2, a3, a4, a5, W, cz int32
	var a6, H, X, cA, cB, cC, a7, a8, cD, cE, z, a9, ba, bb, bc, bd int32
	var cF, Y, cG, A, be, bf, cH, cI, cJ, bg, g, cK, cL, Z, aa, bh int32
	var bi, bj, bk, B, p, bl, bm, cM, cN, k, bn, bo, bp, bq, br, bs int32
	var bt, cO, ab, cP, C, bu, bv, cQ, cR, cS, bw, h, cT, cU, ac, ad int32
	var bx, by, bz, bA, D, q, bB, bC, E, bD, bE, bF, bG, bH, ae, cV int32
	var bI, I, af, cW, cX, cY, bJ, bK, cZ, c0, F, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, i, j, bT, J, K, bU, bV, ag, bW, bX, r, bY, ah int32
	var bZ, L int32
	b0 = m.G0
	b = b0 - 16
	m.G0 = b
	ai = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[412])))
	N = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[413])))
	b2 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b1, N, b2)
	a = m.M
	if s == 0 {
		goto N
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		c = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
	c = s
k:
	am = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[412])))
	O = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[414])))
	b7 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b6, O, b7)
	a = m.M
	if t == 0 {
		goto O
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		l = t
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
	l = t
l:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = m.G32
	if cb == cc {
		goto P
	}
	u = c
	n = 0
	au = b + 4
	av = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ce
	G = Fn11643(m, u, au, av)
	a = m.M
	if n == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
c:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	if G == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	aE = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[412])))
	R = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[416])))
	cg = *(*int32)(unsafe.Add(a, uint32(R)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cf, R, cg)
	a = m.M
	if v == 0 {
		goto R
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		e = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aF + 1
	e = v
p:
	ck = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[417])))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cl)+64))
	if aL == 0 {
		goto S
	}
	cm = m.G1
	cn = m.Env.Py_EnterRecursiveCall(m, cm+12836)
	a = m.M
	if cn != 0 {
		goto e
	}
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, e, aK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aM != 0 {
		d = aM
		goto q
	}
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co != 0 {
		goto e
	}
	cp = m.G1
	cq = m.G28
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	m.Env.PyErr_SetString(m, cr, cp+47128)
	a = m.M
e:
	ag = 337
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		r = ag
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		r = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = ag
b:
	bY = m.G1
	Fn11639(m, bY+7566, r, bY+3007)
	a = m.M
T:
	L = 0
f:
	m.G0 = b + 16
	return L
g:
	bZ = m.G1
	Fn11639(m, bZ+7566, ah, bZ+3007)
	a = m.M
	goto T
d:
	ah = 335
	goto g
N:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto U
	}
	b3 = m.G8
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, ak, b4)
	a = m.M
	if b5 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	al = Fn11659(m, N)
	a = m.M
	if al == 0 {
		goto d
	}
	c = al
	goto k
r:
	S = 335
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		r = S
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		r = S
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = S
	goto b
O:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto V
	}
	b8 = m.G8
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, ao, b9)
	a = m.M
	if ca == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ap = Fn11659(m, O)
	a = m.M
	if ap == 0 {
		goto r
	}
	l = ap
	goto l
P:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
W:
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
X:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	u = P
	n = Q
	au = b
	av = 3
	goto Q
R:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto t
	}
	ch = m.G8
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, aG, ci)
	a = m.M
	if cj != 0 {
		goto Y
	}
	ah = 337
	goto g
t:
	aH = Fn11659(m, R)
	a = m.M
	if aH != 0 {
		e = aH
		goto p
	}
	ah = 337
	goto g
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
q:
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
	aR = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[412])))
	T = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[418])))
	ct = *(*int32)(unsafe.Add(a, uint32(T)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cs, T, ct)
	a = m.M
	if w == 0 {
		goto Z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		f = w
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aS + 1
	f = w
v:
	cx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cy = m.G32
	if cx == cy {
		goto aa
	}
	x = f
	o = 0
	aZ = b + 4
	a0 = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	y = Fn11643(m, x, aZ, a0)
	a = m.M
	if o == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	a5 = 338
	if y == 0 {
		i = a5
		j = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	W = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cz
	a6 = b | 4
	H = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[420])))
	X = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[421])))
	if X != cA {
		goto ac
	}
	a7 = 24
ad:
	a8 = *(*int32)(unsafe.Add(a, uint32(H+a7)))
	if a8 == 0 {
		goto x
	}
	cD = m.T0[a8].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, a6, -2147483645, 0)
	a = m.M
	z = cD
ae:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	if z == 0 {
		i = a5
		j = d
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		goto z
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	bd = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[412])))
	Y = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[422])))
	cG = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cF, Y, cG)
	a = m.M
	if A == 0 {
		goto af
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		g = A
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = be + 1
	g = A
A:
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cL = m.G32
	if cK == cL {
		goto ag
	}
	B = g
	p = 0
	bl = b + 4
	bm = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	k = Fn11643(m, B, bl, bm)
	a = m.M
	if p == 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		goto B
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	if k != 0 {
		goto ai
	}
	i = 340
	j = d
a:
	bT = m.G1
	Fn11639(m, bT+7566, i, bT+3007)
	a = m.M
	J = 0
	K = j
aj:
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bU {
		L = J
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bV
	if bV != 0 {
		L = J
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	L = J
	goto f
S:
	aN = 0
	aO = m.Env.PyObject_Call(m, e, aK, aN)
	a = m.M
	if aO == aN {
		goto e
	}
	d = aO
	goto q
Z:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto ak
	}
	cu = m.G8
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, aT, cv)
	a = m.M
	if cw == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aU = Fn11659(m, T)
	a = m.M
	if aU != 0 {
		f = aU
		goto v
	}
al:
	i = 338
	j = d
	goto a
aa:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aV {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aV + 1
am:
	aW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aW + 1
an:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	x = U
	o = V
	aZ = b
	a0 = 2
	goto ab
x:
	cE = m.Env.PyObject_VectorcallDict(m, H, a6, int32(-2147483645), int32(0))
	a = m.M
	z = cE
	goto ae
ac:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(X)+85)))
	if cB&8 == 0 {
		goto x
	}
	cC = *(*int32)(unsafe.Add(a, uint32(X)+28))
	a7 = cC
	goto ad
af:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto D
	}
	cH = m.G8
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, bf, cI)
	a = m.M
	if cJ != 0 {
		goto ao
	}
	i = 340
	j = d
	goto a
D:
	bg = Fn11659(m, Y)
	a = m.M
	if bg != 0 {
		g = bg
		goto A
	}
	i = 340
	j = d
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ag:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bh {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh + 1
ap:
	bi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bi {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bi + 1
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	B = Z
	p = aa
	bl = b
	bm = 2
	goto ah
ai:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto F
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	bt = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[412])))
	ab = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[424])))
	cP = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cO, ab, cP)
	a = m.M
	if C == 0 {
		goto ar
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		h = C
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bu + 1
	h = C
G:
	cT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cU = m.G32
	if cT == cU {
		goto as
	}
	D = h
	q = 0
	bB = b + 4
	bC = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	E = Fn11643(m, D, bB, bC)
	a = m.M
	if q == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		goto j
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bF {
		goto H
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	bH = 341
	if E != 0 {
		goto au
	}
	i = bH
	j = k
	goto a
I:
	i = 341
	j = k
	goto a
ar:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto av
	}
	cQ = m.G8
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, bv, cR)
	a = m.M
	if cS == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bw = Fn11659(m, ab)
	a = m.M
	if bw == 0 {
		goto I
	}
	h = bw
	goto G
as:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bx {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bx + 1
aw:
	by = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < by {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = by + 1
ax:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	D = ac
	q = ad
	bB = b
	bC = 2
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	ae = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cV
	bI = b | 4
	I = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[420])))
	af = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[421])))
	if af != cW {
		goto ay
	}
	bJ = 24
az:
	bK = *(*int32)(unsafe.Add(a, uint32(I+bJ)))
	if bK == 0 {
		goto K
	}
	cZ = m.T0[bK].(func(*base.Module, int32, int32, int32, int32) int32)(m, I, bI, -2147483645, 0)
	a = m.M
	F = cZ
aA:
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	if F != 0 {
		goto aB
	}
	i = bH
	j = k
	goto a
K:
	c0 = m.Env.PyObject_VectorcallDict(m, I, bI, int32(-2147483645), int32(0))
	a = m.M
	F = c0
	goto aA
ay:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(af)+85)))
	if cX&8 == 0 {
		goto K
	}
	cY = *(*int32)(unsafe.Add(a, uint32(af)+28))
	bJ = cY
	goto az
aB:
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bN {
		goto M
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bO
	if bO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	bP = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
		bS = bP
		goto aC
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	bS = bR
aC:
	J = bS
	K = k
	goto aj
}
func Fn11815(m *base.Module) int32 {
	a := m.M
	var am, b, F, c, A, an, ao, ap, aq, ar, G, v, as, at, au, av int32
	var aw, ax, H, q, ay, az, aA, aB, aC, aD, aE, I, h, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, J, i, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, K, d, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, L, l, be, bf, bg, bh, bi, bj, bk, bl, N, e int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, O, j, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, P, n, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, Q, o, bQ, bR, bS, bT, bU, bV, bW, bX, R, f, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, S, r, cb, cc, cd int32
	var ce, cf, cg, ch, T, g, ci, cj, U, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, V, w, ct, cu, cv, cw, cx, cy, W, x, cz, cA, cB, cC int32
	var cD, cE, X, y, cF, cG, cH, cI, cJ, cK, Y, z, cL, cM, cN, cO int32
	var cP, cQ, Z, s, cR, cS, cT, cU, cV, cW, cX, aa, p, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, ab, t, c6, c7, c8, c9, da, db, dc, ac, ad int32
	var C, dd, de, df, dg, ae, u, dh, di, dj, dk, dl, dm, dn, af, k int32
	var do, dp, dq, dr, ds, dt, du, dv, ag, ah, ai, D, aj, E, ak, al int32
	var B int32
	var dw int64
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
	A = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[427])))
	aq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[428])))
	ar = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[429])))
	G = Fn11837(m, b+92, b+96, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[430]))) = G
	if G == 0 {
		goto a
	}
	v = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	au = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[427])))
	aw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[434])))
	ax = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[435])))
	H = Fn11837(m, b+88, b+96, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[436]))) = H
	if H == 0 {
		goto a
	}
	q = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[427])))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[441])))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[442])))
	I = Fn11837(m, b+84, b+96, aC, aD, aE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[443]))) = I
	if I == 0 {
		goto a
	}
	h = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[427])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[449])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[450])))
	J = Fn11837(m, b+80, b+96, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[451]))) = J
	if J == 0 {
		goto a
	}
	i = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[427])))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[455])))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[456])))
	K = Fn11837(m, b+76, b+96, aW, aX, aY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[457]))) = K
	if K == 0 {
		goto a
	}
	d = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[427])))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[467])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[468])))
	L = Fn11837(m, b+72, b+96, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[469]))) = L
	if L == 0 {
		goto a
	}
	l = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[427])))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[472])))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[473])))
	N = Fn11837(m, b+68, b+96, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[474]))) = N
	if N == 0 {
		goto a
	}
	e = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[427])))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[481])))
	by = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[482])))
	O = Fn11837(m, b+64, b+96, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[483]))) = O
	if O == 0 {
		goto a
	}
	j = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[427])))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[486])))
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[487])))
	P = Fn11837(m, b+60, b+96, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[488]))) = P
	if P == 0 {
		goto a
	}
	n = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[427])))
	bO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[490])))
	bP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[491])))
	Q = Fn11837(m, b+56, b+96, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[492]))) = Q
	if Q == 0 {
		goto a
	}
	o = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[427])))
	bW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[496])))
	bX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[497])))
	R = Fn11837(m, b+52, b+96, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[498]))) = R
	if R == 0 {
		goto a
	}
	f = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[427])))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[504])))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[505])))
	S = Fn11837(m, b+48, b+96, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[506]))) = S
	if S == 0 {
		goto a
	}
	r = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[427])))
	cg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[508])))
	ch = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[509])))
	T = Fn11837(m, b+44, b+96, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[510]))) = T
	if T == 0 {
		goto a
	}
	g = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	ck = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[515])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[427])))
	cq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[517])))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[518])))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cs
	V = Fn11837(m, b+40, b+96, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[520]))) = V
	if V == 0 {
		goto a
	}
	w = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[427])))
	cx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[467])))
	cy = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[522])))
	W = Fn11837(m, b+36, b+96, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[523]))) = W
	if W == 0 {
		goto a
	}
	x = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[524])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[427])))
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[472])))
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[525])))
	X = Fn11837(m, b+32, b+96, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[526]))) = X
	if X == 0 {
		goto a
	}
	y = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[427])))
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[486])))
	cK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[528])))
	Y = Fn11837(m, b+28, b+96, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[529]))) = Y
	if Y == 0 {
		goto a
	}
	z = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[530])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[427])))
	cP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[490])))
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[531])))
	Z = Fn11837(m, b+24, b+96, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[532]))) = Z
	if Z == 0 {
		goto a
	}
	s = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[427])))
	cW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[455])))
	cX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[534])))
	aa = Fn11837(m, b+20, b+96, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[535]))) = aa
	if aa == 0 {
		goto a
	}
	p = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[427])))
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[540])))
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[541])))
	ab = Fn11837(m, b+16, b+96, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[542]))) = ab
	if ab == 0 {
		goto a
	}
	t = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[544])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[427])))
	db = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[545])))
	dc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[546])))
	ac = Fn11837(m, b+12, b+96, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[547]))) = ac
	if ac == 0 {
		goto a
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	C = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[548])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[427])))
	df = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[549])))
	dg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[550])))
	ae = Fn11837(m, b+8, b+96, de, df, dg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[551]))) = ae
	if ae == ad {
		goto a
	}
	u = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[555])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[427])))
	dm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[556])))
	dn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[557])))
	af = Fn11837(m, b+4, b+96, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[558]))) = af
	if af == 0 {
		goto a
	}
	k = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[559])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[560])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dq
	dw = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[561])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = dw
	dr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[427])))
	du = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[563])))
	dv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[564])))
	ag = Fn11837(m, b, b+96, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[565]))) = ag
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
