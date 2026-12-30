//go:build !arm64 && !amd64

package p40

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p39"
	"unsafe"
)

func Fn232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aK, b, h, e, aL, aM, aN, aO, aP, aQ, Z, i, aR, aS, aT, aa int32
	var f, aU, J, ab, g, aV, aW, aX, K, ac, r, L, aY, aZ, ad, w int32
	var ae, s, p, z, af, N, a0, a1, a2, ag, A, ah, t, a3, a4, a5 int32
	var ai, a6, O, a7, a8, aj, j, a9, ba, ak, bb, al, bc, bd, u, P int32
	var am, be, bf, bg, an, ao, bh, v, Q, ap, bi, bj, bk, aq, ar, bl int32
	var B, bm, q, R, as, bn, at, S, bo, bp, bq, br, bs, T, au, av int32
	var bt, bu, bv, bw, bx, aw, k, by, bz, bA, bB, bC, l, n, ax, bD int32
	var C, bE, c, bF, bG, bH, bI, bJ, bK, bL, U, bM, ay, az, V, x int32
	var W, aA, D, aB, E, bN, bO, bP, bQ, X, Y, bR, bS, aC, bT, F int32
	var bU, d, bV, bW, bX, bY, bZ, b0, b1, b2, b3, o int32
	var aD, b4, b5, b6, b7, aE, b8, b9, ca, cb, cc, cd, ce, cf, aF, G int64
	var aG, aH, H, I, aI, aJ, cg, ch, ci, cj, y int64
	aK = m.G0
	b = aK - 304
	m.G0 = b
	if l2 == 0 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e == 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	if l5 == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aL
	if e == 1 {
		goto b
	}
	if h == 1 {
		goto b
	}
	if l5 == 1 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aM
	if e == 2 {
		goto b
	}
	if h == 2 {
		goto b
	}
	if l5 == 2 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = aN
	if e == 3 {
		goto b
	}
	if h == 3 {
		goto b
	}
	if l5 == 3 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = aO
	if e == 4 {
		goto b
	}
	if h == 4 {
		goto b
	}
d:
	aP = m.G1
	aQ = m.G0
	Z = 32
	i = aQ - Z
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l5
	aR = m.G2
	aD = base.I64_extend_i32_u(aR+Z) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aD | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aD | base.I64_extend_i32_u(i+12)
	aS = m.G1
	Fn217(m, aS+1375, i+16, aP+493520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if uint32(h) <= uint32(e) {
		goto n
	}
	aa = b + 8
	Fn235(m, aa, l1, h)
	a = m.M
	o = aa
e:
	cg = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cj
	y = 1
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 304
	return
m:
	aT = m.G1
	Fn167(m, aT+526140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if l3 == 0 {
		l = h
		goto g
	}
	f = b + 48
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l3
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = b + 272
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = l3
	ac = 4
	r = J
h:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = L
	aY = m.Env.PyDict_Next(m, K, b+176, b+184, b+224)
	a = m.M
	if aY == L {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aZ + -1
	ad = *(*int32)(unsafe.Add(a, uint32(b)+224))
	w = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ae
	s = m.Env.PyUnicode_AsUTF8AndSize(m, w, b+224)
	a = m.M
	if s == ae {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ab == 0 {
		goto q
	}
	z = aX
	af = ab * 12
	N = 0
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if a0 != p {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	a2 = m.Env.Memcmp(m, a1, s, p)
	a = m.M
	if a2 == 0 {
		goto t
	}
s:
	ag = af + -12
	if ag != 0 {
		z = z + 12
		af = ag
		N = N + 1
		goto r
	}
q:
	if e == 0 {
		goto u
	}
	A = aW
	ah = e << 3
	t = 0
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if a3 != p {
		goto w
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	a5 = m.Env.Memcmp(m, a4, s, p)
	a = m.M
	if a5 == 0 {
		goto x
	}
w:
	ai = ah + -8
	if ai != 0 {
		A = A + 8
		ah = ai
		t = t + 1
		goto v
	}
	Fn236(m, b+272, l1, w)
	a = m.M
	b4 = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f))) = b7
a:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if b2 == 0 {
		o = f
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	m.Env.Free(m, b3)
	a = m.M
	o = f
	goto e
y:
	Fn238(m, b+48, l1, s, p)
	a = m.M
	goto a
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(n) <= uint32(l) {
		goto i
	}
	if uint32(l5) < uint32(n) {
		goto z
	}
	ax = 2
	U = l << (uint(ax) % 32)
A:
	bM = *(*int32)(unsafe.Add(a, uint32(l4+U)))
	if bM == 0 {
		goto B
	}
	ay = U + 4
	if n<<(uint(ax)%32) == ay {
		goto i
	}
	U = ay
	goto A
j:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+172))
	K = bC
	goto h
C:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+164))
	m.Env.Free(m, bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = bB
	goto g
D:
	bw = m.G1
	bx = m.G0
	aw = 32
	k = bx - aw
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	by = m.G2
	aF = base.I64_extend_i32_u(by+aw) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aF | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aF | base.I64_extend_i32_u(k+12)
	bz = m.G1
	Fn217(m, bz+1375, k+16, bw+493488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bu != 0 {
		goto C
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = bv
	goto g
u:
	Fn236(m, b+272, l1, w)
	a = m.M
	cc = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f))) = cf
	goto a
F:
	Fn236(m, b+232, l1, w)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bh == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if Q == 0 {
		goto G
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if ap == 0 {
		goto H
	}
	m.T0[ap].(func(*base.Module, int32))(m, Q)
	a = m.M
H:
	bi = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bi == 0 {
		goto c
	}
	m.Env.Free(m, Q)
	a = m.M
c:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if r != bl {
		T = ac
		goto k
	}
	B = b + 160
	bm = m.G0
	q = bm - 16
	m.G0 = q
	R = 4
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	bn = *(*int32)(unsafe.Add(a, uint32(B)+4))
	at = as << 1
	if uint32(R) < uint32(at) {
		goto I
	}
	S = R
J:
	Fn2967(m, q+R, as, bn, S, 4, 8)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bo != 1 {
		goto K
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, bp, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn239(m, b+192)
	a = m.M
	Fn236(m, b+272, l1, w)
	a = m.M
	b8 = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f))) = cb
	bd = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bd == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+216))
	P = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if P == 0 {
		goto L
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if am == 0 {
		goto M
	}
	m.T0[am].(func(*base.Module, int32))(m, P)
	a = m.M
M:
	be = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if be == 0 {
		goto a
	}
	m.Env.Free(m, P)
	a = m.M
	goto a
x:
	if uint32(t) < uint32(aV) {
		goto F
	}
	if uint32(l5) <= uint32(t) {
		goto D
	}
	al = l4 + t<<2
	bc = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ad
	if bc == 0 {
		goto j
	}
	Fn238(m, b+48, l1, s, p)
	a = m.M
	goto a
t:
	O = N + e
	if uint32(O) < uint32(l5) {
		goto N
	}
	a7 = m.G1
	a8 = m.G0
	aj = 32
	j = a8 - aj
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = O
	a9 = m.G2
	aE = base.I64_extend_i32_u(a9+aj) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aE | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aE | base.I64_extend_i32_u(j+12)
	ba = m.G1
	Fn217(m, ba+1375, j+16, a7+493472)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if r == 0 {
		goto E
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn237(m, b+48, l1, a6, r)
	a = m.M
	goto a
N:
	ak = l4 + O<<2
	bb = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ad
	if bb != 0 {
		goto y
	}
	goto j
L:
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[0])))
	if !(0 < bg) {
		Fn224(m, u)
		a = m.M
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
G:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[0])))
	if !(0 < bk) {
		Fn224(m, v)
		a = m.M
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
k:
	au = T + r<<3
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(au))) = s
	av = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = av
	bt = *(*int32)(unsafe.Add(a, uint32(b)+172))
	K = bt
	ac = T
	r = av
	goto h
O:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+164))
	T = bs
	goto k
I:
	S = at
	goto J
K:
	br = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = S
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = br
	m.G0 = q + 16
	goto O
i:
	if uint32(l5) < uint32(e) {
		goto P
	}
	H = 0
	az = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	V = l5 - e
	if uint32(az) < uint32(V) {
		goto Q
	}
	x = V
R:
	if x == 0 {
		y = H
		goto f
	}
	W = l4 + e<<2
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if x == 1 {
		Y = 0
		goto S
	}
	D = aA + 20
	aB = 0
	E = W
T:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(D+-12))))
	if bN == 0 {
		goto U
	}
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if bO == 0 {
		goto l
	}
U:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bP != 1 {
		goto V
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if bQ == 0 {
		goto l
	}
V:
	X = aB + 2
	if x&6 != X {
		D = D + 24
		aB = X
		E = E + 8
		goto T
	}
	if x&1 == 0 {
		y = H
		goto f
	}
	Y = X
S:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aA+Y*12)+8)))
	if bR != 1 {
		y = H
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(W+Y<<2)))
	if bS != 0 {
		y = H
		goto f
	}
l:
	aC = b + 128
	Fn243(m, aC, l1, W, V)
	a = m.M
	o = aC
	goto e
z:
	bD = m.G1
	C = bD + 495892
	bE = m.G0
	c = bE - 32
	m.G0 = c
	if uint32(l5) < uint32(l) {
		goto W
	}
	if uint32(l5) < uint32(n) {
		goto X
	}
	bF = m.G2
	G = base.I64_extend_i32_u(bF+32) << 32
	if uint32(l) <= uint32(n) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G | base.I64_extend_i32_u(c+8)
	bG = m.G1
	Fn217(m, bG+1206, c+16, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G | base.I64_extend_i32_u(c+8)
	bL = m.G1
	Fn217(m, bL+1881, c+16, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l5
	bJ = m.G2
	aH = base.I64_extend_i32_u(bJ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aH | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH | base.I64_extend_i32_u(c+8)
	bK = m.G1
	Fn217(m, bK+1881, c+16, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l5
	bH = m.G2
	aG = base.I64_extend_i32_u(bH+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aG | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aG | base.I64_extend_i32_u(c+8)
	bI = m.G1
	Fn217(m, bI+1824, c+16, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn242(m, b+88, l1, l4, l5)
	a = m.M
	o = b + 88
	goto e
P:
	bT = m.G1
	F = bT + 495876
	bU = m.G0
	d = bU - 32
	m.G0 = d
	if uint32(l5) < uint32(e) {
		goto Z
	}
	if uint32(l5) < uint32(l5) {
		goto aa
	}
	bV = m.G2
	I = base.I64_extend_i32_u(bV+32) << 32
	if uint32(e) <= uint32(l5) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = I | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I | base.I64_extend_i32_u(d+8)
	bW = m.G1
	Fn217(m, bW+1206, d+16, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	x = az
	goto R
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = I | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I | base.I64_extend_i32_u(d+8)
	b1 = m.G1
	Fn217(m, b1+1881, d+16, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l5
	bZ = m.G2
	aJ = base.I64_extend_i32_u(bZ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aJ | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aJ | base.I64_extend_i32_u(d+8)
	b0 = m.G1
	Fn217(m, b0+1881, d+16, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l5
	bX = m.G2
	aI = base.I64_extend_i32_u(bX+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aI | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aI | base.I64_extend_i32_u(d+8)
	bY = m.G1
	Fn217(m, bY+1824, d+16, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aQ, b, d, o, aR, T, aS, aT, U, V, W, t, u, X, Y, F int32
	var Z, aU, aV, e, aa, aW, v, w, p, f, k, aX, G, aY, x, aZ int32
	var h, H, ab, a0, ac, I, a1, a2, a3, a4, a5, q, a6, c, ad, a7 int32
	var ae, af, a8, a9, ag, ba, ah, bb, ai, bc, bd, be, bf, bg, aj, bh int32
	var J, y, bi, i, K, ak, al, bj, am, an, L, N, bk, bl, bm, bn int32
	var bo, O, bp, bq, br, ao, ap, bs, bt, aq, z, A, ar, as, at, au int32
	var av, aw, ax, B, C, ay, az, aA, aB, aC, aD, aE, aF, l, aG, aH int32
	var P, D, r, g, n, bu, Q, bv, E, bw, j, R, aI, bx, aJ, S int32
	var by, bz, bA, bB, bC, s, bD, aK, aL, aM, aN, aO int32
	var aP, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int64
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if aR == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == T {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	aS = m.G2
	aP = base.I64_extend_i32_u(aS+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP | base.I64_extend_i32_u(b+4)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP | base.I64_extend_i32_u(b+84)
	aT = m.G1
	U = 8
	Fn214(m, b+44, aT+718, b+U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	V = b + 40
	Fn548(m, l0+U, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn422(m, V)
	a = m.M
c:
	m.G0 = b + 96
	return
h:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= W {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
s:
	t = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	u = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if u == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741824 <= X {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = X + 1
i:
	if t == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Y + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1 + 28
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z == F {
		P = F
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	e = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aa = 0
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	v = aa
	w = aa
	p = aV
t:
	if o != v {
		goto u
	}
	f = m.Env.Malloc(m, int32(47))
	a = m.M
	if f == 0 {
		goto v
	}
	k = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(f)+39)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(f))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 201863462912
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = -4294967249
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if aX != 0 {
		goto w
	}
	Fn422(m, b+40)
	a = m.M
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	Fn411(m, b+8)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto c
	}
x:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
a:
	Fn411(m, b+8)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto c
	}
	goto x
y:
	Fn194(m, 1, 45)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aM = m.G1
	Fn217(m, aM+211340, 81, aM+494272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn194(m, 1, 47)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if uint32(o) <= uint32(P) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d+P<<2+16)))
	r = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < r {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = r + 1
	if r == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	if r != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
e:
	g = m.Env.Malloc(m, int32(45))
	a = m.M
	if g == 0 {
		goto y
	}
	n = m.G1
	bT = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(g)+37)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(g))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 193273528320
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = -4294967251
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if bu != 0 {
		goto A
	}
	Fn422(m, b+40)
	a = m.M
	goto d
B:
	P = aG
	goto k
u:
	c = *(*int32)(unsafe.Add(a, uint32(d+w+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
C:
	Fn520(m, b+40, b+8, v)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a7 == 0 {
		goto D
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		av = c
		goto l
	}
	goto a
w:
	G = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if G != aY {
		goto m
	}
	x = l3 + 144
	aZ = m.G0
	h = aZ - 16
	m.G0 = h
	H = 4
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ac = ab << 1
	if uint32(H) < uint32(ac) {
		goto E
	}
	I = H
F:
	Fn259(m, h+H, ab, a0, I, 4, 36)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a1 != 1 {
		goto G
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, a2, a3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = G + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	q = a5 + G*36
	bK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(q))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bN
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = a6
	goto d
E:
	I = ac
	goto F
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = I
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = a4
	m.G0 = h + 16
	goto m
b:
	aG = v + 1
	aH = w + 4
	if Z<<2 != aH {
		v = aG
		w = aH
		p = l
		goto t
	}
	goto B
n:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	l = aF
	goto b
H:
	B = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = ag
	C = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = ah
	if C == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = az
	if az != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	aA = 2
	if B == 0 {
		l = aA
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		l = aA
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	aD = 2
	if aC != 0 {
		l = aD
		goto b
	}
	aE = B
	aF = aD
	goto n
I:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		l = p
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax == 0 {
		aE = c
		aF = p
		goto n
	}
	l = p
	goto b
l:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto a
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a8 != 1 {
		goto I
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = ba
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = a9
	bb = *(*int32)(unsafe.Add(a, uint32(aU+w)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	ai = bb + 8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if bc != 1 {
		aj = ai
		goto J
	}
	bd = m.G1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[13]))))
	if be == 3 {
		goto K
	}
	Fn406(m)
	a = m.M
K:
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[14])))
	aj = bg + 8
J:
	if aW&1 != 0 {
		goto z
	}
	if p&255 == 1 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bh != J {
		O = J
		goto p
	}
	y = 1
	bi = m.G0
	i = bi - 16
	m.G0 = i
	K = y + J
	if uint32(y) <= uint32(K) {
		goto L
	}
	ak = 0
	Fn257(m, ak, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	br = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(br)
	Fn618(m, b+84, aj, b+40, e, l3)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bs == -1 {
		goto H
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bt
	bS = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bS
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq
	z = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = ag
	A = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = ah
	if A == aq {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	if z == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = au
	if au != 0 {
		goto a
	}
	av = z
	goto l
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O + 1
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bq = 44
	*(*uint8)(unsafe.Add(a, uint32(bp+O))) = uint8(bq)
	goto o
M:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = bo
	goto p
L:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = 8
	an = al << 1
	if uint32(K) < uint32(an) {
		goto N
	}
	L = K
O:
	if uint32(L) < uint32(am) {
		goto P
	}
	N = L
Q:
	Fn259(m, i+4, al, bj, N, y, y)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bk != 1 {
		goto R
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, bl, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	L = an
	goto O
P:
	N = am
	goto Q
R:
	bn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bn
	m.G0 = i + 16
	goto M
A:
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if Q != bv {
		goto r
	}
	E = l3 + 144
	bw = m.G0
	j = bw - 16
	m.G0 = j
	R = 4
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	bx = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aJ = aI << 1
	if uint32(R) < uint32(aJ) {
		goto S
	}
	S = R
T:
	Fn259(m, j+R, aI, bx, S, 4, 36)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if by != 1 {
		goto U
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, bz, bA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = Q + 1
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	s = bC + Q*36
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(s))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = b2
	bD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = bD
	goto d
S:
	S = aJ
	goto T
U:
	bB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = S
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bB
	m.G0 = j + 16
	goto r
}
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aY, b, aZ, a0, O, P, a1, a2, a3, i, a4, q, A, n, B, Q int32
	var a5, f, a6, a7, o, R, g, h, C, r, a8, a9, ba, bb, bc, S int32
	var bd, T, e, be, c, U, V, bf, W, bg, X, bh, Y, Z, aa, ab int32
	var ac, ad, ae, af, bi, ag, ah, ai, bj, bk, bl, aj, ak, al, am, bm int32
	var bn, d, bo, bp, D, s, bq, j, E, an, ao, br, ap, aq, F, G int32
	var bs, bt, bu, bv, bw, H, bx, by, bz, ar, bA, I, t, bB, k, J int32
	var as, at, bC, au, av, K, L, bD, bE, bF, bG, bH, N, bI, bJ, aw int32
	var ax, u, v, ay, az, aA, aB, w, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, l, aM, aN, x, y, aO, aP, aQ, aR, z, aS, aT, aU, aV int32
	var p, aW, aX int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, b2, b3, b4 int64
	aY = m.G0
	b = aY - 160
	m.G0 = b
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+196)))
	if aZ != 0 {
		goto u
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+195)))
	if a0&1 == 0 {
		goto v
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
a:
	m.G0 = b + 160
	return
w:
	aX = m.G1
	Fn217(m, aX+211340, 81, aX+494400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O == 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = b + 120
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = 0
	A = 0
x:
	n = P + q
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741824 <= Q {
		f = B
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	f = a5
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	Fn545(m, b+112, a3, a2, b+4, l5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a6 != 1 {
		goto z
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bK
	Fn626(m, l0, b+8)
	a = m.M
d:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b:
	aW = q + 36
	if O*36 != aW {
		q = aW
		A = p
		goto x
	}
	goto n
A:
	x = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = ai
	y = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = ah
	if y == 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	if x == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = ag
	if z == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		p = c
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		p = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = c
	goto b
c:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		p = l
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		p = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = l
	goto b
B:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if bi != 0 {
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = f
	ah = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = h
	ai = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = g
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bj == 1 {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n+12)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(n+32))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+199)))
	if aj == 2 {
		goto D
	}
	ak = aj
E:
	if ak&3 == 1 {
		goto F
	}
	al = 0
G:
	am = P + (al + q)
	bm = *(*int32)(unsafe.Add(a, uint32(am+8)))
	bn = *(*int32)(unsafe.Add(a, uint32(am+4)))
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	if bo == 1 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bp != D {
		H = D
		goto p
	}
	s = 1
	bq = m.G0
	j = bq - 16
	m.G0 = j
	E = s + D
	if uint32(s) <= uint32(E) {
		goto H
	}
	an = 0
	Fn257(m, an, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a7 != 1 {
		l = A
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = R + 1
I:
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
	C = m.Env.PyObject_GetAttr(m, a4, o)
	a = m.M
	if C != 0 {
		c = C
		goto J
	}
	r = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if r == 0 {
		goto K
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[15])))
	if ba == 2 {
		goto L
	}
	Fn187(m, b+159)
	a = m.M
L:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[16])))
	if a9 == bc {
		goto M
	}
	S = 0
	bd = m.G0
	T = 48
	e = bd - T
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(S)
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(be)
	Fn3039(m, e+36, e+47)
	a = m.M
	bO = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = bR
	m.G0 = e + T
	bS = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bV
N:
	c = A
J:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto q
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if C != 0 {
		goto O
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bZ
	Fn626(m, l0, b+112)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
M:
	Fn193(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn189(m, b+80)
	a = m.M
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+194)))
	W = n + 28
	bg = *(*int32)(unsafe.Add(a, uint32(W)))
	if bg != 0 {
		goto P
	}
	X = 0
Q:
	Fn776(m, b+40, c, bf, a1, X)
	a = m.M
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if bh != 1 {
		goto B
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b3
	Fn626(m, l0, b+112)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto h
P:
	X = W
	goto Q
C:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if h == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if g == 0 {
		l = c
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		l = c
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		l = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = c
	goto c
D:
	ak = bl
	goto E
F:
	al = 16
	goto G
o:
	bz = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(bz)
	Fn647(m, b+112, d, bn, bm)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar != -1 {
		ax = ar
		goto s
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bA != I {
		N = I
		goto t
	}
	t = 1
	bB = m.G0
	k = bB - 16
	m.G0 = k
	J = t + I
	if uint32(t) <= uint32(J) {
		goto R
	}
	as = 0
	Fn257(m, as, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H + 1
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = 44
	*(*uint8)(unsafe.Add(a, uint32(bx+H))) = uint8(by)
	goto o
S:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = bw
	goto p
H:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = 8
	aq = ao << 1
	if uint32(E) < uint32(aq) {
		goto T
	}
	F = E
U:
	if uint32(F) < uint32(ap) {
		goto V
	}
	G = F
W:
	Fn259(m, j+4, ao, br, G, s, s)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bs != 1 {
		goto X
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, bt, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	F = aq
	goto U
V:
	G = ap
	goto W
X:
	bv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bv
	m.G0 = j + 16
	goto S
s:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
	u = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = ah
	v = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = ai
	if u == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	if v == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = ag
	if w == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N + 1
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = 58
	*(*uint8)(unsafe.Add(a, uint32(bI+N))) = uint8(bJ)
	Fn618(m, b+112, bk+8, b+8, d, l5)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aw == -1 {
		goto A
	}
	ax = aw
	goto s
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = bH
	goto t
R:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = 8
	av = at << 1
	if uint32(J) < uint32(av) {
		goto Z
	}
	K = J
aa:
	if uint32(K) < uint32(au) {
		goto ab
	}
	L = K
ac:
	Fn259(m, k+4, at, bC, L, t, t)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bD != 1 {
		goto ad
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, bE, bF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	K = av
	goto aa
ab:
	L = au
	goto ac
ad:
	bG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bG
	m.G0 = k + 16
	goto Y
}
func Fn682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aQ, b, d, o, aR, T, aS, aT, U, V, W, t, u, X, Y, F int32
	var Z, aU, aV, e, aa, aW, v, w, p, f, k, aX, G, aY, x, aZ int32
	var h, H, ab, a0, ac, I, a1, a2, a3, a4, a5, q, a6, c, ad, a7 int32
	var ae, af, a8, a9, ag, ba, ah, bb, ai, bc, bd, be, bf, bg, aj, bh int32
	var J, y, bi, i, K, ak, al, bj, am, an, L, N, bk, bl, bm, bn int32
	var bo, O, bp, bq, br, ao, ap, bs, bt, aq, z, A, ar, as, at, au int32
	var av, aw, ax, B, C, ay, az, aA, aB, aC, aD, aE, aF, l, aG, aH int32
	var P, D, r, g, n, bu, Q, bv, E, bw, j, R, aI, bx, aJ, S int32
	var by, bz, bA, bB, bC, s, bD, aK, aL, aM, aN, aO int32
	var aP, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int64
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if aR == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == T {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	aS = m.G2
	aP = base.I64_extend_i32_u(aS+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP | base.I64_extend_i32_u(b+4)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP | base.I64_extend_i32_u(b+84)
	aT = m.G1
	U = 8
	Fn214(m, b+44, aT+718, b+U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	V = b + 40
	Fn548(m, l0+U, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn422(m, V)
	a = m.M
c:
	m.G0 = b + 96
	return
h:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= W {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
s:
	t = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	u = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if u == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741824 <= X {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = X + 1
i:
	if t == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Y + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1 + 28
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z == F {
		P = F
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	e = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aa = 0
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	v = aa
	w = aa
	p = aV
t:
	if o != v {
		goto u
	}
	f = m.Env.Malloc(m, int32(47))
	a = m.M
	if f == 0 {
		goto v
	}
	k = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(f)+39)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(f))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 201863462912
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = -4294967249
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if aX != 0 {
		goto w
	}
	Fn422(m, b+40)
	a = m.M
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	Fn411(m, b+8)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto c
	}
x:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
a:
	Fn411(m, b+8)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto c
	}
	goto x
y:
	Fn194(m, 1, 45)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aM = m.G1
	Fn217(m, aM+211340, 81, aM+494272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn194(m, 1, 47)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if uint32(o) <= uint32(P) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d+P<<2+16)))
	r = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < r {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = r + 1
	if r == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	if r != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
e:
	g = m.Env.Malloc(m, int32(45))
	a = m.M
	if g == 0 {
		goto y
	}
	n = m.G1
	bT = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(g)+37)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(g))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 193273528320
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = -4294967251
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if bu != 0 {
		goto A
	}
	Fn422(m, b+40)
	a = m.M
	goto d
B:
	P = aG
	goto k
u:
	c = *(*int32)(unsafe.Add(a, uint32(d+w+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
C:
	Fn520(m, b+40, b+8, v)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a7 == 0 {
		goto D
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		av = c
		goto l
	}
	goto a
w:
	G = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if G != aY {
		goto m
	}
	x = l3 + 144
	aZ = m.G0
	h = aZ - 16
	m.G0 = h
	H = 4
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ac = ab << 1
	if uint32(H) < uint32(ac) {
		goto E
	}
	I = H
F:
	Fn259(m, h+H, ab, a0, I, 4, 36)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a1 != 1 {
		goto G
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, a2, a3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = G + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	q = a5 + G*36
	bK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(q))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bN
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = a6
	goto d
E:
	I = ac
	goto F
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = I
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = a4
	m.G0 = h + 16
	goto m
b:
	aG = v + 1
	aH = w + 4
	if Z<<2 != aH {
		v = aG
		w = aH
		p = l
		goto t
	}
	goto B
n:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	l = aF
	goto b
H:
	B = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = ag
	C = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = ah
	if C == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = az
	if az != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	aA = 2
	if B == 0 {
		l = aA
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		l = aA
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	aD = 2
	if aC != 0 {
		l = aD
		goto b
	}
	aE = B
	aF = aD
	goto n
I:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		l = p
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax == 0 {
		aE = c
		aF = p
		goto n
	}
	l = p
	goto b
l:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto a
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a8 != 1 {
		goto I
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = ba
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = a9
	bb = *(*int32)(unsafe.Add(a, uint32(aU+w)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	ai = bb + 8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if bc != 1 {
		aj = ai
		goto J
	}
	bd = m.G1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[13]))))
	if be == 3 {
		goto K
	}
	Fn406(m)
	a = m.M
K:
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[14])))
	aj = bg + 8
J:
	if aW&1 != 0 {
		goto z
	}
	if p&255 == 1 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bh != J {
		O = J
		goto p
	}
	y = 1
	bi = m.G0
	i = bi - 16
	m.G0 = i
	K = y + J
	if uint32(y) <= uint32(K) {
		goto L
	}
	ak = 0
	Fn257(m, ak, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	br = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(br)
	Fn620(m, b+84, aj, b+40, e, l3)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bs == -1 {
		goto H
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bt
	bS = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bS
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq
	z = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = ag
	A = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = ah
	if A == aq {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	if z == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = au
	if au != 0 {
		goto a
	}
	av = z
	goto l
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O + 1
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bq = 44
	*(*uint8)(unsafe.Add(a, uint32(bp+O))) = uint8(bq)
	goto o
M:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = bo
	goto p
L:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = 8
	an = al << 1
	if uint32(K) < uint32(an) {
		goto N
	}
	L = K
O:
	if uint32(L) < uint32(am) {
		goto P
	}
	N = L
Q:
	Fn259(m, i+4, al, bj, N, y, y)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bk != 1 {
		goto R
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, bl, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	L = an
	goto O
P:
	N = am
	goto Q
R:
	bn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bn
	m.G0 = i + 16
	goto M
A:
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if Q != bv {
		goto r
	}
	E = l3 + 144
	bw = m.G0
	j = bw - 16
	m.G0 = j
	R = 4
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	bx = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aJ = aI << 1
	if uint32(R) < uint32(aJ) {
		goto S
	}
	S = R
T:
	Fn259(m, j+R, aI, bx, S, 4, 36)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if by != 1 {
		goto U
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, bz, bA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = Q + 1
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	s = bC + Q*36
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(s))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = b2
	bD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = bD
	goto d
S:
	S = aJ
	goto T
U:
	bB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = S
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bB
	m.G0 = j + 16
	goto r
}
func Fn687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aY, b, aZ, a0, O, P, a1, a2, a3, i, a4, q, A, n, B, Q int32
	var a5, f, a6, a7, o, R, g, h, C, r, a8, a9, ba, bb, bc, S int32
	var bd, T, e, be, c, U, V, bf, W, bg, X, bh, Y, Z, aa, ab int32
	var ac, ad, ae, af, bi, ag, ah, ai, bj, bk, bl, aj, ak, al, am, bm int32
	var bn, d, bo, bp, D, s, bq, j, E, an, ao, br, ap, aq, F, G int32
	var bs, bt, bu, bv, bw, H, bx, by, bz, ar, bA, I, t, bB, k, J int32
	var as, at, bC, au, av, K, L, bD, bE, bF, bG, bH, N, bI, bJ, aw int32
	var ax, u, v, ay, az, aA, aB, w, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, l, aM, aN, x, y, aO, aP, aQ, aR, z, aS, aT, aU, aV int32
	var p, aW, aX int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, b2, b3, b4 int64
	aY = m.G0
	b = aY - 160
	m.G0 = b
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+196)))
	if aZ != 0 {
		goto u
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+195)))
	if a0&1 == 0 {
		goto v
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
a:
	m.G0 = b + 160
	return
w:
	aX = m.G1
	Fn217(m, aX+211340, 81, aX+494400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O == 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = b + 120
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = 0
	A = 0
x:
	n = P + q
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741824 <= Q {
		f = B
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	f = a5
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	Fn545(m, b+112, a3, a2, b+4, l5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a6 != 1 {
		goto z
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bK
	Fn626(m, l0, b+8)
	a = m.M
d:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b:
	aW = q + 36
	if O*36 != aW {
		q = aW
		A = p
		goto x
	}
	goto n
A:
	x = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = ai
	y = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = ah
	if y == 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	if x == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = ag
	if z == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		p = c
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		p = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = c
	goto b
c:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		p = l
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		p = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = l
	goto b
B:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if bi != 0 {
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = f
	ah = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = h
	ai = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = g
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bj == 1 {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n+12)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(n+32))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+199)))
	if aj == 2 {
		goto D
	}
	ak = aj
E:
	if ak&3 == 1 {
		goto F
	}
	al = 0
G:
	am = P + (al + q)
	bm = *(*int32)(unsafe.Add(a, uint32(am+8)))
	bn = *(*int32)(unsafe.Add(a, uint32(am+4)))
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	if bo == 1 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bp != D {
		H = D
		goto p
	}
	s = 1
	bq = m.G0
	j = bq - 16
	m.G0 = j
	E = s + D
	if uint32(s) <= uint32(E) {
		goto H
	}
	an = 0
	Fn257(m, an, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a7 != 1 {
		l = A
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = R + 1
I:
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
	C = m.Env.PyObject_GetAttr(m, a4, o)
	a = m.M
	if C != 0 {
		c = C
		goto J
	}
	r = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if r == 0 {
		goto K
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[15])))
	if ba == 2 {
		goto L
	}
	Fn187(m, b+159)
	a = m.M
L:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[16])))
	if a9 == bc {
		goto M
	}
	S = 0
	bd = m.G0
	T = 48
	e = bd - T
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(S)
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(be)
	Fn3039(m, e+36, e+47)
	a = m.M
	bO = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = bR
	m.G0 = e + T
	bS = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bV
N:
	c = A
J:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto q
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if C != 0 {
		goto O
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bZ
	Fn626(m, l0, b+112)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
M:
	Fn193(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn189(m, b+80)
	a = m.M
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+194)))
	W = n + 28
	bg = *(*int32)(unsafe.Add(a, uint32(W)))
	if bg != 0 {
		goto P
	}
	X = 0
Q:
	Fn776(m, b+40, c, bf, a1, X)
	a = m.M
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if bh != 1 {
		goto B
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b3
	Fn626(m, l0, b+112)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto h
P:
	X = W
	goto Q
C:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if h == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if g == 0 {
		l = c
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		l = c
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		l = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = c
	goto c
D:
	ak = bl
	goto E
F:
	al = 16
	goto G
o:
	bz = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(bz)
	Fn676(m, b+112, d, bn, bm)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar != -1 {
		ax = ar
		goto s
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bA != I {
		N = I
		goto t
	}
	t = 1
	bB = m.G0
	k = bB - 16
	m.G0 = k
	J = t + I
	if uint32(t) <= uint32(J) {
		goto R
	}
	as = 0
	Fn257(m, as, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H + 1
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = 44
	*(*uint8)(unsafe.Add(a, uint32(bx+H))) = uint8(by)
	goto o
S:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = bw
	goto p
H:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = 8
	aq = ao << 1
	if uint32(E) < uint32(aq) {
		goto T
	}
	F = E
U:
	if uint32(F) < uint32(ap) {
		goto V
	}
	G = F
W:
	Fn259(m, j+4, ao, br, G, s, s)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bs != 1 {
		goto X
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, bt, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	F = aq
	goto U
V:
	G = ap
	goto W
X:
	bv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bv
	m.G0 = j + 16
	goto S
s:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
	u = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = ah
	v = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = ai
	if u == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	if v == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = ag
	if w == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N + 1
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = 58
	*(*uint8)(unsafe.Add(a, uint32(bI+N))) = uint8(bJ)
	Fn620(m, b+112, bk+8, b+8, d, l5)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aw == -1 {
		goto A
	}
	ax = aw
	goto s
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = bH
	goto t
R:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = 8
	av = at << 1
	if uint32(J) < uint32(av) {
		goto Z
	}
	K = J
aa:
	if uint32(K) < uint32(au) {
		goto ab
	}
	L = K
ac:
	Fn259(m, k+4, at, bC, L, t, t)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bD != 1 {
		goto ad
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, bE, bF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	K = av
	goto aa
ab:
	L = au
	goto ac
ad:
	bG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bG
	m.G0 = k + 16
	goto Y
}
func Fn720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aO, b, aP, aQ, F, G, aR, aS, aT, i, aU, p, x, l, y, H int32
	var aV, f, aW, aX, n, I, g, h, z, q, aY, aZ, a0, a1, a2, J int32
	var a3, K, d, a4, c, L, N, a5, O, a6, P, a7, Q, R, S, T int32
	var U, V, W, X, a8, Y, Z, aa, a9, ba, ab, ac, ad, ae, bb, bc int32
	var af, bd, e, be, A, ag, ah, bf, j, B, ai, aj, bg, ak, al, C int32
	var D, bh, bi, bj, bk, bl, E, bm, bn, am, an, r, s, ao, ap, aq int32
	var ar, t, as, at, au, av, aw, ax, ay, az, aA, aB, k, aC, aD, bo int32
	var u, v, aE, aF, aG, aH, w, aI, aJ, aK, aL, o, aM, aN int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ int64
	aO = m.G0
	b = aO - 160
	m.G0 = b
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+196)))
	if aP != 0 {
		goto s
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+195)))
	if aQ&1 == 0 {
		goto t
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
a:
	m.G0 = b + 160
	return
u:
	aN = m.G1
	Fn217(m, aN+211340, 81, aN+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l6)))
	aS = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = b + 120
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = 0
	x = 0
v:
	l = G + p
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741824 <= H {
		f = y
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	f = aV
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	Fn545(m, b+112, aT, aS, b+4, l5)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aW != 1 {
		goto x
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+120))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	Fn626(m, l0, b+8)
	a = m.M
d:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b:
	aM = p + 36
	if F*36 != aM {
		p = aM
		x = o
		goto v
	}
	goto n
y:
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(bo)
	u = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = aa
	v = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = Z
	if v == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
	if u == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = Y
	if w == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		o = c
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		o = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = c
	goto b
c:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		o = k
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		o = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = k
	goto b
z:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if a8 != 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = f
	Z = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = h
	aa = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = g
	a9 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l+32))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+199)))
	if ab == 2 {
		goto B
	}
	ac = ab
C:
	if ac&3 == 1 {
		goto D
	}
	ad = 0
E:
	ae = G + (ad + p)
	bb = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	Fn708(m, b+112, l3, bb, bc)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if af != -1 {
		an = af
		goto o
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bd == 1 {
		goto u
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(be-A) {
		E = A
		goto p
	}
	ag = 2
	ah = 1
	bf = m.G0
	j = bf - 16
	m.G0 = j
	B = ag + A
	if uint32(ag) <= uint32(B) {
		goto F
	}
	ai = 0
	Fn257(m, ai, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aX != 1 {
		k = x
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
G:
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
	z = m.Env.PyObject_GetAttr(m, aU, n)
	a = m.M
	if z != 0 {
		c = z
		goto H
	}
	q = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if q == 0 {
		goto I
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[15])))
	if a0 == 2 {
		goto J
	}
	Fn187(m, b+159)
	a = m.M
J:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[16])))
	if aZ == a2 {
		goto K
	}
	J = 0
	a3 = m.G0
	K = 48
	d = a3 - K
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(J)
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(a4)
	Fn3039(m, d+36, d+47)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = bw
	m.G0 = d + K
	bx = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bA
L:
	c = x
H:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto q
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if z != 0 {
		goto M
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bE
	Fn626(m, l0, b+112)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
K:
	Fn193(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn189(m, b+80)
	a = m.M
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+194)))
	O = l + 28
	a6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a6 != 0 {
		goto N
	}
	P = 0
O:
	Fn776(m, b+40, c, a5, aR, P)
	a = m.M
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if a7 != 1 {
		goto z
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bI
	Fn626(m, l0, b+112)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto h
N:
	P = O
	goto O
A:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if h == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if g == 0 {
		k = c
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		k = c
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = c
	goto c
B:
	ac = ba
	goto C
D:
	ad = 16
	goto E
o:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	r = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = Z
	s = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = aa
	if r == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	if s == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = Y
	if t == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E + 2
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = 8250
	*(*uint16)(unsafe.Add(a, uint32(bm+E))) = uint16(bn)
	Fn621(m, b+112, a9+8, b+8, e, l5)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am == -1 {
		goto y
	}
	an = am
	goto o
P:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = bl
	goto p
F:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = 8
	al = aj << 1
	if uint32(B) < uint32(al) {
		goto Q
	}
	C = B
R:
	if uint32(C) < uint32(ak) {
		goto S
	}
	D = C
T:
	Fn259(m, j+4, aj, bg, D, ah, ah)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bh != 1 {
		goto U
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, bi, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	C = al
	goto R
S:
	D = ak
	goto T
U:
	bk = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bk
	m.G0 = j + 16
	goto P
}
func Fn747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aO, b, aP, aQ, F, G, aR, aS, aT, i, aU, p, x, l, y, H int32
	var aV, f, aW, aX, n, I, g, h, z, q, aY, aZ, a0, a1, a2, J int32
	var a3, K, d, a4, c, L, N, a5, O, a6, P, a7, Q, R, S, T int32
	var U, V, W, X, a8, Y, Z, aa, a9, ba, ab, ac, ad, ae, bb, bc int32
	var af, bd, e, be, A, ag, ah, bf, j, B, ai, aj, bg, ak, al, C int32
	var D, bh, bi, bj, bk, bl, E, bm, bn, am, an, r, s, ao, ap, aq int32
	var ar, t, as, at, au, av, aw, ax, ay, az, aA, aB, k, aC, aD, bo int32
	var u, v, aE, aF, aG, aH, w, aI, aJ, aK, aL, o, aM, aN int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ int64
	aO = m.G0
	b = aO - 160
	m.G0 = b
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+196)))
	if aP != 0 {
		goto s
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+195)))
	if aQ&1 == 0 {
		goto t
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
a:
	m.G0 = b + 160
	return
u:
	aN = m.G1
	Fn217(m, aN+211340, 81, aN+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l6)))
	aS = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = b + 120
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = 0
	x = 0
v:
	l = G + p
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741824 <= H {
		f = y
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	f = aV
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	Fn545(m, b+112, aT, aS, b+4, l5)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aW != 1 {
		goto x
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+120))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	Fn626(m, l0, b+8)
	a = m.M
d:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b:
	aM = p + 36
	if F*36 != aM {
		p = aM
		x = o
		goto v
	}
	goto n
y:
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(bo)
	u = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = aa
	v = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = Z
	if v == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
	if u == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = Y
	if w == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		o = c
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		o = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = c
	goto b
c:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		o = k
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		o = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = k
	goto b
z:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if a8 != 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = f
	Z = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = h
	aa = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = g
	a9 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l+32))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+199)))
	if ab == 2 {
		goto B
	}
	ac = ab
C:
	if ac&3 == 1 {
		goto D
	}
	ad = 0
E:
	ae = G + (ad + p)
	bb = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	Fn736(m, b+112, l3, bb, bc)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if af != -1 {
		an = af
		goto o
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bd == 1 {
		goto u
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(be-A) {
		E = A
		goto p
	}
	ag = 2
	ah = 1
	bf = m.G0
	j = bf - 16
	m.G0 = j
	B = ag + A
	if uint32(ag) <= uint32(B) {
		goto F
	}
	ai = 0
	Fn257(m, ai, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aX != 1 {
		k = x
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
G:
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
	z = m.Env.PyObject_GetAttr(m, aU, n)
	a = m.M
	if z != 0 {
		c = z
		goto H
	}
	q = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if q == 0 {
		goto I
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[15])))
	if a0 == 2 {
		goto J
	}
	Fn187(m, b+159)
	a = m.M
J:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[16])))
	if aZ == a2 {
		goto K
	}
	J = 0
	a3 = m.G0
	K = 48
	d = a3 - K
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(J)
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(a4)
	Fn3039(m, d+36, d+47)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = bw
	m.G0 = d + K
	bx = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bA
L:
	c = x
H:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto q
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if z != 0 {
		goto M
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bE
	Fn626(m, l0, b+112)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
K:
	Fn193(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn189(m, b+80)
	a = m.M
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+194)))
	O = l + 28
	a6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a6 != 0 {
		goto N
	}
	P = 0
O:
	Fn776(m, b+40, c, a5, aR, P)
	a = m.M
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if a7 != 1 {
		goto z
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bI
	Fn626(m, l0, b+112)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto h
N:
	P = O
	goto O
A:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if h == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if g == 0 {
		k = c
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		k = c
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = c
	goto c
B:
	ac = ba
	goto C
D:
	ad = 16
	goto E
o:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	r = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = Z
	s = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = aa
	if r == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	if s == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = Y
	if t == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E + 2
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = 8250
	*(*uint16)(unsafe.Add(a, uint32(bm+E))) = uint16(bn)
	Fn622(m, b+112, a9+8, b+8, e, l5)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am == -1 {
		goto y
	}
	an = am
	goto o
P:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = bl
	goto p
F:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = 8
	al = aj << 1
	if uint32(B) < uint32(al) {
		goto Q
	}
	C = B
R:
	if uint32(C) < uint32(ak) {
		goto S
	}
	D = C
T:
	Fn259(m, j+4, aj, bg, D, ah, ah)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bh != 1 {
		goto U
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, bi, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	C = al
	goto R
S:
	D = ak
	goto T
U:
	bk = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bk
	m.G0 = j + 16
	goto P
}
func Fn824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, aq, ar, k, E, as, bq, H, br, K, bs, d, bt, bu, bv, bw int32
	var bx, by, bz, l, b, bA, c, L, bB, bC, at, bD, au, bE, h, bF int32
	var av, I, bG, J, bH, bI, bJ, bK, bL, aw, bM, bN, bO, bP, bQ, ax int32
	var bR, bS, bT, bU, bV, ay, bW, bX, bY, az, bZ, b0, b1, aA, b2, b3 int32
	var b4, b5, b6, ad, b7, N, b8, e, b9, ca, cb, cc, cd, ce, cf, ae int32
	var af, aB, O, F, G, n, cg, P, ch, f, ci, cj, ck, cl, cm, cn int32
	var co, o, Q, cp, R, ag, aC, S, cq, aD, ah, cr, aE, aF, cs, aG int32
	var ct, i, cu, T, cv, g, cw, cx, cy, cz, cA, cB, cC, aH, aI, cD int32
	var cE, ai, cF, cG, aJ, p, cH, cI, cJ, cK, aK, q, cL, cM, aL, aM int32
	var cN, cO, aj, aN, aO, cP, aP, cQ, ak, aQ, aR, aS, cR, cS, aT, cT int32
	var cU, aU, r, cV, cW, cX, cY, aV, s, cZ, c0, c1, c2, aW, t, c3 int32
	var c4 int32
	var U, aX, aY, u, v, aZ, V, w, x, a0, W, y, a1, a2, z, j int64
	var a3, X, A, B, a4, al, Y, a5, Z, a6, am, C, a7, a8, a9, ba int64
	var an, D, bb, bc, bd, be, ao, aa, bf, bg, ab, bh, bi, ac, bj, bk int64
	var bl, bm, bn, bo, bp int64
	if 27 <= uint32(l1) {
		goto b
	}
	ae = 0
	af = 0
c:
	aB = base.I32_rem_u_s(l1, int32(3))
	O = l1 - aB
	if uint32(af) < uint32(O) {
		goto d
	}
	i = ae
e:
	switch aB + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		aT = i
	}
h:
	return aT
b:
	ap = l1 + -26
	if uint32(l1) < uint32(ap) {
		goto i
	}
	aq = ap
j:
	ar = 0
	k = ar
	E = ar
k:
	if uint32(k+26) <= uint32(l1) {
		goto l
	}
	as = 24
	bq = base.I32_rem_u_s(l1+-2, as)
	H = l1 - bq + as
	br = m.G1
	K = br + 521708
	bs = m.G0
	d = bs - 32
	m.G0 = d
	if uint32(l1) < uint32(k) {
		goto m
	}
	if uint32(l1) < uint32(H) {
		goto n
	}
	bt = m.G2
	U = base.I64_extend_i32_u(bt+32) << 32
	if uint32(k) <= uint32(H) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = U | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = U | base.I64_extend_i32_u(d+8)
	bu = m.G1
	Fn217(m, bu+1206, d+16, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aq = 0
	goto j
p:
	b7 = m.G1
	N = b7 + 521692
	b8 = m.G0
	e = b8 - 32
	m.G0 = e
	if uint32(l3) < uint32(E) {
		goto q
	}
	if uint32(l3) < uint32(l) {
		goto r
	}
	b9 = m.G2
	aa = base.I64_extend_i32_u(b9+32) << 32
	if uint32(E) <= uint32(l) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aa | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aa | base.I64_extend_i32_u(e+8)
	ca = m.G1
	Fn217(m, ca+1206, e+16, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	l = E + 32
	if uint32(l3) < uint32(l) {
		goto t
	}
	b = l2 + E
	bA = m.G1
	c = bA + 40019
	L = l0 + k
	u = *(*int64)(unsafe.Add(a, uint32(L)))
	v = 56
	aZ = u << (uint(v) % 64)
	V = 58
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(aZ)>>(uint(V)%64)))))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bB)
	w = 4278190080
	x = 8
	a0 = u & w << (uint(x) % 64)
	W = 34
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(a0)>>(uint(W)%64)))))))
	*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(bC)
	at = 6
	y = *(*int64)(unsafe.Add(a, uint32(L+at)))
	a1 = y << (uint(v) % 64)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(a1)>>(uint(V)%64)))))))
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(bD)
	au = 12
	a2 = y & w << (uint(x) % 64)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(a2)>>(uint(W)%64)))))))
	*(*uint8)(unsafe.Add(a, uint32(b+au))) = uint8(bE)
	z = 65280
	j = 40
	a3 = aZ | u&z<<(uint(j)%64)
	X = 52
	h = 63
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(a3)>>(uint(X)%64)))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(bF)
	A = 24
	B = 16711680
	a4 = int64(uint64(u)>>(uint(x)%64))&w | int64(uint64(u)>>(uint(A)%64))&B | (int64(uint64(u)>>(uint(j)%64))&z | int64(uint64(u)>>(uint(v)%64)))
	av = base.I32_wrap_i64(a4)
	I = 16
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(av)>>(uint(I)%32))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(bG)
	J = 22
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(av)>>(uint(J)%32))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+at))) = uint8(bH)
	al = a3 | (u&B<<(uint(A)%64) | a0)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(al)>>(uint(j)%64)))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(bI)
	Y = 46
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(al)>>(uint(Y)%64)))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(bJ)
	a5 = a1 | y&z<<(uint(j)%64)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(a5)>>(uint(X)%64)))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+9))) = uint8(bK)
	Z = 28
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(al|a4)>>(uint(Z)%64)))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(bL)
	a6 = int64(uint64(y)>>(uint(x)%64))&w | int64(uint64(y)>>(uint(A)%64))&B | (int64(uint64(y)>>(uint(j)%64))&z | int64(uint64(y)>>(uint(v)%64)))
	aw = base.I32_wrap_i64(a6)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aw)>>(uint(I)%32))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+15))) = uint8(bM)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aw)>>(uint(J)%32))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+14))) = uint8(bN)
	am = a5 | (y&B<<(uint(A)%64) | a2)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(am)>>(uint(j)%64)))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+11))) = uint8(bO)
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(am)>>(uint(Y)%64)))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+10))) = uint8(bP)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(am|a6)>>(uint(Z)%64)))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+13))) = uint8(bQ)
	C = *(*int64)(unsafe.Add(a, uint32(L+au)))
	a7 = int64(uint64(C)>>(uint(x)%64))&w | int64(uint64(C)>>(uint(A)%64))&B | (int64(uint64(C)>>(uint(j)%64))&z | int64(uint64(C)>>(uint(v)%64)))
	ax = base.I32_wrap_i64(a7)
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(ax)>>(uint(I)%32))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+23))) = uint8(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(ax)>>(uint(J)%32))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+J))) = uint8(bS)
	a8 = C << (uint(v) % 64)
	a9 = a8 | C&z<<(uint(j)%64)
	ba = C & w << (uint(x) % 64)
	an = a9 | (C&B<<(uint(A)%64) | ba)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(an|a7)>>(uint(Z)%64)))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+21))) = uint8(bT)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(ba)>>(uint(W)%64)))))))
	*(*uint8)(unsafe.Add(a, uint32(b+20))) = uint8(bU)
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(an)>>(uint(j)%64)))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+19))) = uint8(bV)
	ay = 18
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(an)>>(uint(Y)%64)))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+ay))) = uint8(bW)
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(a9)>>(uint(X)%64)))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+17))) = uint8(bX)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(a8)>>(uint(V)%64)))))))
	*(*uint8)(unsafe.Add(a, uint32(b+I))) = uint8(bY)
	az = 24
	D = *(*int64)(unsafe.Add(a, uint32(L+ay)))
	bb = D << (uint(v) % 64)
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(bb)>>(uint(V)%64)))))))
	*(*uint8)(unsafe.Add(a, uint32(b+az))) = uint8(bZ)
	bc = D & w << (uint(x) % 64)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(bc)>>(uint(W)%64)))))))
	*(*uint8)(unsafe.Add(a, uint32(b+28))) = uint8(b0)
	bd = bb | D&z<<(uint(j)%64)
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(bd)>>(uint(X)%64)))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+25))) = uint8(b1)
	be = int64(uint64(D)>>(uint(x)%64))&w | int64(uint64(D)>>(uint(A)%64))&B | (int64(uint64(D)>>(uint(j)%64))&z | int64(uint64(D)>>(uint(v)%64)))
	aA = base.I32_wrap_i64(be)
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aA)>>(uint(I)%32))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+31))) = uint8(b2)
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aA)>>(uint(J)%32))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+30))) = uint8(b3)
	ao = bd | (D&B<<(uint(A)%64) | bc)
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(ao)>>(uint(j)%64)))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(b4)
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(ao)>>(uint(Y)%64)))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+26))) = uint8(b5)
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(ao|be)>>(uint(Z)%64)))&h))))
	*(*uint8)(unsafe.Add(a, uint32(b+29))) = uint8(b6)
	ad = k + az
	if uint32(aq) < uint32(ad) {
		ae = l
		af = ad
		goto c
	}
	k = ad
	E = l
	goto k
o:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = U | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = U | base.I64_extend_i32_u(d+8)
	bz = m.G1
	Fn217(m, bz+1881, d+16, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	bx = m.G2
	aY = base.I64_extend_i32_u(bx+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aY | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aY | base.I64_extend_i32_u(d+8)
	by = m.G1
	Fn217(m, by+1881, d+16, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	bv = m.G2
	aX = base.I64_extend_i32_u(bv+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aX | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aX | base.I64_extend_i32_u(d+8)
	bw = m.G1
	Fn217(m, bw+1824, d+16, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	goto p
s:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aa | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aa | base.I64_extend_i32_u(e+8)
	cf = m.G1
	Fn217(m, cf+1881, e+16, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	cd = m.G2
	bg = base.I64_extend_i32_u(cd+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bg | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bg | base.I64_extend_i32_u(e+8)
	ce = m.G1
	Fn217(m, ce+1881, e+16, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	cb = m.G2
	bf = base.I64_extend_i32_u(cb+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bf | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bf | base.I64_extend_i32_u(e+8)
	cc = m.G1
	Fn217(m, cc+1824, e+16, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c1 = m.G1
	c2 = m.G0
	aW = 32
	t = c2 - aW
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ak
	c3 = m.G2
	bp = base.I64_extend_i32_u(c3+aW) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bp | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bp | base.I64_extend_i32_u(t+12)
	c4 = m.G1
	Fn217(m, c4+1375, t+16, c1+521612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cX = m.G1
	cY = m.G0
	aV = 32
	s = cY - aV
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aj
	cZ = m.G2
	bo = base.I64_extend_i32_u(cZ+aV) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bo | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bo | base.I64_extend_i32_u(s+12)
	c0 = m.G1
	Fn217(m, c0+1375, s+16, cX+521596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cT = m.G1
	cU = m.G0
	aU = 32
	r = cU - aU
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	cV = m.G2
	bn = base.I64_extend_i32_u(cV+aU) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bn | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bn | base.I64_extend_i32_u(r+12)
	cW = m.G1
	Fn217(m, cW+1375, r+16, cT+521580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cR = m.G1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR+40016+aQ)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l2+aR))) = uint8(cS)
	aT = aS + i
	goto h
g:
	if uint32(l3) <= uint32(i) {
		goto w
	}
	aL = l0 + O
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	cN = m.G1
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN+40016+int32(uint32(aM)>>2))+3)))
	*(*uint8)(unsafe.Add(a, uint32(l2+i))) = uint8(cO)
	aj = i + 1
	if uint32(l3) <= uint32(aj) {
		goto v
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+1)))
	aO = 3
	cP = m.G1
	aP = 4
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP+40016+(aM<<(uint(aP)%32)|int32(uint32(aN)>>(uint(aP)%32))&15)&63+aO))))
	*(*uint8)(unsafe.Add(a, uint32(l2+aj))) = uint8(cQ)
	ak = i + 2
	if uint32(l3) <= uint32(ak) {
		goto u
	}
	aQ = aN << 2 & 60
	aR = ak
	aS = aO
	goto a
f:
	if uint32(l3) <= uint32(i) {
		goto x
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+O))))
	aI = 2
	cD = m.G1
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD+40016+int32(uint32(aH)>>(uint(aI)%32)))+3)))
	*(*uint8)(unsafe.Add(a, uint32(l2+i))) = uint8(cE)
	ai = i + 1
	if uint32(l3) <= uint32(ai) {
		goto y
	}
	aQ = aH << 4 & 48
	aR = ai
	aS = aI
	goto a
z:
	cu = m.G1
	T = cu + 521660
	cv = m.G0
	g = cv - 32
	m.G0 = g
	if uint32(l3) < uint32(F) {
		goto A
	}
	if uint32(l3) < uint32(o) {
		goto B
	}
	cw = m.G2
	ac = base.I64_extend_i32_u(cw+32) << 32
	if uint32(F) <= uint32(o) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ac | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ac | base.I64_extend_i32_u(g+8)
	cx = m.G1
	Fn217(m, cx+1206, g+16, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = ae
	G = af
D:
	n = G + 3
	if uint32(n) <= uint32(l1) {
		goto E
	}
	cg = m.G1
	P = cg + 521676
	ch = m.G0
	f = ch - 32
	m.G0 = f
	if uint32(l1) < uint32(G) {
		goto F
	}
	if uint32(l1) < uint32(n) {
		goto G
	}
	ci = m.G2
	ab = base.I64_extend_i32_u(ci+32) << 32
	if uint32(G) <= uint32(n) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ab | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ab | base.I64_extend_i32_u(f+8)
	cj = m.G1
	Fn217(m, cj+1206, f+16, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	i = o
	goto e
E:
	o = F + 4
	if uint32(l3) < uint32(o) {
		goto z
	}
	Q = l2 + F
	cp = m.G1
	R = cp + 40019
	ag = l0 + G
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	S = 2
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(aC)>>(uint(S)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(cq)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ag+S))))
	ah = 63
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(R+aD&ah))))
	*(*uint8)(unsafe.Add(a, uint32(Q+3))) = uint8(cr)
	aE = 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ag+aE))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(R+(aF<<(uint(S)%32)|int32(uint32(aD)>>6))&ah))))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(cs)
	aG = 4
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(R+(aC<<(uint(aG)%32)|int32(uint32(aF)>>(uint(aG)%32))&15)&ah))))
	*(*uint8)(unsafe.Add(a, uint32(Q+aE))) = uint8(ct)
	if uint32(n) < uint32(O) {
		F = o
		G = n
		goto D
	}
	goto I
H:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ab | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ab | base.I64_extend_i32_u(f+8)
	co = m.G1
	Fn217(m, co+1881, f+16, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	cm = m.G2
	bi = base.I64_extend_i32_u(cm+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bi | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bi | base.I64_extend_i32_u(f+8)
	cn = m.G1
	Fn217(m, cn+1881, f+16, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	ck = m.G2
	bh = base.I64_extend_i32_u(ck+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bh | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bh | base.I64_extend_i32_u(f+8)
	cl = m.G1
	Fn217(m, cl+1824, f+16, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ac | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ac | base.I64_extend_i32_u(g+8)
	cC = m.G1
	Fn217(m, cC+1881, g+16, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	cA = m.G2
	bk = base.I64_extend_i32_u(cA+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bk | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bk | base.I64_extend_i32_u(g+8)
	cB = m.G1
	Fn217(m, cB+1881, g+16, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	cy = m.G2
	bj = base.I64_extend_i32_u(cy+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bj | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bj | base.I64_extend_i32_u(g+8)
	cz = m.G1
	Fn217(m, cz+1824, g+16, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cJ = m.G1
	cK = m.G0
	aK = 32
	q = cK - aK
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = i
	cL = m.G2
	bm = base.I64_extend_i32_u(cL+aK) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bm | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bm | base.I64_extend_i32_u(q+12)
	cM = m.G1
	Fn217(m, cM+1375, q+16, cJ+521628)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cF = m.G1
	cG = m.G0
	aJ = 32
	p = cG - aJ
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ai
	cH = m.G2
	bl = base.I64_extend_i32_u(cH+aJ) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bl | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bl | base.I64_extend_i32_u(p+12)
	cI = m.G1
	Fn217(m, cI+1375, p+16, cF+521644)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn892(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, I, b, p, J, K, L, N, O, P, Q, j, q, R, S, r int32
	var k, s, T, l, t, u, e, U, V, f, h, v, W, X, Y, w int32
	var Z, aa, ab, ac, x, ad, n, ae, y, z, c, af, i, A, ag, B int32
	var C, D, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, o int32
	var au, av, E, aw, ax, ay, az, aA, g, F, G, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, d int32
	var aX, aY int64
	H = 0
	I = m.G0
	b = I - 48
	m.G0 = b
	p = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, p+67002, 23)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	O = m.G2
	P = Fn302(m, b+4, p+64588, 10, l0, O+107)
	a = m.M
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if Q == 3 {
		goto h
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if j != 0 {
		goto i
	}
	q = 1
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(q)
	R = m.G1
	if j == 0 {
		goto k
	}
	n = R + 39091
c:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ae == 0 {
		goto l
	}
	d = 1
a:
	m.G0 = b + 48
	return d
k:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if S == 3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 13
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 47
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 28
	r = 12
	k = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32(s) < 2 {
		goto m
	}
	switch s + -2 {
	default:
	case 1:
		goto e
	}
	x = m.G1
	Fn217(m, x+204526, 113, x+526044)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	n = l0 + 13
	goto c
i:
	q = j
	goto j
d:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(ad)
	n = l0 + 13
	goto c
b:
	ac = m.G1
	Fn247(m, ac+494720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ab = m.G1
	Fn552(m, ab+502176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aa = m.G1
	Fn247(m, aa+525652)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto d
m:
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(T)
	l = *(*int32)(unsafe.Add(a, uint32(b+r)))
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	if t == u {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if e == -1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	f = V
p:
	if f == 0 {
		goto b
	}
	if f <= -1 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == f {
		goto q
	}
	v = h
r:
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if h != f {
		f = h
		goto p
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if W != 3 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = Fn556(m, X+8)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w + -1
	if w != 1 {
		goto s
	}
	Fn551(m, e)
	a = m.M
s:
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(Y)
	Z = 3
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Z)
	goto e
q:
	v = f + 1
	goto r
l:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	c = *(*int32)(unsafe.Add(a, uint32(P)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if af&128 != 0 {
		goto t
	}
	i = 1
	A = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	B = z & i
	if B != 0 {
		goto u
	}
	C = A + 75293
v:
	if B != 0 {
		goto w
	}
	D = 3
x:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ag, C, D)
	a = m.M
	if aj != 0 {
		d = i
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, ak+67025, 20)
	a = m.M
	if ao != 0 {
		d = i
		goto a
	}
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, aq, ap+209496, 2)
	a = m.M
	if at != 0 {
		d = i
		goto a
	}
	o = 1
	if y&o != 0 {
		goto y
	}
	au = m.G1
	av = Fn439(m, c, au+86084, 5)
	a = m.M
	if av != 0 {
		d = o
		goto a
	}
f:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if aM&128 != 0 {
		goto z
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aR = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, aO, aN+75474, 2)
	a = m.M
	d = aR
	goto a
y:
	aK = m.G1
	aL = Fn439(m, c, aK+86089, 4)
	a = m.M
	if aL != 0 {
		d = o
		goto a
	}
	goto f
t:
	E = 1
	if z&E != 0 {
		goto A
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, aw+75296, 3)
	a = m.M
	if aA != 0 {
		d = E
		goto a
	}
A:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(g)
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 521948
	aX = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	G = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	aB = Fn840(m, G, F+67025, 20)
	a = m.M
	if aB != 0 {
		d = g
		goto a
	}
	aC = m.G1
	aD = Fn840(m, b+12, aC+209496, 2)
	a = m.M
	if aD != 0 {
		d = g
		goto a
	}
	if y&1 == 0 {
		goto B
	}
	aE = m.G1
	aF = Fn439(m, b+28, aE+86089, 4)
	a = m.M
	if aF == 0 {
		goto g
	}
	d = g
	goto a
u:
	C = A + 208740
	goto v
w:
	D = 2
	goto x
g:
	aI = m.G1
	aJ = Fn840(m, b+12, aI+75299, 2)
	a = m.M
	if aJ == 0 {
		goto f
	}
	d = 1
	goto a
B:
	aG = m.G1
	aH = Fn439(m, b+28, aG+86084, 5)
	a = m.M
	if aH != 0 {
		d = g
		goto a
	}
	goto g
z:
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aW = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, aT, aS+208778, 1)
	a = m.M
	d = aW
	goto a
}
func Fn1151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var aW, b, f, R, S, T, z, aX, U, V, g, r, W, aY, k, aZ int32
	var X, a0, A, s, Y, a1, j, B, Z, aa, a2, ab, ac, C, D, a3 int32
	var a4, a5, a6, a7, a8, t, u, v, E, ad, ae, o, a9, F, af, ba int32
	var bb, ag, ah, G, w, bc, H, ai, bd, be, aj, ak, bf, al, bg, bh int32
	var bi, bj, I, am, an, p, x, ao, ap, q, bk, bl, bm, bn, J, K int32
	var aq, bo, ar, as, bp, bq, at, br, bs, bt, bu, bv, au, bw, av, aw int32
	var bx, L, by, c, ax, ay, bz, bA, bB, l, N, az, bC, bD, bE, aA int32
	var aB, bF, n, O, aC, bG, bH, bI, aD, aE, P, bJ, d, aF, aG, bK int32
	var aH, aI, bL, Q, bM, e, aJ, aK, bN, bO, bP, aL, bQ, h, bR, aM int32
	var bS, i, bT, aN, y, bU, aO, bV int32
	var aP, aQ, bW, aR, aS, bX, bY, bZ, b0, b1, aT, b2, b3, b4, b5, b6 int64
	var b7, b8, b9, ca, aU, aV, cb int64
	aW = m.G0
	b = aW - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	R = 3
	S = f + (l6+-1)&R*R
	if uint32(S) < uint32(f) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l5+12)))
	z = T + S
	if uint32(z) < uint32(T) {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l5)))
	if l6 == 2 {
		g = z
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(l5+20)))
	V = U + z
	if uint32(V) < uint32(U) {
		goto c
	}
	g = V
j:
	if g <= -1 {
		goto k
	}
	r = m.Env.Malloc(m, g)
	a = m.M
	if r != 0 {
		goto l
	}
	Fn194(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	y = m.Env.Malloc(m, int32(12))
	a = m.M
	if y == 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bU
	cb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(y))) = cb
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aO)
	bV = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bV + 525828
	m.G0 = b + 208
	return
k:
	aN = m.G1
	Fn217(m, aN+202154, 35, aN+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	if uint32(f) <= uint32(g) {
		goto o
	}
	s = b + 96
	Y = 1
	a1 = m.G0
	j = a1 - 16
	m.G0 = j
	B = f + 0
	if uint32(f) <= uint32(B) {
		goto p
	}
	Z = 0
	Fn257(m, Z, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = m.G1
	aY = m.G0
	k = aY - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 53
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 211029
	aZ = m.G2
	X = 8
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(aZ+X)<<32 | base.I64_extend_i32_u(k)
	a0 = m.G1
	Fn217(m, a0+3861, k+X, W+534492)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = E + f
	ae = g - ad
	if uint32(ae) <= 2 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l5+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	F = v + ad
	af = m.G1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(ba)
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(af)+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(bb)
	ag = ae + -3
	if uint32(ag) < uint32(o) {
		goto f
	}
	ah = F + 3
	if o == 0 {
		goto q
	}
	base.MemoryCopy(m, ah, a9, o)
q:
	G = ag - o
	if l6 == 2 {
		ak = G
		goto r
	}
	if uint32(G) < 3 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l5+20)))
	bc = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	H = ah + o
	ai = m.G1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(H)+2)) = uint8(bd)
	be = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(be)
	aj = G + -3
	if uint32(aj) < uint32(w) {
		goto f
	}
	if w == 0 {
		goto s
	}
	base.MemoryCopy(m, H+3, bc, w)
s:
	ak = aj - w
r:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = v
	bf = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g - ak
	al = m.G2
	aP = 32
	aQ = base.I64_extend_i32_u(al+33) << (uint(aP) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ | base.I64_extend_i32_u(b+168)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(al+8)<<(uint(aP)%64) | base.I64_extend_i32_u(b)
	bg = m.G1
	Fn214(m, b+136, bg+32338, b+96)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bh == 0 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+172))
	m.Env.Free(m, bi)
	a = m.M
t:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	bj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	if uint32(l4) < uint32(l6) {
		goto u
	}
	I = l6
v:
	if uint32(I) < uint32(l8) {
		goto w
	}
	am = l8
x:
	an = m.G2
	aR = 32
	aS = base.I64_extend_i32_u(an+134) << (uint(aR) % 64)
	p = b + 104
	x = 0
y:
	ao = 3
	ap = x << (uint(ao) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3 + ap
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5 + ap
	q = l7 + x<<5
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(q)+28)))
	if bk == ao {
		goto z
	}
	bl = Fn615(m, q)
	a = m.M
	J = bl
A:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aq {
		ar = K
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + 1
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	ar = bo
B:
	Fn188(m, b+48, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 4294967296
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 168
	bq = Fn438(m, b+48, b+96)
	a = m.M
	if bq != 0 {
		goto C
	}
	at = x + 1
	br = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = br
	bX = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bX
D:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if bs == 3 {
		goto E
	}
	bt = Fn615(m, b+48)
	a = m.M
	au = bt
F:
	bw = *(*int32)(unsafe.Add(a, uint32(au)))
	av = m.Env.PyException_GetCause(m, bw)
	a = m.M
	if av == 0 {
		goto G
	}
	Fn437(m, p, av)
	a = m.M
	bY = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(an+60)<<(uint(aR)%64) | base.I64_extend_i32_u(b+136)
	aw = m.G1
	bx = Fn306(m, b+80, aw+526628, aw+579, b+168)
	a = m.M
	if bx == 0 {
		goto H
	}
	L = m.G1
	by = m.G0
	c = by - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 475994
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 207
	ax = m.G2
	aT = 32
	ay = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(ax+28)<<(uint(aT)%64) | base.I64_extend_i32_u(c+ay)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(ax+ay)<<(uint(aT)%64) | base.I64_extend_i32_u(c)
	bz = m.G1
	Fn217(m, bz+3518, c+16, L+526268)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if f == 0 {
		v = t
		E = u
		goto d
	}
	base.MemoryCopy(m, t+u, aX, f)
	v = t
	E = u
	goto d
o:
	if f == 0 {
		v = r
		E = A
		goto d
	}
	t = r
	u = A
	goto g
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	t = a7
	u = a8
	goto g
p:
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ab = 8
	ac = aa << 1
	if uint32(B) < uint32(ac) {
		goto J
	}
	C = B
K:
	if uint32(C) < uint32(ab) {
		goto L
	}
	D = C
M:
	Fn3040(m, j+4, aa, a2, D, Y, Y)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a3 != 1 {
		goto N
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, a4, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	C = ac
	goto K
L:
	D = ab
	goto M
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = D
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a6
	m.G0 = j + 16
	goto I
e:
	aM = m.G1
	bS = m.G0
	i = bS - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aM + 211082
	bT = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(bT)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aM + 534476
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2772(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aL = m.G1
	bQ = m.G0
	h = bQ - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aL + 211082
	bR = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(bR)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aL + 534476
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn2772(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	I = l4
	goto v
w:
	am = I
	goto x
h:
	as = m.G1
	Fn296(m, as+211340, 40, as+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bm = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bm != 1 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if bn != 0 {
		goto h
	}
	J = q + 24
	goto A
a:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ | base.I64_extend_i32_u(b+32)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS | base.I64_extend_i32_u(b+28)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS | base.I64_extend_i32_u(b+24)
	aI = m.G1
	bL = Fn306(m, b+8, aI+526628, aI+3475, b+96)
	a = m.M
	if bL == 0 {
		goto O
	}
	Q = m.G1
	bM = m.G0
	e = bM - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 475994
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q + 526252
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 207
	aJ = m.G2
	aV = 32
	aK = 8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(aJ+28)<<(uint(aV)%64) | base.I64_extend_i32_u(e+aK)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(aJ+aK)<<(uint(aV)%64) | base.I64_extend_i32_u(e)
	bN = m.G1
	Fn217(m, bN+3518, e+16, Q+526284)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aH = m.G1
	Fn217(m, aH+211340, 81, aH+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	P = m.G1
	bJ = m.G0
	d = bJ - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P + 526252
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 207
	aF = m.G2
	aU = 32
	aG = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(aF+28)<<(uint(aU)%64) | base.I64_extend_i32_u(d+aG)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(aF+aG)<<(uint(aU)%64) | base.I64_extend_i32_u(d)
	bK = m.G1
	Fn217(m, bK+3518, d+16, P+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bu != 1 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bv != 0 {
		goto i
	}
	au = b + 72
	goto F
H:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b6
	bF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bF == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if aC == 0 {
		goto Q
	}
	m.T0[aC].(func(*base.Module, int32))(m, O)
	a = m.M
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bG == 0 {
		goto b
	}
	m.Env.Free(m, O)
	a = m.M
b:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ca
	goto D
G:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b2
	bA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bB == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto R
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if az == 0 {
		goto S
	}
	m.T0[az].(func(*base.Module, int32))(m, N)
	a = m.M
S:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bC == 0 {
		goto a
	}
	m.Env.Free(m, N)
	a = m.M
	goto a
R:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[0])))
	if !(0 < bE) {
		Fn224(m, l)
		a = m.M
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
P:
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[0])))
	if !(0 < bI) {
		Fn224(m, n)
		a = m.M
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
O:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bO == 0 {
		goto T
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.Env.Free(m, bP)
	a = m.M
T:
	if at == am {
		goto m
	}
	x = at
	goto y
n:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1820(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aK, bI, b, af, j, r, I, bJ, aL, ag, bK, aM, bL, g, i, t int32
	var aN, bM, bN, bO, bP, aO, k, l, n, z, aP, aQ, ah, aR, aS, aT int32
	var aU, aV, aW, aX, bQ, aY, aZ, a0, a1, ai, s, a2, bR, bS, bT, bU int32
	var S, J, K, L, A, T, aj, ak, a3, a4, a5, al, e, am, B, U int32
	var c, bV, a6, an, a7, bW, a8, bX, C, D, a9, o, ao, p, ap, N int32
	var bY, ba, aq, bZ, bb, b0, E, F, u, b1, b2, b3, b4, V, b5, b6 int32
	var d, h, G, v, O, W, b7, bc, bd, X, Y, b8, be, bf, bg, bh int32
	var Z, bi, bj, bk, bl, bm, bn, ar, H, aa, b9, bo, as, P, ca, Q int32
	var cb, cc, q, R, cd, bp, at, ce, bq, cf, ab, ac, br, f, au, w int32
	var av, bs, aw, cg, bt, ad, ax, ch, x, ay, bu, bv, ci, bw, bx, az int32
	var aA, cj, ck, cl, cm, aB, cn, aC, by, bz, aD, co, bA, ae, aE, cp int32
	var y, aF, bB, bC, cq, bD, bE, aG, aH, cr, cs, ct, cu, aI, cv, aJ int32
	var bF, bG, bH int32
	var cw, cx int64
	aK = 0
	bI = m.G0
	b = bI - 48
	m.G0 = b
	af = l1 + l2
	if l2 != 0 {
		goto y
	}
	k = l1
	l = aK
	n = 0
b:
	if k == af {
		S = l
		J = n
		goto i
	}
	z = af
z:
	aP = -1
	aQ = z + aP
	ah = int32(*(*int8)(unsafe.Add(a, uint32(aQ))))
	if aP < ah {
		ai = aQ
		s = ah
		goto A
	}
	aR = z + -2
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	aT = base.I32_extend8_s(aS)
	if aT < -64 {
		goto B
	}
	a0 = aR
	a1 = aS & 31
C:
	ai = a0
	s = a1<<6 | ah&63
A:
	if uint32(s+-9) < 5 {
		goto e
	}
	if s == 32 {
		goto e
	}
	if uint32(s) < 133 {
		goto c
	}
	a2 = int32(uint32(s) >> 8)
	switch a2 + -22 {
	case 0:
		goto D
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto c
	case 10:
		goto E
	case 26:
		goto F
	default:
	}
	if a2 != 0 {
		goto c
	}
	bT = m.G1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+462338+s&255))))
	if bU&1 == 0 {
		goto c
	}
e:
	if k != ai {
		z = ai
		goto z
	}
	S = l
	J = n
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S - J
	*(*int32)(unsafe.Add(a, uint32(b))) = l1 + J
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if K == 0 {
		goto f
	}
	L = K + -1
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if T != 43 {
		goto G
	}
	if L == 0 {
		goto f
	}
	aj = A + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ak == 45 {
		goto H
	}
	al = L
	e = L
	am = aj
	B = ak
	U = base.B2i32(ak&255 == 45)
	c = aj
s:
	if -1 < base.I32_extend8_s(B) {
		goto I
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	a6 = bV & 63
	an = B & 31
	a7 = B & 255
	if 223 < uint32(a7) {
		goto J
	}
	C = c + 2
	D = an<<6 | a6
j:
	if D != 48 {
		goto K
	}
	a9 = am + al
	if C == a9 {
		goto L
	}
	ao = C
	ap = C - c
	o = ao
	p = ap
M:
	N = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if N <= -1 {
		goto N
	}
	E = o + 1
	F = N & 255
k:
	switch F + -45 {
	case 0:
		goto t
	case 1:
		goto O
	case 2:
		goto u
	case 3:
		goto P
	default:
	}
	if F != 95 {
		goto u
	}
P:
	if E != a9 {
		ao = E
		ap = p - o + E
		o = ao
		p = ap
		goto M
	}
L:
	V = e + -1
	if V == 0 {
		goto Q
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(c+V))))
	if b5 < -64 {
		goto R
	}
Q:
	d = 1
	h = c + V
h:
	G = 0
S:
	v = h + G
	O = d - G
	if 7 < uint32(O) {
		goto T
	}
	if d == G {
		f = d
		goto d
	}
	W = 0
U:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(v+W))))
	if b7 == 46 {
		as = W
		goto l
	}
	bc = W + 1
	if O != bc {
		W = bc
		goto U
	}
	f = d
d:
	Fn1825(m, b+12, h, f)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if au == -1 {
		goto V
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if U != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(l0))) = au
a:
	m.G0 = b + 48
	return
y:
	j = l1
	r = aK
X:
	I = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if I <= -1 {
		goto Y
	}
	g = j + 1
	i = I & 255
m:
	t = g - j + r
	if uint32(i+-9) < 5 {
		goto g
	}
	if i == 32 {
		goto g
	}
	if uint32(i) < 133 {
		k = g
		l = t
		n = r
		goto b
	}
	aN = int32(uint32(i) >> 8)
	switch aN + -22 {
	case 0:
		goto Z
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		k = g
		l = t
		n = r
		goto b
	case 10:
		goto aa
	case 26:
		goto ab
	default:
	}
	if aN != 0 {
		k = g
		l = t
		n = r
		goto b
	}
	bM = m.G1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM+462338+i&255))))
	if bN&1 == 0 {
		k = g
		l = t
		n = r
		goto b
	}
g:
	if g != af {
		j = g
		r = t
		goto X
	}
	aO = 0
	S = aO
	J = aO
	goto i
Y:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	aL = bJ & 63
	ag = I & 31
	if !(4294967263 < uint32(I)) {
		g = j + 2
		i = ag<<6 | aL
		goto m
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	aM = aL<<6 | bK&63
	if !(4294967280 <= uint32(I)) {
		g = j + 3
		i = aM | ag<<12
		goto m
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	g = j + 4
	i = aM<<6 | bL&63 | ag<<18&1835008
	goto m
aa:
	bO = m.G1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO+462338+i&255))))
	if bP&2 == 0 {
		k = g
		l = t
		n = r
		goto b
	}
	goto g
ab:
	if i != 12288 {
		k = g
		l = t
		n = r
		goto b
	}
	goto g
Z:
	if i != 5760 {
		k = g
		l = t
		n = r
		goto b
	}
	goto g
ac:
	S = l - k + z
	J = n
	goto i
B:
	aU = z + -3
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	aW = base.I32_extend8_s(aV)
	if aW < -64 {
		goto ad
	}
	aY = aU
	aZ = aV & 15
ae:
	a0 = aY
	a1 = aZ<<6 | aT&63
	goto C
ad:
	aX = z + -4
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	aY = aX
	aZ = bQ&7<<6 | aW&63
	goto ae
c:
	goto ac
E:
	bR = m.G1
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+462338+s&255))))
	if bS&2 != 0 {
		goto e
	}
	goto c
F:
	if s == 12288 {
		goto e
	}
	goto c
D:
	if s == 5760 {
		goto e
	}
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
G:
	a3 = base.B2i32(T&255 == 45)
	if T&255 == 45 {
		goto af
	}
	al = K
	e = K
	am = A
	B = T
	U = a3
	c = A
	goto s
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
af:
	if L == 0 {
		goto f
	}
	a4 = A + 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	switch a5 + -43 {
	case 0, 2:
	default:
		al = K
		e = L
		am = A
		B = a5
		U = a3
		c = a4
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
J:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a8 = a6<<6 | bW&63
	if 240 <= uint32(a7) {
		goto ag
	}
	C = c + 3
	D = a8 | an<<12
	goto j
I:
	C = c + 1
	D = B & 255
	goto j
ag:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	C = c + 4
	D = a8<<6 | bX&63 | an<<18&1835008
	goto j
K:
	if D == 45 {
		d = e
		h = c
		goto h
	}
	if 9 <= uint32(D+-49) {
		goto f
	}
	d = e
	h = c
	goto h
t:
	if p == 0 {
		goto n
	}
	if uint32(p) < uint32(e) {
		goto ah
	}
	if e == p {
		goto n
	}
ai:
	b4 = m.G1
	Fn2785(m, c, e, p, e, b4+500672)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	b2 = m.G1
	Fn2785(m, c, e, u, e, b2+500656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if uint32(F+-49) < 9 {
		goto t
	}
	goto f
O:
	u = p + -1
	if u == 0 {
		goto o
	}
	if uint32(u) < uint32(e) {
		goto aj
	}
	if e == u {
		goto o
	}
	goto v
N:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	ba = bY & 63
	aq = N & 31
	if !(4294967263 < uint32(N)) {
		E = o + 2
		F = aq<<6 | ba
		goto k
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	bb = ba<<6 | bZ&63
	if !(4294967280 <= uint32(N)) {
		E = o + 3
		F = bb | aq<<12
		goto k
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	E = o + 4
	F = bb<<6 | b0&63 | aq<<18&1835008
	goto k
o:
	d = e - u
	h = c + u
	goto h
aj:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(c+u))))
	if b1 < -64 {
		goto v
	}
	goto o
n:
	d = e - p
	h = c + p
	goto h
ah:
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(c+p))))
	if b3 < -64 {
		goto ai
	}
	goto n
R:
	b6 = m.G1
	Fn2785(m, c, e, V, e, b6+500640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	f = d
	goto d
l:
	P = as + G
	if uint32(d) <= uint32(P) {
		goto w
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(h+P))))
	if ca != 46 {
		goto w
	}
	Q = P + 1
	if uint32(d) <= uint32(Q) {
		goto al
	}
	cb = int32(*(*int8)(unsafe.Add(a, uint32(h+Q))))
	if cb < -64 {
		goto am
	}
al:
	if d != Q {
		goto an
	}
	f = d
	goto d
T:
	bd = (v + 3) & -4
	if bd == v {
		goto ao
	}
	X = bd - v
	Y = 0
ap:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(v+Y))))
	if b8 == 46 {
		as = Y
		goto l
	}
	be = Y + 1
	if X != be {
		Y = be
		goto ap
	}
	bf = O + -8
	if uint32(bf) < uint32(X) {
		H = X
		goto x
	}
	bg = X
	bh = bf
aq:
	Z = bg
ar:
	bi = 16843008
	bj = v + Z
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = 774778414
	bm = *(*int32)(unsafe.Add(a, uint32(bj+4)))
	bn = -2139062144
	if (bi-(bk^bl)|bk)&(bi-(bm^bl)|bm)&bn != bn {
		H = Z
		goto x
	}
	ar = Z + 8
	if uint32(ar) <= uint32(bh) {
		Z = ar
		goto ar
	}
	H = ar
x:
	if O == H {
		f = d
		goto d
	}
	aa = 0
as:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(v+H+aa))))
	if b9 == 46 {
		goto at
	}
	bo = aa + 1
	if d-H-G != bo {
		aa = bo
		goto as
	}
	f = d
	goto d
ao:
	bg = 0
	bh = O + -8
	goto aq
at:
	as = aa + H
	goto l
w:
	br = P + 1
	if uint32(br) <= uint32(d) {
		G = br
		goto S
	}
	goto ak
an:
	q = h + Q
au:
	if q != h+d {
		goto av
	}
	f = P
	goto d
am:
	cc = m.G1
	Fn2785(m, h, d, Q, d, cc+500624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	R = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if R <= -1 {
		goto aw
	}
	ab = q + 1
	ac = R & 255
p:
	if ac != 48 {
		f = d
		goto d
	}
	q = ab
	goto au
aw:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	bp = cd & 63
	at = R & 31
	if !(4294967263 < uint32(R)) {
		ab = q + 2
		ac = at<<6 | bp
		goto p
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	bq = bp<<6 | ce&63
	if !(4294967280 <= uint32(R)) {
		ab = q + 3
		ac = bq | at<<12
		goto p
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	ab = q + 4
	ac = bq<<6 | cf&63 | at<<18&1835008
	goto p
ax:
	bH = 1
	Fn194(m, bH, bH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto a
az:
	bG = 1
	Fn194(m, bG, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if l2 == f {
		goto ay
	}
	if U != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
W:
	bs = 1
	aw = m.Env.Malloc(m, bs)
	a = m.M
	if aw == 0 {
		goto az
	}
	cg = 45
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(cg)
	bt = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bt
	if w == 0 {
		aC = bs
		goto q
	}
	ad = b + 24
	ax = 1
	ch = m.G0
	x = ch - 16
	m.G0 = x
	ay = w + ax
	if uint32(w) <= uint32(ay) {
		goto aB
	}
	bu = 0
	Fn257(m, bu, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cw
	by = aC + w
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by
	if au == 0 {
		goto a
	}
	m.Env.Free(m, av)
	a = m.M
	goto a
aC:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if w == 0 {
		aC = aB
		goto q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, cn+aB, av, w)
	aC = aB
	goto q
aB:
	bv = *(*int32)(unsafe.Add(a, uint32(ad)))
	ci = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bw = 8
	bx = bv << 1
	if uint32(ay) < uint32(bx) {
		goto aD
	}
	az = ay
aE:
	if uint32(az) < uint32(bw) {
		goto aF
	}
	aA = az
aG:
	Fn259(m, x+4, bv, ci, aA, ax, ax)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cj != 1 {
		goto aH
	}
	ck = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn257(m, ck, cl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	az = bx
	goto aE
aF:
	aA = bw
	goto aG
aH:
	cm = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = cm
	m.G0 = x + 16
	goto aC
aA:
	bz = 1
	aD = m.Env.Malloc(m, bz)
	a = m.M
	if aD == 0 {
		goto ax
	}
	co = 45
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(co)
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bA
	if f == 0 {
		aJ = bz
		goto r
	}
	ae = b + 36
	aE = 1
	cp = m.G0
	y = cp - 16
	m.G0 = y
	aF = f + aE
	if uint32(f) <= uint32(aF) {
		goto aI
	}
	bB = 0
	Fn257(m, bB, bB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cx
	bF = aJ + f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF
	goto a
aJ:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if f == 0 {
		aJ = aI
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	base.MemoryCopy(m, cv+aI, h, f)
	aJ = aI
	goto r
aI:
	bC = *(*int32)(unsafe.Add(a, uint32(ae)))
	cq = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bD = 8
	bE = bC << 1
	if uint32(aF) < uint32(bE) {
		goto aK
	}
	aG = aF
aL:
	if uint32(aG) < uint32(bD) {
		goto aM
	}
	aH = aG
aN:
	Fn259(m, y+4, bC, cq, aH, aE, aE)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if cr != 1 {
		goto aO
	}
	cs = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn257(m, cs, ct)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	aG = bE
	goto aL
aM:
	aH = bD
	goto aN
aO:
	cu = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = cu
	m.G0 = y + 16
	goto aJ
}
func Fn1829(m *base.Module, l0 int64) int32 {
	a := m.M
	var g4, I, g5, V, ah, g6, i, A, a5, ai, a6, a7, J, w, g7, g8 int32
	var W, aA, aB, a8, a9, ba, bb, bc, aC, aD, bd, be, bf, bg, e, q int32
	var B, f, bh, bi, aE, bj, bk, r, bl, bm, aF, s, X, C, g9, ha int32
	var bn, aG, bo, aH, aI, bp, bq, hb, aj, br, aJ, bs, bt, aK, bu, bv int32
	var hc, D, hd, he, b, bw, aL, aM, bx, aN, by, bz, bA, bB, bC, x int32
	var aO, hf, bD, aP, bE, g, t, E, h, bF, bG, aQ, bH, bI, u, bJ int32
	var bK, aR, v, Y, F, hg, hh, aS, Z, aT, bL, aU, bM, bN, hi, aa int32
	var bO, hj, bP, aV, bQ, bR, hk, ak int32
	var hl, aW, hm, bS, bT, al, j, hn, aX, ho, hp, bU, hq, bV, hr, hs int64
	var K, bW, bX, bY, bZ, b0, b1, ht, b2, c, b3, hu, b4, b5, k, b6 int64
	var b7, b8, hv, b9, ca, hw, cb, cc, cd, ce, cf, hx, cg, ch, hy, ci int64
	var cj, ck, cl, cm, hz, cn, co, hA, cp, cq, cr, cs, ct, hB, cu, cv int64
	var hC, cw, cx, cy, cz, cA, hD, cB, cC, hE, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, ab, cM, cN, cO, cP, hF, cQ, l, cR, hG, cS, cT, G int64
	var cU, cV, cW, hH, cX, cY, hI, cZ, c0, c1, c2, c3, hJ, c4, c5, hK int64
	var c6, c7, c8, c9, da, hL, db, dc, hM, dd, de, df, dg, dh, di, dj int64
	var y, hN, dk, L, dl, hO, dm, dn, am, do, dp, dq, hP, dr, ds, hQ int64
	var dt, du, dv, dw, dx, hR, dy, N, dz, hS, dA, dB, an, dC, dD, dE int64
	var hT, dF, dG, hU, dH, dI, dJ, dK, dL, hV, dM, O, dN, hW, dO, dP int64
	var ao, dQ, dR, dS, hX, dT, dU, hY, dV, dW, dX, dY, dZ, hZ, d0, P int64
	var d1, h0, d2, d3, ap, d4, d5, h1, d6, d7, h2, d8, d9, ea, eb, aq int64
	var ar, as, h3, h4, h5, h6, h7, h8, h9, ac, ad, aY, ec, ed, ee, ef int64
	var eg, aZ, eh, a0, ei, ej, ek, el, em, ia, en, ib, eo, ep, ic, id int64
	var eq, er, es, et, eu, ev, ew, ie, n, ig, a1, ih, ii, ex, ij, ey int64
	var ik, il, Q, ez, eA, eB, eC, eD, eE, im, eF, d, eG, in, eH, eI int64
	var o, eJ, eK, eL, io, eM, eN, ip, eO, eP, eQ, eR, eS, iq, eT, eU int64
	var ir, eV, eW, eX, eY, eZ, is, e0, e1, it, e2, e3, e4, e5, e6, iu int64
	var e7, e8, iv, e9, fa, fb, fc, fd, iw, fe, ff, ix, fg, fh, fi, fj int64
	var fk, fl, fm, fn, fo, ae, fp, fq, fr, fs, iy, ft, p, fu, iz, fv int64
	var fw, H, fx, fy, fz, iA, fA, fB, iB, fC, fD, fE, fF, fG, iC, fH int64
	var fI, iD, fJ, fK, fL, fM, fN, iE, fO, fP, iF, fQ, fR, fS, fT, fU int64
	var fV, fW, z, iG, fX, R, fY, iH, fZ, f0, at, f1, f2, f3, iI, f4 int64
	var f5, iJ, f6, f7, f8, f9, ga, iK, gb, S, gc, iL, gd, ge, au, gf int64
	var gg, gh, iM, gi, gj, iN, gk, gl, gm, gn, gp, iO, gq, T, gr, iP int64
	var gs, gt, av, gu, gv, gw, iQ, gx, gy, iR, gz, gA, gB, gC, gD, iS int64
	var gE, U, gF, iT, gG, gH, aw, gI, gJ, iU, gK, gL, iV, gM, gN, gO int64
	var gP, ax, ay, az, iW, iX, iY, iZ, i0, i1, i2, af, ag, a2, gQ, gR int64
	var gS, gT, gU, a3, gV, a4, gW, gX, gY, gZ, g0, i3, g1, i4, g2, g3 int64
	var i5, i6, i7, i8 int64
	g4 = m.G0
	I = g4 - 16
	m.G0 = I
	g5 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[19])))
	ah = V + 1
	if ah == 0 {
		goto j
	}
	g6 = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[20])))
	A = i + 1
	a5 = int32(uint32(A) >> 3)
	if uint32(i) < 8 {
		goto k
	}
	ai = a5 * 7
l:
	if uint32(ah) <= uint32(int32(uint32(ai)>>1)) {
		goto m
	}
	a6 = ai + 1
	if uint32(a6) < uint32(ah) {
		goto n
	}
	a7 = a6
o:
	Fn1116(m, I, 8, a7)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	w = *(*int32)(unsafe.Add(a, uint32(I)))
	if w == 0 {
		ak = J
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	g8 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[21])))
	if V == 0 {
		goto p
	}
	hl = *(*int64)(unsafe.Add(a, uint32(W)))
	aA = 0
	aB = W
	aW = (hl ^ -1) & -9187201950435737472
	a8 = V
q:
	if aW != 0 {
		aD = aA
		bd = aB
		al = aW
		goto r
	}
	a9 = aA
	ba = aB
s:
	bb = 8
	bc = a9 + bb
	aC = ba + bb
	hm = *(*int64)(unsafe.Add(a, uint32(aC)))
	bS = -9187201950435737472
	bT = hm & bS
	if bT == bS {
		a9 = bc
		ba = aC
		goto s
	}
	aD = bc
	bd = aC
	al = bT ^ -9187201950435737472
r:
	be = 3
	bf = int32(uint32(base.I32_wrap_i64(base.I64_ctz(al)))>>(uint(be)%32)) + aD
	bg = *(*int32)(unsafe.Add(a, uint32(W-bf<<(uint(be)%32)+-8)))
	e = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	j = base.I64_rotr(l0, base.I64_extend_i32_u(e))
	q = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	if uint32(e) < 17 {
		goto t
	}
	B = m.G1
	hn = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[22])))
	aX = hn + j
	if 128 < uint32(e) {
		goto u
	}
	ho = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[23])))
	s = q
	X = e
	di = j
	dj = aX
	y = ho
v:
	C = s + X
	hN = *(*int64)(unsafe.Add(a, uint32(C+-8)))
	dk = hN ^ y
	L = 32
	dl = int64(uint64(dk) >> (uint(L) % 64))
	hO = *(*int64)(unsafe.Add(a, uint32(s)+8))
	dm = hO ^ dj
	dn = int64(uint64(dm) >> (uint(L) % 64))
	am = 4294967295
	do = dk & am
	dp = dm & am
	dq = dl*dn ^ do*dp ^ base.I64_rotl(do*dn^dl*dp, L)
	hP = *(*int64)(unsafe.Add(a, uint32(C+-16)))
	dr = y ^ hP
	ds = int64(uint64(dr) >> (uint(L) % 64))
	hQ = *(*int64)(unsafe.Add(a, uint32(s)))
	dt = hQ ^ di
	du = int64(uint64(dt) >> (uint(L) % 64))
	dv = dr & am
	dw = dt & am
	dx = ds*du ^ dv*dw ^ base.I64_rotl(dv*du^ds*dw, L)
	if uint32(X) <= 31 {
		aq = dx
		ar = dq
		goto b
	}
	hR = *(*int64)(unsafe.Add(a, uint32(C+-24)))
	dy = hR ^ y
	N = 32
	dz = int64(uint64(dy) >> (uint(N) % 64))
	hS = *(*int64)(unsafe.Add(a, uint32(s)+24))
	dA = hS ^ dq
	dB = int64(uint64(dA) >> (uint(N) % 64))
	an = 4294967295
	dC = dy & an
	dD = dA & an
	dE = dz*dB ^ dC*dD ^ base.I64_rotl(dC*dB^dz*dD, N)
	hT = *(*int64)(unsafe.Add(a, uint32(C+-32)))
	dF = hT ^ y
	dG = int64(uint64(dF) >> (uint(N) % 64))
	hU = *(*int64)(unsafe.Add(a, uint32(s)+16))
	dH = hU ^ dx
	dI = int64(uint64(dH) >> (uint(N) % 64))
	dJ = dF & an
	dK = dH & an
	dL = dG*dI ^ dJ*dK ^ base.I64_rotl(dJ*dI^dG*dK, N)
	if uint32(X) < 64 {
		aq = dL
		ar = dE
		goto b
	}
	hV = *(*int64)(unsafe.Add(a, uint32(C+-40)))
	dM = hV ^ y
	O = 32
	dN = int64(uint64(dM) >> (uint(O) % 64))
	hW = *(*int64)(unsafe.Add(a, uint32(s)+40))
	dO = hW ^ dE
	dP = int64(uint64(dO) >> (uint(O) % 64))
	ao = 4294967295
	dQ = dM & ao
	dR = dO & ao
	dS = dN*dP ^ dQ*dR ^ base.I64_rotl(dQ*dP^dN*dR, O)
	hX = *(*int64)(unsafe.Add(a, uint32(C+-48)))
	dT = hX ^ y
	dU = int64(uint64(dT) >> (uint(O) % 64))
	hY = *(*int64)(unsafe.Add(a, uint32(s)+32))
	dV = hY ^ dL
	dW = int64(uint64(dV) >> (uint(O) % 64))
	dX = dT & ao
	dY = dV & ao
	dZ = dU*dW ^ dX*dY ^ base.I64_rotl(dX*dW^dU*dY, O)
	if uint32(X) < 96 {
		aq = dZ
		ar = dS
		goto b
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(C+-56)))
	d0 = hZ ^ y
	P = 32
	d1 = int64(uint64(d0) >> (uint(P) % 64))
	h0 = *(*int64)(unsafe.Add(a, uint32(s)+56))
	d2 = h0 ^ dS
	d3 = int64(uint64(d2) >> (uint(P) % 64))
	ap = 4294967295
	d4 = d0 & ap
	d5 = d2 & ap
	h1 = *(*int64)(unsafe.Add(a, uint32(C+-64)))
	d6 = h1 ^ y
	d7 = int64(uint64(d6) >> (uint(P) % 64))
	h2 = *(*int64)(unsafe.Add(a, uint32(s)+48))
	d8 = h2 ^ dZ
	d9 = int64(uint64(d8) >> (uint(P) % 64))
	ea = d6 & ap
	eb = d8 & ap
	aq = d7*d9 ^ ea*eb ^ base.I64_rotl(ea*d9^d7*eb, P)
	ar = d1*d3 ^ d4*d5 ^ base.I64_rotl(d4*d3^d1*d5, P)
b:
	aZ = aq ^ ar
w:
	ha = m.G1
	eh = *(*int64)(unsafe.Add(a, uint32(ha)+uint32(_consts[23])))
	a0 = 32
	ei = int64(uint64(eh) >> (uint(a0) % 64))
	ej = int64(uint64(aZ) >> (uint(a0) % 64))
	ek = 4294967295
	el = eh & ek
	em = aZ&ek ^ 255
	bn = base.I32_wrap_i64(ei*ej ^ el*em ^ int64(uint64(el*ej^ei*em)>>(uint(a0)%64)))
	aG = J & bn
	ia = *(*int64)(unsafe.Add(a, uint32(w+aG)))
	en = ia & -9187201950435737472
	if en != 0 {
		bp = aG
		ep = en
		goto x
	}
	bo = aG
	aH = 8
y:
	aI = (bo + aH) & J
	ib = *(*int64)(unsafe.Add(a, uint32(w+aI)))
	eo = ib & -9187201950435737472
	if eo == 0 {
		bo = aI
		aH = aH + 8
		goto y
	}
	bp = aI
	ep = eo
x:
	bq = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(ep)))>>3) + bp) & J
	hb = int32(*(*int8)(unsafe.Add(a, uint32(w+bq))))
	if hb < 0 {
		aj = bq
		goto z
	}
	ic = *(*int64)(unsafe.Add(a, uint32(w)))
	aj = int32(uint32(base.I32_wrap_i64(base.I64_ctz(ic&-9187201950435737472))) >> 3)
z:
	br = int32(uint32(bn) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(w+aj))) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(w+(aj+-8)&J+8))) = uint8(br)
	aJ = -1
	bs = 3
	id = *(*int64)(unsafe.Add(a, uint32(W+(bf^aJ)<<(uint(bs)%32))))
	*(*int64)(unsafe.Add(a, uint32(w+(aj^aJ)<<(uint(bs)%32)))) = id
	bt = a8 + aJ
	if bt != 0 {
		aA = aD
		aB = bd
		aW = (al + -1) & al
		a8 = bt
		goto q
	}
p:
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[24]))) = g7 - V
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[20]))) = J
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[21]))) = w
	bu = -1
	if i == 0 {
		ak = bu
		goto a
	}
	m.Env.Free(m, W-A<<3)
	a = m.M
	ak = bu
a:
	m.G0 = I + 16
	return ak
m:
	he = m.G1
	if A == 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[21])))
	bw = 0
	aL = a5 + base.B2i32(A&7 != bw)
	if aL == 1 {
		bB = bw
		goto A
	}
	aM = 0
	bx = aL & 1073741822
B:
	aN = b + aM
	eq = *(*int64)(unsafe.Add(a, uint32(aN)))
	er = -1
	es = 7
	et = 72340172838076673
	eu = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(aN))) = int64(uint64(eq^er)>>(uint(es)%64))&et + (eq | eu)
	by = aN + 8
	ev = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(by))) = int64(uint64(ev^er)>>(uint(es)%64))&et + (ev | eu)
	bz = aM + 16
	bA = bx + -2
	if bA != 0 {
		aM = bz
		bx = bA
		goto B
	}
	if aL&1 == 0 {
		goto C
	}
	bB = bz
A:
	bC = b + bB
	ew = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(bC))) = int64(uint64(ew^-1)>>7)&72340172838076673 + (ew | 9187201950435737471)
C:
	if uint32(A) < 8 {
		goto D
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b+A))) = ie
h:
	x = 0
E:
	aO = b + x
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if hf != 128 {
		goto c
	}
	bD = 3
	aP = b + (x^-1)<<(uint(bD)%32)
F:
	bE = *(*int32)(unsafe.Add(a, uint32(b-x<<(uint(bD)%32)+-8)))
	g = *(*int32)(unsafe.Add(a, uint32(bE+8)))
	n = base.I64_rotr(l0, base.I64_extend_i32_u(g))
	t = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	if uint32(g) < 17 {
		goto G
	}
	E = m.G1
	ig = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[22])))
	a1 = ig + n
	if 128 < uint32(g) {
		goto H
	}
	ih = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[23])))
	v = t
	Y = g
	fV = n
	fW = a1
	z = ih
I:
	F = v + Y
	iG = *(*int64)(unsafe.Add(a, uint32(F+-8)))
	fX = iG ^ z
	R = 32
	fY = int64(uint64(fX) >> (uint(R) % 64))
	iH = *(*int64)(unsafe.Add(a, uint32(v)+8))
	fZ = iH ^ fW
	f0 = int64(uint64(fZ) >> (uint(R) % 64))
	at = 4294967295
	f1 = fX & at
	f2 = fZ & at
	f3 = fY*f0 ^ f1*f2 ^ base.I64_rotl(f1*f0^fY*f2, R)
	iI = *(*int64)(unsafe.Add(a, uint32(F+-16)))
	f4 = z ^ iI
	f5 = int64(uint64(f4) >> (uint(R) % 64))
	iJ = *(*int64)(unsafe.Add(a, uint32(v)))
	f6 = iJ ^ fV
	f7 = int64(uint64(f6) >> (uint(R) % 64))
	f8 = f4 & at
	f9 = f6 & at
	ga = f5*f7 ^ f8*f9 ^ base.I64_rotl(f8*f7^f5*f9, R)
	if uint32(Y) <= 31 {
		ax = ga
		ay = f3
		goto d
	}
	iK = *(*int64)(unsafe.Add(a, uint32(F+-24)))
	gb = iK ^ z
	S = 32
	gc = int64(uint64(gb) >> (uint(S) % 64))
	iL = *(*int64)(unsafe.Add(a, uint32(v)+24))
	gd = iL ^ f3
	ge = int64(uint64(gd) >> (uint(S) % 64))
	au = 4294967295
	gf = gb & au
	gg = gd & au
	gh = gc*ge ^ gf*gg ^ base.I64_rotl(gf*ge^gc*gg, S)
	iM = *(*int64)(unsafe.Add(a, uint32(F+-32)))
	gi = iM ^ z
	gj = int64(uint64(gi) >> (uint(S) % 64))
	iN = *(*int64)(unsafe.Add(a, uint32(v)+16))
	gk = iN ^ ga
	gl = int64(uint64(gk) >> (uint(S) % 64))
	gm = gi & au
	gn = gk & au
	gp = gj*gl ^ gm*gn ^ base.I64_rotl(gm*gl^gj*gn, S)
	if uint32(Y) < 64 {
		ax = gp
		ay = gh
		goto d
	}
	iO = *(*int64)(unsafe.Add(a, uint32(F+-40)))
	gq = iO ^ z
	T = 32
	gr = int64(uint64(gq) >> (uint(T) % 64))
	iP = *(*int64)(unsafe.Add(a, uint32(v)+40))
	gs = iP ^ gh
	gt = int64(uint64(gs) >> (uint(T) % 64))
	av = 4294967295
	gu = gq & av
	gv = gs & av
	gw = gr*gt ^ gu*gv ^ base.I64_rotl(gu*gt^gr*gv, T)
	iQ = *(*int64)(unsafe.Add(a, uint32(F+-48)))
	gx = iQ ^ z
	gy = int64(uint64(gx) >> (uint(T) % 64))
	iR = *(*int64)(unsafe.Add(a, uint32(v)+32))
	gz = iR ^ gp
	gA = int64(uint64(gz) >> (uint(T) % 64))
	gB = gx & av
	gC = gz & av
	gD = gy*gA ^ gB*gC ^ base.I64_rotl(gB*gA^gy*gC, T)
	if uint32(Y) < 96 {
		ax = gD
		ay = gw
		goto d
	}
	iS = *(*int64)(unsafe.Add(a, uint32(F+-56)))
	gE = iS ^ z
	U = 32
	gF = int64(uint64(gE) >> (uint(U) % 64))
	iT = *(*int64)(unsafe.Add(a, uint32(v)+56))
	gG = iT ^ gw
	gH = int64(uint64(gG) >> (uint(U) % 64))
	aw = 4294967295
	gI = gE & aw
	gJ = gG & aw
	iU = *(*int64)(unsafe.Add(a, uint32(F+-64)))
	gK = iU ^ z
	gL = int64(uint64(gK) >> (uint(U) % 64))
	iV = *(*int64)(unsafe.Add(a, uint32(v)+48))
	gM = iV ^ gD
	gN = int64(uint64(gM) >> (uint(U) % 64))
	gO = gK & aw
	gP = gM & aw
	ax = gL*gN ^ gO*gP ^ base.I64_rotl(gO*gN^gL*gP, U)
	ay = gF*gH ^ gI*gJ ^ base.I64_rotl(gI*gH^gF*gJ, U)
d:
	a3 = ax ^ ay
J:
	hh = m.G1
	gV = *(*int64)(unsafe.Add(a, uint32(hh)+uint32(_consts[23])))
	a4 = 32
	gW = int64(uint64(gV) >> (uint(a4) % 64))
	gX = int64(uint64(a3) >> (uint(a4) % 64))
	gY = 4294967295
	gZ = gV & gY
	g0 = a3&gY ^ 255
	aS = base.I32_wrap_i64(gW*gX ^ gZ*g0 ^ int64(uint64(gZ*gX^gW*g0)>>(uint(a4)%64)))
	Z = i & aS
	i3 = *(*int64)(unsafe.Add(a, uint32(b+Z)))
	g1 = i3 & -9187201950435737472
	if g1 != 0 {
		bM = Z
		g3 = g1
		goto K
	}
	aT = 8
	bL = Z
L:
	aU = (bL + aT) & i
	i4 = *(*int64)(unsafe.Add(a, uint32(b+aU)))
	g2 = i4 & -9187201950435737472
	if g2 == 0 {
		aT = aT + 8
		bL = aU
		goto L
	}
	bM = aU
	g3 = g2
K:
	bN = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(g3)))>>3) + bM) & i
	hi = int32(*(*int8)(unsafe.Add(a, uint32(b+bN))))
	if hi < 0 {
		aa = bN
		goto M
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)))
	aa = int32(uint32(base.I32_wrap_i64(base.I64_ctz(i5&-9187201950435737472))) >> 3)
M:
	if uint32((aa-Z^(x-Z))&i) < 8 {
		goto i
	}
	bO = b + aa
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	bP = int32(uint32(aS) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(bP)
	*(*uint8)(unsafe.Add(a, uint32(b+(aa+-8)&i+8))) = uint8(bP)
	aV = b + (aa^-1)<<3
	if hj == 255 {
		goto N
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(aP)))
	i7 = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = i7
	*(*int64)(unsafe.Add(a, uint32(aV))) = i6
	goto F
j:
	bv = m.G1
	hc = m.G0
	D = hc - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bv + 86859
	hd = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(hd)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = bv + 523016
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = D + 12
	Fn2772(m, D+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ai = i
	goto l
n:
	a7 = ah
	goto o
t:
	g9 = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(g9)+uint32(_consts[22])))
	if 7 < uint32(e) {
		goto O
	}
	if 3 < uint32(e) {
		goto P
	}
	if e == 0 {
		ac = j
		ad = as
		goto e
	}
	h3 = int64(*(*uint8)(unsafe.Add(a, uint32(q+e+-1))))
	h4 = int64(*(*uint8)(unsafe.Add(a, uint32(q+int32(uint32(e)>>1)))))
	h5 = int64(*(*uint8)(unsafe.Add(a, uint32(q))))
	ac = j ^ h5
	ad = h3<<8 | h4 ^ as
e:
	aY = 32
	ec = int64(uint64(ac) >> (uint(aY) % 64))
	ed = int64(uint64(ad) >> (uint(aY) % 64))
	ee = 4294967295
	ef = ac & ee
	eg = ad & ee
	aZ = ec*ed ^ ef*eg ^ base.I64_rotl(ec*eg^ef*ed, aY)
	goto w
u:
	hp = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[25])))
	bU = hp + j
	hq = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[26])))
	bV = hq + j
	if uint32(e) <= 256 {
		bj = q
		bk = e
		cI = j
		cJ = aX
		cK = bU
		cL = bV
		goto Q
	}
	hr = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[27])))
	hs = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[28])))
	K = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[23])))
	f = q
	bh = e
	bW = j
	bX = aX
	bY = bU
	bZ = bV
	b0 = hr + j
	b1 = hs + j
R:
	ht = *(*int64)(unsafe.Add(a, uint32(f+88)))
	b2 = ht ^ K
	c = 32
	b3 = int64(uint64(b2) >> (uint(c) % 64))
	hu = *(*int64)(unsafe.Add(a, uint32(f+40)))
	b4 = hu ^ b0
	b5 = int64(uint64(b4) >> (uint(c) % 64))
	k = 4294967295
	b6 = b2 & k
	b7 = b4 & k
	b8 = b3*b5 ^ b6*b7 ^ base.I64_rotl(b6*b5^b3*b7, c)
	hv = *(*int64)(unsafe.Add(a, uint32(f+80)))
	b9 = hv ^ K
	ca = int64(uint64(b9) >> (uint(c) % 64))
	hw = *(*int64)(unsafe.Add(a, uint32(f+32)))
	cb = hw ^ b1
	cc = int64(uint64(cb) >> (uint(c) % 64))
	cd = b9 & k
	ce = cb & k
	cf = ca*cc ^ cd*ce ^ base.I64_rotl(cd*cc^ca*ce, c)
	hx = *(*int64)(unsafe.Add(a, uint32(f+72)))
	cg = hx ^ K
	ch = int64(uint64(cg) >> (uint(c) % 64))
	hy = *(*int64)(unsafe.Add(a, uint32(f+24)))
	ci = hy ^ bY
	cj = int64(uint64(ci) >> (uint(c) % 64))
	ck = cg & k
	cl = ci & k
	cm = ch*cj ^ ck*cl ^ base.I64_rotl(ck*cj^ch*cl, c)
	hz = *(*int64)(unsafe.Add(a, uint32(f+64)))
	cn = hz ^ K
	co = int64(uint64(cn) >> (uint(c) % 64))
	hA = *(*int64)(unsafe.Add(a, uint32(f+16)))
	cp = hA ^ bZ
	cq = int64(uint64(cp) >> (uint(c) % 64))
	cr = cn & k
	cs = cp & k
	ct = co*cq ^ cr*cs ^ base.I64_rotl(cr*cq^co*cs, c)
	hB = *(*int64)(unsafe.Add(a, uint32(f+56)))
	cu = hB ^ K
	cv = int64(uint64(cu) >> (uint(c) % 64))
	hC = *(*int64)(unsafe.Add(a, uint32(f+8)))
	cw = hC ^ bX
	cx = int64(uint64(cw) >> (uint(c) % 64))
	cy = cu & k
	cz = cw & k
	cA = cv*cx ^ cy*cz ^ base.I64_rotl(cy*cx^cv*cz, c)
	hD = *(*int64)(unsafe.Add(a, uint32(f+48)))
	cB = K ^ hD
	cC = int64(uint64(cB) >> (uint(c) % 64))
	hE = *(*int64)(unsafe.Add(a, uint32(f)))
	cD = hE ^ bW
	cE = int64(uint64(cD) >> (uint(c) % 64))
	cF = cB & k
	cG = cD & k
	cH = cC*cE ^ cF*cG ^ base.I64_rotl(cF*cE^cC*cG, c)
	bi = f + 96
	aE = bh + -96
	if 256 < uint32(aE) {
		f = bi
		bh = aE
		bW = cH
		bX = cA
		bY = cm
		bZ = ct
		b0 = b8
		b1 = cf
		goto R
	}
	bj = bi
	bk = aE
	cI = cf ^ cH
	cJ = b8 ^ cA
	cK = cm
	cL = ct
Q:
	ab = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[23])))
	r = bj
	bl = bk
	cM = cI
	cN = cJ
	cO = cK
	cP = cL
S:
	hF = *(*int64)(unsafe.Add(a, uint32(r+56)))
	cQ = hF ^ ab
	l = 32
	cR = int64(uint64(cQ) >> (uint(l) % 64))
	hG = *(*int64)(unsafe.Add(a, uint32(r+24)))
	cS = hG ^ cO
	cT = int64(uint64(cS) >> (uint(l) % 64))
	G = 4294967295
	cU = cQ & G
	cV = cS & G
	cW = cR*cT ^ cU*cV ^ base.I64_rotl(cU*cT^cR*cV, l)
	hH = *(*int64)(unsafe.Add(a, uint32(r+48)))
	cX = hH ^ ab
	cY = int64(uint64(cX) >> (uint(l) % 64))
	hI = *(*int64)(unsafe.Add(a, uint32(r+16)))
	cZ = hI ^ cP
	c0 = int64(uint64(cZ) >> (uint(l) % 64))
	c1 = cX & G
	c2 = cZ & G
	c3 = cY*c0 ^ c1*c2 ^ base.I64_rotl(c1*c0^cY*c2, l)
	hJ = *(*int64)(unsafe.Add(a, uint32(r+40)))
	c4 = hJ ^ ab
	c5 = int64(uint64(c4) >> (uint(l) % 64))
	hK = *(*int64)(unsafe.Add(a, uint32(r+8)))
	c6 = hK ^ cN
	c7 = int64(uint64(c6) >> (uint(l) % 64))
	c8 = c4 & G
	c9 = c6 & G
	da = c5*c7 ^ c8*c9 ^ base.I64_rotl(c8*c7^c5*c9, l)
	hL = *(*int64)(unsafe.Add(a, uint32(r+32)))
	db = ab ^ hL
	dc = int64(uint64(db) >> (uint(l) % 64))
	hM = *(*int64)(unsafe.Add(a, uint32(r)))
	dd = hM ^ cM
	de = int64(uint64(dd) >> (uint(l) % 64))
	df = db & G
	dg = dd & G
	dh = dc*de ^ df*dg ^ base.I64_rotl(df*de^dc*dg, l)
	bm = r + 64
	aF = bl + -64
	if 128 < uint32(aF) {
		r = bm
		bl = aF
		cM = dh
		cN = da
		cO = cW
		cP = c3
		goto S
	}
	s = bm
	X = aF
	di = c3 ^ dh
	dj = cW ^ da
	y = ab
	goto v
P:
	h8 = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	h9 = int64(*(*uint32)(unsafe.Add(a, uint32(q+e+-4))))
	ac = j ^ h8
	ad = as ^ h9
	goto e
O:
	h6 = *(*int64)(unsafe.Add(a, uint32(q)))
	h7 = *(*int64)(unsafe.Add(a, uint32(q+e+-8)))
	ac = h6 ^ j
	ad = h7 ^ as
	goto e
g:
	hk = m.G1
	*(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[24]))) = ai - V
	ak = -1
	goto a
D:
	if A == 0 {
		goto h
	}
	base.MemoryCopy(m, b+8, b, A)
	goto h
c:
	if x != i {
		x = x + 1
		goto E
	}
	goto g
N:
	bR = 255
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(bR)
	*(*uint8)(unsafe.Add(a, uint32(b+(x+-8)&i+8))) = uint8(bR)
	i8 = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = i8
	goto c
i:
	bQ = int32(uint32(aS) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(bQ)
	*(*uint8)(unsafe.Add(a, uint32(b+(x+-8)&i+8))) = uint8(bQ)
	goto c
G:
	hg = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(hg)+uint32(_consts[22])))
	if 7 < uint32(g) {
		goto T
	}
	if 3 < uint32(g) {
		goto U
	}
	if g == 0 {
		af = n
		ag = az
		goto f
	}
	iW = int64(*(*uint8)(unsafe.Add(a, uint32(t+g+-1))))
	iX = int64(*(*uint8)(unsafe.Add(a, uint32(t+int32(uint32(g)>>1)))))
	iY = int64(*(*uint8)(unsafe.Add(a, uint32(t))))
	af = n ^ iY
	ag = iW<<8 | iX ^ az
f:
	a2 = 32
	gQ = int64(uint64(af) >> (uint(a2) % 64))
	gR = int64(uint64(ag) >> (uint(a2) % 64))
	gS = 4294967295
	gT = af & gS
	gU = ag & gS
	a3 = gQ*gR ^ gT*gU ^ base.I64_rotl(gQ*gU^gT*gR, a2)
	goto J
H:
	ii = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[25])))
	ex = ii + n
	ij = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[26])))
	ey = ij + n
	if uint32(g) <= 256 {
		bH = t
		bI = g
		fl = n
		fm = a1
		fn = ex
		fo = ey
		goto V
	}
	ik = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[27])))
	il = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[28])))
	Q = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[23])))
	h = t
	bF = g
	ez = n
	eA = a1
	eB = ex
	eC = ey
	eD = ik + n
	eE = il + n
W:
	im = *(*int64)(unsafe.Add(a, uint32(h+88)))
	eF = im ^ Q
	d = 32
	eG = int64(uint64(eF) >> (uint(d) % 64))
	in = *(*int64)(unsafe.Add(a, uint32(h+40)))
	eH = in ^ eD
	eI = int64(uint64(eH) >> (uint(d) % 64))
	o = 4294967295
	eJ = eF & o
	eK = eH & o
	eL = eG*eI ^ eJ*eK ^ base.I64_rotl(eJ*eI^eG*eK, d)
	io = *(*int64)(unsafe.Add(a, uint32(h+80)))
	eM = io ^ Q
	eN = int64(uint64(eM) >> (uint(d) % 64))
	ip = *(*int64)(unsafe.Add(a, uint32(h+32)))
	eO = ip ^ eE
	eP = int64(uint64(eO) >> (uint(d) % 64))
	eQ = eM & o
	eR = eO & o
	eS = eN*eP ^ eQ*eR ^ base.I64_rotl(eQ*eP^eN*eR, d)
	iq = *(*int64)(unsafe.Add(a, uint32(h+72)))
	eT = iq ^ Q
	eU = int64(uint64(eT) >> (uint(d) % 64))
	ir = *(*int64)(unsafe.Add(a, uint32(h+24)))
	eV = ir ^ eB
	eW = int64(uint64(eV) >> (uint(d) % 64))
	eX = eT & o
	eY = eV & o
	eZ = eU*eW ^ eX*eY ^ base.I64_rotl(eX*eW^eU*eY, d)
	is = *(*int64)(unsafe.Add(a, uint32(h+64)))
	e0 = is ^ Q
	e1 = int64(uint64(e0) >> (uint(d) % 64))
	it = *(*int64)(unsafe.Add(a, uint32(h+16)))
	e2 = it ^ eC
	e3 = int64(uint64(e2) >> (uint(d) % 64))
	e4 = e0 & o
	e5 = e2 & o
	e6 = e1*e3 ^ e4*e5 ^ base.I64_rotl(e4*e3^e1*e5, d)
	iu = *(*int64)(unsafe.Add(a, uint32(h+56)))
	e7 = iu ^ Q
	e8 = int64(uint64(e7) >> (uint(d) % 64))
	iv = *(*int64)(unsafe.Add(a, uint32(h+8)))
	e9 = iv ^ eA
	fa = int64(uint64(e9) >> (uint(d) % 64))
	fb = e7 & o
	fc = e9 & o
	fd = e8*fa ^ fb*fc ^ base.I64_rotl(fb*fa^e8*fc, d)
	iw = *(*int64)(unsafe.Add(a, uint32(h+48)))
	fe = Q ^ iw
	ff = int64(uint64(fe) >> (uint(d) % 64))
	ix = *(*int64)(unsafe.Add(a, uint32(h)))
	fg = ix ^ ez
	fh = int64(uint64(fg) >> (uint(d) % 64))
	fi = fe & o
	fj = fg & o
	fk = ff*fh ^ fi*fj ^ base.I64_rotl(fi*fh^ff*fj, d)
	bG = h + 96
	aQ = bF + -96
	if 256 < uint32(aQ) {
		h = bG
		bF = aQ
		ez = fk
		eA = fd
		eB = eZ
		eC = e6
		eD = eL
		eE = eS
		goto W
	}
	bH = bG
	bI = aQ
	fl = eS ^ fk
	fm = eL ^ fd
	fn = eZ
	fo = e6
V:
	ae = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[23])))
	u = bH
	bJ = bI
	fp = fl
	fq = fm
	fr = fn
	fs = fo
X:
	iy = *(*int64)(unsafe.Add(a, uint32(u+56)))
	ft = iy ^ ae
	p = 32
	fu = int64(uint64(ft) >> (uint(p) % 64))
	iz = *(*int64)(unsafe.Add(a, uint32(u+24)))
	fv = iz ^ fr
	fw = int64(uint64(fv) >> (uint(p) % 64))
	H = 4294967295
	fx = ft & H
	fy = fv & H
	fz = fu*fw ^ fx*fy ^ base.I64_rotl(fx*fw^fu*fy, p)
	iA = *(*int64)(unsafe.Add(a, uint32(u+48)))
	fA = iA ^ ae
	fB = int64(uint64(fA) >> (uint(p) % 64))
	iB = *(*int64)(unsafe.Add(a, uint32(u+16)))
	fC = iB ^ fs
	fD = int64(uint64(fC) >> (uint(p) % 64))
	fE = fA & H
	fF = fC & H
	fG = fB*fD ^ fE*fF ^ base.I64_rotl(fE*fD^fB*fF, p)
	iC = *(*int64)(unsafe.Add(a, uint32(u+40)))
	fH = iC ^ ae
	fI = int64(uint64(fH) >> (uint(p) % 64))
	iD = *(*int64)(unsafe.Add(a, uint32(u+8)))
	fJ = iD ^ fq
	fK = int64(uint64(fJ) >> (uint(p) % 64))
	fL = fH & H
	fM = fJ & H
	fN = fI*fK ^ fL*fM ^ base.I64_rotl(fL*fK^fI*fM, p)
	iE = *(*int64)(unsafe.Add(a, uint32(u+32)))
	fO = ae ^ iE
	fP = int64(uint64(fO) >> (uint(p) % 64))
	iF = *(*int64)(unsafe.Add(a, uint32(u)))
	fQ = iF ^ fp
	fR = int64(uint64(fQ) >> (uint(p) % 64))
	fS = fO & H
	fT = fQ & H
	fU = fP*fR ^ fS*fT ^ base.I64_rotl(fS*fR^fP*fT, p)
	bK = u + 64
	aR = bJ + -64
	if 128 < uint32(aR) {
		u = bK
		bJ = aR
		fp = fU
		fq = fN
		fr = fz
		fs = fG
		goto X
	}
	v = bK
	Y = aR
	fV = fG ^ fU
	fW = fz ^ fN
	z = ae
	goto I
U:
	i1 = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	i2 = int64(*(*uint32)(unsafe.Add(a, uint32(t+g+-4))))
	af = n ^ i1
	ag = az ^ i2
	goto f
T:
	iZ = *(*int64)(unsafe.Add(a, uint32(t)))
	i0 = *(*int64)(unsafe.Add(a, uint32(t+g+-8)))
	af = iZ ^ n
	ag = i0 ^ az
	goto f
	goto i
}
func Fn1899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ae, b, s, af, y, z, ag, ah, o, ai, aj, A, B, p, h, d int32
	var ak, al, q, i, am, an, j, k, t, C, e, ao, ap, aq, ar, as int32
	var f, at, u, D, au, av, aw, ax, l, ay, az, E, F, G, H, I int32
	var J, aA, K, L, aB, aC, v, N, g, aD, r, w, x, c, O, P int32
	var aE, aF, aG, aH, aI, aJ, n, aK, aL, Q, R int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, S, T, U, V, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, W, X, Y, Z, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, aa, ab, ac, ad, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo int64
	ae = m.G0
	b = ae - 80
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if s == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn1891(m, b+40, af+8, l2, l3)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if z == -1 {
		goto k
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
e:
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = s
a:
	m.G0 = b + 80
	return
j:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	h = Fn1983(m, l2, p)
	a = m.M
	if B == 0 {
		goto l
	}
	if h != 0 {
		goto f
	}
	d = Fn1983(m, l2, B)
	a = m.M
	if d == 0 {
		goto g
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if ak != 2 {
		e = d
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(al)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < i {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = i + 1
	if i == 1073741823 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	if i != 0 {
		e = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = d
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn580(m, b+40, ao, ap, aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ar == 0 {
		goto m
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = V
	aV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = U
	aW = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = T
	aX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = S
	aY = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aY
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = as
	goto a
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	o = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1993(m, b+40, ag, ah, o, y, ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aj != -1 {
		aQ = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aQ
		aR = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aR
		aS = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aS
		aT = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
		aU = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aU
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	goto e
g:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if K == 2 {
		goto o
	}
	L = K
p:
	if L&1 == 0 {
		goto q
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if aB&255 == 0 {
		goto r
	}
q:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn1891(m, b+40, aC+8, l2, l3)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N == -1 {
		goto s
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	goto a
f:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	switch am {
	default:
		e = h
		goto b
	case 1:
		goto h
	case 2:
		goto t
	}
l:
	if h == 0 {
		goto g
	}
	goto f
h:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	goto a
t:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, uint32(an)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if j != p {
		e = h
		goto b
	}
	goto h
m:
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	at = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn1891(m, b+40, at+8, b, l3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if D == -1 {
		goto v
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
c:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	Fn1994(m, b+40, p)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if au == 1 {
		W = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
		X = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
		Y = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
		Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+44)) = Z
		a3 = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a3
		*(*int64)(unsafe.Add(a, uint32(b)+52)) = Y
		a4 = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a4
		*(*int64)(unsafe.Add(a, uint32(b)+60)) = X
		a5 = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a5
		*(*int64)(unsafe.Add(a, uint32(b)+68)) = W
		a6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a6
		av = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = av
		Fn402(m, b+4)
		a = m.M
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1993(m, b+40, aw, ax, l, u, ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if az == -1 {
		goto w
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	if F != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	goto a
y:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn194(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if aE != 2 {
		goto A
	}
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aF)
A:
	Fn1994(m, b+40, p)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aG != 1 {
		goto B
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ad
	bg = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ac
	bh = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ab
	bi = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aa
	bj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bj
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aH
	Fn402(m, b+4)
	a = m.M
	goto a
r:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g != 0 {
		goto C
	}
	w = 1
i:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
D:
	P = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483633
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
o:
	L = aA
	goto p
C:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = m.Env.Malloc(m, g)
	a = m.M
	if r == 0 {
		goto z
	}
	if g == 0 {
		w = r
		goto i
	}
	base.MemoryCopy(m, r, aD, g)
	w = r
	goto i
B:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1993(m, b+40, aI, aJ, n, v, aK)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aL == -1 {
		goto x
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
}
func Fn1910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, ab, b, e, ac, ad, u, ae, v, w, af, g, ag, ah, ai, aj int32
	var ak, al, x, h, f, am, c, y, z, i, A, an, B, C, D, E int32
	var F, ao, ap, aq, j, ar, as, at, k, l, G, au, n, av, aw, H int32
	var o, I, ax, p, d, J, K, ay, az, q, aA, aB, aC, r, aD, aE int32
	var L, N, aF, aG, aH, O, P, aI, aJ, aK, s, Q, R, aL int32
	var aM, S, T, U, V, W, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, X, Y, Z int64
	var aa, ba, bb, bc, bd, be, bf, bg, bh int64
	t = 0
	ab = m.G0
	b = ab - 192
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	u = ad & 33554432
	if u == t {
		goto j
	}
	x = 2
	h = t
	f = l2
k:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch am {
	default:
	case 1:
		goto l
	case 2:
		B = x
		goto d
	}
e:
	Fn1996(m, b, h, f)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if E == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	F = 8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 4
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao + 42528
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(ap)
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	Fn2021(m, b+144, h, f, b+F)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	aP = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	j = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ar == 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = as
	aS = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aV
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
a:
	m.G0 = b + 192
	return
o:
	aL = m.G1
	Fn167(m, aL+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Q = 0
	R = m.Env.PyList_GetSlice(m, s, Q, int32(2147483647))
	a = m.M
	if R == Q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R
	goto a
p:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aK
	be = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bh
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	goto a
f:
	aD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aD
	a9 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aE == 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+136))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(L) < uint32(N) {
		goto r
	}
q:
	aF = m.G1
	Fn368(m, b+144, b+128, aF+494512)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aG == 0 {
		goto s
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = aa
	ba = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = Z
	bb = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = Y
	bc = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = X
	bd = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bd
	aH = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aH
	goto a
t:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a8
	aC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	goto a
u:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn194(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(B)
	goto e
l:
	if u != 0 {
		goto e
	}
	B = 0
	goto d
g:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	z = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	aM = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aM
	i = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = z
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+15))) = uint8(A)
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(A)
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
y:
	Fn1261(m, b+144)
	a = m.M
	goto g
j:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if v == 2 {
		goto z
	}
	w = v
A:
	af = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g {
		goto c
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = g + 1
	if g == 1073741823 {
		goto c
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = g
	if g != 0 {
		goto c
	}
	ai = m.G5
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
c:
	if w&1 != 0 {
		goto g
	}
	Fn2020(m, b+144, l2)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aj != -1 {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+152))
	al = *(*int32)(unsafe.Add(a, uint32(b)+148))
	x = 0
	h = al
	f = ak
	goto k
z:
	w = ae
	goto A
n:
	if j != -1 {
		goto B
	}
	r = b + 72
	goto f
m:
	if h != 0 {
		goto h
	}
	if f == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if at == 0 {
		goto C
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(l) < uint32(G) {
		goto D
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if au != 0 {
		H = k
		o = l
		goto i
	}
	s = k
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 4
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay + 42528
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	Fn2022(m, b+144, h, f, b+8)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	az = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	aY = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	q = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aA != 0 {
		goto p
	}
	if q != -1 {
		goto t
	}
	r = b + 112
	goto f
D:
	p = m.Env.Malloc(m, int32(4))
	a = m.M
	if p == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 1953720652
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
E:
	K = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 19327352857
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
i:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(o) <= uint32(I) {
		s = H
		goto b
	}
	ax = m.G1
	Fn655(m, b+156, ax+42528, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 6442450970
	Fn1267(m, l0, b+144, e)
	a = m.M
	goto a
C:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if av == 0 {
		s = n
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	H = n
	o = aw
	goto i
B:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a4
	aB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	goto a
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aJ
	goto a
r:
	O = b + 144
	P = 4
	aI = m.G1
	Fn655(m, O|P, aI+42528, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = -2147483623
	Fn1267(m, l0, O, e)
	a = m.M
	Fn399(m, b+128)
	a = m.M
	goto a
}
func Fn1977(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aM, b, K, L, q, e, aN, N, O, P, Q, r, aO, aP, s, aQ int32
	var aR, aS, R, f, S, t, aT, aU, aV, aW, aX, aY, u, aZ, a0, a1 int32
	var a2, T, a3, a4, a5, a6, U, j, a7, a8, a9, V, W, X, Y, Z int32
	var v, aa, ab, k, ac, ad, ae, w, g, ba, bb, x, bc, bd, be, af int32
	var h, ag, y, bf, bg, bh, bi, ah, ai, z, bj, A, c, aj, ak, al int32
	var i, am, bk, bl, bm, bn, l, bo, an, ao, ap, n, bp, o, bq, aq int32
	var ar, as, at, au, br, bs, bt, av, aw, ax, bu, bv, bw, B, bx, by int32
	var bz, bA, ay, bB, bC, bD, bE, az, aA, bF, bG, bH, bI, bJ, bK, bL int32
	var aB, aC, p, aD, bM, d, C, aE, D, aF, bN, aG, E, F, bO, bP int32
	var bQ, bR, bS, G, aH, aI, bT, aJ, bU, bV, aK, aL, bW, H, I, J int32
	_ = aN
	aM = m.G0
	b = aM - 576
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K == 2 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, b+12, l1+8, int32(92))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	e = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	aN = base.B2i32(4 < uint32(e))
	if 4 < uint32(e) {
		goto n
	}
	N = e
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	if 4 < uint32(e) {
		goto p
	}
	O = 0
q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	if 4 < uint32(e) {
		goto r
	}
	P = L
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	Q = b + 144
	r = b + 116
t:
	Fn2370(m, b+256, r)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if aO == -2 {
		goto u
	}
	base.MemoryCopy(m, b+184, b+256, int32(72))
v:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if aY == -2 {
		goto w
	}
	u = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aZ == u {
		T = u
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a2 = base.I32_div_u_s(a0-a1, int32(72))
	T = a2
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a3 == 0 {
		U = u
		goto y
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	a6 = base.I32_div_u_s(a4-a5, int32(72))
	U = a6
y:
	j = U + T
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a7 == 2 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a8 == a9 {
		goto f
	}
	V = 0
	W = b + 256
z:
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	if 29826161 <= uint32(j) {
		goto A
	}
	X = 3
	if uint32(X) < uint32(j) {
		goto B
	}
	Y = X
C:
	Z = Y + 1
	v = Z * 72
	if v == 0 {
		ab = 0
		k = 8
		goto D
	}
	aa = m.Env.Malloc(m, v)
	a = m.M
	if aa == 0 {
		goto E
	}
	ab = Z
	k = aa
D:
	base.MemoryCopy(m, k, b+184, int32(72))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ab
	base.MemoryCopy(m, b+256, b+4, int32(168))
	ad = b + 396
	ae = b + 368
	w = k
	g = ac
g:
	Fn2370(m, b+504, ae)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if ba == -2 {
		goto F
	}
	base.MemoryCopy(m, b+424, b+504, int32(72))
G:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if bv == -2 {
		goto H
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if g != bw {
		G = w
		goto h
	}
	B = 0
	bx = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if bx == B {
		ay = B
		goto I
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+380))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+372))
	bA = base.I32_div_u_s(by-bz, int32(72))
	ay = bA
I:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if bB == 0 {
		az = B
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+408))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+400))
	bE = base.I32_div_u_s(bC-bD, int32(72))
	az = bE
J:
	aA = az + ay
	bF = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bF == 2 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+364))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if bG == bH {
		goto i
	}
	aB = 0
	aC = b + 504
K:
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	p = b + 172
	aD = aA + 1
	bM = m.G0
	d = bM - 16
	m.G0 = d
	C = aD + g
	if uint32(aD) <= uint32(C) {
		goto L
	}
	aE = 0
	Fn257(m, aE, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = b + 576
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto j
w:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bU == 2 {
		goto M
	}
	Fn2371(m, b+4)
	a = m.M
M:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bV == 0 {
		goto N
	}
	Fn1887(m, r)
	a = m.M
N:
	aK = 0
	aL = 8
	bW = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bW != 0 {
		goto O
	}
	H = aK
	I = aL
	J = 0
	goto c
E:
	Fn194(m, 8, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aJ = m.G1
	Fn217(m, aJ+202154, 35, aJ+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn2084(m, l0, bT, l2)
	a = m.M
	goto j
n:
	N = L
	goto o
p:
	O = e
	goto q
r:
	P = 0
	goto s
P:
	Fn2370(m, b+184, Q)
	a = m.M
	goto v
u:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aP == 2 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == aQ {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s + 1
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if uint32(aR) < 5 {
		R = b + 8
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = aS
Q:
	f = R + s*24
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if S == -1 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aX == 0 {
		goto R
	}
	Fn1887(m, r)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t + aT*72
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	goto t
d:
	goto P
f:
	V = j
	W = b + 504
	goto z
B:
	Y = j
	goto C
F:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bb == 2 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+360))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if x == bc {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = x + 1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(bd) < 5 {
		af = b + 260
		goto S
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+264))
	af = be
S:
	h = af + x*24
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if ag == -1 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if ah == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+380))
	z = *(*int32)(unsafe.Add(a, uint32(b)+372))
	bj = base.I32_div_u_s(ai-z, int32(72))
	if ai == z {
		goto T
	}
	A = 0
U:
	c = z + A*72
	Fn981(m, c+16)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aj == -1 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	al = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if al == 0 {
		goto V
	}
	i = ak
	am = al
W:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	switch bk {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
b:
	ap = am + -1
	if ap != 0 {
		i = i + 16
		am = ap
		goto W
	}
V:
	if aj == 0 {
		goto l
	}
	m.Env.Free(m, ak)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n != -1 {
		goto Z
	}
	bp = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[0])))
	if 0 < bq {
		goto aa
	}
	Fn224(m, o)
	a = m.M
a:
	ax = A + 1
	if ax != bj {
		A = ax
		goto U
	}
T:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if bu == 0 {
		goto k
	}
	m.Env.Free(m, ah)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = y + bf*72
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = y
	goto g
e:
	Fn2370(m, b+424, ad)
	a = m.M
	goto G
Y:
	bn = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[0])))
	if 0 < bo {
		goto ab
	}
	Fn224(m, l)
	a = m.M
	goto b
X:
	bl = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bl == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.Env.Free(m, bm)
	a = m.M
	goto b
ab:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
Z:
	if n < 0 {
		goto ac
	}
	as = 3
ad:
	switch as {
	case 0, 1, 2, 4:
		goto a
	case 3:
		goto ae
	case 5:
		goto af
	case 6:
		goto ag
	default:
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = au + -1
	if au != 1 {
		goto a
	}
	Fn1270(m, c+4)
	a = m.M
	goto a
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
ag:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + -1
	if aw != 1 {
		goto a
	}
	Fn1271(m, c+4)
	a = m.M
	goto a
af:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bs < 1 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.Env.Free(m, bt)
	a = m.M
	goto a
ae:
	if n == 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.Env.Free(m, br)
	a = m.M
	goto a
ac:
	as = n ^ -2147483648
	goto ad
h:
	aH = 72
	base.MemoryCopy(m, G+g*aH, b+424, aH)
	aI = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aI
	w = G
	g = aI
	goto g
i:
	aB = aA
	aC = b + 500
	goto K
H:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bI == 2 {
		goto ah
	}
	Fn2371(m, b+256)
	a = m.M
ah:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if bJ == 0 {
		goto ai
	}
	Fn1887(m, ae)
	a = m.M
ai:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if bK == 0 {
		goto aj
	}
	Fn1887(m, ad)
	a = m.M
aj:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+172))
	H = bL
	I = w
	J = g
	goto c
ak:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+176))
	G = bS
	goto h
L:
	D = 4
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	bN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aG = aF << 1
	if uint32(C) < uint32(aG) {
		goto al
	}
	E = C
am:
	if uint32(E) < uint32(D) {
		goto an
	}
	F = E
ao:
	Fn259(m, d+D, aF, bN, F, 8, 72)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bO != 1 {
		goto ap
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, bP, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	E = aG
	goto am
an:
	F = D
	goto ao
ap:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bR
	m.G0 = d + 16
	goto ak
O:
	Fn1887(m, Q)
	a = m.M
	H = aK
	I = aL
	J = 0
	goto c
}
func Fn2026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var l, aI, b, Q, s, d, aJ, aK, t, B, n, j, g, f, aL, u int32
	var R, S, T, o, aM, U, V, aN, aO, W, X, C, c, Y, v, Z int32
	var aP, w, aa, aQ, aR, D, e, ab, ac, ad, aS, p, aT, x, aU, h int32
	var E, ae, F, af, aV, ag, G, H, aW, aX, aY, aZ, a0, a1, I, J int32
	var ah, K, L, ai, aj, ak, N, a2, i, O, al, a3, am, P, a4, a5 int32
	var a6, a7, a8, an, y, ao, z, ap, aq, ar, A, as, at, au, k, q int32
	var r, av, a9, aw, ax, ay int32
	var az, aA, ba, bb, bc, bd, aB, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, aC, aD, aE, aF, aG, aH int64
	var bx, by, bz, bA, bB, bC int64
	l = 0
	aI = m.G0
	b = aI - 352
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 34359738368
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+37)))
	Fn297(m, b+24, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Q)
	az = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	ba = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	aB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	s = b + 88
	d = base.I32_wrap_i64(az)
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	t = b + 336
	B = base.I32_wrap_i64(aB)
	n = aK
	j = l
	g = 8
	f = l
l:
	Fn297(m, b+280, d)
	a = m.M
	be = *(*int64)(unsafe.Add(a, uint32(s)))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(s)+8))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(s)+24))
	bj = *(*int64)(unsafe.Add(a, uint32(s)+16))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bi
	aL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	if B == 2 {
		goto m
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bq
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	R = base.B2i32(base.I32_wrap_i64(aA)&255 != l) & base.B2i32(u == 2)
	if R != 0 {
		goto n
	}
	S = 0
o:
	*(*uint8)(unsafe.Add(a, uint32(l7)+37)) = uint8(S)
	T = 1
	o = n + T
	if B&T != 0 {
		goto p
	}
	Fn2023(m, b+168, l1, aL, l7, l6)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	switch aM + 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	case 3:
		goto s
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
c:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if u == 2 {
		goto t
	}
	Fn440(m, b+80)
	a = m.M
t:
	Fn1268(m, b+12)
	a = m.M
b:
	m.G0 = b + 352
	return
a:
	if l8 == 0 {
		ay = r
		goto e
	}
	av = 0
	if k == av {
		ay = av
		goto e
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bC
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if u == 2 {
		goto b
	}
	Fn440(m, b+80)
	a = m.M
	goto b
s:
	Fn1261(m, b+168)
	a = m.M
	k = j
	q = g
	r = f
	goto a
u:
	Fn194(m, 8, 48)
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
w:
	Fn194(m, 1, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if R != 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+172))
	p = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(p) <= uint32(aT-f) {
		goto A
	}
	x = b + 12
	aU = m.G0
	h = aU - 16
	m.G0 = h
	E = p + f
	if uint32(p) <= uint32(E) {
		goto B
	}
	ae = 0
	Fn257(m, ae, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if l4 != 1 {
		k = j
		q = g
		r = f
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if uint32(aP) <= uint32(l5) {
		k = j
		q = g
		r = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	w = m.Env.Malloc(m, int32(3))
	a = m.M
	if w == 0 {
		goto w
	}
	aa = m.G1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(aQ)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(aR)
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
C:
	ac = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = l5
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = 3
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 3
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	bs = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bv
	Fn2024(m, b+208|4, b+168)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = -2147483620
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = X
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == X {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
D:
	v = m.Env.Malloc(m, int32(48))
	a = m.M
	if v == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	bw = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bw
	aC = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aG
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_extend_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aG
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aN == 2 {
		goto E
	}
	Fn440(m, b+80)
	a = m.M
E:
	if j == 0 {
		goto F
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aO
	br = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = br
	W = 0
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	goto b
n:
	S = Q
	goto o
F:
	Fn1268(m, b+12)
	a = m.M
	W = -1
	goto G
z:
	Fn1268(m, b+168|4)
	a = m.M
	k = j
	q = g
	r = f
	goto a
h:
	if aS == 0 {
		goto H
	}
	m.Env.Free(m, ad)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	k = A
	q = as
	r = A
	goto a
i:
	ah = 72
	aH = base.I64_extend_i32_u(n)
	K = ad
	L = I + J*ah
	ai = J
	aj = p * ah
I:
	base.MemoryCopy(m, b+280, K, int32(72))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if ak == -1 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if N != ak {
		goto j
	}
	a2 = m.G0
	i = a2 - 16
	m.G0 = i
	O = 4
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	am = al << 1
	if uint32(O) < uint32(am) {
		goto K
	}
	P = O
L:
	Fn259(m, i+O, al, a3, P, 8, 16)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a4 != 1 {
		goto M
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, a5, a6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if p == 0 {
		A = f
		as = g
		goto h
	}
	I = g
	J = f
	goto i
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = a0
	J = a1
	goto i
B:
	F = 4
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	aV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ag = af << 1
	if uint32(E) < uint32(ag) {
		goto O
	}
	G = E
P:
	if uint32(G) < uint32(F) {
		goto Q
	}
	H = G
R:
	Fn259(m, h+F, af, aV, H, 8, 72)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aW != 1 {
		goto S
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, aX, aY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	G = ag
	goto P
Q:
	H = F
	goto R
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = H
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aZ
	m.G0 = h + 16
	goto N
T:
	A = aq
	as = I
	goto h
k:
	z = 72
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ao
	ap = b + 208
	base.MemoryCopy(m, ap, b+280, z)
	base.MemoryCopy(m, L, ap, z)
	aq = ai + 1
	ar = aj + -72
	if ar != 0 {
		K = K + z
		L = L + z
		ai = aq
		aj = ar
		goto I
	}
	goto T
J:
	y = m.Env.Malloc(m, int32(48))
	a = m.M
	if y == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(y))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 3
	ao = 1
	goto k
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	an = a8 + N<<4
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(an))) = 2
	ao = N + 1
	goto k
K:
	P = am
	goto L
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = P
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = a7
	m.G0 = i + 16
	goto j
e:
	B = u
	n = o
	j = k
	g = q
	f = ay
	goto l
}
func Fn2066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var l, aI, b, Q, s, d, aJ, aK, t, B, n, j, g, f, aL, u int32
	var R, S, T, o, aM, U, V, aN, aO, W, X, C, c, Y, v, Z int32
	var aP, w, aa, aQ, D, e, ab, ac, ad, aR, p, aS, x, aT, h, E int32
	var ae, F, af, aU, ag, G, H, aV, aW, aX, aY, aZ, a0, I, J, ah int32
	var K, L, ai, aj, ak, N, a1, i, O, al, a2, am, P, a3, a4, a5 int32
	var a6, a7, an, y, ao, z, ap, aq, ar, A, as, at, au, k, q, r int32
	var av, a8, aw, ax, ay int32
	var az, aA, a9, ba, bb, bc, aB, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, aC, aD, aE, aF, aG, bw int64
	var aH, bx, by, bz, bA, bB, bC int64
	l = 0
	aI = m.G0
	b = aI - 352
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 34359738368
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+37)))
	Fn297(m, b+24, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Q)
	az = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	aB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	s = b + 88
	d = base.I32_wrap_i64(az)
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	t = b + 336
	B = base.I32_wrap_i64(aB)
	n = aK
	j = l
	g = 8
	f = l
l:
	Fn297(m, b+280, d)
	a = m.M
	bd = *(*int64)(unsafe.Add(a, uint32(s)))
	be = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(s)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(s)+24))
	bi = *(*int64)(unsafe.Add(a, uint32(s)+16))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bh
	aL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	if B == 2 {
		goto m
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	R = base.B2i32(base.I32_wrap_i64(aA)&255 != l) & base.B2i32(u == 2)
	if R != 0 {
		goto n
	}
	S = 0
o:
	*(*uint8)(unsafe.Add(a, uint32(l7)+37)) = uint8(S)
	T = 1
	o = n + T
	if B&T != 0 {
		goto p
	}
	Fn2065(m, b+168, l1, aL, l7, l6)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	switch aM + 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	case 3:
		goto s
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
c:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if u == 2 {
		goto t
	}
	Fn440(m, b+80)
	a = m.M
t:
	Fn1268(m, b+12)
	a = m.M
b:
	m.G0 = b + 352
	return
a:
	if l8 == 0 {
		ay = r
		goto e
	}
	av = 0
	if k == av {
		ay = av
		goto e
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bC
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if u == 2 {
		goto b
	}
	Fn440(m, b+80)
	a = m.M
	goto b
s:
	Fn1261(m, b+168)
	a = m.M
	k = j
	q = g
	r = f
	goto a
u:
	Fn194(m, 8, 48)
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
w:
	Fn194(m, 1, 9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if R != 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+172))
	p = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(p) <= uint32(aS-f) {
		goto A
	}
	x = b + 12
	aT = m.G0
	h = aT - 16
	m.G0 = h
	E = p + f
	if uint32(p) <= uint32(E) {
		goto B
	}
	ae = 0
	Fn257(m, ae, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if l4 != 1 {
		k = j
		q = g
		r = f
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if uint32(aP) <= uint32(l5) {
		k = j
		q = g
		r = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	w = m.Env.Malloc(m, int32(9))
	a = m.M
	if w == 0 {
		goto w
	}
	aa = m.G1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(aQ)
	bw = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(w))) = bw
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
C:
	ac = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = l5
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = 9
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 9
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	br = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	Fn2024(m, b+208|4, b+168)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = -2147483620
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = X
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == X {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
D:
	v = m.Env.Malloc(m, int32(48))
	a = m.M
	if v == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	bv = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bv
	aC = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aG
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_extend_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aG
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aN == 2 {
		goto E
	}
	Fn440(m, b+80)
	a = m.M
E:
	if j == 0 {
		goto F
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aO
	bq = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bq
	W = 0
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	goto b
n:
	S = Q
	goto o
F:
	Fn1268(m, b+12)
	a = m.M
	W = -1
	goto G
z:
	Fn1268(m, b+168|4)
	a = m.M
	k = j
	q = g
	r = f
	goto a
h:
	if aR == 0 {
		goto H
	}
	m.Env.Free(m, ad)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	k = A
	q = as
	r = A
	goto a
i:
	ah = 72
	aH = base.I64_extend_i32_u(n)
	K = ad
	L = I + J*ah
	ai = J
	aj = p * ah
I:
	base.MemoryCopy(m, b+280, K, int32(72))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if ak == -1 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if N != ak {
		goto j
	}
	a1 = m.G0
	i = a1 - 16
	m.G0 = i
	O = 4
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	am = al << 1
	if uint32(O) < uint32(am) {
		goto K
	}
	P = O
L:
	Fn259(m, i+O, al, a2, P, 8, 16)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a3 != 1 {
		goto M
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, a4, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if p == 0 {
		A = f
		as = g
		goto h
	}
	I = g
	J = f
	goto i
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = aZ
	J = a0
	goto i
B:
	F = 4
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	aU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ag = af << 1
	if uint32(E) < uint32(ag) {
		goto O
	}
	G = E
P:
	if uint32(G) < uint32(F) {
		goto Q
	}
	H = G
R:
	Fn259(m, h+F, af, aU, H, 8, 72)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aV != 1 {
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, aW, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	G = ag
	goto P
Q:
	H = F
	goto R
S:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = H
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aY
	m.G0 = h + 16
	goto N
T:
	A = aq
	as = I
	goto h
k:
	z = 72
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ao
	ap = b + 208
	base.MemoryCopy(m, ap, b+280, z)
	base.MemoryCopy(m, L, ap, z)
	aq = ai + 1
	ar = aj + -72
	if ar != 0 {
		K = K + z
		L = L + z
		ai = aq
		aj = ar
		goto I
	}
	goto T
J:
	y = m.Env.Malloc(m, int32(48))
	a = m.M
	if y == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(y))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 3
	ao = 1
	goto k
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	an = a7 + N<<4
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(an))) = 2
	ao = N + 1
	goto k
K:
	P = am
	goto L
M:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = P
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = a6
	m.G0 = i + 16
	goto j
e:
	B = u
	n = o
	j = k
	g = q
	f = ay
	goto l
}
func Fn2120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, a1, b, a2, a3, ai, aj, ak, al, am, J, s, l, an, a4, a5 int32
	var a6, K, ao, L, ap, aq, ar, as, N, at, a7, a8, a9, O, B, ba int32
	var bb, au, C, P, av, bc, Q, bd, t, be, bf, bg, aw, ax, R, u int32
	var bh, bi, ay, bj, az, aA, S, T, U, aB, aC, bk, V, o, n, aD int32
	var v, d, D, e, f, c, bl, bm, bn, W, p, X, Y, w, bo, bp int32
	var aE, aF, bq, br, bs, Z, q, bt, bu, aG, E, aa, aH, bv, ab, bw int32
	var x, bx, by, bz, aI, ac, aJ, y, bA, bB, bC, bD, aK, aL, bE, bF int32
	var ad, F, g, h, i, j, k, bG, aM, aN, aO, aP, aQ, aR, G, z int32
	var ae, H, A, I, aS, aT, aU, bH, af, aV, ag, aW, aX, aY, aZ, ah int32
	var a0 int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	r = 0
	a1 = m.G0
	b = a1 - 288
	m.G0 = b
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if a2 != 1 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a3 == -2 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	aj = 2
q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ak == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	am = 4
	J = b + 44
	s = b | am
	l = al
	an = r
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn1873(m, b, a4+8, l2, l3)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a5 == 0 {
		goto s
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a6 == 2 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 4 < uint32(K) {
		goto t
	}
	if K == 0 {
		goto a
	}
	ao = K
	L = J
u:
	Fn1268(m, L)
	a = m.M
	ap = ao + -1
	if ap != 0 {
		ao = ap
		L = L + 24
		goto u
	}
a:
	m.G0 = b + 288
	return
o:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bj == -2 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l1
	aA = 2
w:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	T = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aB == 0 {
		goto g
	}
	aC = 4
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	V = b + 188
	o = b + 144 | aC
	n = bk
	aD = aB << (uint(aC) % 32)
	v = 0
	d = 2
	D = r
	e = r
	f = r
	c = r
x:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	bl = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn1873(m, b+144, bm+8, l2, l3)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	switch bn + 1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	case 3:
		goto A
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bT
B:
	if d == 2 {
		goto c
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[0])))
	if 0 < bD {
		goto C
	}
	Fn224(m, c)
	a = m.M
c:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bH == 2 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if 4 < uint32(af) {
		goto D
	}
	if af == 0 {
		goto a
	}
	aV = af
	ag = V
E:
	Fn1268(m, ag)
	a = m.M
	aW = aV + -1
	if aW != 0 {
		aV = aW
		ag = ag + 24
		goto E
	}
	goto a
p:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ai
	aj = ai
	goto q
f:
	Fn2189(m, l0, b+40, l2)
	a = m.M
	goto a
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a7 != -1 {
		goto F
	}
	O = 0
	B = an
G:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ba == 2 {
		goto H
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	au = bb + 8
	C = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(C) < 5 {
		goto I
	}
	P = b + 44
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if av != C {
		Q = av
		goto J
	}
	Fn1976(m, b+40)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = bc
J:
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	t = bd + Q*24
	bN = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(t))) = bN
	be = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = au
h:
	ay = l + 16
	if ay != al+ak<<(uint(am)%32) {
		l = ay
		an = B
		goto r
	}
	goto f
t:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ar = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if ar == 0 {
		goto K
	}
	as = ar
	N = aq
L:
	Fn1268(m, N)
	a = m.M
	at = as + -1
	if at != 0 {
		as = at
		N = N + 24
		goto L
	}
K:
	m.Env.Free(m, aq)
	a = m.M
	goto a
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	O = a9
	B = a8
	goto G
H:
	Fn1268(m, s)
	a = m.M
	goto h
I:
	if C != 4 {
		aw = C
		ax = J
		R = b + 140
		goto M
	}
	Fn1976(m, b+40)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aw = bf
	ax = bg
	R = J
M:
	u = ax + aw*24
	bh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bh
	bO = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(u))) = bO
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = au
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bi + 1
	goto h
v:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = az
	aA = az
	goto w
N:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto c
g:
	Fn2189(m, l0, b+184, l2)
	a = m.M
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l3))) = U
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(S)
	if z == 2 {
		goto P
	}
	switch S {
	default:
	case 1:
		goto Q
	case 2:
		aT = A
		goto i
	}
j:
	if z&1 == 0 {
		goto R
	}
	if U != 0 {
		aU = T
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	aU = 0
S:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aU + H
R:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	goto c
e:
	aS = aD + -16
	if aS != 0 {
		n = n + 16
		aD = aS
		v = G
		d = z
		D = ae
		e = H
		f = A
		c = I
		goto x
	}
	goto O
k:
	Fn1261(m, b+144)
	a = m.M
	G = aM
	z = aN
	ae = aO
	H = aP
	A = aQ
	I = aR
	goto e
b:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bG < 1 {
		G = v
		z = g
		ae = h
		H = i
		A = j
		I = k
		goto e
	}
	aM = v
	aN = g
	aO = h
	aP = i
	aQ = j
	aR = k
	goto k
d:
	g = W
	h = w
	i = w
	j = Y
	k = p
	goto b
l:
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[0])))
	if 0 < bF {
		goto T
	}
	Fn224(m, p)
	a = m.M
	g = d
	h = w
	i = e
	j = f
	k = c
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l3))) = U
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto B
A:
	aM = base.B2i32(d == 2) | v
	aN = d
	aO = D
	aP = e
	aQ = f
	aR = c
	goto k
z:
	if d == 2 {
		goto V
	}
	Fn1268(m, o)
	a = m.M
	G = v
	z = d
	ae = D
	H = e
	A = f
	I = c
	goto e
y:
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+148))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if X != 2 {
		goto W
	}
	if W == 0 {
		goto U
	}
W:
	if X == 255 {
		goto X
	}
	Y = X
Y:
	w = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if d == 2 {
		goto d
	}
	if W&d == 0 {
		goto m
	}
	if e == w {
		goto m
	}
	if uint32(e) < uint32(w) {
		goto n
	}
	goto l
X:
	Y = 0
	goto Y
n:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[0])))
	if 0 < bp {
		goto Z
	}
	Fn224(m, c)
	a = m.M
	goto d
m:
	if uint32(Y) <= uint32(f&255) {
		goto l
	}
	goto n
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
V:
	bq = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bq != -1 {
		goto aa
	}
	Z = 0
	q = D
ab:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bt == 2 {
		goto ac
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	aG = bu + 8
	E = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if uint32(E) < 5 {
		goto ad
	}
	aa = b + 188
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aH != E {
		ab = aH
		goto ae
	}
	Fn1976(m, b+184)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bv
ae:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab + 1
	bw = *(*int32)(unsafe.Add(a, uint32(b)+192))
	x = bw + ab*24
	bU = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(x))) = bU
	bx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aG
	g = 2
	h = q
	i = e
	j = f
	k = c
	goto b
aa:
	br = *(*int32)(unsafe.Add(a, uint32(n+12)))
	bs = *(*int32)(unsafe.Add(a, uint32(n+8)))
	Z = bs
	q = br
	goto ab
ac:
	Fn1268(m, o)
	a = m.M
	g = 2
	h = q
	i = e
	j = f
	k = c
	goto b
ad:
	if E != 4 {
		aI = E
		ac = b + 284
		aJ = V
		goto af
	}
	Fn1976(m, b+184)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(b+188)))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aI = by
	ac = V
	aJ = bz
af:
	y = aJ + aI*24
	bA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bA
	bV = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(y))) = bV
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aG
	bB = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bB + 1
	g = 2
	h = q
	i = e
	j = f
	k = c
	goto b
C:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
T:
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		g = d
		h = ad
		i = e
		j = f
		k = c
		goto b
	}
	F = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	if F != 0 {
		g = d
		h = F
		i = e
		j = f
		k = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = d
	h = F
	i = e
	j = f
	k = c
	goto b
P:
	if G&1 != 0 {
		goto N
	}
	goto g
i:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aT)
	goto j
Q:
	if A&255 != 0 {
		goto j
	}
	aT = 0
	goto i
D:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aY = *(*int32)(unsafe.Add(a, uint32(b+188)))
	if aY == 0 {
		goto ag
	}
	aZ = aY
	ah = aX
ah:
	Fn1268(m, ah)
	a = m.M
	a0 = aZ + -1
	if a0 != 0 {
		aZ = a0
		ah = ah + 24
		goto ah
	}
ag:
	m.Env.Free(m, aX)
	a = m.M
	goto a
}
func Fn2189(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aM, b, K, L, q, e, aN, N, O, P, Q, r, aO, aP, s, aQ int32
	var aR, aS, R, f, S, t, aT, aU, aV, aW, aX, aY, u, aZ, a0, a1 int32
	var a2, T, a3, a4, a5, a6, U, j, a7, a8, a9, V, W, X, Y, Z int32
	var v, aa, ab, k, ac, ad, ae, w, g, ba, bb, x, bc, bd, be, af int32
	var h, ag, y, bf, bg, bh, bi, ah, ai, z, bj, A, c, aj, ak, al int32
	var i, am, bk, bl, bm, bn, l, bo, an, ao, ap, n, bp, o, bq, aq int32
	var ar, as, at, au, br, bs, bt, av, aw, ax, bu, bv, bw, B, bx, by int32
	var bz, bA, ay, bB, bC, bD, bE, az, aA, bF, bG, bH, bI, bJ, bK, bL int32
	var aB, aC, p, aD, bM, d, C, aE, D, aF, bN, aG, E, F, bO, bP int32
	var bQ, bR, bS, G, aH, aI, bT, aJ, bU, bV, aK, aL, bW, H, I, J int32
	_ = aN
	aM = m.G0
	b = aM - 576
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K == 2 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, b+12, l1+8, int32(92))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	e = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	aN = base.B2i32(4 < uint32(e))
	if 4 < uint32(e) {
		goto n
	}
	N = e
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	if 4 < uint32(e) {
		goto p
	}
	O = 0
q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	if 4 < uint32(e) {
		goto r
	}
	P = L
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	Q = b + 144
	r = b + 116
t:
	Fn2370(m, b+256, r)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if aO == -2 {
		goto u
	}
	base.MemoryCopy(m, b+184, b+256, int32(72))
v:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if aY == -2 {
		goto w
	}
	u = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aZ == u {
		T = u
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a2 = base.I32_div_u_s(a0-a1, int32(72))
	T = a2
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a3 == 0 {
		U = u
		goto y
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	a6 = base.I32_div_u_s(a4-a5, int32(72))
	U = a6
y:
	j = U + T
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a7 == 2 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a8 == a9 {
		goto f
	}
	V = 0
	W = b + 256
z:
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	if 29826161 <= uint32(j) {
		goto A
	}
	X = 3
	if uint32(X) < uint32(j) {
		goto B
	}
	Y = X
C:
	Z = Y + 1
	v = Z * 72
	if v == 0 {
		ab = 0
		k = 8
		goto D
	}
	aa = m.Env.Malloc(m, v)
	a = m.M
	if aa == 0 {
		goto E
	}
	ab = Z
	k = aa
D:
	base.MemoryCopy(m, k, b+184, int32(72))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ab
	base.MemoryCopy(m, b+256, b+4, int32(168))
	ad = b + 396
	ae = b + 368
	w = k
	g = ac
g:
	Fn2370(m, b+504, ae)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if ba == -2 {
		goto F
	}
	base.MemoryCopy(m, b+424, b+504, int32(72))
G:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if bv == -2 {
		goto H
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if g != bw {
		G = w
		goto h
	}
	B = 0
	bx = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if bx == B {
		ay = B
		goto I
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+380))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+372))
	bA = base.I32_div_u_s(by-bz, int32(72))
	ay = bA
I:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if bB == 0 {
		az = B
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+408))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+400))
	bE = base.I32_div_u_s(bC-bD, int32(72))
	az = bE
J:
	aA = az + ay
	bF = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bF == 2 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+364))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if bG == bH {
		goto i
	}
	aB = 0
	aC = b + 504
K:
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	p = b + 172
	aD = aA + 1
	bM = m.G0
	d = bM - 16
	m.G0 = d
	C = aD + g
	if uint32(aD) <= uint32(C) {
		goto L
	}
	aE = 0
	Fn257(m, aE, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = b + 576
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto j
w:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bU == 2 {
		goto M
	}
	Fn2371(m, b+4)
	a = m.M
M:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bV == 0 {
		goto N
	}
	Fn1887(m, r)
	a = m.M
N:
	aK = 0
	aL = 8
	bW = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bW != 0 {
		goto O
	}
	H = aK
	I = aL
	J = 0
	goto c
E:
	Fn194(m, 8, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aJ = m.G1
	Fn217(m, aJ+202154, 35, aJ+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn2231(m, l0, bT, l2)
	a = m.M
	goto j
n:
	N = L
	goto o
p:
	O = e
	goto q
r:
	P = 0
	goto s
P:
	Fn2370(m, b+184, Q)
	a = m.M
	goto v
u:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aP == 2 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == aQ {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s + 1
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if uint32(aR) < 5 {
		R = b + 8
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = aS
Q:
	f = R + s*24
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if S == -1 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aX == 0 {
		goto R
	}
	Fn1887(m, r)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t + aT*72
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	goto t
d:
	goto P
f:
	V = j
	W = b + 504
	goto z
B:
	Y = j
	goto C
F:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bb == 2 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+360))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if x == bc {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = x + 1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(bd) < 5 {
		af = b + 260
		goto S
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+264))
	af = be
S:
	h = af + x*24
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if ag == -1 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if ah == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+380))
	z = *(*int32)(unsafe.Add(a, uint32(b)+372))
	bj = base.I32_div_u_s(ai-z, int32(72))
	if ai == z {
		goto T
	}
	A = 0
U:
	c = z + A*72
	Fn981(m, c+16)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aj == -1 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	al = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if al == 0 {
		goto V
	}
	i = ak
	am = al
W:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	switch bk {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
b:
	ap = am + -1
	if ap != 0 {
		i = i + 16
		am = ap
		goto W
	}
V:
	if aj == 0 {
		goto l
	}
	m.Env.Free(m, ak)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n != -1 {
		goto Z
	}
	bp = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[0])))
	if 0 < bq {
		goto aa
	}
	Fn224(m, o)
	a = m.M
a:
	ax = A + 1
	if ax != bj {
		A = ax
		goto U
	}
T:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if bu == 0 {
		goto k
	}
	m.Env.Free(m, ah)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = y + bf*72
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = y
	goto g
e:
	Fn2370(m, b+424, ad)
	a = m.M
	goto G
Y:
	bn = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[0])))
	if 0 < bo {
		goto ab
	}
	Fn224(m, l)
	a = m.M
	goto b
X:
	bl = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bl == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.Env.Free(m, bm)
	a = m.M
	goto b
ab:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
Z:
	if n < 0 {
		goto ac
	}
	as = 3
ad:
	switch as {
	case 0, 1, 2, 4:
		goto a
	case 3:
		goto ae
	case 5:
		goto af
	case 6:
		goto ag
	default:
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = au + -1
	if au != 1 {
		goto a
	}
	Fn1270(m, c+4)
	a = m.M
	goto a
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
ag:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + -1
	if aw != 1 {
		goto a
	}
	Fn1271(m, c+4)
	a = m.M
	goto a
af:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bs < 1 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.Env.Free(m, bt)
	a = m.M
	goto a
ae:
	if n == 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.Env.Free(m, br)
	a = m.M
	goto a
ac:
	as = n ^ -2147483648
	goto ad
h:
	aH = 72
	base.MemoryCopy(m, G+g*aH, b+424, aH)
	aI = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aI
	w = G
	g = aI
	goto g
i:
	aB = aA
	aC = b + 500
	goto K
H:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bI == 2 {
		goto ah
	}
	Fn2371(m, b+256)
	a = m.M
ah:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if bJ == 0 {
		goto ai
	}
	Fn1887(m, ae)
	a = m.M
ai:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if bK == 0 {
		goto aj
	}
	Fn1887(m, ad)
	a = m.M
aj:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+172))
	H = bL
	I = w
	J = g
	goto c
ak:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+176))
	G = bS
	goto h
L:
	D = 4
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	bN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aG = aF << 1
	if uint32(C) < uint32(aG) {
		goto al
	}
	E = C
am:
	if uint32(E) < uint32(D) {
		goto an
	}
	F = E
ao:
	Fn259(m, d+D, aF, bN, F, 8, 72)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bO != 1 {
		goto ap
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, bP, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	E = aG
	goto am
an:
	F = D
	goto ao
ap:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bR
	m.G0 = d + 16
	goto ak
O:
	Fn1887(m, Q)
	a = m.M
	H = aK
	I = aL
	J = 0
	goto c
}
func Fn2208(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var al, b, D, x, am, an, ao, ap, aq, E, ar, as, F, u, at, au int32
	var av, aw, ax, v, G, ay, H, f, az, y, aA, aB, aC, aD, aE, I int32
	var aF, aG, aH, h, i, j, aI, l, z, J, aJ, aK, aL, K, L, aM int32
	var aN, N, aO, n, O, aP, P, Q, aQ, o, R, aR, aS, A, S, T int32
	var r, aT, aU, U, aV, p, V, aW, W, X, Y, Z, aX, aY, B, aa int32
	var ab, s, g, k, w, aZ, q, C, ac, a0, t, a1, a2, ad, ae, c int32
	var d, e, a3, af, ag int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, ah int64
	var ai, aj, ak, bz, bA, bB, bC int64
	al = m.G0
	b = al - 160
	m.G0 = b
	D = 7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x + 203044
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 203051
	am = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 159
	if am != 2 {
		goto i
	}
	an = m.G1
	E = an + 604412
j:
	ar = *(*int32)(unsafe.Add(a, uint32(E)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = m.Env.PyObject_CallOneArg(m, ar, as)
	a = m.M
	if F != 0 {
		goto k
	}
	u = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if u == 0 {
		goto l
	}
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(u)+4))
	av = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[15])))
	if av == 2 {
		goto m
	}
	Fn187(m, b+159)
	a = m.M
m:
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[16])))
	if au == ax {
		goto n
	}
	v = b + 88
	G = 0
	ay = m.G0
	H = 48
	f = ay - H
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(G)
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(az)
	Fn3039(m, f+36, f+47)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = a7
	m.G0 = f + H
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
o:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 16
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y + 54672
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y + 203044
	aA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 159
	if aA != 2 {
		goto p
	}
	aB = m.G1
	I = aB + 604420
q:
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if aG == 3 {
		goto r
	}
	aH = Fn615(m, b)
	a = m.M
	N = aH
s:
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	n = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
t:
	aP = m.Env.PyErr_GivenExceptionMatches(m, n, aF)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
b:
	if aP != 0 {
		goto u
	}
	aQ = m.G7
	o = *(*int32)(unsafe.Add(a, uint32(aQ)))
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= R {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = R + 1
v:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if aR == 3 {
		goto w
	}
	aS = Fn615(m, b)
	a = m.M
	U = aS
x:
	aV = *(*int32)(unsafe.Add(a, uint32(U)))
	p = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = V + 1
y:
	aW = m.Env.PyErr_GivenExceptionMatches(m, p, o)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	if aW != 0 {
		goto z
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bq
	aX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	c = aY
	d = aX
	e = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	bw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = by
e:
	m.G0 = b + 160
	return
A:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = m.G1
	Fn217(m, ag+211340, 81, ag+525932)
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
g:
	af = m.G1
	Fn217(m, af+211340, 81, af+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn193(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ak
	bz = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aj
	bA = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ai
	bB = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = ah
	bC = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bC
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a3
	goto e
i:
	ao = m.G1
	Fn449(m, b+80, ao+604408, b+32)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ap != 0 {
		goto C
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	E = aq
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	goto e
l:
	Fn189(m, b+32)
	a = m.M
	goto o
r:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aM != 1 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aN != 0 {
		goto g
	}
	N = b + 24
	goto s
D:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = 1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aI == 0 {
		c = i
		d = h
		e = j
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto E
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if J == 0 {
		goto F
	}
	m.T0[J].(func(*base.Module, int32))(m, z)
	a = m.M
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aJ == 0 {
		c = i
		d = h
		e = j
		goto a
	}
	m.Env.Free(m, z)
	a = m.M
	c = i
	d = h
	e = j
	goto a
p:
	aC = m.G1
	Fn449(m, b+80, aC+604416, b+32)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aD != 0 {
		goto D
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	I = aE
	goto q
E:
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[0])))
	if !(0 < aL) {
		Fn224(m, l)
		a = m.M
		c = i
		d = h
		e = j
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		c = i
		d = h
		e = j
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L != 0 {
		c = i
		d = h
		e = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = i
	d = h
	e = j
	goto a
h:
	k = 1
	w = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aZ == w {
		c = g
		d = k
		e = w
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if C == 0 {
		goto G
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if ac == 0 {
		goto H
	}
	m.T0[ac].(func(*base.Module, int32))(m, C)
	a = m.M
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a0 == 0 {
		c = g
		d = k
		e = w
		goto a
	}
	m.Env.Free(m, C)
	a = m.M
	c = g
	d = k
	e = w
	goto a
w:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aT != 1 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aU != 0 {
		goto f
	}
	U = b + 24
	goto x
u:
	A = m.Env.Malloc(m, int32(72))
	a = m.M
	if A == 0 {
		goto B
	}
	S = b + 32
	Fn2183(m, S, l2)
	a = m.M
	T = b + 80
	Fn2184(m, T, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	r = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bn
	base.MemoryCopy(m, A, T, int32(72))
	g = A
	goto h
z:
	B = m.Env.Malloc(m, int32(72))
	a = m.M
	if B == 0 {
		goto A
	}
	aa = b + 32
	Fn2183(m, aa, l2)
	a = m.M
	ab = b + 80
	Fn2184(m, ab, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	s = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bv
	base.MemoryCopy(m, B, ab, int32(72))
	g = B
	goto h
G:
	t = 0
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[0])))
	if !(t < a2) {
		Fn224(m, q)
		a = m.M
		c = g
		d = k
		e = t
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		c = g
		d = k
		e = t
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		c = g
		d = k
		e = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = g
	d = k
	e = t
	goto a
}
func Fn2220(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var at, b, j, H, k, I, J, K, A, L, N, g, w, au, av, aw int32
	var ax, ay, h, d, l, n, o, O, P, x, Q, az, R, c, aA, i int32
	var B, aB, e, S, T, p, U, aC, aD, aE, V, W, X, Y, aF, C int32
	var Z, aa, q, aG, aH, r, f, s, t, u, ab int32
	var ac, y, ad, ae, D, aI, E, af, aJ, F, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, ag int64
	var ah, ai, aj, ak, al, am, G, a5, an, z, ao, v, a6, a7, a8, a9 int64
	var ba, ap, aq, ar, as, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, bq, br, bs, bt, bu int64
	at = m.G0
	b = at - 144
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j < 0 {
		goto j
	}
	H = 2
k:
	switch H {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
a:
	m.G0 = b + 144
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	q = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	Fn459(m, b+88, b+72)
	a = m.M
	if j == 0 {
		goto o
	}
	m.Env.Free(m, k)
	a = m.M
o:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aG == 0 {
		goto p
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = as
	bb = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ar
	bc = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aq
	bd = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = ap
	be = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = be
	aH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aH
	Fn981(m, b)
	a = m.M
	goto a
c:
	if j == 0 {
		goto q
	}
	m.Env.Free(m, k)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	goto a
g:
	ao = int64(-9223372036854775807 - 1)
	switch (base.B2i32(uint64(ao) < uint64(z)) - base.B2i32(-1 < z)) & 255 {
	case 0:
		v = ao
		goto c
	case 1:
		goto d
	default:
	}
	v = 0 - z
	goto c
r:
	al = 0
	C = k
	am = al
	Z = (int32(uint32(P+-4)>>2) + 1) & 3
	G = al
s:
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	an = a5<<(uint(G)%64) + am
	aa = Z + -1
	if aa != 0 {
		C = C + 4
		am = an
		Z = aa
		G = G + 32
		goto s
	}
	z = an
	goto g
t:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aF = m.G1
	Fn167(m, aF+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	goto h
w:
	x = b + 96
	Q = 0
	az = m.G0
	R = 48
	c = az - R
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(Q)
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aA)
	Fn3039(m, c+36, c+47)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = a3
	m.G0 = c + R
	i = *(*int32)(unsafe.Add(a, uint32(b)+120))
	B = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
x:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	T = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a4
	p = m.G1
	ag = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = T
	if aB == 0 {
		goto b
	}
	if B == 0 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U == 0 {
		goto z
	}
	m.T0[U].(func(*base.Module, int32))(m, B)
	a = m.M
z:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aC == 0 {
		goto b
	}
	m.Env.Free(m, B)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto h
A:
	P = I << 2
	if 4294967291 <= uint32(P+-9) {
		goto r
	}
	goto d
l:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if F < 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	goto a
n:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = m.Env.PyLong_AsLongLong(m, g)
	a = m.M
	if af != -1 {
		goto i
	}
	w = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if w == 0 {
		goto i
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[15])))
	if aw == 2 {
		goto C
	}
	Fn187(m, b+143)
	a = m.M
C:
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[16])))
	if av != ay {
		goto w
	}
	Fn193(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = 0
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	switch base.I32_wrap_i64(int64(uint64(y)>>32)) & 255 {
	default:
	case 1:
		v = ac
		goto c
	case 2:
		goto D
	}
	I = base.I32_wrap_i64(y)
	if I != 0 {
		goto A
	}
	z = 0
	goto g
j:
	H = j ^ -2147483648
	goto k
D:
	J = base.I32_wrap_i64(y)
	if J == 0 {
		v = ac
		goto c
	}
	K = J << 2
	if uint32(K+-9) < 4294967291 {
		goto d
	}
	ad = 0
	A = k
	ae = ad
	L = (int32(uint32(K+-4)>>2) + 1) & 3
	D = ad
E:
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	E = aI<<(uint(D)%64) + ae
	N = L + -1
	if N != 0 {
		A = A + 4
		ae = E
		L = N
		D = D + 32
		goto E
	}
	if 0 <= E {
		v = E
		goto c
	}
	goto d
B:
	h = m.Env.PyLong_FromUnsignedLongLong(m, F)
	a = m.M
	if h == 0 {
		goto v
	}
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto u
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l < 1073741824 {
		goto F
	}
	n = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	O = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	aU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(h))) = l + 1
	o = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
	if l == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	if l != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto e
y:
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[0])))
	if !(0 < aE) {
		Fn224(m, i)
		a = m.M
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto G
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s < 1073741824 {
		goto H
	}
	t = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	ab = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	bp = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bu
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
G:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(r))) = s + 1
	u = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bo
	if s == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto f
}
func Fn2252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var W, b, X, Y, Z, aa, q, ab, ac, ad, ae, af, o, r, ag, ah int32
	var g, d, h, i, j, s, t, u, e, v, p, ai, aj, ak, al, am int32
	var w, an, x, k, ao, ap, aq, ar, as, l, y, at, z, c, au, n int32
	var av, f, aw, ax, ay, az, A, B, aA, C, aB, D, aC, aD, aE, E int32
	var F, aF, aG, G, H int32
	var I, J, K, L, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, N, O, P, Q, R, a1, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, S, T int64
	var U, V, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	W = m.G0
	b = W - 240
	m.G0 = b
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if X != 2 {
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if Y != 1 {
		goto e
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+36)))
	if Z&1 != 0 {
		goto h
	}
e:
	aa = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if aa != 0 {
		goto i
	}
	q = 0
j:
	Fn777(m, b+128, l1+12, q)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ab == 0 {
		goto k
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = L
	aH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = K
	aI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = J
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = I
	aK = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aK
	ac = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ac
a:
	m.G0 = b + 240
	return
b:
	if v == 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[0])))
	if 0 < aG {
		goto l
	}
	Fn224(m, e)
	a = m.M
	goto a
m:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1891(m, b+56, aA+8, b+52, l4)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch C + 1 {
	case 0:
		goto n
	default:
	case 4:
		D = C
		goto f
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if aB == 1 {
		D = 2
		goto f
	}
	if l2 == 0 {
		goto o
	}
	Fn2048(m, l0, b+56, l2, l3)
	a = m.M
c:
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[0])))
	if 0 < aE {
		goto p
	}
	Fn224(m, f)
	a = m.M
	goto b
q:
	Fn193(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
s:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if e == 0 {
		goto r
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if v == 0 {
		f = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 4
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = p + 42288
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p + 42292
	ai = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 239
	if ai != 2 {
		goto t
	}
	aj = m.G1
	w = aj + 604388
u:
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	x = m.Env.PyObject_CallOneArg(m, an, e)
	a = m.M
	if x != 0 {
		f = x
		goto g
	}
	k = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if k == 0 {
		goto v
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[15])))
	if aq == 2 {
		goto w
	}
	Fn187(m, b+239)
	a = m.M
w:
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[16])))
	if ap == as {
		goto q
	}
	l = b + 200
	y = 0
	at = m.G0
	z = 48
	c = at - z
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(y)
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(au)
	Fn3039(m, c+36, c+47)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = a9
	m.G0 = c + z
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n = b + 200
	ba = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bh
	av = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = av
y:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[0])))
	if 0 < az {
		goto z
	}
	Fn224(m, e)
	a = m.M
	goto a
h:
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[56])))
	if ae == 2 {
		goto A
	}
	Fn215(m, b+239)
	a = m.M
A:
	af = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[57])))
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < r {
		g = o
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = r + 1
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[57])))
	g = ah
B:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h < 1073741824 {
		goto C
	}
	i = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	s = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	aV = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = s
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	if l2 == u {
		goto D
	}
	Fn2048(m, b+128, b+8, l2, l3)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto a
i:
	q = l4 + 28
	goto j
C:
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
	j = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	if h == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
D:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	goto a
E:
	S = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = V
	bi = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = U
	bj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = T
	bk = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = S
	bl = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bl
	ax = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ax
	goto y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if aw != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto b
t:
	ak = m.G1
	Fn453(m, b+128, ak+604384, b+96)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if al != 0 {
		goto E
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+132))
	w = am
	goto u
v:
	Fn189(m, b+200)
	a = m.M
	goto x
z:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
n:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	Fn1261(m, b+56)
	a = m.M
	goto c
o:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	goto c
p:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
l:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aq, b, ar, R, S, as, at, au, s, H, av, T, aw, I, z, U int32
	var V, J, W, ax, ay, X, p, az, aA, Y, aB, Z, K, aa, ab, ac int32
	var w, aC, A, B, aD, aE, aF, aG, aH, C, ad, aI, ae, c, aJ, D int32
	var aK, aL, af, ag, ah, x, aM, aN, v, L, aO, t, aP, E, N, ai int32
	var aj, aQ, aR, aS, ak, al, u, aT, F, O, d, G, P int32
	var aU, am, n, e, f, g, h, i, j, k, q, l, o, r, an, Q int64
	var ao, y, aV, ap, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf int64
	aq = m.G0
	b = aq - 128
	m.G0 = b
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if R == 2 {
		goto h
	}
	S = R
i:
	if S&1 == 0 {
		goto j
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	if as&255 == 0 {
		goto k
	}
j:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 254 <= uint32((at+-1)&255) {
		goto l
	}
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(au)
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	H = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if H == 0 {
		goto b
	}
	Fn2348(m, b+40, l2, l3)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if av != -1 {
		goto m
	}
	Fn2220(m, b, b+48)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T != -1 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if aw == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aU = *(*int64)(unsafe.Add(a, uint32(s)+40))
	am = *(*int64)(unsafe.Add(a, uint32(b)+8))
	n = aU ^ am
	e = 56
	f = 65280
	g = 40
	h = 16711680
	i = 24
	j = 4278190080
	k = 8
	q = (n<<(uint(e)%64) | n&f<<(uint(g)%64) | (n&h<<(uint(i)%64) | n&j<<(uint(k)%64)) | (int64(uint64(n)>>(uint(k)%64))&j | int64(uint64(n)>>(uint(i)%64))&h | (int64(uint64(n)>>(uint(g)%64))&f | int64(uint64(n)>>(uint(e)%64))))) * -6364136223846793006
	l = q<<(uint(e)%64) | q&f<<(uint(g)%64) | (q&h<<(uint(i)%64) | q&j<<(uint(k)%64)) | (int64(uint64(q)>>(uint(k)%64))&j | int64(uint64(q)>>(uint(i)%64))&h | (int64(uint64(q)>>(uint(g)%64))&f | int64(uint64(q)>>(uint(e)%64)))) ^ n*3278503208170049880
	o = *(*int64)(unsafe.Add(a, uint32(s)+32))
	r = (l<<(uint(e)%64) | l&f<<(uint(g)%64) | (l&h<<(uint(i)%64) | l&j<<(uint(k)%64)) | (int64(uint64(l)>>(uint(k)%64))&j | int64(uint64(l)>>(uint(i)%64))&h | (int64(uint64(l)>>(uint(g)%64))&f | int64(uint64(l)>>(uint(e)%64))))) * (o ^ -1)
	an = base.I64_rotl(r<<(uint(e)%64)|r&f<<(uint(g)%64)|(r&h<<(uint(i)%64)|r&j<<(uint(k)%64))|(int64(uint64(r)>>(uint(k)%64))&j|int64(uint64(r)>>(uint(i)%64))&h|(int64(uint64(r)>>(uint(g)%64))&f|int64(uint64(r)>>(uint(e)%64))))^l*(o<<(uint(e)%64)|o&f<<(uint(g)%64)|(o&h<<(uint(i)%64)|o&j<<(uint(k)%64))|(int64(uint64(o)>>(uint(k)%64))&j|int64(uint64(o)>>(uint(i)%64))&h|(int64(uint64(o)>>(uint(g)%64))&f|int64(uint64(o)>>(uint(e)%64))))), l)
	z = I & base.I32_wrap_i64(an)
	U = 0
o:
	Q = *(*int64)(unsafe.Add(a, uint32(H+z)))
	ao = Q ^ int64(uint64(an)>>25)&127*72340172838076673
	y = (ao ^ -1) & (ao + -72340172838076673) & -9187201950435737472
p:
	if y == 0 {
		goto q
	}
	V = H - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(y)))>>3)+z)&I<<4
	aV = *(*int64)(unsafe.Add(a, uint32(V+-16)))
	if am != aV {
		y = (y + -1) & y
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(V+-8)))
	W = *(*int32)(unsafe.Add(a, uint32(s)+120))
	if uint32(J) < uint32(W) {
		goto r
	}
	ax = m.G1
	ay = m.G0
	X = 32
	p = ay - X
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = J
	az = m.G2
	ap = base.I64_extend_i32_u(az+X) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ap | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = ap | base.I64_extend_i32_u(p+12)
	aA = m.G1
	Fn217(m, aA+1375, p+16, ax+492880)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn194(m, 1, l3)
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
u:
	Fn194(m, 1, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 128
	return
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if u != 0 {
		goto v
	}
	O = 1
c:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto t
	}
	if l3 == 0 {
		P = 1
		goto d
	}
	G = m.Env.Malloc(m, l3)
	a = m.M
	if G == 0 {
		goto s
	}
	if l3 == 0 {
		P = G
		goto d
	}
	base.MemoryCopy(m, G, l2, l3)
	P = G
d:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
h:
	S = ar
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	if A != 0 {
		goto w
	}
	x = b + 8
	aM = Fn2051(m, x)
	a = m.M
	if aM != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	a8 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bf
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aN
	goto a
y:
	Fn193(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aL = m.G1
	Fn167(m, aL+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a6
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	goto a
b:
	w = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if w == 0 {
		goto z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	A = m.Env.PyObject_CallOneArg(m, aC, w)
	a = m.M
	if A == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	af = 0
	goto e
m:
	Fn1261(m, b+40)
	a = m.M
	goto b
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)+116))
	Z = aB + J<<2
	K = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741824 <= aa {
		ac = K
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
	ab = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ab == 0 {
		goto b
	}
	ac = ab
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	goto a
q:
	if Q&(Q<<1)&-9187201950435737472 != 0 {
		goto b
	}
	Y = U + 8
	z = (z + Y) & I
	U = Y
	goto o
A:
	B = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if B == 0 {
		goto C
	}
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[15])))
	if aF == 2 {
		goto D
	}
	Fn187(m, b+127)
	a = m.M
D:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[16])))
	if aE == aH {
		goto y
	}
	C = b + 88
	ad = 0
	aI = m.G0
	ae = 48
	c = aI - ae
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ad)
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aJ)
	Fn3039(m, c+36, c+47)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(C))) = aZ
	m.G0 = c + ae
E:
	D = b + 88
	a0 = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	af = 1
	goto e
C:
	Fn189(m, b+88)
	a = m.M
	goto E
x:
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 0 {
		goto F
	}
	N = 1
g:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2147483613
	Fn2347(m, l0, b+40, l2, l3)
	a = m.M
	if aO == ai {
		goto a
	}
	if L == 0 {
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if aj == 0 {
		goto H
	}
	m.T0[aj].(func(*base.Module, int32))(m, L)
	a = m.M
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aQ == 0 {
		goto a
	}
	m.Env.Free(m, L)
	a = m.M
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	goto a
I:
	Fn194(m, 1, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = m.Env.Malloc(m, t)
	a = m.M
	if E == 0 {
		goto I
	}
	if t == 0 {
		N = E
		goto g
	}
	base.MemoryCopy(m, E, aP, t)
	N = E
	goto g
G:
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[0])))
	if !(0 < aS) {
		Fn224(m, v)
		a = m.M
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
v:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = m.Env.Malloc(m, u)
	a = m.M
	if F == 0 {
		goto u
	}
	if u == 0 {
		O = F
		goto c
	}
	base.MemoryCopy(m, F, aT, u)
	O = F
	goto c
}
func Fn2315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var at, b, au, J, K, av, aw, ax, z, L, ay, h, A, i, az, r int32
	var B, e, s, C, n, N, D, o, aA, aB, aC, aD, aE, O, t, P int32
	var aF, Q, c, aG, aH, j, R, S, aI, E, T, aJ, U, V, W, X int32
	var Y, F, Z, aa, ab, ac, ad, p, aK, u, v, aL, aM, aN, aO, aP int32
	var w, ae, aQ, af, d, aR, x, G, aS, f, ag, ah, aT, aU, aV, ai int32
	var g, aW, aX, aY, aj, ak, al, q, aZ, a0, l, H, a1, k, a2, y int32
	var I, am, an, a3, a4, a5, ao, ap int32
	var a6, a7, aq float64
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, bu, bv, ar, as, bw, bx, by, bz, bA, bB int64
	var bC, bD int64
	at = m.G0
	b = at - 208
	m.G0 = b
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if J == 2 {
		goto n
	}
	K = J
o:
	if K&1 == 0 {
		goto p
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	if av&255 == 0 {
		goto q
	}
p:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 254 <= uint32((aw+-1)&255) {
		goto r
	}
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(ax)
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	L = *(*int32)(unsafe.Add(a, uint32(z)+136))
	if L == 0 {
		goto b
	}
	Fn2350(m, b, l2, l3)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if ay != -1 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A == 1 {
		goto t
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+16))
	aq = a6
u:
	n = m.Env.PyFloat_FromDouble(m, aq)
	a = m.M
	if n == 0 {
		goto v
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	D = m.Env.PyDict_GetItemRef(m, L, n, b+84)
	a = m.M
	if D < N {
		goto w
	}
	if D != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	j = 0
d:
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	if D < 0 {
		goto y
	}
	if j == 0 {
		goto f
	}
	Fn484(m, b+120, j)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aI == 1 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+124))
	T = *(*int32)(unsafe.Add(a, uint32(z)+120))
	if uint32(T) <= uint32(E) {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+116))
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	W = aJ + E<<2
	if A == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(W)))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		ab = F
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(W)))
	if aa == 0 {
		goto b
	}
	ab = aa
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
a:
	m.G0 = b + 208
	return
C:
	Fn194(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if u != 0 {
		goto D
	}
	q = b + 48
	aZ = Fn2051(m, q)
	a = m.M
	if aZ != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bw = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bD
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a0
	goto a
F:
	Fn193(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aY = m.G1
	Fn167(m, aY+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aU = m.G1
	aV = m.G0
	ai = 32
	g = aV - ai
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	aW = m.G2
	as = base.I64_extend_i32_u(aW+ai) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = as | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = as | base.I64_extend_i32_u(g+12)
	aX = m.G1
	Fn217(m, aX+1375, g+16, aU+492912)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	G = m.G1
	aS = m.G0
	f = aS - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 475994
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G + 492800
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 88
	ag = m.G2
	ar = 32
	ah = 8
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(ag+28)<<(uint(ar)%64) | base.I64_extend_i32_u(f+ah)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(ag+ah)<<(uint(ar)%64) | base.I64_extend_i32_u(f)
	aT = m.G1
	Fn217(m, aT+3518, f+16, G+492928)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if p == 0 {
		goto G
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = m.Env.PyObject_CallOneArg(m, aK, p)
	a = m.M
	if u == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	aj = 0
	goto h
v:
	aH = m.G1
	Fn167(m, aH+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn194(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn1261(m, b)
	a = m.M
	goto b
t:
	a7 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	aq = a7
	goto u
q:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if i != 0 {
		goto L
	}
	B = 1
j:
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto J
	}
	if l3 == 0 {
		C = 1
		goto k
	}
	s = m.Env.Malloc(m, l3)
	a = m.M
	if s == 0 {
		goto I
	}
	if l3 == 0 {
		C = s
		goto k
	}
	base.MemoryCopy(m, s, l2, l3)
	C = s
k:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
n:
	K = au
	goto o
L:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = m.Env.Malloc(m, i)
	a = m.M
	if r == 0 {
		goto K
	}
	if i == 0 {
		B = r
		goto j
	}
	base.MemoryCopy(m, r, az, i)
	B = r
	goto j
l:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = o
	goto d
M:
	Fn189(m, b+88)
	a = m.M
	goto l
N:
	t = b + 128
	P = 0
	aF = m.G0
	Q = 48
	c = aF - Q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(P)
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aG)
	Fn3039(m, c+36, c+47)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = bb
	m.G0 = c + Q
	bc = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	goto l
x:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	j = O
	goto d
w:
	o = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if o == 0 {
		goto M
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[15])))
	if aC == 2 {
		goto O
	}
	Fn187(m, b+207)
	a = m.M
O:
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[16])))
	if aB != aE {
		goto N
	}
	Fn193(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if A == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
y:
	Fn612(m, b+40)
	a = m.M
	goto f
H:
	v = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if v == 0 {
		goto P
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[15])))
	if aN == 2 {
		goto Q
	}
	Fn187(m, b+207)
	a = m.M
Q:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[16])))
	if aM == aP {
		goto F
	}
	w = b + 168
	ae = 0
	aQ = m.G0
	af = 48
	d = aQ - af
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ae)
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aR)
	Fn3039(m, d+36, d+47)
	a = m.M
	bk = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = bn
	m.G0 = d + af
R:
	x = b + 168
	bo = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	aj = 1
	goto h
P:
	Fn189(m, b+168)
	a = m.M
	goto R
E:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 0 {
		goto S
	}
	I = 1
m:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = -2147483613
	Fn2347(m, l0, b+120, l2, l3)
	a = m.M
	if a1 == am {
		goto a
	}
	if H == 0 {
		goto T
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if an == 0 {
		goto U
	}
	m.T0[an].(func(*base.Module, int32))(m, H)
	a = m.M
U:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if a3 == 0 {
		goto a
	}
	m.Env.Free(m, H)
	a = m.M
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	goto a
S:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = m.Env.Malloc(m, k)
	a = m.M
	if y == 0 {
		goto C
	}
	if k == 0 {
		I = y
		goto m
	}
	base.MemoryCopy(m, y, a2, k)
	I = y
	goto m
T:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[0])))
	if !(0 < a5) {
		Fn224(m, l)
		a = m.M
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
}
func Fn2334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var af, b, u, ag, ah, v, w, n, ai, aj, ak, al, e, o, x, y int32
	var z, A, B, C, am, D, an, ao, E, ap, aq, i, h, p, ar, as int32
	var at, au, av, F, aw, ax, ay, G, az, aA, aB, aC, g, aD, j, q int32
	var c, k, r, H, d, l, s, aE, t, I, J, aF, aG, K, L, aH int32
	var f, aI, aJ, aK, aL, N, aM, aN int32
	var aO, aP, aQ, O, P, Q, R, S, T, U, aR, aS, aT, aU, aV, aW int64
	var aX, V, W, X, Y, Z, aa, aY, aZ, a0, a1, a2, ab, ac, ad, ae int64
	var a3, a4, a5, a6 int64
	af = m.G0
	b = af - 336
	m.G0 = b
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ah != 1 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(v) < uint32(l3) {
		goto j
	}
i:
	if u == 2 {
		goto k
	}
	w = u
l:
	Fn2359(m, b+208, l2, l3, l2, l3, w&1)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if n != 2 {
		goto m
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	ai = *(*int32)(unsafe.Add(a, uint32(b)+228))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+220))
	al = *(*int32)(unsafe.Add(a, uint32(b)+216))
	y = aj
	z = ak
	A = ai
	B = al
n:
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
a:
	m.G0 = b + 336
	return
o:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = ae
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = ad
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = ac
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = ab
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a6
	aN = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aN
	goto a
p:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn194(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aM = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aM
	goto a
u:
	Fn2090(m, b+152, b+208)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aL == 1 {
		goto o
	}
	N = b + 152 | 4
	goto c
v:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto q
	}
	if l3 == 0 {
		s = 1
		goto d
	}
	l = m.Env.Malloc(m, l3)
	a = m.M
	if l == 0 {
		goto p
	}
	if l3 == 0 {
		s = l
		goto d
	}
	base.MemoryCopy(m, l, l2, l3)
	s = l
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	aY = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aE != 2 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
x:
	g = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if g != 0 {
		goto y
	}
	q = 1
e:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto s
	}
	if l3 == 0 {
		r = 1
		goto f
	}
	k = m.Env.Malloc(m, l3)
	a = m.M
	if k == 0 {
		goto r
	}
	if l3 == 0 {
		r = k
		goto f
	}
	base.MemoryCopy(m, k, l2, l3)
	r = k
f:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483548
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if D == H {
		goto a
	}
	m.Env.Free(m, i)
	a = m.M
	goto a
g:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+113)))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if av == -1 {
		goto z
	}
	F = l1 + 84
A:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+108)))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+110)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if ay == -1 {
		goto B
	}
	G = l1 + 96
C:
	Fn2089(m, b+96, b+4, au, F, aw, ax, G)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if az != -1 {
		goto v
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 253 < uint32((aA+-1)&255) {
		goto D
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(aB)
D:
	base.MemoryCopy(m, b+208, b+4, int32(92))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aC != 2 {
		goto u
	}
	N = b + 212
	goto c
b:
	at = Fn609(m, l1+8, i, h)
	a = m.M
	if at == 0 {
		goto x
	}
	goto g
E:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	R = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	C = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	U = *(*int64)(unsafe.Add(a, uint32(b)+212))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	aR = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	am = *(*int32)(unsafe.Add(a, uint32(b)+220))
	D = *(*int32)(unsafe.Add(a, uint32(b)+224))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aU
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+114)))
	ao = Fn2088(m, b+4, l2, l3, an)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = aX
	V = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	E = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(ao)
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if aq == -1 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if h == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(h) < uint32(p) {
		goto G
	}
	if h != p {
		goto h
	}
	goto b
j:
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto F
	}
	o = m.Env.Malloc(m, l3)
	a = m.M
	if o == 0 {
		goto E
	}
	if l3 == 0 {
		goto H
	}
	base.MemoryCopy(m, o, l2, l3)
H:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 2147483747
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	x = 1
	y = e
	z = x
	A = x
	B = 0
	goto n
k:
	w = ag
	goto l
h:
	as = m.G1
	Fn2785(m, i, p, 0, h, as+596024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(i+h))))
	if -65 < ar {
		goto b
	}
	goto h
z:
	F = 0
	goto A
B:
	G = 0
	goto C
y:
	aD = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	j = m.Env.Malloc(m, g)
	a = m.M
	if j == 0 {
		goto t
	}
	if g == 0 {
		q = j
		goto e
	}
	base.MemoryCopy(m, j, aD, g)
	q = j
	goto e
w:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aF == 0 {
		goto I
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.Env.Free(m, aG)
	a = m.M
I:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if uint32(K) < 2 {
		goto a
	}
	switch K + -2 {
	default:
	case 1:
		goto J
	}
	L = m.G1
	aH = m.G0
	f = aH - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = L + 474617
	aI = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = L + 595524
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2772(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aJ == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	m.Env.Free(m, aK)
	a = m.M
	goto a
}
func Fn2336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ah, b, I, y, ai, aj, ak, al, am, q, J, an, K, L, ao, ap int32
	var z, aq, ar, as, at, e, au, av, p, r, aw, ax, ay, az, aA, s int32
	var N, aB, O, c, aC, t, A, aD, P, B, Q, C, R, S, u, T int32
	var U, aE, o, D, aF, j, g, V, aG, aH, aI, W, X, aJ, aK, aL int32
	var k, l, n, d, v, E, F, aM, f, Y, Z, aN, h, w, G, aa int32
	var ab, aO, i, x, H int32
	var aP, aQ, aR, ac, ad, ae, af, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, ag int64
	ah = m.G0
	b = ah - 160
	m.G0 = b
	I = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y + 43161
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 42300
	ai = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 159
	if ai != 2 {
		goto k
	}
	aj = m.G1
	q = aj + 604396
l:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if K == 2 {
		goto m
	}
	L = K
n:
	if L&1 == 0 {
		goto o
	}
	if J&255 == 0 {
		goto p
	}
o:
	if J&255 != 0 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 254 <= uint32((ao+-1)&255) {
		goto c
	}
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(ap)
c:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn2098(m, b+48, l2, l3)
	a = m.M
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if ar != 1 {
		goto q
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 4294967296
	as = Fn2099(m, b+16, b+100)
	a = m.M
	if as != 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	aR = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto s
	}
	if l3 != 0 {
		goto t
	}
	A = 1
d:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483546
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = a0
	aD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	aa = e
u:
	ab = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(ab)
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(l0+15))) = uint8(ab)
b:
	m.G0 = b + 160
	return
v:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(C)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	if B&192 != 128 {
		goto A
	}
	Fn2100(m, l0, q, b)
	a = m.M
	goto b
B:
	if z == int32(uint32(C&240)>>4) {
		goto z
	}
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto y
	}
	if l3 != 0 {
		goto C
	}
	G = 1
e:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 2147483751
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = -2147483643
	aa = h
	goto u
D:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn194(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	F = m.G1
	aM = m.G0
	f = aM - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 461977
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F + 495508
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 159
	Y = m.G2
	ag = 32
	Z = 8
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(Y+28)<<(uint(ag)%64) | base.I64_extend_i32_u(f+Z)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(Y+Z)<<(uint(ag)%64) | base.I64_extend_i32_u(f)
	aN = m.G1
	Fn217(m, aN+3518, f+16, F+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn193(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto E
	}
	if l3 == 0 {
		E = 1
		goto f
	}
	v = m.Env.Malloc(m, l3)
	a = m.M
	if v == 0 {
		goto D
	}
	if l3 == 0 {
		E = v
		goto f
	}
	base.MemoryCopy(m, v, l2, l3)
	E = v
f:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k = aK
	l = aJ
	n = aL
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j = 4
	g = m.Env.Malloc(m, j)
	a = m.M
	if g == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1145656661
	if aF != 0 {
		goto J
	}
	k = g
	l = 4
	n = j
	goto a
K:
	Fn434(m, b+48, p)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto h
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aE != 1 {
		goto I
	}
	goto g
i:
	u = b + 120
	a1 = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	goto g
L:
	Fn189(m, b+120)
	a = m.M
	goto i
q:
	P = *(*int32)(unsafe.Add(a, uint32(b)+61))
	B = *(*int32)(unsafe.Add(a, uint32(b)+57))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b)+53)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+49))
	if aq&1 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(C)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	Fn2100(m, l0, q, b)
	a = m.M
	goto b
t:
	t = m.Env.Malloc(m, l3)
	a = m.M
	if t == 0 {
		goto G
	}
	if l3 == 0 {
		A = t
		goto d
	}
	base.MemoryCopy(m, t, l2, l3)
	A = t
	goto d
p:
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	p = m.Env.PyType_GetQualName(m, av)
	a = m.M
	if p != 0 {
		goto K
	}
	r = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if r == 0 {
		goto L
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[15])))
	if ay == 2 {
		goto M
	}
	Fn187(m, b+159)
	a = m.M
M:
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[16])))
	if ax == aA {
		goto H
	}
	s = b + 120
	N = 0
	aB = m.G0
	O = 48
	c = aB - O
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(N)
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aC)
	Fn3039(m, c+36, c+47)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = aZ
	m.G0 = c + O
	goto i
N:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = af
	aS = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ae
	aT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ad
	aU = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ac
	aV = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aV
	au = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = au
	goto b
k:
	ak = m.G1
	Fn449(m, b+48, ak+604392, b+16)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if al != 0 {
		goto N
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	q = am
	goto l
m:
	L = an
	goto n
J:
	if D == 0 {
		goto O
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if V == 0 {
		goto P
	}
	m.T0[V].(func(*base.Module, int32))(m, D)
	a = m.M
P:
	aG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aG != 0 {
		goto Q
	}
	k = g
	l = 4
	n = j
	goto a
O:
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[0])))
	if 0 < aI {
		goto R
	}
	Fn224(m, o)
	a = m.M
	k = g
	l = 4
	n = j
	goto a
Q:
	m.Env.Free(m, D)
	a = m.M
	k = g
	l = 4
	n = j
	goto a
R:
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(W <= 1073741823) {
		k = g
		l = 4
		n = j
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		k = g
		l = 4
		n = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	k = g
	l = 4
	n = j
	goto a
C:
	w = m.Env.Malloc(m, l3)
	a = m.M
	if w == 0 {
		goto x
	}
	if l3 == 0 {
		G = w
		goto e
	}
	base.MemoryCopy(m, w, l2, l3)
	G = w
	goto e
A:
	i = m.Env.Malloc(m, int32(72))
	a = m.M
	if i == 0 {
		goto w
	}
	if l3 == 0 {
		H = 1
		goto j
	}
	x = Fn252(m, l3, 1)
	a = m.M
	if x == 0 {
		goto v
	}
	if l3 == 0 {
		H = x
		goto j
	}
	base.MemoryCopy(m, x, l2, l3)
	H = x
j:
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 2147483751
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
}
func Fn2340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aM, b, K, L, q, e, aN, N, O, P, Q, r, aO, aP, s, aQ int32
	var aR, aS, R, f, S, t, aT, aU, aV, aW, aX, aY, u, aZ, a0, a1 int32
	var a2, T, a3, a4, a5, a6, U, j, a7, a8, a9, V, W, X, Y, Z int32
	var v, aa, ab, k, ac, ad, ae, w, g, ba, bb, x, bc, bd, be, af int32
	var h, ag, y, bf, bg, bh, bi, ah, ai, z, bj, A, c, aj, ak, al int32
	var i, am, bk, bl, bm, bn, l, bo, an, ao, ap, n, bp, o, bq, aq int32
	var ar, as, at, au, br, bs, bt, av, aw, ax, bu, bv, bw, B, bx, by int32
	var bz, bA, ay, bB, bC, bD, bE, az, aA, bF, bG, bH, bI, bJ, bK, bL int32
	var aB, aC, p, aD, bM, d, C, aE, D, aF, bN, aG, E, F, bO, bP int32
	var bQ, bR, bS, G, aH, aI, bT, aJ, bU, bV, aK, aL, bW, H, I, J int32
	_ = aN
	aM = m.G0
	b = aM - 576
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K == 2 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, b+12, l1+8, int32(92))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	e = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	aN = base.B2i32(4 < uint32(e))
	if 4 < uint32(e) {
		goto n
	}
	N = e
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	if 4 < uint32(e) {
		goto p
	}
	O = 0
q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	if 4 < uint32(e) {
		goto r
	}
	P = L
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	Q = b + 144
	r = b + 116
t:
	Fn2370(m, b+256, r)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if aO == -2 {
		goto u
	}
	base.MemoryCopy(m, b+184, b+256, int32(72))
v:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if aY == -2 {
		goto w
	}
	u = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aZ == u {
		T = u
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a2 = base.I32_div_u_s(a0-a1, int32(72))
	T = a2
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a3 == 0 {
		U = u
		goto y
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	a6 = base.I32_div_u_s(a4-a5, int32(72))
	U = a6
y:
	j = U + T
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a7 == 2 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a8 == a9 {
		goto f
	}
	V = b + 256
	W = 0
z:
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if 29826161 <= uint32(j) {
		goto A
	}
	X = 3
	if uint32(X) < uint32(j) {
		goto B
	}
	Y = X
C:
	Z = Y + 1
	v = Z * 72
	if v == 0 {
		ab = 0
		k = 8
		goto D
	}
	aa = m.Env.Malloc(m, v)
	a = m.M
	if aa == 0 {
		goto E
	}
	ab = Z
	k = aa
D:
	base.MemoryCopy(m, k, b+184, int32(72))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ab
	base.MemoryCopy(m, b+256, b+4, int32(168))
	ad = b + 396
	ae = b + 368
	w = k
	g = ac
g:
	Fn2370(m, b+504, ae)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if ba == -2 {
		goto F
	}
	base.MemoryCopy(m, b+424, b+504, int32(72))
G:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if bv == -2 {
		goto H
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if g != bw {
		G = w
		goto h
	}
	B = 0
	bx = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if bx == B {
		ay = B
		goto I
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+380))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+372))
	bA = base.I32_div_u_s(by-bz, int32(72))
	ay = bA
I:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if bB == 0 {
		az = B
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+408))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+400))
	bE = base.I32_div_u_s(bC-bD, int32(72))
	az = bE
J:
	aA = az + ay
	bF = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bF == 2 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+364))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if bG == bH {
		goto i
	}
	aB = b + 504
	aC = 0
K:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	p = b + 172
	aD = aA + 1
	bM = m.G0
	d = bM - 16
	m.G0 = d
	C = aD + g
	if uint32(aD) <= uint32(C) {
		goto L
	}
	aE = 0
	Fn257(m, aE, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = b + 576
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto j
w:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bU == 2 {
		goto M
	}
	Fn2371(m, b+4)
	a = m.M
M:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bV == 0 {
		goto N
	}
	Fn1887(m, r)
	a = m.M
N:
	aK = 0
	aL = 8
	bW = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bW != 0 {
		goto O
	}
	H = aK
	I = aL
	J = 0
	goto c
E:
	Fn194(m, 8, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aJ = m.G1
	Fn217(m, aJ+202154, 35, aJ+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn2342(m, l0, bT, l2, l3)
	a = m.M
	goto j
n:
	N = L
	goto o
p:
	O = e
	goto q
r:
	P = 0
	goto s
P:
	Fn2370(m, b+184, Q)
	a = m.M
	goto v
u:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aP == 2 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == aQ {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s + 1
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if uint32(aR) < 5 {
		R = b + 8
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = aS
Q:
	f = R + s*24
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if S == -1 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aX == 0 {
		goto R
	}
	Fn1887(m, r)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t + aT*72
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	goto t
d:
	goto P
f:
	V = b + 504
	W = j
	goto z
B:
	Y = j
	goto C
F:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bb == 2 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+360))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if x == bc {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = x + 1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(bd) < 5 {
		af = b + 260
		goto S
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+264))
	af = be
S:
	h = af + x*24
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if ag == -1 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if ah == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+380))
	z = *(*int32)(unsafe.Add(a, uint32(b)+372))
	bj = base.I32_div_u_s(ai-z, int32(72))
	if ai == z {
		goto T
	}
	A = 0
U:
	c = z + A*72
	Fn981(m, c+16)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aj == -1 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	al = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if al == 0 {
		goto V
	}
	i = ak
	am = al
W:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	switch bk {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
b:
	ap = am + -1
	if ap != 0 {
		i = i + 16
		am = ap
		goto W
	}
V:
	if aj == 0 {
		goto l
	}
	m.Env.Free(m, ak)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n != -1 {
		goto Z
	}
	bp = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[0])))
	if 0 < bq {
		goto aa
	}
	Fn224(m, o)
	a = m.M
a:
	ax = A + 1
	if ax != bj {
		A = ax
		goto U
	}
T:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if bu == 0 {
		goto k
	}
	m.Env.Free(m, ah)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = y + bf*72
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = y
	goto g
e:
	Fn2370(m, b+424, ad)
	a = m.M
	goto G
Y:
	bn = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[0])))
	if 0 < bo {
		goto ab
	}
	Fn224(m, l)
	a = m.M
	goto b
X:
	bl = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bl == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.Env.Free(m, bm)
	a = m.M
	goto b
ab:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
Z:
	if n < 0 {
		goto ac
	}
	as = 3
ad:
	switch as {
	case 0, 1, 2, 4:
		goto a
	case 3:
		goto ae
	case 5:
		goto af
	case 6:
		goto ag
	default:
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = au + -1
	if au != 1 {
		goto a
	}
	Fn1270(m, c+4)
	a = m.M
	goto a
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
ag:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + -1
	if aw != 1 {
		goto a
	}
	Fn1271(m, c+4)
	a = m.M
	goto a
af:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bs < 1 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.Env.Free(m, bt)
	a = m.M
	goto a
ae:
	if n == 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.Env.Free(m, br)
	a = m.M
	goto a
ac:
	as = n ^ -2147483648
	goto ad
h:
	aH = 72
	base.MemoryCopy(m, G+g*aH, b+424, aH)
	aI = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aI
	w = G
	g = aI
	goto g
i:
	aB = b + 500
	aC = aA
	goto K
H:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bI == 2 {
		goto ah
	}
	Fn2371(m, b+256)
	a = m.M
ah:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if bJ == 0 {
		goto ai
	}
	Fn1887(m, ae)
	a = m.M
ai:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if bK == 0 {
		goto aj
	}
	Fn1887(m, ad)
	a = m.M
aj:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+172))
	H = bL
	I = w
	J = g
	goto c
ak:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+176))
	G = bS
	goto h
L:
	D = 4
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	bN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aG = aF << 1
	if uint32(C) < uint32(aG) {
		goto al
	}
	E = C
am:
	if uint32(E) < uint32(D) {
		goto an
	}
	F = E
ao:
	Fn259(m, d+D, aF, bN, F, 8, 72)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bO != 1 {
		goto ap
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, bP, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	E = aG
	goto am
an:
	F = D
	goto ao
ap:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bR
	m.G0 = d + 16
	goto ak
O:
	Fn1887(m, Q)
	a = m.M
	H = aK
	I = aL
	J = 0
	goto c
}
func Fn2492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var at, b, au, P, Q, av, aw, ax, t, G, u, ay, z, H, d, R int32
	var S, az, T, aA, I, A, U, V, J, W, aB, aC, X, q, aD, aE int32
	var Y, aF, Z, K, aa, ab, ac, aG, ad, aH, B, C, aI, aJ, aK, aL int32
	var aM, D, ae, aN, af, c, aO, E, ag, ah, ai, x, aP, aQ, w, L int32
	var aR, v, aS, F, N, e, aj, ak, al, am, aT, aU, aV, an, ao int32
	var aW, ap, o, f, g, h, i, j, k, l, r, n, p, s, aq, O int64
	var ar, y, aX, as, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh int64
	at = m.G0
	b = at - 128
	m.G0 = b
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if P == 2 {
		goto f
	}
	Q = P
g:
	if Q&1 == 0 {
		goto h
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	if av&255 == 0 {
		goto i
	}
h:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 254 <= uint32((aw+-1)&255) {
		goto j
	}
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(ax)
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	G = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if G != 0 {
		goto k
	}
b:
	ad = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ad {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ad + 1
l:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	B = m.Env.PyObject_CallOneArg(m, aH, l3)
	a = m.M
	if B == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	ag = 0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
c:
	if B != 0 {
		goto o
	}
	x = b + 48
	aP = Fn2051(m, x)
	a = m.M
	if aP != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ba = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bh
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aQ
a:
	m.G0 = b + 128
	return
q:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn194(m, 1, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn194(m, 1, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2528(m, b+40, l2, l3)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if az != -1 {
		goto u
	}
	Fn2220(m, b, b+48)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T != -1 {
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if aA == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aW = *(*int64)(unsafe.Add(a, uint32(t)+40))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
	o = aW ^ ap
	f = 56
	g = 65280
	h = 40
	i = 16711680
	j = 24
	k = 4278190080
	l = 8
	r = (o<<(uint(f)%64) | o&g<<(uint(h)%64) | (o&i<<(uint(j)%64) | o&k<<(uint(l)%64)) | (int64(uint64(o)>>(uint(l)%64))&k | int64(uint64(o)>>(uint(j)%64))&i | (int64(uint64(o)>>(uint(h)%64))&g | int64(uint64(o)>>(uint(f)%64))))) * -6364136223846793006
	n = r<<(uint(f)%64) | r&g<<(uint(h)%64) | (r&i<<(uint(j)%64) | r&k<<(uint(l)%64)) | (int64(uint64(r)>>(uint(l)%64))&k | int64(uint64(r)>>(uint(j)%64))&i | (int64(uint64(r)>>(uint(h)%64))&g | int64(uint64(r)>>(uint(f)%64)))) ^ o*3278503208170049880
	p = *(*int64)(unsafe.Add(a, uint32(t)+32))
	s = (n<<(uint(f)%64) | n&g<<(uint(h)%64) | (n&i<<(uint(j)%64) | n&k<<(uint(l)%64)) | (int64(uint64(n)>>(uint(l)%64))&k | int64(uint64(n)>>(uint(j)%64))&i | (int64(uint64(n)>>(uint(h)%64))&g | int64(uint64(n)>>(uint(f)%64))))) * (p ^ -1)
	aq = base.I64_rotl(s<<(uint(f)%64)|s&g<<(uint(h)%64)|(s&i<<(uint(j)%64)|s&k<<(uint(l)%64))|(int64(uint64(s)>>(uint(l)%64))&k|int64(uint64(s)>>(uint(j)%64))&i|(int64(uint64(s)>>(uint(h)%64))&g|int64(uint64(s)>>(uint(f)%64))))^n*(p<<(uint(f)%64)|p&g<<(uint(h)%64)|(p&i<<(uint(j)%64)|p&k<<(uint(l)%64))|(int64(uint64(p)>>(uint(l)%64))&k|int64(uint64(p)>>(uint(j)%64))&i|(int64(uint64(p)>>(uint(h)%64))&g|int64(uint64(p)>>(uint(f)%64))))), n)
	A = I & base.I32_wrap_i64(aq)
	U = 0
w:
	O = *(*int64)(unsafe.Add(a, uint32(G+A)))
	ar = O ^ int64(uint64(aq)>>25)&127*72340172838076673
	y = (ar ^ -1) & (ar + -72340172838076673) & -9187201950435737472
x:
	if y == 0 {
		goto y
	}
	V = G - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(y)))>>3)+A)&I<<4
	aX = *(*int64)(unsafe.Add(a, uint32(V+-16)))
	if ap != aX {
		y = (y + -1) & y
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(V+-8)))
	W = *(*int32)(unsafe.Add(a, uint32(t)+120))
	if uint32(J) < uint32(W) {
		goto z
	}
	aB = m.G1
	aC = m.G0
	X = 32
	q = aC - X
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	aD = m.G2
	as = base.I64_extend_i32_u(aD+X) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = as | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = as | base.I64_extend_i32_u(q+12)
	aE = m.G1
	Fn217(m, aE+1375, q+16, aB+492880)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if u != 0 {
		goto A
	}
	H = 1
d:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = R + 1
B:
	S = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
f:
	Q = au
	goto g
A:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = m.Env.Malloc(m, u)
	a = m.M
	if z == 0 {
		goto t
	}
	if u == 0 {
		H = z
		goto d
	}
	base.MemoryCopy(m, z, ay, u)
	H = z
	goto d
v:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a0
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	goto a
z:
	aF = *(*int32)(unsafe.Add(a, uint32(t)+116))
	Z = aF + J<<2
	K = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741824 <= aa {
		ac = K
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
	ab = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ab == 0 {
		goto b
	}
	ac = ab
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	goto a
u:
	Fn1261(m, b+40)
	a = m.M
	goto b
y:
	if O&(O<<1)&-9187201950435737472 != 0 {
		goto b
	}
	Y = U + 8
	A = (A + Y) & I
	U = Y
	goto w
m:
	C = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if C == 0 {
		goto D
	}
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[15])))
	if aK == 2 {
		goto E
	}
	Fn187(m, b+127)
	a = m.M
E:
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[16])))
	if aJ == aM {
		goto F
	}
	D = b + 88
	ae = 0
	aN = m.G0
	af = 48
	c = aN - af
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ae)
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aO)
	Fn3039(m, c+36, c+47)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(D))) = a5
	m.G0 = c + af
G:
	E = b + 88
	a6 = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ag = 1
	goto n
F:
	Fn193(m, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn189(m, b+88)
	a = m.M
	goto G
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v != 0 {
		goto H
	}
	N = 1
e:
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < aj {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aj + 1
I:
	ak = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ak
	al = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483613
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if aR == al {
		goto a
	}
	if L == 0 {
		goto J
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am == 0 {
		goto K
	}
	m.T0[am].(func(*base.Module, int32))(m, L)
	a = m.M
K:
	aT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aT == 0 {
		goto a
	}
	m.Env.Free(m, L)
	a = m.M
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	goto a
H:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = m.Env.Malloc(m, v)
	a = m.M
	if F == 0 {
		goto r
	}
	if v == 0 {
		N = F
		goto e
	}
	base.MemoryCopy(m, F, aS, v)
	N = F
	goto e
J:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[0])))
	if !(0 < aV) {
		Fn224(m, w)
		a = m.M
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	if ao != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
}
func Fn2494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aw, b, ax, H, I, ay, az, aA, y, J, aB, i, z, j, aC, r int32
	var A, e, K, L, o, N, B, p, aD, aE, aF, aG, aH, O, s, P int32
	var aI, Q, c, aJ, aK, k, R, S, aL, C, T, aM, U, V, W, X int32
	var Y, D, Z, aa, ab, ac, ad, ae, aN, t, u, aO, aP, aQ, aR, aS int32
	var v, af, aT, ag, d, aU, w, E, aV, f, ah, ai, aW, aX, aY, aj int32
	var h, aZ, a0, ak, al, am, q, a1, a2, n, F, a3, l, a4, x, G int32
	var g, an, ao, ap, aq, a5, a6, a7, ar, as int32
	var a8, a9, at float64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, au, av, by, bz, bA, bB, bC, bD int64
	var bE, bF int64
	aw = m.G0
	b = aw - 208
	m.G0 = b
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if H == 2 {
		goto m
	}
	I = H
n:
	if I&1 == 0 {
		goto o
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	if ay&255 == 0 {
		goto p
	}
o:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 254 <= uint32((az+-1)&255) {
		goto q
	}
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(aA)
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	J = *(*int32)(unsafe.Add(a, uint32(y)+136))
	if J == 0 {
		goto b
	}
	Fn2530(m, b, l2, l3)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if aB != -1 {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z == 1 {
		goto s
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+16))
	at = a8
t:
	o = m.Env.PyFloat_FromDouble(m, at)
	a = m.M
	if o == 0 {
		goto u
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	B = m.Env.PyDict_GetItemRef(m, J, o, b+84)
	a = m.M
	if B < N {
		goto v
	}
	if B != 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	k = 0
d:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	if B < 0 {
		goto x
	}
	if k == 0 {
		goto f
	}
	Fn484(m, b+120, k)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 1 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+124))
	T = *(*int32)(unsafe.Add(a, uint32(y)+120))
	if uint32(T) <= uint32(C) {
		goto z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)+116))
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	W = aM + C<<2
	if z == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(W)))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		ab = D
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(W)))
	if aa == 0 {
		goto b
	}
	ab = aa
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
a:
	m.G0 = b + 208
	return
B:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn194(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
i:
	if t != 0 {
		goto D
	}
	q = b + 128
	a1 = Fn2051(m, q)
	a = m.M
	if a1 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	by = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bF
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a2
	goto a
F:
	Fn193(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aX = m.G1
	aY = m.G0
	aj = 32
	h = aY - aj
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	aZ = m.G2
	av = base.I64_extend_i32_u(aZ+aj) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = av | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = av | base.I64_extend_i32_u(h+12)
	a0 = m.G1
	Fn217(m, a0+1375, h+16, aX+492912)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	E = m.G1
	aV = m.G0
	f = aV - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 475994
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E + 492800
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 88
	ah = m.G2
	au = 32
	ai = 8
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(ah+28)<<(uint(au)%64) | base.I64_extend_i32_u(f+ai)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(ah+ai)<<(uint(au)%64) | base.I64_extend_i32_u(f)
	aW = m.G1
	Fn217(m, aW+3518, f+16, E+492928)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ae + 1
G:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = m.Env.PyObject_CallOneArg(m, aN, l3)
	a = m.M
	if t == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	ak = 0
	goto h
u:
	aK = m.G1
	Fn167(m, aK+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn194(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn1261(m, b)
	a = m.M
	goto b
s:
	a9 = *(*float64)(unsafe.Add(a, uint32(i)+8))
	at = a9
	goto t
p:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if j != 0 {
		goto K
	}
	A = 1
j:
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto I
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = K + 1
L:
	L = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
m:
	I = ax
	goto n
K:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = m.Env.Malloc(m, j)
	a = m.M
	if r == 0 {
		goto J
	}
	if j == 0 {
		A = r
		goto j
	}
	base.MemoryCopy(m, r, aC, j)
	A = r
	goto j
k:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = p
	goto d
M:
	Fn189(m, b+88)
	a = m.M
	goto k
N:
	s = b + 128
	P = 0
	aI = m.G0
	Q = 48
	c = aI - Q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(P)
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aJ)
	Fn3039(m, c+36, c+47)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = bd
	m.G0 = c + Q
	be = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bh
	goto k
w:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	k = O
	goto d
v:
	p = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if p == 0 {
		goto M
	}
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[15])))
	if aF == 2 {
		goto O
	}
	Fn187(m, b+207)
	a = m.M
O:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[16])))
	if aE != aH {
		goto N
	}
	Fn193(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if z == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
x:
	Fn612(m, b+40)
	a = m.M
	goto f
H:
	u = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if u == 0 {
		goto P
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[15])))
	if aQ == 2 {
		goto Q
	}
	Fn187(m, b+207)
	a = m.M
Q:
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[16])))
	if aP == aS {
		goto F
	}
	v = b + 168
	af = 0
	aT = m.G0
	ag = 48
	d = aT - ag
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(af)
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aU)
	Fn3039(m, d+36, d+47)
	a = m.M
	bm = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = bp
	m.G0 = d + ag
R:
	w = b + 168
	bq = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	ak = 1
	goto h
P:
	Fn189(m, b+168)
	a = m.M
	goto R
E:
	n = *(*int32)(unsafe.Add(a, uint32(b)+152))
	F = *(*int32)(unsafe.Add(a, uint32(b)+148))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != 0 {
		goto S
	}
	G = 1
l:
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < an {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = an + 1
T:
	ao = -1
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = ao
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -2147483613
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if a3 == ap {
		goto a
	}
	if F == 0 {
		goto U
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if aq == 0 {
		goto V
	}
	m.T0[aq].(func(*base.Module, int32))(m, F)
	a = m.M
V:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if a5 == 0 {
		goto a
	}
	m.Env.Free(m, F)
	a = m.M
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	goto a
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.Env.Malloc(m, l)
	a = m.M
	if x == 0 {
		goto C
	}
	if l == 0 {
		G = x
		goto l
	}
	base.MemoryCopy(m, x, a4, l)
	G = x
	goto l
U:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[0])))
	if !(0 < a7) {
		Fn224(m, n)
		a = m.M
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
}
func Fn2658(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bh, b, bi, bj, D, p, d, O, P, bk, Q, R, bl, bm, bn, bo int32
	var S, bp, T, j, U, bq, V, br, bs, bt, bu, bv, E, bw, q, F int32
	var W, bx, G, X, Y, r, Z, aa, c, ab, ac, s, ad, ae, af, H int32
	var ag, ah, ai, aj, k, h, ak, al, t, am, an, ao, ap, aq, ar, as int32
	var by, u, v, bz, I, at, bA, bB, bC, au, f, bD, bE, bF, bG, av int32
	var g, bH, bI, bJ, aw, ax, i, J, l, ay, az, aA, aB, aC, n, bK int32
	var w, x, bL, K, aD, L, aE, bM, aF, aG, aH, aI, aJ, aK, aL, o int32
	var y, bN, aM, aN, aO, aP, aQ, bO, aR, aS, aT, aU, aV, e, z, aW int32
	var bP, bQ, bR, bS, aX, aY, A, B, bT, bU, bV, bW, aZ, N, bX, bY int32
	var bZ, b0, b1, b2, a0, a1, b3, b4, C, a2, b5, b6, a3, b7, b8, a4 int32
	var b9, ca, cb, a5, a6, cc, cd, ce, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg int64
	_, _ = bz, bL
	bh = m.G0
	b = bh - 64
	m.G0 = b
	if l2 == 0 {
		goto f
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+389)))
	if bi == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = bj + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if 3 < uint32(D) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(p) <= uint32(d) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	P = O + d
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bk != 0 {
		S = D
		goto h
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(Q)
	R = D + Q
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = R
	bl = m.G1
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+384)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bl+211520+d))))
	bo = bm + bn
	*(*uint16)(unsafe.Add(a, uint32(l0)+384)) = uint16(bo)
	S = R
h:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+386)))
	if bp != 1 {
		goto d
	}
	if uint32((d+-65)&255) < 26 {
		goto i
	}
	if uint32((d+-97)&255) < 26 {
		goto j
	}
	T = d
k:
	j = T
l:
	if uint32(p) <= uint32(j) {
		goto m
	}
	U = O + j
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bq != 0 {
		goto d
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = S + V
	br = m.G1
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+384)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(br+211520+j))))
	bu = bs + bt
	*(*uint16)(unsafe.Add(a, uint32(l0)+384)) = uint16(bu)
d:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+295)))
	if bv != 1 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	if 3 < uint32(E) {
		goto n
	}
	if uint32(l2) <= 255 {
		goto o
	}
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+295)) = uint8(bw)
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = aZ + 1
	if aZ != 0 {
		goto p
	}
	N = m.Env.Malloc(m, l2)
	a = m.M
	if N == 0 {
		goto q
	}
	if l2 == 0 {
		goto r
	}
	base.MemoryCopy(m, N, l1, l2)
r:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if bX < 1 {
		goto s
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	m.Env.Free(m, bY)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = l2
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if b1 == -1 {
		goto b
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+365)))
	if b2 != 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if uint32(a0) < 128 {
		goto u
	}
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+356)) = uint8(a1)
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+365)) = uint8(b3)
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = a1
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	C = b4
	a2 = a0
v:
	b5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if b5 == 0 {
		goto w
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	m.Env.Free(m, b6)
	a = m.M
w:
	a3 = a2 + -1
	if a3 != 0 {
		C = C + 12
		a2 = a3
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+344)) = -4294967296
b:
	m.G0 = b + 64
	return
c:
	b7 = m.G1
	b8 = m.G1
	Fn296(m, b8+76355, 43, b7+520568)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a7 = 0
	m.Env.X__ashlti3(m, b+16, int64(1), a7, e&127)
	a = m.M
	z = q + int32(uint32(e&128)>>3)
	a8 = *(*int64)(unsafe.Add(a, uint32(z)))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ba = *(*int64)(unsafe.Add(a, uint32(z+8)))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if a8&a9|ba&bb != a7 {
		aX = E
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(z))) = a8 | a9
	aW = E + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = aW
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = ba | bb
	bP = m.G1
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+292)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bP+211520+e&255))))
	bS = bQ + bR
	*(*uint16)(unsafe.Add(a, uint32(l0)+292)) = uint16(bS)
	aX = aW
x:
	if W&1 == 0 {
		goto a
	}
	if uint32((e+-65)&255) < 26 {
		goto y
	}
	if uint32((e+-97)&255) < 26 {
		goto z
	}
	aY = e
A:
	A = aY
B:
	bc = 0
	m.Env.X__ashlti3(m, b, int64(1), bc, A&127)
	a = m.M
	bd = *(*int64)(unsafe.Add(a, uint32(b)))
	B = q + int32(uint32(A&128)>>3)
	be = *(*int64)(unsafe.Add(a, uint32(B)))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(B+8)))
	if bd&be|bf&bg != bc {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(B))) = bd | be
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = aX + 1
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = bf | bg
	bT = m.G1
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+292)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bT+211520+A&255))))
	bW = bU + bV
	*(*uint16)(unsafe.Add(a, uint32(l0)+292)) = uint16(bW)
	goto a
C:
	aw = G
	ax = X
	i = 0
D:
	J = l1 + i
	l = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ay = l0 + l
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	aA = i & 255
	if uint32(aA) < uint32(az) {
		goto E
	}
	aB = aA
F:
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(aB)
	aC = q + int32(uint32(l)>>3)&16
	cc = *(*int64)(unsafe.Add(a, uint32(aC)))
	cd = *(*int64)(unsafe.Add(a, uint32(aC+8)))
	m.Env.X__lshrti3(m, b+48, cc, cd, l&127)
	a = m.M
	n = i + 1
	ce = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if base.B2i32(ce&1 == 0) == 0 {
		goto G
	}
	bK = m.G1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(bK+211520+l))))
	x = ax & 255
	bL = base.B2i32(uint32(w) < uint32(x))
	if uint32(w) < uint32(x) {
		goto H
	}
	K = aw
I:
	if uint32(w) < uint32(x) {
		goto J
	}
	aD = x
K:
	if l2 == n {
		e = K
		goto e
	}
	aw = K
	ax = aD
	i = n
	goto D
n:
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+295)) = uint8(bJ)
	goto a
m:
	bF = m.G1
	bG = m.G0
	av = 32
	g = bG - av
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	bH = m.G2
	a6 = base.I64_extend_i32_u(bH+av) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a6 | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a6 | base.I64_extend_i32_u(g+12)
	bI = m.G1
	Fn217(m, bI+1375, g+16, bF+521000)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bB = m.G1
	bC = m.G0
	au = 32
	f = bC - au
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	bD = m.G2
	a5 = base.I64_extend_i32_u(bD+au) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a5 | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a5 | base.I64_extend_i32_u(f+12)
	bE = m.G1
	Fn217(m, bE+1375, f+16, bB+521000)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+389)) = uint8(bA)
	goto b
i:
	j = d | 32
	goto l
j:
	T = d & 95
	goto k
o:
	q = l0 + 256
	F = l1 + l2
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+294)))
	bx = m.G1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(bx+211520+G))))
	if W&1 == 0 {
		goto C
	}
	Y = G
	r = 0
	Z = X
L:
	aa = l1 + r
	c = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ab = l0 + c
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	s = r & 255
	if uint32(s) < uint32(ac) {
		goto M
	}
	ad = s
N:
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(ad)
	if uint32((c+-65)&255) < 26 {
		goto O
	}
	if uint32((c+-97)&255) < 26 {
		goto P
	}
	ae = c
Q:
	af = ae
R:
	H = r + 1
	ag = l0 + af
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if uint32(s) < uint32(ah) {
		goto S
	}
	ai = s
T:
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(ai)
	aj = q + int32(uint32(c)>>3)&16
	b9 = *(*int64)(unsafe.Add(a, uint32(aj)))
	ca = *(*int64)(unsafe.Add(a, uint32(aj+8)))
	m.Env.X__lshrti3(m, b+32, b9, ca, c&127)
	a = m.M
	cb = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if cb&1 == 0 {
		goto U
	}
	if aa+1 == F {
		goto a
	}
	k = H
V:
	if k == 256 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k))))
	ak = l0 + h
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	t = k & 255
	if uint32(t) < uint32(al) {
		goto W
	}
	am = t
X:
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(am)
	if uint32((h+-65)&255) < 26 {
		goto Y
	}
	if uint32((h+-97)&255) < 26 {
		goto Z
	}
	an = h
aa:
	ao = an
ab:
	ap = l0 + ao
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if uint32(t) < uint32(aq) {
		goto ac
	}
	ar = t
ad:
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(ar)
	as = k + 1
	if l2 != as {
		k = as
		goto V
	}
	goto a
M:
	ad = ac
	goto N
O:
	af = c | 32
	goto R
P:
	ae = c & 95
	goto Q
S:
	ai = ah
	goto T
U:
	by = m.G1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(by+211520+c))))
	v = Z & 255
	bz = base.B2i32(uint32(u) < uint32(v))
	if uint32(u) < uint32(v) {
		goto ae
	}
	I = Y
af:
	if uint32(u) < uint32(v) {
		goto ag
	}
	at = v
ah:
	if l2 != H {
		Y = I
		r = H
		Z = at
		goto L
	}
	e = I
	goto e
W:
	am = al
	goto X
Y:
	ao = h | 32
	goto ab
Z:
	an = h & 95
	goto aa
ac:
	ar = aq
	goto ad
ae:
	I = c
	goto af
ag:
	at = u
	goto ah
G:
	L = J + 1
	if L == F {
		goto a
	}
	aE = l2 + (i ^ -1)
	if aE&1 == 0 {
		aK = n
		aL = L
		goto ai
	}
	if n == 256 {
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aF = l0 + bM
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aH = n & 255
	if uint32(aH) < uint32(aG) {
		goto aj
	}
	aI = aH
ak:
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(aI)
	aJ = 2
	aK = i + aJ
	aL = J + aJ
ai:
	if aE == 1 {
		goto a
	}
	o = aK
	y = aL
al:
	if o == 256 {
		goto c
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aM = l0 + bN
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	aO = o & 255
	if uint32(aO) < uint32(aN) {
		goto am
	}
	aP = aO
an:
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(aP)
	aQ = o + 1
	if aQ == 256 {
		goto c
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	aR = l0 + bO
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	aT = aQ & 255
	if uint32(aT) < uint32(aS) {
		goto ao
	}
	aU = aT
ap:
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(aU)
	a4 = 2
	aV = y + a4
	if aV != F {
		o = o + a4
		y = aV
		goto al
	}
	goto a
E:
	aB = az
	goto F
H:
	K = l
	goto I
J:
	aD = w
	goto K
aj:
	aI = aG
	goto ak
am:
	aP = aN
	goto an
ao:
	aU = aS
	goto ap
y:
	A = e | 32
	goto B
z:
	aY = e & 95
	goto A
u:
	Fn2652(m, l0+324, l1, l2)
	a = m.M
	goto b
q:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if bZ < 1 {
		goto aq
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	m.Env.Free(m, b0)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = -1
	goto t
}
func Fn2732(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bH, d, bI, u, Q, E, i, F, k, an, R, S, ao, ap, aq, f int32
	var v, ar, as, at, bJ, au, av, T, G, bK, l, aw, U, bL, V, bM int32
	var b, bN, bO, bP, bQ, bR, ax, W, w, bS, n, x, H, I, X, ay int32
	var az, aA, aB, aC, aD, aE, Y, aF, aG, bT, aH, aI, J, K, L, bU int32
	var aJ, Z, aa, aK, ab, aL, e, h, o, aM, aN, aO, aP, aQ, y, bV int32
	var aR, aS, z, bW, aT, aU, aV, aW, aX, ac, ad, aY, aZ, a0, a1, ae int32
	var p, q, a2, a3, bX, a4, bY, a5, bZ, a6, a7, b0, a8, a9, b1, g int32
	var r, ba, af, bb, bc, A, B, b2, bd, be, C, b3, bf, bg, bh, bi int32
	var bj, ag, ah, bk, bl, bm, bn, ai, s, t, bo, bp, b4, bq, b5, br int32
	var b6, bs, aj, bt, bu, bv, b7, bw, bx, N, by, j, ak, bz, b8, bA int32
	var D, bB, b9, ca, bC, al, cb, am, cc, c, cd, ce, cf, cg, ch, bD int32
	var ci, cj, bE int32
	var O, bF, P, bG int64
	_, _ = bW, b3
	bH = m.G0
	d = bH - 32
	m.G0 = d
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bI != 1 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = Q
	i = u
p:
	F = i + 4
	k = int32(*(*uint16)(unsafe.Add(a, uint32(i)+50)))
	if k == 0 {
		goto q
	}
	an = k << 2
	R = 0
	S = F
r:
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	ap = (base.B2i32(uint32(ao) < uint32(l1)) - base.B2i32(uint32(l1) < uint32(ao))) & 255
	if ap == 1 {
		goto s
	}
	if ap != 0 {
		f = R
		goto d
	}
c:
	m.G0 = d + 32
	return
t:
	Fn2748(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bE = m.G1
	Fn217(m, bE+69044, 97, bE+521016)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ci = m.G1
	cj = m.G1
	Fn296(m, cj+76355, 43, ci+518708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2748(m, 100, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bD = m.G1
	Fn217(m, bD+68543, 107, bD+518724)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bC = 0
	al = 11
	cb = m.G1
	am = cb + 520584
	cc = m.G0
	c = cc - 32
	m.G0 = c
	if uint32(al) < uint32(n) {
		goto z
	}
	cd = m.G2
	P = base.I64_extend_i32_u(cd+32) << 32
	if uint32(bC) <= uint32(n) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P | base.I64_extend_i32_u(c+8)
	ce = m.G1
	Fn217(m, ce+1206, c+16, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2748(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2748(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ca + 1
	goto c
o:
	D = m.Env.Malloc(m, int32(52))
	a = m.M
	if D == 0 {
		goto t
	}
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	b9 = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+50)) = uint16(b9)
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l1
	goto a
e:
	j = m.Env.Malloc(m, int32(100))
	a = m.M
	if j == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = u
	ak = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+50)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	bz = Q + 1
	if bz == ak {
		goto v
	}
	b8 = 0
	*(*uint16)(unsafe.Add(a, uint32(u)+48)) = uint16(b8)
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	if by != Q {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bx
	bA = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+50)) = uint16(bA)
	*(*uint16)(unsafe.Add(a, uint32(N)+48)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(N))) = j
	goto a
D:
	aJ = 0
	Z = aJ
	aa = aB
	aK = i
	ab = H
	aL = aJ
	e = aH
E:
	if aL != Z {
		goto x
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+48)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(e)+50)))
	if uint32(o) < 11 {
		goto F
	}
	aM = Z + 1
	if uint32(h) < 5 {
		a7 = 4
		goto f
	}
	switch h + -5 {
	case 0:
		a7 = h
		goto f
	case 1:
		a8 = 0
		a9 = 5
		goto G
	default:
	}
	a8 = h + -7
	a9 = 6
G:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	Fn2735(m, d+12, d)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = b1
	r = a8
H:
	ba = g + 4
	af = r << 2
	bb = ba + af
	bc = 1
	A = r + bc
	B = int32(*(*uint16)(unsafe.Add(a, uint32(g)+50)))
	b2 = B + bc
	if uint32(B) <= uint32(r) {
		goto g
	}
	bd = 2
	be = A << (uint(bd) % 32)
	C = (B - r) << (uint(bd) % 32)
	b3 = base.B2i32(C == 0)
	if C == 0 {
		goto I
	}
	base.MemoryCopy(m, ba+be, bb, C)
I:
	if C == 0 {
		goto g
	}
	bf = g + 52
	base.MemoryCopy(m, bf+af+8, bf+be, C)
g:
	*(*int32)(unsafe.Add(a, uint32(bb))) = aa
	*(*uint16)(unsafe.Add(a, uint32(g)+50)) = uint16(b2)
	bg = 2
	*(*int32)(unsafe.Add(a, uint32(g+A<<(uint(bg)%32))+52)) = ab
	bh = B + bg
	if uint32(bh) <= uint32(A) {
		goto h
	}
	bi = B - r
	bj = (bi + 1) & 3
	if bj == 0 {
		ai = A
		goto J
	}
	ag = g + af + 56
	ah = A
	bk = bj
K:
	bl = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*uint16)(unsafe.Add(a, uint32(bl)+48)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(bl))) = g
	bm = ah + 1
	bn = bk + -1
	if bn != 0 {
		ag = ag + 4
		ah = bm
		bk = bn
		goto K
	}
	ai = bm
J:
	if uint32(bi) < 3 {
		goto h
	}
	s = g + ai<<2 + 64
	t = ai
L:
	bo = *(*int32)(unsafe.Add(a, uint32(s+-12)))
	*(*uint16)(unsafe.Add(a, uint32(bo)+48)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(bo))) = g
	bp = *(*int32)(unsafe.Add(a, uint32(s+-8)))
	b4 = t + 1
	*(*uint16)(unsafe.Add(a, uint32(bp)+48)) = uint16(b4)
	*(*int32)(unsafe.Add(a, uint32(bp))) = g
	bq = *(*int32)(unsafe.Add(a, uint32(s+-4)))
	b5 = t + 2
	*(*uint16)(unsafe.Add(a, uint32(bq)+48)) = uint16(b5)
	*(*int32)(unsafe.Add(a, uint32(bq))) = g
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	b6 = t + 3
	*(*uint16)(unsafe.Add(a, uint32(br)+48)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(br))) = g
	bs = t + 4
	if bh != bs {
		s = s + 16
		t = bs
		goto L
	}
h:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aj == 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bw != 0 {
		Z = b7
		aa = bt
		aK = aj
		ab = bv
		aL = bu
		e = bw
		goto E
	}
	bx = bt
	N = bv
	by = bu
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(F+K<<2))) = l1
	bU = J + 1
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(bU)
	goto a
M:
	aI = 0
	J = aI
	K = aI
	L = i + 50
	goto b
i:
	az = 2
	aA = F + X<<(uint(az)%32)
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = ay << (uint(az) % 32)
	if aC == 0 {
		goto N
	}
	aD = 4
	base.MemoryCopy(m, H+aD, aA+aD, aC)
N:
	*(*uint16)(unsafe.Add(a, uint32(i)+50)) = uint16(X)
	aE = I + 4
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(I)+50)))
	if uint32(Y) <= uint32(x) {
		goto j
	}
	aF = (Y - x) << 2
	if aF == 0 {
		goto j
	}
	aG = aE + x<<2
	base.MemoryCopy(m, aG+4, aG, aF)
j:
	*(*int32)(unsafe.Add(a, uint32(aE+x<<2))) = l1
	bT = Y + 1
	*(*uint16)(unsafe.Add(a, uint32(I)+50)) = uint16(bT)
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if aH != 0 {
		goto D
	}
	bx = aB
	N = H
	by = 0
	goto e
k:
	w = m.Env.Malloc(m, int32(52))
	a = m.M
	if w == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	n = bS + (W ^ -1)
	*(*uint16)(unsafe.Add(a, uint32(w)+50)) = uint16(n)
	if 12 <= uint32(n) {
		goto y
	}
	x = ax
	H = w
	I = w
	X = W
	ay = n
	goto i
O:
	ax = f + -7
	W = 6
	goto k
l:
	G = m.Env.Malloc(m, int32(52))
	a = m.M
	if G == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	l = bK + (T ^ -1)
	*(*uint16)(unsafe.Add(a, uint32(G)+50)) = uint16(l)
	if 12 <= uint32(l) {
		goto P
	}
	x = f
	H = G
	I = i
	X = T
	ay = l
	goto i
Q:
	if uint32(k) <= uint32(f) {
		J = k
		K = f
		L = v
		goto b
	}
	au = (k - f) << 2
	if au == 0 {
		J = k
		K = f
		L = v
		goto b
	}
	av = F + f<<2
	base.MemoryCopy(m, av+4, av, au)
	J = k
	K = f
	L = v
	goto b
m:
	bJ = *(*int32)(unsafe.Add(a, uint32(i+at<<2)+52))
	E = E + -1
	i = bJ
	goto p
q:
	as = 0
	if E == as {
		goto M
	}
	at = as
	goto m
d:
	if E != 0 {
		at = f
		goto m
	}
	v = i + 50
	if uint32(k) < 11 {
		goto Q
	}
	ar = 5
	if uint32(f) < uint32(ar) {
		T = 4
		goto l
	}
	switch f + -5 {
	case 0:
		T = f
		goto l
	case 1:
		ax = 0
		W = ar
		goto k
	default:
		goto O
	}
R:
	f = k
	goto d
s:
	aq = an + -4
	if aq != 0 {
		an = aq
		R = R + 1
		S = S + 4
		goto r
	}
	goto R
P:
	aw = 0
	U = 11
	bL = m.G1
	V = bL + 520584
	bM = m.G0
	b = bM - 32
	m.G0 = b
	if uint32(U) < uint32(l) {
		goto S
	}
	bN = m.G2
	O = base.I64_extend_i32_u(bN+32) << 32
	if uint32(aw) <= uint32(l) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O | base.I64_extend_i32_u(b+8)
	bO = m.G1
	Fn217(m, bO+1206, b+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O | base.I64_extend_i32_u(b+8)
	bR = m.G1
	Fn217(m, bR+1881, b+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	bP = m.G2
	bF = base.I64_extend_i32_u(bP+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF | base.I64_extend_i32_u(b+8)
	bQ = m.G1
	Fn217(m, bQ+1881, b+16, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	Fn2735(m, d+12, d)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = b0
	r = h
	goto H
F:
	aN = e + 4
	aO = h << 2
	aP = aN + aO
	aQ = 1
	y = h + aQ
	bV = o + aQ
	if uint32(o) <= uint32(h) {
		goto n
	}
	aR = 2
	aS = y << (uint(aR) % 32)
	z = (o - h) << (uint(aR) % 32)
	bW = base.B2i32(z == 0)
	if z == 0 {
		goto U
	}
	base.MemoryCopy(m, aN+aS, aP, z)
U:
	if z == 0 {
		goto n
	}
	aT = e + 52
	base.MemoryCopy(m, aT+aO+8, aT+aS, z)
n:
	*(*int32)(unsafe.Add(a, uint32(aP))) = aa
	*(*uint16)(unsafe.Add(a, uint32(e)+50)) = uint16(bV)
	aU = 2
	*(*int32)(unsafe.Add(a, uint32(e+y<<(uint(aU)%32))+52)) = ab
	aV = o + aU
	if uint32(aV) <= uint32(y) {
		goto a
	}
	aW = o - h
	aX = (aW + 1) & 3
	if aX == 0 {
		ae = y
		goto V
	}
	ac = y
	ad = e + h<<2 + 56
	aY = aX
W:
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*uint16)(unsafe.Add(a, uint32(aZ)+48)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e
	a0 = ac + 1
	a1 = aY + -1
	if a1 != 0 {
		ac = a0
		ad = ad + 4
		aY = a1
		goto W
	}
	ae = a0
V:
	if uint32(aW) < 3 {
		goto a
	}
	p = ae
	q = ae<<2 + e + 64
X:
	a2 = *(*int32)(unsafe.Add(a, uint32(q+-12)))
	*(*uint16)(unsafe.Add(a, uint32(a2)+48)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(a2))) = e
	a3 = *(*int32)(unsafe.Add(a, uint32(q+-8)))
	bX = p + 1
	*(*uint16)(unsafe.Add(a, uint32(a3)+48)) = uint16(bX)
	*(*int32)(unsafe.Add(a, uint32(a3))) = e
	a4 = *(*int32)(unsafe.Add(a, uint32(q+-4)))
	bY = p + 2
	*(*uint16)(unsafe.Add(a, uint32(a4)+48)) = uint16(bY)
	*(*int32)(unsafe.Add(a, uint32(a4))) = e
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	bZ = p + 3
	*(*uint16)(unsafe.Add(a, uint32(a5)+48)) = uint16(bZ)
	*(*int32)(unsafe.Add(a, uint32(a5))) = e
	a6 = p + 4
	if aV != a6 {
		p = a6
		q = q + 16
		goto X
	}
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P | base.I64_extend_i32_u(c+8)
	ch = m.G1
	Fn217(m, ch+1881, c+16, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	cf = m.G2
	bG = base.I64_extend_i32_u(cf+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bG | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bG | base.I64_extend_i32_u(c+8)
	cg = m.G1
	Fn217(m, cg+1881, c+16, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var J, ar, b, as, at, au, av, aw, ax, w, q, ay, az, K, aA, e int32
	var aB, aC, x, aD, y, z, A, L, N, aE, aF, aG, O, l, aH, r int32
	var P, Q, aI, aJ, R, S, T, aK, aL, U, s, V, B, C, aM, t int32
	var aN, aO, aP, aQ, aR, p, n, aS, aT, aU, W, X, Y, aV, f, aW int32
	var D, E, Z, aa, aX, aY, ab, aZ, a0, ac, ad, a1, g, a2, a3, a4 int32
	var a5, ae, a6, h, a7, af, a8, i, a9, ba, bb, F, G, bc, bd, be int32
	var u, bf, H, bg, I, bh, v, ag, bi, bj, ah, bk, o, bl, ai, bm int32
	var bn, bo, c, d, aj, bp, bq, br, ak, bs, j, bt, al, am, an, bu int32
	var k, bv int32
	var bw, bx, by, ao, bz, bA, ap, bB, bC, aq int64
	J = 0
	ar = m.G0
	b = ar - 112
	m.G0 = b
	as = *(*int32)(unsafe.Add(a, uint32(l3)))
	if as == J {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+1700))
	au = *(*int32)(unsafe.Add(a, uint32(at)+324))
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if uint32(av<<1) < uint32(l5) {
		goto g
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if aw == 1 {
		goto h
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bw^2|bx == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if ax == 2 {
		goto j
	}
	Fn3332(m, b+80, l1, l2+216, l3)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w != 2 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32(ay) < 2 {
		goto l
	}
	az = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(az+369)<<32 | base.I64_extend_i32_u(b+108)
	K = m.G1
	aA = m.G0
	e = aA - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K + 3000
	aB = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = K + 534108
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	al = m.G2
	am = 32
	aq = 32
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(al+am)<<(uint(aq)%64) | base.I64_extend_i32_u(b+48)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(al+358)<<(uint(aq)%64) | base.I64_extend_i32_u(b+64)
	an = m.G1
	bu = m.G0
	k = bu - am
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = an + 1606
	bv = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(bv)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = an + 526796
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2772(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	br = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(br+369)<<32 | base.I64_extend_i32_u(b+48)
	ak = m.G1
	bs = m.G0
	j = bs - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ak + 3000
	bt = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bt)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ak + 534108
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2772(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bp = m.G1
	bq = m.G1
	Fn296(m, bq+76355, 43, bp+531272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aj = m.G1
	Fn217(m, aj+211340, 81, aj+528984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 112
	return
p:
	Fn3340(m, b+16, l1, l2, l3, l4, l5)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = bo
	d = bn
	goto a
q:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	if uint32(v+1) < uint32(H) {
		goto d
	}
	if uint32(I) < uint32(v) {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	Fn3340(m, b+32, l1, l2, b+80, l4, l5)
	a = m.M
	ag = 1
	bi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bi != ag {
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	c = ag
	d = bj
	goto a
b:
	c = 0
	d = u
	goto a
s:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if ba == 1 {
		goto o
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bB^2|bC == 0 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if bb == 2 {
		goto n
	}
	Fn3332(m, b+80, l1, l2+216, l3)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F != 2 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if 2 <= uint32(bc) {
		goto m
	}
	m.Env.Free(m, G)
	a = m.M
	Fn3340(m, b+24, l1, l2, l3, l4, l5)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = be
	d = bd
	goto a
u:
	af = m.G1
	a8 = m.G0
	i = a8 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = af + 206688
	a9 = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = af + 527552
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2772(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a5 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(a5+369)<<32 | base.I64_extend_i32_u(b+108)
	ae = m.G1
	a6 = m.G0
	h = a6 - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ae + 3000
	a7 = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ae + 534108
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn2772(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	a3 = m.G1
	a4 = m.G1
	Fn296(m, a4+76355, 43, a3+531304)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ad = m.G1
	a1 = m.G0
	g = a1 - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 149
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad + 207468
	a2 = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ad + 530104
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2772(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ac = m.G1
	Fn217(m, ac+211340, 81, ac+530120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aZ = m.G1
	a0 = m.G1
	Fn296(m, a0+76355, 43, aZ+531272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ab = m.G1
	Fn217(m, ab+211340, 81, ab+528984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(O)
	l = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	r = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if aI == Q {
		goto y
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bz^2|bA == 0 {
		goto x
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if aJ == 2 {
		goto w
	}
	R = l2 + 408
	S = l1 + 656
	T = *(*int32)(unsafe.Add(a, uint32(l1)+1296))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(T)+354)))
	if aK != 1 {
		U = 0
		goto z
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(T)+355)))
	U = aL
z:
	Fn3186(m, b+64, S, R, b+80)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if V == 2 {
		t = s
		goto A
	}
	if V != 1 {
		u = s
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U&1 == 0 {
		p = s
		n = B
		goto e
	}
	Fn3185(m, b+48, b+80, s, B, B, S, R)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if C != 2 {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t = aM
A:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if 2 <= uint32(aN) {
		goto v
	}
	m.Env.Free(m, t)
	a = m.M
	Fn3340(m, b, l1, l2, l3, l4, l5)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	c = aP
	d = aO
	goto a
g:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if aE == -1 {
		goto s
	}
	Fn3340(m, b+40, l1, l2, l3, l4, l5)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c = aG
	d = aF
	goto a
c:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aD == 0 {
		u = x
		goto b
	}
	y = 1
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = z << (uint(y) % 32)
	L = A | y
	ao = *(*int64)(unsafe.Add(a, uint32(b)+68))
	if uint32(l5) <= uint32(A) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l4+A<<2))) = base.I32_wrap_i64(ao) + 1
C:
	if uint32(l5) <= uint32(L) {
		c = y
		d = z
		goto a
	}
	N = 1
	*(*int32)(unsafe.Add(a, uint32(l4+L<<2))) = base.I32_wrap_i64(int64(uint64(ao)>>32)) + N
	c = N
	d = z
	goto a
k:
	by = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	aC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	x = w
	goto c
l:
	m.Env.Free(m, q)
	a = m.M
	Fn3334(m, b+64, l1, l2, l3)
	a = m.M
	x = q
	goto c
i:
	Fn3334(m, b+64, l1, l2, l3)
	a = m.M
	x = J
	goto c
e:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+1700))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+324))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if uint32(l5) <= uint32(aU<<1) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	if uint32(r) < uint32(l) {
		goto E
	}
	if uint32(n) <= uint32(l+1) {
		goto F
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	W = m.G2
	X = 32
	ap = 32
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(W+X)<<(uint(ap)%64) | base.I64_extend_i32_u(b+48)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(W+358)<<(uint(ap)%64) | base.I64_extend_i32_u(b+64)
	Y = m.G1
	aV = m.G0
	f = aV - X
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y + 1606
	aW = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Y + 526796
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2772(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if C == 0 {
		u = C
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	p = aR
	n = aQ
	goto e
F:
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	Fn3340(m, b+8, l1, l2, b+80, l4, l5)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = aY
	d = aX
	goto a
D:
	if uint32(l) < uint32(n) {
		goto u
	}
	D = 1
	E = p << (uint(D) % 32)
	Z = E | D
	if uint32(l5) <= uint32(E) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l4+E<<2))) = n + 1
G:
	if uint32(l5) <= uint32(Z) {
		c = D
		d = p
		goto a
	}
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l4+Z<<2))) = l + aa
	c = aa
	d = p
	goto a
t:
	if F != 0 {
		goto q
	}
	u = F
	goto b
r:
	ah = m.G1
	bk = m.G0
	o = bk - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 209261
	bl = m.G2
	ai = 8
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(bl+ai)<<32 | base.I64_extend_i32_u(o)
	bm = m.G1
	Fn217(m, bm+3861, o+ai, ah+533492)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bK, b, X, n, C, Y, Z, aa, h, D, E, ab, ac, ad, l, o int32
	var ae, af, t, ag, ah, p, F, G, ai, aj, ak, H, bL, u, bM, bN int32
	var al, g, bO, bP, am, I, an, ao, ap, aq, v, J, ar, q, r, as int32
	var bQ, K, at, bR, bS, au, av, aw, L, N, bT, O, ax, ay, P, w int32
	var az, aA, aB, aC, aD, aE, i, aF, aG, aH, aI, aJ, aK, aL, x, aM int32
	var aN, aO, bU, bV, Q, R, aP, aQ, bW, S, aR, aS, aT, j, aU, aV int32
	var aW, aX, aY, aZ, a0, y, a1, a2, a3, a4, bX, bY, k int32
	var bZ, b0, b1, b2, b3, c, a5, d, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, e, bg, f, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, b4, z, bt, b5, A, bu, b6, bv, b7, bw, T, bx, by, b8, bz int64
	var bA, U, s, bB, b9, bC, ca, B, bD, cb, bE, cc, bF, V, bG, bH int64
	var cd, bI, bJ, W int64
	_ = bQ
	bK = m.G0
	b = bK - 1520
	m.G0 = b
	if uint32(l1) < 135 {
		w = l1
		goto i
	}
	X = l1
j:
	n = m.G1
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+500)))
	bZ = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b3
	Y = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+1012)) = uint16(Y)
	if C == 0 {
		L = Y
		goto d
	}
	c = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
	a5 = c * 4279965485
	*(*uint32)(unsafe.Add(a, uint32(b)+512)) = uint32(a5)
	d = 32
	a6 = c*329373468 + int64(uint64(a5)>>(uint(d)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+516)) = uint32(a6)
	a7 = c*4020270615 + int64(uint64(a6)>>(uint(d)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+520)) = uint32(a7)
	a8 = c*2137533757 + int64(uint64(a7)>>(uint(d)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+524)) = uint32(a8)
	a9 = c*4287402176 + int64(uint64(a8)>>(uint(d)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+528)) = uint32(a9)
	ba = c*1057042919 + int64(uint64(a9)>>(uint(d)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+532)) = uint32(ba)
	bb = c*1071430142 + int64(uint64(ba)>>(uint(d)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+536)) = uint32(bb)
	bc = c*2440757623 + int64(uint64(bb)>>(uint(d)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+540)) = uint32(bc)
	bd = c*381945767 + int64(uint64(bc)>>(uint(d)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+544)) = uint32(bd)
	be = c*46164893 + int64(uint64(bd)>>(uint(d)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+548)) = uint32(be)
	bf = int64(uint64(be) >> (uint(d) % 64))
	if base.B2i32(bf == 0) == 0 {
		goto k
	}
	aa = 10
l:
	if C == 1 {
		L = aa
		goto d
	}
	h = 1
	D = 2
	E = b + 516
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+h<<2)))
	if ab == 0 {
		goto b
	}
	ac = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(ac)
	e = base.I64_extend_i32_u(ab)
	bg = e * 4279965485
	*(*uint32)(unsafe.Add(a, uint32(b)+1016)) = uint32(bg)
	f = 32
	bh = e*329373468 + int64(uint64(bg)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+1020)) = uint32(bh)
	bi = e*4020270615 + int64(uint64(bh)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+1024)) = uint32(bi)
	bj = e*2137533757 + int64(uint64(bi)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+1028)) = uint32(bj)
	bk = e*4287402176 + int64(uint64(bj)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+1032)) = uint32(bk)
	bl = e*1057042919 + int64(uint64(bk)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+1036)) = uint32(bl)
	bm = e*1071430142 + int64(uint64(bl)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+1040)) = uint32(bm)
	bn = e*2440757623 + int64(uint64(bm)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+1044)) = uint32(bn)
	bo = e*381945767 + int64(uint64(bn)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+1048)) = uint32(bo)
	bp = e*46164893 + int64(uint64(bo)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+1052)) = uint32(bp)
	bq = int64(uint64(bp) >> (uint(f) % 64))
	if bq == 0 {
		l = ac
		goto n
	}
	ad = 11
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(ad)
	*(*uint32)(unsafe.Add(a, uint32(b)+1056)) = uint32(bq)
	l = ad
n:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1012)))
	ae = o - h
	if uint32(o) < uint32(ae) {
		goto o
	}
	af = ae
p:
	if uint32(l) <= uint32(af) {
		goto q
	}
	t = h + l
	if 125 < uint32(t) {
		goto e
	}
	if uint32(t) <= uint32(o) {
		goto f
	}
	ag = (t - o) << 2
	if ag == 0 {
		goto f
	}
	base.MemoryFill(m, b+512+o<<2, int32(0), ag)
f:
	*(*uint16)(unsafe.Add(a, uint32(b)+1012)) = uint16(t)
q:
	ah = 0
	p = E
	F = ah
	G = b + 1016
	ai = ah
r:
	aj = h + F
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1012)))
	if uint32(ak) <= uint32(aj) {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	bL = *(*int32)(unsafe.Add(a, uint32(G)))
	u = H + bL
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	if ai&1 != 0 {
		goto t
	}
	I = base.B2i32(uint32(u) < uint32(H))
u:
	an = 4
	ao = F + 1
	if l != ao {
		p = p + an
		F = ao
		G = G + an
		ai = I
		goto r
	}
	if I == 0 {
		goto b
	}
	ap = h + l
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1012)))
	if uint32(aq) <= uint32(ap) {
		K = aq
		goto v
	}
	v = b + 512 + ap<<2
	J = l + D
	ar = 1
w:
	q = *(*int32)(unsafe.Add(a, uint32(v)))
	r = q + ar
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	as = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1012)))
	bQ = base.B2i32(uint32(q) <= uint32(r))
	if uint32(q) <= uint32(r) {
		goto x
	}
	if uint32(J) < uint32(as) {
		v = v + 4
		J = J + 1
		ar = base.B2i32(uint32(r) < uint32(q))
		goto w
	}
x:
	if uint32(q) <= uint32(r) {
		goto b
	}
	K = as
v:
	if 124 < uint32(K) {
		goto e
	}
	at = 1
	*(*int32)(unsafe.Add(a, uint32(b+512+K<<2))) = at
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1012)))
	bS = bR + at
	*(*uint16)(unsafe.Add(a, uint32(b)+1012)) = uint16(bS)
b:
	au = 1
	av = h + au
	if av != C {
		h = av
		D = D + au
		E = E + 4
		goto m
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1012)))
	if aw == 0 {
		goto g
	}
	L = aw
d:
	N = L
y:
	bT = *(*int32)(unsafe.Add(a, uint32(b+512+N&65535<<2+-4)))
	if bT != 0 {
		goto g
	}
	O = N + -1
	*(*uint16)(unsafe.Add(a, uint32(b)+1012)) = uint16(O)
	if O&65535 != 0 {
		N = O
		goto y
	}
g:
	ax = b + 8
	ay = 504
	base.MemoryCopy(m, ax, b+512, ay)
	base.MemoryCopy(m, l0, ax, ay)
	P = X + -135
	if 134 < uint32(P) {
		X = P
		goto j
	}
	w = P
i:
	if uint32(w) < 13 {
		R = w
		goto h
	}
	az = w
z:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+500)))
	if aA == 0 {
		goto c
	}
	aB = (aA + -1) & 1073741823
	aC = aB + 1
	aD = 3
	aE = aC & aD
	if uint32(aB) < uint32(aD) {
		aL = l0
		bx = 0
		goto A
	}
	i = l0
	bs = 0
	aF = aC & 2147483644
B:
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	z = 1220703125
	bt = b4*z + bs
	*(*uint32)(unsafe.Add(a, uint32(i))) = uint32(bt)
	aG = i + 4
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(aG))))
	A = 32
	bu = b5*z + int64(uint64(bt)>>(uint(A)%64))
	*(*uint32)(unsafe.Add(a, uint32(aG))) = uint32(bu)
	aH = i + 8
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(aH))))
	bv = b6*z + int64(uint64(bu)>>(uint(A)%64))
	*(*uint32)(unsafe.Add(a, uint32(aH))) = uint32(bv)
	aI = i + 12
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(aI))))
	bw = b7*z + int64(uint64(bv)>>(uint(A)%64))
	*(*uint32)(unsafe.Add(a, uint32(aI))) = uint32(bw)
	T = int64(uint64(bw) >> (uint(A) % 64))
	aJ = i + 16
	aK = aF + -4
	if aK != 0 {
		i = aJ
		bs = T
		aF = aK
		goto B
	}
	if aE == 0 {
		U = T
		goto C
	}
	aL = aJ
	bx = T
A:
	x = aL
	by = bx
	aM = aE
D:
	b8 = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	bz = b8*1220703125 + by
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(bz)
	bA = int64(uint64(bz) >> 32)
	aN = aM + -1
	if aN != 0 {
		x = x + 4
		by = bA
		aM = aN
		goto D
	}
	U = bA
C:
	if U == 0 {
		goto c
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+500)))
	if uint32(aO) <= 124 {
		goto E
	}
	k = 0
a:
	m.G0 = b + 1520
	return k
k:
	Z = 11
	*(*uint16)(unsafe.Add(a, uint32(b)+1012)) = uint16(Z)
	*(*uint32)(unsafe.Add(a, uint32(b)+552)) = uint32(bf)
	aa = Z
	goto l
e:
	k = 0
	goto a
o:
	af = 0
	goto p
t:
	am = u + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	I = base.B2i32(uint32(u) < uint32(H)) | base.B2i32(am == 0)
	goto u
s:
	bM = m.G1
	bN = m.G0
	al = 32
	g = bN - al
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aj
	bO = m.G2
	br = base.I64_extend_i32_u(bO+al) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = br | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = br | base.I64_extend_i32_u(g+12)
	bP = m.G1
	Fn217(m, bP+1375, g+16, bM+595068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aP = 1
	if R == 0 {
		k = aP
		goto a
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+500)))
	if aQ == 0 {
		k = aP
		goto a
	}
	bW = m.G1
	S = 3
	s = int64(*(*uint32)(unsafe.Add(a, uint32(bW+463216+R<<(uint(S)%32)))))
	aR = (aQ + -1) & 1073741823
	aS = aR + 1
	aT = aS & S
	if uint32(aR) < uint32(S) {
		a0 = l0
		bG = 0
		goto F
	}
	j = l0
	bB = 0
	aU = aS & 2147483644
G:
	b9 = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	bC = s*b9 + bB
	*(*uint32)(unsafe.Add(a, uint32(j))) = uint32(bC)
	aV = j + 4
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(aV))))
	B = 32
	bD = s*ca + int64(uint64(bC)>>(uint(B)%64))
	*(*uint32)(unsafe.Add(a, uint32(aV))) = uint32(bD)
	aW = j + 8
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(aW))))
	bE = s*cb + int64(uint64(bD)>>(uint(B)%64))
	*(*uint32)(unsafe.Add(a, uint32(aW))) = uint32(bE)
	aX = j + 12
	cc = int64(*(*uint32)(unsafe.Add(a, uint32(aX))))
	bF = s*cc + int64(uint64(bE)>>(uint(B)%64))
	*(*uint32)(unsafe.Add(a, uint32(aX))) = uint32(bF)
	V = int64(uint64(bF) >> (uint(B) % 64))
	aY = j + 16
	aZ = aU + -4
	if aZ != 0 {
		j = aY
		bB = V
		aU = aZ
		goto G
	}
	if aT == 0 {
		W = V
		goto H
	}
	a0 = aY
	bG = V
F:
	y = a0
	bH = bG
	a1 = aT
I:
	cd = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	bI = s*cd + bH
	*(*uint32)(unsafe.Add(a, uint32(y))) = uint32(bI)
	bJ = int64(uint64(bI) >> 32)
	a2 = a1 + -1
	if a2 != 0 {
		y = y + 4
		bH = bJ
		a1 = a2
		goto I
	}
	W = bJ
H:
	if base.B2i32(W == 0) == 0 {
		goto J
	}
	k = 1
	goto a
K:
	R = Q
	goto h
c:
	Q = az + -13
	if 12 < uint32(Q) {
		az = Q
		goto z
	}
	goto K
E:
	*(*int32)(unsafe.Add(a, uint32(l0+aO<<2))) = base.I32_wrap_i64(U)
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+500)))
	bV = bU + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+500)) = uint16(bV)
	goto c
J:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+500)))
	if !(uint32(a3) <= 124) {
		k = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+a3<<2))) = base.I32_wrap_i64(W)
	a4 = 1
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+500)))
	bY = bX + a4
	*(*uint16)(unsafe.Add(a, uint32(l0)+500)) = uint16(bY)
	k = a4
	goto a
}
