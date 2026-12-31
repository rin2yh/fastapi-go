//go:build !arm64 && !amd64

package p99

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p98"
	"unsafe"
)

func Fn497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bV, b, o, bW, O, P, an, Q, ao, R, ap, S, aq, T, ar, U int32
	var as, V, bX, bY, at, bZ, au, b0, av, W, aw, b1, p, ax, X, ay int32
	var b2, az, b3, aA, Y, aB, b4, aC, b5, aD, Z, aE, b6, aF, b7, aG int32
	var aa, b8, q, b9, ca, cb, r, aH, aI, c, s, aJ, aK, t, aL, aM int32
	var aN, u, aO, aP, aQ, aR, v, aS, aT, aU, aV, aW, w, aX, ab, ac int32
	var ad, ae, af, ag, aY, cc, aZ, cd, a0, ah, ce, x, a1, ai, cf, a2 int32
	var cg, a3, aj, ch, a4, ci, a5, ak, cj, a6, ck, a7, f, g, h, i int32
	var j, a8, y, al, a9, cl, ba, bb, z, cm, k, cn, bc, bd, be, co int32
	var cp, cq, A, bf, bg, B, bh, bi, C, bj, bk, D, bl, bm, E, bn int32
	var bo, bp, cr, bq, br, bs, bt, d, bu, bv, bw, bx, by, bz, cs, F int32
	var ct, cu, bA, cv, G, bB, bC, l, bD, bE, bF, bG, bH, bI, e, H int32
	var bJ, bK, I, bL, bM, J, bN, bO, K, bP, bQ, L, bR, bS, N, bT int32
	var bU, n int32
	var am, cw, cx, cy int64
	_, _, _, _ = cb, cm, cn, cq
	bV = m.G0
	b = bV - 128
	m.G0 = b
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	o = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	cw = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cy
	if l3 == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto e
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
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 24136
	cn = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto H
	}
	bc = k + 7696
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	if l2 < 1 {
		goto J
	}
	bd = 6
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	if l2 < 1 {
		goto L
	}
	be = k + 29060
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, k+106516, b)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if E == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	bp = m.G1
	Fn277(m, bp+24132, 766, bp+2009)
	a = m.M
	n = 0
c:
	m.G0 = b + 128
	return n
a:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bJ {
		goto k
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bK
	if bK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bL {
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bM
	if bM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		goto m
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bO
	if bO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bP {
		goto n
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	if bQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == 0 {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bR {
		goto o
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bS
	if bS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if N == 0 {
		n = e
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		n = e
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		n = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	n = e
	goto c
x:
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	e = bI
	goto a
p:
	bD = m.G1
	Fn277(m, bD+24132, 766, bD+2009)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		e = 0
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	bG = 0
	if bF != 0 {
		e = bG
		goto a
	}
	bH = l
	bI = bG
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = al
	bu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bu {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bu + 1
N:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = g
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bv + 1
O:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = f
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bw + 1
P:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = h
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bx + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = i
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = by + 1
R:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bz + 1
S:
	cs = m.G2
	F = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[7])))
	cu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[8])))
	bA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[9])))
	cv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[10])))
	G = Fn467(m, ct, cs+30, cu, d, bA, bA, cv)
	a = m.M
	if G == 0 {
		l = d
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		e = G
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC == 0 {
		bH = d
		bI = G
		goto x
	}
	e = G
	goto a
z:
	cr = *(*int32)(unsafe.Add(a, uint32(y)+152))
	bq = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, y, 0)
	a = m.M
	if bq != 0 {
		d = bq
		goto y
	}
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		l = br
		goto p
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	l = bt
	goto p
d:
	a8 = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[5])))
	al = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[6])))
	if a9 < 1 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if cl != 120 {
		goto z
	}
	ba = m.G1
	bb = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[6]))) = bb
	z = *(*int32)(unsafe.Add(a, uint32(ba+906420+bb<<2)+3088))
	base.MemoryFill(m, z, int32(0), int32(120))
	cm = m.Env.PyObject_Init(m, z, y)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	d = z
	goto y
q:
	c = 0
	switch l2 + -1 {
	case 0:
		ab = c
		ac = c
		ad = c
		ae = c
		af = c
		goto A
	case 1:
		aT = c
		aU = c
		aV = c
		aW = c
		goto B
	case 2:
		aP = c
		aQ = c
		aR = c
		goto C
	case 3:
		aM = c
		aN = c
		goto D
	case 4:
		aK = c
		goto E
	case 5:
		goto T
	default:
		goto G
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
r:
	V = 0
	bX = m.G1
	bY = Fn411(m, l3, l1+l2<<2, b+64, V, b+96, l2, O, bX+24136, V)
	a = m.M
	if bY < V {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if at != 0 {
		W = at
		goto U
	}
	bZ = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < au {
		goto V
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = au + 1
V:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	W = av
U:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aw != 0 {
		X = aw
		goto W
	}
	b1 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[4])))
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	X = p
W:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay != 0 {
		Y = ay
		goto Y
	}
	b2 = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < az {
		goto Z
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = az + 1
Z:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	Y = aA
Y:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB != 0 {
		Z = aB
		goto aa
	}
	b4 = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aC {
		goto ab
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = aC + 1
ab:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	Z = aD
aa:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aE != 0 {
		aa = aE
		goto ac
	}
	b6 = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aF {
		goto ad
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = aF + 1
ad:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	aa = aG
ac:
	if l2 != 0 {
		f = X
		g = W
		h = Y
		i = Z
		j = aa
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b8 != 0 {
		f = X
		g = W
		h = Y
		i = Z
		j = aa
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 24136
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107136
	b9 = m.G16
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, q+106516, b+32)
	a = m.M
	goto e
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	goto r
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	goto s
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	goto u
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	goto v
F:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	goto w
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aY {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aY + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	if ac != 0 {
		ah = ac
		goto al
	}
	cc = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aZ {
		goto am
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = aZ + 1
am:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	ah = a0
al:
	if ab != 0 {
		ai = ab
		goto an
	}
	ce = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[4])))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a1 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	ai = x
an:
	if ad != 0 {
		aj = ad
		goto ap
	}
	cf = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < a2 {
		goto aq
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = a2 + 1
aq:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	aj = a3
ap:
	if ae != 0 {
		ak = ae
		goto ar
	}
	ch = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < a4 {
		goto as
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = a4 + 1
as:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	ak = a5
ar:
	if af != 0 {
		f = ai
		g = ah
		h = aj
		i = ak
		j = af
		goto d
	}
	cj = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < a6 {
		goto at
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = a6 + 1
at:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	f = ai
	g = ah
	h = aj
	i = ak
	j = a7
	goto d
B:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aX + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	ab = aW
	ac = w
	ad = aV
	ae = aU
	af = aT
	goto A
C:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	aT = aP
	aU = aQ
	aV = aR
	aW = v
	goto B
D:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aO + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	aP = aM
	aQ = aN
	aR = u
	goto C
E:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aL + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	aM = aK
	aN = t
	goto D
T:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	aK = s
	goto E
H:
	bc = k + 8377
	goto I
J:
	bd = 1
	goto K
L:
	be = k + 107136
	goto M
}
func Fn2017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ce, b, aa, cf, x, ab, K, ac, L, ad, cg, ch, N, ae, O, af int32
	var y, ci, cj, ck, cl, cm, ag, P, Q, ah, cn, ai, aj, R, q, r int32
	var co, cp, cq, cr, ak, cs, al, S, c, ct, am, cu, cv, g, an, ao int32
	var cw, cx, z, ap, T, aq, ar, as, at, au, av, cy, cz, aw, cA, cB int32
	var ax, ay, az, aA, cC, aB, cD, aC, cE, cF, h, aD, aE, aF, cG, cH int32
	var A, aG, U, aH, aI, aJ, aK, aL, cI, aM, cJ, aN, cK, cL, i, aO int32
	var aP, aQ, cM, cN, e, aR, V, aS, aT, aU, cO, aV, cP, aW, cQ, cR int32
	var j, aX, aY, aZ, cS, cT, B, a0, W, a1, a2, a3, a4, a5, cU, a6 int32
	var cV, a7, cW, cX, k, a8, a9, ba, cY, cZ, C, bb, X, bc, bd, be int32
	var bf, bg, bh, l, bi, bj, c0, c1, f, bk, Y, bl, bm, bn, c2, c3 int32
	var c4, c5, bo, bp, bq, br, c6, bs, c7, bt, c8, c9, d, bu, bv, da int32
	var db, bw, dc, bx, dd, de, df, by, dg, s, dh, di, D, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, dj, dk, E, bI, bJ, n, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, Z, bV, bW, bX, bY, bZ, b0, t, b1 int32
	var u, b2, b3, p, b4, o, F, b5, b6, G, b7, b8, v, H, dl, dm int32
	var dn, I, b9, ca, J, cb, cc, cd, w int32
	var do int64
	_, _ = ck, dn
	ce = m.G0
	b = ce - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aa = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cf
	do = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = do
	if l3 == 0 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto f
	}
	if x == 0 {
		goto s
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto t
	case 2:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 57227
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 29060
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, y+106516, b)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		goto j
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	cd = m.G1
	Fn1914(m, cd+57194, 102, cd+2217)
	a = m.M
	w = 0
h:
	m.G0 = b + 80
	return w
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b9 {
		goto g
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ca
	if ca != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 57227
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 29060
	dl = m.G16
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, H+106516, b+32)
	a = m.M
	goto f
M:
	v = q + 2
	goto d
N:
	v = q + 3
	goto d
i:
	cs = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[13])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if am == 0 {
		goto O
	}
	cu = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	g = cu
P:
	an = 104
	if g == 0 {
		p = an
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	z = m.Env.PyObject_VectorcallMethod(m, cx, b+56, int32(-2147483646), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto k
	}
	T = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		ar = T
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq
R:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if z == 0 {
		p = an
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	av = 105
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[15])))
	aw = m.Env.PySequence_Contains(m, S, cz)
	a = m.M
	if aw < 0 {
		p = av
		goto a
	}
	if aw != 0 {
		goto v
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[16])))
	ax = m.Env.PySequence_Contains(m, S, cB)
	a = m.M
	if ax < 0 {
		p = av
		goto a
	}
	if ax != 0 {
		goto v
	}
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		o = ay
		goto e
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	o = aA
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b5 {
		goto l
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b6
	if b6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		w = o
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		w = o
		goto h
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		w = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	w = o
	goto h
w:
	ag = (2 - l2) & 3
	if ag == 0 {
		R = l2
		goto S
	}
	P = l2
	Q = b + 72 + l2<<2
	ah = ag
T:
	cn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cn == 0 {
		v = P
		goto d
	}
	ai = P + 1
	aj = ah + -1
	if aj != 0 {
		P = ai
		Q = Q + 4
		ah = aj
		goto T
	}
	R = ai
S:
	if uint32(l2+1) < 3 {
		goto i
	}
	q = R
	r = b + 72 + R<<2
U:
	co = *(*int32)(unsafe.Add(a, uint32(r)))
	if co == 0 {
		v = q
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cp != 0 {
		goto V
	}
	v = q + 1
	goto d
J:
	cl = m.G1
	cm = Fn2001(m, l3, ab, b+56, b+72, l2, x, cl+57227)
	a = m.M
	if cm < 0 {
		goto f
	}
	goto w
s:
	if l2 != 2 {
		goto L
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto i
t:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	cg = m.G1
	ch = Fn2001(m, l3, ab, b+56, b+72, l2, x, cg+57227)
	a = m.M
	if ch < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto w
K:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto t
V:
	cq = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cq == 0 {
		goto M
	}
	cr = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cr == 0 {
		goto N
	}
	ak = q + 4
	if ak != 2 {
		q = ak
		r = r + 16
		goto U
	}
	goto i
O:
	cv = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	g = cv
	goto P
a:
	b4 = m.G1
	Fn1914(m, b4+57194, p, b4+2217)
	a = m.M
	o = 0
	goto e
v:
	cC = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[13])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aC == 0 {
		goto aa
	}
	cE = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, aB)
	a = m.M
	h = cE
ab:
	aD = 110
	if h == 0 {
		p = aD
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aE + 1
ac:
	aF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	A = m.Env.PyObject_VectorcallMethod(m, cH, b+56, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto m
	}
	U = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		aI = U
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH
ad:
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if A == 0 {
		p = aD
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	cI = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[13])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aN == 0 {
		goto ae
	}
	cK = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, aM)
	a = m.M
	i = cK
af:
	aO = 111
	if i == 0 {
		p = aO
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP + 1
ag:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	e = m.Env.PyObject_VectorcallMethod(m, cN, b+56, int32(-2147483647), aQ)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto n
	}
	V = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		aT = V
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS
ah:
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if e == 0 {
		p = aO
		goto a
	}
	cO = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[13])))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if aW == 0 {
		goto ai
	}
	cQ = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, aV)
	a = m.M
	j = cQ
aj:
	aX = 112
	if j == 0 {
		n = aX
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aY + 1
ak:
	aZ = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	B = m.Env.PyObject_VectorcallMethod(m, cT, b+56, int32(-2147483646), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto o
	}
	W = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		a2 = W
		goto al
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto o
	}
	a2 = a1
al:
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if B == 0 {
		n = aX
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	cU = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[13])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if a7 == 0 {
		goto am
	}
	cW = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	k = cW
an:
	a8 = 113
	if k == 0 {
		n = a8
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a9 + 1
ao:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	C = m.Env.PyObject_VectorcallMethod(m, cZ, b+56, int32(-2147483647), ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto p
	}
	X = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		bd = X
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc
ap:
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if C == 0 {
		n = a8
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bf {
		goto z
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	if bg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	bh = 119
	l = Fn2018(m, e, -1, 1)
	a = m.M
	if l == 0 {
		n = bh
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bi + 1
aq:
	bj = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	f = m.Env.PyObject_VectorcallMethod(m, c1, b+56, int32(-2147483646), int32(0))
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto q
	}
	Y = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		bm = Y
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl
ar:
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bn
	if bn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if f == 0 {
		n = bh
		goto b
	}
	c2 = m.G26
	if f == c2 {
		goto A
	}
	c3 = m.G14
	if f == c3 {
		goto A
	}
	c4 = m.G5
	if f != c4 {
		goto as
	}
A:
	c5 = m.G26
	bp = base.B2i32(f == c5)
at:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto B
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if bp != 0 {
		goto r
	}
	c6 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[13])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bt == 0 {
		goto au
	}
	c8 = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, c, bs)
	a = m.M
	d = c8
av:
	bu = 120
	if d == 0 {
		n = bu
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bv + 1
aw:
	da = *(*int32)(unsafe.Add(a, uint32(e)+4))
	db = m.G11
	if da != db {
		goto ax
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bw <= dc>>1 {
		goto ay
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bx
	dd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	de = *(*int32)(unsafe.Add(a, uint32(dd+bx<<2)))
	by = de
az:
	s = by
aA:
	if s == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	D = m.Env.PyObject_VectorcallMethod(m, di, b+56, int32(-2147483646), int32(0))
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto C
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	bB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bB {
		goto D
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bC
	if bC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto E
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	if D == 0 {
		n = bu
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bF {
		goto r
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	E = m.Env.PyObject_VectorcallMethod(m, dk, b+56, int32(-2147483646), int32(0))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto F
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if E != 0 {
		goto aD
	}
	n = 121
b:
	bK = m.G1
	Fn1914(m, bK+57194, n, bK+2217)
	a = m.M
aE:
	u = 0
G:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		o = u
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		o = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = u
	goto e
aa:
	cF = m.Env.PyObject_GetAttr(m, c, aB)
	a = m.M
	h = cF
	goto ab
ae:
	cL = m.Env.PyObject_GetAttr(m, c, aM)
	a = m.M
	i = cL
	goto af
ai:
	cR = m.Env.PyObject_GetAttr(m, c, aV)
	a = m.M
	j = cR
	goto aj
c:
	b1 = m.G1
	Fn1914(m, b1+57194, t, b1+2217)
	a = m.M
	goto aE
H:
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	t = bZ
	goto c
aB:
	bT = 120
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		t = bT
		goto c
	}
	Z = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		bW = Z
		goto aF
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		t = bT
		goto c
	}
	bW = bV
aF:
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	bY = 120
	if bX != 0 {
		t = bY
		goto c
	}
	bZ = bY
	b0 = d
	goto H
aG:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		t = 119
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	bS = 119
	if bR == 0 {
		bZ = bS
		b0 = f
		goto H
	}
	t = bS
	goto c
aD:
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bL {
		goto I
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bM
	if bM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	bN = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < bO {
		u = bN
		goto G
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO + 1
	u = bP
	goto G
am:
	cX = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	k = cX
	goto an
as:
	bo = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bo < 0 {
		goto aG
	}
	bp = bo
	goto at
au:
	c9 = m.Env.PyObject_GetAttr(m, c, bs)
	a = m.M
	d = c9
	goto av
ax:
	dg = Fn2009(m, e)
	a = m.M
	s = dg
	goto aA
ay:
	df = Fn2008(m, e)
	a = m.M
	by = df
	goto az
}
func Fn2034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, bJ, c, bK, L, N, W, bL, bM, t, B, bN, bO, bP, C, X int32
	var b, bQ, Y, bR, Z, bS, D, bT, bU, bV, aa, ab, bW, g, bX, bY int32
	var bZ, b0, ac, ad, ae, af, ag, E, ah, b1, b2, ai, aj, ak, b3, al int32
	var b4, am, b5, b6, k, b7, u, an, b8, b9, ao, ap, aq, ar, as, at int32
	var au, d, ca, av, cb, aw, cc, cd, h, O, ce, cf, cg, ch, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, ci, aG, cj, aH, ck, cl, i, aI, aJ int32
	var cm, cn, f, aK, P, aL, aM, aN, co, y, cp, cq, Q, cr, cs, ct int32
	var aO, o, cu, cv, cw, cx, cy, R, aP, aQ, cz, z, aR, aS, aT, aU int32
	var cA, cB, F, aV, aW, aX, aY, cC, aZ, cD, a0, cE, cF, j, cG, cH int32
	var cI, cJ, a1, a2, a3, a4, cK, a5, cL, a6, cM, cN, r, a7, l, G int32
	var a8, a9, cO, cP, H, ba, S, bb, bc, bd, be, bf, cQ, bg, cR, bh int32
	var cS, cT, e, cU, cV, bi, I, bj, cW, cX, cY, cZ, J, bk, bl, bm int32
	var bn, c0, bo, c1, bp, c2, c3, bq, c4, br, c5, bs, c6, c7, bt, bu int32
	var bv, bw, bx, by, n, bz, s, p, v, bA, bB, bC, T, w, x, bD int32
	var bE, U, bF, q, K, bG, bH, bI, A int32
	var c8 int64
	_, _ = bP, bV
	V = 0
	bJ = m.G0
	c = bJ - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = V
	bK = m.G1
	c8 = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = c8
	if l3 == V {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto c
	}
	if L == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 72349
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D + 107136
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, D+106516, c)
	a = m.M
c:
	bI = m.G1
	Fn1914(m, bI+72321, 197, bI+2217)
	a = m.M
	A = 0
f:
	m.G0 = c + 64
	return A
r:
	if g != 0 {
		goto T
	}
	U = 198
s:
	bF = m.G1
	Fn1914(m, bF+72321, U, bF+2217)
	a = m.M
	q = 0
d:
	K = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if K == 0 {
		A = q
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		A = q
		goto f
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		A = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	A = q
	goto f
U:
	bW = m.Env.PyObject_GetAttr(m, b, Y)
	a = m.M
	g = bW
	goto r
V:
	if t == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
k:
	bQ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[24])))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if Z == 0 {
		goto U
	}
	bS = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, b, Y)
	a = m.M
	g = bS
	goto r
p:
	if l2 != 1 {
		goto S
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = C
	b = C
	goto k
q:
	bL = m.G1
	bM = Fn2001(m, l3, l1+l2<<2, c+56, c+52, l2, L, bL+72349)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bM < 0 {
		goto V
	}
	if l2 != 0 {
		b = t
		goto k
	}
	if t != 0 {
		b = t
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B + 72349
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = B + 107136
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, B+106516, c+32)
	a = m.M
	goto c
R:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < W {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = W + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = N
	goto q
T:
	bX = m.G26
	if g == bX {
		goto t
	}
	bY = m.G14
	if g == bY {
		goto t
	}
	bZ = m.G5
	if g != bZ {
		goto Y
	}
t:
	b0 = m.G26
	ae = base.B2i32(g == b0)
Z:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto u
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if ae == 0 {
		goto aa
	}
	if 1073741823 < E {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 1
ab:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ah
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	ai = m.Env.PyObject_VectorcallMethod(m, b2, c+56, int32(-2147483647), ah)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		goto v
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
v:
	if ai != 0 {
		d = ai
		goto w
	}
	U = 199
	goto s
g:
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bD {
		q = x
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		q = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = x
	goto d
b:
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		goto x
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bB
	if bB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	bC = m.G1
	Fn1914(m, bC+72321, v, bC+2217)
	a = m.M
	T = 0
	if s == T {
		q = T
		goto d
	}
	w = s
	x = T
	goto g
Y:
	ac = 0
	ad = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ac <= ad {
		ae = ad
		goto Z
	}
	s = ac
	p = g
	v = 198
	goto b
y:
	w = d
	x = 0
	goto g
a:
	bz = m.G1
	Fn1914(m, bz+72321, n, bz+2217)
	a = m.M
	goto y
z:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto A
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if aD == 0 {
		goto e
	}
	ci = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[28])))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aH == 0 {
		goto ac
	}
	ck = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, b, aG)
	a = m.M
	i = ck
ad:
	if i == 0 {
		n = O
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aI + 1
ae:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aJ
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	f = m.Env.PyObject_VectorcallMethod(m, cn, c+56, int32(-2147483647), aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto l
	}
	P = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		aM = P
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL
af:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if f == 0 {
		n = O
		goto a
	}
	co = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[30])))
	cp = m.G5
	if y != cp {
		goto ag
	}
	cq = m.G5
	if f != cq {
		goto h
	}
	z = 1
i:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if z == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
ah:
	aU = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	F = m.Env.PyObject_VectorcallMethod(m, cB, c+56, int32(-2147483646), int32(0))
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto C
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	if F != 0 {
		goto ai
	}
	n = 203
	goto a
D:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ay {
		goto E
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	if az != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
E:
	if k == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aC = m.G1
	Fn1914(m, aC+72321, 201, aC+2217)
	a = m.M
	q = 0
	goto d
w:
	ca = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[28])))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aw == 0 {
		goto aj
	}
	cc = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, b, av)
	a = m.M
	h = cc
ak:
	O = 202
	if h == 0 {
		n = O
		goto a
	}
	ce = m.G26
	if h == ce {
		goto F
	}
	cf = m.G14
	if h == cf {
		goto F
	}
	cg = m.G5
	if h != cg {
		goto al
	}
F:
	ch = m.G26
	aD = base.B2i32(h == ch)
	goto z
aa:
	if 1073741823 < E {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 1
am:
	b3 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[25])))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if am == 0 {
		goto an
	}
	b5 = m.T0[am].(func(*base.Module, int32, int32) int32)(m, b, al)
	a = m.M
	k = b5
ao:
	if k == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	b7 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[26])))
	if u == 0 {
		goto D
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = an + 1
ap:
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[27])))
	ao = m.Env.PyObject_VectorcallMethod(m, b9, c+56, int32(-2147483647), u)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		goto G
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
G:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto H
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto I
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	if ao != 0 {
		d = ao
		goto w
	}
	U = 201
	goto s
an:
	b6 = m.Env.PyObject_GetAttr(m, b, al)
	a = m.M
	k = b6
	goto ao
aj:
	cd = m.Env.PyObject_GetAttr(m, b, av)
	a = m.M
	h = cd
	goto ak
al:
	ax = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= ax {
		aD = ax
		goto z
	}
	s = d
	p = h
	v = 202
	goto b
e:
	cC = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[33])))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a0 == 0 {
		goto aq
	}
	cE = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, b, aZ)
	a = m.M
	j = cE
ar:
	if j != 0 {
		goto as
	}
	n = 204
	goto a
ac:
	cl = m.Env.PyObject_GetAttr(m, b, aG)
	a = m.M
	i = cl
	goto ad
at:
	cz = m.Env.PyUnicode_Equal(m, f, y)
	a = m.M
	z = base.B2i32(cz != 0)
	goto i
h:
	aO = 202
	o = m.Env.PyObject_RichCompare(m, f, y, int32(2))
	a = m.M
	if o == 0 {
		s = d
		p = f
		v = aO
		goto b
	}
	cu = m.G26
	if o == cu {
		goto J
	}
	cv = m.G14
	if o == cv {
		goto J
	}
	cw = m.G5
	if o != cw {
		goto au
	}
J:
	cx = m.G26
	R = base.B2i32(o == cx)
av:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto K
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	if R < 0 {
		s = d
		p = f
		v = aO
		goto b
	}
	z = R
	goto i
ag:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cr = m.G25
	if Q == cr {
		goto h
	}
	cs = m.G27
	if Q != cs {
		goto aw
	}
	if f != y {
		goto h
	}
	z = 1
	goto i
aw:
	ct = m.G33
	if Q != ct {
		goto h
	}
	if f != y {
		goto at
	}
	z = 1
	goto i
au:
	cy = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	R = cy
	goto av
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
aq:
	cF = m.Env.PyObject_GetAttr(m, b, aZ)
	a = m.M
	j = cF
	goto ar
as:
	cG = m.G26
	if j == cG {
		goto L
	}
	cH = m.G14
	if j == cH {
		goto L
	}
	cI = m.G5
	if j != cI {
		goto ax
	}
L:
	cJ = m.G26
	a2 = base.B2i32(j == cJ)
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto M
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	if a2 == 0 {
		goto n
	}
	cK = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[33])))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if a6 == 0 {
		goto az
	}
	cM = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, b, a5)
	a = m.M
	r = cM
aA:
	a7 = 205
	if r == 0 {
		n = a7
		goto a
	}
	l = Fn2018(m, r, -1, 1)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if l == 0 {
		goto aB
	}
	if 1073741823 < G {
		goto N
	}
	a8 = G + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a8
	if a8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a9 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l
	H = m.Env.PyObject_VectorcallMethod(m, cP, c+56, int32(-2147483646), int32(0))
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto o
	}
	S = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		bc = S
		goto aD
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb
aD:
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if H == 0 {
		n = a7
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		goto n
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	cQ = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[33])))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if bh == 0 {
		goto aE
	}
	cS = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, b, bg)
	a = m.M
	e = cS
aF:
	if e != 0 {
		goto aG
	}
	n = 206
	goto a
ax:
	a1 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= a1 {
		a2 = a1
		goto ay
	}
	s = d
	p = j
	v = 204
	goto b
aB:
	if 1073741823 < G {
		goto O
	}
	bx = G + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bx
	if bx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	by = m.G1
	Fn1914(m, by+72321, 205, by+2217)
	a = m.M
	goto y
az:
	cN = m.Env.PyObject_GetAttr(m, b, a5)
	a = m.M
	r = cN
	goto aA
aE:
	cT = m.Env.PyObject_GetAttr(m, b, bg)
	a = m.M
	e = cT
	goto aF
aG:
	cU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cV = m.G11
	if cU != cV {
		goto aH
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bi <= I {
		goto P
	}
	if I <= bi>>1 {
		goto P
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bj + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I + 1
	cW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(cW+I<<2))) = d
j:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto Q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	c0 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[28])))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(c1)+76))
	if bp == 0 {
		goto aJ
	}
	c2 = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, b, bo, d)
	a = m.M
	bq = c2
aK:
	if 0 <= bq {
		goto aL
	}
	n = 207
	goto a
aH:
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	J = m.Env.PyObject_VectorcallMethod(m, cZ, c+56, int32(-2147483646), int32(0))
	a = m.M
	if J != 0 {
		goto aM
	}
	s = d
	p = e
	v = 206
	goto b
P:
	cX = m.Env.PyList_Append(m, e, d)
	a = m.M
	if 0 <= cX {
		goto j
	}
	s = d
	p = e
	v = 206
	goto b
aM:
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto j
aJ:
	c3 = m.Env.PyObject_SetAttr(m, b, bo, d)
	a = m.M
	bq = c3
	goto aK
aL:
	c4 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[36])))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(c5)+76))
	if bs == 0 {
		goto aN
	}
	c6 = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, b, br, d)
	a = m.M
	bt = c6
aO:
	if 0 <= bt {
		goto aP
	}
	n = 208
	goto a
aN:
	c7 = m.Env.PyObject_SetAttr(m, b, br, d)
	a = m.M
	bt = c7
	goto aO
aP:
	bu = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < bv {
		w = d
		x = bu
		goto g
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = bv + 1
	w = d
	x = bw
	goto g
}
func Fn2756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c2, b, a3, c3, W, a4, aI, a5, aJ, a6, aK, c4, c5, aL, a7, aM int32
	var a8, X, c6, c7, c8, aN, c9, da, a9, aO, aP, ba, db, bb, bc, aQ int32
	var E, F, dc, dd, de, df, bd, k, Y, G, be, dg, dh, Z, bf, bg int32
	var bh, bi, l, di, bj, dj, bk, dk, dl, h, bl, aR, bm, dm, dn, bn int32
	var bo, bp, bq, br, aa, bs, do, bt, dp, aS, ab, ac, ad, bu, ae, c int32
	var I, bv, f, g, o, dq, dr, bw, ds, aT, bx, aU, by, bz, aV, aW int32
	var bA, bB, dt, du, dv, aX, bC, bD, dw, bE, dx, bF, dy, dz, bG, bH int32
	var bI, bJ, d, J, bK, dA, dB, bL, bM, af, bN, dC, bO, aY, bP, bQ int32
	var K, dD, dE, dF, dG, bR, bS, bT, dH, dI, dJ, ag, bU, aZ, bV, bW int32
	var a0, bX, L, N, bY, bZ, j, b0, b1, dK, a1, u, O, dL, dM, b2 int32
	var b3, b4, b5, b6, e, i, b7, b8, b9, ca, cb, cc, dN, dO, H, cd int32
	var ce, cf, cg, ch, n, ci, cj, ck, ah, cl, dP, dQ, cm, cn, co, cp int32
	var cq, cr, cs, ct, dR, cu, cv, dS, dT, dU, p, q, r, s, t, a2 int32
	var cw, cx, ai, aj, ak, al, am, cy, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, cz, cA, v, w, x, y, z, A, cB, cC int32
	var cD, cE, cF, cG, P, Q, R, cH, aB, B, C, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, S, aC, D, cR, cS, aD, cT, cU, aE, cV, cW, T int32
	var aF, dV, dW, dX, aG, cX, cY, aH, cZ, c0, c1, U, V int32
	var dY int64
	_, _, _, _, _ = c8, dG, dJ, dU, dX
	c2 = m.G0
	b = c2 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	a3 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c3
	dY = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dY
	if l3 == 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto c
	}
	if W == 0 {
		goto w
	}
	a4 = l1 + l2<<2
	switch l2 {
	case 0:
		goto T
	case 1:
		goto x
	case 2:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X + 92433
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X + 29060
	c6 = m.G16
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, X+106516, b+48)
	a = m.M
d:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aH == 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c0
	if c0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
k:
	c1 = m.G1
	Fn2591(m, c1+92411, 451, c1+2886)
	a = m.M
	U = 0
	V = b
e:
	m.G0 = V + 128
	return U
c:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG == 0 {
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cX {
		goto d
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cY
	if cY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF + 92433
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF + 29060
	dV = m.G16
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, aF+106516, b+80)
	a = m.M
	goto c
W:
	T = E + 2
	goto b
X:
	T = E + 3
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
	if Y == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 2
y:
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	Z = m.Env.PyObject_VectorcallMethod(m, dh, b+104, int32(-2147483647), be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto z
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if Z != 0 {
		goto Y
	}
	cO = 456
	cP = k
Z:
	cQ = m.G1
	Fn2591(m, cQ+92411, cO, cQ+2886)
	a = m.M
	S = 0
	aC = cP
	D = b
aa:
	cR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cR {
		goto A
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cS
	if cS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
A:
	aD = *(*int32)(unsafe.Add(a, uint32(D)+120))
	if aD == 0 {
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cT {
		goto l
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cU
	if cU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
l:
	aE = *(*int32)(unsafe.Add(a, uint32(D)+124))
	if aE == 0 {
		U = S
		V = D
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cV {
		U = S
		V = D
		goto e
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cW
	if cW != 0 {
		U = S
		V = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	U = S
	V = D
	goto e
B:
	a9 = (2 - l2) & 3
	if a9 == 0 {
		aQ = l2
		goto ab
	}
	aO = l2
	aP = b + 120 + l2<<2
	ba = a9
ac:
	db = *(*int32)(unsafe.Add(a, uint32(aP)))
	if db == 0 {
		T = aO
		goto b
	}
	bb = aO + 1
	bc = ba + -1
	if bc != 0 {
		aO = bb
		aP = aP + 4
		ba = bc
		goto ac
	}
	aQ = bb
ab:
	if uint32(l2+1) < 3 {
		goto f
	}
	E = aQ
	F = b + 120 + aQ<<2
ad:
	dc = *(*int32)(unsafe.Add(a, uint32(F)))
	if dc == 0 {
		T = E
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if dd != 0 {
		goto ae
	}
	T = E + 1
	goto b
T:
	aN = 0
	c9 = m.G1
	da = Fn2694(m, l3, a4, b+104, aN, b+120, l2, W, c9+92433, aN)
	a = m.M
	if da < aN {
		goto c
	}
	goto B
w:
	if l2 != 2 {
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < a7 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = a7 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < a8 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = a8 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aM
	goto f
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a6 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a6 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aJ
	aK = 0
	c4 = m.G1
	c5 = Fn2694(m, l3, a4, b+104, aK, b+120, l2, W, c4+92433, aK)
	a = m.M
	if c5 < aK {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto B
U:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a5 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a5 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	goto x
ae:
	de = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if de == 0 {
		goto W
	}
	df = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if df == 0 {
		goto X
	}
	bd = E + 4
	if bd != 2 {
		E = bd
		F = F + 16
		goto ad
	}
	goto f
Y:
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto C
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	l = m.Env.PyList_New(m, int32(0))
	a = m.M
	if l == 0 {
		cO = 457
		cP = Z
		goto Z
	}
	di = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[40])))
	dj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bk == 0 {
		goto aj
	}
	dk = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, G, bj)
	a = m.M
	h = dk
ak:
	if h != 0 {
		goto al
	}
	bl = m.G1
	Fn2591(m, bl+92411, 458, bl+2886)
	a = m.M
	aR = 0
	aB = aR
	B = aR
	C = aR
m:
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto D
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if B == 0 {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cK {
		goto n
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cL
	if cL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if C == 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	S = aB
	aC = Z
	D = b
	goto aa
aj:
	dl = m.Env.PyObject_GetAttr(m, G, bj)
	a = m.M
	h = dl
	goto ak
al:
	bm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dm = m.G11
	if bm == dm {
		goto am
	}
	dn = m.G13
	if bm != dn {
		goto an
	}
am:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if bn <= 1073741823 {
		goto ao
	}
	ae = 0
	c = h
	I = 0
p:
	bv = 0
	f = bv
	g = bv
	o = ae
g:
	if I != 0 {
		goto ap
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dr = m.G11
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dq != dr {
		goto aq
	}
	if bw <= o {
		goto h
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(ds+o<<2)))
	bx = *(*int32)(unsafe.Add(a, uint32(aT)))
	if bx < 1073741824 {
		bz = bx
		aV = aT
		goto E
	}
	aW = aT
F:
	d = aW
	J = o + 1
ar:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dA = m.G13
	if bK == dA {
		goto as
	}
	dB = m.G11
	if bK != dB {
		goto at
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bL != 2 {
		K = bL
		goto G
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bN {
		bO = bM
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bN + 1
	dC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bO = dC
au:
	aY = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if bP <= 1073741823 {
		bW = af
		a0 = aY
		bX = bP
		goto H
	}
	L = af
	N = aY
I:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		e = L
		i = N
		goto i
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ == 0 {
		b4 = L
		b5 = d
		b6 = N
		goto J
	}
	e = L
	i = N
i:
	if f == 0 {
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto q
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b9 {
		goto r
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cb + 1
av:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	H = m.Env.PyObject_VectorcallMethod(m, dO, b+104, int32(-2147483647), cc)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto K
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if H != 0 {
		goto aw
	}
	cq = 459
ax:
	ai = e
	aj = i
	ak = cq
	al = c
	am = 0
s:
	cy = 0
	an = cy
	ao = ai
	ap = cy
	aq = aj
	ar = ak
	as = al
	at = am
L:
	if as == 0 {
		v = an
		w = ao
		x = ap
		y = aq
		z = ar
		A = at
		goto t
	}
	au = an
	av = ao
	aw = ap
	ax = aq
	ay = ar
	az = as
	aA = at
ay:
	cz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cz {
		v = au
		w = av
		x = aw
		y = ax
		z = ay
		A = aA
		goto t
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cA
	if cA != 0 {
		v = au
		w = av
		x = aw
		y = ax
		z = ay
		A = aA
		goto t
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	v = au
	w = av
	x = aw
	y = ax
	z = ay
	A = aA
t:
	if v == 0 {
		goto u
	}
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cB {
		goto u
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cC
	if cC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if x == 0 {
		goto v
	}
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto v
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	if cE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if A == 0 {
		P = w
		Q = y
		R = z
		goto j
	}
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cF {
		P = w
		Q = y
		R = z
		goto j
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cG
	if cG != 0 {
		P = w
		Q = y
		R = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	P = w
	Q = y
	R = z
j:
	cH = m.G1
	Fn2591(m, cH+92411, R, cH+2886)
	a = m.M
	aB = 0
	B = P
	C = Q
	goto m
a:
	a2 = 0
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		ai = p
		aj = r
		ak = s
		al = t
		am = a2
		goto s
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		ai = p
		aj = r
		ak = s
		al = t
		am = a2
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ai = p
	aj = r
	ak = s
	al = t
	am = a2
	goto s
M:
	if 1073741823 < aS {
		ae = ab
		c = ac
		I = ad
		goto p
	}
	bu = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		ae = ab
		c = ac
		I = ad
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ae = ab
	c = ac
	I = ad
	goto p
an:
	bq = 458
	br = 0
	aa = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aa != 0 {
		goto az
	}
	bs = 0
	p = br
	q = h
	r = bs
	s = bq
	t = bs
	goto a
ao:
	bo = bn + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	bp = 0
	aS = bo
	ab = bp
	ac = h
	ad = bp
	goto M
az:
	do = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(do)+112))
	if bt == 0 {
		p = br
		q = h
		r = 0
		s = bq
		t = aa
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	aS = dp
	ab = -1
	ac = aa
	ad = bt
	goto M
N:
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto O
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ct
	if ct != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	dR = Fn2729(m)
	a = m.M
	if dR != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cr
	cu = m.G1
	if u != 0 {
		goto aB
	}
	cv = 29060
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cu + cv
	dS = m.G34
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, cu+55638, b+32)
	a = m.M
aA:
	an = u
	ao = f
	ap = 0
	aq = g
	ar = 458
	as = c
	at = 0
	goto L
aD:
	p = e
	q = co
	r = i
	s = cp
	t = c
	goto a
h:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto P
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	dw = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[40])))
	dx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dx)+76))
	if bF == 0 {
		goto aE
	}
	dy = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, G, bE, l)
	a = m.M
	bG = dy
aF:
	if 0 <= bG {
		goto aG
	}
	P = f
	Q = g
	R = 461
	goto j
ap:
	bA = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bA != 0 {
		d = bA
		J = o
		goto ar
	}
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto h
	}
	dt = m.G15
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = Fn2615(m, bB, du)
	a = m.M
	if dv != 0 {
		goto aH
	}
	aX = 0
	au = aX
	av = f
	aw = aX
	ax = g
	ay = 458
	az = c
	aA = aX
	goto ay
E:
	*(*int32)(unsafe.Add(a, uint32(aV))) = bz + 1
	aW = aV
	goto F
aq:
	if bw <= o {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+16+o<<2)))
	by = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < by {
		aW = aU
		goto F
	}
	bz = by
	aV = aU
	goto E
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aE:
	dz = m.Env.PyObject_SetAttr(m, G, bE, l)
	a = m.M
	bG = dz
	goto aF
aG:
	bH = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < bI {
		aB = bH
		B = f
		C = g
		goto m
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI + 1
	aB = bJ
	B = f
	C = g
	goto m
J:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	e = b4
	i = b6
	goto i
at:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aI
	}
	p = f
	q = d
	r = g
	s = 458
	t = c
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(a0))) = bX + 1
	L = bW
	N = a0
	goto I
aJ:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bU {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bU + 1
aK:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741824 <= bV {
		L = ag
		N = aZ
		goto I
	}
	bW = ag
	a0 = aZ
	bX = bV
	goto H
G:
	if K < 3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dD = m.G1
	dE = m.G34
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, dD+106600, b)
	a = m.M
	p = f
	q = d
	r = g
	s = 458
	t = c
	goto a
as:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bQ == 2 {
		goto aJ
	}
	K = bQ
	goto G
aL:
	bR = 458
	if K < 0 {
		p = f
		q = d
		r = g
		s = bR
		t = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	bS = m.G1
	if K == 1 {
		goto aM
	}
	bT = 29060
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS + bT
	dH = m.G34
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, bS+55638, b+16)
	a = m.M
	p = f
	q = d
	r = g
	s = bR
	t = c
	goto a
aM:
	bT = 107136
	goto aN
aI:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto Q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	dK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(dK)+112))
	u = m.T0[a1].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if u == 0 {
		cr = 0
		goto N
	}
	O = m.T0[a1].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if O == 0 {
		cr = 1
		goto N
	}
	dL = m.T0[a1].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	dM = Fn2728(m, dL, 2)
	a = m.M
	if !(0 <= dM) {
		an = u
		ao = f
		ap = O
		aq = g
		ar = 458
		as = c
		at = j
		goto L
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b2 {
		e = u
		i = O
		goto i
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b3
	if b3 != 0 {
		e = u
		i = O
		goto i
	}
	b4 = u
	b5 = j
	b6 = O
	goto J
aw:
	cf = Fn2746(m, H, Z)
	a = m.M
	if 0 <= cf {
		goto aO
	}
	co = H
	cp = 459
aP:
	goto aD
aO:
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cg {
		goto R
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ch
	if ch != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	if cf == 0 {
		f = e
		g = i
		o = J
		goto g
	}
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n == 0 {
		cq = 460
		goto ax
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ci + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = e
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cj + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = i
	ck = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ck <= ah {
		goto S
	}
	if ah <= ck>>1 {
		goto S
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cl {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cl + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ah + 1
	dP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(dP+ah<<2))) = n
aT:
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cm {
		f = e
		g = i
		o = J
		goto g
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cn
	if cn != 0 {
		f = e
		g = i
		o = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = e
	g = i
	o = J
	goto g
S:
	dQ = m.Env.PyList_Append(m, l, n)
	a = m.M
	if dQ != -1 {
		goto aT
	}
	co = n
	cp = 460
	goto aP
aB:
	cv = 107136
	goto aC
}
func Fn2765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, dh, b, a3, aC, aD, a4, aE, a5, aF, a6, aG, di, dj, a7, dk int32
	var a8, dl, a9, V, dm, aH, dn, W, ba, aI, aJ, bb, aK, bc, do, bd int32
	var dp, be, F, dq, bf, bg, dr, ds, dt, q, j, X, B, aL, du, dv int32
	var C, bh, bi, bj, bk, dw, bl, dx, bm, dy, dz, h, bn, dA, dB, bo int32
	var bp, bq, br, bs, Y, bt, dC, bu, dD, aM, Z, aa, ab, bv, ac, c int32
	var G, bw, f, r, g, dE, dF, bx, dG, aN, by, aO, bz, bA, aP, aQ int32
	var bB, bC, dH, dI, dJ, aR, bD, bE, bF, d, bG, bH, dK, dL, bI, bJ int32
	var ad, bK, dM, bL, aS, bM, bN, H, dN, dO, dP, dQ, bO, bP, bQ, dR int32
	var dS, dT, ae, bR, aT, bS, bT, aU, bU, I, J, bV, bW, i, bX, bY int32
	var dU, aV, p, K, dV, dW, bZ, b0, b1, b2, b3, e, n, b4, b5, b6 int32
	var b7, b8, b9, dX, dY, D, ca, cb, cc, cd, ce, cf, dZ, cg, d0, ch int32
	var d1, d2, k, ci, cj, d3, d4, ck, cl, cm, aW, cn, co, cp, cq, cr int32
	var aX, aY, cs, ct, cu, cv, cw, cx, d5, cy, cz, d6, d7, d8, o, s int32
	var t, u, v, cA, cB, cC, cD, cE, cF, cG, cH, L, N, O, P, Q int32
	var R, S, af, ag, ah, ai, aj, ak, al, cI, cJ, w, am, x, an, ao int32
	var y, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, aZ, a0 int32
	var a1, a2, ap, aq, ar, as, at, cX, cY, E, l, z, A, cZ, c0, c1 int32
	var c2, au, c3, c4, av, c5, c6, aw, c7, c8, c9, ax, d9, ea, eb, ay int32
	var da, db, az, dc, dd, aA, de, df, dg, T, U int32
	var ec, ed int64
	_, _, _, _, _, _ = dq, dt, dQ, dT, d8, eb
	aB = 0
	dh = m.G0
	b = dh - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	a3 = m.G1
	ec = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ed
	if l3 == aB {
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto g
	}
	if aC == 0 {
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
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 13387
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 29060
	dq = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Z
	}
	bf = F + 7696
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	if l2 < 2 {
		goto ab
	}
	bg = 3
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	dr = m.G16
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, F+106516, b)
	a = m.M
c:
	az = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if az == 0 {
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dc {
		goto h
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dd
	if dd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aA == 0 {
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < de {
		goto i
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = df
	if df != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
i:
	dg = m.G1
	Fn2591(m, dg+13287, 506, dg+2886)
	a = m.M
	T = b
	U = 0
d:
	m.G0 = T + 144
	return U
g:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ay == 0 {
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < da {
		goto c
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = db
	if db != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax + 13387
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax + 29060
	d9 = m.G16
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, ax+106516, b+80)
	a = m.M
	goto g
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	if X == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 2
B:
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	C = m.Env.PyObject_VectorcallMethod(m, dv, b+112, int32(-2147483647), aL)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto C
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if C != 0 {
		goto ad
	}
	cQ = j
	cR = 512
ae:
	cS = aL
	cT = cQ
	cU = cR
	cV = 0
af:
	cW = m.G1
	Fn2591(m, cW+13287, cU, cW+2886)
	a = m.M
	aZ = cS
	a0 = cT
	a1 = 0
	a2 = cV
ag:
	if aZ == 0 {
		E = a0
		l = b
		z = a1
		A = a2
		goto j
	}
	ap = aZ
	aq = a0
	ar = b
	as = a1
	at = a2
ah:
	cX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cX {
		E = aq
		l = ar
		z = as
		A = at
		goto j
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cY
	if cY != 0 {
		E = aq
		l = ar
		z = as
		A = at
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	E = aq
	l = ar
	z = as
	A = at
j:
	if A == 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c0
	if c0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	c1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	au = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if au == 0 {
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c3 {
		goto l
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c4
	if c4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(l)+132))
	if av == 0 {
		goto m
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c5 {
		goto m
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c6
	if c6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(l)+136))
	if aw == 0 {
		T = l
		U = z
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c7 {
		T = l
		U = z
		goto d
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c8
	if c8 != 0 {
		T = l
		U = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	T = l
	U = z
	goto d
w:
	switch l2 + -2 {
	case 0:
		aI = aB
		goto E
	case 1:
		goto ai
	default:
		goto Y
	}
x:
	aG = 0
	di = m.G1
	dj = Fn2694(m, l3, l1+l2<<2, b+112, aG, b+128, l2, aC, di+13387, aG)
	a = m.M
	if dj < aG {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a7 != 0 {
		V = a7
		goto aj
	}
	dk = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < a8 {
		goto ak
	}
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(dl))) = a8 + 1
ak:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a9
	V = a9
aj:
	if 1 < uint32(l2) {
		q = V
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if dm == 0 {
		c9 = l2
		goto A
	}
	aH = l2 + 1
	if aH == 2 {
		q = V
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b+128+aH<<2)))
	if dn == 0 {
		c9 = aH
		goto A
	}
	q = V
	goto b
y:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a6 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a6 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	goto x
z:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a5 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a5 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	goto y
X:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a4 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aD
	goto z
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bb {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bb + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bc {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bc + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aK
	if aI != 0 {
		q = aI
		goto b
	}
	do = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < bd {
		goto aq
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = bd + 1
aq:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = be
	q = be
	goto b
ai:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ba {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ba + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = W
	aI = W
	goto E
Z:
	bf = F + 8377
	goto aa
ab:
	bg = 2
	goto ac
ad:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	dw = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[40])))
	dx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bm == 0 {
		goto as
	}
	dy = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, B, bl)
	a = m.M
	h = dy
at:
	if h != 0 {
		goto au
	}
	cQ = C
	cR = 513
	goto ae
as:
	dz = m.Env.PyObject_GetAttr(m, B, bl)
	a = m.M
	h = dz
	goto at
au:
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dA = m.G11
	if bn == dA {
		goto av
	}
	dB = m.G13
	if bn != dB {
		goto aw
	}
av:
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if bo <= 1073741823 {
		goto ax
	}
	ac = 0
	c = h
	G = 0
n:
	bw = 0
	f = bw
	r = ac
	g = bw
ay:
	if G != 0 {
		goto az
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = m.G11
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dE != dF {
		goto aA
	}
	if bx <= r {
		goto e
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(dG+r<<2)))
	by = *(*int32)(unsafe.Add(a, uint32(aN)))
	if by < 1073741824 {
		bA = by
		aP = aN
		goto G
	}
	aQ = aN
H:
	d = aQ
	bG = r + 1
aB:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dK = m.G13
	if bH == dK {
		goto aC
	}
	dL = m.G11
	if bH != dL {
		goto aD
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bI != 2 {
		H = bI
		goto I
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bK {
		bL = bJ
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bK + 1
	dM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bL = dM
aE:
	aS = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if bM <= 1073741823 {
		bT = ad
		aU = aS
		bU = bM
		goto J
	}
	I = ad
	J = aS
K:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		e = I
		n = J
		goto f
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW == 0 {
		b1 = I
		b2 = d
		b3 = J
		goto L
	}
	e = I
	n = J
f:
	if f == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b8 + 1
aF:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	D = m.Env.PyObject_VectorcallMethod(m, dY, b+112, int32(-2147483647), b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto M
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	cc = 0
	if D != 0 {
		goto aG
	}
	aX = 514
	aY = cc
N:
	cs = 0
	L = cs
	N = aX
	O = c
	P = cs
	Q = e
	R = n
	S = aY
q:
	if O == 0 {
		w = L
		am = N
		x = P
		an = Q
		ao = R
		y = S
		goto r
	}
	af = L
	ag = N
	ah = O
	ai = P
	aj = Q
	ak = R
	al = S
aH:
	cI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cI {
		w = af
		am = ag
		x = ai
		an = aj
		ao = ak
		y = al
		goto r
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cJ
	if cJ != 0 {
		w = af
		am = ag
		x = ai
		an = aj
		ao = ak
		y = al
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	w = af
	am = ag
	x = ai
	an = aj
	ao = ak
	y = al
r:
	if w == 0 {
		goto s
	}
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cK {
		goto s
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cL
	if cL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if x == 0 {
		goto t
	}
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cM {
		goto t
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	if cN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if y == 0 {
		goto u
	}
	cO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cO {
		goto u
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cP
	if cP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	cS = an
	cT = C
	cU = am
	cV = ao
	goto af
O:
	L = cC
	N = cD
	O = cE
	P = cF
	Q = cG
	R = cH
	S = 0
	goto q
a:
	cA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cA {
		goto P
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cB
	if cB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	cC = 0
	cD = s
	cE = t
	cF = 0
	cG = u
	cH = v
	goto O
Q:
	if 1073741823 < aM {
		ac = Z
		c = aa
		G = ab
		goto n
	}
	bv = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		ac = Z
		c = aa
		G = ab
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ac = Z
	c = aa
	G = ab
	goto n
aw:
	br = 513
	bs = 0
	Y = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if Y != 0 {
		goto aI
	}
	bt = 0
	o = h
	s = br
	t = bt
	u = bs
	v = bt
	goto a
ax:
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	bq = 0
	aM = bp
	Z = bq
	aa = h
	ab = bq
	goto Q
aI:
	dC = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dC)+112))
	if bu == 0 {
		o = h
		s = br
		t = Y
		u = bs
		v = 0
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = dD
	Z = -1
	aa = Y
	ab = bu
	goto Q
R:
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto S
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	cw = 0
	cx = 513
	d5 = Fn2729(m)
	a = m.M
	if d5 != 0 {
		cC = p
		cD = cx
		cE = c
		cF = cw
		cG = f
		cH = g
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	cy = m.G1
	if p != 0 {
		goto aJ
	}
	cz = 29060
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy + cz
	d6 = m.G34
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, cy+55638, b+64)
	a = m.M
	L = p
	N = cx
	O = c
	P = cw
	Q = f
	R = g
	S = 0
	goto q
aL:
	dZ = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[43])))
	d0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if ch == 0 {
		goto aM
	}
	d1 = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, B, cg)
	a = m.M
	k = d1
aN:
	ci = 515
	if k == 0 {
		aX = ci
		aY = cc
		goto N
	}
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cj {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cj + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	ck = 0
	cl = m.Env.PyObject_VectorcallMethod(m, d4, b+112, int32(-2147483645), ck)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto v
	}
	aW = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		co = aW
		goto aP
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cn {
		goto v
	}
	co = cn
aP:
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if cl == 0 {
		aX = ci
		aY = ck
		goto N
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto T
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	ap = e
	aq = C
	ar = b
	as = cl
	at = n
	goto ah
e:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto U
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bF + 1
aQ:
	aZ = f
	a0 = C
	a1 = q
	a2 = g
	goto ag
az:
	bB = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bB != 0 {
		d = bB
		bG = r
		goto aB
	}
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto e
	}
	dH = m.G15
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = Fn2615(m, bC, dI)
	a = m.M
	if dJ != 0 {
		goto aR
	}
	aR = 0
	af = aR
	ag = 513
	ah = c
	ai = aR
	aj = f
	ak = g
	al = aR
	goto aH
G:
	*(*int32)(unsafe.Add(a, uint32(aP))) = bA + 1
	aQ = aP
	goto H
aA:
	if bx <= r {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+16+r<<2)))
	bz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bz {
		aQ = aO
		goto H
	}
	bA = bz
	aP = aO
	goto G
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
L:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	e = b1
	n = b3
	goto f
aD:
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i != 0 {
		goto aS
	}
	o = d
	s = 513
	t = c
	u = f
	v = g
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(aU))) = bU + 1
	I = bT
	J = aU
	goto K
aT:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bR {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bR + 1
aU:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741824 <= bS {
		I = ae
		J = aT
		goto K
	}
	bT = ae
	aU = aT
	bU = bS
	goto J
I:
	if H < 3 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dN = m.G1
	dO = m.G34
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, dN+106600, b+32)
	a = m.M
	o = d
	s = 513
	t = c
	u = f
	v = g
	goto a
aC:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bN == 2 {
		goto aT
	}
	H = bN
	goto I
aV:
	bO = 513
	if H < 0 {
		o = d
		s = bO
		t = c
		u = f
		v = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	bP = m.G1
	if H == 1 {
		goto aW
	}
	bQ = 29060
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP + bQ
	dR = m.G34
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, bP+55638, b+48)
	a = m.M
	o = d
	s = bO
	t = c
	u = f
	v = g
	goto a
aW:
	bQ = 107136
	goto aX
aS:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto V
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	dU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(dU)+112))
	p = m.T0[aV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if p == 0 {
		ct = 0
		goto R
	}
	K = m.T0[aV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if K == 0 {
		ct = 1
		goto R
	}
	dV = m.T0[aV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	dW = Fn2728(m, dV, 2)
	a = m.M
	if !(0 <= dW) {
		L = p
		N = 513
		O = c
		P = K
		Q = f
		R = g
		S = i
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		e = p
		n = K
		goto f
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		e = p
		n = K
		goto f
	}
	b1 = p
	b2 = i
	b3 = K
	goto L
aG:
	cd = Fn2716(m, D, C)
	a = m.M
	if !(0 <= cd) {
		o = D
		s = 514
		t = c
		u = e
		v = n
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ce {
		goto W
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cf
	if cf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	if cd == 0 {
		f = e
		r = bG
		g = n
		goto ay
	}
	goto aL
aM:
	d2 = m.Env.PyObject_GetAttr(m, B, cg)
	a = m.M
	k = d2
	goto aN
aJ:
	cz = 107136
	goto aK
}
func Fn2899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c5 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[46])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 64873
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 29060
	cB = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Z
	}
	aD = y + 7696
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	if l2 < 2 {
		goto ab
	}
	aE = 3
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	cC = m.G16
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, y+106516, b)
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
	Fn2841(m, cr+64388, 95, cr+2281)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 64873
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 29060
	c2 = m.G16
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, Q+106516, b+32)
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
	cF = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[47])))
	af = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[48])))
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
	cL = m.G32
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
	cM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cN
	v = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[51])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[52])))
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
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[53])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[54])))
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
	Fn2841(m, cb+64388, l, cb+2281)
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
	cu = Fn2888(m, l3, l1+l2<<2, b+80, Z, b+64, l2, V, ct+64873, Z)
	a = m.M
	if cu < Z {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av != 0 {
		E = av
		goto aq
	}
	cv = m.G14
	aw = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aw {
		goto ar
	}
	cw = m.G14
	*(*int32)(unsafe.Add(a, uint32(cw))) = aw + 1
ar:
	ax = m.G14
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
	cz = m.G14
	aB = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aB {
		goto ax
	}
	cA = m.G14
	*(*int32)(unsafe.Add(a, uint32(cA))) = aB + 1
ax:
	aC = m.G14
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
	aD = y + 8377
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
	cH = m.G20
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, aI, cI)
	a = m.M
	if cJ == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	aJ = Fn2847(m, af)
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
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[54])))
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
func Fn4317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, cm, b, cn, aa, ab, aw, co, cp, s, R, cq, cr, cs, S, ax int32
	var e, ay, ct, ac, cu, F, az, T, cv, cw, cx, aA, aB, aC, cy, cz int32
	var cA, aD, h, cB, aE, cC, aF, cD, cE, i, aG, aH, aI, cF, cG, ad int32
	var ae, aJ, aK, aL, aM, G, aN, v, aO, cH, af, aP, aQ, aR, aS, cI int32
	var aT, cJ, ag, cK, H, aU, aV, cL, cM, cN, cO, cP, aW, j, cQ, cR int32
	var ah, ai, aX, aY, aZ, a0, w, a1, I, a2, a3, k, a4, a5, a6, a7 int32
	var aj, cS, cT, a8, cU, a9, cV, ba, cW, ak, cX, J, bb, bc, cY, cZ int32
	var c0, bd, be, f, c1, bf, c2, bg, c3, c4, l, U, bh, c5, c6, al int32
	var am, bi, bj, bk, bl, K, x, bm, bn, V, bo, bp, bq, br, bs, bt int32
	var c, bu, c7, bv, c8, bw, c9, da, y, db, dc, an, bx, by, bz, bA int32
	var dd, bB, de, ao, df, L, bC, bD, dg, dh, di, dj, dk, bE, bF, bG int32
	var bH, g, dl, bI, dm, bJ, dn, do, z, dp, dq, dr, ap, aq, bK, bL int32
	var bM, bN, bO, N, A, bP, d, bQ, bR, bS, bT, bU, bV, ds, bW, dt int32
	var bX, du, bY, dv, dw, bZ, dx, b0, dy, dz, n, dA, b1, b2, b3, ar int32
	var W, b4, as, b5, X, b6, b7, b8, O, P, B, Y, b9, ca, cb, cc int32
	var cd, at, au, o, p, q, ce, C, D, E, cf, cg, t, u, ch, ci int32
	var r, Z, cj, ck, cl, Q int32
	var dB int64
	_, _ = cs, cx
	av = 0
	cm = m.G0
	b = cm - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	cn = m.G1
	dB = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	if l3 == av {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 66078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 107136
	cv = m.G16
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, T+106516, b)
	a = m.M
b:
	cl = m.G1
	Fn4167(m, cl+66035, 90, cl+843)
	a = m.M
	Q = 0
d:
	m.G0 = b + 64
	return Q
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z == 0 {
		Q = r
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cj {
		Q = r
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck
	if ck != 0 {
		Q = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	Q = r
	goto d
e:
	if t == 0 {
		r = u
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		r = u
		goto c
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		r = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	r = u
	goto c
f:
	cf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cf {
		t = C
		u = E
		goto e
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cg
	if cg != 0 {
		t = C
		u = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = C
	u = E
	goto e
a:
	ce = m.G1
	Fn4167(m, ce+66035, q, ce+843)
	a = m.M
	C = o
	D = p
	E = 0
	goto f
i:
	o = 0
	p = at
	q = au
	goto a
v:
	at = cd
	au = 93
	goto i
g:
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto w
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	cb = m.G1
	Fn4167(m, cb+66035, Y, cb+843)
	a = m.M
	cc = 0
	if P != 0 {
		C = O
		D = P
		E = cc
		goto f
	}
	t = O
	u = cc
	goto e
x:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	b8 = 98
	if n == 0 {
		o = d
		p = c
		q = b8
		goto a
	}
	O = d
	P = c
	B = n
	Y = b8
	goto g
j:
	C = X
	D = c
	E = X
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(as))) = b5 + 1
	X = as
	goto j
A:
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b4 {
		X = W
		goto j
	}
	as = W
	b5 = b4
	goto z
k:
	dl = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[59])))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bJ == 0 {
		goto X
	}
	dn = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, e, bI)
	a = m.M
	z = dn
Y:
	dp = m.G5
	if z != 0 {
		goto Z
	}
	O = dp
	P = c
	B = g
	Y = 98
	goto g
aa:
	if 1073741823 < U {
		goto B
	}
	bF = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	bG = m.G1
	Fn4167(m, bG+66035, 94, bG+843)
	a = m.M
	bH = 0
	C = bH
	D = k
	E = bH
	goto f
h:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bu + 1
ab:
	c7 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[60])))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if bw == 0 {
		goto ac
	}
	c9 = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, e, bv)
	a = m.M
	y = c9
ad:
	if y != 0 {
		goto ae
	}
	O = 0
	P = c
	B = c
	Y = 96
	goto g
l:
	c1 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[61])))
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if bg == 0 {
		goto af
	}
	c3 = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, f, bf)
	a = m.M
	l = c3
ag:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		goto aa
	}
	if 1073741823 < U {
		goto C
	}
	bh = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c6 = m.G32
	if c5 == c6 {
		goto ah
	}
	K = l
	x = 0
	bm = b + 60
	bn = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	V = Fn4163(m, K, bm, bn)
	a = m.M
	if x == 0 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if V != 0 {
		goto aj
	}
	at = k
	au = 94
	goto i
n:
	be = m.G1
	Fn4167(m, be+66035, 91, be+843)
	a = m.M
	r = 0
	goto c
o:
	cB = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[58])))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aF == 0 {
		goto ak
	}
	cD = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, h, aE)
	a = m.M
	i = cD
al:
	if i != 0 {
		goto am
	}
	aG = 0
	O = aG
	P = aG
	B = h
	Y = 91
	goto g
an:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto ao
	}
	cy = m.G20
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aC, cz)
	a = m.M
	if cA == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aD = Fn4170(m, ac)
	a = m.M
	if aD == 0 {
		goto n
	}
	h = aD
	goto o
ap:
	if s == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
p:
	ay = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[56])))
	ac = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[57])))
	cu = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, ct, ac, cu)
	a = m.M
	if F == 0 {
		goto an
	}
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < az {
		h = F
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = az + 1
	h = F
	goto o
t:
	if l2 != 1 {
		goto W
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ax {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ax + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	e = S
	goto p
u:
	co = m.G1
	cp = Fn4296(m, l3, l1+l2<<2, b+56, b+52, l2, aa, co+66078)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cp < 0 {
		goto ap
	}
	if l2 != 0 {
		e = s
		goto p
	}
	if s != 0 {
		e = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 66078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 107136
	cq = m.G16
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, R+106516, b+32)
	a = m.M
	goto b
V:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	goto u
ak:
	cE = m.Env.PyObject_GetAttr(m, h, aE)
	a = m.M
	i = cE
	goto al
am:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto E
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cG = m.G32
	if cF == cG {
		goto as
	}
	G = i
	aN = b + 60
	v = 0
	aO = -2147483647
at:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	af = Fn4163(m, G, aN, aO)
	a = m.M
	if v == 0 {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto q
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		goto F
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aS
	if aS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if af == 0 {
		goto n
	}
	cI = m.G5
	if af != cI {
		c = af
		goto h
	}
	aT = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[56])))
	ag = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[62])))
	cK = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ag, cK)
	a = m.M
	if H == 0 {
		goto au
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		j = H
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aU + 1
	j = H
G:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cR = m.G32
	if cQ == cR {
		goto av
	}
	w = 0
	a1 = b + 60
	I = j
	a2 = -2147483648
aw:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	k = Fn4163(m, I, a1, a2)
	a = m.M
	if w == a3 {
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		goto r
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		goto H
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	aj = 0
	cS = m.G5
	if k != 0 {
		goto ax
	}
	o = aj
	p = cS
	q = 93
	goto a
as:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aJ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aJ + 1
ay:
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
az:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto I
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	G = ad
	aN = b + 56
	v = ae
	aO = 2
	goto at
au:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto aA
	}
	cL = m.G20
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.G5
	cO = m.Env.PyErr_GivenExceptionMatches(m, aV, cM)
	a = m.M
	if cO == 0 {
		cd = cN
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	cP = m.G5
	aW = Fn4170(m, ag)
	a = m.M
	if aW == 0 {
		cd = cP
		goto v
	}
	j = aW
	goto G
av:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aX {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aX + 1
aB:
	aY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aY {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aY + 1
aC:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto J
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	w = ai
	a1 = b + 56
	I = ah
	a2 = 1
	goto aw
ax:
	cT = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < a8 {
		goto K
	}
	cU = m.G5
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = a9
	if a9 != 0 {
		goto K
	}
	cV = m.G5
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
K:
	ba = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[56])))
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[57])))
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cW, ak, cX)
	a = m.M
	if J == 0 {
		goto aD
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		f = J
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
	f = J
	goto l
aD:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto L
	}
	cY = m.G20
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, bc, cZ)
	a = m.M
	if c0 != 0 {
		goto aE
	}
	o = aj
	p = k
	q = 94
	goto a
L:
	bd = Fn4170(m, ak)
	a = m.M
	if bd != 0 {
		f = bd
		goto l
	}
	o = aj
	p = k
	q = 94
	goto a
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
af:
	c4 = m.Env.PyObject_GetAttr(m, f, bf)
	a = m.M
	l = c4
	goto ag
ah:
	al = *(*int32)(unsafe.Add(a, uint32(l)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bi {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bi + 1
aF:
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bj {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bj + 1
aG:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto M
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	K = al
	x = am
	bm = b + 56
	bn = 2
	goto ai
aj:
	bs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bs {
		c = k
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bt
	if bt != 0 {
		c = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	c = k
	goto h
ac:
	da = m.Env.PyObject_GetAttr(m, e, bv)
	a = m.M
	y = da
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	an = m.Env.PyObject_VectorcallMethod(m, dc, b+56, int32(-2147483646), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bz {
		goto O
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bA
	if bA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if an == 0 {
		at = c
		au = 96
		goto i
	}
	dd = m.G5
	if an != dd {
		W = an
		goto A
	}
	bB = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[56])))
	ao = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[63])))
	df = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, de, ao, df)
	a = m.M
	if L == 0 {
		goto aH
	}
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		g = L
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bC + 1
	g = L
	goto k
aH:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto P
	}
	dg = m.G20
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.G5
	dj = m.Env.PyErr_GivenExceptionMatches(m, bD, dh)
	a = m.M
	if dj != 0 {
		goto aI
	}
	o = di
	p = c
	q = 98
	goto a
P:
	dk = m.G5
	bE = Fn4170(m, ao)
	a = m.M
	if bE != 0 {
		g = bE
		goto k
	}
	o = dk
	p = c
	q = 98
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
X:
	do = m.Env.PyObject_GetAttr(m, e, bI)
	a = m.M
	z = do
	goto Y
Z:
	dq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dr = m.G32
	if dq == dr {
		goto aJ
	}
	bO = b + 60
	N = g
	A = 0
	bP = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	d = Fn4163(m, N, bO, bP)
	a = m.M
	if A == 0 {
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto s
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bR
	if bR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	bS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bS {
		goto Q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bT
	if bT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bU {
		goto R
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	ds = m.G5
	if d != 0 {
		goto aL
	}
	o = ds
	p = c
	q = 98
	goto a
aJ:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bK {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bK + 1
aM:
	bL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bL {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bL + 1
aN:
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		goto S
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	if bN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	bO = b + 56
	N = ap
	A = aq
	bP = 2
	goto aK
aL:
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bW + 1
aO:
	dt = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < bX {
		goto T
	}
	du = m.G5
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = bY
	if bY != 0 {
		goto T
	}
	dv = m.G5
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
T:
	dw = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[60])))
	dx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if b0 == 0 {
		goto aP
	}
	dy = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, e, bZ)
	a = m.M
	n = dy
aQ:
	if n == 0 {
		goto x
	}
	dA = m.Env.PyObject_SetItem(m, c, n, d)
	a = m.M
	if dA < 0 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		X = d
		goto j
	}
	ar = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		as = d
		b5 = ar
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	W = d
	goto A
aP:
	dz = m.Env.PyObject_GetAttr(m, e, bZ)
	a = m.M
	n = dz
	goto aQ
}
func Fn4940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dL = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[64])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab + 66939
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab + 107136
	cP = m.G16
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, ab+106516, b+16)
	a = m.M
b:
	cF = m.G1
	Fn4659(m, cF+66912, 208, cF+1823)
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
	Fn4659(m, cy+66912, i, cy+1823)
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
	cW = m.G32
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
	j = Fn4655(m, I, aP, aQ, aR)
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
	cX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[65])))
	al = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[67])))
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
	a1 = Fn4941(m, j, t)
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
	c2 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[65])))
	an = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[68])))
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
	a9 = Fn4941(m, j, u)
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
	dv = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[65])))
	as = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[69])))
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
	dA = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[65])))
	at = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[70])))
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
	dG = m.G32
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
	k = Fn4655(m, y, ad, ae, b9)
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
	dH = m.G26
	if k == dH {
		goto G
	}
	dI = m.G14
	if k == dI {
		goto G
	}
	dJ = m.G5
	if k != dJ {
		goto ag
	}
G:
	dK = m.G26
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
	cS = m.G20
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aJ, cT)
	a = m.M
	if cU == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aK = Fn4666(m, ai)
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
	cN = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[65])))
	ai = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[66])))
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
	cJ = Fn4926(m, l3, l1+l2<<2, b+80, b+76, l2, ag, cI+66939)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z + 66939
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z + 107136
	cK = m.G16
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, Z+106516, b+48)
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
	cZ = m.G20
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, aY, c0)
	a = m.M
	if c1 == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aZ = Fn4666(m, al)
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
	c7 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[65])))
	ao = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[71])))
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
	dd = m.G32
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
	e = Fn4655(m, N, bo, bp, bq)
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
	c4 = m.G20
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, a6, c5)
	a = m.M
	if c6 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	a7 = Fn4666(m, an)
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
	c9 = m.G20
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, bi, da)
	a = m.M
	if db == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bj = Fn4666(m, ao)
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
	ac = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[72])))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[73])))
	if by < 1 {
		goto P
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if dh != 28 {
		goto P
	}
	bz = m.G1
	bA = by + -1
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[73]))) = bA
	v = *(*int32)(unsafe.Add(a, uint32(bz+944628+bA<<2)+3536))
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
	dl = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[74])))
	dm = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[75])))
	dn = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[76])))
	do = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[77])))
	dp = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[78])))
	x = Fn4943(m, dl, dk+2551, dm, w, dn, do, dp)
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
	bL = Fn4944(m, ar)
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
	ds = m.G16
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, dr+38511, b)
	a = m.M
	bW = 0
	goto R
s:
	bR = 212
	bS = m.G1
	Fn4659(m, bS+36131, bR, bS+1823)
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
	dx = m.G20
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
	b0 = Fn4666(m, as)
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
	dC = m.G20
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
	b4 = Fn4666(m, at)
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
func Fn6905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cJ, c, b, cK, cL, aO, cM, cN, cO, I, aP, aQ, cP, cQ, h, aR int32
	var aS, aT, cR, cS, aU, aV, aW, aX, aY, T, aZ, cT, a0, cU, aq, U int32
	var V, W, a1, a2, ar, cV, cW, q, Q, J, s, K, cX, cY, a3, cZ int32
	var as, a4, at, a5, au, a6, av, a7, a8, c0, c1, c2, L, a9, ba, bb int32
	var bc, bd, be, d, bf, bg, X, bh, bi, bj, c3, aw, c4, R, bk, bl int32
	var c5, c6, c7, bm, r, c8, bn, c9, bo, da, db, i, bp, bq, br, bs int32
	var bt, ax, dc, dd, bu, bv, ay, bw, bx, by, Y, bz, bA, N, bB, az int32
	var de, df, O, bC, bD, dg, bE, dh, di, dj, bF, bG, P, bH, bI, dk int32
	var dl, Z, bJ, bK, bL, aa, bM, bN, bO, bP, dm, dn, aA, w, do, bQ int32
	var aB, bR, aC, bS, dp, bT, dq, x, y, ab, aD, z, dr, ds, dt, du int32
	var dv, dw, ac, bU, bV, bW, bX, bY, bZ, b0, b1, b2, dx, b3, aE, dy int32
	var b4, dz, dA, A, aF, S, e, b5, b6, aG, dB, b7, b8, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, ad, b9, dN, aH, ae, ca, f, dO int32
	var cb, aI, dP, cc, dQ, dR, B, cd, g, ce, cf, aJ, dS, cg, ch, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, af, d4, aK, ag, ci, p int32
	var d5, d6, cj, d7, d8, ck, cl, cm, cn, co, ah, cp, cq, cr, cs, ct int32
	var aL, ai, aj, cu, cv, ak, al, am, an, C, D, E, F, G, aM, cw int32
	var cx, t, u, v, cy, j, k, l, n, o, cz, cA, cB, cC, cD, cE int32
	var cF, cG, H, d9, cH, cI, ao, aN int32
	var ea, eb, ec, ap, ed float64
	cJ = m.G0
	c = cJ - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cK {
	case 0:
		goto U
	case 1:
		goto V
	default:
		aN = 0
	}
w:
	m.G0 = c + 16
	return aN
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	aN = ao
	goto w
c:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if d9 != 0 {
		goto W
	}
	ao = 0
	goto f
a:
	if l == 0 {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto j
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cB {
		goto k
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cC
	if cC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		goto l
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if n == 0 {
		H = k
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cF {
		H = k
		goto c
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cG
	if cG != 0 {
		H = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	H = k
	goto c
b:
	cy = 0
	j = cy
	k = t
	l = u
	n = cy
	o = v
	goto a
x:
	t = 2398
	u = d
	v = 0
	goto b
d:
	aM = 0
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cw {
		j = aM
		k = D
		l = E
		n = F
		o = G
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cx
	if cx != 0 {
		j = aM
		k = D
		l = E
		n = F
		o = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	j = aM
	k = D
	l = E
	n = F
	o = G
	goto a
g:
	C = ak
	D = al
	E = am
	F = an
	G = 0
	goto d
y:
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be
	if X == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
m:
	bj = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[79])))
	aw = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[80])))
	c4 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, c3, aw, c4)
	a = m.M
	if R == 0 {
		goto X
	}
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bk {
		r = R
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bk + 1
	r = R
z:
	c8 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[81])))
	c9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if bo == 0 {
		goto Y
	}
	da = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, r, bn)
	a = m.M
	i = da
Z:
	bp = 2398
	if i != 0 {
		goto aa
	}
	bq = 0
	j = r
	k = bp
	l = d
	n = bq
	o = bq
	goto a
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
A:
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		ao = bb
		goto f
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	ao = bd
	goto f
ab:
	a7 = m.T0[J].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if a7 != 0 {
		be = a7
		d = q
		bf = Q
		bg = J
		goto y
	}
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		L = q
		goto h
	}
	c0 = m.G15
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = Fn6292(m, a8, c1)
	a = m.M
	if c2 != 0 {
		goto ac
	}
	t = 2397
	u = q
	v = 0
	goto b
B:
	cX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cY = m.G11
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if cX != cY {
		goto ad
	}
	if a3 <= K {
		L = s
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	as = *(*int32)(unsafe.Add(a, uint32(cZ+K<<2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if a4 < 1073741824 {
		au = as
		a6 = a4
		goto C
	}
	av = as
D:
	be = av
	d = s
	bf = K + 1
	bg = 0
	goto y
i:
	if J != 0 {
		goto ab
	}
	s = q
	K = Q
	goto B
V:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	if l2 == ar {
		goto ae
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = a2
	Q = cW
	J = cV
	goto i
U:
	cL = m.G5
	if l2 == cL {
		goto af
	}
	aO = 2396
	if l2 == 0 {
		H = aO
		goto c
	}
	cM = m.G1
	cN = m.G16
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	m.Env.PyErr_SetString(m, cO, cM+38801)
	a = m.M
	H = aO
	goto c
af:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aP + 1
ag:
	aQ = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	h = m.Env.PyObject_VectorcallMethod(m, cQ, c, int32(-2147483646), int32(0))
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	if h == 0 {
		H = 2397
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cR = m.G11
	if aT == cR {
		goto ah
	}
	cS = m.G13
	if aT != cS {
		goto ai
	}
ah:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if aU <= 1073741823 {
		goto aj
	}
	s = h
	K = 0
	goto B
F:
	if 1073741823 < aq {
		q = U
		Q = V
		J = W
		goto i
	}
	a1 = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		q = U
		Q = V
		J = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = U
	Q = V
	J = W
	goto i
ai:
	aX = 2397
	aY = 0
	T = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if T != 0 {
		goto ak
	}
	aZ = 0
	C = h
	D = aX
	E = aZ
	F = aY
	G = aZ
	goto d
aj:
	aV = aU + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	aW = 0
	aq = aV
	U = h
	V = aW
	W = aW
	goto F
ak:
	cT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cT)+112))
	if a0 == 0 {
		ak = h
		al = aX
		am = T
		an = aY
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = cU
	U = T
	V = -1
	W = a0
	goto F
ae:
	t = 2407
	u = a2
	v = ar
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(au))) = a6 + 1
	av = au
	goto D
ad:
	if a3 <= K {
		L = s
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(s+K<<2+16)))
	a5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a5 {
		av = at
		goto D
	}
	au = at
	a6 = a5
	goto C
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	L = q
	goto h
X:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto al
	}
	c5 = m.G20
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, bl, c6)
	a = m.M
	if c7 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	bm = Fn6258(m, aw)
	a = m.M
	if bm == 0 {
		goto x
	}
	r = bm
	goto z
Y:
	db = m.Env.PyObject_GetAttr(m, r, bn)
	a = m.M
	i = db
	goto Z
aa:
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < br {
		goto G
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bs
	if bs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bt + 1
am:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ax
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	bu = m.Env.PyObject_VectorcallMethod(m, dd, c, int32(-2147483647), ax)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto n
	}
	ay = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		bx = ay
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto n
	}
	bx = bw
an:
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if bu == 0 {
		t = bp
		u = d
		v = ax
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu
	if Y == 0 {
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bz {
		goto o
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bA
	if bA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bB + 1
ao:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	O = m.Env.PyObject_VectorcallMethod(m, df, c, int32(-2147483647), az)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto H
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
H:
	if O == 0 {
		t = 2399
		u = d
		v = az
		goto b
	}
	dg = m.G1
	bE = 0
	dh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	di = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[86])))
	dj = m.Env.PyObject_SetItem(m, dh, di, O)
	a = m.M
	if !(bE <= dj) {
		ak = O
		al = 2399
		am = d
		an = bE
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		goto I
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bG
	if bG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bH + 1
ap:
	bI = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Z = 0
	bJ = m.Env.PyObject_VectorcallMethod(m, dl, c, int32(-2147483646), Z)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bK {
		goto J
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bL
	if bL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
J:
	if bJ == 0 {
		t = 2400
		u = d
		v = Z
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	if aa == 0 {
		goto p
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bM {
		goto p
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bN
	if bN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
p:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4607182418800017408
	bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+87)))
	if dm&16 == 0 {
		goto e
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aA = dn
aq:
	w = *(*int32)(unsafe.Add(a, uint32(aA)))
	if w == 0 {
		goto ar
	}
	do = m.G5
	if w != do {
		goto as
	}
ar:
	bQ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if bQ != 0 {
		aA = bQ
		goto aq
	}
	aB = 0
	x = aB
	y = aB
	ab = bO
	aD = bP
	z = aB
at:
	dr = m.G25
	if aD != dr {
		goto au
	}
	ea = *(*float64)(unsafe.Add(a, uint32(ab)+8))
	ap = ea
K:
	if base.F64_ne(ap, float64(-1)) != 0 {
		goto L
	}
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto L
	}
	du = m.G34
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = Fn6734(m, l1, dv)
	a = m.M
	if dw == 0 {
		goto av
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bU
	if ac == bU {
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	Fn6707(m, l1, y, x, z)
	a = m.M
e:
	dx = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[89])))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if b4 == 0 {
		goto aw
	}
	dz = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, aE, b3)
	a = m.M
	A = dz
ax:
	if A != 0 {
		goto ay
	}
	t = 2408
	u = d
	v = Z
	goto b
av:
	Fn6707(m, l1, y, x, z)
	a = m.M
	t = 2404
	u = d
	v = Z
	goto b
as:
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bR + 1
az:
	aC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bS {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bS + 1
aA:
	dp = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	x = w
	y = aC
	ab = bT
	aD = dq
	z = dp
	goto at
au:
	ds = m.G27
	if aD == ds {
		eb = m.Env.PyLong_AsDouble(m, ab)
		a = m.M
		ap = eb
		goto K
	}
	ec = Fn6906(m, ab)
	a = m.M
	ap = ec
	goto K
L:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = ap
	if y == 0 {
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto r
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bY
	if bY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if x == 0 {
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bZ {
		goto s
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b0
	if b0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	if z == 0 {
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b1 {
		goto e
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b2
	if b2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
aw:
	dA = m.Env.PyObject_GetAttr(m, aE, b3)
	a = m.M
	A = dA
	goto ax
ay:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	aF = 0
	S = 2408
	e = Fn6235(m, A, c|4, -2147483648, aF)
	a = m.M
	if e == 0 {
		C = A
		D = S
		E = d
		F = 0
		G = aF
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		goto M
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b6
	if b6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dB = m.G33
	if aG != dB {
		goto aB
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b7 <= 1073741823 {
		goto aC
	}
	f = e
t:
	dO = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[90])))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if cc == 0 {
		goto aD
	}
	dQ = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, aI, cb)
	a = m.M
	B = dQ
aE:
	if B != 0 {
		goto aF
	}
	C = f
	D = S
	E = d
	F = 0
	G = aF
	goto d
N:
	if 1073741823 < aH {
		f = ae
		goto t
	}
	ca = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		f = ae
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = ae
	goto t
aB:
	dC = m.G27
	if aG != dC {
		goto aG
	}
	dD = m.G27
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+44))
	dF = m.T0[dE].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ad = dF
O:
	if ad != 0 {
		goto aH
	}
	b9 = 0
	j = b9
	k = 2408
	l = d
	n = e
	o = b9
	goto a
aC:
	b8 = b7 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	aH = b8
	ae = e
	goto N
aG:
	dG = m.G25
	if aG == dG {
		dH = m.G25
		dI = *(*int32)(unsafe.Add(a, uint32(dH)+44))
		dJ = m.T0[dI].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		ad = dJ
		goto O
	}
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[91])))
	dM = m.Env.PyObject_Format(m, e, dL)
	a = m.M
	ad = dM
	goto O
aH:
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = dN
	ae = ad
	goto N
aD:
	dR = m.Env.PyObject_GetAttr(m, aI, cb)
	a = m.M
	B = dR
	goto aE
aF:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	cd = 0
	g = Fn6235(m, B, c|4, -2147483648, cd)
	a = m.M
	if g == cd {
		ak = f
		al = S
		am = d
		an = B
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto P
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dS = m.G33
	if aJ != dS {
		goto aI
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if cg <= 1073741823 {
		goto aJ
	}
	p = g
u:
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	cj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cl = 25
	cm = 31
	cn = 2
	co = 7
	ah = Fn6750(m, c, 3, d7+d8+1, ck<<(uint(cl)%32)>>(uint(cm)%32)+int32(uint32(ck)>>(uint(cn)%32))&co|(cj<<(uint(cl)%32)>>(uint(cm)%32)+int32(uint32(cj)>>(uint(cn)%32))&co))
	a = m.M
	if ah == 0 {
		ak = f
		al = S
		am = d
		an = p
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		goto Q
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cq
	if cq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	cr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cr {
		goto R
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cs
	if cs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	ct = 0
	ed = *(*float64)(unsafe.Add(a, uint32(b)+24))
	aL = m.Env.PyFloat_FromDouble(m, ed)
	a = m.M
	if aL != 0 {
		goto aK
	}
	j = ct
	k = 2409
	l = d
	n = 0
	o = ah
	goto a
S:
	if 1073741823 < aK {
		p = ag
		goto u
	}
	ci = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ci
	if ci != 0 {
		p = ag
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	p = ag
	goto u
aI:
	dT = m.G27
	if aJ != dT {
		goto aL
	}
	dU = m.G27
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+44))
	dW = m.T0[dV].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	af = dW
T:
	if af != 0 {
		goto aM
	}
	C = f
	D = S
	E = d
	F = 0
	G = g
	goto d
aJ:
	ch = cg + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	aK = ch
	ag = g
	goto S
aL:
	dX = m.G25
	if aJ == dX {
		dY = m.G25
		dZ = *(*int32)(unsafe.Add(a, uint32(dY)+44))
		d0 = m.T0[dZ].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		af = d0
		goto T
	}
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[91])))
	d3 = m.Env.PyObject_Format(m, g, d2)
	a = m.M
	af = d3
	goto T
aM:
	d4 = *(*int32)(unsafe.Add(a, uint32(g)))
	aK = d4
	ag = af
	goto S
aK:
	ai = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ai == 0 {
		j = ct
		k = 2408
		l = d
		n = aL
		o = ah
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bf
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cu {
		goto v
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cv
	if cv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aN = ai
	goto w
W:
	cH = 0
	Fn6696(m, cH)
	a = m.M
	cI = m.G1
	Fn6255(m, cI+25655, H, cI+2714)
	a = m.M
	ao = cH
	goto f
}
func Fn7424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dt = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[95])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 107136
	cJ = m.G16
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, L+106516, b)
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
	Fn7312(m, aU+86962, 343, aU+3488)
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
	Fn7312(m, cc+86962, e, cc+3488)
	a = m.M
	v = 0
	goto k
p:
	aX = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[96])))
	aj = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[98])))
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
	cU = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[96])))
	ak = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[99])))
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
	c0 = m.G32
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
	o = Fn7310(m, z, a9, ba)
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
	cM = m.G20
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
	cH = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[96])))
	ai = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[97])))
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
	cF = m.G26
	aH = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aH {
		goto ae
	}
	cG = m.G26
	*(*int32)(unsafe.Add(a, uint32(cG))) = aH + 1
ae:
	aI = m.G26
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
	cq = Fn7418(m, l3, l1+l2<<2, b+64, b+96, l2, aa, cp+86993)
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
	cv = m.G26
	aA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aA {
		goto am
	}
	cw = m.G26
	*(*int32)(unsafe.Add(a, uint32(cw))) = aA + 1
am:
	aB = m.G26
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 107136
	cy = m.G16
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, F+106516, b+32)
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
	aW = Fn7319(m, ai)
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
	cR = m.G20
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, aZ, cS)
	a = m.M
	if cT == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	a0 = Fn7319(m, aj)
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
	cW = m.G20
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, a3, cX)
	a = m.M
	if cY == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	a4 = Fn7319(m, ak)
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
	c2 = m.G32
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
	bm = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[100])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[101])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[100])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[102])))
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
	c9 = m.G26
	if f == c9 {
		goto O
	}
	da = m.G14
	if f == da {
		goto O
	}
	db = m.G5
	if f != db {
		goto aH
	}
O:
	dc = m.G26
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
	bJ = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[103])))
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
	bL = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[104])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[105])))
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
func Fn8108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d5 = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[106])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 76493
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 107136
	cr = m.G16
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, O+106516, b)
	a = m.M
b:
	cg = m.G1
	Fn8042(m, cg+76479, 95, cg+1882)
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
	cv = m.G33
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
	aN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[109])))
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
	cL = m.G33
	if ah != cL {
		goto ag
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP <= 1073741823 {
		goto ah
	}
	q = f
f:
	r = Fn8107(m, b+92, q)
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
	Fn8042(m, cc+76479, Z, cc+1882)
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
	aF = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[107])))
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
	ck = Fn8089(m, l3, l1+l2<<2, b+64, b+60, l2, ad, cj+76493)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 76493
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 107136
	cl = m.G16
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, L+106516, b+32)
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
	cw = m.G27
	if ag != cw {
		goto an
	}
	cx = m.G27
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
	cA = m.G25
	if ag == cA {
		cB = m.G25
		cC = *(*int32)(unsafe.Add(a, uint32(cB)+44))
		cD = m.T0[cC].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		P = cD
		goto y
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[108])))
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
	cM = m.G27
	if ah != cM {
		goto ao
	}
	cN = m.G27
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
	cQ = m.G25
	if ah == cQ {
		cR = m.G25
		cS = *(*int32)(unsafe.Add(a, uint32(cR)+44))
		cT = m.T0[cS].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		Q = cT
		goto A
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[108])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[110])))
	ak = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[111])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[112])))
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
	Fn8042(m, b0+76479, 97, b0+1882)
	a = m.M
	ay = r
	goto u
ap:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto E
	}
	c0 = m.G20
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, aY, c1)
	a = m.M
	if c2 != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto D
E:
	al = Fn8044(m, ak)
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
	c8 = m.G32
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
	c9 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = da
	c = Fn8069(m, F, a9, ba)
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
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[115])))
	if dc == 0 {
		goto I
	}
	dd = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[116])))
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
	dn = m.G33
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
	bs = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[116])))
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
	dh = m.G26
	if j == dh {
		goto L
	}
	di = m.G14
	if j == di {
		goto L
	}
	dj = m.G5
	if j != dj {
		goto aH
	}
L:
	dk = m.G26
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
	dl = m.G12
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	Fn8102(m, dm, bq)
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
	do = m.G27
	if ap != do {
		goto aJ
	}
	dp = m.G27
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
	ds = m.G25
	if ap == ds {
		dt = m.G25
		du = *(*int32)(unsafe.Add(a, uint32(dt)+44))
		dv = m.T0[du].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		U = dv
		goto N
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[108])))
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
	dE = m.G11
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
	bD = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[117])))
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
	bA = Fn8109(m, k, bz)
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
	i = Fn8069(m, v, b+64|4, -2147483648)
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
	dN = m.G33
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
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[114])))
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
	D = Fn8101(m, b+64, d2+d3+1, bN<<(uint(bO)%32)>>(uint(bP)%32)+int32(uint32(bN)>>(uint(bQ)%32))&bR|(bM<<(uint(bO)%32)>>(uint(bP)%32)+int32(uint32(bM)>>(uint(bQ)%32))&bR))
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
	dO = m.G27
	if as != dO {
		goto aT
	}
	dP = m.G27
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
	dS = m.G25
	if as == dS {
		dT = m.G25
		dU = *(*int32)(unsafe.Add(a, uint32(dT)+44))
		dV = m.T0[dU].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		X = dV
		goto Y
	}
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[108])))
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
func Fn8384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8172(m, l0)
	a = m.M
	goto j
a:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dx == 0 {
		goto b
	}
	cg = m.G1
	Fn8364(m)
	a = m.M
	Fn8161(m, cg+51114, b, cg+1010)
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
	am = 218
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
	b = 227
	goto a
U:
	Fn8182(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
o:
	I = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[128])))
	ds = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[123])))
	dt = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[118])))
	du = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[129])))
	b2 = Fn8155(m, I+843604, 8, dr, d, ds, dt, du)
	a = m.M
	if b2 != 0 {
		goto S
	}
	b = 222
	goto a
d:
	ct = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[120])))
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
	v = 195
	goto c
P:
	if l2 != 0 {
		goto o
	}
	b = 220
	goto a
O:
	ck = m.G5
	if l2 == ck {
		goto Y
	}
	aq = 194
	if l2 == 0 {
		b = aq
		goto a
	}
	cl = m.G1
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetString(m, cn, cl+68209)
	a = m.M
	b = aq
	goto a
Y:
	ar = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[118])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[119])))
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
	cq = m.G20
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, at, cr)
	a = m.M
	if cs != 0 {
		goto aa
	}
	b = 195
	goto a
p:
	au = Fn8164(m, R)
	a = m.M
	if au != 0 {
		h = au
		goto d
	}
	b = 195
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
	cy = m.G32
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
	aF = Fn8154(m, x, aD, aE, U)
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
	b = 195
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
	cz = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[118])))
	V = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[119])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[121])))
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
	ao = 196
	goto m
ag:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto u
	}
	cB = m.G20
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aM, cC)
	a = m.M
	if cD != 0 {
		goto ak
	}
	b = 196
	goto a
u:
	aN = Fn8164(m, V)
	a = m.M
	if aN != 0 {
		j = aN
		goto t
	}
	b = 196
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
	cJ = m.G32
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
	aY = Fn8154(m, z, aW, aX, Y)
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
	b = 196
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
	cK = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[118])))
	Z = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[119])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[121])))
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
	cU = m.G32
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
	bg = Fn8154(m, B, be, bf, ac)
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
	b = 197
	goto a
aq:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto B
	}
	cM = m.G20
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, a5, cN)
	a = m.M
	if cO != 0 {
		goto ax
	}
	b = 197
	goto a
B:
	a6 = Fn8164(m, Z)
	a = m.M
	if a6 != 0 {
		f = a6
		goto y
	}
	b = 197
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
	bt = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[127])))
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
	dg = m.G32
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
	e = Fn8154(m, F, bA, bB, ah)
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
	b = 218
	goto a
at:
	ae = 197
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
	cY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[122])))
	cZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[123])))
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[118])))
	c1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[124])))
	bm = Fn8155(m, C+843572, 8, cY, d, cZ, c0, c1)
	a = m.M
	if bm == 0 {
		b = 200
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bm
	D = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[125])))
	c3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[123])))
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[118])))
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[126])))
	bn = Fn8155(m, D+843588, 8, c2, d, c3, c4, c5)
	a = m.M
	if bn == 0 {
		b = 207
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bn
	bo = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[118])))
	ad = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[119])))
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
	c8 = m.G20
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, bq, c9)
	a = m.M
	if da != 0 {
		goto aH
	}
	b = 218
	goto a
F:
	br = Fn8164(m, ad)
	a = m.M
	if br != 0 {
		g = br
		goto h
	}
	b = 218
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
	G = Fn8385(m, dh)
	a = m.M
	if G == 0 {
		Q = e
		an = e
		ao = 218
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[130])))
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
		b = 218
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
	bP = 219
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		ca = t
		cb = bP
		goto l
	}
	bQ = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[131])))
	dl = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[132])))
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
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	N = m.Env.PyObject_VectorcallMethod(m, do, c+4, int32(-2147483646), int32(0))
	a = m.M
	Fn8127(m, t)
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
		b = 219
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
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[134])))
	H = m.Env.PyObject_VectorcallMethod(m, dq, c+4, int32(-2147483647), ai)
	a = m.M
	Fn8127(m, O)
	a = m.M
	bW = 220
	if H == ai {
		b = bW
		goto a
	}
	bX = Fn8363(m, l0, H, c+12)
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
func Fn9410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cE = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cE
	dG = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[137])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 47439
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29060
	cO = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto V
	}
	aZ = A + 7696
W:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	if l2 < 3 {
		goto X
	}
	a0 = 4
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	cP = m.G16
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, A+106516, b)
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
	Fn9206(m, cB+47434, 334, cB+3054)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 47439
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 29060
	dD = m.G16
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, ah+106516, b+32)
	a = m.M
	goto h
b:
	cS = m.G26
	cT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cS == B {
		goto B
	}
	cV = m.G14
	if B == cV {
		goto B
	}
	cW = m.G5
	if B != cW {
		goto Z
	}
B:
	cX = m.G26
	a2 = base.B2i32(B == cX)
aa:
	a3 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[138])))
	Q = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[139])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[143])))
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
	Fn9206(m, b7+47434, ab, b7+3054)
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
	cG = Fn9357(m, l3, l1+l2<<2, b+80, b+64, l2, an, cF+47439)
	a = m.M
	if cG < 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aQ != 0 {
		z = aQ
		goto aj
	}
	cH = m.G26
	aR = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aR {
		goto ak
	}
	cI = m.G26
	*(*int32)(unsafe.Add(a, uint32(cI))) = aR + 1
ak:
	aS = m.G26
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
	cM = m.G26
	aX = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aX {
		goto at
	}
	cN = m.G26
	*(*int32)(unsafe.Add(a, uint32(cN))) = aX + 1
at:
	aY = m.G26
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
	aZ = A + 8377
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
	Fn9206(m, cg+47434, aJ, cg+3054)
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
	Fn9206(m, cf+47434, 340, cf+3054)
	a = m.M
	l = 0
	n = e
	o = c
	goto a
aw:
	dz = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[144])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[145])))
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
	dx = m.G32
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
	t = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[146])))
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
	Fn9206(m, bJ+47434, 338, bJ+3054)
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
	de = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[138])))
	az = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[141])))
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
	dk = m.G32
	if dj == dk {
		goto aH
	}
	q = 0
	x = i
	bt = b + 80 | 4
	bu = -2147483647
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cT
	dl = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	dm = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[142])))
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
	be = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[140])))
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
	c0 = m.G20
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, a5, c1)
	a = m.M
	if c2 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	a6 = Fn9213(m, Q)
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
	c7 = m.G20
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, bc, c8)
	a = m.M
	if c9 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bd = Fn9213(m, Q)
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
	dg = m.G20
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bn, dh)
	a = m.M
	if di == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bo = Fn9213(m, az)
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
	dn = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[138])))
	aC = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[139])))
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
	dp = m.G20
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
	bI = Fn9213(m, aC)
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
	Fn9206(m, cd+47434, 340, cd+3054)
	a = m.M
	l = 0
	n = e
	o = c
	goto a
}
func Fn10198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dh = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[147])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 12352
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 107136
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, L+106516, b)
	a = m.M
c:
	bX = m.G1
	Fn10030(m, bX+12327, 602, bX+1036)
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
	G = cc + 1036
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
	Fn10030(m, df+12327, H, G)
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
	av = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[148])))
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
	b1 = Fn10131(m, l3, l1+l2<<2, b+56, ab, b+52, l2, Z, b0+12352, ab)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 12352
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 107136
	b2 = m.G16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, J+106516, b+32)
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
	cd = m.G26
	if d == cd {
		goto x
	}
	ce = m.G14
	if d == ce {
		goto x
	}
	cf = m.G5
	if d != cf {
		goto V
	}
x:
	cg = m.G26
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
	cj = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[150])))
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
	i = cl + 1036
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
	i = ch + 1036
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
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[151])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[152])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[153])))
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
	i = c1 + 1036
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
	bJ = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[148])))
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
	i = de + 1036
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
	Fn10030(m, al+12327, O, P)
	a = m.M
	Fn10132(m, N, b+76, b+72, b+68)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[154])))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[155])))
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
	cS = m.G32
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
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cU
	bg = 0
	D = Fn10014(m, u, R, Q, bg)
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
	f = cV + 1036
	g = S
	goto a
ag:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cF = m.G27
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
	cu = m.G34
	if a1 == 0 {
		f = ct + 1036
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
	P = cr + 1036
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
	cw = Fn10041(m, t, o)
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
	f = cB + 1036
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
	cD = m.G23
	aj = base.B2i32(o == cD)
	goto I
ar:
	cH = m.G25
	if a7 == cH {
		di = *(*float64)(unsafe.Add(a, uint32(e)+8))
		ak = base.F64_eq(di, float64(0))
		goto H
	}
	cI = m.Env.PyObject_RichCompare(m, e, aY, int32(2))
	a = m.M
	a8 = Fn10150(m, cI)
	a = m.M
	cJ = m.G1
	if 0 <= a8 {
		ak = a8
		goto H
	}
	h = e
	i = cJ + 1036
	j = 617
	goto b
ao:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto J
	}
	cM = m.G1
	cN = m.G20
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, ba, cO)
	a = m.M
	if cP != 0 {
		goto aC
	}
	f = cM + 1036
	g = 616
	goto a
J:
	cQ = m.G1
	bb = Fn10033(m, am)
	a = m.M
	if bb != 0 {
		n = bb
		goto F
	}
	f = cQ + 1036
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
	Fn10067(m, D, ap, ap, ap)
	a = m.M
	cW = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if !(bl <= 1073741823) {
		f = cW + 1036
		g = S
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	cX = m.G1
	if bm != 0 {
		f = cX + 1036
		g = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	cY = m.G1
	f = cY + 1036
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
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[157])))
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
		i = c4 + 1036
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
func Fn10430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dq = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[159])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 11020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29060
	cv = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto R
	}
	aM = v + 7696
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	if l2 < 2 {
		goto T
	}
	aN = 3
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	cw = m.G16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, v+106516, b)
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
	Fn10311(m, cl+11000, 311, cl+2132)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab + 11020
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab + 29060
	dn = m.G16
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, ab+106516, b+48)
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
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[160])))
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
	Fn10311(m, b5+11000, n, b5+2132)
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
	co = Fn10403(m, l3, l1+l2<<2, b+96, b+72, l2, ag, cn+11020)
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
	aM = v + 8377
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
	aT = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[161])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[164])))
	g = Fn10301(m, cI)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az + 11020
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az + 14262
	dj = m.G16
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, az+106976, b+32)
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
	dh = m.G32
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
	F = Fn10303(m, E, bT, bU)
	a = m.M
	Fn10285(m, ay)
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
	Fn10342(m, F, bZ, bZ)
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
	cR = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[162])))
	ar = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[163])))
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
	cX = m.G32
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
	j = Fn10303(m, A, bm, bn)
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
	cY = m.G26
	if j == cY {
		goto G
	}
	cZ = m.G14
	if j == cZ {
		goto G
	}
	c0 = m.G5
	if j != c0 {
		goto ax
	}
G:
	c1 = m.G26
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
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[164])))
	d = Fn10301(m, c3)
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
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[165])))
	cL = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cM = m.G33
	if cL == cM {
		t = Q
		goto aA
	}
	aY = Fn10421(m, Q, cK)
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
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[166])))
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
	cQ = m.G32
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
	y = Fn10303(m, x, a5, a6)
	a = m.M
	Fn10285(m, aq)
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
	Fn10342(m, y, bb, bb)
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
	cT = m.G20
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, bg, cU)
	a = m.M
	if cV == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bh = Fn10304(m, ar)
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
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[165])))
	c6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c7 = m.G33
	if c6 == c7 {
		k = S
		goto aI
	}
	bw = Fn10421(m, S, c5)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[165])))
	da = *(*int32)(unsafe.Add(a, uint32(T)+4))
	db = m.G33
	if da == db {
		q = T
		goto aJ
	}
	bx = Fn10421(m, T, c9)
	a = m.M
	if bx == 0 {
		D = av
		goto N
	}
	q = bx
aJ:
	by = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[168])))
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
	C = Fn10422(m, b+96, 4, de+df+47, bA<<(uint(bB)%32)>>(uint(bC)%32)+int32(uint32(bA)>>(uint(bD)%32))&bE|(bz<<(uint(bB)%32)>>(uint(bC)%32)+int32(uint32(bz)>>(uint(bD)%32))&bE))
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
func Fn12052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11810(m, U)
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
	Fn12007(m)
	a = m.M
	Fn11799(m, cS+53929, j, cS+1278)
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
	bY = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[169])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[169])))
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
	cX = m.G16
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	m.Env.PyErr_SetString(m, cY, cW+38801)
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
	z = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[170])))
	if z == 0 {
		goto af
	}
	dr = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[171])))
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
	bE = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[172])))
	if bE != 0 {
		bG = bE
		goto am
	}
	bF = 0
	dC = Fn12057(m, aL+1026192)
	a = m.M
	if dC < bF {
		bH = bF
		goto an
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[172])))
	bG = dD
am:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	dE = Fn11792(m, bG, D+12, -2147483647)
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
	c4 = Fn12053(m, c3+1026212, V)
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
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[173])))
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
	by = Fn12006(m, Z, dh)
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
	bI = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[172])))
	if bI != 0 {
		bK = bI
		goto au
	}
	bJ = 0
	dG = Fn12057(m, aM+1026192)
	a = m.M
	if dG < bJ {
		bL = bJ
		goto av
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[172])))
	bK = dH
au:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	dI = Fn11792(m, bK, E+12, -2147483647)
	a = m.M
	bL = dI
av:
	m.G0 = E + 16
	k = bL
	goto e
ak:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[174])))
	dA = m.T0[z].(func(*base.Module, int32, int32) int32)(m, r, dz)
	a = m.M
	k = dA
	goto e
al:
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[174])))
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
	dW = m.G25
	if G != dW {
		goto aB
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = m.G25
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
	ex = m.G26
	if o == ex {
		goto I
	}
	ey = m.G14
	if o == ey {
		goto I
	}
	ez = m.G5
	if o != ez {
		goto aD
	}
I:
	eA = m.G26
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
	d0 = m.G27
	if G != d0 {
		goto aF
	}
	A = 1
	if d == c {
		f = A
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d1 = m.G27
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
	dY = m.G27
	if b3 != dY {
		goto f
	}
	dZ = Fn12055(m, d, c)
	a = m.M
	q = dZ
	goto d
aF:
	eb = m.G33
	if G != eb {
		goto aK
	}
	if d != c {
		goto aL
	}
	f = 1
	goto a
aG:
	d4 = m.G25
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
	d6 = m.G26
	if n == d6 {
		goto J
	}
	d7 = m.G14
	if n == d7 {
		goto J
	}
	d8 = m.G5
	if n != d8 {
		goto aQ
	}
J:
	d9 = m.G26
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
	ef = m.G42
	if G != ef {
		goto aS
	}
	J = 1
	if d == c {
		f = J
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eg = m.G42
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
	ed = m.G33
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
	eo = m.G38
	if G != eo {
		goto f
	}
	K = 1
	if d == c {
		f = K
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ep = m.G38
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
	ek = m.G38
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
	et = m.G42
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
func Fn12322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b1
	d4 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[180])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 20334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 107136
	cM = m.G16
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, K+106516, b)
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
	Fn12267(m, bS+20254, e, bS+3254)
	a = m.M
	A = f
	B = 0
	goto g
o:
	if a9 != 0 {
		goto c
	}
	cP = m.G26
	if q == cP {
		goto p
	}
	cQ = m.G14
	if q == cQ {
		goto p
	}
	cR = m.G5
	if q != cR {
		goto M
	}
p:
	cS = m.G26
	bb = base.B2i32(q == cS)
N:
	if bb == 0 {
		goto c
	}
	cT = m.G26
	if r == cT {
		goto q
	}
	cU = m.G14
	if r == cU {
		goto q
	}
	cV = m.G5
	if r != cV {
		goto O
	}
q:
	cW = m.G26
	bd = base.B2i32(r == cW)
P:
	if bd == 0 {
		goto c
	}
	cX = m.G26
	if p == cX {
		goto r
	}
	cY = m.G14
	if p == cY {
		goto r
	}
	cZ = m.G5
	if p != cZ {
		goto Q
	}
r:
	c0 = m.G26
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
	c5 = m.G26
	if s == c5 {
		goto s
	}
	c6 = m.G14
	if s == c6 {
		goto s
	}
	c7 = m.G5
	if s != c7 {
		goto S
	}
s:
	c8 = m.G26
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
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[181])))
	de = m.G5
	t = Fn12264(m, dd)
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
	Fn12267(m, a8+20254, 184, a8+3254)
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
	cI = m.G26
	if o == cI {
		goto u
	}
	cJ = m.G14
	if o == cJ {
		goto u
	}
	cK = m.G5
	if o != cK {
		goto V
	}
u:
	cL = m.G26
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
	cq = m.G14
	aS = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aS {
		goto Y
	}
	cr = m.G14
	*(*int32)(unsafe.Add(a, uint32(cr))) = aS + 1
Y:
	cs = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	ct = m.G26
	w = *(*int32)(unsafe.Add(a, uint32(ct)))
	if w < 1073741824 {
		goto Z
	}
	cu = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cu
aa:
	cv = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cv
v:
	cx = m.G26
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
	cG = m.G14
	aZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aZ {
		goto ae
	}
	cH = m.G14
	*(*int32)(unsafe.Add(a, uint32(cH))) = aZ + 1
ae:
	ae = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ae
	af = m.G26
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
	b3 = Fn12307(m, l3, l1+l2<<2, b+64, g, b+112, l2, R, b2+20334, 1)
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
	b4 = m.G14
	ar = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ar {
		goto ag
	}
	b5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b5))) = ar + 1
ag:
	as = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	T = as
af:
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at != 0 {
		U = at
		goto ah
	}
	b6 = m.G26
	au = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < au {
		goto ai
	}
	b7 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b7))) = au + 1
ai:
	av = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	U = av
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aw != 0 {
		V = aw
		goto aj
	}
	b8 = m.G26
	ax = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ax {
		goto ak
	}
	b9 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b9))) = ax + 1
ak:
	ay = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	V = ay
aj:
	az = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if az != 0 {
		W = az
		goto al
	}
	ca = m.G26
	aA = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aA {
		goto am
	}
	cb = m.G26
	*(*int32)(unsafe.Add(a, uint32(cb))) = aA + 1
am:
	aB = m.G26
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
	ck = m.G14
	aP = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aP {
		goto aw
	}
	cl = m.G14
	*(*int32)(unsafe.Add(a, uint32(cl))) = aP + 1
aw:
	aQ = m.G14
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 20334
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 107136
	cn = m.G16
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, F+106516, b+32)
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
	aU = m.G26
	*(*int32)(unsafe.Add(a, uint32(aU))) = w + 2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	if 1073741821 < w {
		goto v
	}
	cw = m.G26
	*(*int32)(unsafe.Add(a, uint32(cw))) = w + 3
	goto v
Z:
	aT = m.G26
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
	dm = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[182])))
	ak = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[183])))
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
	bi = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[184])))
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
	dl = m.G32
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
	bs = Fn12266(m, y, br, bq, 0)
	a = m.M
	Fn12255(m, aj)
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
	do = m.G20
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
	bz = Fn12269(m, ak)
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
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[185])))
	dy = m.Env.PyDict_SetItem(m, c, dx, o)
	a = m.M
	if dy < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[186])))
	dB = m.Env.PyDict_SetItem(m, c, dA, q)
	a = m.M
	if dB < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[187])))
	dE = m.Env.PyDict_SetItem(m, c, dD, r)
	a = m.M
	if dE < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[188])))
	dH = m.Env.PyDict_SetItem(m, c, dG, p)
	a = m.M
	if dH < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[189])))
	dK = m.Env.PyDict_SetItem(m, c, dJ, H)
	a = m.M
	if dK < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[190])))
	dN = m.Env.PyDict_SetItem(m, c, dM, I)
	a = m.M
	if dN < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[191])))
	dQ = m.Env.PyDict_SetItem(m, c, dP, J)
	a = m.M
	if dQ < 0 {
		i = u
		j = d
		k = c
		goto b
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[192])))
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
	dV = m.G10
	if am == dV {
		goto F
	}
	if dU&536870912 != 0 {
		goto F
	}
	dW = m.G10
	dX = m.Env.PyType_IsSubtype(m, am, dW)
	a = m.M
	if dX == 0 {
		goto aL
	}
F:
	dY = Fn12308(m, c, g)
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
	dZ = Fn12309(m, c, g)
	a = m.M
	bC = dZ
	goto aM
aN:
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[193])))
	l = Fn12310(m, d, d1, c)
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
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[184])))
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
