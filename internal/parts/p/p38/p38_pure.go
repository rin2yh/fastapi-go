//go:build !arm64 && !amd64

package p38

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p37"
	"unsafe"
)

func Fn281(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bU, b, w, bV, bW, j, bX, bY, bZ, b0, x, b1, b2, k, b3, b4 int32
	var b5, d, y, b6, b7, b8, b9, ca, z, au, cb, av, c, cc, aw, A int32
	var f, B, cd, ax, ce, C, e, Y, ay, az, Z, aA, cf, D, l, cg int32
	var ch, E, aB, g, aa, aC, F, G, aD, aE, ci, ab, aF, ac, H, aG int32
	var aH, aI, aJ, ad, cj, I, aK, J, aL, ck, n, aM, aN, aO, ae, aP int32
	var aQ, cl, cm, aR, cn, co, cp, o, aS, aT, aU, af, aV, aW, cq, cr int32
	var cs, ag, aX, aY, ct, aZ, a0, a1, a2, a3, a4, a5, a6, K, h, L int32
	var cu, a7, cv, N, p, ah, a8, a9, ai, ba, cw, O, q, cx, cy, bb int32
	var P, i, aj, Q, R, ak, bc, al, S, bd, am, be, T, bf, U, bg int32
	var cz, r, bh, bi, bj, an, bk, bl, cA, cB, bm, cC, cD, cE, s, bn int32
	var bo, bp, ao, bq, br, cF, cG, cH, bs, ap, bt, cI, bu, bv, bw, bx int32
	var by, V, aq, bz, W, bA, bB, bC, bD, bE, bF, X, bG, cJ, t, bH int32
	var bI, bJ, ar, bK, bL, cK, cL, bM, cM, cN, cO, u, bN, bO, bP, as int32
	var bQ, bR, cP, cQ, cR, bS, bT, at, cS, cT, cU, v int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int64
	_, _ = cd, cu
	bU = m.G0
	b = bU - 112
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bV = m.G5
	if w == bV {
		goto u
	}
	bW = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < j {
		x = w
		goto d
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = j + 1
	if j == 1073741823 {
		x = w
		goto d
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = j
	if j != 0 {
		x = w
		goto d
	}
	bZ = m.G5
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = b0
d:
	b1 = m.G16
	if x == b1 {
		goto v
	}
	b2 = m.G16
	k = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741824 <= k {
		goto e
	}
	b3 = m.G16
	*(*int32)(unsafe.Add(a, uint32(b3))) = k + 1
	if k == 1073741823 {
		goto e
	}
	b4 = m.G16
	*(*int32)(unsafe.Add(a, uint32(b4))) = k
	if k != 0 {
		goto e
	}
	b5 = m.G16
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
e:
	d = m.Env.PyObject_GetIter(m, l2)
	a = m.M
	if d != 0 {
		goto w
	}
	y = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if y == 0 {
		goto x
	}
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[0])))
	if b8 == 2 {
		goto y
	}
	Fn187(m, b+111)
	a = m.M
y:
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[1])))
	if b7 == ca {
		goto z
	}
	z = b + 72
	au = 0
	cb = m.G0
	av = 48
	c = cb - av
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(au)
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(cc)
	Fn3039(m, c+36, c+47)
	a = m.M
	cV = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = cY
	m.G0 = c + av
A:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	V = b + 72
	cZ = *(*int64)(unsafe.Add(a, uint32(V)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
c:
	m.G0 = b + 112
	return
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
b:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
B:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn2748(m, cU, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn193(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2748(m, cT, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aq = l1 + 4
	bz = l1 + 36
	W = b + 32
f:
	Fn297(m, b+24, d)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bA == 2 {
		goto D
	}
	if bA&1 == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	c3 = *(*int64)(unsafe.Add(a, uint32(W)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c6
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
x:
	Fn189(m, b+72)
	a = m.M
	goto A
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a6 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a6 + 1
F:
	K = l1 + 36
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	L = 8
	cu = base.B2i32(uint32(L) < uint32(h))
	if uint32(L) < uint32(h) {
		goto G
	}
	a7 = L
H:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(L) < uint32(h) {
		goto I
	}
	N = h
J:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(p) <= uint32(a7-N) {
		O = h
		goto g
	}
	ah = N + p
	if uint32(ah) < uint32(N) {
		goto h
	}
	a8 = 0
	a9 = ah - base.B2i32(ah != a8)
	if a9 < a8 {
		goto h
	}
	Fn295(m, b+16, l1, int32(1)<<(uint(32-base.I32_clz(a9))%32))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ai == -1 {
		goto K
	}
	if ai != 0 {
		goto B
	}
h:
	ba = m.G1
	Fn217(m, ba+202154, 35, ba+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aw {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aw + 1
L:
	A = l1 + 36
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	B = 8
	cd = base.B2i32(uint32(B) < uint32(f))
	if uint32(B) < uint32(f) {
		goto M
	}
	ax = B
N:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(B) < uint32(f) {
		goto O
	}
	C = f
P:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(e) <= uint32(ax-C) {
		D = f
		goto i
	}
	Y = C + e
	if uint32(Y) < uint32(C) {
		goto j
	}
	ay = 0
	az = Y - base.B2i32(Y != ay)
	if az < ay {
		goto j
	}
	Fn295(m, b+8, l1, int32(1)<<(uint(32-base.I32_clz(az))%32))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Z == -1 {
		goto Q
	}
	if Z != 0 {
		goto C
	}
j:
	aA = m.G1
	Fn217(m, aA+202154, 35, aA+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l = l1 + 4
	if 9 <= uint32(D) {
		goto R
	}
	E = 8
	aB = l
	g = D
	aa = A
S:
	if uint32(E) <= uint32(g) {
		H = 0
		aG = g
		goto T
	}
	aC = 0
	F = aC
	G = aC
U:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(e) < uint32(aD) {
		goto V
	}
	aE = aD
W:
	if uint32(aE) <= uint32(F) {
		goto X
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(ci+G)))
	aF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aF {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aF + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(aB+g<<2+G))) = ab
	ac = F + 1
	if g-E+ac != 0 {
		F = ac
		G = G + 4
		goto U
	}
	H = ac
	aG = E
T:
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(e) < uint32(aH) {
		goto Z
	}
	aI = aH
aa:
	if uint32(aI) <= uint32(H) {
		goto k
	}
	aJ = H
	ad = H << 2
ab:
	cj = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	I = *(*int32)(unsafe.Add(a, uint32(cj+ad)))
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aK + 1
ac:
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(J) < 9 {
		goto ad
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if aL != J {
		aR = aL
		goto l
	}
	ck = m.G0
	n = ck - 16
	m.G0 = n
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(aM) < 9 {
		aO = aM
		goto ae
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aN < 0 {
		goto af
	}
	aO = aN
ae:
	Fn295(m, n+8, l1, int32(1)<<(uint(32-base.I32_clz(aO))%32))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ae == -1 {
		goto ag
	}
	if ae != 0 {
		goto ah
	}
	aP = m.G1
	Fn296(m, aP+202154, 17, aP+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ax = f
	goto N
O:
	C = ce
	goto P
Q:
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	D = cf
	goto i
R:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = D
	aB = ch
	g = cg
	aa = l
	goto S
X:
	*(*int32)(unsafe.Add(a, uint32(aa))) = g + F
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a4 {
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = a5
	if a5 != 0 {
		goto a
	}
	v = l2
	goto b
V:
	aE = e
	goto W
k:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a2 {
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = a3
	if a3 == 0 {
		v = l2
		goto b
	}
	goto a
Z:
	aI = e
	goto aa
m:
	aZ = aJ + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(e) < uint32(a0) {
		goto ai
	}
	a1 = a0
aj:
	if uint32(aZ) < uint32(a1) {
		aJ = aZ
		ad = ad + 4
		goto ab
	}
	goto k
ad:
	if J != 8 {
		ag = A
		aX = l
		aY = J
		goto n
	}
	cp = m.G0
	o = cp - 16
	m.G0 = o
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(aS) < 9 {
		aU = aS
		goto ak
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aT < 0 {
		goto al
	}
	aU = aT
ak:
	Fn295(m, o+8, l1, int32(1)<<(uint(32-base.I32_clz(aU))%32))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if af == -1 {
		goto am
	}
	if af != 0 {
		goto an
	}
	aV = m.G1
	Fn296(m, aV+202154, 17, aV+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(cn+aR<<2))) = I
	co = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = co + 1
	goto m
ao:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = cm
	goto l
ah:
	cl = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn194(m, ae, cl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aQ = m.G1
	Fn191(m, aQ+202154, 17, aQ+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.G0 = n + 16
	goto ao
n:
	*(*int32)(unsafe.Add(a, uint32(aX+aY<<2))) = I
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ct + 1
	goto m
ap:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = l
	aX = cs
	aY = cr
	goto n
an:
	cq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn194(m, af, cq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	aW = m.G1
	Fn191(m, aW+202154, 17, aW+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.G0 = o + 16
	goto ap
ai:
	a1 = e
	goto aj
g:
	q = l1 + 4
	if 9 <= uint32(O) {
		goto aq
	}
	bb = q
	P = 8
	i = O
	aj = K
ar:
	if uint32(P) <= uint32(i) {
		S = 0
		bd = i
		goto as
	}
	Q = 16
	R = 0
at:
	if p == R {
		goto au
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2+Q)))
	bc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bc {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bc + 1
av:
	*(*int32)(unsafe.Add(a, uint32(bb+i<<2+Q+-16))) = ak
	al = R + 1
	if i-P+al != 0 {
		Q = Q + 4
		R = al
		goto at
	}
	S = al
	bd = P
as:
	*(*int32)(unsafe.Add(a, uint32(aj))) = bd
	if uint32(p) <= uint32(S) {
		goto o
	}
	am = S<<2 + l2 + 16
	be = p - S
aw:
	T = *(*int32)(unsafe.Add(a, uint32(am)))
	bf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bf {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bf + 1
ax:
	U = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(U) < 9 {
		goto ay
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if bg != U {
		bm = bg
		goto p
	}
	cz = m.G0
	r = cz - 16
	m.G0 = r
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(bh) < 9 {
		bj = bh
		goto az
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bi < 0 {
		goto aA
	}
	bj = bi
az:
	Fn295(m, r+8, l1, int32(1)<<(uint(32-base.I32_clz(bj))%32))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if an == -1 {
		goto aB
	}
	if an != 0 {
		goto aC
	}
	bk = m.G1
	Fn296(m, bk+202154, 17, bk+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	a7 = h
	goto H
I:
	N = cv
	goto J
K:
	cw = *(*int32)(unsafe.Add(a, uint32(K)))
	O = cw
	goto g
aq:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = cy
	P = O
	i = cx
	aj = q
	goto ar
au:
	*(*int32)(unsafe.Add(a, uint32(aj))) = i + R
	bx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bx {
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = by
	if by == 0 {
		v = l2
		goto b
	}
	goto a
o:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bv {
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bw
	if bw == 0 {
		v = l2
		goto b
	}
	goto a
q:
	bu = be + -1
	if bu != 0 {
		am = am + 4
		be = bu
		goto aw
	}
	goto o
ay:
	if U != 8 {
		bs = U
		ap = K
		bt = q
		goto r
	}
	cE = m.G0
	s = cE - 16
	m.G0 = s
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(bn) < 9 {
		bp = bn
		goto aD
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bo < 0 {
		goto aE
	}
	bp = bo
aD:
	Fn295(m, s+8, l1, int32(1)<<(uint(32-base.I32_clz(bp))%32))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ao == -1 {
		goto aF
	}
	if ao != 0 {
		goto aG
	}
	bq = m.G1
	Fn296(m, bq+202154, 17, bq+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(cC+bm<<2))) = T
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cD + 1
	goto q
aH:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = cB
	goto p
aC:
	cA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn194(m, an, cA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	bl = m.G1
	Fn191(m, bl+202154, 17, bl+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.G0 = r + 16
	goto aH
r:
	*(*int32)(unsafe.Add(a, uint32(bt+bs<<2))) = T
	cI = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = cI + 1
	goto q
aI:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = cG
	ap = q
	bt = cH
	goto r
aG:
	cF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn194(m, ao, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	br = m.G1
	Fn191(m, br+202154, 17, br+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.G0 = s + 16
	goto aI
E:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = *(*int32)(unsafe.Add(a, uint32(bz)))
	if uint32(X) < 9 {
		goto aJ
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bG != X {
		bM = bG
		goto s
	}
	cJ = m.G0
	t = cJ - 16
	m.G0 = t
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(bH) < 9 {
		bJ = bH
		goto aK
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bI < 0 {
		goto aL
	}
	bJ = bI
aK:
	Fn295(m, t+8, l1, int32(1)<<(uint(32-base.I32_clz(bJ))%32))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ar == -1 {
		goto aM
	}
	if ar != 0 {
		goto aN
	}
	bK = m.G1
	Fn296(m, bK+202154, 17, bK+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE == 0 {
		v = d
		goto b
	}
	goto a
aJ:
	if X != 8 {
		bS = X
		bT = aq
		at = bz
		goto t
	}
	cO = m.G0
	u = cO - 16
	m.G0 = u
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(bN) < 9 {
		bP = bN
		goto aO
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bO < 0 {
		goto aP
	}
	bP = bO
aO:
	Fn295(m, u+8, l1, int32(1)<<(uint(32-base.I32_clz(bP))%32))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if as == -1 {
		goto aQ
	}
	if as != 0 {
		goto aR
	}
	bQ = m.G1
	Fn296(m, bQ+202154, 17, bQ+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(cM+bM<<2))) = bF
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cN + 1
	goto f
aS:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bM = cL
	goto s
aN:
	cK = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn194(m, ar, cK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	bL = m.G1
	Fn191(m, bL+202154, 17, bL+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.G0 = t + 16
	goto aS
t:
	*(*int32)(unsafe.Add(a, uint32(bT+bS<<2))) = bF
	cS = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = cS + 1
	goto f
aT:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = cQ
	bT = cR
	at = aq
	goto t
aR:
	cP = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn194(m, as, cP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bR = m.G1
	Fn191(m, bR+202154, 17, bR+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.G0 = u + 16
	goto aT
}
func Fn386(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, E, F, g, G, h, H, i, I, j, f, J, c, k int32
	var l, K, L, N, O, d, n, o, p, q, r, s, e, t, u, v int32
	var w, x, y int32
	var P, Q, R, S, T, U, z, V, W, X, Y, Z, aa int64
	var A, B float64
	C = m.G0
	b = C - 96
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto d
	case 2:
		goto e
	}
	Fn478(m, b+40, l2)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if D != 0 {
		goto f
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	E = Fn479(m, b, b+80)
	a = m.M
	if E != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	h = m.Env.PyUnicode_FromStringAndSize(m, g, G)
	a = m.M
	if h == 0 {
		goto h
	}
	if F == 0 {
		goto i
	}
	m.Env.Free(m, g)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
c:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if 1 < uint32(t) {
		goto j
	}
	u = 0
k:
	switch u {
	case 0:
		goto a
	case 1:
		goto l
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto a
	}
m:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	m.G0 = b + 96
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if 1 < uint32(n) {
		goto n
	}
	o = 0
o:
	switch o {
	case 0:
		goto a
	case 1:
		goto p
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto a
	}
q:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
r:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = A
	goto b
s:
	V = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = B
	goto b
t:
	O = m.G1
	Fn167(m, O+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	N = m.G1
	Fn167(m, N+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	L = m.G1
	Fn167(m, L+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = m.G1
	J = m.G0
	c = J - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 495508
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	k = m.G2
	z = 32
	l = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(k+28)<<(uint(z)%64) | base.I64_extend_i32_u(c+l)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(k+l)<<(uint(z)%64) | base.I64_extend_i32_u(c)
	K = m.G1
	Fn217(m, K+3518, c+16, f+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn481(m, b, l2)
	a = m.M
	B = *(*float64)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != 0 {
		goto s
	}
	j = m.Env.PyFloat_FromDouble(m, B)
	a = m.M
	if j == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	goto c
d:
	Fn480(m, b, l2)
	a = m.M
	A = *(*float64)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != 0 {
		goto r
	}
	i = m.Env.PyFloat_FromDouble(m, A)
	a = m.M
	if i == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	goto c
f:
	R = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	goto q
n:
	o = n + -1
	goto o
l:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto a
	}
	goto m
j:
	u = t + -1
	goto k
}
func Fn419(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a1, b, a2, a3, a4, P, s, a5, Q, R, a6, l, x, S, T, a7 int32
	var U, V, y, z, a8, a9, ba, bb, bc, A, bd, be, bf, W, bg, B int32
	var bh, C, X, Y, bi, n, D, Z, aa, bj, ab, ac, E, F, bk, bl int32
	var bm, bn, bo, G, bp, o, p, bq, H, br, e, ad, ae, bs, af, q int32
	var ag, ah, t, bt, bu, bv, bw, bx, u, ai, by, aj, c, bz, bA, r int32
	var I, bB, k, ak, bC, bD, bE, al, am, d, an, ao, ap, bF, bG, bH int32
	var aq, ar, as, at, bI, au, av, bJ, bK, aw, bL, ax, bM, bN, ay, bO int32
	var bP, bQ, bR, az, bS, bT, bU, v, bV, aA, aB, bW, aC, aD, bX, bY int32
	var aE, bZ, J, b0, f, aF, aG, b1, b2, K, b3, g, aH, aI, b4, L int32
	var aJ, b5, h, aK, aL, b6, N, b7, i, aM, aN, b8, b9, ca, cb, cc int32
	var cd, w, aO, ce, cf, aP, cg, O, ch, j, aQ, aR, ci int32
	var cj, ck, cl, cm, cn, co, aS, cp, cq, cr, cs, ct, cu, cv, cw, cx int64
	var cy, aT, aU, aV, aW, aX, aY, aZ, cz, cA, cB, a0 int64
	a1 = m.G0
	b = a1 - 192
	m.G0 = b
	Fn423(m, b+136, l1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a2 == -1 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	cj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b))) = cj
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if a4 != -1 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if P != 0 {
		af = P
		goto d
	}
c:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cd != 0 {
		goto q
	}
	w = m.Env.Malloc(m, int32(16))
	a = m.M
	if w == 0 {
		goto r
	}
	aO = m.G1
	cz = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(w))) = cA
	ce = *(*int32)(unsafe.Add(a, uint32(b)))
	if ce == 0 {
		goto s
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.Env.Free(m, cf)
	a = m.M
s:
	aP = 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
q:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cg
	cB = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cB
	m.G0 = b + 192
	return
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	goto o
e:
	O = m.G1
	ch = m.G0
	j = ch - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 461977
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O + 495508
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 191
	aQ = m.G2
	a0 = 32
	aR = 8
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(aQ+28)<<(uint(a0)%64) | base.I64_extend_i32_u(j+aR)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(aQ+aR)<<(uint(a0)%64) | base.I64_extend_i32_u(j)
	ci = m.G1
	Fn217(m, ci+3518, j+16, O+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= ag {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ag + 1
t:
	ah = m.Env.PyType_GetName(m, q)
	a = m.M
	if ah != 0 {
		d = ah
		goto a
	}
	t = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if t == 0 {
		goto u
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[0])))
	if bv == 2 {
		goto v
	}
	Fn187(m, b+191)
	a = m.M
v:
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[1])))
	if bu == bx {
		goto w
	}
	u = b + 104
	ai = 0
	by = m.G0
	aj = 48
	c = by - aj
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ai)
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bz)
	Fn3039(m, c+36, c+47)
	a = m.M
	cp = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = cs
	m.G0 = c + aj
x:
	bA = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(b)+128))
	I = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	k = m.Env.PyUnicode_FromStringAndSize(m, bA+53932, int32(23))
	a = m.M
	if k == 0 {
		goto y
	}
	if bB == 0 {
		d = k
		goto a
	}
	if I == 0 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if ak == 0 {
		goto A
	}
	m.T0[ak].(func(*base.Module, int32))(m, I)
	a = m.M
A:
	bC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bC == 0 {
		d = k
		goto a
	}
	m.Env.Free(m, I)
	a = m.M
	d = k
a:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 4294967296
	ao = m.Env.PyObject_Str(m, d)
	a = m.M
	if ao != 0 {
		goto B
	}
	Fn239(m, b+144)
	a = m.M
	ct = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cw
	ap = 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	bF = m.G1
	bG = Fn425(m, d, b+32, b+84, bF+518148)
	a = m.M
	if bG != 0 {
		goto D
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bH
	cx = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cx
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn349(m, b+72, bI)
	a = m.M
	au = m.Env.Malloc(m, int32(50))
	a = m.M
	if au == 0 {
		goto E
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 50
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bJ == -1 {
		goto F
	}
	bK = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(bK+46)<<32 | base.I64_extend_i32_u(b+176)
	aw = m.G1
	bL = Fn306(m, b+32, aw+518148, aw+3861, b+136)
	a = m.M
	if bL == 0 {
		goto h
	}
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1 + 16
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1 < uint32(a5-s) {
		A = s
		goto j
	}
	Q = 2
	R = 1
	a6 = m.G0
	l = a6 - 16
	m.G0 = l
	x = Q + s
	if uint32(Q) <= uint32(x) {
		goto G
	}
	S = 0
	Fn257(m, S, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bf = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(bf+46)<<32 | base.I64_extend_i32_u(b+32)
	W = m.G1
	bg = Fn306(m, b, W+518148, W+30089, b+136)
	a = m.M
	if bg != 0 {
		goto H
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if B == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 41 < uint32(bh-C) {
		G = C
		goto l
	}
	X = 42
	Y = 1
	bi = m.G0
	n = bi - 16
	m.G0 = n
	D = X + C
	if uint32(X) <= uint32(D) {
		goto I
	}
	Z = 0
	Fn257(m, Z, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = 8250
	*(*uint16)(unsafe.Add(a, uint32(bd+A))) = uint16(be)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A + 2
	goto i
J:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = bc
	goto j
G:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = 8
	V = T << 1
	if uint32(x) < uint32(V) {
		goto K
	}
	y = x
L:
	if uint32(y) < uint32(U) {
		goto M
	}
	z = y
N:
	Fn259(m, l+4, T, a7, z, R, R)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if a8 != 1 {
		goto O
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, a9, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	y = V
	goto L
M:
	z = U
	goto N
O:
	bb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	m.G0 = l + 16
	goto J
k:
	if B == 0 {
		goto c
	}
	af = B
	goto d
H:
	H = m.G1
	br = m.G0
	e = br - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 35
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 53510
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H + 495508
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 191
	ad = m.G2
	aS = 32
	ae = 8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(ad+28)<<(uint(aS)%64) | base.I64_extend_i32_u(e+ae)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(ad+ae)<<(uint(aS)%64) | base.I64_extend_i32_u(e)
	bs = m.G1
	Fn217(m, bs+3518, e+16, H+499084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = bp + G
	p = m.G1
	ck = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(o))) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = co
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(p)+uint32(_consts[9]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+40)) = uint16(bq)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G + 42
	goto k
P:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = bo
	goto l
I:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = 8
	ac = aa << 1
	if uint32(D) < uint32(ac) {
		goto Q
	}
	E = D
R:
	if uint32(E) < uint32(ab) {
		goto S
	}
	F = E
T:
	Fn259(m, n+4, aa, bj, F, Y, Y)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bk != 1 {
		goto U
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, bl, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	E = ac
	goto R
S:
	F = ab
	goto T
U:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	m.G0 = n + 16
	goto P
m:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b9 == 0 {
		goto V
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.Env.Free(m, ca)
	a = m.M
V:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cb == 0 {
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.Env.Free(m, cc)
	a = m.M
	goto c
W:
	N = m.G1
	b7 = m.G0
	i = b7 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 35
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 53510
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N + 495508
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 191
	aM = m.G2
	aZ = 32
	aN = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(aM+28)<<(uint(aZ)%64) | base.I64_extend_i32_u(i+aN)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(aM+aN)<<(uint(aZ)%64) | base.I64_extend_i32_u(i)
	b8 = m.G1
	Fn217(m, b8+3518, i+16, N+499100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	L = m.G1
	aJ = 28
	b5 = m.G0
	h = b5 - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 54533
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L + 495508
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 191
	aK = m.G2
	aY = 32
	aL = 8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(aK+aJ)<<(uint(aY)%64) | base.I64_extend_i32_u(h+aL)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(aK+aL)<<(uint(aY)%64) | base.I64_extend_i32_u(h)
	b6 = m.G1
	Fn217(m, b6+3518, h+16, L+500032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn194(m, 1, 50)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	K = m.G1
	b3 = m.G0
	g = b3 - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 461977
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = K + 495508
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 191
	aH = m.G2
	aX = 32
	aI = 8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(aH+28)<<(uint(aX)%64) | base.I64_extend_i32_u(g+aI)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(aH+aI)<<(uint(aX)%64) | base.I64_extend_i32_u(g)
	b4 = m.G1
	Fn217(m, b4+3518, g+16, K+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b2 = m.G1
	Fn167(m, b2+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn193(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn189(m, b+104)
	a = m.M
	goto x
z:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[10])))
	if !(0 < bE) {
		Fn224(m, r)
		a = m.M
		d = k
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		d = k
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		d = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = k
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	ap = an
	goto C
h:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bT = Fn428(m, b+84, az, bS)
	a = m.M
	if bT != 0 {
		goto X
	}
	if bR == 0 {
		goto Y
	}
	m.Env.Free(m, az)
	a = m.M
Y:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bU
	cy = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cy
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	switch bV + 1 {
	case 0:
		goto Z
	case 1:
		goto b
	default:
	}
	m.Env.Free(m, v)
	a = m.M
b:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if bW == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l1 + 28
	aC = m.G2
	aT = 32
	aU = base.I64_extend_i32_u(aC+33) << (uint(aT) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU | base.I64_extend_i32_u(b+32)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(aC+52)<<(uint(aT)%64) | base.I64_extend_i32_u(b+84)
	aD = m.G1
	bX = Fn306(m, b, aD+518148, aD+30726, b+136)
	a = m.M
	if bX != 0 {
		goto W
	}
	goto m
F:
	ax = b + 136
	bM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn426(m, ax, bM)
	a = m.M
	bN = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = base.I64_extend_i32_u(bN+47)<<32 | base.I64_extend_i32_u(ax)
	ay = m.G1
	bO = Fn306(m, b+32, ay+518148, ay+3861, b+176)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bP < 1 {
		goto ab
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m.Env.Free(m, bQ)
	a = m.M
ab:
	if bO != 0 {
		goto e
	}
	goto h
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
aa:
	bY = m.G2
	aV = base.I64_extend_i32_u(bY+33) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aV | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV | base.I64_extend_i32_u(b+32)
	aE = m.G1
	bZ = Fn306(m, b, aE+518148, aE+30692, b+136)
	a = m.M
	if bZ == 0 {
		goto m
	}
	J = m.G1
	b0 = m.G0
	f = b0 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 35
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 53510
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J + 495508
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 191
	aF = m.G2
	aW = 32
	aG = 8
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(aF+28)<<(uint(aW)%64) | base.I64_extend_i32_u(f+aG)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(aF+aG)<<(uint(aW)%64) | base.I64_extend_i32_u(f)
	b1 = m.G1
	Fn217(m, b1+3518, f+16, J+499116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn194(m, 1, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, t, aW, aX, q, aY, aZ, a0, a1, r, a2, a3, a4, a5, s int32
	var a6, a7, a8, Q, o, R, z, S, T, A, a9, ba, e, U, p, V int32
	var bb, W, X, B, Y, Z, bc, aa, ab, C, ac, ad, ae, af, ag, ah int32
	var bd, ai, be, bf, aj, bg, f, bh, D, u, ak, al, E, am, g, an int32
	var i, j, v, ao, bi, F, ap, bj, d, aq, ar, bk, as, at, w, k int32
	var x, bl, bm, bn, bo, bp, y, au, bq, av, c, br, G, aw, bs, bt int32
	var ax, ay, az, aA, H, I, aB, aC, aD, l, bu, bv, bw, bx, n, J int32
	var aE, by, aF, K, aG, bz, bA, bB, bC, bD, L, aH, aI, aJ, bE, aK int32
	var bF, h, bG, aL, aM, aN, aO, aP, bH, bI, N, aQ, O, P, aR, aS int32
	var aT, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, aU, bX, bY int64
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	aV = m.G0
	b = aV - 144
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if aW&32 != 0 {
		goto u
	}
	aX = m.G14
	q = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < q {
		r = t
		goto c
	}
	aY = m.G14
	*(*int32)(unsafe.Add(a, uint32(aY))) = q + 1
	if q == 1073741823 {
		r = t
		goto c
	}
	aZ = m.G14
	*(*int32)(unsafe.Add(a, uint32(aZ))) = q
	if q != 0 {
		r = t
		goto c
	}
	a0 = m.G14
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = a1
c:
	a2 = m.G22
	if r == a2 {
		goto f
	}
	a3 = m.G22
	a4 = m.Env.PyType_IsSubtype(m, r, a3)
	a = m.M
	if a4 != 0 {
		goto f
	}
	a5 = m.G22
	s = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741824 <= s {
		goto d
	}
	a6 = m.G22
	*(*int32)(unsafe.Add(a, uint32(a6))) = s + 1
	if s == 1073741823 {
		goto d
	}
	a7 = m.G22
	*(*int32)(unsafe.Add(a, uint32(a7))) = s
	if s != 0 {
		goto d
	}
	a8 = m.G22
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= Q {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q + 1
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
a:
	m.G0 = b + 144
	return
g:
	if j == 0 {
		goto w
	}
	aQ = j
	O = N
x:
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	aR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	aT = aQ + -1
	if aT != 0 {
		aQ = aT
		O = O + 4
		goto x
	}
w:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if bJ == 0 {
		goto a
	}
	m.Env.Free(m, N)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ca = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cd
	N = w
	goto g
y:
	Fn189(m, b+104)
	a = m.M
	goto b
i:
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	if bI == 0 {
		goto a
	}
	m.Env.Free(m, w)
	a = m.M
	goto a
z:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = bH
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	goto i
B:
	Fn193(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn194(m, 4, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aL = m.G1
	Fn217(m, aL+202154, 35, aL+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aK = m.G1
	bF = m.G0
	h = bF - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aK + 50868
	bG = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(bG)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aK + 495604
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn2772(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bE = m.G1
	Fn167(m, bE+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 1073741823 < uint32(D) {
		goto l
	}
	u = D << 2
	if 2147483645 <= uint32(u) {
		goto l
	}
	if u != 0 {
		goto F
	}
	al = 0
	E = 4
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < am {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = am + 1
H:
	g = b + 104
	an = 0
	i = Fn365(m, l1)
	a = m.M
	j = an
	v = an
	ao = E
I:
	Fn297(m, b+56, i)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch bi {
	case 0:
		goto J
	default:
	case 2:
		goto K
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bW
	F = m.G1
	ap = 16
	bj = m.G0
	d = bj - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 206343
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F + 525636
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + ap
	aq = m.G2
	aU = 32
	ar = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(aq+28)<<(uint(aU)%64) | base.I64_extend_i32_u(d+ar)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(aq+ar)<<(uint(aU)%64) | base.I64_extend_i32_u(d)
	bk = m.G1
	Fn217(m, bk+3518, d+ap, F+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = R + 1
L:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	S = l1
	T = z
M:
	if T == -1 {
		goto D
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	a9 = m.Env.PyDict_Next(m, S, b+4, b+16, b+56)
	a = m.M
	if a9 == A {
		goto N
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba + -1
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
O:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = V + 1
P:
	Fn1244(m, b+56, e, l2, l3)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bb == 0 {
		goto Q
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
R:
	aj = m.G1
	bg = m.G0
	f = bg - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aj + 50908
	bh = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aj + 495620
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2772(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	be = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if bd != be {
		goto R
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = ai
	T = bf
	goto M
Q:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn547(m, b+16, o, bc, p)
	a = m.M
	bO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bO != 1 {
		goto S
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto e
N:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	goto a
F:
	ak = m.Env.Malloc(m, u)
	a = m.M
	if ak == 0 {
		goto C
	}
	al = D
	E = ak
	goto G
J:
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn1244(m, b+56, l, l2, l3)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bu != 0 {
		goto z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != bw {
		L = ao
		goto q
	}
	bx = m.G0
	n = bx - 16
	m.G0 = n
	J = 4
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = aE << 1
	if uint32(J) < uint32(aF) {
		goto T
	}
	K = J
U:
	aG = 4
	Fn259(m, n+J, aE, by, K, aG, aG)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bz != 1 {
		goto V
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, bA, bB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = m.Env.PySet_New(m, int32(0))
	a = m.M
	if k != 0 {
		goto W
	}
	x = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if x == 0 {
		goto y
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[0])))
	if bn == 2 {
		goto X
	}
	Fn187(m, b+143)
	a = m.M
X:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[1])))
	if bm == bp {
		goto B
	}
	y = b + 104
	au = 0
	bq = m.G0
	av = 48
	c = bq - av
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(au)
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(br)
	Fn3039(m, c+36, c+47)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(y))) = b0
	m.G0 = c + av
	goto b
W:
	if j == 0 {
		goto A
	}
	G = w
	aw = v
Y:
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	bt = m.Env.PySet_Add(m, k, bs)
	a = m.M
	if -1 < bt {
		goto Z
	}
	Fn286(m, b+56)
	a = m.M
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if b1 != 1 {
		goto aa
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(g))) = b5
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	aA = j
	H = w
ad:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	aD = aA + -1
	if aD != 0 {
		aA = aD
		H = H + 4
		goto ad
	}
	goto i
Z:
	az = aw + -4
	if az != 0 {
		G = G + 4
		aw = az
		goto Y
	}
	goto ac
aa:
	Fn189(m, b+104)
	a = m.M
	goto ab
q:
	*(*int32)(unsafe.Add(a, uint32(L+v))) = bv
	aH = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	j = aH
	v = v + 4
	ao = L
	goto I
ae:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = bD
	goto q
T:
	K = aF
	goto U
V:
	bC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	m.G0 = n + 16
	goto ae
}
func Fn813(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ak, b, y, al, am, an, C, l, ao, f, n, ap, aq, ar, as, at int32
	var o, D, au, E, c, av, p, aw, ax, ay, az, aA, aB, F, G, z int32
	var aC, aD, aE, H, aF, g, q, aG, aH, aI, aJ, aK, r, I, aL, J int32
	var d, aM, s, aN, A, aO, aP, aQ, aR, K, aS, h, t, aT, aU, aV int32
	var aW, aX, u, L, aY, N, e, aZ, v, a0, B, a1, a2, a3, a4, O int32
	var a5, i, a6, w, a7, a8, k, a9, ba, P, bb, bc, j, bd, x, Q int32
	var R, S, T, U, V, W, X, be, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	ak = m.G0
	b = ak - 368
	m.G0 = b
	y = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = bf
	al = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 367
	if al != 2 {
		goto k
	}
	C = y + 504108
l:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(C)))
	f = m.Env.PyObject_GetAttr(m, l, ao)
	a = m.M
	if f != 0 {
		goto m
	}
	n = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if n == 0 {
		goto n
	}
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[0])))
	if ar == 2 {
		goto o
	}
	Fn187(m, b+367)
	a = m.M
o:
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[1])))
	if aq == at {
		goto p
	}
	o = b + 176
	D = 0
	au = m.G0
	E = 48
	c = au - E
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(D)
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(av)
	Fn3039(m, c+36, c+47)
	a = m.M
	bg = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = bj
	m.G0 = c + E
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	p = b + 176
	bk = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
a:
	m.G0 = b + 368
	return
k:
	am = m.G1
	an = Fn272(m, am+504104, b+320)
	a = m.M
	C = an
	goto l
f:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
b:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto a
	}
	goto f
r:
	Fn193(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn193(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn193(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	aw = m.G15
	if f != aw {
		goto t
	}
	F = 0
	G = 0
u:
	z = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = br
	aC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 367
	if aC != 2 {
		goto v
	}
	H = z + 504172
w:
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	g = m.Env.PyObject_GetAttr(m, l, aF)
	a = m.M
	if g != 0 {
		goto x
	}
	q = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if q == 0 {
		goto y
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[0])))
	if aI == 2 {
		goto z
	}
	Fn187(m, b+367)
	a = m.M
z:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[1])))
	if aH == aK {
		goto s
	}
	r = b + 216
	I = 0
	aL = m.G0
	J = 48
	d = aL - J
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(I)
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aM)
	Fn3039(m, d+36, d+47)
	a = m.M
	bs = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = bv
	m.G0 = d + J
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	s = b + 216
	bw = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	goto b
n:
	Fn189(m, b+176)
	a = m.M
	goto q
t:
	Fn814(m, b+320, b+4, l2)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if ax == 1 {
		bo = *(*int64)(unsafe.Add(a, uint32(b)+332))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bo
		bp = *(*int64)(unsafe.Add(a, uint32(b)+340))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bp
		bq = *(*int64)(unsafe.Add(a, uint32(b)+348))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bq
		ay = *(*int32)(unsafe.Add(a, uint32(b)+356))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ay
		az = *(*int32)(unsafe.Add(a, uint32(b)+328))
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = az
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+328))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+324))
	F = aB
	G = aA
	goto u
v:
	aD = m.G1
	aE = Fn272(m, aD+504168, b+320)
	a = m.M
	H = aE
	goto w
x:
	Fn815(m, b+48, g)
	a = m.M
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if aN != 1 {
		goto B
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
y:
	Fn189(m, b+216)
	a = m.M
	goto A
C:
	be = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto j
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto a
	}
	goto f
B:
	A = m.G1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	bE = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = bE
	aP = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 367
	if aP != 2 {
		goto D
	}
	K = A + 504124
E:
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	h = m.Env.PyObject_GetAttr(m, l, aS)
	a = m.M
	if h != 0 {
		goto F
	}
	t = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if t == 0 {
		goto G
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[0])))
	if aV == 2 {
		goto H
	}
	Fn187(m, b+367)
	a = m.M
H:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[1])))
	if aU == aX {
		goto r
	}
	u = b + 256
	L = 0
	aY = m.G0
	N = 48
	e = aY - N
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(L)
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(aZ)
	Fn3039(m, e+36, e+47)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = bI
	m.G0 = e + N
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	v = b + 256
	bJ = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	goto c
D:
	aQ = m.G1
	aR = Fn272(m, aQ+504120, b+320)
	a = m.M
	K = aR
	goto E
F:
	Fn815(m, b+88, h)
	a = m.M
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if a0 != 1 {
		goto J
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
d:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
G:
	Fn189(m, b+256)
	a = m.M
	goto I
J:
	B = m.G1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	bR = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = bR
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 367
	if a2 != 2 {
		goto K
	}
	O = B + 504140
L:
	a5 = *(*int32)(unsafe.Add(a, uint32(O)))
	i = m.Env.PyObject_GetAttr(m, l, a5)
	a = m.M
	if i != 0 {
		goto M
	}
	Fn286(m, b+320)
	a = m.M
	bS = *(*int64)(unsafe.Add(a, uint32(b)+320))
	if bS != 1 {
		goto N
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bW
O:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
K:
	a3 = m.G1
	a4 = Fn272(m, a3+504136, b+320)
	a = m.M
	O = a4
	goto L
M:
	Fn815(m, b+128, i)
	a = m.M
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if a6 != 1 {
		goto P
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
e:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
N:
	Fn189(m, b+288)
	a = m.M
	goto O
P:
	w = m.G1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	a8 = m.G0
	k = a8 - 16
	m.G0 = k
	b5 = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = b5
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(k))) = k + 15
	if a9 != 2 {
		goto Q
	}
	P = w + 504156
R:
	m.G0 = k + 16
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	Fn389(m, b+320, l, bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if bc != 1 {
		goto S
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto e
Q:
	ba = Fn272(m, w+504152, k)
	a = m.M
	P = ba
	goto R
S:
	j = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn484(m, b+8, j)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bd != 1 {
		goto C
	}
	x = l0 + 8
	ca = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(x))) = cd
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
}
func Fn1072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, b, q, ag, ah, ai, A, r, aj, ak, d, al, B, C, am, an int32
	var ao, D, E, ap, F, h, G, H, f, s, aq, ar, as, I, at, au int32
	var e, av, J, K, aw, ax, ay, L, N, az, O, i, P, Q, g, t int32
	var aA, aB, aC, R, aD, aE, c, S, u, aF, aG, aH, T, aI, U, v int32
	var aJ, j, w, aK, aL, aM, V, aN, aO, k, W, X, aP, aQ, aR, Y int32
	var Z, aa, ab, x, y, ac, ad, l, n, o, aS, ae, aT, p int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, z int64
	af = m.G0
	b = af - 208
	m.G0 = b
	q = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aU
	ag = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 207
	if ag != 2 {
		goto h
	}
	A = q + 507556
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn962(m, b+64, r, aj)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ak != 1 {
		goto j
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 208
	return
h:
	ah = m.G1
	ai = Fn272(m, ah+507552, b+40)
	a = m.M
	A = ai
	goto i
k:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if d == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Fn850(m, b+64, b+40, l2, l3)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al == 0 {
		goto m
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	o = 8
	Fn1055(m, b+o, f+o)
	a = m.M
	bz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bz
	Fn1055(m, b, g+o)
	a = m.M
	bA = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	aS = m.G2
	z = base.I64_extend_i32_u(aS+o) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z | base.I64_extend_i32_u(b+32)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z | base.I64_extend_i32_u(b+24)
	ae = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z | base.I64_extend_i32_u(ae+515108)
	Fn214(m, b+64|4, ae+30899, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aT = 23
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(aT)
	p = m.Env.Malloc(m, int32(112))
	a = m.M
	if p == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 4294967297
	base.MemoryCopy(m, p+8, b+64, int32(104))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto a
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn323(m, k)
	a = m.M
	Fn323(m, j)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		l = y
		n = x
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		l = y
		n = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = y
	n = x
	goto c
b:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + -1
	if ab != 1 {
		goto a
	}
	Fn489(m, b+16)
	a = m.M
	goto a
d:
	t = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bc
	aA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 207
	if aA != 2 {
		goto o
	}
	R = t + 507572
p:
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	Fn962(m, b+64, r, aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aE == 0 {
		goto q
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
f:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + -1
	if aa != 1 {
		goto b
	}
	Fn489(m, b+20)
	a = m.M
	goto b
g:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = a3
	aq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 207
	if aq != 2 {
		goto r
	}
	I = s + 507620
s:
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	Fn962(m, b+64, r, at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto t
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
m:
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		f = h
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		f = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = h
	goto e
l:
	am = m.G1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[23]))))
	if an == 3 {
		goto u
	}
	Fn406(m)
	a = m.M
u:
	ao = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[24])))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E + 1
	if E <= -1 {
		goto g
	}
	ap = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	f = F
	goto e
r:
	ar = m.G1
	as = Fn272(m, ar+507616, b+40)
	a = m.M
	I = as
	goto s
t:
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if e == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	Fn850(m, b+64, b+40, l2, l3)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if av == 0 {
		goto w
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
w:
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		g = i
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		g = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = i
	goto d
v:
	aw = m.G1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[23]))))
	if ax == 3 {
		goto x
	}
	Fn406(m)
	a = m.M
x:
	ay = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[24])))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N + 1
	if N <= -1 {
		goto g
	}
	az = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	g = O
	goto d
o:
	aB = m.G1
	aC = Fn272(m, aB+507568, b+40)
	a = m.M
	R = aC
	goto p
q:
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c == 0 {
		S = 0
		l = S
		n = S
		goto c
	}
	u = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bh
	aF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 207
	if aF != 2 {
		goto y
	}
	T = u + 507588
z:
	aI = *(*int32)(unsafe.Add(a, uint32(T)))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	v = m.Env.PyDict_GetItemRef(m, c, aI, b+40)
	a = m.M
	if v < U {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if v != 0 {
		goto B
	}
	j = 0
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	w = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bi
	aK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 207
	if aK != 2 {
		goto D
	}
	V = w + 507604
E:
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn1105(m, b+64, c, aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aO == 0 {
		goto F
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
G:
	Fn323(m, j)
	a = m.M
H:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
y:
	aG = m.G1
	aH = Fn272(m, aG+507584, b+64)
	a = m.M
	T = aH
	goto z
F:
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if v != 0 {
		goto I
	}
	W = 0
J:
	if k != 0 {
		goto K
	}
	X = 0
L:
	Fn1106(m, b+64, W, X)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aP != 1 {
		goto n
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = by
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aR
	Fn323(m, k)
	a = m.M
	goto G
A:
	Fn286(m, b+64)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if bn != 1 {
		goto M
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = br
N:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto H
B:
	j = aJ
	goto C
D:
	aL = m.G1
	aM = Fn272(m, aL+507600, b+40)
	a = m.M
	V = aM
	goto E
M:
	Fn189(m, b+168)
	a = m.M
	goto N
I:
	W = b + 24
	goto J
K:
	X = b + 32
	goto L
}
func Fn1073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, b, q, ag, ah, ai, A, r, aj, ak, d, al, B, C, am, an int32
	var ao, D, E, ap, F, h, G, H, f, s, aq, ar, as, I, at, au int32
	var e, av, J, K, aw, ax, ay, L, N, az, O, i, P, Q, g, t int32
	var aA, aB, aC, R, aD, aE, c, S, u, aF, aG, aH, T, aI, U, v int32
	var aJ, j, w, aK, aL, aM, V, aN, aO, k, W, X, aP, aQ, aR, Y int32
	var Z, aa, ab, x, y, ac, ad, l, n, o, aS, ae, aT, p int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, z int64
	af = m.G0
	b = af - 208
	m.G0 = b
	q = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aU
	ag = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 207
	if ag != 2 {
		goto h
	}
	A = q + 507892
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn962(m, b+64, r, aj)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ak != 1 {
		goto j
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 208
	return
h:
	ah = m.G1
	ai = Fn272(m, ah+507888, b+40)
	a = m.M
	A = ai
	goto i
k:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if d == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Fn850(m, b+64, b+40, l2, l3)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al == 0 {
		goto m
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	o = 8
	Fn1055(m, b+o, f+o)
	a = m.M
	bz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bz
	Fn1055(m, b, g+o)
	a = m.M
	bA = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	aS = m.G2
	z = base.I64_extend_i32_u(aS+o) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z | base.I64_extend_i32_u(b+32)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z | base.I64_extend_i32_u(b+24)
	ae = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z | base.I64_extend_i32_u(ae+515148)
	Fn214(m, b+64|4, ae+30899, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aT = 26
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(aT)
	p = m.Env.Malloc(m, int32(112))
	a = m.M
	if p == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 4294967297
	base.MemoryCopy(m, p+8, b+64, int32(104))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto a
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn323(m, k)
	a = m.M
	Fn323(m, j)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		l = y
		n = x
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		l = y
		n = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = y
	n = x
	goto c
b:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + -1
	if ab != 1 {
		goto a
	}
	Fn489(m, b+16)
	a = m.M
	goto a
d:
	t = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bc
	aA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 207
	if aA != 2 {
		goto o
	}
	R = t + 507908
p:
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	Fn962(m, b+64, r, aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aE == 0 {
		goto q
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
f:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + -1
	if aa != 1 {
		goto b
	}
	Fn489(m, b+20)
	a = m.M
	goto b
g:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = a3
	aq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 207
	if aq != 2 {
		goto r
	}
	I = s + 507956
s:
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	Fn962(m, b+64, r, at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto t
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
m:
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		f = h
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		f = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = h
	goto e
l:
	am = m.G1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[23]))))
	if an == 3 {
		goto u
	}
	Fn406(m)
	a = m.M
u:
	ao = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[24])))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E + 1
	if E <= -1 {
		goto g
	}
	ap = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	f = F
	goto e
r:
	ar = m.G1
	as = Fn272(m, ar+507952, b+40)
	a = m.M
	I = as
	goto s
t:
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if e == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	Fn850(m, b+64, b+40, l2, l3)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if av == 0 {
		goto w
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
w:
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		g = i
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		g = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = i
	goto d
v:
	aw = m.G1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[23]))))
	if ax == 3 {
		goto x
	}
	Fn406(m)
	a = m.M
x:
	ay = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[24])))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N + 1
	if N <= -1 {
		goto g
	}
	az = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	g = O
	goto d
o:
	aB = m.G1
	aC = Fn272(m, aB+507904, b+40)
	a = m.M
	R = aC
	goto p
q:
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c == 0 {
		S = 0
		l = S
		n = S
		goto c
	}
	u = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bh
	aF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 207
	if aF != 2 {
		goto y
	}
	T = u + 507924
z:
	aI = *(*int32)(unsafe.Add(a, uint32(T)))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	v = m.Env.PyDict_GetItemRef(m, c, aI, b+40)
	a = m.M
	if v < U {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if v != 0 {
		goto B
	}
	j = 0
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	w = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bi
	aK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 207
	if aK != 2 {
		goto D
	}
	V = w + 507940
E:
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn1105(m, b+64, c, aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aO == 0 {
		goto F
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
G:
	Fn323(m, j)
	a = m.M
H:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
y:
	aG = m.G1
	aH = Fn272(m, aG+507920, b+64)
	a = m.M
	T = aH
	goto z
F:
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if v != 0 {
		goto I
	}
	W = 0
J:
	if k != 0 {
		goto K
	}
	X = 0
L:
	Fn1106(m, b+64, W, X)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aP != 1 {
		goto n
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = by
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aR
	Fn323(m, k)
	a = m.M
	goto G
A:
	Fn286(m, b+64)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if bn != 1 {
		goto M
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = br
N:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto H
B:
	j = aJ
	goto C
D:
	aL = m.G1
	aM = Fn272(m, aL+507936, b+40)
	a = m.M
	V = aM
	goto E
M:
	Fn189(m, b+168)
	a = m.M
	goto N
I:
	W = b + 24
	goto J
K:
	X = b + 32
	goto L
}
func Fn1099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aQ, b, w, J, aR, aS, K, L, aT, e, x, aU, N, y, O, aV int32
	var c, z, P, Q, aW, aX, aY, R, aZ, a0, A, l, a1, S, T, a2 int32
	var B, a3, a4, a5, U, a6, a7, V, W, a8, n, d, h, a9, X, j int32
	var ba, k, Y, f, o, C, Z, D, E, aa, ab, ac, ad, bb, p, ae int32
	var af, ag, bc, ah, bd, F, ai, be, aj, ak, bf, q, al, bg, bh, am int32
	var an, bi, bj, ao, G, H, bk, r, bl, ap, aq, ar, bm, bn, as, bo int32
	var at, au, av, aw, s, ax, g, bp, i, t, bq, ay, az, aA, u, aB int32
	var aC, aD, aE, aF, aG, aH, br, bs, aI, aJ, I, bt, bu, bv, aK, bw int32
	var v, aL, aM int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, aN int64
	var bM, aO, aP, bN, bO, bP, bQ, bR, bS, bT int64
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	w = m.G1
	bx = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bx
	J = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 79
	if J != 2 {
		goto i
	}
	K = w + 507244
j:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1092(m, b+16, L, K)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aT != 1 {
		goto k
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 80
	return
i:
	aR = m.G1
	aS = Fn272(m, aR+507240, b+56)
	a = m.M
	K = aS
	goto j
k:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x == 0 {
		goto c
	}
	aU = m.G2
	N = J
	y = 0
	O = 0
l:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = *(*int32)(unsafe.Add(a, uint32(aV+y<<2)))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		Q = z
		goto m
	}
	P = z + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = P
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+87)))
	if aX&32 != 0 {
		goto n
	}
	aY = m.G14
	R = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < R {
		A = Q
		goto o
	}
	aZ = m.G14
	*(*int32)(unsafe.Add(a, uint32(aZ))) = R + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	A = a0
o:
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
p:
	l = m.Env.Malloc(m, int32(8))
	a = m.M
	if l == 0 {
		goto q
	}
	a1 = m.G14
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a2 + 526564
b:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	I = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bP
	bt = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 79
	if bt != 2 {
		goto r
	}
	aK = I + 507260
s:
	Fn1049(m, b+16, L, aK)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bw == 0 {
		goto t
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
u:
	br = m.G1
	bs = m.G1
	Fn217(m, bs+69374, 41, br+497560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	goto u
w:
	u = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aB + -1
	if aB != 1 {
		goto x
	}
	Fn501(m, d)
	a = m.M
x:
	if g == -1 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aC + -1
	if aC != 1 {
		goto f
	}
	m.Env.Free(m, g)
	a = m.M
f:
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aD + -1
	if aD != 1 {
		goto y
	}
	Fn502(m, u)
	a = m.M
y:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(x) < uint32(aG) {
		goto z
	}
	aH = aG
A:
	if uint32(ax) < uint32(aH) {
		N = g
		y = ax
		O = u
		goto l
	}
	goto c
B:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ax = y + 1
	g = *(*int32)(unsafe.Add(a, uint32(s)))
C:
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = bp
D:
	if i == -1 {
		goto C
	}
	if i < 0 {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bq = base.B2i32(t == i)
	if t == i {
		goto E
	}
	ay = t
F:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ay
	if bq == 0 {
		i = t
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aA + 1
	if -1 < aA {
		goto w
	}
	goto B
G:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn2748(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn2748(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn2748(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	B = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bC
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 79
	if a3 != 2 {
		goto K
	}
	U = B + 507276
L:
	Fn1093(m, b+16, c, U)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a6 != 1 {
		goto M
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	goto b
K:
	a4 = m.G1
	a5 = Fn272(m, a4+507272, b+56)
	a = m.M
	U = a5
	goto L
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn850(m, b+16, b+12, l2, l3)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a8 != 1 {
		goto N
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if W == 0 {
		goto b
	}
	m.Env.Free(m, V)
	a = m.M
	goto b
N:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = m.Env.Malloc(m, int32(20))
	a = m.M
	if d == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967298
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	Fn1123(m, b+16, l3, d)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if h == 0 {
		goto O
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = m.Env.Malloc(m, int32(16))
	a = m.M
	if j == 0 {
		goto I
	}
	ba = 3
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967297
	k = m.Env.Malloc(m, int32(28))
	a = m.M
	if k == 0 {
		goto H
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+24)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	C = o & X
	bL = *(*int64)(unsafe.Add(a, uint32(f+C)))
	aN = bL & -9187201950435737472
	if aN != 0 {
		aP = aN
		aa = C
		goto P
	}
	Z = C
	D = 8
Q:
	E = (Z + D) & o
	bM = *(*int64)(unsafe.Add(a, uint32(f+E)))
	aO = bM & -9187201950435737472
	if aO == 0 {
		Z = E
		D = D + 8
		goto Q
	}
	aP = aO
	aa = E
P:
	ab = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aP)))>>3) + aa) & o
	ac = int32(*(*int8)(unsafe.Add(a, uint32(f+ab))))
	if ac < 0 {
		p = ab
		ae = ac
		goto R
	}
	bN = *(*int64)(unsafe.Add(a, uint32(f)))
	ad = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bN&-9187201950435737472))) >> 3)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f+ad))))
	p = ad
	ae = bb
R:
	af = int32(uint32(X) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(af)
	ag = -8
	*(*uint8)(unsafe.Add(a, uint32(f+(p+ag)&o+8))) = uint8(af)
	bc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bc - ae&ah
	bd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bd + ah
	F = f + (0-p)*12
	*(*int32)(unsafe.Add(a, uint32(F+-4))) = k
	ai = F + ag
	*(*int32)(unsafe.Add(a, uint32(ai))) = j
	*(*int32)(unsafe.Add(a, uint32(F+-12))) = a9
	s = ai
	goto h
O:
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = be + -8
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+12)))
	if bf != 3 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	H = n
T:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(aU+133)<<32 | base.I64_extend_i32_u(b+68)
	bk = m.G1
	Fn214(m, b+16, bk+30134, b+56)
	a = m.M
	r = m.Env.Malloc(m, int32(12))
	a = m.M
	if r == 0 {
		goto G
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bl
	bO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(r))) = bO
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ap + -1
	if ap != 1 {
		goto U
	}
	Fn489(m, b+72)
	a = m.M
U:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar + -1
	if ar != 1 {
		goto V
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn501(m, bm)
	a = m.M
V:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	as = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N & -256
	*(*int32)(unsafe.Add(a, uint32(l0))) = as
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bo + 493616
	goto b
S:
	q = ak + 8
	al = b + 16
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	switch bg + -2 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
	bh = 2
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(bh)
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(al))) = an
	if am == an {
		goto Y
	}
	bi = 3
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(q))) = am
X:
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	if G == 0 {
		s = aj
		goto h
	}
	H = G
	goto T
W:
	ao = m.G1
	Fn217(m, ao+204526, 113, ao+526044)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bj = m.G1
	Fn247(m, bj+494736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ay = i + 1
	goto F
z:
	aH = x
	goto A
r:
	bu = m.G1
	bv = Fn272(m, bu+507256, b+56)
	a = m.M
	aK = bv
	goto s
t:
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	Fn850(m, l0, b+72, l2, l3)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
}
func Fn1120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var br, G, I, O, c, F, al, am, R, an, ao, H, f, bs, J, ap int32
	var S, T, aq, ar, as, at, U, V, au, av, aw, ax, W, ay, X, Y int32
	var az, aA, bt, P, aB, Z, aC, aD, aa, aE, b, aF, ab, ac, aG, ad int32
	var aH, aI, aJ, aK, aL, g, ae, bu, aM, af, ag, K, aN, ah, ai, aO int32
	var aP, bv, L, aQ, bw, aR, aj, aS, aT, aU, aV, N, aW, bx, l, by int32
	var h, aX, aY, aZ, a0, a1, a2, a3, a4, bz, bA, ak, bB, a5, a6, Q int64
	var bC, i, n, o, p, q, r, s, t, u, d, v, bD, a7, bE, a8 int64
	var a9, bF, bG, ba, bb, bc, bd, be, bf, bg, bH, j, bh, bi, bj, bk int64
	var bl, bm, bn, bI, bJ, k, w, x, y, z, A, B, C, D, e, E int64
	var bK, bo, bL, bp, bq, bM, bN, bO, bP int64
	br = m.G0
	G = br - 16
	m.G0 = G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = I + 1
	if O == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = c + 1
	al = int32(uint32(F) >> 3)
	am = al * 7
	if uint32(c) < 8 {
		goto e
	}
	R = am
f:
	if uint32(O) <= uint32(int32(uint32(R)>>1)) {
		goto g
	}
	an = R + 1
	if uint32(an) < uint32(O) {
		goto h
	}
	ao = an
i:
	Fn293(m, G, 8, ao)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	if f == 0 {
		N = H
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I == 0 {
		goto j
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	aX = 56
	aY = 65280
	aZ = 40
	a0 = 16711680
	a1 = 24
	a2 = 4278190080
	a3 = 8
	a4 = -1
	bz = *(*int64)(unsafe.Add(a, uint32(J)))
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ap = I
	S = 0
	T = J
	ak = (bz ^ a4) & -9187201950435737472
k:
	if ak != 0 {
		V = S
		au = T
		Q = ak
		goto l
	}
	aq = S
	ar = T
m:
	as = 8
	at = aq + as
	U = ar + as
	bB = *(*int64)(unsafe.Add(a, uint32(U)))
	a5 = -9187201950435737472
	a6 = bB & a5
	if a6 == a5 {
		aq = at
		ar = U
		goto m
	}
	V = at
	au = U
	Q = a6 ^ -9187201950435737472
l:
	av = 3
	aw = int32(uint32(base.I32_wrap_i64(base.I64_ctz(Q)))>>(uint(av)%32)) + V
	bC = *(*int64)(unsafe.Add(a, uint32(J-aw<<(uint(av)%32)+-8)))
	i = bA ^ bC
	n = 56
	o = 65280
	p = 40
	q = 16711680
	r = 24
	s = 4278190080
	t = 8
	u = (i<<(uint(n)%64) | i&o<<(uint(p)%64) | (i&q<<(uint(r)%64) | i&s<<(uint(t)%64)) | (int64(uint64(i)>>(uint(t)%64))&s | int64(uint64(i)>>(uint(r)%64))&q | (int64(uint64(i)>>(uint(p)%64))&o | int64(uint64(i)>>(uint(n)%64))))) * -6364136223846793006
	d = u<<(uint(n)%64) | u&o<<(uint(p)%64) | (u&q<<(uint(r)%64) | u&s<<(uint(t)%64)) | (int64(uint64(u)>>(uint(t)%64))&s | int64(uint64(u)>>(uint(r)%64))&q | (int64(uint64(u)>>(uint(p)%64))&o | int64(uint64(u)>>(uint(n)%64)))) ^ i*3278503208170049880
	v = (d<<(uint(n)%64) | d&o<<(uint(p)%64) | (d&q<<(uint(r)%64) | d&s<<(uint(t)%64)) | (int64(uint64(d)>>(uint(t)%64))&s | int64(uint64(d)>>(uint(r)%64))&q | (int64(uint64(d)>>(uint(p)%64))&o | int64(uint64(d)>>(uint(n)%64))))) * (h ^ a4)
	ax = base.I32_wrap_i64(base.I64_rotl(v<<(uint(n)%64)|v&o<<(uint(p)%64)|(v&q<<(uint(r)%64)|v&s<<(uint(t)%64))|(int64(uint64(v)>>(uint(t)%64))&s|int64(uint64(v)>>(uint(r)%64))&q|(int64(uint64(v)>>(uint(p)%64))&o|int64(uint64(v)>>(uint(n)%64))))^d*(h<<(uint(aX)%64)|h&aY<<(uint(aZ)%64)|(h&a0<<(uint(a1)%64)|h&a2<<(uint(a3)%64))|(int64(uint64(h)>>(uint(a3)%64))&a2|int64(uint64(h)>>(uint(a1)%64))&a0|(int64(uint64(h)>>(uint(aZ)%64))&aY|int64(uint64(h)>>(uint(aX)%64))))), d))
	W = H & ax
	bD = *(*int64)(unsafe.Add(a, uint32(f+W)))
	a7 = bD & -9187201950435737472
	if a7 != 0 {
		a9 = a7
		az = W
		goto n
	}
	ay = W
	X = 8
o:
	Y = (ay + X) & H
	bE = *(*int64)(unsafe.Add(a, uint32(f+Y)))
	a8 = bE & -9187201950435737472
	if a8 == 0 {
		ay = Y
		X = X + 8
		goto o
	}
	a9 = a8
	az = Y
n:
	aA = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(a9)))>>3) + az) & H
	bt = int32(*(*int8)(unsafe.Add(a, uint32(f+aA))))
	if bt < 0 {
		P = aA
		goto p
	}
	bF = *(*int64)(unsafe.Add(a, uint32(f)))
	P = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bF&-9187201950435737472))) >> 3)
p:
	aB = int32(uint32(ax) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(f+P))) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(f+(P+-8)&H+8))) = uint8(aB)
	Z = -1
	aC = 3
	bG = *(*int64)(unsafe.Add(a, uint32(J+(aw^Z)<<(uint(aC)%32))))
	*(*int64)(unsafe.Add(a, uint32(f+(P^Z)<<(uint(aC)%32)))) = bG
	aD = ap + Z
	if aD != 0 {
		ap = aD
		S = V
		T = au
		ak = (Q + -1) & Q
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bs - I
	aa = -1
	if c == 0 {
		N = aa
		goto a
	}
	aE = (c<<3 + 15) & -8
	if c+aE == -9 {
		N = aa
		goto a
	}
	m.Env.Free(m, J-aE)
	a = m.M
	N = aa
a:
	m.G0 = G + 16
	return N
d:
	aW = m.G1
	bx = m.G0
	l = bx - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aW + 86859
	by = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(by)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aW + 523016
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn2772(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if F != 0 {
		goto q
	}
	aV = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aV - I
	N = -1
	goto a
e:
	R = c
	goto f
h:
	ao = O
	goto i
q:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = 0
	ab = al + base.B2i32(F&7 != aF)
	if ab == 1 {
		aK = aF
		goto s
	}
	ac = 0
	aG = ab & 1073741822
t:
	ad = b + ac
	ba = *(*int64)(unsafe.Add(a, uint32(ad)))
	bb = -1
	bc = 7
	bd = 72340172838076673
	be = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(ad))) = int64(uint64(ba^bb)>>(uint(bc)%64))&bd + (ba | be)
	aH = ad + 8
	bf = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = int64(uint64(bf^bb)>>(uint(bc)%64))&bd + (bf | be)
	aI = ac + 16
	aJ = aG + -2
	if aJ != 0 {
		ac = aI
		aG = aJ
		goto t
	}
	if ab&1 == 0 {
		goto u
	}
	aK = aI
s:
	aL = b + aK
	bg = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = int64(uint64(bg^-1)>>7)&72340172838076673 + (bg | 9187201950435737471)
u:
	if uint32(F) < 8 {
		goto v
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b+F))) = bH
b:
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	bh = 56
	bi = 65280
	bj = 40
	bk = 16711680
	bl = 24
	bm = 4278190080
	bn = 8
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	g = 0
w:
	ae = b + g
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if bu != 128 {
		goto c
	}
	aM = 3
	af = b + (g^-1)<<(uint(aM)%32)
x:
	bJ = *(*int64)(unsafe.Add(a, uint32(b-g<<(uint(aM)%32)+-8)))
	k = bI ^ bJ
	w = 56
	x = 65280
	y = 40
	z = 16711680
	A = 24
	B = 4278190080
	C = 8
	D = (k<<(uint(w)%64) | k&x<<(uint(y)%64) | (k&z<<(uint(A)%64) | k&B<<(uint(C)%64)) | (int64(uint64(k)>>(uint(C)%64))&B | int64(uint64(k)>>(uint(A)%64))&z | (int64(uint64(k)>>(uint(y)%64))&x | int64(uint64(k)>>(uint(w)%64))))) * -6364136223846793006
	e = D<<(uint(w)%64) | D&x<<(uint(y)%64) | (D&z<<(uint(A)%64) | D&B<<(uint(C)%64)) | (int64(uint64(D)>>(uint(C)%64))&B | int64(uint64(D)>>(uint(A)%64))&z | (int64(uint64(D)>>(uint(y)%64))&x | int64(uint64(D)>>(uint(w)%64)))) ^ k*3278503208170049880
	E = (e<<(uint(w)%64) | e&x<<(uint(y)%64) | (e&z<<(uint(A)%64) | e&B<<(uint(C)%64)) | (int64(uint64(e)>>(uint(C)%64))&B | int64(uint64(e)>>(uint(A)%64))&z | (int64(uint64(e)>>(uint(y)%64))&x | int64(uint64(e)>>(uint(w)%64))))) * (j ^ -1)
	ag = base.I32_wrap_i64(base.I64_rotl(E<<(uint(w)%64)|E&x<<(uint(y)%64)|(E&z<<(uint(A)%64)|E&B<<(uint(C)%64))|(int64(uint64(E)>>(uint(C)%64))&B|int64(uint64(E)>>(uint(A)%64))&z|(int64(uint64(E)>>(uint(y)%64))&x|int64(uint64(E)>>(uint(w)%64))))^e*(j<<(uint(bh)%64)|j&bi<<(uint(bj)%64)|(j&bk<<(uint(bl)%64)|j&bm<<(uint(bn)%64))|(int64(uint64(j)>>(uint(bn)%64))&bm|int64(uint64(j)>>(uint(bl)%64))&bk|(int64(uint64(j)>>(uint(bj)%64))&bi|int64(uint64(j)>>(uint(bh)%64))))), e))
	K = c & ag
	bK = *(*int64)(unsafe.Add(a, uint32(b+K)))
	bo = bK & -9187201950435737472
	if bo != 0 {
		aO = K
		bq = bo
		goto y
	}
	aN = K
	ah = 8
z:
	ai = (aN + ah) & c
	bL = *(*int64)(unsafe.Add(a, uint32(b+ai)))
	bp = bL & -9187201950435737472
	if bp == 0 {
		aN = ai
		ah = ah + 8
		goto z
	}
	aO = ai
	bq = bp
y:
	aP = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bq)))>>3) + aO) & c
	bv = int32(*(*int8)(unsafe.Add(a, uint32(b+aP))))
	if bv < 0 {
		L = aP
		goto A
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)))
	L = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bM&-9187201950435737472))) >> 3)
A:
	if uint32((L-K^(g-K))&c) < 8 {
		goto B
	}
	aQ = b + L
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	aR = int32(uint32(ag) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(b+(L+-8)&c+8))) = uint8(aR)
	aj = b + (L^-1)<<3
	if bw != 255 {
		goto C
	}
	aS = 255
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(b+c&(g+-8)+8))) = uint8(aS)
	bN = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = bN
c:
	if g != c {
		g = g + 1
		goto w
	}
	if uint32(c) < 8 {
		goto D
	}
	aU = am
E:
	aV = aU
	goto r
v:
	if F == 0 {
		goto b
	}
	base.MemoryCopy(m, b+8, b, F)
	goto b
B:
	aT = int32(uint32(ag) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(b+c&(g+-8)+8))) = uint8(aT)
	goto c
C:
	bO = *(*int64)(unsafe.Add(a, uint32(af)))
	bP = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(af))) = bP
	*(*int64)(unsafe.Add(a, uint32(aj))) = bO
	goto x
D:
	aU = c
	goto E
}
func Fn1186(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aP, b, S, g, s, aQ, aR, aS, aT, aU, t, T, aV, U, c, aW int32
	var V, H, W, u, X, aX, aY, Y, Z, f, v, I, aa, ab, h, ac int32
	var i, w, aZ, a0, a1, a2, a3, x, ad, a4, ae, d, a5, y, af, z int32
	var ag, a6, a7, ah, ai, j, A, q, J, aj, ak, B, C, al, k, D int32
	var a8, a9, ba, bb, bc, E, am, bd, an, e, be, K, ao, F, ap, bf int32
	var bg, aq, ar, bh, l, G, L, as, at, N, bi, au, O, n, o, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, P, aO, bj, bk, bl, bm, bn, bo, bp, r, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, Q, p, R, bY int64
	_ = bi
	aP = m.G0
	b = aP - 320
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if S == 0 {
		goto j
	}
	g = m.Env.PyObject_Repr(m, S)
	a = m.M
	if g != 0 {
		goto k
	}
	s = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if s == 0 {
		goto l
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[0])))
	if aS == 2 {
		goto m
	}
	Fn187(m, b+319)
	a = m.M
m:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[1])))
	if aR == aU {
		goto n
	}
	t = b + 200
	T = 0
	aV = m.G0
	U = 48
	c = aV - U
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(T)
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aW)
	Fn3039(m, c+36, c+47)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = bu
	m.G0 = c + U
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	u = b + 200
	bv = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
a:
	m.G0 = b + 320
	return
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ac == 0 {
		goto p
	}
	i = m.Env.PyObject_Repr(m, ac)
	a = m.M
	if i != 0 {
		goto q
	}
	w = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if w == 0 {
		goto r
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[0])))
	if a1 == 2 {
		goto s
	}
	Fn187(m, b+319)
	a = m.M
s:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[1])))
	if a0 == a3 {
		goto t
	}
	x = b + 240
	ad = 0
	a4 = m.G0
	ae = 48
	d = a4 - ae
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ad)
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(a5)
	Fn3039(m, d+36, d+47)
	a = m.M
	bC = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = bF
	m.G0 = d + ae
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	z = b + 240
	bG = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bJ
	r = h
b:
	if r == 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, bq)
	a = m.M
	goto a
v:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn194(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn193(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	X = m.Env.PyUnicode_AsUTF8AndSize(m, g, b+36)
	a = m.M
	if X != 0 {
		goto x
	}
	Fn239(m, b+112)
	a = m.M
	bz = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bB
	aX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aY
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
l:
	Fn189(m, b+200)
	a = m.M
	goto o
j:
	V = 4
	H = m.Env.Malloc(m, V)
	a = m.M
	if H == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 1701736270
	W = 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	h = V
	goto c
x:
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if f != 0 {
		goto y
	}
	I = 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		h = f
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		h = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = f
	goto c
y:
	v = m.Env.Malloc(m, f)
	a = m.M
	if v == 0 {
		goto v
	}
	if f == 0 {
		I = v
		goto g
	}
	base.MemoryCopy(m, v, X, f)
	I = v
	goto g
d:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if al == 0 {
		goto z
	}
	k = m.Env.PyObject_Repr(m, al)
	a = m.M
	if k != 0 {
		goto A
	}
	D = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if D == 0 {
		goto B
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[0])))
	if ba == 2 {
		goto C
	}
	Fn187(m, b+319)
	a = m.M
C:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[1])))
	if a9 == bc {
		goto D
	}
	E = b + 280
	am = 0
	bd = m.G0
	an = 48
	e = bd - an
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(am)
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(be)
	Fn3039(m, e+36, e+47)
	a = m.M
	bN = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(E))) = bQ
	m.G0 = e + an
E:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	F = b + 280
	bR = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
f:
	if C != 0 {
		r = h
		goto b
	}
	m.Env.Free(m, B)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = bh
	goto b
F:
	Fn194(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn194(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn193(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ag = m.Env.PyUnicode_AsUTF8AndSize(m, i, b+36)
	a = m.M
	if ag != 0 {
		goto H
	}
	Fn239(m, b+112)
	a = m.M
	bK = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bM
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a7
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		r = h
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		r = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = h
	goto b
r:
	Fn189(m, b+240)
	a = m.M
	goto u
p:
	y = m.Env.Malloc(m, int32(4))
	a = m.M
	if y == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 1701736270
	af = 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	B = y
	C = 0
	goto d
H:
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j != 0 {
		goto I
	}
	q = 1
h:
	J = base.B2i32(j == 0)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		B = q
		C = J
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		B = q
		C = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	B = q
	C = J
	goto d
I:
	A = m.Env.Malloc(m, j)
	a = m.M
	if A == 0 {
		goto F
	}
	if j == 0 {
		q = A
		goto h
	}
	base.MemoryCopy(m, A, ag, j)
	q = A
	goto h
e:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	bi = base.B2i32(N == 1)
	if N == 1 {
		goto J
	}
	au = 5
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	O = m.G1
	n = O + 53572
	o = O + 53582
	if N == 1 {
		goto L
	}
	av = o
M:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if aw != 0 {
		goto N
	}
	ax = 5
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	if aw != 0 {
		goto P
	}
	ay = o
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	if az != 0 {
		goto R
	}
	aA = 5
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	if az != 0 {
		goto T
	}
	aB = o
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+38)))
	if aC != 0 {
		goto V
	}
	aD = 5
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	if aC != 0 {
		goto X
	}
	aE = o
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+39)))
	if aF != 0 {
		goto Z
	}
	aG = 5
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	if aF != 0 {
		goto ab
	}
	aH = o
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if aI != 0 {
		goto ad
	}
	aJ = 5
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	if aI != 0 {
		goto af
	}
	aK = o
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	if aL != 0 {
		goto ah
	}
	aM = 5
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	if aL != 0 {
		goto aj
	}
	aN = o
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	P = m.G2
	Q = 32
	p = base.I64_extend_i32_u(P+8) << (uint(Q) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p | base.I64_extend_i32_u(b+96)
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p | base.I64_extend_i32_u(b+88)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p | base.I64_extend_i32_u(b+80)
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p | base.I64_extend_i32_u(b+72)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p | base.I64_extend_i32_u(b+64)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p | base.I64_extend_i32_u(b+56)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p | base.I64_extend_i32_u(b+48)
	aO = 12
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_extend_i32_u(P+139)<<(uint(Q)%64) | base.I64_extend_i32_u(l1+aO)
	R = base.I64_extend_i32_u(P+33) << (uint(Q) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R | base.I64_extend_i32_u(b+36)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R | base.I64_extend_i32_u(b+24)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R | base.I64_extend_i32_u(b+aO)
	Fn214(m, b, O+32372, b+104)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bj == 0 {
		goto al
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.Env.Free(m, bk)
	a = m.M
al:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bl == 0 {
		goto am
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.Env.Free(m, bm)
	a = m.M
am:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bn == 0 {
		goto an
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, bo)
	a = m.M
an:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bp
	bY = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
ao:
	Fn194(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn194(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn193(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l != 0 {
		goto ar
	}
	L = 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	ap = m.Env.PyUnicode_AsUTF8AndSize(m, k, b+96)
	a = m.M
	if ap != 0 {
		goto aq
	}
	Fn239(m, b+112)
	a = m.M
	bV = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bX
	bf = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bg
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto f
B:
	Fn189(m, b+280)
	a = m.M
	goto E
z:
	K = m.Env.Malloc(m, int32(4))
	a = m.M
	if K == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 1701736270
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	goto e
ar:
	G = m.Env.Malloc(m, l)
	a = m.M
	if G == 0 {
		goto ao
	}
	if l == 0 {
		L = G
		goto i
	}
	base.MemoryCopy(m, G, ap, l)
	L = G
	goto i
J:
	au = 4
	goto K
L:
	av = n
	goto M
N:
	ax = 4
	goto O
P:
	ay = n
	goto Q
R:
	aA = 4
	goto S
T:
	aB = n
	goto U
V:
	aD = 4
	goto W
X:
	aE = n
	goto Y
Z:
	aG = 4
	goto aa
ab:
	aH = n
	goto ac
ad:
	aJ = 4
	goto ae
af:
	aK = n
	goto ag
ah:
	aM = 4
	goto ai
aj:
	aN = n
	goto ak
}
func Fn1210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, b, aL, I, Q, aM, aN, aO, aP, aQ, J, R, S, T, l, aR int32
	var aS, aT, n, K, U, aU, aV, aW, V, W, aX, aY, aZ, a0, s, t int32
	var X, Y, a1, a2, u, a3, Z, aa, v, a4, a5, a6, a7, a8, ab, a9 int32
	var ac, ba, p, bb, w, x, y, bc, ad, ae, af, ag, bd, be, z, bf int32
	var bg, bh, L, bi, ah, N, ai, aj, bj, g, bk, O, bl, f, ak, al int32
	var bm, am, an, bn, bo, bp, bq, br, bs, bt, ao, ap, aq, bu, ar, as int32
	var at, bv, au, bw, bx, by, bz, h, bA, A, B, C, bB, av, aw, D int32
	var E, ax, ay, az, aA, q, i, j, k, F, G, aB, aC, aD, aE, bC int32
	var bD, bE, c, d, e, r, H, P, aF, bF, o, bG, aG, bH, bI, bJ int32
	var aH, aI, bK int32
	var bL, bM, bN, bO, bP, aJ, bQ int64
	aK = m.G0
	b = aK - 368
	m.G0 = b
	aL = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[10])))
	if I <= -1 {
		goto n
	}
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[10]))) = I + 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[49]))))
	if aM == 0 {
		goto o
	}
	Fn186(m)
	a = m.M
o:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	aN = m.G1
	Fn232(m, b+16, aN+497968, l1, l2, b, 2)
	a = m.M
	bL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bL != 1 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	r = aO
	H = aP
	P = aQ
i:
	if P != 1 {
		goto q
	}
	if H != 0 {
		goto r
	}
	m.Env.PyErr_SetRaisedException(m, r)
	a = m.M
s:
	aH = 0
t:
	aI = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[10]))) = bK + -1
	m.G0 = b + 368
	return aH
a:
	Fn322(m, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = 0
	r = c
	H = d
	P = e
	goto i
j:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+344))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+340))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+336))
	c = bC
	d = bD
	e = bE
	goto a
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = as
	G = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = at
	if G == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	if F == 0 {
		c = i
		d = j
		e = k
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aD {
		c = i
		d = j
		e = k
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aE
	if aE != 0 {
		c = i
		d = j
		e = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = i
	d = j
	e = k
	goto a
d:
	Fn322(m, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = 0
	aH = q
	goto t
k:
	bu = m.G1
	ar = 1
	if ap&ar != 0 {
		goto u
	}
	c = bu + 495460
	d = ar
	e = 1
	goto a
g:
	if s == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l0 + 228
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = an
	Fn414(m, b+312, b+280, a0)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if bn != 1 {
		goto v
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+344))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+340))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+336))
	Fn411(m, b+280)
	a = m.M
	c = bo
	d = bp
	e = bq
	goto a
w:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	O = m.G1
	bl = m.G0
	f = bl - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(f))) = O + 461977
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O + 526252
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 367
	ak = m.G2
	aJ = 32
	al = 8
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(ak+28)<<(uint(aJ)%64) | base.I64_extend_i32_u(f+al)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(ak+al)<<(uint(aJ)%64) | base.I64_extend_i32_u(f)
	bm = m.G1
	Fn217(m, bm+3518, f+16, O+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(t))) = X + 1
	goto g
A:
	aj = m.G1
	bj = m.G0
	g = bj - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aj + 202413
	bk = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aj + 523828
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2772(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bh = m.G0
	L = bh - 16
	m.G0 = L
	if I != -1 {
		goto B
	}
	bi = m.G2
	ah = 8
	N = m.G1
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = base.I64_extend_i32_u(bi+ah)<<32 | base.I64_extend_i32_u(N+525876)
	Fn217(m, N+3861, L+ah, N+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if J != 0 {
		goto C
	}
	R = -1
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if J != 0 {
		goto E
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S == 0 {
		goto A
	}
	T = l0 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l == 0 {
		goto m
	}
	aR = m.G15
	if l == aR {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	Fn519(m, b+16, T)
	a = m.M
	Fn484(m, b+240, l)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if aS == 0 {
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if aT == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+272))
	K = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if K == 0 {
		goto G
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if U == 0 {
		goto H
	}
	m.T0[U].(func(*base.Module, int32))(m, K)
	a = m.M
H:
	aU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aU == 0 {
		goto b
	}
	m.Env.Free(m, K)
	a = m.M
b:
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+87)))
	if aY&17 == 0 {
		goto I
	}
	Fn454(m, b+312, b+12, b+16)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if aZ == 0 {
		goto J
	}
	goto j
C:
	R = J
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4294967296
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 312
	ag = 16
	bd = Fn439(m, b+ag, af+206542, ag)
	a = m.M
	if bd != 0 {
		goto x
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = be
	bO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bO
	z = m.Env.Malloc(m, int32(12))
	a = m.M
	if z == 0 {
		goto w
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bf
	bP = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(z))) = bP
	bg = m.G1
	r = bg + 526220
	H = z
	P = 1
	goto i
m:
	ab = b + 16
	Fn519(m, ab, T)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	ac = 8
	Fn452(m, b+312, a9+ac, b+ac, ab)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if ba != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn321(m, b+312, b+160)
	a = m.M
	bN = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if bN != 1 {
		q = p
		goto d
	}
	bb = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(b)+344))
	x = *(*int32)(unsafe.Add(a, uint32(b)+340))
	y = *(*int32)(unsafe.Add(a, uint32(b)+336))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[10])))
	if 0 < bc {
		goto K
	}
	Fn224(m, p)
	a = m.M
	c = w
	d = x
	e = y
	goto a
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	ao = a6
	ap = a8
	aq = a7
	goto k
I:
	Y = b + 312
	Fn349(m, Y, l)
	a = m.M
	a1 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = base.I64_extend_i32_u(a1+43)<<32 | base.I64_extend_i32_u(Y)
	a2 = m.G1
	Fn214(m, b+352, a2+33504, b+240)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+316))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	switch a3 + 1 {
	case 0:
		goto L
	case 1:
		goto e
	default:
	}
	m.Env.Free(m, u)
	a = m.M
e:
	v = m.Env.Malloc(m, int32(12))
	a = m.M
	if v == 0 {
		goto y
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = a4
	bM = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(v))) = bM
	a5 = m.G1
	c = a5 + 493136
	d = v
	e = 1
	goto a
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	s = *(*int32)(unsafe.Add(a, uint32(b)+180))
	t = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if t == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if X < 1073741824 {
		goto z
	}
	goto g
G:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[10])))
	if !(0 < aW) {
		Fn224(m, n)
		a = m.M
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
L:
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto e
K:
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		c = w
		d = x
		e = y
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		c = w
		d = x
		e = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = w
	d = x
	e = y
	goto a
B:
	ai = m.G1
	Fn217(m, ai+205496, 125, ai+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	br = *(*int32)(unsafe.Add(a, uint32(b)+324))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+320))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn411(m, b+280)
	a = m.M
	ao = br
	ap = bt
	aq = bs
	goto k
u:
	as = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ao
	at = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aq
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	au = 8
	Fn452(m, b+312, bv+au, b+au, b+16)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if bw == 1 {
		bx = *(*int32)(unsafe.Add(a, uint32(b)+344))
		by = *(*int32)(unsafe.Add(a, uint32(b)+340))
		bz = *(*int32)(unsafe.Add(a, uint32(b)+336))
		i = bx
		j = by
		k = bz
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn321(m, b+312, b+160)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if bQ != 1 {
		goto M
	}
	bA = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(b)+344))
	B = *(*int32)(unsafe.Add(a, uint32(b)+340))
	C = *(*int32)(unsafe.Add(a, uint32(b)+336))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[10])))
	if 0 < bB {
		goto N
	}
	Fn224(m, h)
	a = m.M
	i = A
	j = B
	k = C
	goto c
M:
	D = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = at
	E = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = as
	if D == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	if E == 0 {
		q = h
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < az {
		q = h
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aA
	if aA != 0 {
		q = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	q = h
	goto d
N:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		i = A
		j = B
		k = C
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		i = A
		j = B
		k = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = A
	j = B
	k = C
	goto c
r:
	bI = *(*int32)(unsafe.Add(a, uint32(r+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(r+12)))
	Fn190(m, H, bI, bJ)
	a = m.M
	goto s
q:
	aF = m.G1
	bF = m.G0
	o = bF - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(o))) = aF + 205295
	bG = m.G2
	aG = 8
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(bG+aG)<<32 | base.I64_extend_i32_u(o)
	bH = m.G1
	Fn217(m, bH+3861, o+aG, aF+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cb, b, cc, Z, cd, aO, j, x, aP, aa, D, ab, aQ, ac, r, aR int32
	var aS, ce, ad, s, aT, ae, aU, aV, aW, cf, af, aX, aY, aZ, a0, cg int32
	var ch, ci, cj, ck, cl, cm, E, a1, cn, a2, l, k, y, a3, ag, F int32
	var ah, a4, ai, t, a5, a6, co, aj, u, a7, ak, a8, a9, ba, cp, al int32
	var bb, bc, bd, be, cq, cr, cs, ct, cu, cv, cw, cx, G, H, cy, n int32
	var am, bf, bg, cz, bh, bi, an, ao, cA, cB, cC, cD, cE, ap, bj, bk int32
	var bl, aq, ar, bm, cF, cG, cH, cI, cJ, bn, bo, bp, cK, cL, cM, cN int32
	var v, I, J, bq, cO, cP, br, bs, as, K, bt, bu, cQ, o, bv, cR int32
	var bw, bx, at, au, cS, cT, cU, cV, cW, by, av, aw, bz, bA, cX, ax int32
	var cY, g, bB, bC, cZ, L, bD, bE, c0, p, bF, c1, bG, bH, ay, az int32
	var c2, c3, c4, c5, c6, bI, aA, aB, c7, bJ, c8, N, O, aC, aD, bK int32
	var c9, da, P, bL, bM, db, q, bN, dc, bO, bP, aE, aF, dd, de, df int32
	var dg, dh, bQ, bR, bS, di, z, e, h, bT, d, Q, R, S, bU, dj int32
	var dk, aG, dl, dm, aH, bV, bW, dn, T, aI, bX, do, aJ, dp, aK, dq int32
	var aL, A, U, dr, bY, B, ds, dt, V, C, du, bZ, aM, dv, b0, dw int32
	var dx, b1, dy, b2, b3, dz, w, W, b4, dA, aN, dB, i, b5, b6, dC int32
	var dD int32
	var dE, dF, dG, dH, dI, b7, b8, dJ, dK, dL, dM, X, dN, dO, f, c int64
	var b9, Y, ca, dP int64
	cb = m.G0
	b = cb - 112
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
c:
	m.G0 = b + 112
	return
p:
	X = *(*int64)(unsafe.Add(a, uint32(b)+20))
	O = m.Env.Malloc(m, int32(6))
	a = m.M
	if O == 0 {
		goto z
	}
	aC = base.I32_wrap_i64(int64(uint64(X) >> 32))
	aD = base.I32_wrap_i64(int64(uint64(X) >> 8))
	bK = m.G1
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(bK)+uint32(_consts[50]))))
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(c9)
	da = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(O))) = da
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 4294967296
	switch base.I32_wrap_i64(X) & 255 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aD)
	b2 = m.G2
	b9 = 32
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(b2+32)<<(uint(b9)%64) | base.I64_extend_i32_u(b+56)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(b2+64)<<(uint(b9)%64) | base.I64_extend_i32_u(b+28)
	b3 = m.G1
	dz = Fn306(m, b+36, b3+518148, b3+32106, b+72)
	a = m.M
	if dz != 0 {
		goto g
	}
h:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dD
	dP = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dP
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = 27917287481
	goto c
i:
	if N == -1 {
		goto p
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
d:
	J = m.Env.Malloc(m, int32(3))
	a = m.M
	if J == 0 {
		goto D
	}
	bq = m.G1
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+2)) = uint8(cO)
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(bq)+uint32(_consts[53]))))
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(cP)
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 4294967296
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = br
	bs = v + -1114111
	if uint32(v) < uint32(bs) {
		goto E
	}
	as = bs
F:
	if as == 0 {
		goto G
	}
	switch as + -1 {
	default:
	case 1:
		goto H
	}
	L = b + 36
	bD = 20
	bE = 1
	c0 = m.G0
	p = c0 - 16
	m.G0 = p
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	c1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bG = 8
	bH = bF << 1
	if uint32(bD) < uint32(bH) {
		goto I
	}
	ay = bD
J:
	if uint32(ay) < uint32(bG) {
		goto K
	}
	az = ay
L:
	Fn259(m, p+4, bF, c1, az, bE, bE)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if c2 != 1 {
		goto M
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn257(m, c3, c4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cM = m.G1
	cN = m.G1
	Fn217(m, cN+203691, 51, cM+515788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn194(m, 1, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cK = m.G1
	cL = m.G1
	Fn217(m, cL+203691, 51, cK+515788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
Q:
	if aq == -1 {
		v = ar
		I = l
		goto d
	}
	bn = ar
	bo = aq
	bp = l
	goto q
R:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	v = bk
	I = cJ
	goto d
S:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	switch cG + -43 {
	case 0, 4:
		goto T
	default:
		goto p
	}
y:
	if l3&1 == 0 {
		goto U
	}
	v = 1114112
	I = l3
	goto d
x:
	cc = m.G1
	Fn1272(m, b+16, cc+50220, l2, l3)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Z != -1 {
		N = Z
		goto i
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if cd&255 == 0 {
		goto S
	}
	N = Z
	goto i
U:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 28
	aO = b + 8
	j = b + 36
	x = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if x != 0 {
		goto V
	}
	aZ = x
	a0 = 0
W:
	*(*uint8)(unsafe.Add(a, uint32(aO)+1)) = uint8(aZ)
	cg = a0 & 1
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(cg)
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ch == 0 {
		goto X
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ck != -1 {
		goto r
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cl == 0 {
		goto r
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cm == 0 {
		goto P
	}
r:
	E = m.Env.Malloc(m, int32(8))
	a = m.M
	if E == 0 {
		goto O
	}
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ci)
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8
	cn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cn
	dE = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dF
	a2 = E
	l = a1
Y:
	k = b + 72
	y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if y != 0 {
		goto Z
	}
	bd = y
	be = 0
aa:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bd)
	cq = be & 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cq)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cr == 0 {
		goto ab
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l != ct {
		ap = a2
		goto s
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if cv != -1 {
		goto t
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cw == 0 {
		goto t
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cx == 0 {
		goto N
	}
t:
	G = b + 56
	H = 1
	cy = m.G0
	n = cy - 16
	m.G0 = n
	am = H + l
	if uint32(H) <= uint32(am) {
		goto ac
	}
	bf = 0
	Fn257(m, bf, bf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	aP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(x) < uint32(aa) {
		goto ad
	}
	D = aa
ae:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x - D
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + D
	if aa == 0 {
		goto af
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ac = aQ << 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if uint32((r+-65)&255) < 6 {
		goto ag
	}
	if uint32((r+-97)&255) < 6 {
		goto ah
	}
	aR = r + -48
	if uint32(aR&255) < 10 {
		ad = aR
		goto j
	}
	ae = r
	aU = ac
ai:
	aV = 255
	*(*int32)(unsafe.Add(a, uint32(aP))) = ae & aV
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aU&aV | ac&-256
	aX = ae
	aY = 0
aj:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aQ + 1
	aZ = aX
	a0 = aY
	goto W
ad:
	D = x
	goto ae
k:
	aX = af | ad<<4
	aY = 1
	goto aj
ak:
	aW = 1
	cf = m.G1
	Fn234(m, aW, aW, cf+494704)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	af = s + -87
	goto k
am:
	af = s + -55
	goto k
j:
	if D == 1 {
		goto ak
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if uint32((s+-65)&255) < 6 {
		goto am
	}
	if uint32((s+-97)&255) < 6 {
		goto al
	}
	aT = s + -48
	if uint32(aT&255) < 10 {
		af = aT
		goto k
	}
	ae = s
	aU = ac | 1
	goto ai
ag:
	ad = r + -55
	goto j
af:
	aS = 0
	ce = m.G1
	Fn234(m, aS, aS, ce+494688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ad = r + -87
	goto j
ab:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bm == -1 {
		goto Q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aq == 0 {
		goto an
	}
	m.Env.Free(m, ar)
	a = m.M
an:
	v = bm
	I = cF
	goto d
X:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bk != -1 {
		goto R
	}
	bl = 0
	bn = 1
	bo = bl
	bp = bl
	goto q
Z:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(y) < uint32(ag) {
		goto ao
	}
	F = ag
ap:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y - F
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + F
	if ag == 0 {
		goto aq
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ai = a4 << 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if uint32((t+-65)&255) < 6 {
		goto ar
	}
	if uint32((t+-97)&255) < 6 {
		goto as
	}
	a5 = t + -48
	if uint32(a5&255) < 10 {
		aj = a5
		goto l
	}
	ak = t
	a8 = ai
at:
	a9 = 255
	*(*int32)(unsafe.Add(a, uint32(a3))) = ak & a9
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a8&a9 | ai&-256
	bb = ak
	bc = 0
au:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a4 + 1
	bd = bb
	be = bc
	goto aa
ao:
	F = y
	goto ap
m:
	bb = al | aj<<4
	bc = 1
	goto au
av:
	ba = 1
	cp = m.G1
	Fn234(m, ba, ba, cp+494704)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	al = u + -87
	goto m
ax:
	al = u + -55
	goto m
l:
	if F == 1 {
		goto av
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	if uint32((u+-65)&255) < 6 {
		goto ax
	}
	if uint32((u+-97)&255) < 6 {
		goto aw
	}
	a7 = u + -48
	if uint32(a7&255) < 10 {
		al = a7
		goto m
	}
	ak = u
	a8 = ai | 1
	goto at
ar:
	aj = t + -55
	goto l
aq:
	a6 = 0
	co = m.G1
	Fn234(m, a6, a6, co+494688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	aj = t + -87
	goto l
s:
	*(*uint8)(unsafe.Add(a, uint32(ap+l))) = uint8(cs)
	bj = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	a2 = ap
	l = bj
	goto Y
ay:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ap = cE
	goto s
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(G)))
	cz = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bh = 8
	bi = bg << 1
	if uint32(am) < uint32(bi) {
		goto az
	}
	an = am
aA:
	if uint32(an) < uint32(bh) {
		goto aB
	}
	ao = an
aC:
	Fn259(m, n+4, bg, cz, ao, H, H)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cA != 1 {
		goto aD
	}
	cB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, cB, cC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	an = bi
	goto aA
aB:
	ao = bh
	goto aC
aD:
	cD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = ao
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = cD
	m.G0 = n + 16
	goto ay
T:
	cH = m.G1
	Fn1272(m, b+16, cH+50544, l2, l3)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = cI
	goto i
D:
	Fn194(m, 1, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c8
	dL = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dL
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = 15032385593
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ
	goto u
G:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	bz = m.G2
	b7 = 32
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(bz+32)<<(uint(b7)%64) | base.I64_extend_i32_u(b+56)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(bz+148)<<(uint(b7)%64) | base.I64_extend_i32_u(b+28)
	bA = m.G1
	cX = Fn306(m, b+36, bA+518148, bA+1529, b+72)
	a = m.M
	if cX == 0 {
		goto u
	}
	ax = m.G1
	cY = m.G0
	g = cY - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 461977
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ax + 495508
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 111
	bB = m.G2
	b8 = 32
	bC = 8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(bB+28)<<(uint(b8)%64) | base.I64_extend_i32_u(g+bC)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(bB+bC)<<(uint(b8)%64) | base.I64_extend_i32_u(g)
	cZ = m.G1
	Fn217(m, cZ+3518, g+16, ax+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	as = br
	goto F
H:
	K = b + 36
	bt = 21
	bu = 1
	cQ = m.G0
	o = cQ - 16
	m.G0 = o
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	cR = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bw = 8
	bx = bv << 1
	if uint32(bt) < uint32(bx) {
		goto aE
	}
	at = bt
aF:
	if uint32(at) < uint32(bw) {
		goto aG
	}
	au = at
aH:
	Fn259(m, o+4, bv, cR, au, bu, bu)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cS != 1 {
		goto aI
	}
	cT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, cT, cU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	by = *(*int32)(unsafe.Add(a, uint32(b)+44))
	av = cW + by
	aw = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(av))) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(av)+13)) = dI
	bJ = by + 21
	goto v
aE:
	at = bx
	goto aF
aG:
	au = bw
	goto aH
aI:
	cV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = au
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cV
	m.G0 = o + 16
	goto aJ
aK:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aA = c6 + bI
	aB = m.G1
	dJ = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(aA))) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = dK
	c7 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = c7
	bJ = bI + 20
	goto v
I:
	ay = bH
	goto J
K:
	az = bG
	goto L
M:
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = az
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = c5
	m.G0 = p + 16
	goto aK
g:
	aN = m.G1
	dB = m.G0
	i = dB - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(i))) = aN + 461977
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aN + 495508
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 111
	b5 = m.G2
	ca = 32
	b6 = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(b5+28)<<(uint(ca)%64) | base.I64_extend_i32_u(i+b6)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(b5+b6)<<(uint(ca)%64) | base.I64_extend_i32_u(i)
	dC = m.G1
	Fn217(m, dC+3518, i+16, aN+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	W = m.G2
	Y = 32
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(W+149)<<(uint(Y)%64) | base.I64_extend_i32_u(b+70)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(W+32)<<(uint(Y)%64) | base.I64_extend_i32_u(b+28)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(W+150)<<(uint(Y)%64) | base.I64_extend_i32_u(b+56)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(W+151)<<(uint(Y)%64) | base.I64_extend_i32_u(b+69)
	b4 = m.G1
	dA = Fn306(m, b+36, b4+518148, b4+69394, b+72)
	a = m.M
	if dA == 0 {
		goto h
	}
	goto g
aL:
	w = 65533
	goto b
z:
	Fn194(m, 1, 6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	dx = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(dx+32)<<32 | base.I64_extend_i32_u(b+56)
	b1 = m.G1
	dy = Fn306(m, b+36, b1+518148, b1+2873, b+72)
	a = m.M
	if dy == 0 {
		goto h
	}
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(aD)
	di = base.I32_wrap_i64(int64(uint64(X) >> 16))
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(di)
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(aD)
	z = b + 72
	e = b + 71
	h = 1
	bT = 0
	d = 0
aM:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	R = base.I32_extend8_s(Q)
	if R < 0 {
		goto aN
	}
	if ((b+74)&-4-e-d)&3 != 0 {
		goto aO
	}
	if uint32(bT) <= uint32(d) {
		A = d
		goto w
	}
	S = d
aP:
	bU = e + S
	dj = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	dk = *(*int32)(unsafe.Add(a, uint32(bU)))
	if (dj|dk)&-2139062144 != 0 {
		A = S
		goto w
	}
	aG = S + 8
	if uint32(aG) < uint32(bT) {
		S = aG
		goto aP
	}
	A = aG
w:
	if uint32(h) <= uint32(A) {
		B = A
		goto e
	}
	U = A
aQ:
	dr = int32(*(*int8)(unsafe.Add(a, uint32(e+U))))
	if dr < 0 {
		B = U
		goto e
	}
	bY = U + 1
	if h != bY {
		U = bY
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
aS:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ds != 0 {
		goto aL
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dt != 0 {
		goto aT
	}
	w = 65533
	goto b
C:
	P = b + 36
	bL = 15
	bM = 1
	db = m.G0
	q = db - 16
	m.G0 = q
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	dc = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bO = 8
	bP = bN << 1
	if uint32(bL) < uint32(bP) {
		goto aU
	}
	aE = bL
aV:
	if uint32(aE) < uint32(bO) {
		goto aW
	}
	aF = aE
aX:
	Fn259(m, q+4, bN, dc, aF, bM, bM)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dd != 1 {
		goto aY
	}
	de = *(*int32)(unsafe.Add(a, uint32(q)+8))
	df = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, de, df)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bR = dh + bQ
	bS = m.G1
	dN = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(bR))) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(bR)+7)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bQ + 15
	goto h
aU:
	aE = bP
	goto aV
aW:
	aF = bO
	goto aX
aY:
	dg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = aF
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = dg
	m.G0 = q + 16
	goto aZ
e:
	if uint32(B) < uint32(h) {
		d = B
		goto aM
	}
	goto aR
aO:
	B = d + 1
	goto e
aN:
	f = 1103806595072
	dl = m.G1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl+76402+Q))))
	switch dm + -2 {
	case 0:
		goto a0
	case 1:
		goto a1
	case 2:
		goto a2
	default:
		c = f
	}
a:
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = c | base.I64_extend_i32_u(d)
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	goto aS
n:
	B = aL + 1
	goto e
f:
	aK = d + 2
	if uint32(h) <= uint32(aK) {
		c = 0
		goto a
	}
	dq = int32(*(*int8)(unsafe.Add(a, uint32(e+aK))))
	if dq <= -65 {
		aL = aK
		goto n
	}
	c = 2203318222848
	goto a
a3:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(e+bW))))
	switch Q + -240 {
	case 0:
		goto a4
	default:
	case 4:
		goto a5
	}
	if 2 < uint32((R+15)&255) {
		c = f
		goto a
	}
	if aI < -64 {
		goto o
	}
	c = f
	goto a
a6:
	T = int32(*(*int8)(unsafe.Add(a, uint32(e+bV))))
	switch Q + -224 {
	case 0:
		goto a7
	default:
	case 13:
		goto a8
	}
	if uint32((R+31)&255) < 12 {
		goto a9
	}
	if R&-2 != -18 {
		c = f
		goto a
	}
	if T < -64 {
		goto f
	}
	c = f
	goto a
ba:
	dn = int32(*(*int8)(unsafe.Add(a, uint32(e+aH))))
	if -65 < dn {
		c = f
		goto a
	}
	aL = aH
	goto n
a2:
	bW = d + 1
	if uint32(bW) < uint32(h) {
		goto a3
	}
	c = 0
	goto a
a1:
	bV = d + 1
	if uint32(bV) < uint32(h) {
		goto a6
	}
	c = 0
	goto a
a0:
	aH = d + 1
	if uint32(aH) < uint32(h) {
		goto ba
	}
	c = 0
	goto a
a8:
	if -97 < T {
		c = f
		goto a
	}
	goto f
a7:
	if T&-32 == -96 {
		goto f
	}
	c = f
	goto a
a9:
	if T < -64 {
		goto f
	}
	c = f
	goto a
o:
	bX = d + 2
	if uint32(bX) < uint32(h) {
		goto bb
	}
	c = 0
	goto a
a5:
	if -113 < aI {
		c = f
		goto a
	}
	goto o
a4:
	if uint32((aI+112)&255) < 48 {
		goto o
	}
	c = f
	goto a
bb:
	do = int32(*(*int8)(unsafe.Add(a, uint32(e+bX))))
	if !(do <= -65) {
		c = 2203318222848
		goto a
	}
	aJ = d + 3
	if uint32(h) <= uint32(aJ) {
		c = 0
		goto a
	}
	dp = int32(*(*int8)(unsafe.Add(a, uint32(e+aJ))))
	if dp < -64 {
		aL = aJ
		goto n
	}
	c = 3302829850624
	goto a
aT:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	C = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	if !(C <= -1) {
		w = C & 255
		goto b
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	bZ = du & 63
	aM = C & 31
	if !(4294967263 < uint32(C)) {
		w = aM<<6 | bZ
		goto b
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	b0 = bZ<<6 | dv&63
	if !(4294967280 <= uint32(C)) {
		w = b0 | aM<<12
		goto b
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	w = b0<<6 | dw&63 | aM<<18&1835008
	goto b
}
func Fn1649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, b, k, ad, ae, af, r, ag, ah, g, ai, s, t, h, u, v int32
	var aj, l, ak, d, c, al, am, an, w, ao, ap, aq, ar, x, y, n int32
	var as, at, au, z, av, aw, ax, ay, A, B, az, aA, C, o, D, p int32
	var E, F, q, i, aB, aC, aD, G, H, aE, aF, I, J, K, aG, aH int32
	var L, N, aI, aJ, O, P, aK, aL, aM, aN, aO, aP, aQ, Q, aR, aS int32
	var aT, aU, f, e, aV, R, aW, aX, S, T, aY, aZ, U, V, W, j int32
	var a0, a1, X, Y, a2, a3, Z, aa, ab int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs int64
	ac = m.G0
	b = ac - 288
	m.G0 = b
	k = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = a4
	ad = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b + 287
	if ad != 2 {
		goto o
	}
	r = k + 509424
p:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1114(m, b+56, ag, r)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ah != 1 {
		goto q
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 288
	return
o:
	ae = m.G1
	af = Fn272(m, ae+509420, b+272)
	a = m.M
	r = af
	goto p
q:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	Fn1428(m, b+8, b+52, l2, l3)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ai != 1 {
		goto r
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
r:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto h
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	Fn1730(m, b+112, l1)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aj != 1 {
		goto s
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ab + -1
	if ab != 1 {
		goto a
	}
	Fn1374(m, b+4)
	a = m.M
	goto a
s:
	l = m.G1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+120))
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bh = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bh
	al = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 287
	if al != 2 {
		goto t
	}
	w = l + 509456
u:
	if l2 != 0 {
		goto v
	}
	ao = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+153)) = uint8(ao)
w:
	y = 0
x:
	n = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bi
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 287
	if as != 2 {
		goto y
	}
	z = n + 509440
z:
	if l2 != 0 {
		goto A
	}
	av = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+193)) = uint8(av)
B:
	B = 0
C:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[10])))
	if aA <= 0 {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
E:
	if l2 == 0 {
		goto F
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D < 1073741824 {
		F = D
		q = o
		goto i
	}
	i = o
j:
	Fn1051(m, b+232, b+112|4)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aB != 1 {
		goto G
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[10])))
	if 0 < aD {
		goto H
	}
	Fn224(m, i)
	a = m.M
k:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[10])))
	if 0 < aF {
		goto l
	}
	Fn224(m, c)
	a = m.M
c:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K + -1
	if K != 1 {
		goto I
	}
	Fn1374(m, b+272)
	a = m.M
I:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[10])))
	if 0 < aH {
		goto J
	}
	Fn224(m, c)
	a = m.M
d:
	if d == 0 {
		goto a
	}
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[10])))
	if aJ <= 0 {
		U = d
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
t:
	am = m.G1
	an = Fn272(m, am+509452, b+56)
	a = m.M
	w = an
	goto u
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bp = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[10])))
	if 0 < a1 {
		goto K
	}
	Fn224(m, c)
	a = m.M
e:
	if d == 0 {
		goto b
	}
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[10])))
	if 0 < a3 {
		goto L
	}
	Fn224(m, d)
	a = m.M
	goto b
v:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn973(m, b+152, ap, aq)
	a = m.M
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if ar != 0 {
		j = b + 160
		goto n
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if x != 2 {
		y = x
		goto x
	}
	goto w
y:
	at = m.G1
	au = Fn272(m, at+509436, b+56)
	a = m.M
	z = au
	goto z
A:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn973(m, b+192, aw, ax)
	a = m.M
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if ay != 0 {
		j = b + 200
		goto n
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+193)))
	if A != 2 {
		B = A
		goto C
	}
	goto B
M:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
m:
	Fn224(m, U)
	a = m.M
	goto a
f:
	e = m.Env.Malloc(m, int32(112))
	a = m.M
	if e == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 33
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	bo = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bo
	aV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aV
	*(*uint8)(unsafe.Add(a, uint32(e)+42)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(e)+41)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[10])))
	if R < aX {
		goto O
	}
	Fn224(m, c)
	a = m.M
g:
	if f == 0 {
		goto a
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[10])))
	if 0 < aZ {
		goto N
	}
	U = f
	goto m
P:
	aT = m.G1
	aU = m.G1
	Fn217(m, aU+206209, 145, aT+494528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aR = m.G1
	aS = m.G1
	Fn217(m, aS+206209, 145, aR+516628)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
	i = q
	goto j
F:
	p = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		i = p
		goto j
	}
	F = E
	q = p
	goto i
G:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bn = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	aL = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(aL+33)<<32 | base.I64_extend_i32_u(b+56)
	aM = m.G1
	Fn214(m, b+100, aM+30414, b+8)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aN == 0 {
		goto Q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.Env.Free(m, aO)
	a = m.M
Q:
	if d != 0 {
		goto R
	}
	f = 0
	goto f
l:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
H:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto l
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto k
J:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
R:
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[10])))
	if aQ <= 0 {
		goto P
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		f = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
	f = d
	goto f
O:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto g
K:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
L:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
}
func Fn1656(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, q, ae, af, ag, B, ah, f, C, D, r, ai, h, aj, ak int32
	var al, am, an, i, E, ao, F, c, ap, j, aq, ar, G, as, H, I int32
	var s, J, K, k, at, au, av, aw, ax, l, L, ay, N, d, az, t int32
	var O, P, Q, n, u, aA, aB, aC, R, S, aD, v, aE, aF, aG, o int32
	var aH, aI, T, aJ, g, w, aK, aL, aM, U, V, aN, x, aO, aP, aQ int32
	var p, aR, y, aS, aT, aU, aV, W, aW, aX, aY, aZ, z, a0, a1, a2 int32
	var a3, a4, X, a5, a6, a7, a8, a9, ba, e, Y int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, bv, bw, bx, Z, by, bz, bA, bB, bC, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var A, aa, ab, ac int64
	ad = m.G0
	b = ad - 400
	m.G0 = b
	q = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bb
	ae = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 399
	if ae != 2 {
		goto i
	}
	B = q + 505868
j:
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	D = m.Env.PyDict_GetItemRef(m, f, ah, b+8)
	a = m.M
	if D < C {
		goto k
	}
	if D != 0 {
		goto l
	}
	r = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bc
	ai = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 399
	if ai != 2 {
		goto m
	}
	G = r + 505884
n:
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	I = m.Env.PyDict_GetItemRef(m, f, as, b+8)
	a = m.M
	if I < H {
		goto o
	}
	if I == 0 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	if K == 0 {
		Q = s
		goto c
	}
b:
	w = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bF
	aK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 399
	if aK != 2 {
		goto q
	}
	U = w + 502540
r:
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	Fn973(m, b+8, f, V)
	a = m.M
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aN != 1 {
		goto s
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bJ
t:
	A = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	aa = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+242)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+250)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+258)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+266)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 400
	return
i:
	af = m.G1
	ag = Fn272(m, af+505864, b+8)
	a = m.M
	B = ag
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bB = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	goto a
e:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	by = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+242)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+250)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+258)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+266)) = Z
	g = b + 242
	goto d
u:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 43
	if o&255 == 2 {
		goto v
	}
	T = o
w:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(T)
	aJ = Fn1054(m, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aJ
	goto a
x:
	Fn193(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	u = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = bt
	aA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = b + 399
	if aA != 2 {
		goto z
	}
	R = u + 502540
A:
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	Fn973(m, b+352, f, S)
	a = m.M
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+352)))
	if aD != 1 {
		goto B
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bx
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n = b + 200
	bp = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	goto a
C:
	Fn189(m, b+200)
	a = m.M
	goto f
c:
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto b
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = P
	if P != 0 {
		goto b
	}
	Q = t
	goto c
m:
	aq = m.G1
	ar = Fn272(m, aq+505880, b+8)
	a = m.M
	G = ar
	goto n
k:
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto D
	}
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[0])))
	if al == 2 {
		goto E
	}
	Fn187(m, b+399)
	a = m.M
E:
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[1])))
	if ak == an {
		goto y
	}
	i = b + 160
	E = 0
	ao = m.G0
	F = 48
	c = ao - F
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(E)
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ap)
	Fn3039(m, c+36, c+47)
	a = m.M
	bd = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = bg
	m.G0 = c + F
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	j = b + 160
	bh = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	goto a
D:
	Fn189(m, b+160)
	a = m.M
	goto F
o:
	k = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if k == 0 {
		goto C
	}
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	av = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[0])))
	if av == 2 {
		goto G
	}
	Fn187(m, b+399)
	a = m.M
G:
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[1])))
	if au == ax {
		goto x
	}
	l = b + 200
	L = 0
	ay = m.G0
	N = 48
	d = ay - N
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(L)
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(az)
	Fn3039(m, d+36, d+47)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = bo
	m.G0 = d + N
	goto f
z:
	aB = m.G1
	aC = Fn272(m, aB+502536, b+352)
	a = m.M
	R = aC
	goto A
B:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+353)))
	if l2 == 0 {
		o = v
		goto g
	}
	if v&255 != 2 {
		o = v
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn973(m, b+312, aE, S)
	a = m.M
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	if aF != 0 {
		goto e
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+313)))
	o = aG
g:
	Fn1739(m, b+112, l2)
	a = m.M
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if aH != 1 {
		goto u
	}
	g = b + 120
	goto d
v:
	T = 0
	goto w
q:
	aL = m.G1
	aM = Fn272(m, aL+502536, b+8)
	a = m.M
	U = aM
	goto r
s:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if l2 == 0 {
		p = x
		goto h
	}
	if x&255 != 2 {
		p = x
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn973(m, b+352, aO, V)
	a = m.M
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+352)))
	if aP != 0 {
		goto t
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+353)))
	p = aQ
h:
	Fn1739(m, b+312, l2)
	a = m.M
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	if aR == 1 {
		bK = *(*int64)(unsafe.Add(a, uint32(b)+344))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bK
		bL = *(*int64)(unsafe.Add(a, uint32(b)+336))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bL
		bM = *(*int64)(unsafe.Add(a, uint32(b)+328))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bM
		bN = *(*int64)(unsafe.Add(a, uint32(b)+320))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	y = m.G1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+313)))
	bO = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = bO
	aT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = b + 399
	if aT != 2 {
		goto H
	}
	W = y + 501644
I:
	aW = *(*int32)(unsafe.Add(a, uint32(W)))
	Fn1125(m, b+8, f, aW)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aX != 1 {
		goto J
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bR
	aY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
H:
	aU = m.G1
	aV = Fn272(m, aU+501640, b+352)
	a = m.M
	W = aV
	goto I
J:
	z = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = bS
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = b + 399
	if a2 != 2 {
		goto K
	}
	X = z + 501660
L:
	a5 = *(*int32)(unsafe.Add(a, uint32(X)))
	Fn1125(m, b+8, f, a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a6 != 1 {
		goto M
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bV
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
K:
	a3 = m.G1
	a4 = Fn272(m, a3+501656, b+352)
	a = m.M
	X = a4
	goto L
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = m.Env.Malloc(m, int32(112))
	a = m.M
	if e == 0 {
		goto N
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+29)) = uint8(aS)
	if p&255 == 2 {
		goto O
	}
	Y = p
P:
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 44
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
N:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Y = 0
	goto P
}
func Fn1712(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, aP, b, aQ, S, aR, aS, p, aT, aU, aV, aW, aX, q, T, aY int32
	var U, c, aZ, r, g, a0, a1, a2, F, a3, a4, a5, a6, a7, V, G int32
	var W, X, s, Y, a8, Z, t, a9, ba, bb, bc, bd, u, aa, be, ab int32
	var d, bf, H, bg, h, ac, ad, bh, v, bi, l, I, ae, bj, n, bk int32
	var bl, af, ag, i, w, ah, ai, x, j, y, bm, bn, bo, bp, bq, z int32
	var aj, br, ak, e, bs, A, B, al, o, J, am, an, ao, ap, aq, f int32
	var bt, bu, bv, ar, bw, bx, as, at, au, av, K, L, aw, by, C, bz int32
	var ax, ay, az, aA, bA, D, bB, k, N, aB, bC, aC, O, aD, bD, bE int32
	var bF, bG, bH, P, aE, aF, aG, aH, E, aI, aJ, Q, bI, aK, aL, aM int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var aN, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, aO, cb, cc int64
	var cd, ce int64
	R = 0
	aP = m.G0
	b = aP - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
	S = m.Env.PyDict_GetItemRef(m, l1, aQ, b+144)
	a = m.M
	if S < R {
		goto n
	}
	if S != 0 {
		goto o
	}
	aR = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_extend_i32_u(aR+124)<<32 | base.I64_extend_i32_u(b+12)
	aS = m.G1
	Fn1057(m, l0+8, aS+3861, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 272
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
c:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	aK = 1
	goto g
d:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bI == 0 {
		goto c
	}
	m.Env.Free(m, Q)
	a = m.M
	goto c
p:
	E = m.Env.Malloc(m, int32(8))
	a = m.M
	if E == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 28
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(E))) = aI + 203425
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aI + 493664
	goto c
r:
	Fn193(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+87)))
	if a1&16 != 0 {
		goto p
	}
	a2 = m.Env.PySequence_Check(m, g)
	a = m.M
	if a2 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 15
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F + 202508
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = F + 202523
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 271
	if a3 != 2 {
		goto t
	}
	a4 = m.G1
	V = a4 + 604912
u:
	G = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
v:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = X + 1
w:
	s = m.Env.Malloc(m, int32(8))
	a = m.M
	if s == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(Y)
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a8 + 526564
	goto c
n:
	p = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if p == 0 {
		goto y
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[0])))
	if aV == 2 {
		goto z
	}
	Fn187(m, b+271)
	a = m.M
z:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[1])))
	if aU == aX {
		goto r
	}
	q = b + 24
	T = 0
	aY = m.G0
	U = 48
	c = aY - U
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(T)
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aZ)
	Fn3039(m, c+36, c+47)
	a = m.M
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = bM
	m.G0 = c + U
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	r = b + 24
	bN = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	goto b
y:
	Fn189(m, b+24)
	a = m.M
	goto A
B:
	Fn193(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if 1073741823 < uint32(i) {
		goto h
	}
	w = i << 2
	if 2147483645 <= uint32(w) {
		goto h
	}
	if w != 0 {
		goto C
	}
	ai = 0
	x = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	j = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if j != 0 {
		goto E
	}
	y = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if y == 0 {
		goto F
	}
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[0])))
	if bo == 2 {
		goto G
	}
	Fn187(m, b+271)
	a = m.M
G:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[1])))
	if bn == bq {
		goto H
	}
	z = b + 232
	aj = 0
	br = m.G0
	ak = 48
	e = br - ak
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aj)
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bs)
	Fn3039(m, e+36, e+47)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = b2
	m.G0 = e + ak
I:
	A = b + 232
	b3 = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b6
	Q = x
	goto d
i:
	v = 0
	bi = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bi == v {
		i = v
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+216))
	I = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if I == 0 {
		goto J
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if ae == 0 {
		goto K
	}
	m.T0[ae].(func(*base.Module, int32))(m, I)
	a = m.M
K:
	bj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bj == 0 {
		i = v
		goto a
	}
	m.Env.Free(m, I)
	a = m.M
	i = v
	goto a
L:
	Fn189(m, b+192)
	a = m.M
	goto i
M:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bY
	H = m.G1
	bg = m.G0
	h = bg - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 475994
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H + 492800
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 96
	ac = m.G2
	aN = 32
	ad = 8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(ac+28)<<(uint(aN)%64) | base.I64_extend_i32_u(h+ad)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(ac+ad)<<(uint(aN)%64) | base.I64_extend_i32_u(h)
	bh = m.G1
	Fn217(m, bh+3518, h+16, H+523860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Z = m.Env.PyObject_Size(m, g)
	a = m.M
	if -1 < Z {
		i = Z
		goto a
	}
	t = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if t == 0 {
		goto L
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[0])))
	if bb == 2 {
		goto N
	}
	Fn187(m, b+271)
	a = m.M
N:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[1])))
	if ba == bd {
		goto B
	}
	u = b + 192
	aa = 0
	be = m.G0
	ab = 48
	d = be - ab
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aa)
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bf)
	Fn3039(m, d+36, d+47)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = bU
	m.G0 = d + ab
	goto i
t:
	a5 = m.G1
	Fn449(m, b+144, a5+604908, b+96)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a6 != 0 {
		goto M
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	V = a7
	goto u
J:
	n = 0
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[10])))
	if !(n < bl) {
		Fn224(m, l)
		a = m.M
		i = n
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		i = n
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		i = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = n
	goto a
h:
	aH = m.G1
	Fn217(m, aH+202154, 35, aH+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn194(m, 4, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ah = m.Env.Malloc(m, w)
	a = m.M
	if ah == 0 {
		goto O
	}
	ai = i
	x = ah
	goto D
H:
	Fn193(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	B = b + 64
	al = 0
	o = al
	J = al
	am = x
P:
	Fn297(m, b+56, j)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an == 2 {
		goto Q
	}
	if an&1 == 0 {
		goto R
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ca
e:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		Q = K
		goto d
	}
	L = K
	aw = o
S:
	by = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(L)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[10])))
	if 0 < bz {
		goto T
	}
	Fn224(m, C)
	a = m.M
f:
	az = aw + -1
	if az != 0 {
		L = L + 4
		aw = az
		goto S
	}
	Q = K
	goto d
F:
	Fn189(m, b+232)
	a = m.M
	goto I
U:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aA + 1
V:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o != bA {
		P = am
		goto k
	}
	D = b + 96
	bB = m.G0
	k = bB - 16
	m.G0 = k
	N = 4
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	bC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aC = aB << 1
	if uint32(N) < uint32(aC) {
		goto W
	}
	O = N
X:
	aD = 4
	Fn259(m, k+N, aB, bC, O, aD, aD)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bD != 1 {
		goto Y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, bE, bF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+87)))
	if bu&16 != 0 {
		goto U
	}
	bv = m.G6
	ar = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ar {
		goto Z
	}
	bw = m.G6
	*(*int32)(unsafe.Add(a, uint32(bw))) = ar + 1
Z:
	bx = m.G6
	Fn274(m, b+152, f, bx)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto e
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aq
	aO = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aO
	aK = 0
	goto g
T:
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(P+J))) = f
	aE = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	o = aE
	J = J + 4
	am = P
	goto P
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = bH
	goto k
W:
	O = aC
	goto X
Y:
	bG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = O
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bG
	m.G0 = k + 16
	goto aa
q:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bN, b, ay, az, aA, bO, bP, j, e, aB, Z, z, aa, q, h, ab int32
	var ac, A, B, r, aC, aD, aE, ad, C, O, ae, bQ, aF, aG, aH, af int32
	var aI, o, D, aJ, bR, ag, aK, P, bS, aL, aM, aN, s, t, E, k int32
	var ah, bT, ai, Q, bU, aO, aP, aj, aQ, aR, bV, aS, aT, aU, aV, R int32
	var S, aW, ak, aX, aY, aZ, a0, a1, u, F, G, v, p, w, a2, c int32
	var T, bW, al, H, am, bX, a3, a4, a5, an, a6, a7, a8, bY, bZ, b0 int32
	var b1, b2, b3, b4, I, U, V, a9, b5, b6, ba, b7, bb, bc, d, l int32
	var ao, b8, b9, ap, ca, cb, cc, cd, ce, aq, i, n, cf, bd, ar, cg int32
	var be, bf, bg, bh, bi, bj, bk, bl, ch, ci, as, bm, at, f, cj, ck int32
	var bn, au, bo, J, W, x, X, bp, bq, K, br, bs, av, Y, bt, bu int32
	var bv, bw, bx, cl, cm, y int32
	var L, aw, ax, by, bz, bA, bB, bC, g, bD, bE, bF, bG, cn, bH, bI float64
	var co, N float64
	var bJ, bK, bL, bM int64
	_ = cg
	bN = m.G0
	b = bN - 32
	m.G0 = b
	if l2 == 0 {
		goto k
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch ay + -43 {
	case 0:
		goto w
	default:
	case 2:
		az = 0
		goto l
	}
	j = l1
	e = l2
	aB = 1
	Z = ay
x:
	if Z&255 != 80 {
		goto y
	}
	z = e + -1
	if z == 0 {
		goto m
	}
	aa = j + 1
	q = 0
	h = q
	ab = q
	ac = q
	A = q
	B = q
	r = q
	L = float64(0)
z:
	aC = aa + h
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if aD != 84 {
		goto A
	}
	aE = 1
	if ab&aE == 0 {
		u = h
		F = aE
		G = ac
		v = A
		p = B
		w = r
		N = L
		goto c
	}
	c = 29
a:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c)
	y = 2
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(y)
	m.G0 = b + 32
	return
B:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	j = l1 + 1
	e = aA
	aB = az
	Z = bP
	goto x
k:
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bO)
	y = 2
	goto d
l:
	aA = l2 + -1
	if aA != 0 {
		goto B
	}
	goto k
w:
	az = 1
	goto l
g:
	if 1000000 <= uint32(x) {
		goto C
	}
	K = J
	br = x
D:
	bs = X<<8 | W&255
	if uint32(K) <= 86399 {
		bt = bs
		bu = K
		bv = W
		bw = X
		goto E
	}
	av = base.I32_div_u_s(K, int32(86400))
	Y = av + bs
	if uint32(Y) < uint32(av) {
		goto n
	}
	bt = Y
	bu = K - av*86400
	bv = Y
	bw = int32(uint32(Y) >> 8)
E:
	if uint32(bt) <= 999999999 {
		goto F
	}
	bx = 36
G:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bx)
	y = 2
	goto d
y:
	T = 0
H:
	if e == T {
		goto I
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(j+T))))
	if bW&223 != 68 {
		T = T + 1
		goto H
	}
J:
	al = (Z + -48) & 255
	if uint32(al) <= 9 {
		goto K
	}
	f = 28
b:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	y = 2
	goto d
m:
	c = 0
	goto a
L:
	if u == 0 {
		goto m
	}
	J = v
	W = p
	x = w
	X = int32(uint32(p) >> 8)
	goto g
c:
	a2 = u + 1
	if uint32(a2) < uint32(z) {
		h = a2
		ab = F
		ac = G
		A = v
		B = p
		r = w
		L = N
		goto z
	}
	goto L
A:
	ad = (aD + -48) & 255
	if !(uint32(ad) <= 9) {
		c = 28
		goto a
	}
	C = z - h
	if uint32(C) < 2 {
		o = 1
		D = ad
		goto o
	}
	O = 2
	ae = ad
M:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(j+h+O))))
	aF = (bQ + -48) & 255
	if 9 < uint32(aF) {
		goto N
	}
	aG = 34
	bJ = base.I64_extend_i32_u(ae) * 10
	if base.I32_wrap_i64(int64(uint64(bJ)>>32)) != 0 {
		c = aG
		goto a
	}
	aH = base.I32_wrap_i64(bJ)
	af = aH + aF
	if uint32(af) < uint32(aH) {
		c = aG
		goto a
	}
	aI = O + 1
	if e-h != aI {
		O = aI
		ae = af
		goto M
	}
	s = 0
	t = af
	E = C
	g = L
f:
	if ac&1 == 0 {
		goto O
	}
	c = 30
	goto a
o:
	aJ = 0
	if uint32(o) < uint32(C) {
		goto P
	}
	s = aJ
	t = D
	E = o
	g = L
	goto f
N:
	o = O + -1
	D = ae
	goto o
P:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aC+o))))
	if bR&253 != 44 {
		s = aJ
		t = D
		E = o
		g = L
		goto f
	}
	ag = 1
	aK = o + ag
	if !(uint32(aK) < uint32(C)) {
		s = ag
		t = D
		E = aK
		g = float64(0)
		goto f
	}
	P = o + 2
	aw = float64(0)
	ax = float64(1)
Q:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(j+h+P))))
	aL = (bS + -48) & 255
	if uint32(aL) < 10 {
		goto R
	}
	aN = P + -1
	bB = aw
	bC = ax
S:
	s = ag
	t = D
	E = aN
	g = base.F64_div(bB, bC)
	goto f
T:
	aN = C
	bB = bz
	bC = bA
	goto S
R:
	by = float64(10)
	bz = base.F64_add(base.F64_mul(aw, by), base.F64_convert_i32_u(aL))
	bA = base.F64_mul(ax, by)
	aM = P + 1
	if e-h != aM {
		P = aM
		aw = bz
		ax = bA
		goto Q
	}
	goto T
O:
	k = E + h
	if ab&1 != 0 {
		goto U
	}
	ah = 32
	if uint32(z) <= uint32(k) {
		c = ah
		goto a
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aa+k))))
	ai = (bT + -68) & 255
	if 21 < uint32(ai) {
		c = ah
		goto a
	}
	if int32(base.Ui32(int32(2621953))>>(uint(ai)%32))&1 == 0 {
		c = ah
		goto a
	}
	Q = 34
	bU = m.G1
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(bU+490272+ai<<1))))
	bK = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(aO)
	if base.I32_wrap_i64(int64(uint64(bK)>>32)) != 0 {
		c = Q
		goto a
	}
	aP = base.I32_wrap_i64(bK)
	aj = aP + B
	if uint32(aj) < uint32(aP) {
		c = Q
		goto a
	}
	aQ = 0
	if s != 0 {
		goto V
	}
	u = k
	F = aQ
	G = 0
	v = A
	p = aj
	w = r
	N = g
	goto c
h:
	S = 34
	bL = base.I64_extend_i32_u(R) * base.I64_extend_i32_u(t)
	if base.I32_wrap_i64(int64(uint64(bL)>>32)) != 0 {
		c = S
		goto a
	}
	aW = base.I32_wrap_i64(bL)
	ak = aW + A
	if uint32(ak) < uint32(aW) {
		c = S
		goto a
	}
	if s != 0 {
		goto W
	}
	u = k
	F = 1
	G = 0
	v = ak
	p = B
	w = r
	N = g
	goto c
X:
	R = 1
	goto h
Y:
	R = 60
	goto h
V:
	bD = base.F64_mul(g, base.F64_convert_i32_u(aO))
	bE = base.F64_trunc(bD)
	aS = base.I32_trunc_sat_f64_u(bE)
	aT = aS + aj
	if uint32(aT) < uint32(aS) {
		c = Q
		goto a
	}
	bF = base.F64_mul(base.F64_sub(bD, bE), float64(86400))
	bG = base.F64_trunc(bF)
	aU = base.I32_trunc_sat_f64_u(bG)
	aV = aU + A
	if uint32(aV) < uint32(aU) {
		c = Q
		goto a
	}
	cn = m.Env.Round(m, base.F64_mul(base.F64_sub(bF, bG), float64(1e+06)))
	a = m.M
	u = k
	F = aQ
	G = 1
	v = aV
	p = aT
	w = base.I32_trunc_sat_f64_u(cn) + r
	N = g
	goto c
U:
	aR = 31
	if uint32(z) <= uint32(k) {
		c = aR
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aa+k))))
	switch bV + -72 {
	case 0:
		R = 3600
		goto h
	default:
		c = aR
		goto a
	case 5:
		goto Y
	case 11:
		goto X
	}
W:
	bH = base.F64_mul(g, base.F64_convert_i32_u(R))
	bI = base.F64_trunc(bH)
	aX = base.I32_trunc_sat_f64_u(bI)
	aY = aX + ak
	if uint32(aY) < uint32(aX) {
		c = S
		goto a
	}
	co = m.Env.Round(m, base.F64_mul(base.F64_sub(bH, bI), float64(1e+06)))
	a = m.M
	aZ = base.I32_trunc_sat_f64_u(co)
	a0 = aZ + r
	if uint32(a0) < uint32(aZ) {
		c = S
		goto a
	}
	a1 = 1
	u = k
	F = a1
	G = a1
	v = aY
	p = B
	w = a0
	N = g
	goto c
p:
	J = bn
	W = au
	x = bo
	X = int32(uint32(au) >> 8)
	goto g
Z:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bn = ck
	au = at
	bo = cj
	goto p
i:
	V = j + I
	a9 = e - I
	if uint32(a9) <= 1 {
		goto j
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if b5 != 32 {
		goto j
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if b6|32 != 100 {
		goto j
	}
	bb = -2
	bc = 2
aa:
	d = V + bc
	l = a9 + bb
	if 2 < uint32(l) {
		goto ab
	}
	switch l {
	case 0:
		as = l
		goto q
	default:
	case 2:
		goto ac
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aq = ce
r:
	if (aq|32)&255 != 97 {
		i = d
		n = l
		goto e
	}
	f = 33
	goto b
ad:
	Fn1775(m, b+16, j, e, l3)
	a = m.M
	a7 = 2
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if bY != a7 {
		goto ae
	}
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a8)
	y = a7
	goto d
I:
	if 5 <= uint32(e) {
		goto ad
	}
	goto J
K:
	if e == 1 {
		I = 1
		U = al
		goto i
	}
	H = 1
	am = al
af:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(j+H))))
	a3 = (bX + -48) & 255
	if 9 < uint32(a3) {
		goto ag
	}
	a4 = 34
	bM = base.I64_extend_i32_u(am) * 10
	if base.I32_wrap_i64(int64(uint64(bM)>>32)) != 0 {
		f = a4
		goto b
	}
	a5 = base.I32_wrap_i64(bM)
	an = a5 + a3
	if uint32(an) < uint32(a5) {
		f = a4
		goto b
	}
	a6 = H + 1
	if e != a6 {
		H = a6
		am = an
		goto af
	}
	I = e
	U = an
	goto i
ag:
	if uint32(H) <= uint32(e) {
		I = H
		U = am
		goto i
	}
	f = 33
	goto b
ae:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+29)))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bZ)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(b0)
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+17)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = b4
	W = a8
	x = b3
	X = b1 | b2<<16
	goto g
j:
	ba = 33
	if e == I {
		f = ba
		goto b
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if b7|32 != 100 {
		f = ba
		goto b
	}
	bb = -1
	bc = 1
	goto aa
ah:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bm != 0 {
		goto ai
	}
	at = U
aj:
	if bm == 0 {
		goto Z
	}
	f = at
	goto b
q:
	bn = as
	au = U
	bo = as
	goto p
e:
	if 1 < uint32(n) {
		goto ak
	}
	if n == 0 {
		goto s
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bg = cf
al:
	switch bg&255 + -32 {
	case 0, 12:
		bh = 1
		bi = -1
		goto t
	default:
		bk = i
		bl = n
	}
am:
	Fn1775(m, b+16, bk, bl, l3)
	a = m.M
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if ch != 2 {
		goto ah
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	f = ci
	goto b
u:
	i = d + 2
	n = l + -2
	goto e
an:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cd == 89 {
		goto u
	}
	f = 33
	goto b
ao:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cb == 89 {
		goto ap
	}
	f = 33
	goto b
v:
	i = d + 2
	n = l + -2
	goto e
ac:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ap == 65 {
		goto an
	}
	if ap != 97 {
		aq = ap
		goto r
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ca == 121 {
		goto v
	}
	f = 33
	goto b
ab:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ao == 65 {
		goto ao
	}
	if ao != 97 {
		aq = ao
		goto r
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if b8 != 121 {
		f = 33
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if b9 != 115 {
		goto v
	}
	i = d + 3
	n = l + -3
	goto e
ap:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if cc != 83 {
		goto u
	}
	i = d + 3
	n = l + -3
	goto e
s:
	as = 0
	goto q
t:
	bj = n + bi
	if bj == 0 {
		goto s
	}
	bk = i + bh
	bl = bj
	goto am
ak:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bd != 44 {
		bg = bd
		goto al
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	cg = base.B2i32(ar == 32)
	if ar == 32 {
		goto aq
	}
	be = -1
ar:
	if ar == 32 {
		goto as
	}
	bf = 1
at:
	bh = bf
	bi = be
	goto t
aq:
	be = -2
	goto ar
as:
	bf = 2
	goto at
ai:
	at = 35
	goto aj
F:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(cl)
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(cm)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(l0))) = bw<<8 | bv&255
	y = aB
	goto d
n:
	bx = 34
	goto G
C:
	bp = base.I32_div_u_s(x, int32(1000000))
	bq = J + bp
	if uint32(bq) < uint32(J) {
		goto n
	}
	K = bq
	br = x - bp*1000000
	goto D
}
func Fn1842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var du, b, bd, bs, d, R, cb, cc, bR, cd, ce, U, k, dv, dw, be int32
	var bS, bT, cf, cg, ch, ci, cj, bU, bV, ck, cl, cm, g, B, cn, co int32
	var bt, cp, cq, cr, cs, bW, ct, bX, bY, cu, cv, dx, bu, cw, bZ, cx int32
	var bv, bw, cy, cz, b0, cA, c, cB, b1, b2, cC, b3, cD, cE, cF, cG int32
	var cH, l, b4, dy, cI, cJ, e, h, C, cK, cL, bx, cM, cN, cO, b5 int32
	var bf, cP, b6, b7, cQ, cR, dz, bg, cS, dA, cT, f, cU, dB, dC, dD int32
	var dE, dF, dG, cV, cW, cX, bh, cY, dH, D, dI int32
	var dJ, dK, dL, dM, cZ, b8, dN, c0, c1, by, b9, c2, c3, dO, dP, dQ int64
	var dR, bz, bA, bi, bj, V, W, X, Y, Z, aa, ab, bk, bl, E, dS int64
	var dT, dU, n, ac, ad, ae, af, ag, ah, ai, dV, dW, o, F, dX, c4 int64
	var dY, p, aj, ak, al, am, an, ao, ap, c5, dZ, q, G, c6, c7, d0 int64
	var r, aq, ar, as, at, au, av, aw, d1, s, H, c8, S, bm, bB, bC int64
	var bD, bE, bF, bG, bH, I, t, ax, ay, az, aA, aB, aC, aD, i, J int64
	var d2, c9, d3, da, db, d4, d5, d6, d7, d8, dc, dd, de, df, dg, dh int64
	var di, d9, ea, eb, ec, dj, ca, dk, dl, ed, ee, ef, eg, bI, bJ, bn int64
	var bo, aE, aF, aG, aH, aI, aJ, aK, bp, bq, K, eh, ei, ej, u, aL int64
	var aM, aN, aO, aP, aQ, aR, ek, el, v, L, em, dm, en, w, aS, aT int64
	var aU, aV, aW, aX, aY, dn, eo, x, N, do, dp, ep, y, aZ, a0, a1 int64
	var a2, a3, a4, a5, eq, z, O, dq, T, br, bK, bL, bM, bN, bO, bP int64
	var bQ, P, A, a6, a7, a8, a9, ba, bb, bc, j, Q, er, dr, es, ds int64
	var dt, et, eu, ev, ew, ex, ey, ez, eA, eB, eC int64
	du = m.G0
	b = du - 32
	m.G0 = b
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bs = bd + 1
	if bs == 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = d + 1
	cb = int32(uint32(R) >> 3)
	cc = cb * 7
	if uint32(d) < 8 {
		goto i
	}
	bR = cc
j:
	if uint32(bs) <= uint32(int32(uint32(bR)>>1)) {
		goto k
	}
	cd = bR + 1
	if uint32(cd) < uint32(bs) {
		goto l
	}
	ce = cd
m:
	Fn293(m, b, 32, ce)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		bh = U
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bd != 0 {
		goto n
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)))
	cz = dw
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dv - bd
	b0 = -1
	if d == 0 {
		bh = b0
		goto a
	}
	cA = (d<<5 + 39) & -32
	if d+cA == -9 {
		bh = b0
		goto a
	}
	m.Env.Free(m, cz-cA)
	a = m.M
	bh = b0
a:
	m.G0 = b + 32
	return bh
h:
	cY = m.G1
	dH = m.G0
	D = dH - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cY + 86859
	dI = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(dI)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = cY + 523016
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = D + 12
	Fn2772(m, D+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if R != 0 {
		goto p
	}
	cX = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cX - bd
	bh = -1
	goto a
i:
	bR = d
	goto j
l:
	ce = bs
	goto m
n:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	dJ = *(*int64)(unsafe.Add(a, uint32(be)))
	dK = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	dM = *(*int64)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bS = 0
	bT = be
	b8 = (dJ ^ -1) & -9187201950435737472
	cf = bd
r:
	if b8 != 0 {
		bV = bS
		ck = bT
		by = b8
		goto s
	}
	cg = bS
	ch = bT
t:
	ci = 8
	cj = cg + ci
	bU = ch + ci
	dN = *(*int64)(unsafe.Add(a, uint32(bU)))
	c0 = -9187201950435737472
	c1 = dN & c0
	if c1 == c0 {
		cg = cj
		ch = bU
		goto t
	}
	bV = cj
	ck = bU
	by = c1 ^ -9187201950435737472
s:
	cl = int32(uint32(base.I32_wrap_i64(base.I64_ctz(by)))>>3) + bV
	cm = be - cl<<5
	g = *(*int32)(unsafe.Add(a, uint32(cm+-24)))
	B = *(*int32)(unsafe.Add(a, uint32(cm+-28)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dK
	*(*int64)(unsafe.Add(a, uint32(b))) = dL
	b9 = (cZ + base.I64_extend_i32_u(g)) * 6364136223846793005
	if 8 < uint32(g) {
		goto u
	}
	if 1 < uint32(g) {
		goto v
	}
	c2 = 0
	if g != 1 {
		bz = c2
		bA = c2
		goto b
	}
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(B))))
	bz = c3
	bA = c3
b:
	bi = *(*int64)(unsafe.Add(a, uint32(b)))
	bj = bi ^ bz
	V = 56
	W = 65280
	X = 40
	Y = 16711680
	Z = 24
	aa = 4278190080
	ab = 8
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bl = bk ^ bA
	E = (bj<<(uint(V)%64) | bj&W<<(uint(X)%64) | (bj&Y<<(uint(Z)%64) | bj&aa<<(uint(ab)%64)) | (int64(uint64(bi)>>(uint(ab)%64))&aa | int64(uint64(bi)>>(uint(Z)%64))&Y | (int64(uint64(bi)>>(uint(X)%64))&W | int64(uint64(bi)>>(uint(V)%64))))) * (bl ^ -1)
	dS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	S = base.I64_rotl(E<<(uint(V)%64)|E&W<<(uint(X)%64)|(E&Y<<(uint(Z)%64)|E&aa<<(uint(ab)%64))|(int64(uint64(E)>>(uint(ab)%64))&aa|int64(uint64(E)>>(uint(Z)%64))&Y|(int64(uint64(E)>>(uint(X)%64))&W|int64(uint64(E)>>(uint(V)%64))))^(dS+b9)^(bl<<(uint(V)%64)|bl&W<<(uint(X)%64)|(bl&Y<<(uint(Z)%64)|bl&aa<<(uint(ab)%64))|(int64(uint64(bk)>>(uint(ab)%64))&aa|int64(uint64(bk)>>(uint(Z)%64))&Y|(int64(uint64(bk)>>(uint(X)%64))&W|int64(uint64(bk)>>(uint(V)%64)))))*bj, int64(23))
d:
	bm = S ^ 255
	bB = 56
	bC = 65280
	bD = 40
	bE = 16711680
	bF = 24
	bG = 4278190080
	bH = 8
	I = (bm<<(uint(bB)%64) | bm&bC<<(uint(bD)%64) | (bm&bE<<(uint(bF)%64) | bm&bG<<(uint(bH)%64)) | (int64(uint64(S)>>(uint(bH)%64))&bG | int64(uint64(S)>>(uint(bF)%64))&bE | (int64(uint64(S)>>(uint(bD)%64))&bC | int64(uint64(S)>>(uint(bB)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I<<(uint(bB)%64) | I&bC<<(uint(bD)%64) | (I&bE<<(uint(bF)%64) | I&bG<<(uint(bH)%64)) | (int64(uint64(I)>>(uint(bH)%64))&bG | int64(uint64(I)>>(uint(bF)%64))&bE | (int64(uint64(I)>>(uint(bD)%64))&bC | int64(uint64(I)>>(uint(bB)%64)))) ^ bm*3278503208170049880
	t = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ax = 56
	ay = 65280
	az = 40
	aA = 16711680
	aB = 24
	aC = 4278190080
	aD = 8
	i = *(*int64)(unsafe.Add(a, uint32(b)+16))
	J = (i<<(uint(ax)%64) | i&ay<<(uint(az)%64) | (i&aA<<(uint(aB)%64) | i&aC<<(uint(aD)%64)) | (int64(uint64(i)>>(uint(aD)%64))&aC | int64(uint64(i)>>(uint(aB)%64))&aA | (int64(uint64(i)>>(uint(az)%64))&ay | int64(uint64(i)>>(uint(ax)%64))))) * (t ^ -1)
	cs = base.I32_wrap_i64(base.I64_rotl((t<<(uint(ax)%64)|t&ay<<(uint(az)%64)|(t&aA<<(uint(aB)%64)|t&aC<<(uint(aD)%64))|(int64(uint64(t)>>(uint(aD)%64))&aC|int64(uint64(t)>>(uint(aB)%64))&aA|(int64(uint64(t)>>(uint(az)%64))&ay|int64(uint64(t)>>(uint(ax)%64)))))*i^(J<<(uint(ax)%64)|J&ay<<(uint(az)%64)|(J&aA<<(uint(aB)%64)|J&aC<<(uint(aD)%64))|(int64(uint64(J)>>(uint(aD)%64))&aC|int64(uint64(J)>>(uint(aB)%64))&aA|(int64(uint64(J)>>(uint(az)%64))&ay|int64(uint64(J)>>(uint(ax)%64))))), i))
	bW = U & cs
	d2 = *(*int64)(unsafe.Add(a, uint32(k+bW)))
	c9 = d2 & -9187201950435737472
	if c9 != 0 {
		db = c9
		cu = bW
		goto w
	}
	ct = bW
	bX = 8
x:
	bY = (ct + bX) & U
	d3 = *(*int64)(unsafe.Add(a, uint32(k+bY)))
	da = d3 & -9187201950435737472
	if da == 0 {
		ct = bY
		bX = bX + 8
		goto x
	}
	db = da
	cu = bY
w:
	cv = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(db)))>>3) + cu) & U
	dx = int32(*(*int8)(unsafe.Add(a, uint32(k+cv))))
	if dx < 0 {
		bu = cv
		goto y
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(k)))
	bu = int32(uint32(base.I32_wrap_i64(base.I64_ctz(d4&-9187201950435737472))) >> 3)
y:
	cw = int32(uint32(cs) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(k+bu))) = uint8(cw)
	*(*uint8)(unsafe.Add(a, uint32(k+(bu+-8)&U+8))) = uint8(cw)
	bZ = -1
	cx = 5
	bv = k + (bu^bZ)<<(uint(cx)%32)
	bw = be + (cl^bZ)<<(uint(cx)%32)
	d5 = *(*int64)(unsafe.Add(a, uint32(bw)+24))
	*(*int64)(unsafe.Add(a, uint32(bv)+24)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(bw)+16))
	*(*int64)(unsafe.Add(a, uint32(bv)+16)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(bv))) = d8
	cy = cf + bZ
	if cy != 0 {
		bS = bV
		bT = ck
		b8 = (by + -1) & by
		cf = cy
		goto r
	}
	cz = be
	goto o
u:
	if 16 < uint32(g) {
		goto z
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)))
	dU = *(*int64)(unsafe.Add(a, uint32(B)))
	n = dT ^ dU
	ac = 56
	ad = 65280
	ae = 40
	af = 16711680
	ag = 24
	ah = 4278190080
	ai = 8
	dV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	dW = *(*int64)(unsafe.Add(a, uint32(B+g+-8)))
	o = dV ^ dW
	F = (n<<(uint(ac)%64) | n&ad<<(uint(ae)%64) | (n&af<<(uint(ag)%64) | n&ah<<(uint(ai)%64)) | (int64(uint64(n)>>(uint(ai)%64))&ah | int64(uint64(n)>>(uint(ag)%64))&af | (int64(uint64(n)>>(uint(ae)%64))&ad | int64(uint64(n)>>(uint(ac)%64))))) * (o ^ -1)
	dX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	S = base.I64_rotl(F<<(uint(ac)%64)|F&ad<<(uint(ae)%64)|(F&af<<(uint(ag)%64)|F&ah<<(uint(ai)%64))|(int64(uint64(F)>>(uint(ai)%64))&ah|int64(uint64(F)>>(uint(ag)%64))&af|(int64(uint64(F)>>(uint(ae)%64))&ad|int64(uint64(F)>>(uint(ac)%64))))^(dX+b9)^(o<<(uint(ac)%64)|o&ad<<(uint(ae)%64)|(o&af<<(uint(ag)%64)|o&ah<<(uint(ai)%64))|(int64(uint64(o)>>(uint(ai)%64))&ah|int64(uint64(o)>>(uint(ag)%64))&af|(int64(uint64(o)>>(uint(ae)%64))&ad|int64(uint64(o)>>(uint(ac)%64)))))*n, int64(23))
	goto d
v:
	cn = B + g
	if !(3 < uint32(g)) {
		dO = int64(*(*uint8)(unsafe.Add(a, uint32(cn+-1))))
		dP = int64(*(*uint16)(unsafe.Add(a, uint32(B))))
		bz = dP
		bA = dO
		goto b
	}
	dQ = int64(*(*uint32)(unsafe.Add(a, uint32(cn+-4))))
	dR = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	bz = dR
	bA = dQ
	goto b
z:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)))
	co = B + g + -16
	dY = *(*int64)(unsafe.Add(a, uint32(co)))
	p = c4 ^ dY
	aj = 56
	ak = 65280
	al = 40
	am = 16711680
	an = 24
	ao = 4278190080
	ap = 8
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	dZ = *(*int64)(unsafe.Add(a, uint32(co)+8))
	q = c5 ^ dZ
	G = (p<<(uint(aj)%64) | p&ak<<(uint(al)%64) | (p&am<<(uint(an)%64) | p&ao<<(uint(ap)%64)) | (int64(uint64(p)>>(uint(ap)%64))&ao | int64(uint64(p)>>(uint(an)%64))&am | (int64(uint64(p)>>(uint(al)%64))&ak | int64(uint64(p)>>(uint(aj)%64))))) * (q ^ -1)
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bt = B
	cp = g
	c7 = base.I64_rotl(G<<(uint(aj)%64)|G&ak<<(uint(al)%64)|(G&am<<(uint(an)%64)|G&ao<<(uint(ap)%64))|(int64(uint64(G)>>(uint(ap)%64))&ao|int64(uint64(G)>>(uint(an)%64))&am|(int64(uint64(G)>>(uint(al)%64))&ak|int64(uint64(G)>>(uint(aj)%64))))^(c6+b9)^(q<<(uint(aj)%64)|q&ak<<(uint(al)%64)|(q&am<<(uint(an)%64)|q&ao<<(uint(ap)%64))|(int64(uint64(q)>>(uint(ap)%64))&ao|int64(uint64(q)>>(uint(an)%64))&am|(int64(uint64(q)>>(uint(al)%64))&ak|int64(uint64(q)>>(uint(aj)%64)))))*p, int64(23))
A:
	d0 = *(*int64)(unsafe.Add(a, uint32(bt)))
	r = c4 ^ d0
	aq = 56
	ar = 65280
	as = 40
	at = 16711680
	au = 24
	av = 4278190080
	aw = 8
	d1 = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	s = c5 ^ d1
	H = (r<<(uint(aq)%64) | r&ar<<(uint(as)%64) | (r&at<<(uint(au)%64) | r&av<<(uint(aw)%64)) | (int64(uint64(r)>>(uint(aw)%64))&av | int64(uint64(r)>>(uint(au)%64))&at | (int64(uint64(r)>>(uint(as)%64))&ar | int64(uint64(r)>>(uint(aq)%64))))) * (s ^ -1)
	c8 = base.I64_rotl(H<<(uint(aq)%64)|H&ar<<(uint(as)%64)|(H&at<<(uint(au)%64)|H&av<<(uint(aw)%64))|(int64(uint64(H)>>(uint(aw)%64))&av|int64(uint64(H)>>(uint(au)%64))&at|(int64(uint64(H)>>(uint(as)%64))&ar|int64(uint64(H)>>(uint(aq)%64))))^(c7+c6)^(s<<(uint(aq)%64)|s&ar<<(uint(as)%64)|(s&at<<(uint(au)%64)|s&av<<(uint(aw)%64))|(int64(uint64(s)>>(uint(aw)%64))&av|int64(uint64(s)>>(uint(au)%64))&at|(int64(uint64(s)>>(uint(as)%64))&ar|int64(uint64(s)>>(uint(aq)%64)))))*r, int64(23))
	cq = 16
	cr = cp + -16
	if uint32(cq) < uint32(cr) {
		bt = bt + cq
		cp = cr
		c7 = c8
		goto A
	}
	S = c8
	goto d
p:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	cB = 0
	b1 = cb + base.B2i32(R&7 != cB)
	if b1 == 1 {
		cG = cB
		goto B
	}
	b2 = 0
	cC = b1 & 1073741822
C:
	b3 = c + b2
	dc = *(*int64)(unsafe.Add(a, uint32(b3)))
	dd = -1
	de = 7
	df = 72340172838076673
	dg = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(b3))) = int64(uint64(dc^dd)>>(uint(de)%64))&df + (dc | dg)
	cD = b3 + 8
	dh = *(*int64)(unsafe.Add(a, uint32(cD)))
	*(*int64)(unsafe.Add(a, uint32(cD))) = int64(uint64(dh^dd)>>(uint(de)%64))&df + (dh | dg)
	cE = b2 + 16
	cF = cC + -2
	if cF != 0 {
		b2 = cE
		cC = cF
		goto C
	}
	if b1&1 == 0 {
		goto D
	}
	cG = cE
B:
	cH = c + cG
	di = *(*int64)(unsafe.Add(a, uint32(cH)))
	*(*int64)(unsafe.Add(a, uint32(cH))) = int64(uint64(di^-1)>>7)&72340172838076673 + (di | 9187201950435737471)
D:
	if uint32(R) < 8 {
		goto E
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c+R))) = d9
e:
	ea = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	eb = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ec = *(*int64)(unsafe.Add(a, uint32(l1)))
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	l = 0
F:
	b4 = c + l
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if dy != 128 {
		goto f
	}
	cI = 5
	cJ = c - l<<(uint(cI)%32)
	e = c + (l^-1)<<(uint(cI)%32)
G:
	h = *(*int32)(unsafe.Add(a, uint32(cJ+-24)))
	C = *(*int32)(unsafe.Add(a, uint32(cJ+-28)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ea
	*(*int64)(unsafe.Add(a, uint32(b))) = eb
	ca = (dj + base.I64_extend_i32_u(h)) * 6364136223846793005
	if 8 < uint32(h) {
		goto H
	}
	if 1 < uint32(h) {
		goto I
	}
	dk = 0
	if h != 1 {
		bI = dk
		bJ = dk
		goto c
	}
	dl = int64(*(*uint8)(unsafe.Add(a, uint32(C))))
	bI = dl
	bJ = dl
c:
	bn = *(*int64)(unsafe.Add(a, uint32(b)))
	bo = bn ^ bI
	aE = 56
	aF = 65280
	aG = 40
	aH = 16711680
	aI = 24
	aJ = 4278190080
	aK = 8
	bp = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bq = bp ^ bJ
	K = (bo<<(uint(aE)%64) | bo&aF<<(uint(aG)%64) | (bo&aH<<(uint(aI)%64) | bo&aJ<<(uint(aK)%64)) | (int64(uint64(bn)>>(uint(aK)%64))&aJ | int64(uint64(bn)>>(uint(aI)%64))&aH | (int64(uint64(bn)>>(uint(aG)%64))&aF | int64(uint64(bn)>>(uint(aE)%64))))) * (bq ^ -1)
	eh = *(*int64)(unsafe.Add(a, uint32(b)+24))
	T = base.I64_rotl(K<<(uint(aE)%64)|K&aF<<(uint(aG)%64)|(K&aH<<(uint(aI)%64)|K&aJ<<(uint(aK)%64))|(int64(uint64(K)>>(uint(aK)%64))&aJ|int64(uint64(K)>>(uint(aI)%64))&aH|(int64(uint64(K)>>(uint(aG)%64))&aF|int64(uint64(K)>>(uint(aE)%64))))^(eh+ca)^(bq<<(uint(aE)%64)|bq&aF<<(uint(aG)%64)|(bq&aH<<(uint(aI)%64)|bq&aJ<<(uint(aK)%64))|(int64(uint64(bp)>>(uint(aK)%64))&aJ|int64(uint64(bp)>>(uint(aI)%64))&aH|(int64(uint64(bp)>>(uint(aG)%64))&aF|int64(uint64(bp)>>(uint(aE)%64)))))*bo, int64(23))
g:
	br = T ^ 255
	bK = 56
	bL = 65280
	bM = 40
	bN = 16711680
	bO = 24
	bP = 4278190080
	bQ = 8
	P = (br<<(uint(bK)%64) | br&bL<<(uint(bM)%64) | (br&bN<<(uint(bO)%64) | br&bP<<(uint(bQ)%64)) | (int64(uint64(T)>>(uint(bQ)%64))&bP | int64(uint64(T)>>(uint(bO)%64))&bN | (int64(uint64(T)>>(uint(bM)%64))&bL | int64(uint64(T)>>(uint(bK)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P<<(uint(bK)%64) | P&bL<<(uint(bM)%64) | (P&bN<<(uint(bO)%64) | P&bP<<(uint(bQ)%64)) | (int64(uint64(P)>>(uint(bQ)%64))&bP | int64(uint64(P)>>(uint(bO)%64))&bN | (int64(uint64(P)>>(uint(bM)%64))&bL | int64(uint64(P)>>(uint(bK)%64)))) ^ br*3278503208170049880
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a6 = 56
	a7 = 65280
	a8 = 40
	a9 = 16711680
	ba = 24
	bb = 4278190080
	bc = 8
	j = *(*int64)(unsafe.Add(a, uint32(b)+16))
	Q = (j<<(uint(a6)%64) | j&a7<<(uint(a8)%64) | (j&a9<<(uint(ba)%64) | j&bb<<(uint(bc)%64)) | (int64(uint64(j)>>(uint(bc)%64))&bb | int64(uint64(j)>>(uint(ba)%64))&a9 | (int64(uint64(j)>>(uint(a8)%64))&a7 | int64(uint64(j)>>(uint(a6)%64))))) * (A ^ -1)
	b5 = base.I32_wrap_i64(base.I64_rotl((A<<(uint(a6)%64)|A&a7<<(uint(a8)%64)|(A&a9<<(uint(ba)%64)|A&bb<<(uint(bc)%64))|(int64(uint64(A)>>(uint(bc)%64))&bb|int64(uint64(A)>>(uint(ba)%64))&a9|(int64(uint64(A)>>(uint(a8)%64))&a7|int64(uint64(A)>>(uint(a6)%64)))))*j^(Q<<(uint(a6)%64)|Q&a7<<(uint(a8)%64)|(Q&a9<<(uint(ba)%64)|Q&bb<<(uint(bc)%64))|(int64(uint64(Q)>>(uint(bc)%64))&bb|int64(uint64(Q)>>(uint(ba)%64))&a9|(int64(uint64(Q)>>(uint(a8)%64))&a7|int64(uint64(Q)>>(uint(a6)%64))))), j))
	bf = d & b5
	er = *(*int64)(unsafe.Add(a, uint32(c+bf)))
	dr = er & -9187201950435737472
	if dr != 0 {
		cQ = bf
		dt = dr
		goto J
	}
	cP = bf
	b6 = 8
K:
	b7 = (cP + b6) & d
	es = *(*int64)(unsafe.Add(a, uint32(c+b7)))
	ds = es & -9187201950435737472
	if ds == 0 {
		cP = b7
		b6 = b6 + 8
		goto K
	}
	cQ = b7
	dt = ds
J:
	cR = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dt)))>>3) + cQ) & d
	dz = int32(*(*int8)(unsafe.Add(a, uint32(c+cR))))
	if dz < 0 {
		bg = cR
		goto L
	}
	et = *(*int64)(unsafe.Add(a, uint32(c)))
	bg = int32(uint32(base.I32_wrap_i64(base.I64_ctz(et&-9187201950435737472))) >> 3)
L:
	if uint32((bg-bf^(l-bf))&d) < 8 {
		goto M
	}
	cS = c + bg
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	cT = int32(uint32(b5) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(cT)
	*(*uint8)(unsafe.Add(a, uint32(c+(bg+-8)&d+8))) = uint8(cT)
	f = c + (bg^-1)<<5
	if dA != 255 {
		goto N
	}
	cU = 255
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(cU)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(l+-8)+8))) = uint8(cU)
	eu = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ex
f:
	if l != d {
		l = l + 1
		goto F
	}
	if uint32(d) < 8 {
		goto O
	}
	cW = cc
P:
	cX = cW
	goto q
E:
	if R == 0 {
		goto e
	}
	base.MemoryCopy(m, c+8, c, R)
	goto e
M:
	cV = int32(uint32(b5) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(cV)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(l+-8)+8))) = uint8(cV)
	goto f
H:
	if 16 < uint32(h) {
		goto Q
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)))
	ej = *(*int64)(unsafe.Add(a, uint32(C)))
	u = ei ^ ej
	aL = 56
	aM = 65280
	aN = 40
	aO = 16711680
	aP = 24
	aQ = 4278190080
	aR = 8
	ek = *(*int64)(unsafe.Add(a, uint32(b)+8))
	el = *(*int64)(unsafe.Add(a, uint32(C+h+-8)))
	v = ek ^ el
	L = (u<<(uint(aL)%64) | u&aM<<(uint(aN)%64) | (u&aO<<(uint(aP)%64) | u&aQ<<(uint(aR)%64)) | (int64(uint64(u)>>(uint(aR)%64))&aQ | int64(uint64(u)>>(uint(aP)%64))&aO | (int64(uint64(u)>>(uint(aN)%64))&aM | int64(uint64(u)>>(uint(aL)%64))))) * (v ^ -1)
	em = *(*int64)(unsafe.Add(a, uint32(b)+24))
	T = base.I64_rotl(L<<(uint(aL)%64)|L&aM<<(uint(aN)%64)|(L&aO<<(uint(aP)%64)|L&aQ<<(uint(aR)%64))|(int64(uint64(L)>>(uint(aR)%64))&aQ|int64(uint64(L)>>(uint(aP)%64))&aO|(int64(uint64(L)>>(uint(aN)%64))&aM|int64(uint64(L)>>(uint(aL)%64))))^(em+ca)^(v<<(uint(aL)%64)|v&aM<<(uint(aN)%64)|(v&aO<<(uint(aP)%64)|v&aQ<<(uint(aR)%64))|(int64(uint64(v)>>(uint(aR)%64))&aQ|int64(uint64(v)>>(uint(aP)%64))&aO|(int64(uint64(v)>>(uint(aN)%64))&aM|int64(uint64(v)>>(uint(aL)%64)))))*u, int64(23))
	goto g
I:
	cK = C + h
	if !(3 < uint32(h)) {
		ed = int64(*(*uint8)(unsafe.Add(a, uint32(cK+-1))))
		ee = int64(*(*uint16)(unsafe.Add(a, uint32(C))))
		bI = ee
		bJ = ed
		goto c
	}
	ef = int64(*(*uint32)(unsafe.Add(a, uint32(cK+-4))))
	eg = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	bI = eg
	bJ = ef
	goto c
Q:
	dm = *(*int64)(unsafe.Add(a, uint32(b)))
	cL = C + h + -16
	en = *(*int64)(unsafe.Add(a, uint32(cL)))
	w = dm ^ en
	aS = 56
	aT = 65280
	aU = 40
	aV = 16711680
	aW = 24
	aX = 4278190080
	aY = 8
	dn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eo = *(*int64)(unsafe.Add(a, uint32(cL)+8))
	x = dn ^ eo
	N = (w<<(uint(aS)%64) | w&aT<<(uint(aU)%64) | (w&aV<<(uint(aW)%64) | w&aX<<(uint(aY)%64)) | (int64(uint64(w)>>(uint(aY)%64))&aX | int64(uint64(w)>>(uint(aW)%64))&aV | (int64(uint64(w)>>(uint(aU)%64))&aT | int64(uint64(w)>>(uint(aS)%64))))) * (x ^ -1)
	do = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bx = C
	cM = h
	dp = base.I64_rotl(N<<(uint(aS)%64)|N&aT<<(uint(aU)%64)|(N&aV<<(uint(aW)%64)|N&aX<<(uint(aY)%64))|(int64(uint64(N)>>(uint(aY)%64))&aX|int64(uint64(N)>>(uint(aW)%64))&aV|(int64(uint64(N)>>(uint(aU)%64))&aT|int64(uint64(N)>>(uint(aS)%64))))^(do+ca)^(x<<(uint(aS)%64)|x&aT<<(uint(aU)%64)|(x&aV<<(uint(aW)%64)|x&aX<<(uint(aY)%64))|(int64(uint64(x)>>(uint(aY)%64))&aX|int64(uint64(x)>>(uint(aW)%64))&aV|(int64(uint64(x)>>(uint(aU)%64))&aT|int64(uint64(x)>>(uint(aS)%64)))))*w, int64(23))
R:
	ep = *(*int64)(unsafe.Add(a, uint32(bx)))
	y = dm ^ ep
	aZ = 56
	a0 = 65280
	a1 = 40
	a2 = 16711680
	a3 = 24
	a4 = 4278190080
	a5 = 8
	eq = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	z = dn ^ eq
	O = (y<<(uint(aZ)%64) | y&a0<<(uint(a1)%64) | (y&a2<<(uint(a3)%64) | y&a4<<(uint(a5)%64)) | (int64(uint64(y)>>(uint(a5)%64))&a4 | int64(uint64(y)>>(uint(a3)%64))&a2 | (int64(uint64(y)>>(uint(a1)%64))&a0 | int64(uint64(y)>>(uint(aZ)%64))))) * (z ^ -1)
	dq = base.I64_rotl(O<<(uint(aZ)%64)|O&a0<<(uint(a1)%64)|(O&a2<<(uint(a3)%64)|O&a4<<(uint(a5)%64))|(int64(uint64(O)>>(uint(a5)%64))&a4|int64(uint64(O)>>(uint(a3)%64))&a2|(int64(uint64(O)>>(uint(a1)%64))&a0|int64(uint64(O)>>(uint(aZ)%64))))^(dp+do)^(z<<(uint(aZ)%64)|z&a0<<(uint(a1)%64)|(z&a2<<(uint(a3)%64)|z&a4<<(uint(a5)%64))|(int64(uint64(z)>>(uint(a5)%64))&a4|int64(uint64(z)>>(uint(a3)%64))&a2|(int64(uint64(z)>>(uint(a1)%64))&a0|int64(uint64(z)>>(uint(aZ)%64)))))*y, int64(23))
	cN = 16
	cO = cM + -16
	if uint32(cN) < uint32(cO) {
		bx = bx + cN
		cM = cO
		dp = dq
		goto R
	}
	T = dq
	goto g
N:
	dB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ey = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(e)))
	eA = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e))) = eA
	*(*int64)(unsafe.Add(a, uint32(f))) = ez
	eB = *(*int64)(unsafe.Add(a, uint32(e)+8))
	eC = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eC
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = eB
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dE = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dE
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dB
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = dD
	dF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dG = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = dG
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = dF
	goto G
O:
	cW = d
	goto P
}
func Fn1848(m *base.Module, l0 int32) {
	a := m.M
	var e, l, f, n, g, h, o, i, p, q, j, r, z, s, b, c int32
	var A, t, u, B, C, v, w, D int32
	var E, k, F, x, y, d int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if l == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)))
			E = *(*int64)(unsafe.Add(a, uint32(f)))
			n = l
			g = f
			h = f + 8
			k = (E ^ -1) & -9187201950435737472
			for {
				if k != 0 {
					j = g
					r = h
					d = k
				} else {
					o = g
					i = h
					for {
						p = i + 8
						q = o + -1088
						F = *(*int64)(unsafe.Add(a, uint32(i)))
						x = -9187201950435737472
						y = F & x
						if y == x {
							o = q
							i = p
							continue
						}
						break
						break
					}
					j = q
					r = p
					d = y ^ -9187201950435737472
				}
				z = m.G1
				s = 0
				b = j + (s-int32(uint32(base.I32_wrap_i64(base.I64_ctz(d)))>>3))*136
				c = *(*int32)(unsafe.Add(a, uint32(b+-136)))
				A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
				if s < A {
					t = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < t {
					} else {
						u = t + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = u
						if u != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, c)
							a = m.M
						}
					}
				} else {
					Fn224(m, c)
					a = m.M
				}
				B = *(*int32)(unsafe.Add(a, uint32(b+-8)))
				if uint32(B) < 2 {
				} else {
					C = *(*int32)(unsafe.Add(a, uint32(b+-16)))
					m.Env.Free(m, C)
					a = m.M
				}
				Fn1850(m, b+-120)
				a = m.M
				Fn1859(m, b+-72)
				a = m.M
				v = n + -1
				if v != 0 {
					n = v
					g = j
					h = r
					k = (d + -1) & d
					continue
				}
				break
				break
			}
		}
		w = e * 136
		if w+e == -145 {
		} else {
			D = *(*int32)(unsafe.Add(a, uint32(l0)))
			m.Env.Free(m, D-w+-136)
			a = m.M
		}
	}
	return
}
func Fn1849(m *base.Module, l0 int32) {
	a := m.M
	var d, k, e, l, f, g, n, h, o, p, i, q, b, v, w, r int32
	var s, x int32
	var y, j, z, t, u, c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if k == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)))
			y = *(*int64)(unsafe.Add(a, uint32(e)))
			l = k
			f = e
			g = e + 8
			j = (y ^ -1) & -9187201950435737472
			for {
				if j != 0 {
					i = f
					q = g
					c = j
				} else {
					n = f
					h = g
					for {
						o = h + 8
						p = n + -1024
						z = *(*int64)(unsafe.Add(a, uint32(h)))
						t = -9187201950435737472
						u = z & t
						if u == t {
							n = p
							h = o
							continue
						}
						break
						break
					}
					i = p
					q = o
					c = u ^ -9187201950435737472
				}
				b = i - base.I32_wrap_i64(base.I64_ctz(c))<<4&1920
				v = *(*int32)(unsafe.Add(a, uint32(b+-8)))
				if uint32(v) < 2 {
				} else {
					w = *(*int32)(unsafe.Add(a, uint32(b+-16)))
					m.Env.Free(m, w)
					a = m.M
				}
				Fn1848(m, b+-120)
				a = m.M
				Fn1849(m, b+-72)
				a = m.M
				r = l + -1
				if r != 0 {
					l = r
					f = i
					g = q
					j = (c + -1) & c
					continue
				}
				break
				break
			}
		}
		s = d << 7
		if s+d == -137 {
		} else {
			x = *(*int32)(unsafe.Add(a, uint32(l0)))
			m.Env.Free(m, x-s+-128)
			a = m.M
		}
	}
	return
}
func Fn1850(m *base.Module, l0 int32) {
	a := m.M
	var e, l, f, n, g, h, o, i, p, q, j, r, z, s, b, c int32
	var A, t, u, B, C, v, w, D int32
	var E, k, F, x, y, d int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if l == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)))
			E = *(*int64)(unsafe.Add(a, uint32(f)))
			n = l
			g = f
			h = f + 8
			k = (E ^ -1) & -9187201950435737472
			for {
				if k != 0 {
					j = g
					r = h
					d = k
				} else {
					o = g
					i = h
					for {
						p = i + 8
						q = o + -1088
						F = *(*int64)(unsafe.Add(a, uint32(i)))
						x = -9187201950435737472
						y = F & x
						if y == x {
							o = q
							i = p
							continue
						}
						break
						break
					}
					j = q
					r = p
					d = y ^ -9187201950435737472
				}
				z = m.G1
				s = 0
				b = j + (s-int32(uint32(base.I32_wrap_i64(base.I64_ctz(d)))>>3))*136
				c = *(*int32)(unsafe.Add(a, uint32(b+-136)))
				A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
				if s < A {
					t = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < t {
					} else {
						u = t + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = u
						if u != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, c)
							a = m.M
						}
					}
				} else {
					Fn224(m, c)
					a = m.M
				}
				B = *(*int32)(unsafe.Add(a, uint32(b+-8)))
				if uint32(B) < 2 {
				} else {
					C = *(*int32)(unsafe.Add(a, uint32(b+-16)))
					m.Env.Free(m, C)
					a = m.M
				}
				Fn1850(m, b+-120)
				a = m.M
				Fn1851(m, b+-72)
				a = m.M
				v = n + -1
				if v != 0 {
					n = v
					g = j
					h = r
					k = (d + -1) & d
					continue
				}
				break
				break
			}
		}
		w = e * 136
		if w+e == -145 {
		} else {
			D = *(*int32)(unsafe.Add(a, uint32(l0)))
			m.Env.Free(m, D-w+-136)
			a = m.M
		}
	}
	return
}
func Fn1851(m *base.Module, l0 int32) {
	a := m.M
	var d, k, e, l, f, g, n, h, o, p, i, q, b, v, w, r int32
	var s, x int32
	var y, j, z, t, u, c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if k == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)))
			y = *(*int64)(unsafe.Add(a, uint32(e)))
			l = k
			f = e
			g = e + 8
			j = (y ^ -1) & -9187201950435737472
			for {
				if j != 0 {
					i = f
					q = g
					c = j
				} else {
					n = f
					h = g
					for {
						o = h + 8
						p = n + -1024
						z = *(*int64)(unsafe.Add(a, uint32(h)))
						t = -9187201950435737472
						u = z & t
						if u == t {
							n = p
							h = o
							continue
						}
						break
						break
					}
					i = p
					q = o
					c = u ^ -9187201950435737472
				}
				b = i - base.I32_wrap_i64(base.I64_ctz(c))<<4&1920
				v = *(*int32)(unsafe.Add(a, uint32(b+-8)))
				if uint32(v) < 2 {
				} else {
					w = *(*int32)(unsafe.Add(a, uint32(b+-16)))
					m.Env.Free(m, w)
					a = m.M
				}
				Fn1856(m, b+-120)
				a = m.M
				Fn1857(m, b+-72)
				a = m.M
				r = l + -1
				if r != 0 {
					l = r
					f = i
					g = q
					j = (c + -1) & c
					continue
				}
				break
				break
			}
		}
		s = d << 7
		if s+d == -137 {
		} else {
			x = *(*int32)(unsafe.Add(a, uint32(l0)))
			m.Env.Free(m, x-s+-128)
			a = m.M
		}
	}
	return
}
func Fn1852(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, d, g, h int32
	e = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	if 0 < f {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	} else {
		Fn224(m, b)
		a = m.M
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(g) < 2 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+120))
		m.Env.Free(m, h)
		a = m.M
	}
	Fn1850(m, l0+16)
	a = m.M
	Fn1851(m, l0+64)
	a = m.M
	return
}
func Fn1853(m *base.Module, l0 int32) {
	Fn1850(m, l0)
	return
}
func Fn1854(m *base.Module, l0 int32) {
	Fn1850(m, l0)
	return
}
func Fn1855(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if uint32(b) < 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		m.Env.Free(m, c)
		a = m.M
	}
	Fn1856(m, l0)
	a = m.M
	Fn1857(m, l0+48)
	a = m.M
	return
}
func Fn1856(m *base.Module, l0 int32) {
	a := m.M
	var c, j, d, k, e, f, l, g, n, o, h, p, q, r, u int32
	var v, i, w, s, t, b int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if j == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)))
			v = *(*int64)(unsafe.Add(a, uint32(d)))
			k = j
			e = d
			f = d + 8
			i = (v ^ -1) & -9187201950435737472
			for {
				if i != 0 {
					h = e
					p = f
					b = i
				} else {
					l = e
					g = f
					for {
						n = g + 8
						o = l + -1088
						w = *(*int64)(unsafe.Add(a, uint32(g)))
						s = -9187201950435737472
						t = w & s
						if t == s {
							l = o
							g = n
							continue
						}
						break
						break
					}
					h = o
					p = n
					b = t ^ -9187201950435737472
				}
				Fn1852(m, h+(0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(b)))>>3))*136+-136)
				a = m.M
				q = k + -1
				if q != 0 {
					k = q
					e = h
					f = p
					i = (b + -1) & b
					continue
				}
				break
				break
			}
		}
		r = c * 136
		if r+c == -145 {
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(l0)))
			m.Env.Free(m, u-r+-136)
			a = m.M
		}
	}
	return
}
func Fn1857(m *base.Module, l0 int32) {
	a := m.M
	var c, j, d, k, e, f, l, g, n, o, h, p, q, r, u int32
	var v, i, w, s, t, b int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if j == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)))
			v = *(*int64)(unsafe.Add(a, uint32(d)))
			k = j
			e = d
			f = d + 8
			i = (v ^ -1) & -9187201950435737472
			for {
				if i != 0 {
					h = e
					p = f
					b = i
				} else {
					l = e
					g = f
					for {
						n = g + 8
						o = l + -1024
						w = *(*int64)(unsafe.Add(a, uint32(g)))
						s = -9187201950435737472
						t = w & s
						if t == s {
							l = o
							g = n
							continue
						}
						break
						break
					}
					h = o
					p = n
					b = t ^ -9187201950435737472
				}
				Fn1861(m, h-base.I32_wrap_i64(base.I64_ctz(b))<<4&1920+-128)
				a = m.M
				q = k + -1
				if q != 0 {
					k = q
					e = h
					f = p
					i = (b + -1) & b
					continue
				}
				break
				break
			}
		}
		r = c << 7
		if r+c == -137 {
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(l0)))
			m.Env.Free(m, u-r+-128)
			a = m.M
		}
	}
	return
}
func Fn1858(m *base.Module, l0 int32) {
	Fn1848(m, l0)
	return
}
func Fn1859(m *base.Module, l0 int32) {
	a := m.M
	var c, j, d, k, e, f, l, g, n, o, h, p, q, r, u int32
	var v, i, w, s, t, b int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if j == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)))
			v = *(*int64)(unsafe.Add(a, uint32(d)))
			k = j
			e = d
			f = d + 8
			i = (v ^ -1) & -9187201950435737472
			for {
				if i != 0 {
					h = e
					p = f
					b = i
				} else {
					l = e
					g = f
					for {
						n = g + 8
						o = l + -1024
						w = *(*int64)(unsafe.Add(a, uint32(g)))
						s = -9187201950435737472
						t = w & s
						if t == s {
							l = o
							g = n
							continue
						}
						break
						break
					}
					h = o
					p = n
					b = t ^ -9187201950435737472
				}
				Fn1855(m, h-base.I32_wrap_i64(base.I64_ctz(b))<<4&1920+-120)
				a = m.M
				q = k + -1
				if q != 0 {
					k = q
					e = h
					f = p
					i = (b + -1) & b
					continue
				}
				break
				break
			}
		}
		r = c << 7
		if r+c == -137 {
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(l0)))
			m.Env.Free(m, u-r+-128)
			a = m.M
		}
	}
	return
}
func Fn1860(m *base.Module, l0 int32) {
	Fn1849(m, l0)
	return
}
func Fn1861(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if uint32(b) < 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		m.Env.Free(m, c)
		a = m.M
	}
	Fn1856(m, l0+8)
	a = m.M
	Fn1849(m, l0+56)
	a = m.M
	return
}
func Fn2154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aw, b, ax, R, F, ay, az, aA, r, G, aB, S, aC, H, x, T int32
	var U, I, V, aD, aE, W, o, aF, aG, X, aH, Y, J, Z, aa, ab int32
	var aI, aJ, aK, y, z, A, aL, aM, aN, aO, aP, B, ac, aQ, ad, c int32
	var aR, C, aS, ae, af, ag, v, aT, aU, u, K, aV, s, aW, D, L int32
	var N, ah, ai, aj, aX, aY, aZ, ak, al, t, a0, E, O, P, am, an int32
	var a1, ao, l, d, e, f, g, h, i, j, p, k, n, q, ap, Q int64
	var aq, w, a2, ar, as, at, au, av, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	aw = m.G0
	b = aw - 192
	m.G0 = b
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if R == 2 {
		goto g
	}
	F = R
h:
	if F&1 == 0 {
		goto i
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if ay&255 == 0 {
		goto j
	}
i:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((az+-1)&255) {
		goto k
	}
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aA)
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	G = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if G == 0 {
		goto b
	}
	Fn2205(m, b+112, l2, F&1)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB != -1 {
		goto l
	}
	Fn2220(m, b+32, b+120)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if S != -1 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if aC == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a1 = *(*int64)(unsafe.Add(a, uint32(r)+40))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+40))
	l = a1 ^ ao
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	i = 4278190080
	j = 8
	p = (l<<(uint(d)%64) | l&e<<(uint(f)%64) | (l&g<<(uint(h)%64) | l&i<<(uint(j)%64)) | (int64(uint64(l)>>(uint(j)%64))&i | int64(uint64(l)>>(uint(h)%64))&g | (int64(uint64(l)>>(uint(f)%64))&e | int64(uint64(l)>>(uint(d)%64))))) * -6364136223846793006
	k = p<<(uint(d)%64) | p&e<<(uint(f)%64) | (p&g<<(uint(h)%64) | p&i<<(uint(j)%64)) | (int64(uint64(p)>>(uint(j)%64))&i | int64(uint64(p)>>(uint(h)%64))&g | (int64(uint64(p)>>(uint(f)%64))&e | int64(uint64(p)>>(uint(d)%64)))) ^ l*3278503208170049880
	n = *(*int64)(unsafe.Add(a, uint32(r)+32))
	q = (k<<(uint(d)%64) | k&e<<(uint(f)%64) | (k&g<<(uint(h)%64) | k&i<<(uint(j)%64)) | (int64(uint64(k)>>(uint(j)%64))&i | int64(uint64(k)>>(uint(h)%64))&g | (int64(uint64(k)>>(uint(f)%64))&e | int64(uint64(k)>>(uint(d)%64))))) * (n ^ -1)
	ap = base.I64_rotl(q<<(uint(d)%64)|q&e<<(uint(f)%64)|(q&g<<(uint(h)%64)|q&i<<(uint(j)%64))|(int64(uint64(q)>>(uint(j)%64))&i|int64(uint64(q)>>(uint(h)%64))&g|(int64(uint64(q)>>(uint(f)%64))&e|int64(uint64(q)>>(uint(d)%64))))^k*(n<<(uint(d)%64)|n&e<<(uint(f)%64)|(n&g<<(uint(h)%64)|n&i<<(uint(j)%64))|(int64(uint64(n)>>(uint(j)%64))&i|int64(uint64(n)>>(uint(h)%64))&g|(int64(uint64(n)>>(uint(f)%64))&e|int64(uint64(n)>>(uint(d)%64))))), k)
	x = H & base.I32_wrap_i64(ap)
	T = 0
n:
	Q = *(*int64)(unsafe.Add(a, uint32(G+x)))
	aq = Q ^ int64(uint64(ap)>>25)&127*72340172838076673
	w = (aq ^ -1) & (aq + -72340172838076673) & -9187201950435737472
o:
	if w == 0 {
		goto p
	}
	U = G - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(w)))>>3)+x)&H<<4
	a2 = *(*int64)(unsafe.Add(a, uint32(U+-16)))
	if ao != a2 {
		w = (w + -1) & w
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(U+-8)))
	V = *(*int32)(unsafe.Add(a, uint32(r)+120))
	if uint32(I) < uint32(V) {
		goto q
	}
	aD = m.G1
	aE = m.G0
	W = 32
	o = aE - W
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = I
	aF = m.G2
	ar = base.I64_extend_i32_u(aF+W) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ar | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ar | base.I64_extend_i32_u(o+12)
	aG = m.G1
	Fn217(m, aG+1375, o+16, aD+492880)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn194(m, 1, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 192
	return
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if t != 0 {
		goto t
	}
	O = 1
c:
	P = m.Env.Malloc(m, int32(72))
	a = m.M
	if P == 0 {
		goto r
	}
	am = b + 32
	Fn2183(m, am, l2)
	a = m.M
	an = b + 112
	Fn2184(m, an, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = -2147483564
	base.MemoryCopy(m, P, an, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
g:
	F = ax
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ag
	if ag != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	if z != 0 {
		goto u
	}
	v = b + 40
	aT = Fn2051(m, v)
	a = m.M
	if aT != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bj = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bq
	aU = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aU
	goto a
w:
	Fn193(m, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bh
	aS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	goto a
b:
	Fn2187(m, b+112, l2)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aI != 1 {
		goto x
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = av
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = au
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = at
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = as
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a6
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aJ
	goto a
l:
	Fn1261(m, b+112)
	a = m.M
	goto b
q:
	aH = *(*int32)(unsafe.Add(a, uint32(r)+116))
	Y = aH + I<<2
	J = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741824 <= Z {
		ab = J
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aa == 0 {
		goto b
	}
	ab = aa
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	goto a
p:
	if Q&(Q<<1)&-9187201950435737472 != 0 {
		goto b
	}
	X = T + 8
	x = (x + X) & H
	T = X
	goto n
x:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	z = m.Env.PyObject_CallOneArg(m, aK, y)
	a = m.M
	if z != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
		ae = 0
		goto d
	}
	A = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if A == 0 {
		goto z
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[0])))
	if aN == 2 {
		goto A
	}
	Fn187(m, b+191)
	a = m.M
A:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[1])))
	if aM == aP {
		goto w
	}
	B = b + 80
	ac = 0
	aQ = m.G0
	ad = 48
	c = aQ - ad
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ac)
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aR)
	Fn3039(m, c+36, c+47)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(B))) = ba
	m.G0 = c + ad
B:
	C = b + 80
	bb = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	ae = 1
	goto d
z:
	Fn189(m, b+80)
	a = m.M
	goto B
v:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s != 0 {
		goto C
	}
	L = 1
f:
	N = m.Env.Malloc(m, int32(72))
	a = m.M
	if N == 0 {
		goto D
	}
	Fn2183(m, b, l2)
	a = m.M
	ah = b + 112
	Fn2184(m, ah, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = -1
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = -2147483613
	base.MemoryCopy(m, N, ah, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if aV == ai {
		goto a
	}
	if K == 0 {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if aj == 0 {
		goto F
	}
	m.T0[aj].(func(*base.Module, int32))(m, K)
	a = m.M
F:
	aX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aX == 0 {
		goto a
	}
	m.Env.Free(m, K)
	a = m.M
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	goto a
D:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn194(m, 1, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = m.Env.Malloc(m, s)
	a = m.M
	if D == 0 {
		goto G
	}
	if s == 0 {
		L = D
		goto f
	}
	base.MemoryCopy(m, D, aW, s)
	L = D
	goto f
E:
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[10])))
	if !(0 < aZ) {
		Fn224(m, u)
		a = m.M
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = m.Env.Malloc(m, t)
	a = m.M
	if E == 0 {
		goto s
	}
	if t == 0 {
		O = E
		goto c
	}
	base.MemoryCopy(m, E, a0, t)
	O = E
	goto c
}
func Fn2156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var az, b, aA, J, x, aB, aC, aD, y, K, aE, g, z, h, aF, p int32
	var A, B, L, N, l, O, C, n, aG, aH, aI, aJ, aK, P, q, Q int32
	var aL, R, c, aM, aN, i, S, T, aO, D, U, aP, V, W, X, Y int32
	var Z, E, aa, ab, ac, ad, ae, aQ, aR, aS, r, s, t, aT, aU, aV int32
	var aW, aX, u, af, aY, ag, d, aZ, v, F, a0, e, ah, ai, a1, a2 int32
	var a3, aj, f, a4, a5, ak, al, am, o, a6, a7, k, G, a8, j, a9 int32
	var w, H, I, an, ao, ap, ba, bb, bc, aq, ar int32
	var bd, be, as float64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, at, au, av, aw int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var ax, ay, bH, bI, bJ, bK, bL, bM, bN, bO int64
	az = m.G0
	b = az - 240
	m.G0 = b
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if J == 2 {
		goto m
	}
	x = J
n:
	if x&1 == 0 {
		goto o
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if aB&255 == 0 {
		goto p
	}
o:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((aC+-1)&255) {
		goto q
	}
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aD)
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	K = *(*int32)(unsafe.Add(a, uint32(y)+136))
	if K == 0 {
		goto b
	}
	Fn2207(m, b, l2, x&1)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if aE != -1 {
		goto r
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z == 1 {
		goto s
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+16))
	as = bd
t:
	l = m.Env.PyFloat_FromDouble(m, as)
	a = m.M
	if l == 0 {
		goto u
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	C = m.Env.PyDict_GetItemRef(m, K, l, b+84)
	a = m.M
	if C < O {
		goto v
	}
	if C != 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	i = 0
d:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if C < 0 {
		goto x
	}
	if i == 0 {
		goto f
	}
	Fn484(m, b+160, i)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aO == 1 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+164))
	U = *(*int32)(unsafe.Add(a, uint32(y)+120))
	if uint32(U) <= uint32(D) {
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)+116))
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	X = aP + D<<2
	if z == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(X)))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		ac = E
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
	ab = *(*int32)(unsafe.Add(a, uint32(X)))
	if ab == 0 {
		goto b
	}
	ac = ab
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
a:
	m.G0 = b + 240
	return
B:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn194(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	if s != 0 {
		goto D
	}
	o = b + 48
	a6 = Fn2051(m, o)
	a = m.M
	if a6 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bH = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bO
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a7
	goto a
F:
	Fn193(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	a2 = m.G1
	a3 = m.G0
	aj = 32
	f = a3 - aj
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	a4 = m.G2
	ay = base.I64_extend_i32_u(a4+aj) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ay | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ay | base.I64_extend_i32_u(f+12)
	a5 = m.G1
	Fn217(m, a5+1375, f+16, a2+492912)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	F = m.G1
	a0 = m.G0
	e = a0 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 475994
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F + 492800
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 88
	ah = m.G2
	ax = 32
	ai = 8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(ah+28)<<(uint(ax)%64) | base.I64_extend_i32_u(e+ai)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(ah+ai)<<(uint(ax)%64) | base.I64_extend_i32_u(e)
	a1 = m.G1
	Fn217(m, a1+3518, e+16, F+492928)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2187(m, b+160, l2)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aQ == 0 {
		goto G
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = aw
	br = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = av
	bs = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = au
	bt = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = at
	bu = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bu
	aR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aR
	goto a
u:
	aN = m.G1
	Fn167(m, aN+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn194(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn1261(m, b)
	a = m.M
	goto b
s:
	be = *(*float64)(unsafe.Add(a, uint32(g)+8))
	as = be
	goto t
p:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h != 0 {
		goto J
	}
	A = 1
j:
	B = m.Env.Malloc(m, int32(72))
	a = m.M
	if B == 0 {
		goto H
	}
	L = b + 40
	Fn2183(m, L, l2)
	a = m.M
	N = b + 160
	Fn2184(m, N, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = -2147483564
	base.MemoryCopy(m, B, N, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
m:
	x = aA
	goto n
J:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = m.Env.Malloc(m, h)
	a = m.M
	if p == 0 {
		goto I
	}
	if h == 0 {
		A = p
		goto j
	}
	base.MemoryCopy(m, p, aF, h)
	A = p
	goto j
k:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = n
	goto d
K:
	Fn189(m, b+88)
	a = m.M
	goto k
L:
	q = b + 168
	Q = 0
	aL = m.G0
	R = 48
	c = aL - R
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(Q)
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aM)
	Fn3039(m, c+36, c+47)
	a = m.M
	bf = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = bi
	m.G0 = c + R
	bj = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	goto k
w:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	i = P
	goto d
v:
	n = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if n == 0 {
		goto K
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[0])))
	if aI == 2 {
		goto M
	}
	Fn187(m, b+239)
	a = m.M
M:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[1])))
	if aH != aK {
		goto L
	}
	Fn193(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if z == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
x:
	Fn612(m, b+40)
	a = m.M
	goto f
G:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	r = *(*int32)(unsafe.Add(a, uint32(b)+164))
	s = m.Env.PyObject_CallOneArg(m, aS, r)
	a = m.M
	if s != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
		ak = 0
		goto h
	}
	t = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if t == 0 {
		goto N
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[0])))
	if aV == 2 {
		goto O
	}
	Fn187(m, b+239)
	a = m.M
O:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[1])))
	if aU == aX {
		goto F
	}
	u = b + 128
	af = 0
	aY = m.G0
	ag = 48
	d = aY - ag
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(af)
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aZ)
	Fn3039(m, d+36, d+47)
	a = m.M
	bv = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = by
	m.G0 = d + ag
P:
	v = b + 128
	bz = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	ak = 1
	goto h
N:
	Fn189(m, b+128)
	a = m.M
	goto P
E:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 0 {
		goto Q
	}
	H = 1
l:
	I = m.Env.Malloc(m, int32(72))
	a = m.M
	if I == 0 {
		goto B
	}
	Fn2183(m, b, l2)
	a = m.M
	an = b + 160
	Fn2184(m, an, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = -1
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = -2147483613
	base.MemoryCopy(m, I, an, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if a8 == ao {
		goto a
	}
	if G == 0 {
		goto R
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if ap == 0 {
		goto S
	}
	m.T0[ap].(func(*base.Module, int32))(m, G)
	a = m.M
S:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ba == 0 {
		goto a
	}
	m.Env.Free(m, G)
	a = m.M
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	goto a
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.Env.Malloc(m, j)
	a = m.M
	if w == 0 {
		goto C
	}
	if j == 0 {
		H = w
		goto l
	}
	base.MemoryCopy(m, w, a9, j)
	H = w
	goto l
R:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[10])))
	if !(0 < bc) {
		Fn224(m, k)
		a = m.M
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
}
func Fn2181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var X, aG, b, v, Y, J, Z, aa, o, aH, aI, f, aJ, aK, aL, aM int32
	var d, w, aN, aO, aP, aQ, aR, x, ab, aS, ac, c, aT, aU, k, ad int32
	var aV, aW, aX, aY, ae, aZ, l, af, a0, ag, ah, ai, aj, a1, a2, e int32
	var ak, al, p, y, j, a3, n, K, am, a4, q, a5, a6, an, ao, g int32
	var h, i, ap, a7, a8, a9, ba, aq, bb, bc, ar, as, r, z, A, bd int32
	var be, L, N, O, at, au, P, av, aw, s, Q, ax, ay, t, B, az int32
	var aA, bf, aB, u, R, bg, aC, aD, aE, bh, S, aF, C, D, E, F int32
	var G, bi, bj int32
	var T, U, V, bk, W, H, I float64
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, bW, bX int64
	X = 0
	T = float64(0)
	aG = m.G0
	b = aG - 240
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v < X {
		goto o
	}
	Y = 3
p:
	switch Y + -2 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	case 3:
		goto s
	}
	J = m.Env.Malloc(m, int32(72))
	a = m.M
	if J == 0 {
		goto t
	}
	Z = b + 16
	Fn2183(m, Z, l2)
	a = m.M
	aa = b + 144
	Fn2184(m, aa, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = -1
	o = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bp
	base.MemoryCopy(m, J, aa, int32(72))
	S = J
g:
	aF = 1
	C = 0
	D = S
	E = aF
	F = aF
	G = X
	H = T
	I = T
c:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+11))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+33)) = bj
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = H
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
u:
	m.G0 = b + 240
	return
d:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch bg {
	default:
	case 1:
		goto v
	case 2:
		goto w
	}
h:
	if u != 0 {
		aE = R
		goto x
	}
	aD = m.Env.PyComplex_FromDoubles(m, W, float64(0))
	a = m.M
	if aD == 0 {
		goto y
	}
	aE = aD
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aE
	goto u
e:
	u = 1
	R = B
	W = T
	goto d
z:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aB = m.G1
	Fn217(m, aB+211340, 81, aB+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn193(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bf = m.G1
	Fn167(m, bf+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto e
r:
	if l1&1 != 0 {
		goto E
	}
	bk = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	u = 0
	R = v
	W = bk
	goto d
q:
	if l1&1 != 0 {
		goto F
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	u = 0
	R = v
	W = base.F64_convert_i64_s(bN)
	goto d
s:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	f = m.Env.PyUnicode_FromStringAndSize(m, aH, aI)
	a = m.M
	if f == 0 {
		goto D
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[89])))
	if aK == 2 {
		goto G
	}
	Fn2101(m, b+239)
	a = m.M
G:
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[90])))
	d = m.Env.PyObject_CallOneArg(m, aM, f)
	a = m.M
	if d != 0 {
		goto H
	}
	w = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if w == 0 {
		goto I
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[0])))
	if aP == 2 {
		goto J
	}
	Fn187(m, b+239)
	a = m.M
J:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[1])))
	if aO == aR {
		goto C
	}
	x = b + 152
	ab = 0
	aS = m.G0
	ac = 48
	c = aS - ac
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ab)
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aT)
	Fn3039(m, c+36, c+47)
	a = m.M
	bq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = bt
	m.G0 = c + ac
	bu = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
K:
	by = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	aU = m.G9
	k = *(*int32)(unsafe.Add(a, uint32(aU)))
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ad + 1
L:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if aV == 3 {
		goto M
	}
	aW = Fn615(m, b+56)
	a = m.M
	ae = aW
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	l = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
O:
	a0 = m.Env.PyErr_GivenExceptionMatches(m, l, k)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if a0 != 0 {
		goto P
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = 1
	h = a2
	i = a1
a:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	bK = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bM
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if A == -1 {
		B = z
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+49))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+11)) = be
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	U = *(*float64)(unsafe.Add(a, uint32(b)+40))
	V = *(*float64)(unsafe.Add(a, uint32(b)+32))
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		C = A
		D = O
		E = z
		F = N
		G = L
		H = U
		I = V
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		C = A
		D = O
		E = z
		F = N
		G = L
		H = U
		I = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	C = A
	D = O
	E = z
	F = N
	G = L
	H = U
	I = V
	goto c
o:
	Y = v ^ -2147483648
	goto p
H:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = m.G24
	if ap == a7 {
		goto l
	}
	a8 = m.G24
	a9 = m.Env.PyType_IsSubtype(m, ap, a8)
	a = m.M
	if a9 != 0 {
		goto l
	}
	ba = m.G24
	aq = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < aq {
		goto Q
	}
	bb = m.G24
	*(*int32)(unsafe.Add(a, uint32(bb))) = aq + 1
Q:
	bc = m.G24
	Fn1984(m, b+16, d, bc)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as == 0 {
		goto m
	}
	goto f
I:
	Fn189(m, b+112)
	a = m.M
	goto K
M:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aX != 1 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aY != 0 {
		goto i
	}
	ae = b + 80
	goto N
P:
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto B
	}
	ak = b + 216
	Fn2183(m, ak, l2)
	a = m.M
	al = b + 144
	Fn2184(m, al, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = -1
	p = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bJ
	base.MemoryCopy(m, e, al, int32(72))
	y = 0
	j = 1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a3 == y {
		g = y
		h = e
		i = j
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto R
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if am == 0 {
		goto S
	}
	m.T0[am].(func(*base.Module, int32))(m, K)
	a = m.M
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if a4 == 0 {
		g = y
		h = e
		i = j
		goto a
	}
	m.Env.Free(m, K)
	a = m.M
	g = y
	h = e
	i = j
	goto a
R:
	q = 0
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[10])))
	if !(q < a6) {
		Fn224(m, n)
		a = m.M
		g = q
		h = e
		i = j
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		g = q
		h = e
		i = j
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		g = q
		h = e
		i = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = q
	h = e
	i = j
	goto a
m:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto f
l:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		B = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	if r == 1073741823 {
		B = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		B = d
		goto b
	}
	goto m
F:
	P = m.Env.Malloc(m, int32(72))
	a = m.M
	if P == 0 {
		goto A
	}
	av = b + 16
	Fn2183(m, av, l2)
	a = m.M
	aw = b + 144
	Fn2184(m, aw, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = -1
	s = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bS
	base.MemoryCopy(m, P, aw, int32(72))
	S = P
	goto g
E:
	Q = m.Env.Malloc(m, int32(72))
	a = m.M
	if Q == 0 {
		goto z
	}
	ax = b + 16
	Fn2183(m, ax, l2)
	a = m.M
	ay = b + 144
	Fn2184(m, ay, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = -1
	t = m.G1
	bT = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bX
	base.MemoryCopy(m, Q, ay, int32(72))
	S = Q
	goto g
n:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aC)
	goto h
v:
	if u != 0 {
		goto h
	}
	aC = 0
	goto n
w:
	aC = u
	goto n
y:
	bh = m.G1
	Fn167(m, bh+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ai, b, aj, ak, al, am, w, an, ao, ap, aq, ar, s, x, as, at int32
	var h, d, i, j, k, t, y, au, e, z, A, u, av, aw, ax, ay int32
	var az, B, aA, C, n, aB, aC, aD, aE, aF, o, D, aG, E, c, aH int32
	var p, aI, aJ, aK, aL, F, G, H, aM, aN, aO, q, aP, I, J, f int32
	var aQ, aR, v, K, aS, aT, aU, L, g, aV, aW, N, O, l, aX, aY int32
	var P, Q, R, S, aZ, a0, a1, r, a2, T, U int32
	var V, W, X, Y, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, Z, aa, ab, ac, ad, bn, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, ae, af int64
	var ag, ah, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	ai = m.G0
	b = ai - 240
	m.G0 = b
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if aj != 2 {
		goto g
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if ak != 1 {
		goto g
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	if al&1 != 0 {
		goto k
	}
g:
	am = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if am != 0 {
		goto l
	}
	w = 0
m:
	Fn777(m, b+128, l1+12, w)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if an == 0 {
		goto n
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = Y
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = X
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = W
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = V
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a6
	ao = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ao
b:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H == -1 {
		goto a
	}
	switch H {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
a:
	m.G0 = b + 240
	return
h:
	switch S {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if aQ != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	l = 1
c:
	if z == 0 {
		goto d
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[10])))
	if 0 < aY {
		goto t
	}
	Fn224(m, e)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l&base.B2i32(R != -1) == 0 {
		goto a
	}
	S = R
	goto h
u:
	Fn193(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	e = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if e == 0 {
		goto w
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if z != 0 {
		goto x
	}
	f = e
	goto i
k:
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[92])))
	if aq == 2 {
		goto y
	}
	Fn215(m, b+239)
	a = m.M
y:
	ar = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[93])))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		h = s
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[93])))
	h = at
z:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto v
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i < 1073741824 {
		goto A
	}
	j = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bb
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	t = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	bh = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bm
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = t
	y = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	if au == t {
		goto B
	}
	Fn2378(m, b+128, b+8, l2)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto a
l:
	w = l3 + 28
	goto m
A:
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
	k = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bg
	if i == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto e
B:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u + 42288
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = u + 42292
	av = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 239
	if av != 2 {
		goto C
	}
	aw = m.G1
	B = aw + 604388
D:
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	C = m.Env.PyObject_CallOneArg(m, aA, e)
	a = m.M
	if C != 0 {
		f = C
		goto i
	}
	n = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if n == 0 {
		goto E
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[0])))
	if aD == 2 {
		goto F
	}
	Fn187(m, b+239)
	a = m.M
F:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[1])))
	if aC == aF {
		goto u
	}
	o = b + 200
	D = 0
	aG = m.G0
	E = 48
	c = aG - E
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(D)
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aH)
	Fn3039(m, c+36, c+47)
	a = m.M
	bs = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = bv
	m.G0 = c + E
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	p = b + 200
	bw = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bD
	aI = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aI
H:
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[10])))
	if 0 < aL {
		goto I
	}
	Fn224(m, e)
	a = m.M
	goto b
w:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A == -1 {
		goto a
	}
	S = A
	goto h
J:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = ah
	bE = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = ag
	bF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = af
	bG = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = ae
	bH = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bH
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aJ
	goto H
C:
	ax = m.G1
	Fn453(m, b+128, ax+604384, b+96)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ay != 0 {
		goto J
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+132))
	B = az
	goto D
E:
	Fn189(m, b+200)
	a = m.M
	goto G
I:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
p:
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[10])))
	if 0 < aP {
		goto K
	}
	Fn224(m, q)
	a = m.M
	goto a
o:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aM == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.Env.Free(m, aN)
	a = m.M
	goto a
K:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
s:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1891(m, b+56, aR+8, b+52, l3)
	a = m.M
	v = 1
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch K + v {
	case 0:
		goto L
	default:
	case 4:
		L = K
		goto j
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if aT == 1 {
		L = 2
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aU == -1 {
		goto M
	}
	Fn2378(m, l0, b+56, l2)
	a = m.M
	g = 0
f:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[10])))
	if 0 < aW {
		goto N
	}
	Fn224(m, f)
	a = m.M
	l = g
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	Fn1261(m, b+56)
	a = m.M
	g = v
	goto f
L:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	g = v
	goto f
M:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	g = 1
	goto f
N:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		l = g
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		l = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = g
	goto c
t:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
r:
	a1 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[10])))
	if 0 < a2 {
		goto O
	}
	Fn224(m, r)
	a = m.M
	goto a
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aZ == 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.Env.Free(m, a0)
	a = m.M
	goto a
O:
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
}
func Fn2712(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cu, ee, cv, bb, bc, ef, eg, eh, ei, ej, ek, bd, be, c, ap, aq int32
	var J, bf, bg, bh, ar, D, as, bi, bj, bk, bl, y, at, cw, bm, el int32
	var au, em, cx, bn, cy, en, K, eo, av, bo, cz, cA, ep, bp, eq, er int32
	var es, et, cB, cC, eu, ev, ew, cD, ex, ey, ez, cE, L, bq, br, N int32
	var d, O, bs, aw, P, z, bt, bu, Q, A, E, e, bv, R, F, ax int32
	var f, S, B, ay, T, bw, cF, bx, b, by, bz, bA, cG, cH, bB, bC int32
	var bD, bE, bF, cI, cJ, eA, eB, cK, g, eC, eD, U, cL, bG, bH, az int32
	var cM, bI, cN, cO, aA, bJ, cP, cQ, cR, eE, bK, cS, cT, bL, cU, eF int32
	var eG, cV, h, eH, eI, eJ, eK, cW, i, eL, eM, eN, eO, cX, j, eP int32
	var eQ, cY, bM, bN, bO, cZ, bP, eR, eS, c0, k, eT, eU, aB, V, W int32
	var bQ, bR, aC, c1, bS, c2, c3, aD, bT, c4, c5, eV, bU, c6, c7, bV int32
	var c8, eW, eX, c9, l, eY, eZ, e0, e1, da, n, e2, e3, e4, e5, db int32
	var o, e6, e7, aE, bW, e8, e9, dc, p, fa, fb, X, dd, aF, de, df int32
	var bX, dg, aG, bY, Y, bZ, dh, di, b0, dj, dk, dl, b1, aH, b2, aI int32
	var dm, b3, b4, b5, b6, dn, do, aJ, dp, b7, dq, dr, aK, b8, ds, dt int32
	var du, fc, b9, dv, dw, ca, dx, fd, fe, dy, q, ff, fg, fh, fi, dz int32
	var r, fj, fk, fl, fm, dA, s, fn, fo, cb, cc, cd, fp, fq, dB, t int32
	var fr, fs, dC, Z, aL, aM, aa, C, ab, aN, aO, ac, G, aP, aQ, ad int32
	var H, ae, I, aR, af, ce, aS, cf, aT, aU, cg, ch, ci, cj, ck, dD int32
	var ag, cl, cm, aV, dE, cn, dF, dG, aW, co, dH, dI, dJ, ft, cp, dK int32
	var dL, cq, dM, fu, fv, dN, u, fw, fx, fy, fz, dO, v, fA, fB, fC int32
	var fD, dP, w, fE, fF, dQ, cr, cs, dR, ah, ai, aj, ak, aX, aY, al int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, dS, ct, am, an int32
	var ao, fG, fH, fI, dT, fJ, dU, dV, fK, fL, dW, x, fM, fN int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int64
	var ed int64
	cu = 0
	ee = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	cv = ee & 31
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bb == cu {
		ct = l0
		am = l1
		an = l2
		ao = cv
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ej = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bd = l0
	be = l1
	c = l2
	ap = cv
	aq = bb
	J = bc
	bf = bc + bb*20
	bg = l2 + 65
	bh = l1 + 72
	ar = l2 + 64
	D = ef
	as = eg
	bi = eh
	bj = ei
	bk = ej
	bl = ek
	y = 0
	at = bc
	cw = cu
s:
	if y == aq {
		goto t
	}
	bm = y << (uint(ap) % 32)
	el = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if el == 0 {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(J+y*20)+8))
	em = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cx = int32(uint32(bm) >> (uint(em) % 32))
	if uint32(cx) < 2 {
		goto v
	}
	if au == 0 {
		goto w
	}
	bn = cx + -2
	cy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(cy) <= uint32(bn) {
		goto x
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = en + bn*12
	eo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	av = au
	bo = eo + 4
y:
	if uint32(D) <= uint32(av) {
		cC = av
		goto k
	}
	cz = as + av<<3
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(cz)))
	bp = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(K)))
	if bp != eq {
		goto z
	}
	Fn2653(m, K)
	a = m.M
z:
	er = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(er+bp<<2))) = ep
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bo
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bp + 1
	if cA != 0 {
		av = cA
		bo = bo + 4
		goto y
	}
u:
	cD = *(*int32)(unsafe.Add(a, uint32(J+y*20)))
	if cD != 0 {
		goto A
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bX = bd
	dg = be
	aG = c
	bY = ap
	Y = aq
	bZ = J
	dh = bf
	di = bg
	b0 = bh
	dj = ar
	dk = D
	dl = as
	b1 = bi
	aH = bj
	b2 = bk
	aI = bl
	dm = y
	b3 = at
	b4 = bm
	b5 = ex
	b6 = 0
	dn = 1
B:
	do = 0
	if bX != 0 {
		cb = do
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	if aJ == 0 {
		cb = do
		goto b
	}
	if uint32(Y) <= uint32(aJ) {
		dx = aJ
		goto C
	}
	dp = aJ
D:
	b7 = bZ + dp*20
	dq = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if dq != 0 {
		goto E
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b7)))
	if dr == 0 {
		goto c
	}
	aK = dr
F:
	if uint32(aI) <= uint32(aK) {
		goto G
	}
	b8 = b2 + aK*9
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	dt = b6 & 255
	if uint32(dt) <= uint32(ds) {
		goto H
	}
	du = *(*int32)(unsafe.Add(a, uint32(b8)+5))
	if du != 0 {
		aK = du
		goto F
	}
c:
	ca = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	if uint32(ca) < uint32(Y) {
		dp = ca
		goto D
	}
	dx = ca
C:
	fd = m.G1
	fe = m.G0
	dy = 32
	q = fe - dy
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dx
	ff = m.G2
	d6 = base.I64_extend_i32_u(ff+dy) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = d6 | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = d6 | base.I64_extend_i32_u(q+12)
	fg = m.G1
	Fn217(m, fg+1375, q+16, fd+531560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fK = m.G1
	fL = m.G0
	dW = 32
	x = fL - dW
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = dV
	fM = m.G2
	ed = base.I64_extend_i32_u(fM+dW) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = ed | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = ed | base.I64_extend_i32_u(x+12)
	fN = m.G1
	Fn217(m, fN+1375, x+16, fK+519028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fG = *(*int32)(unsafe.Add(a, uint32(am)+336))
	*(*int32)(unsafe.Add(a, uint32(an)+328)) = fG << (uint(ao) % 32)
	fH = *(*int32)(unsafe.Add(a, uint32(am)+340))
	*(*int32)(unsafe.Add(a, uint32(an)+332)) = fH << (uint(ao) % 32)
	fI = *(*int32)(unsafe.Add(a, uint32(am)+348))
	if ct != 0 {
		goto I
	}
	dT = 0
J:
	*(*int32)(unsafe.Add(a, uint32(an)+340)) = dT
	fJ = *(*int32)(unsafe.Add(a, uint32(am)+344))
	if ct != 0 {
		goto K
	}
	dU = fJ << (uint(ao) % 32)
L:
	*(*int32)(unsafe.Add(a, uint32(an)+336)) = dU
	return
M:
	ct = ah
	am = ai
	an = aj
	ao = ak
	goto j
t:
	ev = m.G1
	ew = m.G1
	Fn296(m, ew+76355, 43, ev+519352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eu = m.G1
	Fn234(m, cC, D, eu+519124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cB = m.G1
	Fn217(m, cB+68596, 73, cB+518756)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if uint32(D) <= uint32(au) {
		cC = au
		goto k
	}
	et = m.G1
	Fn234(m, bn, cy, et+518772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	es = m.G1
	Fn247(m, es+518788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	dS = a9 + 20
	if dS != al {
		bd = ah
		be = ai
		c = aj
		ap = ak
		aq = aX
		J = aY
		bf = al
		bg = aZ
		bh = a0
		ar = a1
		D = a2
		as = a3
		bi = a4
		bj = a5
		bk = a6
		bl = a7
		y = a8 + 1
		at = dS
		cw = ba
		goto s
	}
	goto M
m:
	if aS == 256 {
		ah = Z
		ai = aL
		aj = aM
		ak = aa
		aX = C
		aY = ab
		al = aN
		aZ = aO
		a0 = ac
		a1 = G
		a2 = aP
		a3 = aQ
		a4 = ad
		a5 = H
		a6 = ae
		a7 = I
		a8 = aR
		a9 = af
		ba = aU
		goto a
	}
	if Z == 0 {
		goto N
	}
	cg = aS
	ch = aU
O:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(G+cg))))
	if ch&255 == ci {
		ck = ch
		goto P
	}
	cj = ce + ci
	if uint32(aT) <= uint32(cj) {
		dV = cj
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(cf+cj<<2))) = 0
	ck = ci
P:
	dD = cg + 1
	if dD != 256 {
		cg = dD
		ch = ck
		goto O
	}
	ah = Z
	ai = aL
	aj = aM
	ak = aa
	aX = C
	aY = ab
	al = aN
	aZ = aO
	a0 = ac
	a1 = G
	a2 = aP
	a3 = aQ
	a4 = ad
	a5 = H
	a6 = ae
	a7 = I
	a8 = aR
	a9 = af
	ba = ck
	goto a
A:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cE = 0
	L = bd
	bq = be
	br = c
	N = ap
	d = aq
	O = J
	bs = bf
	aw = bg
	P = bh
	z = ar
	bt = D
	bu = as
	Q = bi
	A = bj
	E = bk
	e = bl
	bv = y
	R = at
	F = bm
	ax = cD
	f = cE
	S = ey
	B = ez
	ay = cE
	T = cw
Q:
	if uint32(e) <= uint32(ax) {
		goto R
	}
	bw = E + ax*9
	cF = *(*int32)(unsafe.Add(a, uint32(bw)+5))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+1))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if uint32(f) < uint32(b) {
		goto S
	}
	aB = ay
	V = f
	W = T
d:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(z+b))))
	if aB&1 == 0 {
		goto T
	}
	if W&255 == bQ {
		X = W
		goto n
	}
T:
	if bx != 1 {
		goto U
	}
	bR = 0
V:
	if L != 0 {
		aE = bR
		goto e
	}
	if bx != 1 {
		aE = bR
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aC != 0 {
		goto W
	}
	aE = 0
e:
	bW = F + bQ
	if uint32(bW) < uint32(B) {
		goto X
	}
	e8 = m.G1
	e9 = m.G0
	dc = 32
	p = e9 - dc
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bW
	fa = m.G2
	d5 = base.I64_extend_i32_u(fa+dc) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = d5 | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = d5 | base.I64_extend_i32_u(p+12)
	fb = m.G1
	Fn217(m, fb+1375, p+16, e8+519028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if 255 < uint32(aF) {
		ah = L
		ai = bq
		aj = br
		ak = N
		aX = d
		aY = O
		al = bs
		aZ = aw
		a0 = P
		a1 = z
		a2 = bt
		a3 = bu
		a4 = Q
		a5 = A
		a6 = E
		a7 = e
		a8 = bv
		a9 = R
		ba = X
		goto a
	}
	de = V + 2
	df = int32(*(*uint8)(unsafe.Add(a, uint32(z+aF))))
	if X&255 == df {
		Z = L
		aL = bq
		aM = br
		aa = N
		C = d
		ab = O
		aN = bs
		aO = aw
		ac = P
		G = z
		aP = bt
		aQ = bu
		ad = Q
		H = A
		ae = E
		I = e
		aR = bv
		af = R
		ce = F
		aS = de
		cf = S
		aT = B
		aU = X
		goto m
	}
	bX = L
	dg = bq
	aG = br
	bY = N
	Y = d
	bZ = O
	dh = bs
	di = aw
	b0 = P
	dj = z
	dk = bt
	dl = bu
	b1 = Q
	aH = A
	b2 = E
	aI = e
	dm = bv
	b3 = R
	b4 = F
	b5 = df
	b6 = aF
	dn = de
	goto B
f:
	eR = m.G1
	eS = m.G0
	c0 = 32
	k = eS - c0
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bP
	eT = m.G2
	d1 = base.I64_extend_i32_u(eT+c0) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = d1 | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = d1 | base.I64_extend_i32_u(k+12)
	eU = m.G1
	Fn217(m, eU+1375, k+16, eR+519028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	U = f
	cL = ay
	bG = T
aa:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(z+U))))
	if cL&1 == 0 {
		goto ab
	}
	if bG&255 == bH {
		bN = bG
		goto ac
	}
ab:
	az = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if az != 0 {
		goto ad
	}
	cY = 0
ae:
	bM = F + bH
	if uint32(B) <= uint32(bM) {
		bP = bM
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(S+bM<<2))) = cY << (uint(N) % 32)
	bN = bH
ac:
	bO = 1
	cZ = U + bO
	if cZ != b {
		U = cZ
		cL = bO
		bG = bN
		goto aa
	}
	aB = bO
	V = b
	W = bN
	goto d
R:
	eA = m.G1
	eB = m.G0
	cK = 32
	g = eB - cK
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ax
	eC = m.G2
	dX = base.I64_extend_i32_u(eC+cK) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dX | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dX | base.I64_extend_i32_u(g+12)
	eD = m.G1
	Fn217(m, eD+1375, g+16, eA+531592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	if L == 0 {
		goto Z
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(z+f))))
	if ay&base.B2i32(T&255 == by) != 0 {
		bA = T
		goto af
	}
	bz = F + by
	if uint32(B) <= uint32(bz) {
		bP = bz
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(S+bz<<2))) = 0
	bA = by
af:
	cG = 1
	if f+cG == b {
		aB = cG
		V = b
		W = bA
		goto d
	}
	cH = f ^ -1 + b
	bB = aw + f
	bC = bA
ag:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if bC&255 == bD {
		bF = bC
		goto ah
	}
	bE = F + bD
	if uint32(B) <= uint32(bE) {
		bP = bE
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(S+bE<<2))) = 0
	bF = bD
ah:
	cI = 1
	cJ = cH + -1
	if cJ != 0 {
		cH = cJ
		bB = bB + cI
		bC = bF
		goto ag
	}
	aB = cI
	V = b
	W = bF
	goto d
ad:
	if uint32(d) <= uint32(az) {
		cU = az
		goto ai
	}
	cM = az
aj:
	bI = O + cM*20
	cN = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if cN != 0 {
		goto ak
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bI)))
	if cO == 0 {
		goto g
	}
	aA = cO
al:
	if uint32(e) <= uint32(aA) {
		goto am
	}
	bJ = E + aA*9
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	cQ = U & 255
	if uint32(cQ) <= uint32(cP) {
		goto an
	}
	cR = *(*int32)(unsafe.Add(a, uint32(bJ)+5))
	if cR != 0 {
		aA = cR
		goto al
	}
g:
	bL = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	if uint32(bL) < uint32(d) {
		cM = bL
		goto aj
	}
	cU = bL
ai:
	eF = m.G1
	eG = m.G0
	cV = 32
	h = eG - cV
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cU
	eH = m.G2
	dY = base.I64_extend_i32_u(eH+cV) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dY | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dY | base.I64_extend_i32_u(h+12)
	eI = m.G1
	Fn217(m, eI+1375, h+16, eF+531560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	eN = m.G1
	eO = m.G0
	cX = 32
	j = eO - cX
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bK
	eP = m.G2
	d0 = base.I64_extend_i32_u(eP+cX) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = d0 | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = d0 | base.I64_extend_i32_u(j+12)
	eQ = m.G1
	Fn217(m, eQ+1375, j+16, eN+531576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	eJ = m.G1
	eK = m.G0
	cW = 32
	i = eK - cW
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aA
	eL = m.G2
	dZ = base.I64_extend_i32_u(eL+cW) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dZ | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dZ | base.I64_extend_i32_u(i+12)
	eM = m.G1
	Fn217(m, eM+1375, i+16, eJ+531592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if cT != 1 {
		cY = cT
		goto ae
	}
	goto g
ak:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(P+U))))
	bK = cN + eE
	if uint32(A) <= uint32(bK) {
		goto ao
	}
	cS = Q + bK<<2
	goto o
an:
	if cP != cQ {
		goto g
	}
	cS = bJ + 1
	goto o
n:
	dd = 1
	aF = V + dd
	if cF != 0 {
		ax = cF
		f = aF
		ay = dd
		T = X
		goto Q
	}
	goto Y
U:
	bR = bx
	goto V
W:
	if uint32(d) <= uint32(aC) {
		c8 = aC
		goto ap
	}
	c1 = aC
aq:
	bS = O + c1*20
	c2 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if c2 != 0 {
		goto ar
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if c3 == 0 {
		goto h
	}
	aD = c3
as:
	if uint32(e) <= uint32(aD) {
		goto at
	}
	bT = E + aD*9
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if uint32(b) <= uint32(c4) {
		goto au
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bT)+5))
	if c5 != 0 {
		aD = c5
		goto as
	}
h:
	bV = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if uint32(bV) < uint32(d) {
		c1 = bV
		goto aq
	}
	c8 = bV
ap:
	eW = m.G1
	eX = m.G0
	c9 = 32
	l = eX - c9
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c8
	eY = m.G2
	d2 = base.I64_extend_i32_u(eY+c9) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = d2 | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = d2 | base.I64_extend_i32_u(l+12)
	eZ = m.G1
	Fn217(m, eZ+1375, l+16, eW+531560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	e4 = m.G1
	e5 = m.G0
	db = 32
	o = e5 - db
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bU
	e6 = m.G2
	d4 = base.I64_extend_i32_u(e6+db) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = d4 | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = d4 | base.I64_extend_i32_u(o+12)
	e7 = m.G1
	Fn217(m, e7+1375, o+16, e4+531576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	e0 = m.G1
	e1 = m.G0
	da = 32
	n = e1 - da
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aD
	e2 = m.G2
	d3 = base.I64_extend_i32_u(e2+da) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = d3 | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = d3 | base.I64_extend_i32_u(n+12)
	e3 = m.G1
	Fn217(m, e3+1375, n+16, e0+531592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if c7 != 1 {
		aE = c7
		goto e
	}
	goto h
ar:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(P+b))))
	bU = c2 + eV
	if uint32(A) <= uint32(bU) {
		goto av
	}
	c6 = Q + bU<<2
	goto p
au:
	if b != c4 {
		goto h
	}
	c6 = bT + 1
	goto p
X:
	*(*int32)(unsafe.Add(a, uint32(S+bW<<2))) = aE << (uint(N) % 32)
	X = bQ
	goto n
b:
	cc = b4 + b5&255
	cd = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if uint32(cc) < uint32(cd) {
		goto aw
	}
	fp = m.G1
	fq = m.G0
	dB = 32
	t = fq - dB
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cc
	fr = m.G2
	d9 = base.I64_extend_i32_u(fr+dB) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = d9 | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = d9 | base.I64_extend_i32_u(t+12)
	fs = m.G1
	Fn217(m, fs+1375, t+16, fp+519028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	fl = m.G1
	fm = m.G0
	dA = 32
	s = fm - dA
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b9
	fn = m.G2
	d8 = base.I64_extend_i32_u(fn+dA) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = d8 | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = d8 | base.I64_extend_i32_u(s+12)
	fo = m.G1
	Fn217(m, fo+1375, s+16, fl+531576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	fh = m.G1
	fi = m.G0
	dz = 32
	r = fi - dz
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aK
	fj = m.G2
	d7 = base.I64_extend_i32_u(fj+dz) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = d7 | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = d7 | base.I64_extend_i32_u(r+12)
	fk = m.G1
	Fn217(m, fk+1375, r+16, fh+531592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if dw != 1 {
		cb = dw
		goto b
	}
	goto c
E:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(b0+b6))))
	b9 = dq + fc
	if uint32(aH) <= uint32(b9) {
		goto ax
	}
	dv = b1 + b9<<2
	goto q
H:
	if ds != dt {
		goto c
	}
	dv = b8 + 1
	goto q
aw:
	dC = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(dC+cc<<2))) = cb << (uint(bY) % 32)
	Z = bX
	aL = dg
	aM = aG
	aa = bY
	C = Y
	ab = bZ
	aN = dh
	aO = di
	ac = b0
	G = dj
	aP = dk
	aQ = dl
	ad = b1
	H = aH
	ae = b2
	I = aI
	aR = dm
	af = b3
	ce = b4
	aS = dn
	cf = dC
	aT = cd
	aU = b5
	goto m
N:
	ag = aS
	cl = aU
ay:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(G+ag))))
	if cl&255 == cm {
		cs = cl
		goto az
	}
	aV = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if aV != 0 {
		goto aA
	}
	dQ = 0
aB:
	cr = ce + cm
	if uint32(aT) <= uint32(cr) {
		dV = cr
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(cf+cr<<2))) = dQ << (uint(aa) % 32)
	cs = cm
az:
	dR = ag + 1
	if dR != 256 {
		ag = dR
		cl = cs
		goto ay
	}
	ah = Z
	ai = aL
	aj = aM
	ak = aa
	aX = C
	aY = ab
	al = aN
	aZ = aO
	a0 = ac
	a1 = G
	a2 = aP
	a3 = aQ
	a4 = ad
	a5 = H
	a6 = ae
	a7 = I
	a8 = aR
	a9 = af
	ba = cs
	goto a
aA:
	if uint32(C) <= uint32(aV) {
		dM = aV
		goto aC
	}
	dE = aV
aD:
	cn = ab + dE*20
	dF = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if dF != 0 {
		goto aE
	}
	dG = *(*int32)(unsafe.Add(a, uint32(cn)))
	if dG == 0 {
		goto i
	}
	aW = dG
aF:
	if uint32(I) <= uint32(aW) {
		goto aG
	}
	co = ae + aW*9
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	dI = ag & 255
	if uint32(dI) <= uint32(dH) {
		goto aH
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(co)+5))
	if dJ != 0 {
		aW = dJ
		goto aF
	}
i:
	cq = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	if uint32(cq) < uint32(C) {
		dE = cq
		goto aD
	}
	dM = cq
aC:
	fu = m.G1
	fv = m.G0
	dN = 32
	u = fv - dN
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = dM
	fw = m.G2
	ea = base.I64_extend_i32_u(fw+dN) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = ea | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = ea | base.I64_extend_i32_u(u+12)
	fx = m.G1
	Fn217(m, fx+1375, u+16, fu+531560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	fC = m.G1
	fD = m.G0
	dP = 32
	w = fD - dP
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cp
	fE = m.G2
	ec = base.I64_extend_i32_u(fE+dP) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = ec | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = ec | base.I64_extend_i32_u(w+12)
	fF = m.G1
	Fn217(m, fF+1375, w+16, fC+531576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	fy = m.G1
	fz = m.G0
	dO = 32
	v = fz - dO
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aW
	fA = m.G2
	eb = base.I64_extend_i32_u(fA+dO) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = eb | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = eb | base.I64_extend_i32_u(v+12)
	fB = m.G1
	Fn217(m, fB+1375, v+16, fy+531592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	if dL != 1 {
		dQ = dL
		goto aB
	}
	goto i
aE:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(ac+ag))))
	cp = dF + ft
	if uint32(H) <= uint32(cp) {
		goto aI
	}
	dK = ad + cp<<2
	goto r
aH:
	if dH != dI {
		goto i
	}
	dK = co + 1
	goto r
I:
	dT = fI << (uint(ao) % 32)
	goto J
K:
	dU = 0
	goto L
}
func Fn2939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, E, F, G, s, H, g, h, t, I, J, K, L, u, ao int32
	var ap, aq, ar, as, N, at, l, v, n, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, i, w, O, aE, aF, aG, P, Q, o, R, aH, S, c int32
	var aI, x, p, T, aJ, aK, aL, U, aM, aN, aO, aP, aQ, j, y, V int32
	var aR, aS, aT, W, X, Y, aU, aV, aW, aX, z, aY, d, Z, aa, aZ int32
	var a0, A, a1, e, ab, ac, a2, B, ad, ae, q, a3, a4, a5, a6, a7 int32
	var k, C, af, a8, a9, ba, ag, ah, bb, D, bc, f, ai, aj, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, r, bn, bo, bp, bq, br, ak int64
	var al, bs, bt, bu, bv, bw, bx, by, am int64
	an = m.G0
	b = an - 160
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn2898(m, b+44, E, F, G, l2, l3)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if t == -1 {
		goto j
	}
	if uint32((l2+-48)&255) < 10 {
		goto e
	}
	I = l2 & 255
	switch I + -73 {
	case 0, 5:
		goto e
	case 1, 2, 3, 4:
		goto k
	default:
	}
	if I == 45 {
		goto e
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11
	switch t + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
a:
	m.G0 = b + 160
	return
n:
	D = m.G1
	bc = m.G0
	f = bc - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(f))) = D + 461977
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D + 524500
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 159
	ai = m.G2
	am = 32
	aj = 8
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(ai+28)<<(uint(am)%64) | base.I64_extend_i32_u(f+aj)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(ai+aj)<<(uint(am)%64) | base.I64_extend_i32_u(f)
	bd = m.G1
	Fn217(m, bd+3518, f+16, D+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if v != 0 {
		goto o
	}
	q = b + 72
	bt = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4294967296
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4 + 524476
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 144
	a5 = Fn438(m, b+104, b)
	a = m.M
	if a5 != 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a6
	bx = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bx
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a7 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+128))
	C = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if C == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if af == 0 {
		goto q
	}
	m.T0[af].(func(*base.Module, int32))(m, C)
	a = m.M
q:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a8 == 0 {
		goto b
	}
	m.Env.Free(m, C)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	by = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = by
	bb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a3
	goto a
r:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bs
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	goto a
s:
	A = m.G1
	a1 = m.G0
	e = a1 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 461977
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A + 524500
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 159
	ab = m.G2
	al = 32
	ac = 8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(ab+28)<<(uint(al)%64) | base.I64_extend_i32_u(e+ac)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(ab+ac)<<(uint(al)%64) | base.I64_extend_i32_u(e)
	a2 = m.G1
	Fn217(m, a2+3518, e+16, A+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn189(m, b+72)
	a = m.M
	goto f
u:
	a0 = m.G1
	Fn167(m, a0+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	z = m.G1
	aY = m.G0
	d = aY - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z + 524500
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 159
	Z = m.G2
	ak = 32
	aa = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(Z+28)<<(uint(ak)%64) | base.I64_extend_i32_u(d+aa)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(Z+aa)<<(uint(ak)%64) | base.I64_extend_i32_u(d)
	aZ = m.G1
	Fn217(m, aZ+3518, d+16, z+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aW = m.G1
	aX = m.G1
	Fn296(m, aX+76355, 43, aW+524460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	Y = b + 57
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(aU)
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(aV)
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	if uint32(g) < uint32(h) {
		goto i
	}
	if uint32(F) < uint32(g) {
		goto i
	}
	J = g - h
	K = E + h
	if H&1 != 0 {
		goto w
	}
	L = 7
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 203044
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u + 203051
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 159
	if ao != 2 {
		goto x
	}
	ap = m.G1
	N = ap + 604856
y:
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	l = m.Env.PyUnicode_FromStringAndSize(m, K, J)
	a = m.M
	if l == 0 {
		goto u
	}
	v = m.Env.PyObject_CallOneArg(m, at, l)
	a = m.M
	if v != 0 {
		goto f
	}
	n = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if n == 0 {
		goto t
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[0])))
	if aw == 2 {
		goto z
	}
	Fn187(m, b+159)
	a = m.M
z:
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[1])))
	if av != ay {
		goto A
	}
	Fn193(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2890(m, b+104, K, J, 0, l2, l3)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == -3 {
		goto r
	}
	switch p + 2 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Fn459(m, b+104, b)
	a = m.M
	if p == 0 {
		goto D
	}
	m.Env.Free(m, x)
	a = m.M
D:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aK != 0 {
		goto E
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	B = aL
	goto g
A:
	o = b + 72
	R = 0
	aH = m.G0
	S = 48
	c = aH - S
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(R)
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aI)
	Fn3039(m, c+36, c+47)
	a = m.M
	bj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = bm
	m.G0 = c + S
	goto f
F:
	be = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4294967296
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA + 524476
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 144
	aB = Fn438(m, b, b+104)
	a = m.M
	if aB != 0 {
		goto v
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+148))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aD == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if w == 0 {
		goto G
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O == 0 {
		goto H
	}
	m.T0[O].(func(*base.Module, int32))(m, w)
	a = m.M
H:
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aE == 0 {
		goto c
	}
	m.Env.Free(m, w)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
x:
	aq = m.G1
	Fn2874(m, b+104, aq+604852, b)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ar != 0 {
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = as
	goto y
G:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[10])))
	if !(0 < aG) {
		Fn224(m, i)
		a = m.M
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
E:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4294967296
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN + 524476
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 144
	aO = Fn438(m, b, b+104)
	a = m.M
	if aO != 0 {
		goto s
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+148))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aQ == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y == 0 {
		goto I
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if V == 0 {
		goto J
	}
	m.T0[V].(func(*base.Module, int32))(m, y)
	a = m.M
J:
	aR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aR == 0 {
		goto d
	}
	m.Env.Free(m, y)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
C:
	U = m.Env.PyLong_FromLongLong(m, r)
	a = m.M
	if U != 0 {
		B = U
		goto g
	}
	aM = m.G1
	Fn167(m, aM+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	T = m.Env.PyFloat_FromDouble(m, base.F64_reinterpret_i64(r))
	a = m.M
	if T != 0 {
		B = T
		goto g
	}
	aJ = m.G1
	Fn167(m, aJ+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[10])))
	if !(0 < aT) {
		Fn224(m, j)
		a = m.M
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto d
m:
	if h == 0 {
		goto a
	}
	m.Env.Free(m, g)
	a = m.M
	goto a
l:
	if h == 0 {
		goto a
	}
	m.Env.Free(m, g)
	a = m.M
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	goto a
p:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[10])))
	if !(0 < ba) {
		Fn224(m, k)
		a = m.M
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn3208(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, bD, b, V, C, n, W, u, o, X, v, w, e, aP, D, E int32
	var p, aQ, bE, bF, bG, bH, bI, h, aR, bJ, Y, Z, aa, ab, ac, bK int32
	var ad, aS, bL, aT, ae, g, c, aU, F, G, aV, aW, H, f, aX, bM int32
	var I, aY, af, bN, J, ag, q, ah, aZ, bO, bP, bQ, bR, bS, i, a0 int32
	var bT, ai, aj, ak, al, am, bU, bV, bW, bX, bY, K, L, N, O, bZ int32
	var an, b0, a1, a2, a3, a4, a5, ao, a6, b1, a7, b2, ap, aq, b3, ar int32
	var r, d, x, b4, b5, b6, b7, b8, b9, ca, cb, as, a8, a9, cc, ba int32
	var cd, bb, bc, bd, be, bf, at, au, bg, ce, cf, av, bh, bi, bj, aw int32
	var ax, ay, P, az, Q, aA, aB, cg, ch, j, aC, bk, ci, bl, aD, cj int32
	var ck, cl, cm, cn, s, co, cp, bm, bn, bo, bp, k, y, z, cq, bq int32
	var aE, br, R, A, aF, aG, S, B, cr, cs, aH, ct, bs, bt, cu, cv int32
	var aI, bu, aJ, aK, T, cw, cx, l, aL, bv, cy, bw, aM, cz, cA, cB int32
	var cC, cD, aN, U, bx, cE, cF, by, bz, bA, bB, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, bC, aO, cY int64
	var cZ, c0, c1, c2 int64
	t = 0
	bD = m.G0
	b = bD - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = b + 12
	n = l2
	W = 4
	u = t
	o = t
	X = t
	v = t
	w = t
h:
	e = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	switch aP {
	default:
		p = o
		aQ = X
	case 7:
		D = 88
		goto a
	case 8:
		goto v
	case 9:
		goto w
	case 10, 11:
		goto x
	}
y:
	switch aP + -7 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	default:
		k = p
		y = v
		z = w
	}
b:
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(cq) < 7 {
		bq = k
		goto E
	}
	if k == 0 {
		goto F
	}
	bq = k + -1
E:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aE == 0 {
		goto G
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = aE
	A = bq
	aF = aE * 20
H:
	aG = br + aF
	S = *(*int32)(unsafe.Add(a, uint32(aG+-4)))
	B = aG + -20
	cr = *(*int32)(unsafe.Add(a, uint32(B)))
	cs = *(*int32)(unsafe.Add(a, uint32(aG+-16)))
	switch cs {
	default:
	case 2:
		goto I
	case 3:
		goto J
	}
i:
	ct = *(*int32)(unsafe.Add(a, uint32(cr)))
	if uint32(ct) < 7 {
		bs = A
		goto K
	}
	if A == 0 {
		goto L
	}
	bs = A + -1
K:
	bt = R + -1
	if bt != 0 {
		R = bt
		A = bs
		aF = aF + -20
		goto H
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
j:
	cH = *(*int32)(unsafe.Add(a, uint32(b)))
	if cH == 0 {
		goto M
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.Env.Free(m, cI)
	a = m.M
M:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cJ == 0 {
		goto N
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, cK)
	a = m.M
N:
	m.G0 = b + 160
	return
k:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+108))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = by
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bA
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bB
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cZ
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = c2
	goto j
F:
	cE = m.G1
	cF = m.G1
	Fn296(m, cF+76355, 43, cE+594612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cw = *(*int32)(unsafe.Add(a, uint32(b)))
	if u != cw {
		aN = W
		goto l
	}
	cx = m.G0
	l = cx - 16
	m.G0 = l
	aL = 4
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = bv << 1
	if uint32(aL) < uint32(bw) {
		goto O
	}
	aM = aL
P:
	Fn3691(m, l+aL, bv, cy, aM, 4, 20)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cz != 1 {
		goto Q
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, cA, cB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aJ = aI
	aK = bu
	T = aI
	aO = bC
	goto c
C:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bo == 0 {
		k = p
		y = v
		z = w
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = bp
	bu = 3
	bC = base.I64_extend_i32_u(bo+-1)<<32 | base.I64_extend_i32_u(bp+8)
	goto m
D:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bm == 0 {
		k = p
		y = v
		z = w
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = bn
	bu = 2
	bC = base.I64_extend_i32_u(bm+-1)<<32 | base.I64_extend_i32_u(bn+8)
	goto m
A:
	cp = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aJ = e
	aK = 0
	T = cp
	aO = 0
	goto c
B:
	co = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aJ = e
	aK = 1
	T = co
	aO = 0
	goto c
R:
	Fn194(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	bL = base.B2i32(aS == -1)
	if aS == -1 {
		goto S
	}
	aT = 0
T:
	ae = bL
	g = p
	c = e + aT
	aU = aQ
	F = v
	G = w
n:
	aV = ae & 1
	if aV == 0 {
		goto U
	}
	if g == -1 {
		goto V
	}
	aW = g + 1
	H = *(*int32)(unsafe.Add(a, uint32(V)+96))
	if uint32(aW) <= uint32(H) {
		goto W
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != 0 {
		goto X
	}
	aX = 0
	K = aX
	L = H
	N = 1
	O = aX
d:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cX
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	by = K
	bz = L
	bA = N
	bB = O
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23
	cL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cM
	bK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bK
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Z
	ad = e + D
	cN = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cP
	goto j
Y:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 0 {
		goto Z
	}
	aR = 0
	Z = aR
	aa = 1
	ab = aR
	ac = E
	goto e
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn3776(m, b+124, bE, bF)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Z = bI
	aa = bH
	ab = bG
	ac = -1
	goto e
a:
	if o == -1 {
		goto aa
	}
	E = *(*int32)(unsafe.Add(a, uint32(V)+96))
	if uint32(E) <= uint32(o) {
		goto Y
	}
	p = o + 1
	aQ = E
	goto y
x:
	D = 12
	goto a
w:
	D = 48
	goto a
v:
	D = 40
	goto a
Z:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = m.Env.Malloc(m, h)
	a = m.M
	if Y == 0 {
		goto R
	}
	if h == 0 {
		goto ab
	}
	base.MemoryCopy(m, Y, bJ, h)
ab:
	Z = h
	aa = Y
	ab = h
	ac = E
	goto e
S:
	aT = 4
	goto T
f:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aB != cg {
		goto o
	}
	ch = m.G0
	j = ch - 16
	m.G0 = j
	aC = 4
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	ci = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bl = bk << 1
	if uint32(aC) < uint32(bl) {
		goto ac
	}
	aD = aC
ad:
	Fn3691(m, j+aC, bk, ci, aD, 4, 24)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cj != 1 {
		goto ae
	}
	ck = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, ck, cl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aw = 0
	ax = q
	ay = av
	P = bh
	az = bi
	Q = bj
	aA = av
	goto f
af:
	ce = m.G1
	cf = m.G1
	Fn296(m, cf+76355, 43, ce+594612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn194(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if uint32(ah) < 1114118 {
		ap = q
		goto ai
	}
	if q == 0 {
		goto af
	}
	ap = q + -1
ai:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aq == 0 {
		k = ap
		y = F
		z = G
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ar = aq
	r = ap
	d = b3 + aq*24 + -24
aj:
	x = *(*int32)(unsafe.Add(a, uint32(d+20)))
	b4 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	b6 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch b6 {
	default:
	case 1, 3:
		goto ak
	case 2:
		goto al
	}
	if x != 0 {
		goto am
	}
ak:
	if b5 != 1 {
		goto an
	}
	if r != 0 {
		goto r
	}
	b7 = m.G1
	b8 = m.G1
	Fn296(m, b8+76355, 43, b7+594612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	b1 = base.B2i32(a6 == -1)
	if a6 == -1 {
		goto ao
	}
	a7 = 0
ap:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = b1
	ax = aW
	ay = c
	P = ao
	az = 2
	Q = b2
	aA = ao + a7
	goto f
aq:
	a4 = 1
	a5 = an + 4
	aw = a4
	ax = q
	ay = a5
	P = aU
	az = a4
	Q = F
	aA = a5
	goto f
ar:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a2 == 0 {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = a3
	bh = a3 + 88
	bi = 0
	bj = a2 + -1
	goto p
as:
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if b0 == -1 {
		goto aq
	}
	a1 = 0
	av = an
	bh = 4
	bi = a1
	bj = a1
	goto p
V:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn3776(m, b+68, bU, bV)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	K = bW
	L = -1
	N = bX
	O = bY
	goto d
U:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1114111 < uint32(aY) {
		goto at
	}
	af = 2
au:
	if uint32(af) < 6 {
		q = g
		goto av
	}
	switch af + -6 {
	default:
	case 1:
		goto aw
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = bN + 88
ax:
	if g == -1 {
		goto ay
	}
	ag = *(*int32)(unsafe.Add(a, uint32(V)+96))
	if uint32(ag) <= uint32(g) {
		goto az
	}
	q = g + 1
av:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1114111 < uint32(ah) {
		goto aA
	}
	aZ = 2
aB:
	switch aZ + -6 {
	case 0:
		goto as
	case 1:
		goto ar
	default:
		goto q
	}
X:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = m.Env.Malloc(m, f)
	a = m.M
	if I == 0 {
		goto ah
	}
	if f == 0 {
		K = f
		L = H
		N = I
		O = f
		goto d
	}
	base.MemoryCopy(m, I, bM, f)
	K = f
	L = H
	N = I
	O = f
	goto d
g:
	cQ = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cS
	by = aj
	bz = ak
	bA = al
	bB = am
	goto k
az:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 0 {
		goto aC
	}
	a0 = 0
	aj = a0
	ak = ag
	al = 1
	am = a0
	goto g
ay:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn3776(m, b+124, bO, bP)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aj = bQ
	ak = -1
	al = bR
	am = bS
	goto g
at:
	af = aY + -1114112
	goto au
aw:
	J = c + 16
	goto ax
aA:
	aZ = ah + -1114112
	goto aB
aC:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = m.Env.Malloc(m, i)
	a = m.M
	if ai == 0 {
		goto ag
	}
	if i == 0 {
		goto aD
	}
	base.MemoryCopy(m, ai, bT, i)
aD:
	aj = i
	ak = ag
	al = ai
	am = i
	goto g
ao:
	a7 = 4
	goto ap
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	k = au
	y = F
	z = G
	goto b
s:
	bg = ar + -1
	if bg != 0 {
		ar = bg
		r = au
		d = d + -24
		goto aj
	}
	goto aE
r:
	au = r + -1
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	ae = bb
	g = r
	c = bd
	G = at
	goto n
al:
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	cc = base.B2i32(a9 == -1)
	if a9 == -1 {
		goto aF
	}
	ba = 0
aG:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = cc
	bc = cd
	bd = x + ba
	be = x
	bf = 3
	at = G
	goto t
am:
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = 0
	bb = a8
	bc = as
	bd = as
	be = as + 88
	bf = a8
	at = x + -1
	goto t
an:
	b9 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if uint32(b9) < 1114118 {
		au = r
		goto s
	}
	if r != 0 {
		goto r
	}
	ca = m.G1
	cb = m.G1
	Fn296(m, cb+76355, 43, ca+594612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	ba = 4
	goto aG
o:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = cn + aB*24
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB + 1
	ae = aw
	g = ax
	c = aA
	aU = P
	F = Q
	goto n
ac:
	aD = bl
	goto ad
ae:
	cm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = aD
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = cm
	m.G0 = j + 16
	goto o
L:
	cu = m.G1
	cv = m.G1
	Fn296(m, cv+76355, 43, cu+594612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = S + -1
	aH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aH + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	n = aH
	W = br
	u = R
	o = A
	X = S
	v = y
	w = z
	goto h
I:
	if S == 0 {
		goto i
	}
	goto u
J:
	if S != 0 {
		goto u
	}
	goto i
l:
	U = aN + u*20
	*(*int64)(unsafe.Add(a, uint32(U)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(U))) = n
	bx = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	n = T
	W = aN
	u = bx
	o = p
	X = T
	goto h
aH:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = cD
	goto l
O:
	aM = bw
	goto P
Q:
	cC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cC
	m.G0 = l + 16
	goto aH
}
func Fn3227(m *base.Module, l0 int32) {
	a := m.M
	var aU, b, aV, af, aW, ag, aX, ah, aY, ai, aZ, a0, a1, g, c, u int32
	var F, a2, G, s, v, f, H, w, aj, ak, l, d, n, e, o, I int32
	var J, x, a3, h, K, al, L, am, a4, an, N, O, a5, a6, a7, a8 int32
	var a9, y, ao, ap, P, p, i, aq, ar, as, at, au, av, aw, ax, ay int32
	var Q, j, R, az, z, ba, k, S, aA, T, aB, bb, aC, U, V, bc int32
	var bd, be, bf, bg, bh, aD, W, A, X, q, r, aE, aF, aG, bi, B int32
	var Y, aH, Z, aI, aJ, C, aK, aa, aL, aM, D, aN, t, E, aO, bj int32
	var bk, bl int32
	var ab, aP, bm, bn, bo, aQ, aR, ac, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, ad, aS, by, bz, bA, bB, bC, bD, ae, aT, bE, bF, bG, bH, bI int64
	var bJ int64
	aU = m.G0
	b = aU - 160
	m.G0 = b
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aV {
	default:
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	}
a:
	m.G0 = b + 160
	return
b:
	g = m.Env.Malloc(m, int32(28))
	a = m.M
	if g == 0 {
		goto l
	}
	c = m.Env.Malloc(m, int32(52))
	a = m.M
	if c == 0 {
		goto m
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = ab
	u = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(c))) = aP
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = ab
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = F
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(F)
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(u)
	bm = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bo
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = a2
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	G = b + 60
	s = g
	v = u
n:
	f = v + -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	H = f * 28
	w = s + H
	aQ = *(*int64)(unsafe.Add(a, uint32(w)+8))
	aR = *(*int64)(unsafe.Add(a, uint32(w)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(w)+24))
	ac = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	switch base.I32_wrap_i64(ac) {
	default:
		t = f
		E = s
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	}
c:
	aO = b + 56
	Fn3227(m, aO)
	a = m.M
	Fn3713(m, aO)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	m.Env.Free(m, bj)
	a = m.M
	if t == 0 {
		goto s
	}
	s = E
	v = t
	goto n
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a1 == 0 {
		goto a
	}
	goto b
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a0 != 0 {
		goto b
	}
	goto a
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = int32(1) << (uint(aY) % 32)
	if ai&15 != 0 {
		goto a
	}
	if ai&48 != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if aZ == 0 {
		goto a
	}
	goto b
h:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = int32(1) << (uint(aW) % 32)
	if ag&15 != 0 {
		goto a
	}
	if ag&48 != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if aX == 0 {
		goto a
	}
	goto b
s:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bk == 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, bl)
	a = m.M
	goto a
l:
	Fn2748(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2748(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	t = v
	E = aN
	goto c
t:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = ae
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aK
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(e))) = aT
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = ae
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = ae
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aa
	*(*uint8)(unsafe.Add(a, uint32(e)+50)) = uint8(aa)
	*(*uint16)(unsafe.Add(a, uint32(e)+48)) = uint16(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = e
	bE = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = aM + H
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = aL
	bH = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(D))) = bJ
	aN = aM
	goto e
u:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = ad
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aH
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(d))) = aS
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = ad
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = ad
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Z
	*(*uint8)(unsafe.Add(a, uint32(d)+50)) = uint8(Z)
	*(*uint16)(unsafe.Add(a, uint32(d)+48)) = uint16(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = d
	by = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = aJ + H
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = aI
	bB = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(C))) = bD
	aN = aJ
	goto e
r:
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	az = R + j*28
	if uint32(j) <= uint32(ak-f) {
		goto v
	}
	z = b + 12
	ba = m.G0
	k = ba - 16
	m.G0 = k
	S = j + f
	if uint32(j) <= uint32(S) {
		goto w
	}
	aA = 0
	Fn257(m, aA, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	J = I + o*28
	if uint32(o) <= uint32(ak-f) {
		y = f
		goto f
	}
	x = b + 12
	a3 = m.G0
	h = a3 - 16
	m.G0 = h
	K = o + f
	if uint32(o) <= uint32(K) {
		goto x
	}
	al = 0
	Fn257(m, al, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = m.Env.Malloc(m, int32(52))
	a = m.M
	if e != 0 {
		goto t
	}
	Fn2748(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = m.Env.Malloc(m, int32(52))
	a = m.M
	if d != 0 {
		goto u
	}
	Fn2748(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	if o == ap {
		Q = y
		goto y
	}
	P = y
	p = ao + y*28
	i = I
z:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if aq == -1 {
		goto A
	}
	ar = 20
	bp = *(*int64)(unsafe.Add(a, uint32(i+ar)))
	as = 12
	bq = *(*int64)(unsafe.Add(a, uint32(i+as)))
	at = 4
	br = *(*int64)(unsafe.Add(a, uint32(i+at)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	*(*int64)(unsafe.Add(a, uint32(p+at))) = br
	*(*int64)(unsafe.Add(a, uint32(p+as))) = bq
	*(*int64)(unsafe.Add(a, uint32(p+ar))) = bp
	au = 28
	av = P + 1
	aw = i + au
	if aw != J {
		P = av
		p = p + au
		i = aw
		goto z
	}
	ax = av
	ay = J
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	Q = ax
y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	Fn3720(m, b+88)
	a = m.M
	t = Q
	E = ao
	goto c
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = a9
	goto f
x:
	L = 4
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	an = am << 1
	if uint32(K) < uint32(an) {
		goto D
	}
	N = K
E:
	if uint32(N) < uint32(L) {
		goto F
	}
	O = N
G:
	Fn3691(m, h+L, am, a4, O, 4, 28)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a5 != 1 {
		goto H
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, a6, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	N = an
	goto E
F:
	O = L
	goto G
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = O
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = a8
	m.G0 = h + 16
	goto C
A:
	ax = P
	ay = i + 28
	goto B
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	Fn3720(m, b+116)
	a = m.M
	t = B
	E = Y
	goto c
g:
	X = W
	q = A + W*28
	r = R
I:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r + 28
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if aE == -1 {
		B = X
		Y = A
		goto d
	}
	bs = *(*int64)(unsafe.Add(a, uint32(r)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(r)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(r)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	bv = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(q+12))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(q+4))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(q+20))) = bx
	aF = X + 1
	aG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG != bi {
		X = aF
		q = q + 28
		r = aG
		goto I
	}
	B = aF
	Y = A
	goto d
v:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	if j == aD {
		B = f
		Y = s
		goto d
	}
	W = f
	A = s
	goto g
J:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	W = bg
	A = bh
	goto g
w:
	T = 4
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	bb = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aC = aB << 1
	if uint32(S) < uint32(aC) {
		goto K
	}
	U = S
L:
	if uint32(U) < uint32(T) {
		goto M
	}
	V = U
N:
	Fn3691(m, k+T, aB, bb, V, 4, 28)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bc != 1 {
		goto O
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	be = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, bd, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	U = aC
	goto L
M:
	V = T
	goto N
O:
	bf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = V
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bf
	m.G0 = k + 16
	goto J
}
func Fn3307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bF, b, h, aD, l, aE, aF, J, y, z, aG, bG, bH, X, Y, d int32
	var e, A, aH, Z, f, K, L, N, aI, bI, bJ, aa, bK, bL, ab, aJ int32
	var aK, bM, O, ac, aL, bN, ad, bO, ae, bP, af, B, P, bQ, aM, C int32
	var bR, aN, aO, bS, bT, bU, aP, ag, p, ah, D, ai, aQ, bV, bW, aj int32
	var bX, bY, Q, bZ, q, ak, aR, b0, aS, al, b1, b2, b3, b4, b5, am int32
	var b6, R, aT, aU, b7, aV, b8, r, E, aW, aX, aY, b9, ca, aZ, n int32
	var cb, cc, cd, ce, a0, o, cf, cg, a1, a2, g, an, S, a3, a4, ao int32
	var j, ch, a5, s, F, a6, T, ci, a7, k, ap, a8, cj, ck, U, cl int32
	var G, a9, cm, ba, bb, cn, co, bc, aq, ar, cp, H, bd, cq, be, cr int32
	var cs, as, at, bf, t, bg, bh, bi, ct, bj, I, bk, bl, au, av, w int32
	var bm, bn, x, bo, bp, cu, bq, br, cv, bs, bt, bu, cw, bv, cx, bw int32
	var cy, cz, u, aw, cA, V, cB, v, ax, bx, ay, by, cC, bz, az, aA int32
	var cD, cE, cF, cG, cH, cI, W, bA, bB, aB, bC, cJ int32
	var i, c, cK, cL, cM, cN, cO, cP, bD, bE, aC, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int64
	bF = m.G0
	b = bF - 112
	m.G0 = b
	h = l1
r:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if aD == 5 {
		goto s
	}
	switch aD + -1 {
	case 0:
		goto t
	default:
	case 3:
		goto u
	case 5:
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
b:
	m.G0 = b + 112
	return
w:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	as = m.Env.Malloc(m, int32(28))
	a = m.M
	if as == 0 {
		goto x
	}
	Fn3522(m, as, aQ)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	Fn3308(m, b+40, b)
	a = m.M
	if 76695844 <= uint32(r) {
		goto y
	}
	at = r + 1
	bf = at * 28
	t = m.Env.Malloc(m, bf)
	a = m.M
	if t != 0 {
		goto z
	}
	Fn194(m, 4, bf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if p == 0 {
		goto A
	}
	H = D
	bd = p
B:
	Fn3227(m, H)
	a = m.M
	Fn3228(m, H)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(H+24)))
	m.Env.Free(m, cq)
	a = m.M
	be = bd + -1
	if be != 0 {
		H = H + 28
		bd = be
		goto B
	}
A:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cr == 0 {
		goto b
	}
	m.Env.Free(m, D)
	a = m.M
	goto b
s:
	cp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h = cp
	goto r
v:
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if j != 0 {
		goto C
	}
	aq = l4
	ar = 4
i:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	Fn3270(m, l0, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aq
	goto b
D:
	Fn2748(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = aC
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = aC
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+50)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(g)+49)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l4 - J
	goto b
E:
	a1 = m.Env.Malloc(m, int32(52))
	a = m.M
	if a1 == 0 {
		goto D
	}
	a2 = 0
	g = a1
	an = a2
	S = a2
	a3 = 1
	a4 = Y
	goto j
F:
	cd = m.G1
	ce = m.G0
	a0 = 32
	o = ce - a0
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	cf = m.G2
	bE = base.I64_extend_i32_u(cf+a0) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bE | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bE | base.I64_extend_i32_u(o+12)
	cg = m.G1
	Fn217(m, cg+1375, o+16, cd+532256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	b9 = m.G1
	ca = m.G0
	aZ = 32
	n = ca - aZ
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = z
	cb = m.G2
	bD = base.I64_extend_i32_u(cb+aZ) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bD | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bD | base.I64_extend_i32_u(n+12)
	cc = m.G1
	Fn217(m, cc+1375, n+16, b9+532272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
H:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn2748(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 17179869184
	ag = l4
	p = aP
	ah = bS
	D = 4
	ai = bU
J:
	if ai != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto e
t:
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = -1
	if uint32(l4) < uint32(l) {
		goto L
	}
	J = l
M:
	y = l + aF
	z = l4 + aF
	aG = J
N:
	if uint32(l) <= uint32(y) {
		goto F
	}
	if uint32(l3) <= uint32(z) {
		goto G
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aE+y))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l2+z))))
	if bG != bH {
		goto k
	}
	X = -1
	Y = aG + X
	if Y != 0 {
		y = y + X
		z = z + X
		aG = Y
		goto N
	}
	d = l - J
	if uint32(l) <= uint32(l4) {
		goto E
	}
	e = m.Env.Malloc(m, d)
	a = m.M
	if e == 0 {
		goto H
	}
	if d == 0 {
		goto O
	}
	base.MemoryCopy(m, e, aE, d)
O:
	A = b + 40
	if d == 0 {
		goto l
	}
	aH = d + -7
	if uint32(d) < uint32(aH) {
		goto P
	}
	Z = aH
Q:
	f = 0
R:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e+f))))
	L = base.I32_extend8_s(K)
	if L < 0 {
		goto S
	}
	if ((e+3)&-4-e-f)&3 != 0 {
		goto T
	}
	if uint32(Z) <= uint32(f) {
		B = f
		goto m
	}
	N = f
U:
	aI = e + N
	bI = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if (bI|bJ)&-2139062144 != 0 {
		B = N
		goto m
	}
	aa = N + 8
	if uint32(aa) < uint32(Z) {
		N = aa
		goto U
	}
	B = aa
m:
	if uint32(d) <= uint32(B) {
		C = B
		goto c
	}
	P = B
V:
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(e+P))))
	if bQ < 0 {
		C = P
		goto c
	}
	aM = P + 1
	if d != aM {
		P = aM
		goto V
	}
l:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
W:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aN = m.Env.Malloc(m, int32(52))
	a = m.M
	if aN == 0 {
		goto I
	}
	aO = 1
	g = aN
	an = d
	S = aO
	a3 = bR ^ aO
	a4 = e
	goto j
L:
	J = l4
	goto M
P:
	Z = 0
	goto Q
c:
	if uint32(C) < uint32(d) {
		f = C
		goto R
	}
	goto l
T:
	C = f + 1
	goto c
S:
	i = 1103806595072
	bK = m.G1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+76402+K))))
	switch bL + -2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
		c = i
	}
a:
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = c | base.I64_extend_i32_u(f)
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	goto W
f:
	C = af + 1
	goto c
d:
	ae = f + 2
	if uint32(d) <= uint32(ae) {
		c = 0
		goto a
	}
	bP = int32(*(*int8)(unsafe.Add(a, uint32(e+ae))))
	if bP <= -65 {
		af = ae
		goto f
	}
	c = 2203318222848
	goto a
aa:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(e+aK))))
	switch K + -240 {
	case 0:
		goto ab
	default:
	case 4:
		goto ac
	}
	if 2 < uint32((L+15)&255) {
		c = i
		goto a
	}
	if ac < -64 {
		goto g
	}
	c = i
	goto a
ad:
	O = int32(*(*int8)(unsafe.Add(a, uint32(e+aJ))))
	switch K + -224 {
	case 0:
		goto ae
	default:
	case 13:
		goto af
	}
	if uint32((L+31)&255) < 12 {
		goto ag
	}
	if L&-2 != -18 {
		c = i
		goto a
	}
	if O < -64 {
		goto d
	}
	c = i
	goto a
ah:
	bM = int32(*(*int8)(unsafe.Add(a, uint32(e+ab))))
	if -65 < bM {
		c = i
		goto a
	}
	af = ab
	goto f
Z:
	aK = f + 1
	if uint32(aK) < uint32(d) {
		goto aa
	}
	c = 0
	goto a
Y:
	aJ = f + 1
	if uint32(aJ) < uint32(d) {
		goto ad
	}
	c = 0
	goto a
X:
	ab = f + 1
	if uint32(ab) < uint32(d) {
		goto ah
	}
	c = 0
	goto a
af:
	if -97 < O {
		c = i
		goto a
	}
	goto d
ae:
	if O&-32 == -96 {
		goto d
	}
	c = i
	goto a
ag:
	if O < -64 {
		goto d
	}
	c = i
	goto a
g:
	aL = f + 2
	if uint32(aL) < uint32(d) {
		goto ai
	}
	c = 0
	goto a
ac:
	if -113 < ac {
		c = i
		goto a
	}
	goto g
ab:
	if uint32((ac+112)&255) < 48 {
		goto g
	}
	c = i
	goto a
ai:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(e+aL))))
	if !(bN <= -65) {
		c = 2203318222848
		goto a
	}
	ad = f + 3
	if uint32(d) <= uint32(ad) {
		c = 0
		goto a
	}
	bO = int32(*(*int8)(unsafe.Add(a, uint32(e+ad))))
	if bO < -64 {
		af = ad
		goto f
	}
	c = 3302829850624
	goto a
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn3307(m, b+40, aQ, l2, l3, ag)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bV == -1 {
		goto aj
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bW
	cK = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cM
	aj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aj == ag {
		goto ak
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bX == 0 {
		goto al
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if p != bY {
		am = D
		goto n
	}
	Q = b + 28
	bZ = m.G0
	q = bZ - 16
	m.G0 = q
	ak = 4
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aS = aR << 1
	if uint32(ak) < uint32(aS) {
		goto am
	}
	al = ak
an:
	Fn3691(m, q+ak, aR, b0, al, 4, 28)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if b1 != 1 {
		goto ao
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, b2, b3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aW = 0
	aX = ah - base.B2i32(ah != aW)
	aY = ai + -1
	if aj == aW {
		goto w
	}
	ag = aj
	p = r
	ah = aX
	D = E
	ai = aY
	goto J
al:
	aV = b + 72
	Fn3227(m, aV)
	a = m.M
	Fn3228(m, aV)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m.Env.Free(m, b8)
	a = m.M
	r = p
	E = D
	goto o
ak:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aU = b + 72
	Fn3227(m, aU)
	a = m.M
	Fn3228(m, aU)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m.Env.Free(m, b7)
	a = m.M
	goto e
aj:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto e
n:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+80))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+88))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	R = am + p*28
	cP = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(R))) = cP
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = b6
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = cO
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = cN
	aT = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT
	r = aT
	E = am
	goto o
ap:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	am = b5
	goto n
am:
	al = aS
	goto an
ao:
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = al
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = b4
	m.G0 = q + 16
	goto ap
C:
	ch = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a5 = j * 28
	s = m.Env.Malloc(m, a5)
	a = m.M
	if s == 0 {
		goto aq
	}
	F = 0
	a6 = j
ar:
	if j*28 == F {
		goto as
	}
	Fn3522(m, b+40, ch+F)
	a = m.M
	T = s + F
	ci = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = ci
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(T))) = cS
	a7 = a6 + -1
	if a7 != 0 {
		F = F + 28
		a6 = a7
		goto ar
	}
as:
	k = j*28 + s + -28
	ap = l4
	a8 = j
at:
	Fn3307(m, b+40, k, l2, l3, ap)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cj == -1 {
		goto au
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ck
	cT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = cV
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U != ap {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn3227(m, b)
	a = m.M
	Fn3228(m, b)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.Env.Free(m, cl)
	a = m.M
aw:
	G = s
	a9 = j
ax:
	Fn3227(m, G)
	a = m.M
	Fn3228(m, G)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(G+24)))
	m.Env.Free(m, cm)
	a = m.M
	ba = a9 + -1
	if ba != 0 {
		G = G + 28
		a9 = ba
		goto ax
	}
	m.Env.Free(m, s)
	a = m.M
	goto b
aq:
	Fn194(m, 4, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	aq = U
	ar = s
	goto i
av:
	Fn3227(m, k)
	a = m.M
	Fn3228(m, k)
	a = m.M
	bb = k + 24
	cn = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.Free(m, cn)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bb))) = co
	cW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(k))) = cY
	if U != 0 {
		goto az
	}
	aq = 0
	ar = s
	goto i
au:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto aw
az:
	bc = a8 + -1
	if bc != 0 {
		k = k + -28
		ap = U
		a8 = bc
		goto at
	}
	goto ay
p:
	bk = int32(uint32(r) >> 1)
	if bk == 0 {
		u = r
		aw = E
		goto aA
	}
	bl = bk
	au = 0
	av = r*28 + -28
aB:
	w = E + au
	bm = 8
	bn = w + bm
	c2 = *(*int64)(unsafe.Add(a, uint32(bn)))
	x = E + av
	bo = x + bm
	c3 = *(*int64)(unsafe.Add(a, uint32(bo)))
	*(*int64)(unsafe.Add(a, uint32(bn))) = c3
	*(*int64)(unsafe.Add(a, uint32(bo))) = c2
	bp = 20
	cu = *(*int32)(unsafe.Add(a, uint32(x+bp)))
	bq = 16
	br = x + bq
	cv = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = w + bq
	c4 = *(*int64)(unsafe.Add(a, uint32(bs)))
	*(*int64)(unsafe.Add(a, uint32(br))) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(w)))
	c6 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(w))) = c6
	*(*int64)(unsafe.Add(a, uint32(x))) = c5
	*(*int32)(unsafe.Add(a, uint32(bs))) = cv
	*(*int32)(unsafe.Add(a, uint32(w+bp))) = cu
	bt = 24
	bu = x + bt
	cw = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = w + bt
	cx = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = cx
	*(*int32)(unsafe.Add(a, uint32(bv))) = cw
	bw = bl + -1
	if bw != 0 {
		bl = bw
		au = au + 28
		av = av + -28
		goto aB
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u = cy
	aw = cz
aA:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(u) <= uint32(at-I) {
		goto aC
	}
	V = b + 100
	cB = m.G0
	v = cB - 16
	m.G0 = v
	ax = u + I
	if uint32(u) <= uint32(ax) {
		goto aD
	}
	bx = 0
	Fn257(m, bx, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = ct
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(t))) = c1
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj
	I = bj
	goto p
y:
	bi = m.G1
	Fn217(m, bi+202154, 35, bi+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn2748(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	bh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bh != 0 {
		goto aE
	}
	I = bg
	goto p
h:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB + u
	if cA == 0 {
		goto aF
	}
	m.Env.Free(m, aw)
	a = m.M
aF:
	Fn3270(m, l0, b+100)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	if bh != 0 {
		goto b
	}
	bC = b + 40
	Fn3227(m, bC)
	a = m.M
	Fn3228(m, bC)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.Env.Free(m, cJ)
	a = m.M
	goto b
q:
	bB = u * 28
	if bB == 0 {
		aB = W
		goto h
	}
	base.MemoryCopy(m, bA+W*28, aw, bB)
	aB = W
	goto h
aC:
	if u == 0 {
		aB = I
		goto h
	}
	W = I
	bA = t
	goto q
aG:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	W = cI
	bA = cH
	goto q
aD:
	ay = 4
	by = *(*int32)(unsafe.Add(a, uint32(V)))
	cC = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bz = by << 1
	if uint32(ax) < uint32(bz) {
		goto aH
	}
	az = ax
aI:
	if uint32(az) < uint32(ay) {
		goto aJ
	}
	aA = az
aK:
	Fn3157(m, v+ay, by, cC, aA, 4, 28)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if cD != 1 {
		goto aL
	}
	cE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn257(m, cE, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	az = bz
	goto aI
aJ:
	aA = ay
	goto aK
aL:
	cG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(V))) = aA
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = cG
	m.G0 = v + 16
	goto aG
}
func Fn3335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, b, ay, az, aA, D, E, aB, aC, F, r, s, t, G, aD, n int32
	var aE, aF, H, aG, e, aH, aI, aJ, aK, aL, I, J, K, aM, L, aN int32
	var N, o, c, d, k, O, aO, aP, u, P, v, w, Q, R, S, T int32
	var U, x, l, aQ, p, aR, y, V, q, aS, W, aT, X, Y, aU, Z int32
	var aa, aV, f, aW, aX, aY, aZ, a0, a1, ab, a2, a3, ac, z, A, B int32
	var ad, a4, ae, a5, a6, a7, a8, a9, ba, af, ag, ah, ai, bb, bc, bd int32
	var be, aj, ak, al, bf, g, bg, am, an, bh, h, bi, bj, bk, ao, bl int32
	var C, ap, bm, i, bn, aq, ar, as, bo, j, bp int32
	var bq, br, bs, bt, bu, bv, at, au, bw, bx, av, by, aw int64
	ax = m.G0
	b = ax - 96
	m.G0 = b
	ay = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ay == 0 {
		goto i
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if az == 1 {
		goto j
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bq^2|br == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if aA == 2 {
		goto l
	}
	D = l2 + 216
	E = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(E)+354)))
	if aB != 1 {
		F = 0
		goto m
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(E)+355)))
	F = aC
m:
	Fn3162(m, b+40, l1, D, l3)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if s == 2 {
		n = r
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if s&F&1 == 0 {
		I = r
		J = s
		K = t
		goto d
	}
	Fn3161(m, b+12, l3, r, t, t, l1, D)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G != 2 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = aD
n:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32(aE) < 2 {
		goto p
	}
	aF = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(aF+369)<<32 | base.I64_extend_i32_u(b+80)
	H = m.G1
	aG = m.G0
	e = aG - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H + 3000
	aH = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aH)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = H + 534108
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	aq = m.G2
	ar = 32
	aw = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(aq+ar)<<(uint(aw)%64) | base.I64_extend_i32_u(b+68)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(aq+358)<<(uint(aw)%64) | base.I64_extend_i32_u(b+80)
	as = m.G1
	bo = m.G0
	j = bo - ar
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = as + 1606
	bp = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bp)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = as + 526796
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2772(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	if uint32(c) < uint32(C) {
		goto b
	}
	if uint32(C+1) < uint32(d) {
		goto b
	}
	ap = m.G1
	bm = m.G0
	i = bm - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 143
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ap + 208285
	bn = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(bn)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ap + 531224
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2772(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 96
	return
e:
	Fn3334(m, b+40, l1, l2, l3)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bl != 1 {
		goto r
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(by, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
s:
	ao = m.G1
	Fn217(m, ao+211340, 81, ao+530792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bj = m.G1
	bk = m.G1
	Fn296(m, bk+76355, 43, bj+531192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	an = m.G1
	bh = m.G0
	h = bh - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 143
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = an + 208285
	bi = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = an + 531176
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn2772(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	am = m.G1
	Fn217(m, am+211340, 81, am+531208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	aj = m.G2
	ak = 32
	av = 32
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(aj+ak)<<(uint(av)%64) | base.I64_extend_i32_u(b+76)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(aj+358)<<(uint(av)%64) | base.I64_extend_i32_u(b+68)
	al = m.G1
	bf = m.G0
	g = bf - ak
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = al + 1606
	bg = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(bg)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = al + 526796
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2772(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bd = m.G1
	be = m.G1
	Fn296(m, be+76355, 43, bd+531240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bb = m.G1
	bc = m.G1
	Fn296(m, bc+76355, 43, bb+531288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ai = m.G1
	Fn217(m, ai+211340, 81, ai+530792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if Q&1 != 0 {
		goto s
	}
	if at^2|au == 0 {
		goto x
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if a1 == 2 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+354)))
	if a2 != 1 {
		ac = 0
		goto z
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+355)))
	ac = a3
z:
	Fn3162(m, b+40, l1, w, l3)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A == 2 {
		ae = z
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A&ac&1 == 0 {
		af = A
		ag = B
		ah = z
		goto h
	}
	Fn3161(m, b+12, l3, z, B, B, l1, w)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ad != 2 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = a4
A:
	Fn3336(m, ae)
	a = m.M
	Fn3334(m, b+40, l1, l2, l3)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a5 != 1 {
		goto C
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(bw, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
D:
	if y&1 != 0 {
		goto e
	}
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+2368))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+2372))
	aN = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = aM + (aN+-1)&-8 + 8
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	O = *(*int32)(unsafe.Add(a, uint32(L)+20))
	m.T0[O].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+40, N, o, c, d, k)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aO != 1 {
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2388)))
	if aP&1 == 0 {
		goto G
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	if uint32(c) < uint32(u) {
		goto b
	}
	if uint32(u+1) < uint32(d) {
		goto b
	}
	P = m.G1
	Fn217(m, P+211340, 81, P+531256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	goto a
o:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = aL
	J = G
	K = aK
	goto d
p:
	m.Env.Free(m, n)
	a = m.M
	Fn3334(m, b+40, l1, l2, l3)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aJ != 1 {
		goto H
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(bt, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
k:
	Fn3334(m, b+40, l1, l2, l3)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aI != 1 {
		goto F
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(bs, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
I:
	aZ = m.G1
	a0 = m.G1
	Fn296(m, a0+76355, 43, aZ+531160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aX = m.G1
	aY = m.G1
	Fn296(m, aY+76355, 43, aX+531144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if uint32(q) <= uint32(Z) {
		goto E
	}
	aa = m.G1
	aV = m.G0
	f = aV - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa + 206688
	aW = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aa + 527552
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2772(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
G:
	v = l1 + 1712
	bu = *(*int64)(unsafe.Add(a, uint32(v)))
	bv = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if bu^2|bv == 0 {
		goto q
	}
	w = l2 + 216
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	S = 0
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	T = S
	U = d
	x = S
L:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(l) < uint32(x) {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	if uint32(c) < uint32(l) {
		goto b
	}
	p = l + 1
	if uint32(p) < uint32(d) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+200))
	if aR == 2 {
		goto w
	}
	Fn3330(m, b+40, v, l2+24, b+12, T)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if V == 2 {
		goto D
	}
	if V != 1 {
		X = U
		Y = x
		goto M
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	if uint32(c) < uint32(k) {
		goto f
	}
	if uint32(k+1) < uint32(q) {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	if Q&1 != 0 {
		goto v
	}
	if at^2|au == 0 {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if aS == 2 {
		goto t
	}
	Fn3331(m, b+80, l1, w, b+40)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if W == 2 {
		goto e
	}
	if W != 1 {
		goto K
	}
	if l == -1 {
		goto J
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	X = p
	Y = aT
M:
	if uint32(k) <= uint32(X) {
		goto c
	}
	if l == -1 {
		goto I
	}
	m.T0[O].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+40, N, o, c, p, k)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aU != 0 {
		T = aQ
		U = p
		x = Y
		goto L
	}
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	goto a
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+16))
	af = ad
	ag = a9
	ah = ba
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
x:
	Fn3334(m, b+40, l1, l2, l3)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a8 != 1 {
		goto N
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(bx, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
y:
	a6 = m.G1
	a7 = m.G1
	Fn296(m, a7+76355, 43, a6+531288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn3641(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn3713(m *base.Module, l0 int32) {
	a := m.M
	var q, g, h, i, c, r, j, s, t, u, v, w, e, x, k, y int32
	var f, z, l, n, o, d, A, p, B, b int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch q {
	default:
	case 1:
		goto d
	case 2:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	}
b:
	return
a:
	m.Env.Free(m, b)
	a = m.M
	goto b
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto j
	}
	o = n
	d = l
k:
	Fn3227(m, d)
	a = m.M
	Fn3713(m, d)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.Env.Free(m, A)
	a = m.M
	p = o + -1
	if p != 0 {
		o = p
		d = d + 28
		goto k
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B == 0 {
		goto b
	}
	b = l
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto c
	}
	m.Env.Free(m, k)
	a = m.M
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn3227(m, f)
	a = m.M
	Fn3713(m, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.Env.Free(m, z)
	a = m.M
	b = f
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn3227(m, e)
	a = m.M
	Fn3713(m, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.Env.Free(m, x)
	a = m.M
	b = e
	goto a
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = w
	goto a
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = u
	goto a
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto l
	}
	i = h
	c = g
m:
	Fn3227(m, c)
	a = m.M
	Fn3713(m, c)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.Env.Free(m, r)
	a = m.M
	j = i + -1
	if j != 0 {
		i = j
		c = c + 28
		goto m
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s == 0 {
		goto b
	}
	b = g
	goto a
}
func Fn3720(m *base.Module, l0 int32) {
	a := m.M
	var i, d, u, b, e, j, f, k, l, n, c, o, v, p, g, q int32
	var h, r, s, t int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = 17179869188
	u = base.I32_div_u_s(i-d, int32(28))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != d {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == f {
		goto b
	}
	k = e * 28
	if k == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = 28
	base.MemoryCopy(m, l+f*n, l+j*n, k)
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f + e
	return
a:
	return
d:
	c = d
	o = u
e:
	Fn3227(m, c)
	a = m.M
	Fn3713(m, c)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.Env.Free(m, v)
	a = m.M
	p = o + -1
	if p != 0 {
		c = c + 28
		o = p
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == h {
		goto c
	}
	r = g * 28
	if r == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = 28
	base.MemoryCopy(m, s+h*t, s+q*t, r)
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h + g
	goto a
}
func Fn3924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a2, b, a3, a4, a5, a6, a7, a8, a9, I, ba, bb, bc, bd, be, J int32
	var ao, bf, t, z, bg, bh, K, bi, L, bj, c, bk, bl, bm, bn, bo int32
	var bp, bq, br, e, f, j, h, bs, ab, g, bt, ac, bu, ad, bv, ae int32
	var bw, C, bx, af, by, N, ap, bz, O, bA, aq, A, ag, P, ah, ar int32
	var as, at, au, ai, av, aw, ax, ay, aj, bB, k, az, aA, bC, ak, al int32
	var Q, aB, aC, aD, l, B, o, aE, R, bD, aF, aG, aH, p, D, u int32
	var aI, S, bE, aJ, aK, aL, q, E, v, aM, T, bF, aN, aO, aP, r int32
	var F, w, aQ, U, bG, aR, aS, aT, x, V, y, W, bH, aU, bI, am int32
	var aV, G, bJ, i, bK, H, bL, bM, bN, bO, an, bP, bQ, bR, bS, X int32
	var bT, bU, bV, bW, aW, bX, bY, aX, s, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, d int32
	var Y, Z, aa, aY, aZ, a0, n, a1 int64
	_, _, _, _, _, _, _ = bD, bE, bF, bG, bH, bI, bJ
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch a3 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a6 = Fn439(m, l1, a4, a5)
	a = m.M
	d = a6
a:
	m.G0 = b + 80
	return d
d:
	if ae == 0 {
		goto m
	}
	aE = -1
	if o < 0 {
		p = l
		D = B
		u = aE
		goto e
	}
	R = 4 - o
	bD = base.B2i32(l < R)
	if l < R {
		goto n
	}
	aF = l
o:
	if l < R {
		goto p
	}
	aG = B
q:
	p = aF
	D = aG
	u = aE
e:
	if ad == 0 {
		goto r
	}
	aI = -1
	if u < 0 {
		q = p
		E = D
		v = aI
		goto f
	}
	S = 5 - u
	bE = base.B2i32(p < S)
	if p < S {
		goto s
	}
	aJ = p
t:
	if p < S {
		goto u
	}
	aK = D
v:
	q = aJ
	E = aK
	v = aI
f:
	if ac == 0 {
		goto w
	}
	aM = -1
	if v < 0 {
		r = q
		F = E
		w = aM
		goto g
	}
	T = 6 - v
	bF = base.B2i32(q < T)
	if q < T {
		goto x
	}
	aN = q
y:
	if q < T {
		goto z
	}
	aO = E
A:
	r = aN
	F = aO
	w = aM
g:
	if ab == 0 {
		goto B
	}
	aQ = -1
	if w < 0 {
		x = r
		V = F
		y = aQ
		goto h
	}
	U = w ^ 7
	bG = base.B2i32(r < U)
	if r < U {
		goto C
	}
	aR = r
D:
	if r < U {
		goto E
	}
	aS = F
F:
	x = aR
	V = aS
	y = aQ
h:
	W = 8 - y
	bH = base.B2i32(x < W)
	if x < W {
		goto G
	}
	aU = V
H:
	bI = base.B2i32(-1 < y)
	if -1 < y {
		goto I
	}
	am = V
J:
	if x < W {
		goto K
	}
	aV = x
L:
	if -1 < y {
		goto M
	}
	G = x
N:
	bJ = base.B2i32(G < 2)
	if G < 2 {
		goto O
	}
	i = am
P:
	bK = m.G2
	n = base.I64_extend_i32_u(bK+434) << 32
	if G < 2 {
		goto Q
	}
	H = am + G
R:
	if H < 8 {
		goto S
	}
	if i != 0 {
		goto T
	}
	bL = m.G1
	bM = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, bL+476208, 1)
	a = m.M
	if bM != 0 {
		d = e
		goto a
	}
	bN = m.G1
	bO = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, bN+476208, 1)
	a = m.M
	if bO == 0 {
		goto c
	}
	d = e
	goto a
i:
	aB = -1
	if Q < 0 {
		l = ak
		B = al
		o = aB
		goto d
	}
	aC = Q ^ 3
	if ak < aC {
		goto U
	}
	aD = al
V:
	l = aC
	B = aD
	o = aB
	goto d
W:
	aj = m.G1
	bB = m.G0
	k = bB - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(k))) = aj + 475994
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aj + 522928
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 79
	az = m.G2
	a0 = 32
	aA = 8
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(az+28)<<(uint(a0)%64) | base.I64_extend_i32_u(k+aA)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(az+aA)<<(uint(a0)%64) | base.I64_extend_i32_u(k)
	bC = m.G1
	Fn217(m, bC+3518, k+16, aj+522944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	br = m.G1
	e = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bs = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, br+476492, e)
	a = m.M
	if bs != 0 {
		d = e
		goto a
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+15)))
	g = 8
	bt = ab<<(uint(g)%32) | int32(uint32(ab)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+54)) = uint16(bt)
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+13)))
	bu = ac<<(uint(g)%32) | int32(uint32(ac)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(bu)
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+11)))
	bv = ad<<(uint(g)%32) | int32(uint32(ad)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(bv)
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+9)))
	bw = ae<<(uint(g)%32) | int32(uint32(ae)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(bw)
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+7)))
	bx = C<<(uint(g)%32) | int32(uint32(C)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+46)) = uint16(bx)
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1)))
	by = af<<(uint(g)%32) | int32(uint32(af)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(by)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+5)))
	ap = 65280
	bz = N<<(uint(g)%32) | int32(uint32(N&ap)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bz)
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+3)))
	bA = O<<(uint(g)%32) | int32(uint32(O&ap)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+42)) = uint16(bA)
	if af != 0 {
		goto X
	}
	if O&65535 != 0 {
		goto Y
	}
	A = 0
Z:
	if N&65535 != 0 {
		goto aa
	}
	if A < 0 {
		goto ab
	}
	ag = A
ac:
	P = -1
	if C == 0 {
		at = P
		au = P
		ai = ag
		goto j
	}
	ak = P
	al = P
	Q = ag
	goto i
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+1))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if a8&24 == 0 {
		a9 = m.G2
		Y = base.I64_extend_i32_u(a9+64) << 32
		I = b + 4
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y | base.I64_extend_i32_u(I|3)
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y | base.I64_extend_i32_u(I|2)
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y | base.I64_extend_i32_u(I|1)
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y | base.I64_extend_i32_u(I)
		ba = m.G1
		bb = *(*int32)(unsafe.Add(a, uint32(l1)))
		bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		bd = Fn306(m, bb, bc, ba+444, b+40)
		a = m.M
		d = bd
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 15
	be = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	Z = base.I64_extend_i32_u(be+64) << 32
	J = b + 4
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z | base.I64_extend_i32_u(J|3)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z | base.I64_extend_i32_u(J|2)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z | base.I64_extend_i32_u(J|1)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z | base.I64_extend_i32_u(J)
	ao = m.G1
	bf = Fn306(m, b+28, ao+522960, ao+444, b+40)
	a = m.M
	if bf != 0 {
		goto W
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if !(uint32(z) < uint32(t)) {
		bg = *(*int32)(unsafe.Add(a, uint32(b)+28))
		bh = Fn439(m, l1, bg, t)
		a = m.M
		d = bh
		goto a
	}
	K = 0
	bi = m.G1
	L = bi + 522912
	bj = m.G0
	c = bj - 32
	m.G0 = c
	if uint32(z) < uint32(K) {
		goto ad
	}
	if uint32(z) < uint32(t) {
		goto ae
	}
	bk = m.G2
	aa = base.I64_extend_i32_u(bk+32) << 32
	if uint32(K) <= uint32(t) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aa | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aa | base.I64_extend_i32_u(c+8)
	bl = m.G1
	Fn217(m, bl+1206, c+16, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aa | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aa | base.I64_extend_i32_u(c+8)
	bq = m.G1
	Fn217(m, bq+1881, c+16, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	bo = m.G2
	aZ = base.I64_extend_i32_u(bo+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aZ | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aZ | base.I64_extend_i32_u(c+8)
	bp = m.G1
	Fn217(m, bp+1881, c+16, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	bm = m.G2
	aY = base.I64_extend_i32_u(bm+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aY | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aY | base.I64_extend_i32_u(c+8)
	bn = m.G1
	Fn217(m, bn+1824, c+16, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	if C != 0 {
		goto ag
	}
	aw = 3
ah:
	ax = -1
	if ax < A {
		goto ai
	}
	ay = ax
aj:
	l = ay
	B = A
	o = aw
	goto d
j:
	if ai < 0 {
		goto ak
	}
	av = ai
al:
	l = at
	B = au
	o = av
	goto d
Y:
	if N&65535 != 0 {
		goto am
	}
	ah = 2
an:
	ar = 0
	as = 1
	if C != 0 {
		ak = as
		al = ar
		Q = ah
		goto i
	}
	at = as
	au = ar
	ai = ah
	goto j
X:
	if O&65535 != 0 {
		goto ao
	}
	aq = 1
ap:
	A = aq
	goto Z
ao:
	aq = -1
	goto ap
ab:
	ag = 2
	goto ac
am:
	ah = -1
	goto an
ak:
	av = 3
	goto al
ag:
	aw = -1
	goto ah
ai:
	ay = 2 - A
	goto aj
U:
	aD = Q
	goto V
m:
	if o < 0 {
		goto aq
	}
	aH = o
ar:
	p = l
	D = B
	u = aH
	goto e
n:
	aF = R
	goto o
p:
	aG = o
	goto q
aq:
	aH = 4
	goto ar
r:
	if u < 0 {
		goto as
	}
	aL = u
at:
	q = p
	E = D
	v = aL
	goto f
s:
	aJ = S
	goto t
u:
	aK = u
	goto v
as:
	aL = 5
	goto at
w:
	if v < 0 {
		goto au
	}
	aP = v
av:
	r = q
	F = E
	w = aP
	goto g
x:
	aN = T
	goto y
z:
	aO = v
	goto A
au:
	aP = 6
	goto av
B:
	if w < 0 {
		goto aw
	}
	aT = w
ax:
	x = r
	V = F
	y = aT
	goto h
C:
	aR = U
	goto D
E:
	aS = w
	goto F
aw:
	aT = 7
	goto ax
G:
	aU = y
	goto H
I:
	am = aU
	goto J
K:
	aV = W
	goto L
M:
	G = aV
	goto N
O:
	i = -1
	goto P
c:
	cx = m.G1
	cy = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, cx+476493, 1)
	a = m.M
	d = cy
	goto a
T:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n | base.I64_extend_i32_u(b+40)
	b1 = m.G1
	b2 = Fn306(m, f, j, b1+3861, b+8)
	a = m.M
	if b2 != 0 {
		d = e
		goto a
	}
	b3 = m.G1
	b4 = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, b3+476208, 1)
	a = m.M
	if b4 != 0 {
		d = e
		goto a
	}
	if i == 1 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n | base.I64_extend_i32_u(b+42)
	b5 = m.G1
	b6 = Fn306(m, f, j, b5+3861, b+8)
	a = m.M
	if b6 != 0 {
		d = e
		goto a
	}
	b7 = m.G1
	b8 = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, b7+476208, 1)
	a = m.M
	if b8 != 0 {
		d = e
		goto a
	}
	if i == 2 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n | base.I64_extend_i32_u(b+44)
	b9 = m.G1
	ca = Fn306(m, f, j, b9+3861, b+8)
	a = m.M
	if ca != 0 {
		d = e
		goto a
	}
	cb = m.G1
	cc = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, cb+476208, 1)
	a = m.M
	if cc != 0 {
		d = e
		goto a
	}
	if i == 3 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n | base.I64_extend_i32_u(b+46)
	cd = m.G1
	ce = Fn306(m, f, j, cd+3861, b+8)
	a = m.M
	if ce != 0 {
		d = e
		goto a
	}
	cf = m.G1
	cg = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, cf+476208, 1)
	a = m.M
	if cg != 0 {
		d = e
		goto a
	}
	if i == 4 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n | base.I64_extend_i32_u(b+48)
	ch = m.G1
	ci = Fn306(m, f, j, ch+3861, b+8)
	a = m.M
	if ci != 0 {
		d = e
		goto a
	}
	cj = m.G1
	ck = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, cj+476208, 1)
	a = m.M
	if ck != 0 {
		d = e
		goto a
	}
	if i == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n | base.I64_extend_i32_u(b+50)
	cl = m.G1
	cm = Fn306(m, f, j, cl+3861, b+8)
	a = m.M
	if cm != 0 {
		d = e
		goto a
	}
	cn = m.G1
	co = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, cn+476208, 1)
	a = m.M
	if co != 0 {
		d = e
		goto a
	}
	if i == 6 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n | base.I64_extend_i32_u(b+52)
	cp = m.G1
	cq = Fn306(m, f, j, cp+3861, b+8)
	a = m.M
	if cq != 0 {
		d = e
		goto a
	}
	cr = m.G1
	cs = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, cr+476208, 1)
	a = m.M
	if cs != 0 {
		d = e
		goto a
	}
	if i == 7 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n | base.I64_extend_i32_u(b+54)
	ct = m.G1
	cu = Fn306(m, f, j, ct+3861, b+8)
	a = m.M
	if cu == 0 {
		goto c
	}
	d = e
	goto a
S:
	an = 0
ay:
	if an != i {
		X = an
		goto az
	}
	bP = m.G1
	bQ = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, bP+476208, 1)
	a = m.M
	if bQ != 0 {
		d = e
		goto a
	}
	if i != 0 {
		goto aA
	}
	bR = m.G1
	bS = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, bR+476208, 1)
	a = m.M
	if bS != 0 {
		d = e
		goto a
	}
aA:
	if 7 < uint32(H) {
		goto aB
	}
	X = H
az:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n | base.I64_extend_i32_u(b+40+X<<1)
	bT = m.G1
	bU = Fn306(m, f, j, bT+3861, b+8)
	a = m.M
	if bU != 0 {
		d = e
		goto a
	}
	if X == 7 {
		goto c
	}
	bV = m.G1
	bW = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, bV+476208, 1)
	a = m.M
	if bW != 0 {
		d = e
		goto a
	}
	an = X + 1
	goto ay
Q:
	H = -2
	goto R
aB:
	aW = 8
	bX = m.G1
	bY = m.G0
	aX = 32
	s = bY - aX
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = H
	bZ = m.G2
	a1 = base.I64_extend_i32_u(bZ+aX) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = a1 | base.I64_extend_i32_u(s+aW)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = a1 | base.I64_extend_i32_u(s+12)
	b0 = m.G1
	Fn217(m, b0+1375, s+16, bX+596856)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cv = m.G1
	cw = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, cv+476208, 1)
	a = m.M
	if cw != 0 {
		d = e
		goto a
	}
	goto c
	goto c
}
func Fn3930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bS, b, d, E, bT, aD, Q, bU, aE, bV, k, F, aF, aG, bW, bX int32
	var l, J, bY, n, R, aH, aI, bZ, aJ, aK, S, T, b0, b1, b2, b3 int32
	var G, c, b4, b5, b6, aL, K, aM, b7, b8, b9, U, aN, aO, aP, aQ int32
	var aR, aS, ca, V, aT, aU, cb, aV, aW, H, aX, aY, aZ, cc, cd, o int32
	var y, z, W, L, ce, a0, p, a1, X, a2, cf, a3, cg, e, ch, a4 int32
	var ci, f, Y, Z, aa, cj, a5, ck, q, ab, a6, a7, cl, a8, a9, ac int32
	var ad, cm, cn, co, cp, cq, cr, ae, af, ba, bb, bc, bd, cs, ct, cu int32
	var cv, cw, be, r, A, B, ag, N, cx, bf, s, bg, ah, bh, cy, bi int32
	var cz, g, cA, bj, cB, h, ai, aj, ak, cC, bk, cD, t, al, bl, bm int32
	var cE, bn, bo, am, an, cF, cG, cH, cI, cJ, cK, ao, ap, bp, bq, br int32
	var cL, cM, cN, bs, bt, C, bu, bv, cO, O, cP, u, aq, bw, bx, cQ int32
	var by, bz, ar, as, cR, cS, cT, cU, bA, bB, cV, bC, bD, bE, cW, I int32
	var v, D, at, P, cX, cY, bF, w, bG, au, bH, cZ, c0, bI, c1, i int32
	var c2, bJ, c3, j, av, aw, ax, c4, bK, c5, x, ay, bL, bM, c6, bN int32
	var bO, az, aA, c7, c8, c9, da, db, dc, aB, aC, bP, bQ, bR int32
	var dd, de int64
	bS = m.G0
	b = bS - 64
	m.G0 = b
	if l4 == l5 {
		goto d
	}
	d = l4
z:
	E = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if E <= -1 {
		goto A
	}
	k = d + 1
	F = E & 255
c:
	switch F + -9 {
	case 0, 1, 4:
		goto B
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto C
	case 26:
		goto D
	default:
	}
	if F == 63 {
		goto E
	}
C:
	aG = m.G1
	Fn217(m, aG+476363, 135, aG+596632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0+bQ))) = bR
	m.G0 = b + 64
	return
f:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cO != C {
		goto g
	}
	O = 1
	cP = m.G0
	u = cP - 16
	m.G0 = u
	aq = O + C
	if uint32(O) <= uint32(aq) {
		goto F
	}
	bw = 0
	Fn257(m, bw, bw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cN = m.G1
	Fn2785(m, c, G, 0, l3, cN+596056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bs = cM
	bt = cL
	C = br
	bu = 1
	bv = l
	goto f
j:
	bQ = 8
	bR = bq
	goto e
E:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bX != l {
		goto k
	}
	J = 1
	bY = m.G0
	n = bY - 16
	m.G0 = n
	R = J + l
	if uint32(J) <= uint32(R) {
		goto G
	}
	aH = 0
	Fn257(m, aH, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = k
	bt = l5
	C = bW
	bu = 0
	bv = 0
	goto f
d:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = aF
	bq = aF
	goto j
A:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aD = bT & 63
	Q = E & 31
	if !(4294967263 < uint32(E)) {
		k = d + 2
		F = Q<<6 | aD
		goto c
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aE = aD<<6 | bU&63
	if !(4294967280 <= uint32(E)) {
		k = d + 3
		F = aE | Q<<12
		goto c
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	k = d + 4
	F = aE<<6 | bV&63 | Q<<18&1835008
	goto c
B:
	if k != l5 {
		d = k
		goto z
	}
	goto d
k:
	G = l + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = 63
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = dd
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(base.B2i32(b5 == 0))
	b6 = m.G1
	if l2&255 == 2 {
		goto H
	}
	aL = 476236
I:
	K = b6 + aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aM == 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(l3) <= uint32(l) {
		goto J
	}
	if l3 == G {
		goto l
	}
	goto h
G:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = 8
	aK = aI << 1
	if uint32(R) < uint32(aK) {
		goto K
	}
	S = R
L:
	if uint32(S) < uint32(aJ) {
		goto M
	}
	T = S
N:
	Fn3910(m, n+4, aI, bZ, T, J, J)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b0 != 1 {
		goto O
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, b1, b2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	S = aK
	goto L
M:
	T = aJ
	goto N
O:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b3
	m.G0 = n + 16
	goto k
H:
	aL = 476220
	goto I
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bq = 0
	goto j
n:
	bb = G
	bc = c
P:
	Fn3934(m, b+40, b+20)
	a = m.M
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if bd == 2 {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cu = *(*int32)(unsafe.Add(a, uint32(b7)+20))
	m.T0[cu].(func(*base.Module, int32, int32, int32, int32))(m, b+52, aM, cs, ct)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	be = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = cv
	A = be
	B = bb
	ag = bc
Q:
	if r == 0 {
		goto R
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if base.I32_extend8_s(N) <= -1 {
		goto o
	}
	cx = *(*int32)(unsafe.Add(a, uint32(K+int32(uint32(N)>>3)&28)))
	if int32(uint32(cx)>>(uint(N)%32))&1 != 0 {
		goto o
	}
	bf = 1
	s = bf
S:
	if r != s {
		goto T
	}
	h = r
	ai = 0
	aj = A
	ak = bf
p:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) <= uint32(cC-B) {
		ao = B
		ap = ag
		goto q
	}
	bk = 1
	cD = m.G0
	t = cD - 16
	m.G0 = t
	al = h + B
	if uint32(h) <= uint32(al) {
		goto U
	}
	bl = 0
	Fn257(m, bl, bl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aX = G
	aY = c
V:
	Fn3934(m, b+40, b+20)
	a = m.M
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if aZ == 2 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	o = cc
	y = cd
	z = aX
	W = aY
W:
	if o == 0 {
		goto X
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.I32_extend8_s(L) <= -1 {
		goto r
	}
	ce = *(*int32)(unsafe.Add(a, uint32(K+int32(uint32(L)>>3)&28)))
	if int32(uint32(ce)>>(uint(L)%32))&1 != 0 {
		goto r
	}
	a0 = 1
	p = a0
Y:
	if o != p {
		goto Z
	}
	f = o
	Y = 0
	Z = y
	aa = a0
s:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(f) <= uint32(cj-z) {
		ae = z
		af = W
		goto t
	}
	a5 = 1
	ck = m.G0
	q = ck - 16
	m.G0 = q
	ab = f + z
	if uint32(f) <= uint32(ab) {
		goto aa
	}
	a6 = 0
	Fn257(m, a6, a6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	switch l3 + -3 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	default:
		goto b
	}
J:
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(c+l3))))
	if b8 < -64 {
		goto h
	}
	goto l
a:
	if H == 0 {
		goto n
	}
	goto b
ae:
	if uint32(aS) < 26228 {
		goto af
	}
	aW = 1
ag:
	H = aW
	goto a
ad:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = 8
	aU = int32(uint32((V^base.I32_rotr(V, int32(16)))&-16711936)>>(uint(aT)%32)) ^ base.I32_rotr(V, aT)
	if aU != 1752462448 {
		goto ah
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	H = cb + -115
	goto a
ab:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aR = 8
	aS = (aQ<<(uint(aR)%32) | int32(uint32(aQ)>>(uint(aR)%32))) & 65535
	if aS != 26228 {
		goto ae
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	H = ca + -112
	goto a
ac:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b9 == 1886680168 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = 8
	aO = int32(uint32((U^base.I32_rotr(U, int32(16)))&-16711936)>>(uint(aN)%32)) ^ base.I32_rotr(U, aN)
	aP = 1718185061
	H = base.B2i32(uint32(aP) < uint32(aO)) - base.B2i32(uint32(aO) < uint32(aP))
	goto a
ah:
	if uint32(aU) < 1752462448 {
		goto ai
	}
	aV = 1
aj:
	H = aV
	goto a
ai:
	aV = -1
	goto aj
af:
	aW = -1
	goto ag
r:
	a4 = 3
	ci = m.G1
	f = a4
	Y = o + -1
	Z = ci + 203716 + L*a4
	aa = y + 1
	goto s
u:
	if uint32(o) <= uint32(p+-1) {
		goto ak
	}
	f = p
	Y = o - p
	Z = y
	aa = a1
	goto s
X:
	if aZ&1 == 0 {
		aX = z
		aY = W
		goto V
	}
	br = z
	goto i
Z:
	a1 = y + p
	X = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	if X <= -1 {
		goto u
	}
	a2 = 1
	cf = *(*int32)(unsafe.Add(a, uint32(K+int32(uint32(X)>>3)&536870908)))
	if int32(uint32(cf)>>(uint(X)%32))&a2 == 0 {
		p = p + a2
		goto Y
	}
	goto u
ak:
	a3 = m.G1
	cg = m.G0
	e = cg - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a3 + 211082
	ch = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ch)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = a3 + 525388
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if f == 0 {
		goto al
	}
	base.MemoryCopy(m, af+ae, Z, f)
al:
	ba = ae + f
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ba
	o = Y
	y = aa
	z = ba
	W = af
	goto W
am:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = cr
	af = cq
	goto t
aa:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = 8
	a9 = a7 << 1
	if uint32(ab) < uint32(a9) {
		goto an
	}
	ac = ab
ao:
	if uint32(ac) < uint32(a8) {
		goto ap
	}
	ad = ac
aq:
	Fn3910(m, q+4, a7, cl, ad, a5, a5)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cm != 1 {
		goto ar
	}
	cn = *(*int32)(unsafe.Add(a, uint32(q)+8))
	co = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, cn, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	ac = a9
	goto ao
ap:
	ad = a8
	goto aq
ar:
	cp = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cp
	m.G0 = q + 16
	goto am
o:
	bj = 3
	cB = m.G1
	h = bj
	ai = r + -1
	aj = cB + 203716 + N*bj
	ak = A + 1
	goto p
v:
	if uint32(r) <= uint32(s+-1) {
		goto as
	}
	h = s
	ai = r - s
	aj = A
	ak = bg
	goto p
R:
	if cw < 1 {
		goto at
	}
	m.Env.Free(m, be)
	a = m.M
at:
	if bd&1 == 0 {
		bb = B
		bc = ag
		goto P
	}
	br = B
	goto i
T:
	bg = A + s
	ah = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	if ah <= -1 {
		goto v
	}
	bh = 1
	cy = *(*int32)(unsafe.Add(a, uint32(K+int32(uint32(ah)>>3)&536870908)))
	if int32(uint32(cy)>>(uint(ah)%32))&bh == 0 {
		s = s + bh
		goto S
	}
	goto v
as:
	bi = m.G1
	cz = m.G0
	g = cz - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bi + 211082
	cA = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(cA)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bi + 525388
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2772(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if h == 0 {
		goto au
	}
	base.MemoryCopy(m, ap+ao, aj, h)
au:
	bp = ao + h
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bp
	r = ai
	A = ak
	B = bp
	ag = ap
	goto Q
av:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = cK
	ap = cJ
	goto q
U:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = 8
	bo = bm << 1
	if uint32(al) < uint32(bo) {
		goto aw
	}
	am = al
ax:
	if uint32(am) < uint32(bn) {
		goto ay
	}
	an = am
az:
	Fn3910(m, t+4, bm, cE, an, bk, bk)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cF != 1 {
		goto aA
	}
	cG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn257(m, cG, cH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	am = bo
	goto ax
ay:
	an = bn
	goto az
aA:
	cI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cI
	m.G0 = t + 16
	goto av
g:
	bA = C + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cV = 35
	*(*uint8)(unsafe.Add(a, uint32(bB+C))) = uint8(cV)
	de = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bs
	bC = bA
	bD = bB
aB:
	Fn3932(m, b+8, b+20)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bE == 0 {
		goto aC
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = bC
	v = cW
	D = bE
	at = bD
aD:
	if v == 0 {
		bC = I
		bD = at
		goto aB
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if base.I32_extend8_s(P) <= -1 {
		goto w
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX+476252+int32(uint32(P)>>3)&28)))
	if int32(uint32(cY)>>(uint(P)%32))&1 != 0 {
		goto w
	}
	bF = 1
	w = bF
aE:
	if v != w {
		goto aF
	}
	j = v
	av = 0
	aw = D
	ax = bF
x:
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(j) <= uint32(c4-I) {
		aB = I
		aC = at
		goto y
	}
	bK = 1
	c5 = m.G0
	x = c5 - 16
	m.G0 = x
	ay = j + I
	if uint32(j) <= uint32(ay) {
		goto aG
	}
	bL = 0
	Fn257(m, bL, bL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	goto g
F:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = 8
	bz = bx << 1
	if uint32(aq) < uint32(bz) {
		goto aI
	}
	ar = aq
aJ:
	if uint32(ar) < uint32(by) {
		goto aK
	}
	as = ar
aL:
	Fn3910(m, u+4, bx, cQ, as, O, O)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cR != 1 {
		goto aM
	}
	cS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn257(m, cS, cT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	ar = bz
	goto aJ
aK:
	as = by
	goto aL
aM:
	cU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cU
	m.G0 = u + 16
	goto aH
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0))) = bu
	bQ = 12
	bR = C
	goto e
w:
	bJ = 3
	c3 = m.G1
	j = bJ
	av = v + -1
	aw = c3 + 203716 + P*bJ
	ax = D + 1
	goto x
aN:
	if uint32(v) <= uint32(w+-1) {
		goto aO
	}
	j = w
	av = v - w
	aw = D
	ax = bG
	goto x
aF:
	bG = D + w
	au = int32(*(*int8)(unsafe.Add(a, uint32(bG))))
	if au <= -1 {
		goto aP
	}
	bH = 1
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ+476252+int32(uint32(au)>>3)&536870908)))
	if int32(uint32(c0)>>(uint(au)%32))&bH == 0 {
		w = w + bH
		goto aE
	}
aP:
	goto aN
aO:
	bI = m.G1
	c1 = m.G0
	i = c1 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bI + 211082
	c2 = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(c2)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bI + 525388
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2772(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if j == 0 {
		goto aQ
	}
	base.MemoryCopy(m, aC+aB, aw, j)
aQ:
	bP = aB + j
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bP
	I = bP
	v = av
	D = ax
	at = aC
	goto aD
aR:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = dc
	aC = db
	goto y
aG:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = 8
	bO = bM << 1
	if uint32(ay) < uint32(bO) {
		goto aS
	}
	az = ay
aT:
	if uint32(az) < uint32(bN) {
		goto aU
	}
	aA = az
aV:
	Fn3910(m, x+4, bM, c6, aA, bK, bK)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if c7 != 1 {
		goto aW
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn257(m, c8, c9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	az = bO
	goto aT
aU:
	aA = bN
	goto aV
aW:
	da = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = da
	m.G0 = x + 16
	goto aR
}
