//go:build !arm64 && !amd64

package p105

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p104"
	"unsafe"
)

func Fn451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 72127
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29282
	cb = base.B2i32(l2 < 8)
	if l2 < 8 {
		goto I
	}
	a6 = q + 7868
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	if l2 < 8 {
		goto K
	}
	a7 = 11
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	cc = m.G16
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, q+106922, b)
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
	Fn277(m, bM+72111, 382, bM+2009)
	a = m.M
	bN = 0
N:
	m.G0 = b + 176
	return bN
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 72127
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 29282
	cC = m.G16
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, B+106922, b+32)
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
	bt = Fn261(m, t, bq, br, bs)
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
	Fn277(m, bE+72111, 387, bE+2009)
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
	bQ = Fn411(m, l3, l1+l2<<2, b+112, Q, b+64, l2, D, bP+72127, Q)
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
	a6 = q + 8549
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
	co = m.G20
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, ba, cp)
	a = m.M
	if cq == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bb = Fn278(m, am)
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
	ct = m.G20
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, be, cu)
	a = m.M
	if cv == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bf = Fn278(m, an)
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
		cy = Fn430(m, j, z)
		a = m.M
		l = cy
		goto w
	}
aG:
	cz = Fn431(m, j, z)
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
func Fn1053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 46109
	b3 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto L
	}
	at = x + 7868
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
	av = x + 29282
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	b4 = m.G16
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, x+106922, b)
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
	Fn780(m, ay+46073, 927, ay+2244)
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
	Fn780(m, bJ+46073, v, bJ+2244)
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
	bS = Fn927(m, l3, l1+l2<<2, b+96, X, b+88, l2, U, bR+46109, X)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I + 46109
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I + 107542
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, I+106922, b+64)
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
	at = x + 8549
	goto M
N:
	au = 1
	goto O
P:
	av = x + 107542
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
	cP = m.G33
	if bC == cP {
		goto B
	}
	cQ = m.G5
	if u == cQ {
		goto B
	}
	bD = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cR
	cS = m.G16
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, bD+29047, b+32)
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
		m.Env.PyErr_SetString(m, ci, cg+53058)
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
	cu = m.G26
	if g == cu {
		goto F
	}
	cv = m.G14
	if g == cv {
		goto F
	}
	cw = m.G5
	if g != cw {
		goto av
	}
F:
	cx = m.G26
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
	cI = m.G33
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cJ
	cK = m.G16
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, be+29047, b+48)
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
func Fn1307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bZ, b, as, b0, K, at, ab, au, ac, av, b1, b2, ad, aw, ae, ax int32
	var L, b3, b4, b5, b6, b7, ay, af, ag, az, b8, aA, aB, ah, v, w int32
	var b9, ca, cb, cc, aC, aD, ai, x, cd, aj, ce, B, aE, aF, cf, cg int32
	var ch, aG, j, ci, cj, ak, al, aH, aI, aJ, aK, y, aL, C, aM, ck int32
	var e, aN, aO, aP, aQ, cl, aR, cm, aS, cn, co, k, aT, aU, aV, cp int32
	var cq, cr, cs, ct, cu, cv, o, aW, aX, cw, aY, cx, aZ, cy, cz, a0 int32
	var a1, a2, a3, cA, a4, cB, a5, cC, cD, f, a6, cE, cF, a7, a8, a9 int32
	var N, cG, ba, cH, am, O, P, Q, bb, R, c, D, h, i, cI, cJ int32
	var bc, cK, an, bd, ao, be, bf, ap, aq, bg, bh, cL, cM, cN, bi, bj int32
	var bk, bl, d, E, bm, bn, cO, bo, cP, bp, cQ, cR, p, bq, br, bs int32
	var bt, bu, cS, bv, cT, bw, cU, cV, g, bx, cW, cX, by, S, bz, cY int32
	var cZ, c0, c1, T, bA, bB, bC, bD, bE, bF, bG, bH, q, l, r, s int32
	var bI, bJ, F, G, H, bK, bL, z, A, bM, c2, U, ar, V, bN, t int32
	var u, bO, bP, n, W, bQ, bR, X, bS, bT, I, Y, c3, c4, c5, Z int32
	var bU, bV, aa, bW, bX, bY, J int32
	var c6 int64
	_, _, _ = b5, ct, c5
	bZ = m.G0
	b = bZ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	as = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b0
	c6 = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c6
	if l3 == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto t
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto u
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L + 96608
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L + 29282
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, L+106922, b+16)
	a = m.M
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bW {
		goto l
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bX
	if bX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
l:
	bY = m.G1
	Fn1193(m, bY+96510, 530, bY+2429)
	a = m.M
	J = 0
g:
	m.G0 = b + 96
	return J
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Z == 0 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bU {
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bV
	if bV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + 96608
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y + 29282
	c3 = m.G16
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, Y+106922, b+48)
	a = m.M
	goto e
N:
	I = v + 2
	goto b
O:
	I = v + 3
	goto b
h:
	aD = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cd = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[24])))
	aj = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[25])))
	ce = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cd, aj, ce)
	a = m.M
	if B == 0 {
		goto P
	}
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		j = B
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aE + 1
	j = B
v:
	ci = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cj = m.G32
	if ci == cj {
		goto Q
	}
	y = 0
	aL = -2147483647
	C = j
	aM = b + 76
R:
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	e = Fn1200(m, C, aM, aL)
	a = m.M
	if y == 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if e == 0 {
		goto n
	}
	cl = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[26])))
	cm = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aS == 0 {
		goto S
	}
	cn = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, x, aR)
	a = m.M
	k = cn
T:
	if k != 0 {
		goto U
	}
	z = 0
	A = 533
c:
	bM = m.G1
	Fn1193(m, bM+96510, A, bM+2429)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	U = z
	ar = c2
	V = 0
V:
	if 1073741823 < ar {
		t = U
		u = V
		goto o
	}
	bN = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		t = U
		u = V
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	t = U
	u = V
o:
	if t == 0 {
		n = u
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		n = u
		goto i
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bP
	if bP != 0 {
		n = u
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = u
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bQ {
		goto p
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bR
	if bR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if X == 0 {
		J = n
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bS {
		J = n
		goto g
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bT
	if bT != 0 {
		J = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	J = n
	goto g
x:
	ay = (2 - l2) & 3
	if ay == 0 {
		ah = l2
		goto W
	}
	af = l2
	ag = b + 88 + l2<<2
	az = ay
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b8 == 0 {
		I = af
		goto b
	}
	aA = af + 1
	aB = az + -1
	if aB != 0 {
		af = aA
		ag = ag + 4
		az = aB
		goto X
	}
	ah = aA
W:
	if uint32(l2+1) < 3 {
		goto h
	}
	v = ah
	w = b + 88 + ah<<2
Y:
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if b9 == 0 {
		I = v
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if ca != 0 {
		goto Z
	}
	I = v + 1
	goto b
K:
	b6 = m.G1
	b7 = Fn1234(m, l3, at, b+72, b+88, l2, K, b6+96608)
	a = m.M
	if b7 < 0 {
		goto e
	}
	goto x
t:
	if l2 != 2 {
		goto M
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aw + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	goto h
u:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	b1 = m.G1
	b2 = Fn1234(m, l3, at, b+72, b+88, l2, K, b1+96608)
	a = m.M
	if b2 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto x
L:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	goto u
Z:
	cb = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cb == 0 {
		goto N
	}
	cc = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cc == 0 {
		goto O
	}
	aC = v + 4
	if aC != 2 {
		v = aC
		w = w + 16
		goto Y
	}
	goto h
q:
	bK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bK {
		z = F
		A = G
		goto c
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bL
	if bL != 0 {
		z = F
		A = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	z = F
	A = G
	goto c
a:
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto y
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	if bJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if s == 0 {
		z = q
		A = r
		goto c
	}
	F = q
	G = r
	H = s
	goto q
z:
	q = bF
	l = bG
	r = bH
	s = 0
	goto a
n:
	bE = m.G1
	Fn1193(m, bE+96510, 532, bE+2429)
	a = m.M
	n = 0
	goto i
P:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto ae
	}
	cf = m.G20
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aF, cg)
	a = m.M
	if ch == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aG = Fn1199(m, aj)
	a = m.M
	if aG == 0 {
		goto n
	}
	j = aG
	goto v
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aH + 1
af:
	aI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aI + 1
ag:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	y = al
	aL = 2
	C = ak
	aM = b + 72
	goto R
S:
	co = m.Env.PyObject_GetAttr(m, x, aR)
	a = m.M
	k = co
	goto T
U:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+56))
	if aU == 0 {
		goto ah
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if aV != 0 {
		goto ai
	}
ah:
	cp = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cp
	cq = m.G1
	cr = m.G16
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, cq+71878, b)
	a = m.M
aj:
	bF = 0
	bG = k
	bH = 533
	goto z
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	cw = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[26])))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cx)+76))
	if aZ == 0 {
		goto al
	}
	cy = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, e, aY, o)
	a = m.M
	a0 = cy
am:
	a1 = 0
	if a1 <= a0 {
		goto an
	}
	F = a1
	G = 533
	H = o
	goto q
ai:
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[27])))
	o = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, k, cv)
	a = m.M
	if o != 0 {
		goto ak
	}
	goto aj
al:
	cz = m.Env.PyObject_SetAttr(m, e, aY, o)
	a = m.M
	a0 = cz
	goto am
an:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	cA = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[26])))
	cB = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a5 == 0 {
		goto ao
	}
	cC = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, ai, a4)
	a = m.M
	f = cC
ap:
	if f != 0 {
		goto aq
	}
	z = 0
	A = 534
	goto c
ao:
	cD = m.Env.PyObject_GetAttr(m, ai, a4)
	a = m.M
	f = cD
	goto ap
aq:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cE = m.G11
	if a6 == cE {
		goto ar
	}
	cF = m.G13
	if a6 != cF {
		goto as
	}
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a7 <= 1073741823 {
		goto at
	}
	R = 0
	c = f
	D = 0
r:
	h = 0
	i = R
j:
	if D != 0 {
		goto au
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = m.G11
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cI != cJ {
		goto av
	}
	if bc <= i {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(cK+i<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(an)))
	if bd < 1073741824 {
		bf = bd
		ap = an
		goto D
	}
	aq = an
E:
	d = aq
	E = i + 1
aw:
	if h == 0 {
		goto s
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto s
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	cO = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[26])))
	cP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if bp == 0 {
		goto ax
	}
	cQ = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, x, bo)
	a = m.M
	p = cQ
ay:
	bq = 535
	br = 0
	if p != 0 {
		goto az
	}
	q = d
	l = c
	r = bq
	s = br
	goto a
F:
	if 1073741823 < am {
		R = O
		c = P
		D = Q
		goto r
	}
	bb = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		R = O
		c = P
		D = Q
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	R = O
	c = P
	D = Q
	goto r
as:
	N = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if N != 0 {
		goto aA
	}
	F = 0
	G = 534
	H = f
	goto q
at:
	a8 = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	a9 = 0
	am = a8
	O = a9
	P = f
	Q = a9
	goto F
aA:
	cG = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cG)+112))
	if ba == 0 {
		q = 0
		l = N
		r = 534
		s = f
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	am = cH
	O = -1
	P = N
	Q = ba
	goto F
k:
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
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if bk <= 1073741823 {
		goto aB
	}
	t = h
	u = e
	goto o
au:
	bg = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bg != 0 {
		d = bg
		E = i
		goto aw
	}
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto k
	}
	cL = m.G15
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = Fn1272(m, bh, cM)
	a = m.M
	if cN != 0 {
		goto aC
	}
	bF = h
	bG = c
	bH = 534
	goto z
D:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bf + 1
	aq = ap
	goto E
av:
	if bc <= i {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+16+i<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < be {
		aq = ao
		goto E
	}
	bf = be
	ap = ao
	goto D
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aB:
	bl = bk + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	U = h
	ar = bl
	V = e
	goto V
ax:
	cR = m.Env.PyObject_GetAttr(m, x, bo)
	a = m.M
	p = cR
	goto ay
az:
	bs = m.Env.PySequence_Contains(m, p, d)
	a = m.M
	if !(0 <= bs) {
		q = d
		l = c
		r = bq
		s = p
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto H
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if bs != 0 {
		h = d
		i = E
		goto j
	}
	cS = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[26])))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if bw == 0 {
		goto aD
	}
	cU = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, e, bv)
	a = m.M
	g = cU
aE:
	bx = 536
	if g != 0 {
		goto aF
	}
	q = d
	l = c
	r = bx
	s = br
	goto a
aD:
	cV = m.Env.PyObject_GetAttr(m, e, bv)
	a = m.M
	g = cV
	goto aE
aF:
	cW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cX = m.G11
	if cW != cX {
		goto aG
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+16))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if by <= S {
		goto I
	}
	if S <= by>>1 {
		goto I
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = S + 1
	cY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(cY+S<<2))) = d
d:
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		h = d
		i = E
		goto j
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		h = d
		i = E
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = d
	i = E
	goto j
aI:
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bA {
		goto d
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bB
	if bB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto d
J:
	q = d
	l = c
	r = bx
	s = g
	goto a
aG:
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	T = m.Env.PyObject_VectorcallMethod(m, c1, b+72, int32(-2147483646), int32(0))
	a = m.M
	if T != 0 {
		goto aI
	}
	goto J
I:
	cZ = m.Env.PyList_Append(m, g, d)
	a = m.M
	if cZ < 0 {
		goto J
	}
	goto d
	goto d
}
func Fn2374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cS = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[29])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K + 90088
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K + 107542
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, K+106922, b+16)
	a = m.M
b:
	bC = m.G1
	Fn2266(m, bC+89496, 85, bC+777)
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
	Fn2266(m, bv+89496, g, bv+777)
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
	ar = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[30])))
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
	bG = Fn2356(m, l3, l1+l2<<2, b+80, X, b+76, l2, V, bF+90088, X)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 90088
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 107542
	bH = m.G16
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, I+106922, b+48)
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
	bR = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[31])))
	Y = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[32])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[33])))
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
	bT = m.G20
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, ay, bU)
	a = m.M
	if bV == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	az = Fn2273(m, Y)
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
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[34])))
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
	b2 = m.G26
	if k == b2 {
		goto u
	}
	b3 = m.G14
	if k == b3 {
		goto u
	}
	b4 = m.G5
	if k != b4 {
		goto Z
	}
u:
	b5 = m.G26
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
	ch = m.G26
	if d == ch {
		goto w
	}
	ci = m.G14
	if d == ci {
		goto w
	}
	cj = m.G5
	if d != cj {
		goto ac
	}
w:
	ck = m.G26
	ba = base.B2i32(d == ck)
ad:
	cl = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[35])))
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
	B = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[36])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[37])))
	bg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bg {
		t = ag
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bg + 1
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[37])))
	t = cD
z:
	cI = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[38])))
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bj {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bj + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[39])))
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
	b6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[31])))
	aa = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[32])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[40])))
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
	N = Fn2257(m, A, aY, aZ, a0)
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
	b8 = m.G20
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
	aQ = Fn2273(m, aa)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bo + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cO
	cP = m.G16
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, bo+29047, b)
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
	cs = m.G25
	if ae == cs {
		goto d
	}
	ct = m.G27
	if ae != ct {
		goto aC
	}
	if i != B {
		goto d
	}
	C = 1
	goto e
aC:
	cu = m.G33
	if ae != cu {
		goto d
	}
	if i != B {
		goto aA
	}
	C = 1
	goto e
aB:
	cv = m.G26
	if p == cv {
		goto I
	}
	cw = m.G14
	if p == cw {
		goto I
	}
	cx = m.G5
	if p != cx {
		goto aD
	}
I:
	cy = m.G26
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
	bh = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[35])))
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
	cL = m.G33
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
func Fn3050(m *base.Module) int32 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[46])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	G = Fn3062(m, b+92, b+96, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49]))) = G
	if G == 0 {
		goto a
	}
	w = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[46])))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[52])))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[53])))
	H = Fn3062(m, b+88, b+96, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[54]))) = H
	if H == 0 {
		goto a
	}
	x = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[46])))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[52])))
	aG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[57])))
	I = Fn3062(m, b+84, b+96, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[58]))) = I
	if I == 0 {
		goto a
	}
	y = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[46])))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[60])))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[61])))
	J = Fn3062(m, b+80, b+96, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[62]))) = J
	if J == 0 {
		goto a
	}
	z = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[46])))
	aP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[65])))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[66])))
	K = Fn3062(m, b+76, b+96, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[67]))) = K
	if K == 0 {
		goto a
	}
	t = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[46])))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[71])))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[72])))
	L = Fn3062(m, b+72, b+96, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[73]))) = L
	if L == 0 {
		goto a
	}
	h = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	N = Fn3062(m, b+68, b+96, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84]))) = N
	if N == 0 {
		goto a
	}
	i = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	O = Fn3062(m, b+64, b+96, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91]))) = O
	if O == 0 {
		goto a
	}
	e = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	R = Fn3062(m, b+60, b+96, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100]))) = R
	if R == 0 {
		goto a
	}
	l = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[46])))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[103])))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	S = Fn3062(m, b+56, b+96, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105]))) = S
	if S == 0 {
		goto a
	}
	p = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[46])))
	bG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[109])))
	bH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	T = Fn3062(m, b+52, b+96, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[111]))) = T
	if T == 0 {
		goto a
	}
	q = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[46])))
	bN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[114])))
	bO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[115])))
	U = Fn3062(m, b+48, b+96, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[116]))) = U
	if U == 0 {
		goto a
	}
	u = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[46])))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[120])))
	bU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[121])))
	V = Fn3062(m, b+44, b+96, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[122]))) = V
	if V == 0 {
		goto a
	}
	n = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128])))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	W = Fn3062(m, b+40, b+96, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130]))) = W
	if W == 0 {
		goto a
	}
	o = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[46])))
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	X = Fn3062(m, b+36, b+96, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135]))) = X
	if X == 0 {
		goto a
	}
	f = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cm
	Y = Fn3062(m, b+32, b+96, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146]))) = Y
	if Y == 0 {
		goto a
	}
	j = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	cu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153])))
	cv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	Z = Fn3062(m, b+28, b+96, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155]))) = Z
	if Z == 0 {
		goto a
	}
	r = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[46])))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[158])))
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[159])))
	aa = Fn3062(m, b+24, b+96, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[160]))) = aa
	if aa == 0 {
		goto a
	}
	A = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[46])))
	cG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[163])))
	cH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[164])))
	ab = Fn3062(m, b+20, b+96, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[165]))) = ab
	if ab == 0 {
		goto a
	}
	v = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[46])))
	cM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[168])))
	cN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[169])))
	ac = Fn3062(m, b+16, b+96, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[170]))) = ac
	if ac == 0 {
		goto a
	}
	s = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[46])))
	cT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[173])))
	cU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[174])))
	ad = Fn3062(m, b+12, b+96, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[175]))) = ad
	if ad == 0 {
		goto a
	}
	d = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c8
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = af
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	da = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	db = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dc
	ag = Fn3062(m, b+8, b+96, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189]))) = ag
	if ag == 0 {
		goto a
	}
	g = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = de
	df = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = do
	ah = Fn3062(m, b+4, b+96, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198]))) = ah
	if ah == 0 {
		goto a
	}
	B = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[46])))
	ds = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[124])))
	dt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[200])))
	ai = Fn3062(m, b, b+96, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[201]))) = ai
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
func Fn4963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cX = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[202])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 48902
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 107542
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, T+106922, b)
	a = m.M
c:
	b3 = m.G1
	Fn4659(m, b3+48875, 307, b3+1823)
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
	Fn4659(m, bP+48875, p, bP+1823)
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
	Fn4659(m, bM+48875, v, bM+1823)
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
	bb = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[205])))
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
	Fn4659(m, ba+48875, 308, ba+1823)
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
	s = Fn4655(m, H, aC, aD, aE)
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
	cl = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[203])))
	ae = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[206])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[207])))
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
	d = Fn4655(m, J, aU, aV, aW)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[208])))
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
	cg = m.G20
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aw, ch)
	a = m.M
	if ci == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	ax = Fn4666(m, ab)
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
	cb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[203])))
	ab = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[204])))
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
	b7 = Fn4926(m, l3, l1+l2<<2, b+64, b+60, l2, Z, b6+48902)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 48902
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 107542
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, Q+106922, b+32)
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
	cn = m.G20
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aL, co)
	a = m.M
	if cp == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aM = Fn4666(m, ae)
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
	cA = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[203])))
	ah = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[206])))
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
	cC = m.G20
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
	a6 = Fn4666(m, ah)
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
	bf = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[209])))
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
	cQ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[203])))
	ai = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[210])))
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
	bF = Fn4655(m, O, bC, bD, bE)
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
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[211])))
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
	cS = m.G20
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
	bx = Fn4666(m, ai)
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
func Fn5151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cV = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 43645
	cR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto O
	}
	bS = c + 7868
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
	bU = c + 29282
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU
	cS = m.G16
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, c+106922, b)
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
	Fn5071(m, cb+43628, 129, cb+1482)
	a = m.M
	e = 0
b:
	m.G0 = b + 160
	return e
c:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	r = Fn5152(m, cQ, k, i, l, j, n, o, p, q)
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
	ce = Fn5123(m, l3, l1+l2<<2, b+64, b+112, l2, L, cd+43645)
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
	cj = m.G26
	aK = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < aK {
		goto aa
	}
	ck = m.G26
	*(*int32)(unsafe.Add(a, uint32(ck))) = aK + 1
aa:
	aL = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	Y = aL
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aM != 0 {
		Z = aM
		goto ab
	}
	cl = m.G14
	aN = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aN {
		goto ac
	}
	cm = m.G14
	*(*int32)(unsafe.Add(a, uint32(cm))) = aN + 1
ac:
	aO = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	Z = aO
ab:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP != 0 {
		aa = aP
		goto ad
	}
	cn = m.G14
	aQ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aQ {
		goto ae
	}
	co = m.G14
	*(*int32)(unsafe.Add(a, uint32(co))) = aQ + 1
ae:
	aR = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	aa = aR
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aS != 0 {
		ab = aS
		goto af
	}
	cp = m.G14
	aT = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aT {
		goto ag
	}
	cq = m.G14
	*(*int32)(unsafe.Add(a, uint32(cq))) = aT + 1
ag:
	aU = m.G14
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
	ct = m.G26
	aZ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aZ {
		goto ak
	}
	cu = m.G26
	*(*int32)(unsafe.Add(a, uint32(cu))) = aZ + 1
ak:
	a0 = m.G26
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 43645
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 107542
	cw = m.G16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, f+106922, b+32)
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
	cE = m.G26
	bj = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < bj {
		goto aA
	}
	cF = m.G26
	*(*int32)(unsafe.Add(a, uint32(cF))) = bj + 1
aA:
	bk = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	ap = bk
az:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bl != 0 {
		aq = bl
		goto aB
	}
	cG = m.G14
	bm = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < bm {
		goto aC
	}
	cH = m.G14
	*(*int32)(unsafe.Add(a, uint32(cH))) = bm + 1
aC:
	bn = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	aq = bn
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bo != 0 {
		ar = bo
		goto aD
	}
	cI = m.G14
	bp = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < bp {
		goto aE
	}
	cJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(cJ))) = bp + 1
aE:
	bq = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	ar = bq
aD:
	br = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if br != 0 {
		as = br
		goto aF
	}
	cK = m.G14
	bs = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < bs {
		goto aG
	}
	cL = m.G14
	*(*int32)(unsafe.Add(a, uint32(cL))) = bs + 1
aG:
	bt = m.G14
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
	cO = m.G26
	by = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < by {
		goto aJ
	}
	cP = m.G26
	*(*int32)(unsafe.Add(a, uint32(cP))) = by + 1
aJ:
	bz = m.G26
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
	bS = c + 8549
	goto P
Q:
	bT = 1
	goto R
S:
	bU = c + 107542
	goto T
}
func Fn7988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, ce, b, c, cf, cg, au, ch, ci, cj, ck, ab, j, cl, av, ac int32
	var aw, ad, ax, cm, x, y, z, k, ay, cn, co, cp, A, az, aA, aB int32
	var aC, aD, aE, ae, aF, aG, K, aH, aI, aJ, aK, aL, af, p, q, ag int32
	var aM, cq, L, l, h, cr, aN, cs, ct, cu, cv, cw, ah, aO, aP, ai int32
	var cx, aQ, aj, aR, cy, cz, ak, aS, al, aT, aU, cA, am, cB, B, aV int32
	var aW, cC, cD, cE, aX, d, cF, cG, an, ao, aY, aZ, a0, a1, n, r int32
	var a2, a3, cH, cI, cJ, o, a4, N, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, s, O, P, cK, cL, Q, bh, bi, bj, bk, bl, bm int32
	var R, bn, bo, C, D, bp, t, S, bq, br, bs, bt, bu, e, ap, cM int32
	var bv, bw, aq, bx, E, by, ar, bz, F, G, bA, as, bB, bC, bD, bE int32
	var T, bF, bG, bH, bI, bJ, bK, u, U, V, cN, cO, W, bL, bM, bN int32
	var bO, bP, bQ, at, f, i, bR, X, bS, bT, bU, bV, bW, bX, v, w int32
	var Y, bY, bZ, Z, b0, b1, aa, b2, b3, cP, b4, H, I, J, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cQ, cR, cd int32
	var cS int64
	_, _ = cL, cO
	g = 0
	ce = m.G0
	b = ce - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cf {
	case 0:
		goto T
	case 1:
		goto U
	default:
		cd = g
	}
V:
	m.G0 = b + 48
	return cd
C:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cd = cR
	goto V
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7843(m, l0)
	a = m.M
	goto C
D:
	if I == 0 {
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b5 {
		goto e
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b6
	if b6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
e:
	if H == 0 {
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b7 {
		goto f
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b8
	if b8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	if J == 0 {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b9 {
		goto g
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ca
	if ca != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < cc {
		goto b
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cc + 1
	goto b
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Y == 0 {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bY {
		goto h
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bZ
	if bZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Z == 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b0 {
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b1
	if b1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aa == 0 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b2 {
		goto j
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b3
	if b3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	cP = *(*int32)(unsafe.Add(a, uint32(v)+88))
	if cP == 0 {
		goto b
	}
	b4 = m.G1
	Fn7976(m)
	a = m.M
	Fn7830(m, b4+95030, w, b4+2662)
	a = m.M
	goto b
k:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cq = m.G20
	L = 164
	if aM == ag {
		f = l1
		i = L
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	h = *(*int32)(unsafe.Add(a, uint32(cq)))
	if l == h {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cr)+84))
	if aN&67108864 == 0 {
		goto W
	}
	cs = Fn7982(m, l, h)
	a = m.M
	ak = cs
E:
	if ak == 0 {
		f = l1
		i = L
		goto c
	}
l:
	aS = m.G1
	Fn7830(m, aS+94632, 164, aS+2662)
	a = m.M
	Fn7977(m, l1, b+40, b+36, b+32)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aT {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aT + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	aU = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[217])))
	am = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[218])))
	cB = *(*int32)(unsafe.Add(a, uint32(am)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cA, am, cB)
	a = m.M
	if B == 0 {
		goto Y
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		d = B
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aV + 1
	d = B
F:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cG = m.G32
	if cF == cG {
		goto Z
	}
	n = 0
	r = d
	a2 = -2147483648
	a3 = b + 4
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	cH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	cJ = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[219])))
	if o == 0 {
		bc = n
		bd = r
		goto ab
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a4 + 1
ac:
	N = m.Env.PyObject_Vectorcall(m, r, a3, a2, o)
	a = m.M
	if n == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if N != 0 {
		goto ad
	}
	bb = 0
	bc = bb
	bd = bb
ab:
	C = bc
	D = bd
	bp = 166
ae:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	if C == S {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	if D == 0 {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto o
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	bu = *(*int32)(unsafe.Add(a, uint32(t)+92))
	e = *(*int32)(unsafe.Add(a, uint32(bu)))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(bu))) = ap
	if e == ap {
		goto af
	}
	cM = m.G5
	if e != cM {
		goto ag
	}
af:
	if e == 0 {
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto p
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	bz = 0
	F = bz
	G = bz
	bA = ap
ah:
	Fn7977(m, t, b+28, b+24, b+20)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
I:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(t)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bA
	if T == bD {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bF {
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bG
	if bG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	if G == 0 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bH {
		goto r
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bI
	if bI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	if F == 0 {
		goto s
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bJ {
		goto s
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bK
	if bK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if V == 0 {
		goto J
	}
	cN = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if cN == u {
		goto J
	}
	cO = m.Env.PyException_SetTraceback(m, V, u)
	a = m.M
J:
	W = *(*int32)(unsafe.Add(a, uint32(t)+88))
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = V
	if W == 0 {
		goto t
	}
	bL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bL {
		goto t
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bM
	if bM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	if U == 0 {
		goto u
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		goto u
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bO
	if bO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	if u == 0 {
		goto v
	}
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto v
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at
	f = t
	i = bp
c:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = af
	if X == 0 {
		goto w
	}
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bS {
		goto w
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bT
	if bT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	if p == 0 {
		goto x
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		goto x
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	if bV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if q == 0 {
		v = f
		w = i
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bW {
		v = f
		w = i
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	if bX != 0 {
		v = f
		w = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	v = f
	w = i
	goto a
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	if l2 != 0 {
		H = aJ
		I = aK
		J = aL
		goto D
	}
	af = aJ
	p = aK
	q = aL
	goto k
T:
	cg = m.G5
	if l2 == cg {
		goto ai
	}
	au = 162
	if l2 == 0 {
		v = l1
		w = au
		goto a
	}
	ch = m.G1
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	m.Env.PyErr_SetString(m, cj, ch+68508)
	a = m.M
	v = l1
	w = au
	goto a
ai:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ab = ck
aj:
	j = *(*int32)(unsafe.Add(a, uint32(ab)))
	if j == 0 {
		goto ak
	}
	cl = m.G5
	if j != cl {
		goto al
	}
ak:
	av = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if av != 0 {
		ab = av
		goto aj
	}
	ac = 0
	x = ac
	y = ac
	z = ac
am:
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ay + 1
an:
	cS = *(*int64)(unsafe.Add(a, uint32(c)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(cS, int64(32))
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	A = m.Env.PyObject_VectorcallMethod(m, cp, b, int32(-2147483644), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto K
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	if A == aB {
		af = x
		p = y
		q = z
		goto k
	}
	aC = Fn7989(m, l0, A, b+44)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto L
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if aC == 1 {
		goto ao
	}
	if aC != 0 {
		af = x
		p = y
		q = z
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto M
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG
	if aG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	H = x
	I = y
	J = z
	goto D
al:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aw + 1
ap:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
aq:
	cm = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	x = j
	y = ad
	z = cm
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto C
W:
	ct = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+84))
	if -1 < cu {
		goto d
	}
	if -1 < aN {
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if cv&1073741824 == 0 {
		goto d
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if cw&64 == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if ah == 0 {
		goto ar
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if aO < 1 {
		f = l1
		i = L
		goto c
	}
	aP = aO
	ai = ah + 16
as:
	cx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cx == h {
		goto l
	}
	aQ = aP + -1
	if aQ == 0 {
		f = l1
		i = L
		goto c
	}
	aP = aQ
	ai = ai + 4
	goto as
d:
	cz = m.Env.PyErr_GivenExceptionMatches(m, l, h)
	a = m.M
	ak = cz
	goto E
ar:
	aj = l
at:
	if aj == 0 {
		goto au
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aj)+128))
	if aR != h {
		aj = aR
		goto at
	}
	goto l
au:
	cy = m.G23
	ak = base.B2i32(h == cy)
	goto E
N:
	C = bn
	D = 0
	bp = bo
	goto ae
O:
	bn = 0
	bo = 166
	goto N
Y:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto av
	}
	cC = m.G20
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, aW, cD)
	a = m.M
	if cE == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aX = Fn7833(m, am)
	a = m.M
	if aX == 0 {
		goto O
	}
	d = aX
	goto F
Z:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aY {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aY + 1
aw:
	aZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aZ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aZ + 1
ax:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto P
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	n = ao
	r = an
	a2 = 1
	a3 = b
	goto aa
ad:
	be = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < be {
		goto Q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bf
	if bf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Q:
	bg = m.Env.PyThreadState_Get(m)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if P == 0 {
		goto R
	}
	cK = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if cK == s {
		goto R
	}
	cL = m.Env.PyException_SetTraceback(m, P, s)
	a = m.M
R:
	Q = *(*int32)(unsafe.Add(a, uint32(bg)+88))
	*(*int32)(unsafe.Add(a, uint32(bg)+88)) = P
	if Q == 0 {
		goto z
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		goto z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bi
	if bi != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	if O == 0 {
		goto A
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto A
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	if s == 0 {
		goto B
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	bn = R
	bo = 167
	goto N
ag:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bx {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bx + 1
ay:
	E = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if E != 0 {
		goto az
	}
	ar = 0
S:
	F = ar
	G = aq
	bA = e
	goto ah
az:
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		ar = E
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = by + 1
	ar = E
	goto S
}
func Fn8446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, b, ao, bZ, I, ap, V, aq, W, ar, b0, b1, X, as, Y, at int32
	var J, b2, b3, b4, b5, b6, au, Z, aa, av, b7, aw, ax, ab, t, u int32
	var b8, b9, ca, cb, ay, az, K, ac, ad, aA, cc, aB, aC, A, cd, ce int32
	var aD, aE, aF, aG, aH, d, aI, aJ, v, aK, cf, cg, ch, f, aL, aM int32
	var ae, af, aN, w, aO, aP, ci, cj, h, aQ, aR, ck, cl, cm, cn, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, co, ag, cp, B, a0, a1, cq, cr, cs int32
	var a2, c, x, C, e, a3, ct, ah, a4, cu, cv, a5, cw, cx, cy, g int32
	var a6, L, a7, cz, a8, a9, q, cA, cB, ba, bb, bc, bd, n, be, bf int32
	var cC, D, cD, cE, cF, cG, cH, y, bg, bh, bi, bj, bk, cI, E, N int32
	var bl, bm, bn, bo, bp, o, bq, br, ai, bs, bt, bu, bv, cJ, cK, cL int32
	var cM, z, bw, bx, by, bz, aj, ak, al, bA, l, i, j, k, r, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, am, bK, F, cN, an, O, bL, p int32
	var s, bM, bN, P, bO, bP, Q, bQ, bR, G, R, cO, cP, cQ, S, bS int32
	var bT, T, bU, bV, bW, H int32
	var cR, bX, U int64
	_, _, _, _ = b4, cd, cA, cQ
	bY = m.G0
	b = bY - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ao = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	cR = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cR
	if l3 == 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto c
	}
	if I == 0 {
		goto p
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto q
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 67629
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 29282
	b2 = m.G16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, J+106922, b)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bU {
		goto i
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bV
	if bV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	bW = m.G1
	Fn8164(m, bW+67346, 398, bW+1010)
	a = m.M
	H = 0
e:
	m.G0 = b + 80
	return H
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bS {
		goto d
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bT
	if bT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 67629
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 29282
	cO = m.G16
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, R+106922, b+32)
	a = m.M
	goto c
O:
	G = t + 2
	goto b
P:
	G = t + 3
	goto b
f:
	az = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[223])))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[224])))
	if aA < 1 {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if cc != 16 {
		goto r
	}
	aB = m.G1
	aC = aA + -1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[224]))) = aC
	A = *(*int32)(unsafe.Add(a, uint32(aB+980436+aC<<2)+2868))
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(A))) = bX
	cd = m.Env.PyObject_Init(m, A, K)
	a = m.M
	m.Env.PyObject_GC_Track(m, A)
	a = m.M
	d = A
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	aI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aI {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aI + 1
R:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ac
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aJ {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aJ + 1
S:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
T:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	f = m.Env.PyObject_VectorcallMethod(m, ch, b+56, int32(-2147483646), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if f != 0 {
		goto U
	}
	ae = 399
	af = d
t:
	aN = m.G1
	Fn8164(m, aN+67346, ae, aN+1010)
	a = m.M
	p = 0
	s = af
g:
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		H = p
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bQ {
		H = p
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bR
	if bR != 0 {
		H = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	H = p
	goto e
v:
	au = (2 - l2) & 3
	if au == 0 {
		ab = l2
		goto V
	}
	Z = l2
	aa = b + 72 + l2<<2
	av = au
W:
	b7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if b7 == 0 {
		G = Z
		goto b
	}
	aw = Z + 1
	ax = av + -1
	if ax != 0 {
		Z = aw
		aa = aa + 4
		av = ax
		goto W
	}
	ab = aw
V:
	if uint32(l2+1) < 3 {
		goto f
	}
	t = ab
	u = b + 72 + ab<<2
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if b8 == 0 {
		G = t
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if b9 != 0 {
		goto Y
	}
	G = t + 1
	goto b
L:
	b5 = m.G1
	b6 = Fn8358(m, l3, ap, b+56, b+72, l2, I, b5+67629)
	a = m.M
	if b6 < 0 {
		goto c
	}
	goto v
p:
	if l2 != 2 {
		goto N
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	goto f
q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ar + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	b0 = m.G1
	b1 = Fn8358(m, l3, ap, b+56, b+72, l2, I, b0+67629)
	a = m.M
	if b1 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
M:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aq + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	goto q
Y:
	ca = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ca == 0 {
		goto O
	}
	cb = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cb == 0 {
		goto P
	}
	ay = t + 4
	if ay != 2 {
		t = ay
		u = u + 16
		goto X
	}
	goto f
U:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aO + 1
ad:
	aP = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	h = m.Env.PyObject_VectorcallMethod(m, cj, b+56, int32(-2147483646), int32(0))
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if h != 0 {
		goto ae
	}
	am = 400
x:
	bK = m.G1
	Fn8164(m, bK+67346, am, bK+1010)
	a = m.M
	F = 0
h:
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	an = cN
	O = F
af:
	if 1073741823 < an {
		p = O
		s = d
		goto g
	}
	bL = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bL
	if bL != 0 {
		p = O
		s = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = O
	s = d
	goto g
r:
	ce = *(*int32)(unsafe.Add(a, uint32(K)+152))
	aD = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, K, 0)
	a = m.M
	if aD != 0 {
		d = aD
		goto Q
	}
	aE = 398
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		ae = aE
		af = aF
		goto t
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	ae = aE
	af = aH
	goto t
ae:
	ck = m.G26
	if h == ck {
		goto y
	}
	cl = m.G14
	if h == cl {
		goto y
	}
	cm = m.G5
	if h != cm {
		goto ag
	}
y:
	cn = m.G26
	aU = base.B2i32(h == cn)
ah:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if aU != 0 {
		goto ai
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if aX <= 1073741823 {
		goto aj
	}
	p = f
	s = d
	goto g
a:
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bB {
		goto A
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bC
	if bC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	if j == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if i == 0 {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto l
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	if bG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	bJ = m.G1
	Fn8164(m, bJ+67346, r, bJ+1010)
	a = m.M
	F = 0
	goto h
n:
	bA = 0
	l = aj
	i = bA
	j = bA
	k = ak
	r = al
	goto a
ag:
	aS = 0
	aT = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aS <= aT {
		aU = aT
		goto ah
	}
	aj = h
	ak = aS
	al = 400
	goto n
ai:
	aZ = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[228])))
	ag = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[229])))
	cp = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, co, ag, cp)
	a = m.M
	if B == 0 {
		goto ak
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		c = B
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a0 + 1
	c = B
B:
	x = 0
	C = 402
	e = m.Env.PyList_New(m, int32(1))
	a = m.M
	if e == x {
		aj = c
		ak = x
		al = C
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a3 + 1
al:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(ct))) = f
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cu = m.G9
	cv = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[226])))
	if a4 == cu {
		goto am
	}
	cw = m.G10
	if a4 != cw {
		goto an
	}
am:
	cx = Fn8390(m, ah, a5)
	a = m.M
	g = cx
ao:
	if g != 0 {
		goto ap
	}
	l = c
	i = 0
	j = e
	k = x
	r = C
	goto a
aj:
	aY = aX + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	an = aY
	O = f
	goto af
ak:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto C
	}
	cq = m.G20
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, a1, cr)
	a = m.M
	if cs != 0 {
		goto aq
	}
	am = 402
	goto x
C:
	a2 = Fn8167(m, ag)
	a = m.M
	if a2 != 0 {
		c = a2
		goto B
	}
	am = 402
	goto x
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
an:
	cy = m.Env.PyObject_GetItem(m, ah, a5)
	a = m.M
	g = cy
	goto ao
ap:
	a6 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[230])))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[231])))
	if a7 < 1 {
		goto D
	}
	cz = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if cz != 32 {
		goto D
	}
	a8 = m.G1
	a9 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[231]))) = a9
	q = *(*int32)(unsafe.Add(a, uint32(a8+980436+a9<<2)+2904))
	U = 0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(q))) = U
	cA = m.Env.PyObject_Init(m, q, L)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	n = q
ar:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = be + 1
as:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bf + 1
at:
	cC = m.G2
	D = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[232])))
	cE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[233])))
	cF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[234])))
	cG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[235])))
	cH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[236])))
	y = Fn8381(m, cD, cC+4688, cE, n, cF, cG, cH)
	a = m.M
	if y == 0 {
		E = n
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto E
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	bk = 0
	cI = m.Env.PyList_Extend(m, e, y)
	a = m.M
	if !(bk <= cI) {
		l = c
		i = bk
		j = e
		k = y
		r = C
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	o = m.Env.PyList_AsTuple(m, e)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	ai = 0
	if o == ai {
		aj = c
		ak = ai
		al = C
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+52))
	bu = *(*int32)(unsafe.Add(a, uint32(bs)+56))
	if bu == 0 {
		goto I
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if bv == 0 {
		goto I
	}
	cJ = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, o)
	a = m.M
	z = cJ
J:
	if z != 0 {
		goto au
	}
	l = c
	i = 0
	j = o
	k = ai
	r = C
	goto a
o:
	N = 402
	bl = m.G1
	Fn8164(m, bl+36382, N, bl+1010)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		l = c
		i = g
		j = e
		k = x
		r = N
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		l = c
		i = g
		j = e
		k = x
		r = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	l = c
	i = g
	j = e
	k = x
	r = N
	goto a
D:
	cB = *(*int32)(unsafe.Add(a, uint32(L)+152))
	ba = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, L, 0)
	a = m.M
	if ba != 0 {
		n = ba
		goto ar
	}
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		E = bb
		goto o
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	E = bd
	goto o
I:
	if bt == 0 {
		goto av
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if cK != 0 {
		cL = Fn8437(m, c, o)
		a = m.M
		z = cL
		goto J
	}
av:
	cM = Fn8438(m, c, o)
	a = m.M
	z = cM
	goto J
au:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto K
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		F = z
		goto h
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		F = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	F = z
	goto h
}
func Fn8718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bR = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	cR = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[238])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 51603
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 29282
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, O+106922, b)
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
	Fn8618(m, bP+51593, 23, bP+1614)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 51603
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 29282
	cO = m.G16
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, X+106922, b+32)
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
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[239])))
	al = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[240])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[241])))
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
	cg = m.G27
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
	Fn8723(m, r, i, h, j)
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
	Fn8618(m, bA+51593, F, bA+1614)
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
	bY = Fn8719(m, l3, aw, b+64, b+80, l2, N, bX+51603)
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
	bT = Fn8719(m, l3, aw, b+64, b+80, l2, N, bS+51603)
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
	Fn8723(m, r, i, h, j)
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
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[242])))
	bo = Fn8725(m, g, cE)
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
	ct = m.G27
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
	Fn8723(m, r, i, h, j)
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
	Fn8618(m, an+51593, 32, an+1614)
	a = m.M
	Fn8722(m, r, b+64, b+92, b+88)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[243])))
	aR = Fn8602(m, cm)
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
	cl = Fn8721(m, g)
	a = m.M
	Q = cl
	goto G
y:
	Fn8589(m, aQ)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	ci = m.G34
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = Fn8720(m, r, cj)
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
	ca = m.G20
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aL, cb)
	a = m.M
	if cc == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aM = Fn8614(m, al)
	a = m.M
	if aM != 0 {
		t = aM
		goto x
	}
aw:
	aQ = 0
	goto y
au:
	Fn8589(m, aS)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	cn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8589(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	co = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn8589(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	Fn8723(m, r, i, h, j)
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
	cz = Fn8724(m, d, c, 0)
	a = m.M
	k = cz
	goto d
I:
	cx = m.G27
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
	bq = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[241])))
	if e == bq {
		goto az
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cG = m.G27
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
	au = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[244])))
	bt = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bt {
		S = au
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bt + 1
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[244])))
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
	cJ = m.G25
	if br == cJ {
		cS = *(*float64)(unsafe.Add(a, uint32(e)+8))
		at = base.F64_eq(cS, float64(-1))
		goto L
	}
	cK = m.Env.PyObject_RichCompare(m, e, bq, int32(2))
	a = m.M
	bs = Fn8726(m, cK)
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
func Fn9126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, bQ, b, bR, ae, af, av, ag, bS, bT, q, Q, bU, bV, bW, R int32
	var aw, i, ah, ax, bX, k, bY, ay, bZ, az, b0, S, b1, b2, b3, aA int32
	var aB, b4, e, b5, aC, b6, aD, b7, b8, c, b9, aE, ca, aF, cb, cc int32
	var r, F, ai, aG, aH, d, cd, aI, ce, aJ, cf, y, aK, cg, ch, ci int32
	var cj, ck, cl, aL, cm, aM, cn, co, z, aN, aO, T, aj, cp, cq, cr int32
	var aP, aQ, cs, ct, s, aR, aS, aT, aU, ak, cu, aV, aW, cv, aX, cw int32
	var aY, cx, cy, n, aZ, U, a0, cz, a1, a2, o, cA, cB, a3, a4, a5 int32
	var a6, al, am, a7, a8, t, a9, cC, G, cD, cE, cF, cG, cH, A, ba int32
	var bb, bc, bd, cI, H, be, bf, bg, bh, bi, bj, an, cJ, bk, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, V, j, ao, cV, bl, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, W, l, bm, c7, c8, p, ap int32
	var c9, da, db, bn, dc, dd, de, bo, aq, ar, as, at, bp, X, bq, br int32
	var bs, bt, bu, bv, u, B, C, D, E, bw, bx, Y, Z, aa, ab, by int32
	var bz, I, J, K, L, N, O, bA, bB, bC, bD, f, g, h, bE, v int32
	var w, x, bF, bG, bH, bI, bJ, bK, bL, bM, ac, bN, bO, bP, P int32
	var df, ad int64
	_, _, _, _, _ = bW, b3, cf, ck, cA
	au = 0
	bQ = m.G0
	b = bQ - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	bR = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = df
	if l3 == au {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto b
	}
	if ae == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S + 37399
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S + 107542
	b1 = m.G16
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, S+106922, b+16)
	a = m.M
b:
	bP = m.G1
	Fn8894(m, bP+37389, 359, bP+1770)
	a = m.M
	P = 0
c:
	m.G0 = b + 112
	return P
n:
	if e != 0 {
		goto J
	}
	bC = 361
K:
	bD = 0
	f = bD
	g = bC
	h = bD
a:
	bE = m.G1
	Fn8894(m, bE+37389, g, bE+1770)
	a = m.M
	v = f
	w = 0
	x = h
e:
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if e == 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if v == 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bJ {
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bK
	if bK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	if x == 0 {
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto h
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bM
	if bM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		P = w
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bN {
		P = w
		goto c
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bO
	if bO != 0 {
		P = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	P = w
	goto c
L:
	b4 = m.Env.PyObject_GetAttr(m, k, ay)
	a = m.M
	e = b4
	goto n
M:
	if q == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
i:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ax {
		k = ah
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ax + 1
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = bX
N:
	bY = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[246])))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if az == 0 {
		goto L
	}
	b0 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, k, ay)
	a = m.M
	e = b0
	goto n
l:
	if l2 != 1 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aw {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aw + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	i = R
	goto i
m:
	ag = 0
	bS = m.G1
	bT = Fn9055(m, l3, l1+l2<<2, b+80, ag, b+76, l2, ae, bS+37399, ag)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bT < ag {
		goto M
	}
	if l2 != 0 {
		i = q
		goto i
	}
	if q != 0 {
		i = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 37399
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q + 107542
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, Q+106922, b+48)
	a = m.M
	goto b
H:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < av {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = av + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	goto m
J:
	b5 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[247])))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aD == 0 {
		goto Q
	}
	b7 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, k, aC)
	a = m.M
	c = b7
R:
	if c != 0 {
		goto S
	}
	bC = 362
	goto K
Q:
	b8 = m.Env.PyObject_GetAttr(m, k, aC)
	a = m.M
	c = b8
	goto R
S:
	b9 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[248])))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aF == 0 {
		goto T
	}
	cb = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, i, aE)
	a = m.M
	r = cb
U:
	if r != 0 {
		goto V
	}
	f = c
	g = 363
	h = 0
	goto a
T:
	cc = m.Env.PyObject_GetAttr(m, i, aE)
	a = m.M
	r = cc
	goto U
V:
	F = m.Env.PyObject_Repr(m, r)
	a = m.M
	if F != 0 {
		goto W
	}
	ai = 0
	u = r
	B = ai
	C = 363
	D = ai
	E = ai
d:
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto p
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	if E == 0 {
		I = B
		J = C
		K = D
		goto j
	}
	Y = B
	Z = C
	aa = D
	ab = E
X:
	by = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < by {
		I = Y
		J = Z
		K = aa
		goto j
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bz
	if bz != 0 {
		I = Y
		J = Z
		K = aa
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	I = Y
	J = Z
	K = aa
j:
	if I == 0 {
		f = c
		g = J
		h = K
		goto a
	}
	L = I
	N = J
	O = K
q:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		f = c
		g = N
		h = O
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		f = c
		g = N
		h = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	f = c
	g = N
	h = O
	goto a
W:
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d == 0 {
		goto Y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cd))) = F
	aI = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[249])))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[250])))
	cf = m.Env.PyObject_GetOptionalAttr(m, ce, aJ, b+80)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y != 0 {
		goto Z
	}
	aK = 364
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg != 0 {
		f = c
		g = aK
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	ch = m.G1
	ci = m.G17
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, ch+77923, b)
	a = m.M
	f = c
	g = aK
	h = d
	goto a
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bi {
		goto s
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	if bj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cJ = m.G33
	if an != cJ {
		goto ab
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		j = e
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bk + 1
	j = e
t:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = m.G33
	if ao != cV {
		goto ac
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		l = c
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bl + 1
	l = c
u:
	bm = 366
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[254])))
	p = m.Env.PyUnicode_Join(m, c8, d)
	a = m.M
	if p == 0 {
		u = l
		B = j
		C = bm
		D = d
		E = ak
		goto d
	}
	ap = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = da
	db = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	bn = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	dc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	de = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aq = 25
	ar = 31
	as = 2
	at = 7
	bp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	X = Fn9109(m, b+80, 6, dc+dd+de+3, bo<<(uint(aq)%32)>>(uint(ar)%32)+int32(uint32(bo)>>(uint(as)%32))&at|(bn<<(uint(aq)%32)>>(uint(ar)%32)+int32(uint32(bn)>>(uint(as)%32))&at)|(bp<<(uint(aq)%32)>>(uint(ar)%32)+int32(uint32(bp)>>(uint(as)%32))&at))
	a = m.M
	if X != 0 {
		goto ad
	}
	u = l
	B = j
	C = bm
	D = d
	E = p
	goto d
k:
	be = 365
	bf = m.G1
	Fn8894(m, bf+35253, be, bf+1770)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	u = n
	B = 0
	C = be
	D = d
	E = ak
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a9 + 1
ae:
	cC = m.G2
	G = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[258])))
	cE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[259])))
	cF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[260])))
	cG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[261])))
	cH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[262])))
	A = Fn9128(m, cD, cC+5084, cE, t, cF, cG, cH)
	a = m.M
	if A == 0 {
		H = t
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto x
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	cI = m.Env.PyList_Extend(m, d, A)
	a = m.M
	if cI != -1 {
		goto aa
	}
	L = A
	N = 365
	O = d
	goto q
Y:
	al = 363
	am = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		f = c
		g = al
		h = am
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		f = c
		g = al
		h = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	f = c
	g = al
	h = am
	goto a
Z:
	cl = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[251])))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aM == 0 {
		goto af
	}
	cn = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, i, aL)
	a = m.M
	z = cn
ag:
	if z != 0 {
		goto ah
	}
	Y = 0
	Z = 364
	aa = d
	ab = y
	goto X
af:
	co = m.Env.PyObject_GetAttr(m, i, aL)
	a = m.M
	z = co
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aN = b + 84
	aO = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[252])))
	aj = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[253])))
	if aj != cp {
		goto ai
	}
	aP = 24
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(T+aP)))
	if aQ == 0 {
		goto z
	}
	cs = m.T0[aQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, T, aN, -2147483646, 0)
	a = m.M
	s = cs
ak:
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	if s != 0 {
		goto al
	}
	f = c
	g = 364
	h = d
	goto a
z:
	ct = m.Env.PyObject_VectorcallDict(m, T, aN, int32(-2147483646), int32(0))
	a = m.M
	s = ct
	goto ak
ai:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+85)))
	if cq&8 == 0 {
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	aP = cr
	goto aj
al:
	ak = 0
	cu = m.Env.PyList_Extend(m, d, s)
	a = m.M
	if cu == -1 {
		u = s
		B = 0
		C = 364
		D = d
		E = ak
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto C
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	cv = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[263])))
	cw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aY == 0 {
		goto am
	}
	cx = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, i, aX)
	a = m.M
	n = cx
an:
	if n != 0 {
		goto ao
	}
	f = c
	g = 365
	h = d
	goto a
am:
	cy = m.Env.PyObject_GetAttr(m, i, aX)
	a = m.M
	n = cy
	goto an
ao:
	aZ = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[264])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[265])))
	if a0 < 1 {
		goto ap
	}
	cz = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if cz == 36 {
		a1 = m.G1
		a2 = a0 + -1
		*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[265]))) = a2
		o = *(*int32)(unsafe.Add(a, uint32(a1+986484+a2<<2)+2616))
		*(*int32)(unsafe.Add(a, uint32(o)+32)) = 0
		ad = 0
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = ad
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = ad
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = ad
		*(*int64)(unsafe.Add(a, uint32(o))) = ad
		cA = m.Env.PyObject_Init(m, o, U)
		a = m.M
		m.Env.PyObject_GC_Track(m, o)
		a = m.M
		t = o
		goto w
	}
ap:
	cB = *(*int32)(unsafe.Add(a, uint32(U)+152))
	a3 = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, U, 0)
	a = m.M
	if a3 != 0 {
		t = a3
		goto w
	}
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		H = a4
		goto k
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	H = a6
	goto k
ab:
	cK = m.G27
	if an != cK {
		goto aq
	}
	cL = m.G27
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+44))
	cN = m.T0[cM].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	V = cN
D:
	if V != 0 {
		j = V
		goto t
	}
	f = c
	g = 366
	h = d
	goto a
aq:
	cO = m.G25
	if an == cO {
		cP = m.G25
		cQ = *(*int32)(unsafe.Add(a, uint32(cP)+44))
		cR = m.T0[cQ].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		V = cR
		goto D
	}
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[266])))
	cU = m.Env.PyObject_Format(m, e, cT)
	a = m.M
	V = cU
	goto D
ac:
	cW = m.G27
	if ao != cW {
		goto ar
	}
	cX = m.G27
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+44))
	cZ = m.T0[cY].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	W = cZ
E:
	if W != 0 {
		l = W
		goto u
	}
	L = j
	N = 366
	O = d
	goto q
ar:
	c0 = m.G25
	if ao == c0 {
		c1 = m.G25
		c2 = *(*int32)(unsafe.Add(a, uint32(c1)+44))
		c3 = m.T0[c2].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		W = c3
		goto E
	}
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[266])))
	c6 = m.Env.PyObject_Format(m, c, c5)
	a = m.M
	W = c6
	goto E
ad:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bs {
		goto G
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	if bt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(bu <= 1073741823) {
		v = c
		w = X
		x = d
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		v = c
		w = X
		x = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	v = c
	w = X
	x = d
	goto e
}
func Fn9140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bo, b, bp, S, T, ai, U, bq, br, h, D, bs, bt, bu, E int32
	var aj, n, ak, bv, V, bw, al, am, W, bx, f, X, F, Y, an, ao int32
	var ap, aq, c, p, G, q, Z, r, by, bz, bA, bB, ar, bC, bD, as int32
	var g, at, bE, H, bF, s, au, av, bG, bH, bI, bJ, bK, bL, aw, i int32
	var ax, ay, az, aA, aB, bM, aC, bN, aD, bO, aE, bP, bQ, bR, bS, bT int32
	var t, aF, aG, aH, bU, u, aI, aJ, aa, ab, d, aK, bV, I, bW, v int32
	var aL, aM, bX, bY, bZ, b0, b1, b2, aN, aO, b3, b4, b5, b6, b7, j int32
	var aP, aQ, aR, b8, ac, b9, ca, cb, aS, cc, cd, w, aT, aU, aV, ce int32
	var ad, cf, x, aW, aX, cg, ch, ci, aY, e, cj, ck, ae, af, aZ, a0 int32
	var a1, a2, o, y, a3, a4, z, a5, a6, a7, a8, a9, ba, cl, ag, J int32
	var bb, A, K, L, N, bc, bd, k, l, be, O, B, P, bf, bg, bh int32
	var bi, Q, bj, bk, bl, bm, R, cm, cn, co, bn, C int32
	var cp int64
	_, _, _, _, _, _ = bu, bL, bT, b2, b7, co
	ah = 0
	bo = m.G0
	b = bo - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	bp = m.G1
	cp = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cp
	if l3 == ah {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto a
	}
	if S == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 75058
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 107542
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, R+106922, b+32)
	a = m.M
a:
	bn = m.G1
	Fn8894(m, bn+75048, 505, bn+1770)
	a = m.M
	C = 0
d:
	m.G0 = b + 96
	return C
H:
	if h == 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
I:
	bv = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < V {
		am = V
		goto J
	}
	bw = m.G5
	al = V + 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = al
	am = al
J:
	W = m.G5
	if n == W {
		ag = am
		J = W
		bb = W
		goto m
	}
	bx = m.G5
	X = n
	Y = bx
	f = X
	F = Y
K:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = an + 1
L:
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ap
	if ap != 0 {
		goto n
	}
	aq = 0
M:
	p = f
	q = F
	r = aq
	c = p
	G = q
	Z = r
o:
	switch Z {
	case 0:
		goto N
	default:
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[268])))
	bA = m.Env.PyObject_GetOptionalAttr(m, c, bz, b+88)
	a = m.M
	if bA != 0 {
		goto O
	}
	bB = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ar {
		goto P
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ar + 1
P:
	bD = m.G5
	g = bD
Q:
	at = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[269])))
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[270])))
	bF = *(*int32)(unsafe.Add(a, uint32(H)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bE, H, bF)
	a = m.M
	if s == 0 {
		goto R
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		i = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	i = s
p:
	ax = m.Env.PyObject_IsInstance(m, g, i)
	a = m.M
	if ax == -1 {
		t = i
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if ax == 0 {
		goto S
	}
	bM = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[268])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aD == 0 {
		goto T
	}
	bO = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	u = bO
U:
	if u != 0 {
		goto V
	}
	k = c
	l = 510
b:
	be = m.G1
	Fn8894(m, be+75048, l, be+1770)
	a = m.M
	O = k
	B = 0
	P = f
W:
	bf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bg
	if bg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bh {
		goto t
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
t:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == 0 {
		C = B
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bj {
		C = B
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bk
	if bk != 0 {
		C = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	C = B
	goto d
k:
	if l2 != 1 {
		goto G
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aj + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	n = E
	goto f
l:
	U = 0
	bq = m.G1
	br = Fn9055(m, l3, l1+l2<<2, b+88, U, b+84, l2, S, bq+75058, U)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if br < U {
		goto H
	}
	if l2 != 0 {
		n = h
		goto f
	}
	if h != 0 {
		n = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D + 75058
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D + 107542
	bs = m.G16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, D+106922, b+64)
	a = m.M
	goto a
F:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto l
u:
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bc {
		k = K
		l = N
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bd
	if bd != 0 {
		k = K
		l = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	k = K
	l = N
	goto b
c:
	k = d
	l = A
	goto b
g:
	A = 513
	goto c
m:
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
Z:
	O = J
	B = J
	P = bb
	goto W
n:
	aq = 1
	goto M
aa:
	p = u
	q = c
	r = 0
	c = p
	G = q
	Z = r
	goto o
S:
	d = c
h:
	aK = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[269])))
	I = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[270])))
	bW = *(*int32)(unsafe.Add(a, uint32(I)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bV, I, bW)
	a = m.M
	if v == 0 {
		goto ab
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		j = v
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aL + 1
	j = v
v:
	aP = m.Env.PyObject_IsInstance(m, d, j)
	a = m.M
	if aP != -1 {
		goto ac
	}
	K = d
	L = j
	N = 511
	goto u
i:
	p = aa
	q = ab
	r = 1
	c = p
	G = q
	Z = r
	goto o
N:
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	aa = c
	ab = G
	goto i
T:
	bU = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	u = bU
	goto U
e:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aH = 509
	if t == 0 {
		k = c
		l = aH
		goto b
	}
	K = c
	L = t
	N = aH
	goto u
ad:
	aE = 0
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP != 0 {
		t = aE
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	bQ = m.G1
	bR = m.G17
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, bQ+77923, b)
	a = m.M
	t = aE
	goto e
R:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto x
	}
	bG = m.G20
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, av, bH)
	a = m.M
	if bI != 0 {
		goto ae
	}
	t = 0
	goto e
af:
	k = c
	l = 509
	goto b
O:
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if as == 0 {
		goto af
	}
	g = as
	goto Q
x:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[249])))
	bL = m.Env.PyObject_GetOptionalAttr(m, bK, H, b+88)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw == 0 {
		goto ad
	}
	i = aw
	goto p
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
V:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		aa = u
		ab = c
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ == 0 {
		goto aa
	}
	aa = u
	ab = c
	goto i
ag:
	aV = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[269])))
	ad = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[271])))
	cf = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ce, ad, cf)
	a = m.M
	if x == 0 {
		goto ah
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		e = x
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aW + 1
	e = x
y:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = m.G32
	if cj == ck {
		goto ai
	}
	o = 0
	y = e
	a3 = -2147483647
	a4 = b + 92
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	z = Fn8882(m, y, a4, a3)
	a = m.M
	if o == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if z == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if z != f {
		X = z
		Y = f
		f = X
		F = Y
		goto K
	}
	cl = *(*int32)(unsafe.Add(a, uint32(z)))
	ag = cl
	J = z
	bb = f
	goto m
ab:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto B
	}
	bX = m.G20
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aM, bY)
	a = m.M
	if bZ != 0 {
		goto ak
	}
	A = 511
	goto c
B:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[249])))
	b2 = m.Env.PyObject_GetOptionalAttr(m, b1, I, b+88)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aN != 0 {
		j = aN
		goto v
	}
	aO = 511
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 != 0 {
		A = aO
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	b4 = m.G1
	b5 = m.G17
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, b4+77923, b+16)
	a = m.M
	A = aO
	goto c
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if aP == 0 {
		goto ag
	}
	b8 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[248])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+87)))
	if ca&16 == 0 {
		goto D
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aS == 0 {
		goto D
	}
	cc = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, d, ac)
	a = m.M
	w = cc
al:
	if w != 0 {
		goto am
	}
	A = 512
	goto c
D:
	cd = m.Env.PyObject_GetAttr(m, d, ac)
	a = m.M
	w = cd
	goto al
am:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		d = w
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		d = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	d = w
	goto h
ah:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto an
	}
	cg = m.G20
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aX, ch)
	a = m.M
	if ci == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aY = Fn8892(m, ad)
	a = m.M
	if aY == 0 {
		goto g
	}
	e = aY
	goto y
ai:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aZ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aZ + 1
ao:
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a0 + 1
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	o = af
	y = ae
	a3 = 2
	a4 = b + 88
	goto aj
}
func Fn10208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cN = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[272])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 65210
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E + 107542
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, E+106922, c)
	a = m.M
b:
	bI = m.G1
	Fn10062(m, bI+65185, 420, bI+1036)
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
	Fn10062(m, bB+65185, h, bB+1036)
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
	ac = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[273])))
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
	bM = Fn10163(m, l3, l1+l2<<2, c+56, P, c+52, l2, N, bL+65210, P)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C + 65210
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C + 107542
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, C+106922, c+32)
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
	bX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[275])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[276])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[277])))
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
	b9 = m.G26
	if b == b9 {
		goto s
	}
	ca = m.G14
	if b == ca {
		goto s
	}
	cb = m.G5
	if b != cb {
		goto W
	}
s:
	cc = m.G26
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
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[278])))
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
	by = m.G14
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < bz {
		o = b
		p = bx
		q = by
		goto c
	}
	bA = m.G14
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
	X = m.G26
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
	b4 = m.G27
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
	b6 = m.G25
	if ar == b6 {
		cO = *(*float64)(unsafe.Add(a, uint32(i)+8))
		y = base.F64_eq(cO, float64(11))
		goto f
	}
	as = 0
	b7 = m.Env.PyObject_RichCompare(m, i, aq, int32(2))
	a = m.M
	at = Fn10182(m, b7)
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
	ay = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[273])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[275])))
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
	cj = m.G26
	if n == cj {
		goto x
	}
	ck = m.G14
	if n == ck {
		goto x
	}
	cl = m.G5
	if n != cl {
		goto ah
	}
x:
	cm = m.G26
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
	S = m.G14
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
	cn = m.G26
	if b == cn {
		goto z
	}
	co = m.G14
	if b == co {
		goto z
	}
	cp = m.G5
	if b != cp {
		goto ak
	}
z:
	cq = m.G26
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
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[278])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[273])))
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
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[279])))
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
	U = m.G14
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
	cz = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[275])))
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
	cB = m.G26
	if d == cB {
		goto D
	}
	cC = m.G14
	if d == cC {
		goto D
	}
	cD = m.G5
	if d != cD {
		goto at
	}
D:
	cE = m.G26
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
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[278])))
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
	bj = m.G26
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		o = b
		p = d
		q = bj
		goto c
	}
	bl = m.G26
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	o = b
	p = d
	q = bl
	goto c
aw:
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[279])))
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
	bg = m.G14
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
		o = b
		p = d
		q = bg
		goto c
	}
	bi = m.G14
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh + 1
	o = b
	p = d
	q = bi
	goto c
Z:
	bq = 0
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[281])))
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
func Fn10489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cT = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[283])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 92453
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 29282
	ca = m.G16
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, F+106922, b+48)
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
	Fn10343(m, b6+92395, 523, b6+2132)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T + 92453
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T + 29282
	cQ = m.G16
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, T+106922, b+80)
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
	ck = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[284])))
	ai = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[285])))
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
	Fn10343(m, bP+92395, l, bP+2132)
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
	ce = Fn10435(m, l3, aq, b+128, b+112, l2, E, cd+92453)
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
	b9 = Fn10435(m, l3, aq, b+128, b+112, l2, E, b8+92453)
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
	cm = m.G20
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aD, cn)
	a = m.M
	if co == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aE = Fn10336(m, ai)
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
	cp = m.G9
	aI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aI {
		goto aj
	}
	cq = m.G9
	*(*int32)(unsafe.Add(a, uint32(cq))) = aI + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[286])))
	aJ = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = 0
	G = m.Env.PyObject_VectorcallMethod(m, cs, b+128, int32(-2147483644), aK)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aL {
		goto z
	}
	ct = m.G9
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = aM
	if aM != 0 {
		goto z
	}
	cu = m.G9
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
	cM = Fn10455(m)
	a = m.M
	if cM != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	by = m.G1
	if f != 0 {
		goto am
	}
	bz = 29282
an:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + bz
	cN = m.G34
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, by+55781, b+32)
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
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[287])))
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
	cx = m.G13
	if aU == cx {
		goto aq
	}
	cy = m.G11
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
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[288])))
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
	cB = m.G34
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, cA+107006, b)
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
	a3 = 29282
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2 + a3
	cE = m.G34
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, a2+55781, b+16)
	a = m.M
	j = c
	k = a1
	goto g
az:
	a3 = 107542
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
	cJ = Fn10450(m, cI, 2)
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
	bz = 107542
	goto an
}
func Fn11065(m *base.Module, l0 int32, l1 int32) int32 {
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
	cO = m.G26
	if l1 == cO {
		goto n
	}
	cP = m.G14
	if l1 == cP {
		goto n
	}
	cQ = m.G5
	if l1 != cQ {
		goto X
	}
n:
	cR = m.G26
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
	cW = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[291])))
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
	Fn10774(m, cA+43219, v, cA+3421)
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
	an = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[289])))
	aX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aX {
		aY = an
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aX + 1
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[289])))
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
	cY = m.G13
	if a4 == cY {
		goto ae
	}
	cZ = m.G11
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
	df = m.G26
	if e == df {
		goto y
	}
	dg = m.G14
	if e == dg {
		goto y
	}
	dh = m.G5
	if e != dh {
		goto ai
	}
y:
	di = m.G26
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
	*(*int32)(unsafe.Add(a, uint32(c))) = bI + 48359
	dD = m.G17
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, bI+67918, c)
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
	dY = Fn10971(m)
	a = m.M
	if dY != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aC
	dZ = m.G1
	d0 = m.G34
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, dZ+55781, c+48)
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
	aC = c9 + 29282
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
	c3 = m.G34
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, c2+107006, c+16)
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
	be = 29282
av:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bd + be
	c6 = m.G34
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, bd+55781, c+32)
	a = m.M
	aO = bc
	aP = as
	goto j
au:
	be = 107542
	goto av
ap:
	db = m.G1
	q = m.T0[R].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if q == 0 {
		aC = db + 107542
		X = 0
		aD = 1
		goto l
	}
	dc = m.G1
	F = m.T0[R].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if F == 0 {
		aC = dc + 29282
		X = q
		aD = 2
		goto l
	}
	dd = m.T0[R].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	de = Fn10970(m, dd, 3)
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
	dj = m.G26
	if b == dj {
		goto N
	}
	dk = m.G14
	if b == dk {
		goto N
	}
	dl = m.G5
	if b != dl {
		goto aw
	}
N:
	dm = m.G26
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
	dn = m.G33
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
	dz = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dA
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = k
	dB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bC = 2
	bD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	T = Fn11007(m, c+68, 3, dB+bC, bD<<25>>31+int32(uint32(bD)>>(uint(bC)%32))&7)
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
	do = m.G27
	if av != do {
		goto aB
	}
	dp = m.G27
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
	ds = m.G25
	if av == ds {
		dt = m.G25
		du = *(*int32)(unsafe.Add(a, uint32(dt)+44))
		dv = m.T0[du].(func(*base.Module, int32) int32)(m, b)
		a = m.M
		S = dv
		goto P
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[294])))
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
	aw = Fn11066(m, e)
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
	U = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[295])))
	ax = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[296])))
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
	dN = m.G11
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
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[297])))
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
	az = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[289])))
	b3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b3 {
		G = az
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b3 + 1
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[289])))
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
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[298])))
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
func Fn11778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cE = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[300])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 12403
	b5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Q
	}
	aC = l + 7868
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
	aE = l + 29282
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	b6 = m.G16
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, l+106922, b)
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
	Fn11709(m, aJ+12367, 97, aJ+934)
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
	Fn11709(m, bK+12367, 98, bK+934)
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
	Fn11709(m, bA+12367, 98, bA+934)
	a = m.M
	k = 0
	goto a
o:
	cc = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[305])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[303])))
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[304])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[306])))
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
	i = Fn11706(m, s, a2, a3)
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
	cr = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[303])))
	af = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[304])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[307])))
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
	d = Fn11706(m, u, bk, bl)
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
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[308])))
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
	Fn11709(m, bx+12367, 99, bx+934)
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
	b9 = m.G20
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aK, ca)
	a = m.M
	if cb == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aL = Fn11715(m, ab)
	a = m.M
	if aL == 0 {
		goto n
	}
	e = aL
	goto o
e:
	aA = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b3 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[303])))
	ab = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[304])))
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
	bT = Fn11749(m, l3, l1+l2<<2, b+64, b+80, l2, R, bS+12403)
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
	z = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[301])))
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
	A = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[302])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 12403
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 107542
	bX = m.G16
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, B+106922, b+32)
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
	F = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[301])))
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
	G = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[302])))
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
	aC = l + 8549
	goto R
S:
	aD = 1
	goto T
U:
	aE = l + 107542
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
	ci = m.G20
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aS, cj)
	a = m.M
	if ck == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	aT = Fn11715(m, ac)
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
	ct = m.G20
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
	bb = Fn11715(m, af)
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
func Fn12201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, Z, bI, y, aa, J, ab, K, ac, bJ, bK, L, ad, N, ae int32
	var z, bL, bM, bN, bO, bP, af, O, P, ag, bQ, ah, ai, Q, n, o int32
	var bR, bS, bT, bU, aj, c, e, ak, al, am, bV, bW, A, an, ao, ap int32
	var aq, bX, ar, bY, as, bZ, b0, at, au, av, aw, ax, ay, b1, b2, B int32
	var az, aA, aB, aC, b3, aD, b4, b5, b6, aE, h, aF, b7, aG, b8, b9 int32
	var aH, ca, aI, cb, cc, aJ, aK, aL, aM, aN, aO, aP, cd, aQ, aR, d int32
	var R, ce, aS, cf, aT, cg, aU, r, ch, ci, g, cj, S, C, ck, cl int32
	var cm, aV, p, cn, co, s, q, aW, aX, aY, aZ, a0, a1, a2, cp, cq int32
	var T, U, a3, a4, a5, a6, a7, t, V, a8, u, a9, ba, bb, bc, W int32
	var bd, be, bf, cr, cs, i, bg, bh, j, bi, ct, bj, cu, bk, cv, cw int32
	var bl, bm, bn, bo, bp, bq, D, br, X, bs, bt, bu, Y, k, l, bv int32
	var bw, v, bx, f, E, by, bz, F, bA, bB, w, G, cx, cy, cz, H int32
	var bC, bD, I, bE, bF, bG, x int32
	var cA int64
	_, _ = bN, cz
	bH = m.G0
	b = bH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	cA = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cA
	if l3 == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
		goto m
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto n
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 29282
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, z+106922, b)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bG = m.G1
	Fn11831(m, bG+83999, 1269, bG+1278)
	a = m.M
	x = 0
g:
	m.G0 = b + 80
	return x
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29282
	cx = m.G16
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, G+106922, b+32)
	a = m.M
	goto e
K:
	w = n + 2
	goto c
L:
	w = n + 3
	goto c
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+84))
	if al&16777216 == 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	A = m.Env.PyObject_VectorcallMethod(m, bW, b+64, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if A != 0 {
		goto O
	}
	v = 1287
i:
	bx = m.G1
	Fn11831(m, bx+83999, v, bx+1278)
	a = m.M
	f = 0
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		x = f
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		x = f
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		x = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = f
	goto g
p:
	af = (2 - l2) & 3
	if af == 0 {
		Q = l2
		goto P
	}
	O = l2
	P = b + 56 + l2<<2
	ag = af
Q:
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if bQ == 0 {
		w = O
		goto c
	}
	ah = O + 1
	ai = ag + -1
	if ai != 0 {
		O = ah
		P = P + 4
		ag = ai
		goto Q
	}
	Q = ah
P:
	if uint32(l2+1) < 3 {
		goto h
	}
	n = Q
	o = b + 56 + Q<<2
R:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if bR == 0 {
		w = n
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bS != 0 {
		goto S
	}
	w = n + 1
	goto c
H:
	bO = m.G1
	bP = Fn12017(m, l3, aa, b+64, b+56, l2, y, bO+87399)
	a = m.M
	if bP < 0 {
		goto e
	}
	goto p
m:
	if l2 != 2 {
		goto J
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto h
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	bJ = m.G1
	bK = Fn12017(m, l3, aa, b+64, b+56, l2, y, bJ+87399)
	a = m.M
	if bK < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
I:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto n
S:
	bT = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bT == 0 {
		goto K
	}
	bU = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bU == 0 {
		goto L
	}
	aj = n + 4
	if aj != 2 {
		n = aj
		o = o + 16
		goto R
	}
	goto h
M:
	if al&134217728 == 0 {
		goto X
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ay = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	B = m.Env.PyObject_VectorcallMethod(m, b2, b+64, int32(-2147483645), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if B != 0 {
		goto Z
	}
	v = 1293
	goto i
O:
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	bX = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[314])))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bY)+76))
	if as == 0 {
		goto aa
	}
	bZ = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, e)
	a = m.M
	at = bZ
ab:
	if 0 <= at {
		goto ac
	}
	v = 1288
	goto i
aa:
	b0 = m.Env.PyObject_SetAttr(m, c, ar, e)
	a = m.M
	at = b0
	goto ab
ac:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		f = au
		goto a
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	f = aw
	goto a
d:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		f = k
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = k
	goto a
s:
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	bu = m.G1
	Fn11831(m, bu+83999, br, bu+1278)
	a = m.M
	Y = 0
	if X == Y {
		f = Y
		goto a
	}
	k = Y
	l = X
	goto d
X:
	cd = m.G33
	if ak != cd {
		goto ad
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		d = e
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ + 1
	d = e
u:
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if R&28 != 4 {
		goto ae
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if R&32 == 0 {
		goto af
	}
	if R&64 != 0 {
		goto ag
	}
	aS = 28
ah:
	aT = d + aS
ai:
	cg = m.Env.Memchr(m, aT, int32(47), ce)
	a = m.M
	if cg != 0 {
		goto v
	}
aj:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, cs, b+64, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto w
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if i != 0 {
		goto al
	}
	j = 1302
b:
	bi = m.G1
	Fn11831(m, bi+83999, j, bi+1278)
	a = m.M
	k = 0
	l = d
	goto d
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	b3 = m.G27
	aD = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aD {
		goto am
	}
	b4 = m.G27
	*(*int32)(unsafe.Add(a, uint32(b4))) = aD + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[316])))
	aE = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	h = m.Env.PyObject_VectorcallMethod(m, b6, b+64, int32(-2147483646), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		goto y
	}
	b7 = m.G27
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = aG
	if aG != 0 {
		goto y
	}
	b8 = m.G27
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
y:
	if h == 0 {
		v = 1294
		goto i
	}
	b9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[314])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ca)+76))
	if aI == 0 {
		goto an
	}
	cb = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, c, aH, h)
	a = m.M
	aJ = cb
ao:
	aK = 0
	if aK <= aJ {
		goto ap
	}
	D = h
	br = 1294
	X = aK
	goto s
an:
	cc = m.Env.PyObject_SetAttr(m, c, aH, h)
	a = m.M
	aJ = cc
	goto ao
ap:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		f = aN
		goto a
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	f = aP
	goto a
ad:
	aR = m.Env.PyObject_Str(m, e)
	a = m.M
	if aR != 0 {
		d = aR
		goto u
	}
	v = 1299
	goto i
al:
	ct = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[314])))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cu)+76))
	if bk == 0 {
		goto aq
	}
	cv = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, bj, i)
	a = m.M
	bl = cv
ar:
	if 0 <= bl {
		goto as
	}
	D = i
	br = 1302
	X = d
	goto s
v:
	r = 1301
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[317])))
	g = Fn11826(m, ci)
	a = m.M
	if g == 0 {
		j = r
		goto b
	}
	cj = m.G1
	S = 0
	C = m.Env.PyObject_Repr(m, e)
	a = m.M
	if C == S {
		q = S
		goto A
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[318])))
	cl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cm = m.G33
	if cl == cm {
		p = C
		goto at
	}
	aV = Fn12018(m, C, ck)
	a = m.M
	if aV == 0 {
		q = S
		goto A
	}
	p = aV
at:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[319])))
	s = m.Env.PyUnicode_Concat(m, co, p)
	a = m.M
	if s != 0 {
		goto au
	}
	q = p
A:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if q == 0 {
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
	a0 = m.G1
	Fn11831(m, a0+83999, 1301, a0+1278)
	a = m.M
	k = 0
	l = d
	goto d
ae:
	aU = m.Env.PyUnicode_FindChar(m, d, int32(47), int32(0), int32(2147483647), int32(1))
	a = m.M
	if aU != -2 {
		goto av
	}
	j = 1300
	goto b
af:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aT = cf
	goto ai
ag:
	aS = 20
	goto ah
av:
	if aU < 0 {
		goto aj
	}
	goto v
au:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cq = m.G32
	if cp == cq {
		goto aw
	}
	a7 = b + 68
	t = g
	V = 0
	a8 = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	u = Fn11824(m, t, a7, a8)
	a = m.M
	Fn11790(m, V)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	if u == 0 {
		j = r
		goto b
	}
	W = 0
	Fn11865(m, u, W, W, W)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		j = r
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		j = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = r
	goto b
aw:
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a3 + 1
ay:
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a4 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a4 + 1
az:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	a7 = b + 64
	t = T
	V = U
	a8 = 2
	goto ax
aq:
	cw = m.Env.PyObject_SetAttr(m, c, bj, i)
	a = m.M
	bl = cw
	goto ar
as:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bo = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
		k = bo
		l = d
		goto d
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp + 1
	k = bq
	l = d
	goto d
}
func Fn12217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	cP = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[321])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 82561
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 29282
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, Q+106922, b)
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
	Fn11831(m, bO+82507, 1443, bO+1278)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 82561
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 29282
	cM = m.G16
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, Z+106922, b+32)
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
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[322])))
	aj = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[323])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[324])))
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
	e = Fn11824(m, G, aP, aQ)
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
	H = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[325])))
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
	bX = Fn12017(m, l3, au, b+64, b+56, l2, P, bW+82561)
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
	bS = Fn12017(m, l3, au, b+64, b+56, l2, P, bR+82561)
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
	Fn11831(m, bD+82507, J, bD+1278)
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
	b5 = m.G20
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aG, b6)
	a = m.M
	if b7 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aH = Fn11838(m, aj)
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
	Fn11790(m, D)
	a = m.M
	Fn11790(m, B)
	a = m.M
	Fn11790(m, C)
	a = m.M
	cG = m.G4
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = Fn12031(m, n, cH)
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
	cJ = m.G14
	bC = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < bC {
		goto ah
	}
	cK = m.G14
	*(*int32)(unsafe.Add(a, uint32(cK))) = bC + 1
ah:
	Fn12025(m, n, p, S, q)
	a = m.M
	cL = m.G14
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
	bc = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[326])))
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
	be = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[326])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[326])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[326])))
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
	c = Fn12125(m, i, r)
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
	cq = m.G26
	if c == cq {
		goto F
	}
	cr = m.G14
	if c == cr {
		goto F
	}
	cs = m.G5
	if c != cs {
		goto aB
	}
F:
	ct = m.G26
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
	d = Fn12119(m, j, t)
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
	cC = m.G26
	if d == cC {
		goto J
	}
	cD = m.G14
	if d == cD {
		goto J
	}
	cE = m.G5
	if d != cE {
		goto aC
	}
J:
	cF = m.G26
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
	Fn12025(m, n, p, S, q)
	a = m.M
	I = e
	J = E
	goto e
}
func Fn12229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bT = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	cL = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[328])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 55040
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 29282
	bW = m.G16
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, J+106922, b)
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
	Fn11831(m, bR+54990, 1628, bR+1278)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 55040
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 29282
	cI = m.G16
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, T+106922, b+32)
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
	as = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[329])))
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
	Fn11831(m, bE+54990, h, bE+1278)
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
	b0 = Fn12017(m, l3, ai, b+56, b+72, l2, I, bZ+55040)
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
	bV = Fn12017(m, l3, ai, b+56, b+72, l2, I, bU+55040)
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
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[330])))
	aD = Fn12110(m, cd, d)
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
	aE = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[331])))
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
	aH = Fn12063(m, d, o)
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
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[329])))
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
	cm = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[322])))
	ae = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[332])))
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
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[333])))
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
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[334])))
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
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[335])))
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
	co = m.G20
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, aX, cp)
	a = m.M
	if cq == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aY = Fn11838(m, ae)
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
	j = Fn11824(m, y, a7, a8)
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
	bh = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[329])))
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
		cG = Fn12192(m, k, d)
		a = m.M
		L = cG
		goto G
	}
aB:
	cH = Fn12193(m, k, d)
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
func Fn12271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	cR = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[321])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 82561
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 29282
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, N+106922, b)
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
	Fn11831(m, bO+82476, 2237, bO+1278)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 82561
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 29282
	cO = m.G16
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, X+106922, b+32)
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
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[322])))
	ah = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[332])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[324])))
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
	c = Fn11824(m, G, aP, aQ)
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
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[325])))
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
	bX = Fn12017(m, l3, au, b+64, b+56, l2, L, bW+82561)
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
	bS = Fn12017(m, l3, au, b+64, b+56, l2, L, bR+82561)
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
	Fn11831(m, bE+82476, I, bE+1278)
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
	b5 = m.G20
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aG, b6)
	a = m.M
	if b7 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aH = Fn11838(m, ah)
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
	Fn11790(m, D)
	a = m.M
	Fn11790(m, B)
	a = m.M
	Fn11790(m, C)
	a = m.M
	cH = m.G4
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = Fn12031(m, p, cI)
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
	cK = m.G14
	bD = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < bD {
		goto ai
	}
	cL = m.G14
	*(*int32)(unsafe.Add(a, uint32(cL))) = bD + 1
ai:
	Fn12025(m, p, r, P, s)
	a = m.M
	cM = m.G14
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
	bd = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[326])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[326])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[326])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[326])))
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
	d = Fn12125(m, i, t)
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
	cr = m.G26
	if d == cr {
		goto F
	}
	cs = m.G14
	if d == cs {
		goto F
	}
	ct = m.G5
	if d != ct {
		goto aC
	}
F:
	cu = m.G26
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
	e = Fn12119(m, j, v)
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
	cD = m.G26
	if e == cD {
		goto J
	}
	cE = m.G14
	if e == cE {
		goto J
	}
	cF = m.G5
	if e != cF {
		goto aD
	}
J:
	cG = m.G26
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
	Fn12025(m, p, r, P, s)
	a = m.M
	H = c
	I = E
	goto e
}
