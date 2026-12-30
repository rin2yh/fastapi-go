//go:build !arm64 && !amd64

package p104

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p103"
	"unsafe"
)

func Fn450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 71323
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29034
	cb = base.B2i32(l2 < 8)
	if l2 < 8 {
		goto I
	}
	a6 = q + 7696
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
	ce = m.Env.PyErr_Format(m, cd, q+105968, b)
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
	Fn277(m, bM+71307, 382, bM+2009)
	a = m.M
	bN = 0
N:
	m.G0 = b + 176
	return bN
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 71323
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 29034
	cC = m.G16
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, B+105968, b+32)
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
	Fn277(m, bE+71307, 387, bE+2009)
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
	bQ = Fn410(m, l3, l1+l2<<2, b+112, Q, b+64, l2, D, bP+71323, Q)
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
	a6 = q + 8377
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
		cy = Fn429(m, j, z)
		a = m.M
		l = cy
		goto w
	}
aG:
	cz = Fn430(m, j, z)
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
func Fn1050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 45848
	b3 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto L
	}
	at = x + 7696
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
	av = x + 29034
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	b4 = m.G16
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, x+105968, b)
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
	Fn778(m, ay+45812, 927, ay+2244)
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
	Fn778(m, bJ+45812, v, bJ+2244)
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
	bS = Fn924(m, l3, l1+l2<<2, b+96, X, b+88, l2, U, bR+45848, X)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I + 45848
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I + 106588
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, I+105968, b+64)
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
	at = x + 8377
	goto M
N:
	au = 1
	goto O
P:
	av = x + 106588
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD + 29308
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cR
	cS = m.G16
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, bD+28805, b+32)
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
		m.Env.PyErr_SetString(m, ci, cg+52740)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be + 29308
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cJ
	cK = m.G16
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, be+28805, b+48)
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
func Fn1304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L + 95697
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L + 29034
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, L+105968, b+16)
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
	Fn1190(m, bY+95599, 530, bY+2429)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + 95697
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y + 29034
	c3 = m.G16
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, Y+105968, b+48)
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
	e = Fn1197(m, C, aM, aL)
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
	Fn1190(m, bM+95599, A, bM+2429)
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
	b7 = Fn1231(m, l3, at, b+72, b+88, l2, K, b6+95697)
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
	b2 = Fn1231(m, l3, at, b+72, b+88, l2, K, b1+95697)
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
	Fn1190(m, bE+95599, 532, bE+2429)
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
	aG = Fn1196(m, aj)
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
	ct = m.Env.PyErr_Format(m, cs, cq+71074, b)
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
	cN = Fn1269(m, bh, cM)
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
func Fn1423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bI, b, af, bJ, B, ag, R, ah, S, ai, T, bK, bL, U, aj, V int32
	var ak, C, bM, bN, bO, W, bP, bQ, al, X, Y, am, bR, an, ao, Z int32
	var r, s, bS, bT, bU, bV, ap, e, g, aq, ar, bW, as, bX, at, bY int32
	var bZ, k, b0, au, b1, av, aa, b2, b3, aw, b4, b5, b6, b7, ax, t int32
	var ay, az, f, aA, aB, aC, aD, b8, aE, b9, aF, ca, cb, h, cc, aG int32
	var cd, aH, ce, cf, aI, cg, ch, ci, cj, aJ, u, aK, aL, c, aM, aN int32
	var aO, aP, ck, cl, d, aQ, cm, D, cn, co, cp, aR, cq, aS, aT, cr int32
	var cs, ct, cu, aU, aV, cv, aW, aX, cw, aY, cx, aZ, cy, a0, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, ab, cJ, a1, cK, a2, a3, a4, cL int32
	var a5, a6, cM, cN, a7, cO, a8, a9, cP, cQ, ba, cR, bb, bc, bd, cS int32
	var cT, be, bf, cU, bg, cV, bh, cW, bi, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, i, E, c7, F, G, ac, bj, H, I, J, bk, bl, K int32
	var v, w, x, y, bm, bn, bo, bp, bq, br, o, p, q, bs, j, l int32
	var n, bt, bu, bv, bw, L, bx, by, N, bz, bA, z, O, c8, c9, da int32
	var P, bB, bC, Q, bD, bE, bF, A int32
	var db int64
	var dc, dd, bG, ad, de, bH, ae, df float64
	_, _, _, _ = bO, cH, c5, da
	bI = m.G0
	b = bI - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	af = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bJ
	db = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = db
	if l3 == 0 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto v
	}
	ag = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 78944
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 29034
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, C+105968, b+32)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bD {
		goto m
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bE
	if bE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	bF = m.G1
	Fn1329(m, bF+78926, 103, bF+2799)
	a = m.M
	A = 0
g:
	m.G0 = b + 112
	return A
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		goto f
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O + 78944
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O + 29034
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, O+105968, b+64)
	a = m.M
	goto e
P:
	z = r + 2
	goto d
Q:
	z = r + 3
	goto d
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
R:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
S:
	bW = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[31])))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if at == 0 {
		goto T
	}
	bY = m.T0[at].(func(*base.Module, int32, int32) int32)(m, g, as)
	a = m.M
	k = bY
U:
	if k != 0 {
		goto V
	}
	o = e
	p = g
	q = 104
b:
	bs = m.G1
	Fn1329(m, bs+78926, q, bs+2799)
	a = m.M
	j = 0
	l = o
	n = p
c:
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto x
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		A = j
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		A = j
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	if bA != 0 {
		A = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	A = j
	goto g
z:
	al = (2 - l2) & 3
	if al == 0 {
		Z = l2
		goto W
	}
	X = l2
	Y = b + 104 + l2<<2
	am = al
X:
	bR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bR == 0 {
		z = X
		goto d
	}
	an = X + 1
	ao = am + -1
	if ao != 0 {
		X = an
		Y = Y + 4
		am = ao
		goto X
	}
	Z = an
W:
	if uint32(l2+1) < 3 {
		goto h
	}
	r = Z
	s = b + 104 + Z<<2
Y:
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	if bS == 0 {
		z = r
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bT != 0 {
		goto Z
	}
	z = r + 1
	goto d
M:
	W = 0
	bP = m.G1
	bQ = Fn1404(m, l3, ag, b+88, W, b+104, l2, B, bP+78944, W)
	a = m.M
	if bQ < W {
		goto e
	}
	goto z
v:
	if l2 != 2 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	goto h
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	T = 0
	bK = m.G1
	bL = Fn1404(m, l3, ag, b+88, T, b+104, l2, B, bK+78944, T)
	a = m.M
	if bL < T {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto z
N:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	goto w
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bU == 0 {
		goto P
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bV == 0 {
		goto Q
	}
	ap = r + 4
	if ap != 2 {
		r = ap
		s = s + 16
		goto Y
	}
	goto h
T:
	bZ = m.Env.PyObject_GetAttr(m, g, as)
	a = m.M
	k = bZ
	goto U
V:
	b0 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[32])))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b1)+64))
	if av == 0 {
		goto ae
	}
	aa = 104
	b2 = m.G1
	b3 = m.Env.Py_EnterRecursiveCall(m, b2+14034)
	a = m.M
	if b3 != 0 {
		K = aa
		goto o
	}
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, k, au, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aw != 0 {
		t = aw
		goto A
	}
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 != 0 {
		K = aa
		goto o
	}
	b5 = m.G1
	b6 = m.G24
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	m.Env.PyErr_SetString(m, b7, b5+52893)
	a = m.M
	K = aa
o:
	v = e
	w = k
	x = g
	y = K
p:
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		o = v
		p = x
		q = y
		goto b
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		o = v
		p = x
		q = y
		goto b
	}
	bo = v
	bp = w
	bq = x
	br = y
af:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	o = bo
	p = bq
	q = br
	goto b
A:
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto B
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	f = Fn1424(m, t, 0)
	a = m.M
	if f != 0 {
		goto ag
	}
	H = t
	I = g
	J = 104
ah:
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if bk <= 1073741823 {
		goto ai
	}
	o = e
	p = I
	q = J
	goto b
ae:
	ax = m.Env.PyObject_Call(m, k, au, int32(0))
	a = m.M
	if ax != 0 {
		t = ax
		goto A
	}
	K = 104
	goto o
ag:
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto C
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto D
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	b8 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[33])))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aF == 0 {
		goto aj
	}
	ca = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, e, aE)
	a = m.M
	h = ca
ak:
	if h != 0 {
		goto al
	}
	o = e
	p = f
	q = 105
	goto b
aj:
	cb = m.Env.PyObject_GetAttr(m, e, aE)
	a = m.M
	h = cb
	goto ak
al:
	cc = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[32])))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cd)+64))
	if aH == 0 {
		goto am
	}
	ce = m.G1
	cf = m.Env.Py_EnterRecursiveCall(m, ce+14034)
	a = m.M
	if cf != 0 {
		goto E
	}
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, h, aG, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aI != 0 {
		u = aI
		goto F
	}
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg != 0 {
		goto E
	}
	ch = m.G1
	ci = m.G24
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	m.Env.PyErr_SetString(m, cj, ch+52893)
	a = m.M
E:
	v = e
	w = h
	x = f
	y = 105
	goto p
F:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto G
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	c = Fn1424(m, u, 1)
	a = m.M
	if c != 0 {
		goto an
	}
	H = u
	I = f
	J = 105
	goto ah
am:
	aJ = m.Env.PyObject_Call(m, h, aG, int32(0))
	a = m.M
	if aJ != 0 {
		u = aJ
		goto F
	}
	v = e
	w = h
	x = f
	y = 105
	goto p
an:
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto H
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto I
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[34])))
	d = m.Env.PyNumber_Add(m, f, cl)
	a = m.M
	if d == 0 {
		o = c
		p = f
		q = 106
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cm = m.G25
	if aQ != cm {
		goto ao
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = m.G25
	if D != cn {
		goto ap
	}
	dc = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dd = *(*float64)(unsafe.Add(a, uint32(d)+8))
	co = m.Env.PyFloat_FromDouble(m, base.F64_add(dc, dd))
	a = m.M
	i = co
a:
	if i != 0 {
		E = i
		goto i
	}
j:
	v = c
	w = d
	x = f
	y = 106
	goto p
J:
	if 1073741823 < ac {
		j = G
		l = c
		n = f
		goto c
	}
	bj = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		j = G
		l = c
		n = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = G
	l = c
	n = f
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	G = d
	ac = F
	goto J
i:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	G = E
	ac = c7
	goto J
ao:
	cI = m.G27
	if aQ != cI {
		goto aq
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = m.G27
	if ab != cJ {
		goto ar
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(a1) {
		goto as
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a2 = cK * (1 - a1&3)
	if a2 != 0 {
		goto at
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3 < 1073741824 {
		bd = a3
		goto K
	}
	E = c
	goto i
ap:
	cp = m.G27
	if D != cp {
		goto au
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aR) {
		goto av
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = cq * (1 - aR&3)
	if aS != 0 {
		goto aw
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aT <= 1073741823 {
		goto ax
	}
	j = d
	l = c
	n = f
	goto c
au:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if ct&1 == 0 {
		goto r
	}
	cu = m.G25
	aU = *(*int32)(unsafe.Add(a, uint32(cu)+48))
	if aU == 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == 0 {
		goto r
	}
	cv = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	i = cv
	goto a
s:
	de = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cs = m.Env.PyFloat_FromDouble(m, base.F64_add(ad, de))
	a = m.M
	i = cs
	goto a
aw:
	ad = base.F64_convert_i32_s(aS)
	goto s
av:
	bG = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(bG, float64(-1)) != 0 {
		ad = bG
		goto s
	}
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		ad = float64(-1)
		goto s
	}
	goto j
ax:
	F = aT + 1
	goto q
r:
	aW = *(*int32)(unsafe.Add(a, uint32(D)+48))
	if aW == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX == 0 {
		goto k
	}
	cw = m.G39
	aY = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if cw != aY {
		i = aY
		goto a
	}
	cx = m.G39
	aZ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aZ {
		goto k
	}
	cy = m.G39
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = a0
	if a0 != 0 {
		goto k
	}
	cz = m.G39
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 43
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cB
	cE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 88
	cF = m.G16
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, cE+106368, b)
	a = m.M
	goto j
aq:
	c6 = m.Env.PyNumber_Add(m, d, c)
	a = m.M
	i = c6
	goto a
t:
	be = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	if be == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if bf == 0 {
		goto l
	}
	cU = m.G39
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if cU != bg {
		i = bg
		goto a
	}
	cV = m.G39
	bh = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < bh {
		goto l
	}
	cW = m.G39
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = bi
	if bi != 0 {
		goto l
	}
	cX = m.G39
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 43
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cZ
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 88
	c3 = m.G16
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, c2+106368, b+16)
	a = m.M
	goto j
u:
	df = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cT = m.Env.PyFloat_FromDouble(m, base.F64_add(ae, df))
	a = m.M
	i = cT
	goto a
ay:
	ae = base.F64_convert_i32_s(bb)
	goto u
az:
	bH = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(bH, float64(-1)) != 0 {
		ae = bH
		goto u
	}
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		ae = float64(-1)
		goto u
	}
	goto j
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
	E = c
	goto i
ar:
	cQ = m.G25
	if ab != cQ {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ba) {
		goto az
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = cR * (1 - ba&3)
	if bb != 0 {
		goto ay
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bc {
		E = c
		goto i
	}
	bd = bc
	goto K
L:
	cO = m.G27
	a8 = *(*int32)(unsafe.Add(a, uint32(cO)+48))
	if a8 == 0 {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 == 0 {
		goto t
	}
	cP = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	i = cP
	goto a
as:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cN&1 == 0 {
		goto L
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7 <= 1073741823 {
		goto aA
	}
	j = d
	l = c
	n = f
	goto c
at:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(a4) {
		goto L
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = cL * (1 - a4&3)
	if a5 != 0 {
		goto aB
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a6 <= 1073741823 {
		goto aC
	}
	j = d
	l = c
	n = f
	goto c
aB:
	cM = m.Env.PyLong_FromSsize_t(m, a5+a2)
	a = m.M
	i = cM
	goto a
aC:
	F = a6 + 1
	goto q
aA:
	F = a7 + 1
	goto q
ai:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		o = e
		p = I
		q = J
		goto b
	}
	bo = e
	bp = H
	bq = I
	br = J
	goto af
}
func Fn2010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, ca, b, cb, ag, ah, az, cc, cd, u, O, ce, cf, cg, P, aA int32
	var e, ch, aB, ci, aC, cj, Q, ck, cl, cm, aD, aE, cn, h, co, cp int32
	var cq, cr, aF, aG, aH, aI, aJ, cs, R, ct, aK, cu, cv, i, cw, cx int32
	var cy, cz, aL, aM, cA, aN, cB, cC, j, aO, aP, S, cD, cE, d, aQ int32
	var ai, aR, aS, aT, cF, aU, cG, aV, cH, cI, B, aW, aX, cJ, cK, g int32
	var aY, aZ, a0, cL, cM, a1, a2, a3, a4, a5, T, cN, a6, cO, U, aj int32
	var V, W, a7, X, c, D, v, o, cP, cQ, a8, cR, ak, a9, al, ba int32
	var am, bb, an, bc, bd, cS, cT, cU, be, bf, bg, bh, bi, f, bj, bk int32
	var bl, cV, cW, E, F, bm, bn, ao, ap, bo, bp, Y, p, w, Z, l int32
	var bq, br, bs, bt, cX, cY, cZ, c0, bu, bv, bw, bx, c1, by, c2, bz int32
	var c3, c4, k, bA, bB, c5, c6, aa, bC, aq, bD, bE, bF, bG, bH, c7 int32
	var ar, bI, c8, c9, bJ, bK, bL, bM, bN, bO, da, as, bP, db, dc, bQ int32
	var dd, at, de, G, bR, bS, df, dg, dh, bT, ab, bU, bV, bW, bX, bY int32
	var H, C, I, J, K, bZ, b0, x, y, z, A, b1, b2, q, r, s int32
	var b3, au, av, ac, di, aw, ad, ae, ax, b4, t, L, b5, b6, n, af int32
	var b7, b8, b9, N int32
	var dj int64
	_, _ = cg, cm
	ay = 0
	ca = m.G0
	b = ca - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	cb = m.G1
	dj = *(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dj
	if l3 == ay {
		goto r
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto b
	}
	if ag == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 68012
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 106588
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, Q+105968, b)
	a = m.M
b:
	b9 = m.G1
	Fn1910(m, b9+67979, 79, b9+2217)
	a = m.M
	N = 0
e:
	m.G0 = b + 64
	return N
t:
	if h != 0 {
		goto N
	}
	ab = 80
i:
	bU = 0
	q = ab
	r = bU
	s = bU
a:
	b3 = m.G1
	Fn1910(m, b3+67979, q, b3+2217)
	a = m.M
	au = r
	av = 0
	ac = s
O:
	if ac == 0 {
		t = au
		L = av
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(ac)))
	aw = di
	ad = au
	ae = av
	ax = ac
P:
	if 1073741823 < aw {
		t = ad
		L = ae
		goto f
	}
	b4 = aw + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b4
	if b4 != 0 {
		t = ad
		L = ae
		goto f
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	t = ad
	L = ae
f:
	if t == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	n = L
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af == 0 {
		N = n
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b7 {
		N = n
		goto e
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b8
	if b8 != 0 {
		N = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	N = n
	goto e
Q:
	cn = m.Env.PyObject_GetAttr(m, e, aB)
	a = m.M
	h = cn
	goto t
R:
	if u == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
k:
	ch = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[36])))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aC == 0 {
		goto Q
	}
	cj = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, e, aB)
	a = m.M
	h = cj
	goto t
r:
	if l2 != 1 {
		goto M
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aA {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aA + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	e = P
	goto k
s:
	cc = m.G1
	cd = Fn1996(m, l3, l1+l2<<2, b+56, b+52, l2, ag, cc+68012)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cd < 0 {
		goto R
	}
	if l2 != 0 {
		e = u
		goto k
	}
	if u != 0 {
		e = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 68012
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 106588
	ce = m.G16
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, O+105968, b+32)
	a = m.M
	goto b
L:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < az {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = az + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	goto s
d:
	b1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b1 {
		q = x
		r = y
		s = A
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b2
	if b2 != 0 {
		q = x
		r = y
		s = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = x
	r = y
	s = A
	goto a
g:
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bZ {
		goto u
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b0
	if b0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	if J == 0 {
		q = H
		r = I
		s = K
		goto a
	}
	x = H
	y = I
	z = J
	A = K
	goto d
v:
	bY = 0
	H = bV
	C = bW
	I = bY
	J = bY
	K = bX
	goto g
N:
	co = m.G26
	if h == co {
		goto w
	}
	cp = m.G14
	if h == cp {
		goto w
	}
	cq = m.G5
	if h != cq {
		goto U
	}
w:
	cr = m.G26
	aH = base.B2i32(h == cr)
V:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aH != 0 {
		goto W
	}
	ct = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[37])))
	if R == 0 {
		goto X
	}
	cu = m.T0[R].(func(*base.Module, int32, int32) int32)(m, e, aK)
	a = m.M
	i = cu
Y:
	if i != 0 {
		goto Z
	}
	ab = 81
	goto i
U:
	aF = 0
	aG = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aF <= aG {
		aH = aG
		goto V
	}
	bV = 80
	bW = h
	bX = aF
	goto v
y:
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bN {
		goto z
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bO
	if bO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if bM == 0 {
		goto aa
	}
	da = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[38])))
	bP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bP {
		n = as
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bP + 1
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[38])))
	n = dc
	goto c
W:
	cA = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[36])))
	if R == 0 {
		goto ab
	}
	cB = m.T0[R].(func(*base.Module, int32, int32) int32)(m, e, aN)
	a = m.M
	j = cB
ac:
	aO = 86
	if j == 0 {
		ab = aO
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aP + 1
ad:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	d = m.Env.PyObject_VectorcallMethod(m, cE, b+56, int32(-2147483647), S)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto l
	}
	ai = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		aS = ai
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR
ae:
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if d != 0 {
		goto af
	}
	q = aO
	r = S
	s = 0
	goto a
X:
	cv = m.Env.PyObject_GetAttr(m, e, aK)
	a = m.M
	i = cv
	goto Y
Z:
	cw = m.G26
	if i == cw {
		goto A
	}
	cx = m.G14
	if i == cx {
		goto A
	}
	cy = m.G5
	if i != cy {
		goto ag
	}
A:
	cz = m.G26
	bM = base.B2i32(i == cz)
	goto y
ag:
	aL = 0
	aM = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aL <= aM {
		bM = aM
		goto y
	}
	bV = 81
	bW = i
	bX = aL
	goto v
ab:
	cC = m.Env.PyObject_GetAttr(m, e, aN)
	a = m.M
	j = cC
	goto ac
af:
	cF = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[40])))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if aV == 0 {
		goto ah
	}
	cH = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, e, aU)
	a = m.M
	B = cH
ai:
	aW = 90
	if B == 0 {
		q = aW
		r = S
		s = d
		goto a
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	g = Fn1902(m, cK, b+60, -2147483647)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	if g == 0 {
		q = aW
		r = aX
		s = d
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cL = m.G11
	if a0 == cL {
		goto aj
	}
	cM = m.G13
	if a0 != cM {
		goto ak
	}
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a1 <= 1073741823 {
		goto al
	}
	X = 0
	c = g
	D = 0
m:
	v = X
	o = 0
am:
	if D != 0 {
		goto an
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cP != cQ {
		goto ao
	}
	if a8 <= v {
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(cR+v<<2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if a9 < 1073741824 {
		am = ak
		bb = a9
		goto C
	}
	an = ak
D:
	bi = v + 1
	f = an
ap:
	if o == 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto n
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bl + 1
aq:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cW = m.G32
	if cV == cW {
		goto ar
	}
	Y = -2147483647
	p = 0
	w = f
	Z = b + 60
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	l = Fn1902(m, w, Z, Y)
	a = m.M
	if p == 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto p
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if l != 0 {
		goto as
	}
	x = 91
	y = f
	z = c
	A = d
	goto d
ah:
	cI = m.Env.PyObject_GetAttr(m, e, aU)
	a = m.M
	B = cI
	goto ai
F:
	if 1073741823 < aj {
		X = U
		c = V
		D = W
		goto m
	}
	a7 = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		X = U
		c = V
		D = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	X = U
	c = V
	D = W
	goto m
ak:
	a4 = 90
	a5 = 0
	T = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if T != 0 {
		goto at
	}
	H = a4
	C = g
	I = a5
	J = 0
	K = d
	goto g
al:
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	a3 = 0
	U = a3
	aj = a2
	V = g
	W = a3
	goto F
at:
	cN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cN)+112))
	if a6 == 0 {
		H = a4
		C = g
		I = a5
		J = T
		K = d
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	U = -1
	aj = cO
	V = T
	W = a6
	goto F
au:
	c1 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[36])))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if bz == 0 {
		goto av
	}
	c3 = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, e, by)
	a = m.M
	k = c3
aw:
	bA = 93
	if k != 0 {
		goto ax
	}
	x = bA
	y = f
	z = c
	A = d
	goto d
h:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if bg <= 1073741823 {
		goto ay
	}
	t = o
	L = d
	goto f
an:
	bc = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bc != 0 {
		bi = v
		f = bc
		goto ap
	}
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto h
	}
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = Fn1933(m, bd, cT)
	a = m.M
	if cU != 0 {
		goto az
	}
	x = 90
	y = o
	z = c
	A = d
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(am))) = bb + 1
	an = am
	goto D
ao:
	if a8 <= v {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+16+v<<2)))
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ba {
		an = al
		goto D
	}
	am = al
	bb = ba
	goto C
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
ay:
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	aw = bh
	ad = o
	ae = d
	ax = d
	goto P
ar:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bm + 1
aA:
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bn + 1
aB:
	ao = 2
	ap = b + 56
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		Y = ao
		p = F
		w = E
		Z = ap
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		Y = ao
		p = F
		w = E
		Z = ap
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	Y = ao
	p = F
	w = E
	Z = ap
	goto o
as:
	cX = m.G26
	if l == cX {
		goto H
	}
	cY = m.G14
	if l == cY {
		goto H
	}
	cZ = m.G5
	if l != cZ {
		goto aC
	}
H:
	c0 = m.G26
	bv = base.B2i32(l == c0)
aD:
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	if bv == 0 {
		v = bi
		o = f
		goto am
	}
	goto au
aC:
	bu = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bu {
		bv = bu
		goto aD
	}
	H = 91
	C = l
	I = f
	J = c
	K = d
	goto g
av:
	c4 = m.Env.PyObject_GetAttr(m, e, by)
	a = m.M
	k = c4
	goto aw
ax:
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bB + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	aa = m.Env.PyObject_VectorcallMethod(m, c6, b+56, int32(-2147483646), int32(0))
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		goto q
	}
	aq = bC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		bE = aq
		goto aF
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bD {
		goto q
	}
	bE = bD
aF:
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if aa == 0 {
		x = bA
		y = f
		z = c
		A = d
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
J:
	c7 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[38])))
	bI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bI {
		bJ = ar
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bI + 1
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[38])))
	bJ = c9
aG:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto K
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	au = f
	av = bJ
	ac = d
	goto O
aa:
	bQ = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[43])))
	at = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[44])))
	de = *(*int32)(unsafe.Add(a, uint32(at)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dd, at, de)
	a = m.M
	if G == 0 {
		goto aH
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		n = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bR + 1
	n = G
	goto c
aH:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto aI
	}
	df = m.G20
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, bS, dg)
	a = m.M
	if dh == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bT = Fn1913(m, at)
	a = m.M
	if bT != 0 {
		n = bT
		goto c
	}
aJ:
	ab = 83
	goto i
}
func Fn3040(m *base.Module) int32 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	G = Fn3052(m, b+92, b+96, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53]))) = G
	if G == 0 {
		goto a
	}
	w = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[50])))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[56])))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[57])))
	H = Fn3052(m, b+88, b+96, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[58]))) = H
	if H == 0 {
		goto a
	}
	x = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[50])))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[56])))
	aG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[61])))
	I = Fn3052(m, b+84, b+96, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[62]))) = I
	if I == 0 {
		goto a
	}
	y = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[50])))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[64])))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[65])))
	J = Fn3052(m, b+80, b+96, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[66]))) = J
	if J == 0 {
		goto a
	}
	z = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[50])))
	aP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[69])))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[70])))
	K = Fn3052(m, b+76, b+96, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[71]))) = K
	if K == 0 {
		goto a
	}
	t = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[50])))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[75])))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[76])))
	L = Fn3052(m, b+72, b+96, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[77]))) = L
	if L == 0 {
		goto a
	}
	h = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	N = Fn3052(m, b+68, b+96, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88]))) = N
	if N == 0 {
		goto a
	}
	i = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[50])))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	O = Fn3052(m, b+64, b+96, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95]))) = O
	if O == 0 {
		goto a
	}
	e = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	R = Fn3052(m, b+60, b+96, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104]))) = R
	if R == 0 {
		goto a
	}
	l = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[50])))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[107])))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[108])))
	S = Fn3052(m, b+56, b+96, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109]))) = S
	if S == 0 {
		goto a
	}
	p = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	bG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113])))
	bH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[114])))
	T = Fn3052(m, b+52, b+96, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[115]))) = T
	if T == 0 {
		goto a
	}
	q = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	bN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[118])))
	bO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[119])))
	U = Fn3052(m, b+48, b+96, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[120]))) = U
	if U == 0 {
		goto a
	}
	u = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[50])))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[124])))
	bU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[125])))
	V = Fn3052(m, b+44, b+96, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[126]))) = V
	if V == 0 {
		goto a
	}
	n = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[50])))
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	W = Fn3052(m, b+40, b+96, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[134]))) = W
	if W == 0 {
		goto a
	}
	o = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	X = Fn3052(m, b+36, b+96, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139]))) = X
	if X == 0 {
		goto a
	}
	f = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cm
	Y = Fn3052(m, b+32, b+96, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150]))) = Y
	if Y == 0 {
		goto a
	}
	j = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	cu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	cv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	Z = Fn3052(m, b+28, b+96, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159]))) = Z
	if Z == 0 {
		goto a
	}
	r = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[50])))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[162])))
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[163])))
	aa = Fn3052(m, b+24, b+96, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[164]))) = aa
	if aa == 0 {
		goto a
	}
	A = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[50])))
	cG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[167])))
	cH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[168])))
	ab = Fn3052(m, b+20, b+96, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[169]))) = ab
	if ab == 0 {
		goto a
	}
	v = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[50])))
	cM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[172])))
	cN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[173])))
	ac = Fn3052(m, b+16, b+96, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[174]))) = ac
	if ac == 0 {
		goto a
	}
	s = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[50])))
	cT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[177])))
	cU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[178])))
	ad = Fn3052(m, b+12, b+96, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[179]))) = ad
	if ad == 0 {
		goto a
	}
	d = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c8
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = af
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	da = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	db = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dc
	ag = Fn3052(m, b+8, b+96, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193]))) = ag
	if ag == 0 {
		goto a
	}
	g = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = de
	df = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = do
	ah = Fn3052(m, b+4, b+96, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202]))) = ah
	if ah == 0 {
		goto a
	}
	B = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[50])))
	ds = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[128])))
	dt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[204])))
	ai = Fn3052(m, b, b+96, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[205]))) = ai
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
func Fn3187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, co, b, aI, an, ao, aJ, ap, aK, aq, aL, cp, cq, aM, cr, aN int32
	var cs, aO, ar, aP, ct, aQ, cu, aR, as, cv, J, cw, cx, cy, K, aS int32
	var aT, L, aU, aV, N, aW, at, au, av, aX, cz, aY, cA, aZ, aw, cB int32
	var a0, cC, a1, d, f, g, a2, a3, a4, cD, ax, cE, F, a5, u, cF int32
	var a6, a7, a8, cG, cH, cI, O, a9, ba, P, bb, bc, bd, be, cJ, cK int32
	var cL, bf, k, cM, bg, cN, bh, cO, cP, c, bi, bj, bk, cQ, cR, cS int32
	var cT, bl, bm, bn, bo, cU, ay, bp, cV, cW, l, bq, cX, o, br, cY int32
	var cZ, e, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, c0, c1, bC, c2 int32
	var bD, c3, c4, c5, az, bE, c6, c7, Q, c8, bF, c9, bG, da, h, db int32
	var bH, R, dc, dd, de, bI, i, df, S, T, dg, dh, di, bJ, j, dj int32
	var U, dk, dl, dm, bK, n, dn, bL, bM, bN, do, dp, dq, V, aA, aB int32
	var aC, bO, W, bP, bQ, bR, bS, bT, bU, aD, bV, bW, X, bX, bY, bZ int32
	var b0, v, w, b1, b2, b3, b4, b5, b6, b7, b8, b9, x, y, z, A int32
	var B, Y, Z, aa, ab, ac, ca, cb, p, q, r, s, cc, cd, C, D int32
	var E, ad, ae, af, ce, G, ag, ah, dr, aE, aF, aG, aH, cf, ai, aj int32
	var cg, ch, t, ak, ci, cj, al, ck, cl, am, cm, cn, H int32
	var ds, dt int64
	_, _, _ = cy, cF, cI
	I = 0
	co = m.G0
	b = co - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aI = m.G1
	ds = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dt
	if l3 == I {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto k
	}
	if an == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 97724
	cF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto U
	}
	a6 = u + 7696
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	if l2 < 1 {
		goto W
	}
	a7 = 3
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	if l2 < 1 {
		goto Y
	}
	a8 = u + 29034
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	cG = m.G16
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, u+105968, b)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	bd = m.G1
	Fn3051(m, bd+97712, 380, bd+1860)
	a = m.M
	H = 0
d:
	m.G0 = b + 112
	return H
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ak == 0 {
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ci {
		goto n
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cj
	if cj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if al == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ck {
		goto o
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cl
	if cl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == 0 {
		H = t
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cm {
		H = t
		goto d
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cn
	if cn != 0 {
		H = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	H = t
	goto d
w:
	cg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cg {
		t = aj
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ch
	if ch != 0 {
		t = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	t = aj
	goto e
x:
	if 1073741823 < aF {
		goto y
	}
	cf = aF + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cf
	if cf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
y:
	if aG == 0 {
		t = aH
		goto e
	}
	ai = aG
	aj = aH
	goto w
f:
	dr = *(*int32)(unsafe.Add(a, uint32(G)))
	aE = G
	aF = dr
	aG = ag
	aH = ah
	goto x
g:
	ce = m.G1
	Fn3051(m, ce+97712, af, ce+1860)
	a = m.M
	G = ad
	ag = ae
	ah = 0
	goto f
p:
	cM = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[210])))
	cN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bh == 0 {
		goto aa
	}
	cO = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, k, bg)
	a = m.M
	c = cO
ab:
	if c == 0 {
		X = k
		goto z
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto A
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + 1
ac:
	cQ = m.G26
	if f == cQ {
		goto B
	}
	cR = m.G14
	if f == cR {
		goto B
	}
	cS = m.G5
	if f != cS {
		goto ad
	}
B:
	cT = m.G26
	bn = base.B2i32(f == cT)
ae:
	if bn == 0 {
		goto af
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		l = f
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
	l = f
q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	bq = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cX
	o = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[213])))
	if o == 0 {
		aD = l
		goto C
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = br + 1
ag:
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[214])))
	e = m.Env.PyObject_VectorcallMethod(m, cZ, b+80, int32(-2147483646), o)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto D
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bw {
		goto F
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bx
	if bx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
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
	if e != 0 {
		goto ah
	}
	ad = g
	ae = d
	af = 387
	goto g
ai:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto H
	}
	cJ = m.G20
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, be, cK)
	a = m.M
	if cL != 0 {
		goto aj
	}
	ad = g
	ae = d
	af = 387
	goto g
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a3 + 1
al:
	a4 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[208])))
	ax = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[209])))
	cE = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cD, ax, cE)
	a = m.M
	if F == 0 {
		goto ai
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		k = F
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a5 + 1
	k = F
	goto p
s:
	switch l2 + -1 {
	case 0:
		at = I
		au = 0
		goto I
	case 1:
		aV = I
		goto J
	case 2:
		goto am
	default:
		goto T
	}
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
t:
	cp = m.G1
	cq = Fn3139(m, l3, l1+l2<<2, b+80, b+64, l2, an, cp+97724)
	a = m.M
	if cq < 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aM != 0 {
		ar = aM
		goto an
	}
	cr = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aN {
		goto ao
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = aN + 1
ao:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	ar = aO
an:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP != 0 {
		as = aP
		goto ap
	}
	ct = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aQ {
		goto aq
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aQ + 1
aq:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	as = aR
ap:
	if l2 != 0 {
		d = as
		f = ar
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cv != 0 {
		d = as
		f = ar
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 97724
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 106588
	cw = m.G16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, J+105968, b+32)
	a = m.M
	goto k
u:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aL {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aL + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	goto t
v:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aK {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aK + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	goto u
S:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aJ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	goto v
I:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aX {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aX + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	if au != 0 {
		aw = au
		goto av
	}
	cz = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aY {
		goto aw
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aY + 1
aw:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	aw = aZ
av:
	if at != 0 {
		d = at
		f = aw
		goto h
	}
	cB = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < a0 {
		goto ax
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = a0 + 1
ax:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	d = a1
	f = aw
	goto h
J:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	at = aV
	au = N
	goto I
am:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aU {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aU + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	aV = L
	goto J
U:
	a6 = u + 8377
	goto V
W:
	a7 = 1
	goto X
Y:
	a8 = u + 106588
	goto Z
H:
	bf = Fn3054(m, ax)
	a = m.M
	if bf != 0 {
		k = bf
		goto p
	}
	ad = g
	ae = d
	af = 387
	goto g
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aa:
	cP = m.Env.PyObject_GetAttr(m, k, bg)
	a = m.M
	c = cP
	goto ab
a:
	ad = E
	ae = C
	af = D
	goto g
i:
	if s == 0 {
		C = p
		D = q
		E = r
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cc {
		C = p
		D = q
		E = r
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cd
	if cd != 0 {
		C = p
		D = q
		E = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	C = p
	D = q
	E = r
	goto a
K:
	ca = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ca {
		p = Z
		q = aa
		r = ab
		s = ac
		goto i
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb
	if cb != 0 {
		p = Z
		q = aa
		r = ab
		s = ac
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	p = Z
	q = aa
	r = ab
	s = ac
	goto i
b:
	if x == 0 {
		p = y
		q = z
		r = A
		s = B
		goto i
	}
	Y = x
	Z = y
	aa = z
	ab = A
	ac = B
	goto K
L:
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	x = b5
	y = b6
	z = b7
	A = b8
	B = b9
	goto b
j:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b1 <= 1073741823 {
		goto aA
	}
	x = v
	y = h
	z = 392
	A = e
	B = w
	goto b
M:
	v = 0
	w = S
	goto j
z:
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if bX <= 1073741823 {
		goto aB
	}
	x = c
	y = d
	z = 387
	A = g
	B = 0
	goto b
C:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if aD != 0 {
		X = aD
		goto z
	}
	Y = c
	Z = d
	aa = 387
	ab = g
	ac = 0
	goto K
ad:
	bl = 0
	bm = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bm < bl {
		aD = bl
		goto C
	}
	bn = bm
	goto ae
af:
	cU = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[211])))
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bp {
		l = ay
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bp + 1
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[211])))
	l = cW
	goto q
ah:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto O
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	c0 = m.G5
	if f != c0 {
		goto P
	}
	c1 = m.G5
	if d != c1 {
		goto P
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	c2 = m.G5
	if bC <= 1073741823 {
		goto aC
	}
	ai = c2
	aj = e
	goto w
P:
	c4 = m.G5
	if d != c4 {
		h = d
		goto r
	}
	c5 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[212])))
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bE {
		Q = az
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bE + 1
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[212])))
	Q = c7
aD:
	c8 = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < bF {
		h = Q
		goto r
	}
	c9 = m.G5
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = bG
	if bG != 0 {
		h = Q
		goto r
	}
	da = m.G5
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	h = Q
r:
	db = m.G1
	bH = 392
	R = m.Env.PyObject_Str(m, f)
	a = m.M
	if R == 0 {
		C = h
		D = bH
		E = e
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[215])))
	dd = *(*int32)(unsafe.Add(a, uint32(R)+4))
	de = m.G33
	if dd == de {
		i = R
		goto aE
	}
	bI = Fn3150(m, R, dc)
	a = m.M
	if bI == 0 {
		C = h
		D = bH
		E = e
		goto a
	}
	i = bI
aE:
	df = m.G1
	S = 0
	T = m.Env.PyObject_Str(m, h)
	a = m.M
	if T == S {
		goto M
	}
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[215])))
	dh = *(*int32)(unsafe.Add(a, uint32(T)+4))
	di = m.G33
	if dh == di {
		j = T
		goto aF
	}
	bJ = Fn3150(m, T, dg)
	a = m.M
	if bJ == 0 {
		goto M
	}
	j = bJ
aF:
	dj = m.G1
	U = m.Env.PyObject_Str(m, e)
	a = m.M
	if U == 0 {
		v = j
		w = S
		goto j
	}
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[215])))
	dl = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dm = m.G33
	if dl == dm {
		n = U
		goto aG
	}
	bK = Fn3150(m, U, dk)
	a = m.M
	if bK == 0 {
		v = j
		w = S
		goto j
	}
	n = bK
aG:
	dn = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	bM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	bN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	do = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	V = 2
	aA = 25
	aB = 31
	aC = 7
	bO = *(*int32)(unsafe.Add(a, uint32(n)+16))
	W = Fn3151(m, b+80, 5, do+dp+dq+V, bN<<(uint(aA)%32)>>(uint(aB)%32)+int32(uint32(bN)>>(uint(V)%32))&aC|(bM<<(uint(aA)%32)>>(uint(aB)%32)+int32(uint32(bM)>>(uint(V)%32))&aC)|(bO<<(uint(aA)%32)>>(uint(aB)%32)+int32(uint32(bO)>>(uint(V)%32))&aC))
	a = m.M
	if W != 0 {
		goto aH
	}
	v = j
	w = n
	goto j
aC:
	bD = bC + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	c3 = m.G5
	aE = e
	aF = bD
	aG = c3
	aH = e
	goto x
aH:
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto R
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(bT <= 1073741823) {
		G = e
		ag = h
		ah = W
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		G = e
		ag = h
		ah = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	G = e
	ag = h
	ah = W
	goto f
aB:
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	bZ = 0
	b0 = 387
	if bY != 0 {
		x = c
		y = d
		z = b0
		A = g
		B = bZ
		goto b
	}
	b4 = X
	b5 = c
	b6 = d
	b7 = b0
	b8 = g
	b9 = bZ
	goto L
aA:
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	b3 = 392
	if b2 != 0 {
		x = v
		y = h
		z = b3
		A = e
		B = w
		goto b
	}
	b4 = i
	b5 = v
	b6 = h
	b7 = b3
	b8 = e
	b9 = w
	goto L
}
func Fn5131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cV = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 43384
	cR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto O
	}
	bS = c + 7696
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
	bU = c + 29034
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU
	cS = m.G16
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, c+105968, b)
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
	Fn5051(m, cb+43367, 129, cb+1482)
	a = m.M
	e = 0
b:
	m.G0 = b + 160
	return e
c:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	r = Fn5132(m, cQ, k, i, l, j, n, o, p, q)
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
	ce = Fn5103(m, l3, l1+l2<<2, b+64, b+112, l2, L, cd+43384)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 43384
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106588
	cw = m.G16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, f+105968, b+32)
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
	bS = c + 8377
	goto P
Q:
	bT = 1
	goto R
S:
	bU = c + 106588
	goto T
}
func Fn6675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, aL, b, e, aM, aN, H, aO, aP, aQ, I, aR, u, aS, k, J int32
	var K, aT, aU, aV, L, f, aW, aX, v, w, N, O, P, Q, i, l int32
	var R, S, aY, aZ, a0, T, U, V, W, X, Y, t, d, Z, a1, a2 int32
	var a3, aa, a4, a5, a6, ab, a7, a8, a9, ac, ba, bb, bc, n, bd, be int32
	var bf, bg, x, o, ad, bh, y, bi, p, ae, af, bj, bk, bl, ag, ah int32
	var ai, g, bm, bn, z, A, aj, ak, al, am, an, q, j, ao, bo, bp int32
	var ap, h, aq, ar, as, at, B, bq, br, C, D, au, av, aw, ax, r int32
	var ay, E, az, bs, bt, bu, s, aA, aB, aC, aD, aE, F, aF, aG, aH int32
	var aI, bv, c, bw, aJ, bx, aK int32
	G = 0
	aL = m.G0
	b = aL - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aM {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aK = G
	}
v:
	m.G0 = b + 32
	return aK
i:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aK = bx
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6244(m, l0)
	a = m.M
	goto i
a:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bw == 0 {
		goto c
	}
	Fn6671(m, 0)
	a = m.M
	aJ = m.G1
	Fn6231(m, aJ+45715, c, aJ+2714)
	a = m.M
	goto c
w:
	Fn6255(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
d:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		goto c
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = aI + 1
	goto c
e:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = m.G32
	if aW == aX {
		goto x
	}
	i = 0
	l = f
	R = b | 4
	S = -2147483645
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	aY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	T = 0
	U = Fn6211(m, l, R, S, T)
	a = m.M
	if i == T {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if U != 0 {
		goto z
	}
	c = 175
	goto a
u:
	if l2 != 0 {
		goto d
	}
	c = 201
	goto a
t:
	aN = m.G5
	if l2 == aN {
		goto A
	}
	H = 174
	if l2 == 0 {
		c = H
		goto a
	}
	aO = m.G1
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+67704)
	a = m.M
	c = H
	goto a
A:
	I = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[222])))
	u = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[223])))
	aS = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aR, u, aS)
	a = m.M
	if k == 0 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		f = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	f = k
	goto e
B:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto k
	}
	aT = m.G20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, K, aU)
	a = m.M
	if aV != 0 {
		goto C
	}
	c = 175
	goto a
k:
	L = Fn6234(m, u)
	a = m.M
	if L != 0 {
		f = L
		goto e
	}
	c = 175
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
x:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
D:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
E:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	i = w
	l = v
	R = b
	S = 4
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = U
	t = 177
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		c = t
		goto a
	}
	Z = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[224])))
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[225])))
	a3 = m.Env.PyDict_SetItem(m, d, a1, a2)
	a = m.M
	if a3 < 0 {
		goto b
	}
	aa = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[226])))
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[227])))
	a6 = m.Env.PyDict_SetItem(m, d, a4, a5)
	a = m.M
	if a6 < 0 {
		goto b
	}
	ab = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[228])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[229])))
	a9 = m.Env.PyDict_SetItem(m, d, a7, a8)
	a = m.M
	if a9 < 0 {
		goto b
	}
	ac = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[230])))
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[231])))
	bc = m.Env.PyDict_SetItem(m, d, ba, bb)
	a = m.M
	if bc < 0 {
		goto b
	}
	n = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[232])))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[233])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[222])))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[234])))
	x = Fn6209(m, n+814488, 8, bd, e, be, bf, bg)
	a = m.M
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	ad = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[222])))
	y = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[235])))
	bi = *(*int32)(unsafe.Add(a, uint32(y)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bh, y, bi)
	a = m.M
	if p == 0 {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		g = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
	g = p
m:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bn = m.G32
	if bm == bn {
		goto G
	}
	an = b + 4
	q = g
	j = 0
	ao = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp
	ap = 0
	h = Fn6211(m, q, an, ao, ap)
	a = m.M
	if j == ap {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	B = 201
	if h == 0 {
		c = B
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = m.G32
	if bq == br {
		goto I
	}
	r = h
	ay = b | 4
	E = 0
	az = -2147483645
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	bs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu
	s = Fn6211(m, r, ay, az, 0)
	a = m.M
	Fn6136(m, E)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if s == 0 {
		c = B
		goto a
	}
	aC = Fn6676(m, l0, s, b+28)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto p
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if aC == 1 {
		goto w
	}
	if aC != 0 {
		c = B
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		c = t
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = t
	goto a
F:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto q
	}
	bj = m.G20
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, af, bk)
	a = m.M
	if bl != 0 {
		goto K
	}
	c = 201
	goto a
q:
	ag = Fn6234(m, y)
	a = m.M
	if ag != 0 {
		g = ag
		goto m
	}
	c = 201
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
G:
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aj {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aj + 1
L:
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ak + 1
M:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	an = b
	q = z
	j = A
	ao = 3
	goto H
I:
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
N:
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
O:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	r = C
	ay = b
	E = D
	az = 4
	goto J
}
func Fn7082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, b, v, bS, w, aj, Q, ak, R, al, S, am, T, an, U, ao int32
	var V, ap, bT, bU, W, aq, X, ar, Y, as, Z, at, aa, au, ab, av int32
	var x, bV, bW, bX, bY, bZ, aw, ac, ax, ad, b0, ay, az, ae, n, o int32
	var b1, b2, b3, b4, aA, b5, aB, aC, h, b6, b7, b8, c, b9, aD, ca int32
	var cb, aE, aF, aG, cc, af, cd, r, aH, aI, ce, cf, cg, aJ, i, ch int32
	var ci, ag, ah, aK, aL, aM, aN, p, aO, f, aP, cj, k, aQ, l, aR int32
	var aS, aT, aU, aV, aW, ck, aX, cl, aY, cm, cn, aZ, a0, a1, co, cp int32
	var cq, cr, a2, a3, a4, a5, a6, cs, a7, ct, a8, cu, cv, j, cw, a9 int32
	var cx, ba, cy, cz, g, bb, bc, s, d, cA, bd, cB, be, cC, cD, bf int32
	var bg, bh, bi, bj, bk, y, z, bl, bm, A, B, bn, bo, bp, bq, e int32
	var br, q, C, bs, bt, D, bu, bv, E, bw, bx, F, by, bz, G, bA int32
	var bB, H, bC, bD, t, I, cE, cF, cG, J, bE, bF, K, bG, bH, L int32
	var bI, bJ, N, bK, bL, O, bM, bN, P, bO, bP, bQ, u int32
	var ai, cH, cI, cJ int64
	_, _ = bX, cG
	bR = m.G0
	b = bR - 128
	m.G0 = b
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	v = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bS
	cH = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	if l3 == 0 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto t
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 86488
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 29034
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, x+105968, b)
	a = m.M
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K == 0 {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		goto h
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		goto i
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bJ
	if bJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bL
	if bL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if O == 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bN
	if bN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if P == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto l
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bP
	if bP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	bQ = m.G1
	Fn6983(m, bQ+85400, 14, bQ+808)
	a = m.M
	u = 0
f:
	m.G0 = b + 128
	return u
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if J == 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bE {
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bF
	if bF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 6
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 86488
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 29034
	cE = m.G16
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, I+105968, b+32)
	a = m.M
	goto d
R:
	t = o + 2
	goto b
S:
	t = o + 3
	goto b
g:
	b5 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[240])))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	h = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if aD == 0 {
		goto T
	}
	ca = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, c, aB, aC)
	a = m.M
	aE = ca
U:
	aF = 0
	if aF <= aE {
		goto V
	}
	e = 22
a:
	br = m.G1
	Fn6983(m, br+85400, e, br+808)
	a = m.M
	q = aF
z:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	if bv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto q
	}
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto q
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	if bB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if H == 0 {
		u = q
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		u = q
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		u = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	u = q
	goto f
A:
	aw = (2 - l2) & 3
	if aw == 0 {
		ae = l2
		goto W
	}
	ac = b + 96 + l2<<2
	ax = aw
	ad = l2
X:
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b0 == 0 {
		t = ad
		goto b
	}
	ay = ad + 1
	az = ax + -1
	if az != 0 {
		ac = ac + 4
		ax = az
		ad = ay
		goto X
	}
	ae = ay
W:
	if uint32(l2+-3) < 3 {
		goto g
	}
	n = b + 96 + ae<<2
	o = ae
Y:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b1 == 0 {
		t = o
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if b2 != 0 {
		goto Z
	}
	t = o + 1
	goto b
O:
	bY = m.G1
	bZ = Fn7083(m, l3, aj, b+64, b+96, l2, w, bY+86488)
	a = m.M
	if bZ < 0 {
		goto d
	}
	goto A
t:
	if l2 != 6 {
		goto Q
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	goto g
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	bT = m.G1
	bU = Fn7083(m, l3, aj, b+64, b+96, l2, w, bT+86488)
	a = m.M
	if bU < 0 {
		goto d
	}
	if 5 < uint32(l2) {
		goto g
	}
	goto A
v:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	goto u
w:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < an {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	goto v
x:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	goto w
y:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	goto x
P:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	goto y
Z:
	b3 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if b3 == 0 {
		goto R
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if b4 == 0 {
		goto S
	}
	aA = o + 4
	if aA != 6 {
		n = n + 16
		o = aA
		goto Y
	}
	goto g
T:
	cb = m.Env.PyObject_SetAttr(m, c, aB, aC)
	a = m.M
	aE = cb
	goto U
V:
	aG = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[241])))
	af = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[242])))
	cd = *(*int32)(unsafe.Add(a, uint32(af)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cc, af, cd)
	a = m.M
	if r == 0 {
		goto am
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		i = r
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aH + 1
	i = r
B:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ci = m.G32
	if ch == ci {
		goto an
	}
	p = i
	aO = b + 64 | 4
	f = 0
	aP = -2147483648
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	cj = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[243])))
	if k == 0 {
		goto ap
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ + 1
aq:
	l = m.Env.PyObject_Vectorcall(m, p, aO, aP, k)
	a = m.M
	if f == 0 {
		goto r
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto r
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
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
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	if l != 0 {
		goto ar
	}
	e = 24
	goto a
am:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto E
	}
	ce = m.G20
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aI, cf)
	a = m.M
	if cg != 0 {
		goto as
	}
	e = 24
	goto a
E:
	aJ = Fn6986(m, af)
	a = m.M
	if aJ != 0 {
		i = aJ
		goto B
	}
	e = 24
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
an:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aK {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK + 1
at:
	aL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aL {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aL + 1
au:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto F
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	p = ag
	aO = b + 64
	f = ah
	aP = 1
	goto ao
G:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	e = bp
	goto a
H:
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		e = A
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	if bo != 0 {
		e = A
		goto a
	}
	bp = A
	bq = B
	goto G
I:
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		e = y
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		e = y
		goto a
	}
	bp = y
	bq = z
	goto G
J:
	if a5 == 0 {
		goto av
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a6 + 1
	d = h
c:
	cA = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[244])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if be == 0 {
		goto aw
	}
	cC = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, d)
	a = m.M
	bf = cC
ax:
	if 0 <= bf {
		goto ay
	}
	A = 29
	B = d
	goto H
ap:
	if f == 0 {
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto s
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	y = 24
	z = p
	goto I
ar:
	ck = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[245])))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cl)+76))
	if aY == 0 {
		goto az
	}
	cm = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aX, l)
	a = m.M
	aZ = cm
aA:
	if 0 <= aZ {
		goto aB
	}
	A = 24
	B = l
	goto H
az:
	cn = m.Env.PyObject_SetAttr(m, c, aX, l)
	a = m.M
	aZ = cn
	goto aA
aB:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto K
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	co = m.G26
	if h == co {
		goto L
	}
	cp = m.G14
	if h == cp {
		goto L
	}
	cq = m.G5
	if h != cq {
		goto aC
	}
L:
	cr = m.G26
	a5 = base.B2i32(h == cr)
	goto J
aC:
	a2 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= a2 {
		a5 = a2
		goto J
	}
	e = 29
	goto a
av:
	cs = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[246])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if a8 == 0 {
		goto aD
	}
	cu = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, a7)
	a = m.M
	j = cu
aE:
	if j != 0 {
		goto aF
	}
	e = 29
	goto a
aD:
	cv = m.Env.PyObject_GetAttr(m, c, a7)
	a = m.M
	j = cv
	goto aE
aF:
	cw = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[247])))
	cx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if ba == 0 {
		goto aG
	}
	cy = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, j, a9)
	a = m.M
	g = cy
aH:
	if g != 0 {
		goto aI
	}
	y = 29
	z = j
	goto I
aG:
	cz = m.Env.PyObject_GetAttr(m, j, a9)
	a = m.M
	g = cz
	goto aH
aI:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto M
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		d = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	if s == 1073741823 {
		d = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		d = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = g
	goto c
aw:
	cD = m.Env.PyObject_SetAttr(m, c, bd, d)
	a = m.M
	bf = cD
	goto ax
ay:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto N
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	bi = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bj {
		q = bi
		goto z
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj + 1
	q = bk
	goto z
}
func Fn7957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7813(m, l0)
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
	Fn7945(m)
	a = m.M
	Fn7800(m, b4+94119, w, b4+2662)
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
	cs = Fn7951(m, l, h)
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
	Fn7800(m, aS+93721, 164, aS+2662)
	a = m.M
	Fn7946(m, l1, b+40, b+36, b+32)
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
	cA = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[248])))
	am = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[249])))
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
	o = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[250])))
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
	Fn7946(m, t, b+28, b+24, b+20)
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
	m.Env.PyErr_SetString(m, cj, ch+67704)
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
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[251])))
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
	aC = Fn7958(m, l0, A, b+44)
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
	aX = Fn7803(m, am)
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
func Fn8614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bR = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	cR = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[253])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 51285
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 29034
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, O+105968, b)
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
	Fn8515(m, bP+51275, 23, bP+1614)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 51285
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 29034
	cO = m.G16
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, X+105968, b+32)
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
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[254])))
	al = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[255])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[256])))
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
	Fn8619(m, r, i, h, j)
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
	Fn8515(m, bA+51275, F, bA+1614)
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
	bY = Fn8615(m, l3, aw, b+64, b+80, l2, N, bX+51285)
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
	bT = Fn8615(m, l3, aw, b+64, b+80, l2, N, bS+51285)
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
	Fn8619(m, r, i, h, j)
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
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[257])))
	bo = Fn8621(m, g, cE)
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
	Fn8619(m, r, i, h, j)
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
	Fn8515(m, an+51275, 32, an+1614)
	a = m.M
	Fn8618(m, r, b+64, b+92, b+88)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[258])))
	aR = Fn8499(m, cm)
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
	cl = Fn8617(m, g)
	a = m.M
	Q = cl
	goto G
y:
	Fn8486(m, aQ)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	ci = m.G34
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = Fn8616(m, r, cj)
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
	aM = Fn8511(m, al)
	a = m.M
	if aM != 0 {
		t = aM
		goto x
	}
aw:
	aQ = 0
	goto y
au:
	Fn8486(m, aS)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	cn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8486(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	co = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn8486(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	Fn8619(m, r, i, h, j)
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
	cz = Fn8620(m, d, c, 0)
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
	bq = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[256])))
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
	au = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[259])))
	bt = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bt {
		S = au
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bt + 1
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[259])))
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
	bs = Fn8622(m, cK)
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
func Fn9021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	df = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[260])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S + 37146
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S + 106588
	b1 = m.G16
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, S+105968, b+16)
	a = m.M
b:
	bP = m.G1
	Fn8790(m, bP+37136, 359, bP+1770)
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
	Fn8790(m, bE+37136, g, bE+1770)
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
	ay = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[261])))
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
	bT = Fn8950(m, l3, l1+l2<<2, b+80, ag, b+76, l2, ae, bS+37146, ag)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 37146
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q + 106588
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, Q+105968, b+48)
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
	aC = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[262])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[263])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[264])))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[265])))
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
	ck = m.Env.PyErr_Format(m, cj, ch+77045, b)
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
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[269])))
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
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = da
	db = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[272])))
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
	X = Fn9004(m, b+80, 6, dc+dd+de+3, bo<<(uint(aq)%32)>>(uint(ar)%32)+int32(uint32(bo)>>(uint(as)%32))&at|(bn<<(uint(aq)%32)>>(uint(ar)%32)+int32(uint32(bn)>>(uint(as)%32))&at)|(bp<<(uint(aq)%32)>>(uint(ar)%32)+int32(uint32(bp)>>(uint(as)%32))&at))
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
	Fn8790(m, bf+35005, be, bf+1770)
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
	cD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[273])))
	cE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[274])))
	cF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[275])))
	cG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[276])))
	cH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[277])))
	A = Fn9023(m, cD, cC+4992, cE, t, cF, cG, cH)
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
	aL = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[266])))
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
	T = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[267])))
	aj = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[268])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[278])))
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
	U = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[279])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[280])))
	if a0 < 1 {
		goto ap
	}
	cz = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if cz == 36 {
		a1 = m.G1
		a2 = a0 + -1
		*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[280]))) = a2
		o = *(*int32)(unsafe.Add(a, uint32(a1+979956+a2<<2)+2616))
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
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[281])))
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
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[281])))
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
func Fn9749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, bx, b, by, C, D, K, bz, bA, q, w, bB, bC, bD, x, L int32
	var d, bE, N, bF, O, bG, y, bH, bI, bJ, P, Q, bK, e, R, bL int32
	var S, bM, T, bN, bO, u, bP, bQ, c, U, V, W, X, Y, Z, bR int32
	var aa, bS, ab, bT, bU, k, bV, ac, bW, ad, bX, bY, ae, af, ag, bZ int32
	var ah, b0, ai, b1, b2, l, b3, aj, b4, ak, b5, b6, al, am, an, b7 int32
	var ao, b8, ap, b9, ca, g, cb, cc, cd, ce, aq, ar, E, as, at, au int32
	var av, aw, ax, ay, az, cf, z, cg, aA, ch, ci, h, aB, aC, aD, cj int32
	var ck, r, aE, F, aF, aG, aH, cl, aI, cm, aJ, cn, co, aK, aL, aM int32
	var cp, aN, cq, aO, cr, cs, ct, cu, aP, aQ, cv, aR, cw, aS, cx, cy int32
	var cz, cA, aT, cB, aU, cC, cD, cE, cF, aV, cG, aW, cH, aX, cI, cJ int32
	var i, aY, aZ, a0, cK, cL, s, a1, G, a2, a3, a4, cM, a5, cN, a6 int32
	var cO, cP, a7, a8, a9, cQ, ba, cR, bb, cS, cT, j, bc, bd, be, cU int32
	var cV, t, bf, H, bg, bh, bi, cW, bj, cX, bk, cY, cZ, bl, bm, bn int32
	var bo, bp, n, o, bq, br, f, bs, c0, I, A, bt, p, B, bu, bv int32
	var bw, v int32
	var c1 int64
	_, _ = bD, bJ
	J = 0
	bx = m.G0
	b = bx - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	by = m.G1
	c1 = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c1
	if l3 == J {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 772
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 106588
	bH = m.G16
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, y+105968, b)
	a = m.M
b:
	bw = m.G1
	Fn9627(m, bw+762, 173, bw+3039)
	a = m.M
	v = 0
d:
	m.G0 = b + 64
	return v
n:
	if e == 0 {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
C:
	bL = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[283])))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if T == 0 {
		goto D
	}
	bN = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, S)
	a = m.M
	u = bN
E:
	if u == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, bQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto p
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		goto q
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	if X != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto r
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if c == 0 {
		goto o
	}
	bR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[285])))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if ab == 0 {
		goto G
	}
	bT = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	k = bT
H:
	if k != 0 {
		goto I
	}
	f = 180
a:
	bs = m.G1
	Fn9627(m, bs+762, f, bs+3039)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	I = c0
	A = 0
J:
	if 1073741823 < I {
		p = A
		goto e
	}
	bt = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		p = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = A
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		v = p
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		v = p
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		v = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = p
	goto d
K:
	bK = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	e = bK
	goto n
L:
	if q == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
g:
	bE = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[283])))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if O == 0 {
		goto K
	}
	bG = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	e = bG
	goto n
l:
	if l2 != 1 {
		goto B
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	d = x
	goto g
m:
	bz = m.G1
	bA = Fn9728(m, l3, l1+l2<<2, b+56, b+52, l2, C, bz+772)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bA < 0 {
		goto L
	}
	if l2 != 0 {
		d = q
		goto g
	}
	if q != 0 {
		d = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 772
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 106588
	bB = m.G16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, w+105968, b+32)
	a = m.M
	goto b
A:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto m
c:
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		f = o
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br != 0 {
		f = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = o
	goto a
s:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	cf = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[286])))
	if ax == 0 {
		goto O
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aA == 0 {
		goto P
	}
	ch = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, z)
	a = m.M
	h = ch
Q:
	aB = 183
	if h == 0 {
		f = aB
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
R:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	r = m.Env.PyObject_VectorcallMethod(m, ck, b+56, int32(-2147483647), aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto h
	}
	F = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		aG = F
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF
S:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if r == 0 {
		f = aB
		goto a
	}
	cl = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[286])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cm)+76))
	if aJ == 0 {
		goto T
	}
	cn = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, c, aI, r)
	a = m.M
	aK = cn
U:
	if 0 <= aK {
		goto V
	}
	n = r
	o = 183
	goto c
u:
	p = 0
	goto e
o:
	aw = m.G1
	Fn9627(m, aw+762, 179, aw+3039)
	a = m.M
	goto u
D:
	bO = m.Env.PyObject_GetAttr(m, d, S)
	a = m.M
	u = bO
	goto E
F:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto i
	}
	E = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		at = E
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto i
	}
	at = as
W:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	av = m.G1
	Fn9627(m, av+762, 179, av+3039)
	a = m.M
	goto u
G:
	bU = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	k = bU
	goto H
I:
	bV = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[285])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bW)+76))
	if ad == 0 {
		goto X
	}
	bX = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, c, ac, k)
	a = m.M
	ae = bX
Y:
	if 0 <= ae {
		goto Z
	}
	n = k
	o = 180
	goto c
X:
	bY = m.Env.PyObject_SetAttr(m, c, ac, k)
	a = m.M
	ae = bY
	goto Y
Z:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto v
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	bZ = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[288])))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if ai == 0 {
		goto aa
	}
	b1 = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, d, ah)
	a = m.M
	l = b1
ab:
	if l != 0 {
		goto ac
	}
	f = 181
	goto a
aa:
	b2 = m.Env.PyObject_GetAttr(m, d, ah)
	a = m.M
	l = b2
	goto ab
ac:
	b3 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[288])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if ak == 0 {
		goto ad
	}
	b5 = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, l)
	a = m.M
	al = b5
ae:
	if 0 <= al {
		goto af
	}
	n = l
	o = 181
	goto c
ad:
	b6 = m.Env.PyObject_SetAttr(m, c, aj, l)
	a = m.M
	al = b6
	goto ae
af:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	b7 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[286])))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if ap == 0 {
		goto ag
	}
	b9 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, d, ao)
	a = m.M
	g = b9
ah:
	if g != 0 {
		goto ai
	}
	f = 182
	goto a
ag:
	ca = m.Env.PyObject_GetAttr(m, d, ao)
	a = m.M
	g = ca
	goto ah
ai:
	cb = m.G26
	if g == cb {
		goto x
	}
	cc = m.G14
	if g == cc {
		goto x
	}
	cd = m.G5
	if g != cd {
		goto aj
	}
x:
	ce = m.G26
	ax = base.B2i32(g == ce)
	goto s
aj:
	aq = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aq {
		ax = aq
		goto s
	}
	n = g
	o = 182
	goto c
f:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if bo <= 1073741823 {
		goto ak
	}
	p = c
	goto e
O:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if aU == 0 {
		goto al
	}
	cC = m.G5
	cD = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, z, cC)
	a = m.M
	aV = cD
am:
	if 0 <= aV {
		goto an
	}
	f = 186
	goto a
P:
	ci = m.Env.PyObject_GetAttr(m, d, z)
	a = m.M
	h = ci
	goto Q
T:
	co = m.Env.PyObject_SetAttr(m, c, aI, r)
	a = m.M
	aK = co
	goto U
V:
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
	cp = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[289])))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cq)+76))
	if aO == 0 {
		goto ao
	}
	cr = m.G5
	cs = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, cr)
	a = m.M
	aP = cs
ap:
	aQ = 184
	if aP < 0 {
		f = aQ
		goto a
	}
	cv = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[290])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cw)+76))
	if aS == 0 {
		goto aq
	}
	cx = m.G5
	cy = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, c, aR, cx)
	a = m.M
	aT = cy
ar:
	if 0 <= aT {
		goto f
	}
	f = aQ
	goto a
ao:
	ct = m.G5
	cu = m.Env.PyObject_SetAttr(m, c, aN, ct)
	a = m.M
	aP = cu
	goto ap
aq:
	cz = m.G5
	cA = m.Env.PyObject_SetAttr(m, c, aR, cz)
	a = m.M
	aT = cA
	goto ar
al:
	cE = m.G5
	cF = m.Env.PyObject_SetAttr(m, c, z, cE)
	a = m.M
	aV = cF
	goto am
an:
	cG = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[289])))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aX == 0 {
		goto as
	}
	cI = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, d, aW)
	a = m.M
	i = cI
at:
	aY = 187
	if i == 0 {
		f = aY
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ + 1
au:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	s = m.Env.PyObject_VectorcallMethod(m, cL, b+56, int32(-2147483647), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto j
	}
	G = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		a3 = G
		goto av
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2
av:
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if s == 0 {
		f = aY
		goto a
	}
	cM = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[289])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if a6 == 0 {
		goto aw
	}
	cO = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, s)
	a = m.M
	a7 = cO
ax:
	if 0 <= a7 {
		goto ay
	}
	n = s
	o = 187
	goto c
as:
	cJ = m.Env.PyObject_GetAttr(m, d, aW)
	a = m.M
	i = cJ
	goto at
aw:
	cP = m.Env.PyObject_SetAttr(m, c, a5, s)
	a = m.M
	a7 = cP
	goto ax
ay:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto z
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	cQ = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[290])))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if bb == 0 {
		goto az
	}
	cS = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, d, ba)
	a = m.M
	j = cS
aA:
	bc = 188
	if j == 0 {
		f = bc
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bd + 1
aB:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	t = m.Env.PyObject_VectorcallMethod(m, cV, b+56, int32(-2147483647), be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		goto k
	}
	H = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		bh = H
		goto aC
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto k
	}
	bh = bg
aC:
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if t == 0 {
		f = bc
		goto a
	}
	cW = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[290])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cX)+76))
	if bk == 0 {
		goto aD
	}
	cY = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, bj, t)
	a = m.M
	bl = cY
aE:
	if 0 <= bl {
		goto aF
	}
	n = t
	o = 188
	goto c
az:
	cT = m.Env.PyObject_GetAttr(m, d, ba)
	a = m.M
	j = cT
	goto aA
aD:
	cZ = m.Env.PyObject_SetAttr(m, c, bj, t)
	a = m.M
	bl = cZ
	goto aE
aF:
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bm {
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bn
	if bn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto f
ak:
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	I = bp
	A = c
	goto J
}
func Fn12088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	cA = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[292])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 86488
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 29034
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, z+105968, b)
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
	Fn11719(m, bG+83121, 1269, bG+1278)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 86488
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29034
	cx = m.G16
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, G+105968, b+32)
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
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[293])))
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
	Fn11719(m, bx+83121, v, bx+1278)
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
	bP = Fn11904(m, l3, aa, b+64, b+56, l2, y, bO+86488)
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
	bK = Fn11904(m, l3, aa, b+64, b+56, l2, y, bJ+86488)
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
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[295])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[296])))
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
	Fn11719(m, bu+83121, br, bu+1278)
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
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[297])))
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
	Fn11719(m, bi+83121, j, bi+1278)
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
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[298])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[296])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[296])))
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
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[299])))
	g = Fn11714(m, ci)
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
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[300])))
	cl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cm = m.G33
	if cl == cm {
		p = C
		goto at
	}
	aV = Fn11905(m, C, ck)
	a = m.M
	if aV == 0 {
		q = S
		goto A
	}
	p = aV
at:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[301])))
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
	Fn11719(m, a0+83121, 1301, a0+1278)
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
	u = Fn11712(m, t, a7, a8)
	a = m.M
	Fn11678(m, V)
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
	Fn11753(m, u, W, W, W)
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
func Fn12104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	cP = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[303])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 81683
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 29034
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, Q+105968, b)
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
	Fn11719(m, bO+81629, 1443, bO+1278)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 81683
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 29034
	cM = m.G16
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, Z+105968, b+32)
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
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[304])))
	aj = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[305])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[306])))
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
	e = Fn11712(m, G, aP, aQ)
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
	H = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[307])))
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
	bX = Fn11904(m, l3, au, b+64, b+56, l2, P, bW+81683)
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
	bS = Fn11904(m, l3, au, b+64, b+56, l2, P, bR+81683)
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
	Fn11719(m, bD+81629, J, bD+1278)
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
	aH = Fn11726(m, aj)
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
	Fn11678(m, D)
	a = m.M
	Fn11678(m, B)
	a = m.M
	Fn11678(m, C)
	a = m.M
	cG = m.G4
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = Fn11918(m, n, cH)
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
	Fn11912(m, n, p, S, q)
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
	bc = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[308])))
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
	be = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[308])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[308])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[308])))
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
	c = Fn12012(m, i, r)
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
	d = Fn12006(m, j, t)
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
	Fn11912(m, n, p, S, q)
	a = m.M
	I = e
	J = E
	goto e
}
func Fn12116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bT = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	cL = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[310])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 54722
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 29034
	bW = m.G16
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, J+105968, b)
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
	Fn11719(m, bR+54672, 1628, bR+1278)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 54722
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 29034
	cI = m.G16
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, T+105968, b+32)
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
	as = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[311])))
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
	Fn11719(m, bE+54672, h, bE+1278)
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
	b0 = Fn11904(m, l3, ai, b+56, b+72, l2, I, bZ+54722)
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
	bV = Fn11904(m, l3, ai, b+56, b+72, l2, I, bU+54722)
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
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[312])))
	aD = Fn11997(m, cd, d)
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
	aE = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[313])))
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
	aH = Fn11950(m, d, o)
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
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[311])))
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
	cm = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[304])))
	ae = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[314])))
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
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[315])))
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
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[316])))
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
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[317])))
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
	aY = Fn11726(m, ae)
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
	j = Fn11712(m, y, a7, a8)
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
	bh = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[311])))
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
		cG = Fn12079(m, k, d)
		a = m.M
		L = cG
		goto G
	}
aB:
	cH = Fn12080(m, k, d)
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
func Fn12128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b7, b, b8, aa, ab, av, b9, ca, n, O, cb, cc, cd, P, aw int32
	var g, ax, ay, ce, cf, c, az, aA, Q, cg, ch, ci, aB, aC, aD, cj int32
	var ck, aE, aF, R, aG, cl, ac, S, aH, cm, aI, ad, aJ, aK, v, cn int32
	var co, cp, cq, aL, aM, cr, cs, ct, T, aN, U, aO, ae, aP, aQ, af int32
	var aR, aS, w, x, y, aT, aU, e, aV, aW, cu, cv, V, j, aX, cw int32
	var s, cx, z, cy, cz, aY, aZ, a0, a1, a2, a3, f, d, h, cA, cB int32
	var cC, cD, a4, a5, cE, a6, cF, a7, cG, a8, cH, cI, cJ, cK, cL, cM int32
	var a9, ba, cN, cO, bb, bc, cP, ag, cQ, A, bd, be, cR, cS, cT, bf int32
	var i, cU, ah, cV, bg, cW, cX, cY, cZ, t, bh, c0, c1, ai, aj, bi int32
	var bj, bk, bl, u, B, bm, bn, C, bo, bp, bq, br, bs, bt, ak, bu int32
	var bv, k, W, D, E, bw, bx, by, al, am, X, bz, bA, c2, c3, c4 int32
	var c5, c6, F, bB, bC, bD, bE, bF, an, ao, ap, bG, o, bH, bI, bJ int32
	var Y, bK, bL, bM, bN, bO, aq, ar, G, as, H, bP, bQ, bR, bS, bT int32
	var bU, at, I, J, K, L, bV, bW, p, q, r, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, l, Z, b5, b6, N int32
	var c7 int64
	_, _, _, _, _ = cd, ci, cq, ct, c6
	au = 0
	b7 = m.G0
	b = b7 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	b8 = m.G1
	c7 = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c7
	if l3 == au {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto a
	}
	if aa == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 76025
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q + 106588
	cg = m.G16
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, Q+105968, b+48)
	a = m.M
a:
	b3 = m.G1
	Fn11719(m, b3+76007, 1895, b3+1278)
	a = m.M
	N = 0
c:
	m.G0 = b + 112
	return N
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z == 0 {
		N = l
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		N = l
		goto c
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b6
	if b6 != 0 {
		N = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	N = l
	goto c
d:
	b4 = m.G1
	Fn11719(m, b4+76007, 1908, b4+1278)
	a = m.M
	l = 0
	goto b
R:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = m.G13
	if aD == cj {
		goto S
	}
	ck = m.G11
	if aD != ck {
		goto T
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aE != 3 {
		v = aE
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aG {
		ac = aF
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aG + 1
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = cl
U:
	S = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aH {
		aI = ac
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aH + 1
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = cm
V:
	ad = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aJ <= 1073741823 {
		aQ = S
		af = ad
		aR = R
		aS = aJ
		goto t
	}
	w = S
	x = ad
	y = R
u:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		f = w
		d = x
		h = y
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU == 0 {
		a0 = w
		a1 = c
		a2 = x
		a3 = y
		goto v
	}
	f = w
	d = x
	h = y
e:
	cA = m.G26
	if f == cA {
		goto w
	}
	cB = m.G14
	if f == cB {
		goto w
	}
	cC = m.G5
	if f != cC {
		goto W
	}
w:
	cD = m.G26
	a5 = base.B2i32(f == cD)
X:
	if a5 != 0 {
		goto Y
	}
	cE = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < a6 {
		goto Z
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = a6 + 1
Z:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	cG = m.G5
	if 1073741823 < a7 {
		k = cG
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	cH = m.G5
	if a8 != 0 {
		k = cH
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cI = m.G5
	k = cI
h:
	W = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if W != 0 {
		goto aa
	}
	D = k
	E = 1913
f:
	bw = m.G1
	Fn11719(m, bw+76007, E, bw+1278)
	a = m.M
	I = f
	J = D
	K = 0
	L = h
x:
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bV {
		p = I
		q = J
		r = K
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bW
	if bW != 0 {
		p = I
		q = J
		r = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	p = I
	q = J
	r = K
i:
	if p == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if q == 0 {
		l = r
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		l = r
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		l = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = r
	goto b
ab:
	if n == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
k:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
ac:
	ay = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	c = m.Env.PyObject_VectorcallMethod(m, cf, b+104, int32(-2147483646), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if c != 0 {
		goto R
	}
	goto d
q:
	if l2 != 1 {
		goto Q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	g = P
	goto k
r:
	b9 = m.G1
	ca = Fn11904(m, l3, l1+l2<<2, b+104, b+100, l2, aa, b9+76025)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ca < 0 {
		goto ab
	}
	if l2 != 0 {
		g = n
		goto k
	}
	if n != 0 {
		g = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O + 76025
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O + 106588
	cb = m.G16
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, O+105968, b+80)
	a = m.M
	goto a
P:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	goto r
g:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
z:
	if H == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	if G == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	bU = m.G1
	Fn11719(m, bU+76007, bP, bU+1278)
	a = m.M
	at = 0
	if as == at {
		p = aq
		q = ar
		r = at
		goto i
	}
	I = aq
	J = ar
	K = at
	L = as
	goto x
A:
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bN {
		goto B
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bO
	if bO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
B:
	aq = bM
	ar = bI
	G = bH
	as = bJ
	H = bK
	bP = bL
	goto z
C:
	bG = 1908
	o = 0
	if ao == o {
		aq = o
		ar = o
		G = an
		as = o
		H = ap
		bP = bG
		goto z
	}
	bH = an
	bI = o
	bJ = o
	Y = ao
	bK = ap
	bL = bG
	bM = o
	goto A
D:
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto E
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	an = bD
	ao = bC
	ap = bB
	goto C
n:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto F
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	c2 = Fn11979(m)
	a = m.M
	if c2 != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	c3 = m.G1
	c4 = m.G34
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, c3+55203, b+32)
	a = m.M
af:
	F = 0
	if j == F {
		an = F
		ao = X
		ap = F
		goto C
	}
	bB = F
	bC = X
	bD = F
	goto D
v:
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	f = a0
	d = a2
	h = a3
	goto e
T:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto G
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(cv)+112))
	j = m.T0[V].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j != 0 {
		goto ag
	}
	aX = 0
	al = cu + 29034
	am = aX
	X = aX
	goto n
t:
	*(*int32)(unsafe.Add(a, uint32(af))) = aS + 1
	w = aQ
	x = af
	y = aR
	goto u
ah:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aN + 1
ai:
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aO {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aO + 1
aj:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741824 <= aP {
		w = U
		x = ae
		y = T
		goto u
	}
	aQ = U
	af = ae
	aR = T
	aS = aP
	goto t
s:
	if v < 4 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	cn = m.G1
	co = m.G34
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, cn+106052, b)
	a = m.M
	goto g
S:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aK == 3 {
		goto ah
	}
	v = aK
	goto s
ak:
	if v < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	aL = m.G1
	if v == 1 {
		goto al
	}
	aM = 29034
am:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + aM
	cr = m.G34
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, aL+55203, b+16)
	a = m.M
	goto g
al:
	aM = 106588
	goto am
ag:
	cw = m.G1
	s = m.T0[V].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if s == 0 {
		al = cw + 106588
		am = 1
		X = 0
		goto n
	}
	cx = m.G1
	z = m.T0[V].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if z == 0 {
		al = cx + 29034
		am = 2
		X = s
		goto n
	}
	cy = m.T0[V].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cz = Fn11980(m, cy, 3)
	a = m.M
	if !(0 <= cz) {
		bB = z
		bC = s
		bD = e
		goto D
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		f = s
		d = z
		h = j
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		f = s
		d = z
		h = j
		goto e
	}
	a0 = s
	a1 = e
	a2 = z
	a3 = j
	goto v
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bx + 1
an:
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = h
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = by + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = k
	I = f
	J = k
	K = W
	L = h
	goto x
W:
	a4 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= a4 {
		a5 = a4
		goto X
	}
	D = d
	E = 1909
	goto f
Y:
	cJ = m.G26
	if d == cJ {
		goto H
	}
	cK = m.G14
	if d == cK {
		goto H
	}
	cL = m.G5
	if d != cL {
		goto ap
	}
H:
	cM = m.G26
	ba = base.B2i32(d == cM)
aq:
	if ba == 0 {
		goto ar
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[319])))
	bb = m.Env.PySequence_Contains(m, d, cO)
	a = m.M
	if bb < 0 {
		goto I
	}
	if bb != 1 {
		k = d
		goto h
	}
ar:
	bc = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[304])))
	ag = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[299])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ag, cQ)
	a = m.M
	if A == 0 {
		goto as
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		i = A
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bd + 1
	i = A
J:
	cU = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[321])))
	cV = m.G5
	if ah == cV {
		goto at
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(bg)+84))
	cX = m.G33
	if bg == cX {
		goto K
	}
	if cW&268435456 == 0 {
		goto K
	}
at:
	cY = m.Env.PyNumber_Remainder(m, ah, g)
	a = m.M
	t = cY
au:
	if t != 0 {
		goto av
	}
	bh = 0
	bH = bh
	bI = d
	bJ = h
	Y = i
	bK = bh
	bL = 1912
	bM = f
	goto A
I:
	D = d
	E = 1911
	goto f
ap:
	a9 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if a9 < 0 {
		goto I
	}
	ba = a9
	goto aq
L:
	D = d
	E = 1912
	goto f
as:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto aw
	}
	cR = m.G20
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, be, cS)
	a = m.M
	if cT == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	bf = Fn11726(m, ag)
	a = m.M
	if bf == 0 {
		goto L
	}
	i = bf
	goto J
K:
	cZ = m.Env.PyUnicode_Format(m, ah, g)
	a = m.M
	t = cZ
	goto au
av:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c1 = m.G32
	if c0 == c1 {
		goto ax
	}
	u = 0
	B = i
	bm = b + 108
	bn = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	C = Fn11712(m, B, bm, bn)
	a = m.M
	if u == 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bp
	if bp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto M
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		goto N
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bt
	if bt != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	if C == 0 {
		goto p
	}
	ak = 0
	Fn11753(m, C, ak, ak, ak)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto p
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	D = d
	E = 1912
	goto f
ax:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bi {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bi + 1
az:
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bj {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bj + 1
aA:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto O
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	u = aj
	B = ai
	bm = b + 104
	bn = 2
	goto ay
}
func Fn12144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, bQ, c, bR, Z, aa, as, bS, bT, x, N, bU, bV, bW, O, at int32
	var A, au, P, av, bX, aw, ax, E, bY, Q, bZ, b0, b1, ay, az, ab int32
	var b2, aA, aB, aC, aD, aE, aF, b, aG, b3, R, b4, aH, b5, aI, b6 int32
	var b7, t, S, ac, ad, ae, af, b8, b9, aJ, ca, aK, cb, cc, ag, cd int32
	var aL, ah, ce, aM, cf, cg, q, ch, F, ci, aN, cj, aO, ck, cl, r int32
	var cm, aP, aQ, aR, T, aS, cn, aT, aU, B, co, cp, aV, aW, aX, aY int32
	var u, aZ, a0, cq, G, cr, cs, ct, cu, cv, k, a1, a2, a3, a4, cw int32
	var cx, ai, cy, cz, cA, cB, H, a5, a6, a7, cC, a8, cD, cE, a9, cF int32
	var aj, d, ba, bb, cG, cH, cI, cJ, bc, bd, cK, be, y, bf, cL, bg int32
	var ak, cM, bh, cN, cO, s, cP, U, V, cQ, cR, cS, cT, bi, cU, bj int32
	var cV, cW, j, cX, bk, bl, bm, W, bn, cY, bo, bp, C, cZ, c0, bq int32
	var br, bs, bt, v, bu, bv, c1, I, c2, c3, c4, c5, c6, l, bw, bx int32
	var by, bz, c7, c8, al, c9, da, db, dc, J, X, bA, bB, dd, bC, de int32
	var df, bD, dg, bE, w, bF, bG, K, dh, di, dj, am, dk, an, e, f int32
	var g, h, i, bH, ao, ap, aq, n, o, p, bI, bJ, D, z, bK, bL int32
	var Y, bM, bN, L int32
	var dl, bO, bP int64
	_, _, _, _, _, _, _ = bW, bY, b1, co, cF, cZ, dg
	ar = 0
	bQ = m.G0
	c = bQ - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ar
	bR = m.G1
	dl = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dl
	if l3 == ar {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto c
	}
	if Z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 62884
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q + 106588
	bZ = m.G16
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, Q+105968, c)
	a = m.M
c:
	aF = m.G1
	Fn11719(m, aF+62795, 2092, aF+1278)
	a = m.M
	L = 0
d:
	m.G0 = c + 80
	return L
e:
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto m
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if Y == 0 {
		L = z
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		L = z
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		L = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	L = z
	goto d
b:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		D = o
		z = p
		goto e
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		D = o
		z = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	D = o
	z = p
	goto e
n:
	if ao == 0 {
		D = ap
		z = aq
		goto e
	}
	n = ao
	o = ap
	p = aq
	goto b
a:
	Fn11678(m, f)
	a = m.M
	Fn11678(m, h)
	a = m.M
	bH = m.G1
	Fn11719(m, bH+62795, i, bH+1278)
	a = m.M
	ao = e
	ap = g
	aq = 0
	goto n
F:
	b8 = m.G5
	if t == b8 {
		goto G
	}
	b9 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[335])))
	ca = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aK == 0 {
		goto H
	}
	cb = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, t, aJ)
	a = m.M
	ag = cb
I:
	if ag != 0 {
		ao = t
		ap = b
		aq = ag
		goto n
	}
	e = t
	f = 0
	g = b
	h = S
	i = 2111
	goto a
f:
	e = 0
	f = ac
	g = ad
	h = ae
	i = af
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		R = A
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aG + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = b3
J:
	b4 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[325])))
	b5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aI == 0 {
		goto K
	}
	b6 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, R, aH)
	a = m.M
	t = b6
L:
	S = 0
	if t != 0 {
		goto F
	}
	ac = 0
	ad = b
	ae = S
	af = 2109
	goto f
p:
	ab = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(P)+152))
	aA = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, P, ab)
	a = m.M
	if aA != 0 {
		b = aA
		goto o
	}
	aB = 2092
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD <= 1073741823 {
		goto M
	}
	ac = ab
	ad = aC
	ae = 0
	af = aB
	goto f
N:
	if x == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
g:
	au = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[323])))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[324])))
	if av < 1 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if bX != 12 {
		goto p
	}
	aw = m.G1
	ax = av + -1
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[324]))) = ax
	E = *(*int32)(unsafe.Add(a, uint32(aw+1021700+ax<<2)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(E))) = 0
	bY = m.Env.PyObject_Init(m, E, P)
	a = m.M
	m.Env.PyObject_GC_Track(m, E)
	a = m.M
	b = E
	goto o
k:
	if l2 != 1 {
		goto E
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = O
	A = O
	goto g
l:
	bS = m.G1
	bT = Fn11904(m, l3, l1+l2<<2, c+64, c+76, l2, Z, bS+62884)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bT < 0 {
		goto N
	}
	if l2 != 0 {
		A = x
		goto g
	}
	if x != 0 {
		A = x
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N + 62884
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = N + 106588
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, N+105968, c+32)
	a = m.M
	goto c
D:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = as + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aa
	goto l
M:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	ac = ab
	ad = aE
	ae = 0
	af = aB
	goto f
K:
	b7 = m.Env.PyObject_GetAttr(m, R, aH)
	a = m.M
	t = b7
	goto L
G:
	cd = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[326])))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aM == 0 {
		goto Q
	}
	cf = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, ah, aL)
	a = m.M
	q = cf
R:
	ch = m.G5
	F = 2113
	if q != 0 {
		goto S
	}
	e = ch
	f = 0
	g = b
	h = S
	i = F
	goto a
H:
	cc = m.Env.PyObject_GetAttr(m, t, aJ)
	a = m.M
	ag = cc
	goto I
Q:
	cg = m.Env.PyObject_GetAttr(m, ah, aL)
	a = m.M
	q = cg
	goto R
S:
	ci = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[327])))
	cj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aO == 0 {
		goto T
	}
	ck = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, q, aN)
	a = m.M
	r = ck
U:
	cm = m.G5
	if r == 0 {
		e = cm
		f = q
		g = b
		h = S
		i = F
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto q
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	aR = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[328])))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[329])))
	if aS < 1 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if cn != 20 {
		goto r
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[329]))) = aU
	B = *(*int32)(unsafe.Add(a, uint32(aT+1021700+aU<<2)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 0
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(B))) = bO
	co = m.Env.PyObject_Init(m, B, T)
	a = m.M
	m.Env.PyObject_GC_Track(m, B)
	a = m.M
	u = B
V:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aZ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ + 1
W:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a0 + 1
X:
	cq = m.G2
	G = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[330])))
	cs = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[331])))
	ct = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[332])))
	cu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[333])))
	cv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[334])))
	k = Fn11923(m, cr, cq+6686, cs, u, ct, cu, cv)
	a = m.M
	if k == 0 {
		H = u
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto t
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+60)))
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(cx)
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ai
	if cw == ai {
		goto Y
	}
	cy = m.G1
	cz = m.G34
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	m.Env.PyErr_SetString(m, cA, cy+57644)
	a = m.M
	cB = m.G5
	e = cB
	f = k
	g = b
	h = ai
	i = F
	goto a
T:
	cl = m.Env.PyObject_GetAttr(m, q, aN)
	a = m.M
	r = cl
	goto U
i:
	e = an
	f = 0
	g = b
	h = r
	i = a5
	goto a
Y:
	a9 = m.G5
	cF = Fn11735(m, k, a9, c+64)
	a = m.M
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(aj)
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if d == aj {
		e = a9
		f = k
		g = b
		h = aj
		i = F
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	cG = m.G26
	if d == cG {
		goto v
	}
	cH = m.G14
	if d == cH {
		goto v
	}
	cI = m.G5
	if d != cI {
		goto Z
	}
v:
	cJ = m.G26
	be = base.B2i32(d == cJ)
aa:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if be == 0 {
		goto ab
	}
	if 1073741823 < y {
		goto w
	}
	bf = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	cL = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[326])))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if bh == 0 {
		goto ac
	}
	cN = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, ak, bg)
	a = m.M
	s = cN
ad:
	cP = m.G5
	U = 2114
	V = 0
	if s != 0 {
		goto ae
	}
	e = cP
	f = 0
	g = b
	h = V
	i = U
	goto a
h:
	a5 = 2113
	a6 = m.G1
	Fn11719(m, a6+35908, a5, a6+1278)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	cC = m.G5
	if 1073741823 < a7 {
		an = cC
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	cD = m.G5
	if a8 != 0 {
		an = cD
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	cE = m.G5
	an = cE
	goto i
r:
	cp = *(*int32)(unsafe.Add(a, uint32(T)+152))
	aV = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, T, 0)
	a = m.M
	if aV != 0 {
		u = aV
		goto V
	}
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		H = aW
		goto h
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	H = aY
	goto h
Z:
	bc = 0
	bd = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	cK = m.G5
	if bc <= bd {
		be = bd
		goto aa
	}
	e = cK
	f = bc
	g = b
	h = d
	i = F
	goto a
x:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	dk = m.G5
	n = dk
	o = b
	p = am
	goto b
ae:
	cT = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[338])))
	cU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if bj == 0 {
		goto af
	}
	cV = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, s, bi)
	a = m.M
	j = cV
ag:
	cX = m.G5
	if j != 0 {
		goto ah
	}
	e = cX
	f = 0
	g = b
	h = s
	i = U
	goto a
ab:
	cQ = m.G5
	if 1073741823 < y {
		n = cQ
		o = b
		p = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
	cR = m.G5
	if y == 1073741823 {
		n = cR
		o = b
		p = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	cS = m.G5
	if y == 0 {
		am = d
		goto x
	}
	n = cS
	o = b
	p = d
	goto b
ac:
	cO = m.Env.PyObject_GetAttr(m, ak, bg)
	a = m.M
	s = cO
	goto ad
af:
	cW = m.Env.PyObject_GetAttr(m, s, bi)
	a = m.M
	j = cW
	goto ag
ah:
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto y
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	bm = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[339])))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[340])))
	if bn < 1 {
		goto z
	}
	cY = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if cY != 20 {
		goto z
	}
	bo = m.G1
	bp = bn + -1
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[340]))) = bp
	C = *(*int32)(unsafe.Add(a, uint32(bo+1021700+bp<<2)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 0
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(C))) = bP
	cZ = m.Env.PyObject_Init(m, C, W)
	a = m.M
	m.Env.PyObject_GC_Track(m, C)
	a = m.M
	v = C
ai:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bu {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bu + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bv + 1
ak:
	c1 = m.G2
	I = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[330])))
	c3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[342])))
	c4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[332])))
	c5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[333])))
	c6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[334])))
	l = Fn11923(m, c2, c1+6687, c3, v, c4, c5, c6)
	a = m.M
	if l == 0 {
		J = v
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto A
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto B
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+60)))
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(c8)
	al = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = al
	if c7 != al {
		c9 = m.G1
		da = m.G34
		db = *(*int32)(unsafe.Add(a, uint32(da)))
		m.Env.PyErr_SetString(m, db, c9+57644)
		a = m.M
		dc = m.G5
		e = dc
		f = al
		g = b
		h = l
		i = U
		goto a
	}
	bD = m.G5
	dg = Fn11735(m, l, bD, c+64)
	a = m.M
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(bE)
	w = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if w != 0 {
		goto al
	}
	e = bD
	f = bE
	g = b
	h = l
	i = U
	goto a
j:
	X = 2114
	bA = m.G1
	Fn11719(m, bA+35908, X, bA+1278)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	dd = m.G5
	if 1073741823 < bB {
		e = dd
		f = j
		g = b
		h = V
		i = X
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	de = m.G5
	if bC != 0 {
		e = de
		f = j
		g = b
		h = V
		i = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	df = m.G5
	e = df
	f = j
	g = b
	h = V
	i = X
	goto a
z:
	c0 = *(*int32)(unsafe.Add(a, uint32(W)+152))
	bq = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, W, 0)
	a = m.M
	if bq != 0 {
		v = bq
		goto ai
	}
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		J = br
		goto j
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	J = bt
	goto j
al:
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto C
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	dh = m.G5
	if 1073741823 < K {
		n = dh
		o = b
		p = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
	di = m.G5
	if K == 1073741823 {
		n = di
		o = b
		p = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	dj = m.G5
	if K != 0 {
		n = dj
		o = b
		p = w
		goto b
	}
	am = w
	goto x
}
func Fn12158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	cR = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[303])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 81683
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 29034
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, N+105968, b)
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
	Fn11719(m, bO+81598, 2237, bO+1278)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 81683
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 29034
	cO = m.G16
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, X+105968, b+32)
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
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[304])))
	ah = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[314])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[306])))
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
	c = Fn11712(m, G, aP, aQ)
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
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[307])))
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
	bX = Fn11904(m, l3, au, b+64, b+56, l2, L, bW+81683)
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
	bS = Fn11904(m, l3, au, b+64, b+56, l2, L, bR+81683)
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
	Fn11719(m, bE+81598, I, bE+1278)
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
	aH = Fn11726(m, ah)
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
	Fn11678(m, D)
	a = m.M
	Fn11678(m, B)
	a = m.M
	Fn11678(m, C)
	a = m.M
	cH = m.G4
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = Fn11918(m, p, cI)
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
	Fn11912(m, p, r, P, s)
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
	bd = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[308])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[308])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[308])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[308])))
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
	d = Fn12012(m, i, t)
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
	e = Fn12006(m, j, v)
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
	Fn11912(m, p, r, P, s)
	a = m.M
	H = c
	I = E
	goto e
}
