//go:build !arm64 && !amd64

package p108

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p107"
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 24312
	cn = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto H
	}
	bc = k + 7868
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
	be = k + 29262
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, k+106450, b)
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
	Fn277(m, bp+24308, 766, bp+2009)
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
	Fn277(m, bD+24308, 766, bD+2009)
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
	z = *(*int32)(unsafe.Add(a, uint32(ba+905156+bb<<2)+3088))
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
	bY = Fn411(m, l3, l1+l2<<2, b+64, V, b+96, l2, O, bX+24312, V)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 24312
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107070
	b9 = m.G16
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, q+106450, b+32)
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
	bc = k + 8549
	goto I
J:
	bd = 1
	goto K
L:
	be = k + 107070
	goto M
}
func Fn999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bH, c, bI, Q, R, aj, S, bJ, bK, o, I, bL, bM, bN, J int32
	var ak, p, al, bO, bP, am, an, K, bQ, bR, bS, ao, ap, L, bT, aq int32
	var ar, as, d, T, q, r, bU, bV, at, bW, U, au, V, av, W, aw int32
	var X, ax, ay, bX, bY, bZ, az, aA, b0, Y, aB, b1, b2, aC, aD, b int32
	var aE, aF, b3, aG, b4, aH, b5, b6, e, Z, x, b7, A, b8, b9, aa int32
	var ca, cb, cc, j, cd, ce, cf, cg, ch, ab, aI, aJ, ci, B, aK, aL int32
	var cj, aM, ck, aN, cl, cm, f, aO, cn, co, cp, cq, aP, aQ, aR, aS int32
	var cr, aT, cs, aU, ct, cu, C, aV, aW, aX, cv, ac, cw, D, aY, aZ int32
	var cx, cy, cz, a0, g, cA, a1, cB, a2, cC, cD, y, N, cE, cF, ad int32
	var ae, a3, a4, a5, a6, E, a7, z, a8, s, a9, ba, bb, bc, bd, be int32
	var af, cG, bf, cH, bg, cI, cJ, t, O, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, F, G, bq, br, bs, bt, h, k, u, v, i, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, ag, ah, l, n, bD, bE, w, P, bF, bG int32
	var H int32
	var cK int64
	_, _ = bN, bS
	ai = 0
	bH = m.G0
	c = bH - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ai
	bI = m.G1
	cK = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cK
	if l3 == ai {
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
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 79830
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K + 107070
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, K+106450, c)
	a = m.M
b:
	ar = m.G1
	Fn780(m, ar+79747, 457, ar+2244)
	a = m.M
	H = 0
d:
	m.G0 = c + 64
	return H
e:
	P = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if P == 0 {
		H = w
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		H = w
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		H = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	H = w
	goto d
c:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		w = l
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		w = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	w = l
	goto e
q:
	if ah == 0 {
		w = ag
		goto e
	}
	l = ag
	n = ah
	goto c
r:
	bC = m.G1
	Fn780(m, bC+79747, bB, bC+2244)
	a = m.M
	ag = 0
	ah = bA
	goto q
a:
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto s
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if h == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	bA = u
	bB = v
	goto r
t:
	bt = 0
	h = bt
	k = bq
	u = br
	v = bs
	i = bt
	goto a
u:
	q = as
	r = 0
O:
	if T != 0 {
		goto P
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G11
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bU != bV {
		goto Q
	}
	if at <= q {
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bW+q<<2)))
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if au < 1073741824 {
		W = U
		aw = au
		goto v
	}
	X = U
w:
	aD = q + 1
	b = X
R:
	if r == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	b3 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[12])))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aH == 0 {
		goto S
	}
	b5 = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, b, aG)
	a = m.M
	e = b5
T:
	Z = 460
	x = 0
	if e == x {
		F = Z
		G = x
		goto g
	}
	b7 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[13])))
	b8 = m.G5
	if A != b8 {
		goto U
	}
	b9 = m.G5
	if e != b9 {
		goto h
	}
	B = 1
i:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if B == 0 {
		q = aD
		r = b
		goto O
	}
	cj = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[14])))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aN == 0 {
		goto V
	}
	cl = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, b, aM)
	a = m.M
	f = cl
W:
	aO = 461
	if f == 0 {
		F = aO
		G = x
		goto g
	}
	cn = m.G26
	if f == cn {
		goto y
	}
	co = m.G14
	if f == co {
		goto y
	}
	cp = m.G5
	if f != cp {
		goto X
	}
y:
	cq = m.G26
	aQ = base.B2i32(f == cq)
Y:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if aQ == 0 {
		goto Z
	}
	cr = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[15])))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aU == 0 {
		goto aa
	}
	ct = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, b, aT)
	a = m.M
	C = ct
ab:
	if C != 0 {
		goto ac
	}
	F = 462
	G = x
g:
	h = 0
	k = d
	u = b
	v = F
	i = G
	goto a
ad:
	L = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if L != 0 {
		goto ae
	}
	bA = 0
	bB = 459
	goto r
af:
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
m:
	al = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bO = m.G11
	if al == bO {
		goto ag
	}
	bP = m.G13
	if al != bP {
		goto ad
	}
ag:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		an = 0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	an = 0
ah:
	as = 0
	d = p
	T = an
	goto u
o:
	if l2 != 1 {
		goto N
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ak {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ak + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = J
	p = J
	goto m
p:
	S = 0
	bJ = m.G1
	bK = Fn927(m, l3, l1+l2<<2, c+56, S, c+52, l2, Q, bJ+79830, S)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bK < S {
		goto af
	}
	if l2 != 0 {
		p = o
		goto m
	}
	if o != 0 {
		p = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I + 79830
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = I + 107070
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, I+106450, c+32)
	a = m.M
	goto b
M:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	goto p
ae:
	bT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bT)+112))
	if aq != 0 {
		as = -1
		d = L
		T = aq
		goto u
	}
	bq = L
	br = 0
	bs = 459
	goto t
A:
	h = bo
	k = d
	u = b
	v = bp
	i = 0
	goto a
f:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto B
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	b0 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[16])))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aB {
		aC = Y
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aB + 1
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[16])))
	aC = b2
ak:
	ag = aC
	ah = r
	goto q
P:
	ax = m.T0[T].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ax != 0 {
		aD = q
		b = ax
		goto R
	}
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto f
	}
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = Fn804(m, ay, bY)
	a = m.M
	if bZ != 0 {
		goto al
	}
	bq = d
	br = r
	bs = 459
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
	X = W
	goto w
Q:
	if at <= q {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		X = V
		goto w
	}
	W = V
	aw = av
	goto v
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
S:
	b6 = m.Env.PyObject_GetAttr(m, b, aG)
	a = m.M
	e = b6
	goto T
am:
	ci = m.Env.PyUnicode_Equal(m, e, A)
	a = m.M
	B = base.B2i32(ci != 0)
	goto i
h:
	j = m.Env.PyObject_RichCompare(m, e, A, int32(2))
	a = m.M
	if j != 0 {
		goto an
	}
	h = e
	k = d
	u = b
	v = Z
	i = x
	goto a
U:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = m.G25
	if aa == ca {
		goto h
	}
	cb = m.G27
	if aa != cb {
		goto ao
	}
	if e != A {
		goto h
	}
	B = 1
	goto i
ao:
	cc = m.G33
	if aa != cc {
		goto h
	}
	if e != A {
		goto am
	}
	B = 1
	goto i
an:
	cd = m.G26
	if j == cd {
		goto C
	}
	ce = m.G14
	if j == ce {
		goto C
	}
	cf = m.G5
	if j != cf {
		goto ap
	}
C:
	cg = m.G26
	ab = base.B2i32(j == cg)
aq:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto D
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if 0 <= ab {
		B = ab
		goto i
	}
	bo = e
	bp = Z
	goto A
ap:
	ch = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	ab = ch
	goto aq
V:
	cm = m.Env.PyObject_GetAttr(m, b, aM)
	a = m.M
	f = cm
	goto W
X:
	aP = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aP < 0 {
		bo = f
		bp = aO
		goto A
	}
	aQ = aP
	goto Y
E:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = bn
	n = b
	goto c
Z:
	aX = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[17])))
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[18])))
	cw = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cv, ac, cw)
	a = m.M
	if D == 0 {
		goto ar
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aY {
		g = D
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aY + 1
	g = D
F:
	cA = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[14])))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a2 == 0 {
		goto as
	}
	cC = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, b, a1)
	a = m.M
	y = cC
at:
	N = 464
	if y != 0 {
		goto au
	}
	h = 0
	k = d
	u = b
	v = N
	i = g
	goto a
aa:
	cu = m.Env.PyObject_GetAttr(m, b, aT)
	a = m.M
	C = cu
	goto ab
ac:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		l = C
		n = b
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		l = C
		n = b
		goto c
	}
	bn = C
	goto E
G:
	F = 464
	G = x
	goto g
ar:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto av
	}
	cx = m.G20
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, aZ, cy)
	a = m.M
	if cz == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	a0 = Fn783(m, ac)
	a = m.M
	if a0 == 0 {
		goto G
	}
	g = a0
	goto F
as:
	cD = m.Env.PyObject_GetAttr(m, b, a1)
	a = m.M
	y = cD
	goto at
au:
	cE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cF = m.G32
	if cE == cF {
		goto aw
	}
	E = g
	a7 = -2147483647
	z = 0
	a8 = c + 60
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = z
	s = Fn772(m, E, a8, a7)
	a = m.M
	if z == 0 {
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto n
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		goto H
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto I
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	af = 0
	if s == af {
		F = N
		G = af
		goto g
	}
	cG = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[15])))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if bg == 0 {
		goto ay
	}
	cI = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, b, bf)
	a = m.M
	t = cI
az:
	if t != 0 {
		goto aA
	}
	h = s
	k = d
	u = b
	v = N
	i = af
	goto a
aw:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a3 + 1
aB:
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a4 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a4 + 1
aC:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	E = ad
	a7 = 2
	z = ae
	a8 = c + 56
	goto ax
ay:
	cJ = m.Env.PyObject_GetAttr(m, b, bf)
	a = m.M
	t = cJ
	goto az
aA:
	O = Fn1000(m, s, t, 0)
	a = m.M
	if O == 0 {
		h = s
		k = d
		u = b
		v = N
		i = t
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bj {
		goto L
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	if bk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		l = O
		n = b
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm == 0 {
		bn = O
		goto E
	}
	l = O
	n = b
	goto c
}
func Fn1309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, aq, bK, E, ar, Y, as, Z, at, bL, bM, aa, au, ab, av int32
	var F, bN, bO, bP, bQ, bR, aw, ac, ad, ax, bS, ay, az, ae, p, q int32
	var bT, bU, bV, bW, aA, aB, af, ag, bX, ah, bY, v, aC, aD, bZ, b0 int32
	var b1, aE, j, b2, b3, ai, aj, aF, aG, aH, aI, r, aJ, w, aK, b4 int32
	var g, aL, aM, aN, aO, b5, aP, b6, aQ, b7, b8, e, aR, b9, ca, aS int32
	var aT, aU, aV, aW, G, cb, aX, cc, ak, H, I, J, aY, K, c, x int32
	var h, i, cd, ce, aZ, cf, al, a0, am, a1, an, a2, ao, a3, a4, cg int32
	var ch, ci, a5, a6, a7, a8, d, y, a9, ba, cj, bb, ck, bc, cl, cm int32
	var l, bd, be, bf, cn, bg, co, bh, cp, cq, f, cr, cs, bi, L, bj int32
	var ct, cu, cv, cw, bk, N, bl, bm, bn, bo, bp, bq, br, O, z, P int32
	var Q, bs, bt, s, t, u, bu, bv, A, B, bw, cx, R, ap, S, bx int32
	var n, o, by, bz, k, T, bA, bB, U, bC, bD, C, V, cy, cz, cA int32
	var W, bE, bF, X, bG, bH, bI, D int32
	var cB int64
	_, _ = bP, cA
	bJ = m.G0
	b = bJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aq = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bK
	cB = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cB
	if l3 == 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto u
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto v
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 96279
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 29262
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, F+106450, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bG {
		goto l
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bH
	if bH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	bI = m.G1
	Fn1193(m, bI+96219, 546, bI+2429)
	a = m.M
	D = 0
d:
	m.G0 = b + 80
	return D
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bE {
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bF
	if bF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 96279
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 29262
	cy = m.G16
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, V+106450, b+32)
	a = m.M
	goto b
L:
	C = p + 2
	goto a
M:
	C = p + 3
	goto a
e:
	aB = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bX = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[21])))
	ah = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[22])))
	bY = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bX, ah, bY)
	a = m.M
	if v == 0 {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		j = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aC + 1
	j = v
w:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b3 = m.G32
	if b2 == b3 {
		goto O
	}
	r = 0
	aJ = b + 60
	w = j
	aK = -2147483647
P:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	g = Fn1200(m, w, aJ, aK)
	a = m.M
	if r == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if g == 0 {
		goto n
	}
	b5 = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[23])))
	b6 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aQ == 0 {
		goto Q
	}
	b7 = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, ag, aP)
	a = m.M
	e = b7
R:
	if e != 0 {
		goto S
	}
	A = 0
	B = 549
f:
	bw = m.G1
	Fn1193(m, bw+96219, B, bw+2429)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	R = A
	ap = cx
	S = 0
T:
	if 1073741823 < ap {
		n = R
		o = S
		goto o
	}
	bx = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		n = R
		o = S
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = R
	o = S
o:
	if n == 0 {
		k = o
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		k = o
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		k = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	k = o
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bA {
		goto p
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bB
	if bB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		D = k
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bC {
		D = k
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bD
	if bD != 0 {
		D = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	D = k
	goto d
y:
	aw = (2 - l2) & 3
	if aw == 0 {
		ae = l2
		goto U
	}
	ac = l2
	ad = b + 72 + l2<<2
	ax = aw
V:
	bS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bS == 0 {
		C = ac
		goto a
	}
	ay = ac + 1
	az = ax + -1
	if az != 0 {
		ac = ay
		ad = ad + 4
		ax = az
		goto V
	}
	ae = ay
U:
	if uint32(l2+1) < 3 {
		goto e
	}
	p = ae
	q = b + 72 + ae<<2
W:
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	if bT == 0 {
		C = p
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bU != 0 {
		goto X
	}
	C = p + 1
	goto a
I:
	bQ = m.G1
	bR = Fn1234(m, l3, ar, b+56, b+72, l2, E, bQ+96279)
	a = m.M
	if bR < 0 {
		goto b
	}
	goto y
u:
	if l2 != 2 {
		goto K
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	goto e
v:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	bL = m.G1
	bM = Fn1234(m, l3, ar, b+56, b+72, l2, E, bL+96279)
	a = m.M
	if bM < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto y
J:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	goto v
X:
	bV = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bV == 0 {
		goto L
	}
	bW = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bW == 0 {
		goto M
	}
	aA = p + 4
	if aA != 2 {
		p = aA
		q = q + 16
		goto W
	}
	goto e
h:
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		A = s
		B = t
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bv
	if bv != 0 {
		A = s
		B = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	A = s
	B = t
	goto f
q:
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		goto z
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bt
	if bt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	if Q == 0 {
		A = O
		B = P
		goto f
	}
	s = O
	t = P
	u = Q
	goto h
A:
	O = d
	z = bq
	P = br
	Q = c
	goto q
r:
	bq = f
	br = 551
	goto A
n:
	bp = m.G1
	Fn1193(m, bp+96219, 548, bp+2429)
	a = m.M
	k = 0
	goto g
N:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto ac
	}
	bZ = m.G20
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aD, b0)
	a = m.M
	if b1 == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aE = Fn1199(m, ah)
	a = m.M
	if aE == 0 {
		goto n
	}
	j = aE
	goto w
O:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aG + 1
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto B
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	r = aj
	aJ = b + 56
	w = ai
	aK = 2
	goto P
Q:
	b8 = m.Env.PyObject_GetAttr(m, ag, aP)
	a = m.M
	e = b8
	goto R
S:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b9 = m.G11
	if aR == b9 {
		goto af
	}
	ca = m.G13
	if aR != ca {
		goto ag
	}
af:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if aS <= 1073741823 {
		goto ah
	}
	K = 0
	c = e
	x = 0
s:
	h = 0
	i = K
i:
	if x != 0 {
		goto ai
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = m.G11
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cd != ce {
		goto aj
	}
	if aZ <= i {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = *(*int32)(unsafe.Add(a, uint32(cf+i<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if a0 < 1073741824 {
		an = al
		a2 = a0
		goto C
	}
	ao = al
D:
	d = ao
	y = i + 1
ak:
	if h == 0 {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto t
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	cj = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[23])))
	ck = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if bc == 0 {
		goto al
	}
	cl = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, af, bb)
	a = m.M
	l = cl
am:
	if l != 0 {
		goto an
	}
	s = d
	t = 550
	u = c
	goto h
E:
	if 1073741823 < ak {
		K = H
		c = I
		x = J
		goto s
	}
	aY = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		K = H
		c = I
		x = J
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	K = H
	c = I
	x = J
	goto s
ag:
	aV = 0
	aW = 549
	G = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if G != 0 {
		goto ao
	}
	O = aV
	z = e
	P = aW
	Q = 0
	goto q
ah:
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	aU = 0
	ak = aT
	H = aU
	I = e
	J = aU
	goto E
ao:
	cb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cb)+112))
	if aX == 0 {
		O = aV
		z = e
		P = aW
		Q = G
		goto q
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = cc
	H = -1
	I = G
	J = aX
	goto E
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a7 <= 1073741823 {
		goto ap
	}
	n = h
	o = g
	goto o
ai:
	a3 = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if a3 != 0 {
		d = a3
		y = i
		goto ak
	}
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto j
	}
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = Fn1272(m, a4, ch)
	a = m.M
	if ci != 0 {
		goto aq
	}
	s = h
	t = 549
	u = c
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(an))) = a2 + 1
	ao = an
	goto D
aj:
	if aZ <= i {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+16+i<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a1 {
		ao = am
		goto D
	}
	an = am
	a2 = a1
	goto C
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
ap:
	a8 = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	R = h
	ap = a8
	S = g
	goto T
al:
	cm = m.Env.PyObject_GetAttr(m, af, bb)
	a = m.M
	l = cm
	goto am
an:
	bd = m.Env.PySequence_Contains(m, l, d)
	a = m.M
	if !(0 <= bd) {
		bq = l
		br = 550
		goto A
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	if bd != 0 {
		h = d
		i = y
		goto i
	}
	cn = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[23])))
	co = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if bh == 0 {
		goto ar
	}
	cp = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, g, bg)
	a = m.M
	f = cp
as:
	if f != 0 {
		goto at
	}
	s = d
	t = 551
	u = c
	goto h
ar:
	cq = m.Env.PyObject_GetAttr(m, g, bg)
	a = m.M
	f = cq
	goto as
at:
	cr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cs = m.G11
	if cr != cs {
		goto au
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+16))
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bi <= L {
		goto H
	}
	if L <= bi>>1 {
		goto H
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bj + 1
av:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L + 1
	ct = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(ct+L<<2))) = d
k:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		h = d
		i = y
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		h = d
		i = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = d
	i = y
	goto i
au:
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	bk = 0
	N = m.Env.PyObject_VectorcallMethod(m, cw, b+56, int32(-2147483646), bk)
	a = m.M
	if N == bk {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto k
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bm
	if bm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto k
H:
	cu = m.Env.PyList_Append(m, f, d)
	a = m.M
	if 0 <= cu {
		goto k
	}
	goto r
	goto r
}
func Fn1421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, bD, b, bE, ad, ae, as, af, bF, bG, k, K, bH, bI, bJ, L int32
	var at, i, ag, c, au, N, bK, bL, bM, av, aw, ax, bN, ay, bO, az int32
	var bP, bQ, d, O, bR, aA, bS, bT, bU, aB, bV, bW, aC, bX, aD, aE int32
	var aF, aG, l, aH, aI, bY, bZ, ah, ai, aJ, aK, b0, P, Q, z, aj int32
	var ak, f, aL, aM, aN, aO, R, n, o, b1, al, aP, aQ, am, aR, aS int32
	var b2, p, aT, b3, b4, e, aU, aV, aW, aX, b5, b6, aY, b7, b8, b9 int32
	var ca, cb, an, aZ, cc, cd, a0, a1, a2, a3, ce, g, a4, cf, a5, cg int32
	var a6, ch, ci, h, ao, cj, a7, ck, a8, cl, cm, q, a9, ba, cn, co int32
	var r, cp, cq, A, bb, bc, bd, be, bf, bg, bh, cr, bi, bj, cs, ct int32
	var cu, cv, B, C, D, bk, bl, S, bm, bn, s, t, u, v, T, U int32
	var V, W, X, bo, bp, E, F, G, w, x, y, bq, br, Y, Z, aa int32
	var bs, bt, ap, bu, ab, bv, bw, bx, aq, H, I, by, bz, j, ac, bA int32
	var bB, bC, J int32
	var cw int64
	_, _, _, _, _ = bJ, bM, bU, ca, cv
	ar = 0
	bD = m.G0
	b = bD - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	bE = m.G1
	cw = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cw
	if l3 == ar {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto a
	}
	if ad == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N + 107070
	bK = m.G16
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, N+106450, b+48)
	a = m.M
a:
	bC = m.G1
	Fn1332(m, bC+90183, 64, bC+2799)
	a = m.M
	J = 0
c:
	m.G0 = b + 128
	return J
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac == 0 {
		J = j
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bA {
		J = j
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bB
	if bB != 0 {
		J = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	J = j
	goto c
G:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	bN = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[26])))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if az == ax {
		goto H
	}
	bP = m.T0[az].(func(*base.Module, int32, int32) int32)(m, i, ay)
	a = m.M
	d = bP
I:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	O = 0
	if d == O {
		T = O
		goto f
	}
	bR = m.G5
	if d != bR {
		goto J
	}
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 21344
	bS = m.G4
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, aA+106710, b)
	a = m.M
	T = O
f:
	U = 0
	V = c
	W = 66
	X = T
K:
	bo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bo {
		E = U
		F = W
		G = X
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bp
	if bp != 0 {
		E = U
		F = W
		G = X
		goto g
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	E = U
	F = W
	G = X
g:
	if E == 0 {
		Y = F
		Z = G
		goto h
	}
	w = E
	x = F
	y = G
i:
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bq {
		Y = x
		Z = y
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	if br != 0 {
		Y = x
		Z = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	Y = x
	Z = y
h:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aa == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	ap = Z
	bu = Y
L:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ab == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
k:
	bx = m.G1
	Fn1332(m, bx+90183, bu, bx+2799)
	a = m.M
	aq = 0
	if ap == aq {
		j = aq
		goto b
	}
	H = ap
	I = aq
r:
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < by {
		j = I
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	if bz != 0 {
		j = I
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	j = I
	goto b
M:
	if k == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	c = m.Env.PyList_New(m, ag)
	a = m.M
	if c != 0 {
		goto G
	}
	au = m.G1
	Fn1332(m, au+90183, 65, au+2799)
	a = m.M
	j = ag
	goto b
p:
	if l2 != 1 {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < at {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = at + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	i = L
	goto l
q:
	af = 0
	bF = m.G1
	bG = Fn1408(m, l3, l1+l2<<2, b+104, af, b+100, l2, ad, bF+90405, af)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bG < af {
		goto M
	}
	if l2 != 0 {
		i = k
		goto l
	}
	if k != 0 {
		i = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K + 90405
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K + 107070
	bH = m.G16
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, K+106450, b+80)
	a = m.M
	goto a
E:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < as {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = as + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	goto q
H:
	bQ = m.Env.PyObject_GetAttr(m, i, ay)
	a = m.M
	d = bQ
	goto I
J:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G9
	bW = m.G1
	if aB == bV {
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[27])))
	bX = m.G10
	if aB != bX {
		goto Q
	}
P:
	aD = m.Env.PyDict_Size(m, d)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE <= 1073741823 {
		goto R
	}
	z = d
	aj = 1
	ak = aD
s:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	if z == 0 {
		T = O
		goto f
	}
	f = z
	aL = aj
	aM = ak
S:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	n = R
	o = R
T:
	b1 = Fn1416(m, f, aM, b+124, b+116, b+120, aL)
	a = m.M
	switch b1 + 1 {
	case 0:
		B = n
		C = 66
		D = o
		goto U
	case 1:
		goto V
	default:
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if o == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	am = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if n == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	b2 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aT + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	e = m.Env.PyObject_VectorcallMethod(m, b4, b+104, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	if e == aW {
		goto v
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b5 = m.G33
	if aX == b5 {
		goto w
	}
	b6 = m.G5
	if e == b6 {
		goto w
	}
	aY = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY + 29536
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b7
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, aY+29027, b+16)
	a = m.M
v:
	B = am
	C = 65
	D = al
U:
	if D == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	S = 0
	if B != 0 {
		goto X
	}
	s = f
	t = c
	u = C
	v = S
d:
	if t == 0 {
		E = s
		F = u
		G = v
		goto g
	}
	U = s
	V = t
	W = u
	X = v
	goto K
x:
	f = l
	aL = aG
	aM = 0
	goto S
Q:
	if aC == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aG = 0
	l = m.Env.PyObject_VectorcallMethod(m, aC, b+104, int32(-2147483647), aG)
	a = m.M
	if l != 0 {
		goto Z
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	T = aH
	goto f
R:
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE + aF
	z = d
	aj = aF
	ak = aD
	goto s
e:
	z = P
	aj = 0
	ak = Q
	goto s
Y:
	b0 = m.Env.PyObject_GetIter(m, d)
	a = m.M
	P = b0
	Q = 0
	goto e
Z:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bY = m.G13
	if aI == bY {
		goto x
	}
	bZ = m.G11
	if aI == bZ {
		goto x
	}
	ah = m.Env.PyObject_GetIter(m, l)
	a = m.M
	ai = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		P = ah
		Q = ai
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		P = ah
		Q = ai
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	P = ah
	Q = ai
	goto e
V:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	Fn1314(m, o)
	a = m.M
	Fn1314(m, n)
	a = m.M
	ce = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[30])))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a4 + 1
aa:
	cf = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[31])))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if a6 == 0 {
		goto ab
	}
	ch = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, i, a5)
	a = m.M
	h = ch
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	ao = 67
	if h != 0 {
		goto ad
	}
	w = g
	x = ao
	y = c
	goto i
w:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cb <= an {
		goto ae
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an + 1
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cc+an<<2))) = e
ag:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	n = am
	o = al
	goto T
ae:
	cd = m.Env.PyList_Append(m, c, e)
	a = m.M
	if cd != 0 {
		goto v
	}
	goto ag
ab:
	ci = m.Env.PyObject_GetAttr(m, i, a5)
	a = m.M
	h = ci
	goto ac
ad:
	cj = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[32])))
	ck = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if a8 == 0 {
		goto ah
	}
	cl = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, h, a7)
	a = m.M
	q = cl
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	if q != 0 {
		goto aj
	}
	w = g
	x = ao
	y = c
	goto i
ah:
	cm = m.Env.PyObject_GetAttr(m, h, a7)
	a = m.M
	q = cm
	goto ai
aj:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[33])))
	r = m.Env.PyUnicode_Join(m, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	if r == 0 {
		w = g
		x = ao
		y = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	A = m.Env.PyObject_VectorcallMethod(m, cq, b+104, int32(-2147483645), int32(0))
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto B
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto D
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	if bg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if A == 0 {
		ap = c
		bu = 67
		goto L
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cr = m.G33
	if bh == cr {
		H = c
		I = A
		goto r
	}
	bi = m.G5
	if A == bi {
		H = c
		I = bi
		goto r
	}
	bj = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj + 29536
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cs
	ct = m.G16
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, bj+29027, b+32)
	a = m.M
	s = 0
	t = A
	u = 67
	v = c
	goto d
X:
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(bm <= 1073741823) {
		s = f
		t = c
		u = C
		v = S
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		s = f
		t = c
		u = C
		v = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = f
	t = c
	u = C
	v = S
	goto d
}
func Fn1516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bI, b, aj, bJ, T, U, ak, V, al, bK, bL, am, bM, E, an, W int32
	var bN, F, bO, bP, bQ, G, ao, ap, H, aq, X, Y, ar, bR, I, as int32
	var r, c, at, bS, bT, bU, bV, n, bW, au, av, aw, bX, bY, bZ, J int32
	var ax, ay, az, aA, aB, aC, b0, Z, aD, b1, b2, b3, b4, aE, b5, b6 int32
	var aF, K, aG, aH, aI, aJ, j, aK, b7, aa, b8, s, aL, aM, b9, ca int32
	var cb, aN, g, cc, cd, ab, ac, aO, aP, aQ, aR, aS, t, o, aT, e int32
	var aU, aV, aW, aX, aY, aZ, ce, cf, L, a0, ad, a1, a2, a3, cg, N int32
	var ch, ci, cj, a4, f, ck, ae, O, cl, cm, cn, a5, k, P, co, cp int32
	var cq, a6, cr, cs, af, a7, a8, a9, ba, bb, bc, bd, ag, ct, h, Q int32
	var be, bf, cu, bg, bh, bi, p, ah, u, v, ai, bj, cv, bk, bl, bm int32
	var cw, bn, bo, bp, bq, br, bs, cx, cy, cz, bt, bu, q, bv, bw, bx int32
	var by, w, x, y, bz, z, A, B, bA, bB, l, d, i, bC, bD, R int32
	var bE, bF, S, bG, bH, C, D int32
	var cA int64
	_, _, _ = bQ, bW, bZ
	bI = m.G0
	b = bI - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	cA = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cA
	if l3 == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto h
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
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 72906
	bW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	au = n + 7868
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	if l2 < 1 {
		goto M
	}
	av = 2
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	if l2 < 1 {
		goto O
	}
	aw = n + 29262
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	bX = m.G16
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, n+106450, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	az = m.G1
	Fn1463(m, az+72889, 59, az+2859)
	a = m.M
	C = b
	D = 0
e:
	m.G0 = C + 96
	return D
a:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto s
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	R = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if R == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if S == 0 {
		C = d
		D = i
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		C = d
		D = i
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	if bH != 0 {
		C = d
		D = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	C = d
	D = i
	goto e
t:
	if B == 0 {
		l = z
		d = b
		i = A
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		l = z
		d = b
		i = A
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		l = z
		d = b
		i = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	l = z
	d = b
	i = A
	goto a
c:
	bz = m.G1
	Fn1463(m, bz+72889, y, bz+2859)
	a = m.M
	z = w
	A = 0
	B = x
	goto t
u:
	if aC != 0 {
		goto Q
	}
	b0 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[36])))
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aD {
		l = c
		d = b
		i = Z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[36])))
	l = c
	d = b
	i = b2
	goto a
R:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aA <= aB {
		aC = aB
		goto u
	}
	w = c
	x = aA
	y = 65
	goto c
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
S:
	bS = m.G26
	if c == bS {
		goto v
	}
	bT = m.G14
	if c == bT {
		goto v
	}
	bU = m.G5
	if c != bU {
		goto R
	}
v:
	bV = m.G26
	aC = base.B2i32(c == bV)
	goto u
p:
	switch l2 + -1 {
	case 0:
		X = 0
		goto w
	case 1:
		goto T
	default:
		goto J
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ao {
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ap
	if ap != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
q:
	bK = m.G1
	bL = Fn1510(m, l3, l1+l2<<2, b+64, b+56, l2, T, bK+72906)
	a = m.M
	if bL < 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am != 0 {
		W = am
		goto U
	}
	bM = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[37])))
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = an + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	W = E
U:
	if l2 != 0 {
		r = W
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bN != 0 {
		r = W
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 72906
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 107070
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, F+106450, b+32)
	a = m.M
	goto h
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	goto q
I:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto r
w:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	if X != 0 {
		r = X
		goto f
	}
	bR = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[37])))
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = as + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	r = I
	goto f
T:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	X = H
	goto w
K:
	au = n + 8549
	goto L
M:
	av = 1
	goto N
O:
	aw = n + 107070
	goto P
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+87)))
	if b4&16 != 0 {
		goto ab
	}
	j = c
k:
	aK = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[38])))
	aa = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[39])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b7, aa, b8)
	a = m.M
	if s == 0 {
		goto ac
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		g = s
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aL + 1
	g = s
x:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cd = m.G32
	if cc == cd {
		goto ad
	}
	aS = b + 68
	t = g
	o = 0
	aT = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	e = Fn1490(m, t, aS, aT)
	a = m.M
	if o == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	if e == 0 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aY + 1
af:
	aZ = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	L = m.Env.PyObject_VectorcallMethod(m, cf, b+64, int32(-2147483646), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto m
	}
	ad = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		a2 = ad
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1
ag:
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if L == 0 {
		goto z
	}
	cg = m.G1
	N = m.Env.PyObject_Str(m, r)
	a = m.M
	if N == 0 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[42])))
	ci = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cj = m.G33
	if ci == cj {
		f = N
		goto ah
	}
	a4 = Fn1517(m, N, ch)
	a = m.M
	if a4 == 0 {
		goto b
	}
	f = a4
ah:
	ck = m.G1
	ae = 0
	O = m.Env.PyObject_Str(m, L)
	a = m.M
	if O == ae {
		q = ae
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[42])))
	cm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cn = m.G33
	if cm == cn {
		k = O
		goto ai
	}
	a5 = Fn1517(m, O, cl)
	a = m.M
	if a5 == 0 {
		q = ae
		goto n
	}
	k = a5
ai:
	P = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	cr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = 7
	a7 = cr + cs + af
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a9 = 25
	ba = 31
	bb = 2
	bc = a8<<(uint(a9)%32)>>(uint(ba)%32) + int32(uint32(a8)>>(uint(bb)%32))&af | (a6<<(uint(a9)%32)>>(uint(ba)%32) + int32(uint32(a6)>>(uint(bb)%32))&af)
	bd = 4
	if bc < bd {
		goto aj
	}
	ag = bd
ak:
	ct = *(*int32)(unsafe.Add(a, uint32(P+185248+ag<<2)))
	h = m.Env.PyUnicode_New(m, a7, ct)
	a = m.M
	if h == 0 {
		goto g
	}
	Q = ag >> 1
	be = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if be&32 == 0 {
		goto al
	}
	if be&64 != 0 {
		goto am
	}
	bf = 28
an:
	bg = h + bf
ao:
	bh = int32(base.Ui32(int32(2147483647)) >> (uint(Q) % 32))
	if bh < a7 {
		goto A
	}
	bi = 0
	p = bi
	ah = bi
ap:
	u = *(*int32)(unsafe.Add(a, uint32(b+64+ah)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v == 0 {
		bn = p
		goto aq
	}
	if bh-v < p {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if ai&32 == 0 {
		goto ar
	}
	if ai&64 != 0 {
		goto as
	}
	bj = 28
at:
	bk = u + bj
au:
	if int32(uint32(ai)>>2)&7 != int32(1)<<(uint(Q)%32) {
		goto av
	}
	bl = v << (uint(Q) % 32)
	if bl == 0 {
		goto o
	}
	base.MemoryCopy(m, int32(int64(bg)+int64(p<<(uint(Q)%32))), bk, bl)
o:
	bn = v + p
aq:
	bo = ah + 4
	if bo != 20 {
		p = bn
		ah = bo
		goto ap
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto B
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto C
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	z = j
	A = h
	B = L
	goto t
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aF = 0
	K = m.Env.PyObject_VectorcallMethod(m, b6, b+64, int32(-2147483646), aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto D
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if K == 0 {
		w = c
		x = aF
		y = 68
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		j = K
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		j = K
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = K
	goto k
E:
	w = j
	x = 0
	y = 69
	goto c
ac:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ax
	}
	b9 = m.G20
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aM, ca)
	a = m.M
	if cb == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	aN = Fn1469(m, aa)
	a = m.M
	if aN == 0 {
		goto E
	}
	g = aN
	goto x
ad:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aO {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aO + 1
ay:
	aP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aP {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aP + 1
az:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto F
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	aS = b + 64
	t = ab
	o = ac
	aT = 2
	goto ae
z:
	w = j
	x = 0
	y = 69
	goto c
b:
	w = j
	x = L
	y = 70
	goto c
n:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto G
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	if q == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bx {
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	if by != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
g:
	q = k
	goto n
aj:
	ag = bc
	goto ak
al:
	cu = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bg = cu
	goto ao
am:
	bf = 20
	goto an
H:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto g
A:
	cx = m.G1
	cy = m.G40
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+58665)
	a = m.M
	goto H
ar:
	cv = *(*int32)(unsafe.Add(a, uint32(u)+28))
	bk = cv
	goto au
as:
	bj = 20
	goto at
av:
	bm = 0
	cw = m.Env.PyUnicode_CopyCharacters(m, h, p, u, bm, v)
	a = m.M
	if cw < bm {
		goto H
	}
	goto o
	goto o
}
func Fn2210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bz, b, G, t, aa, H, ab, I, ac, J, ad, K, ae, L, af int32
	var bA, bB, N, ag, O, ah, P, ai, Q, aj, R, ak, u, bC, bD, bE int32
	var bF, bG, al, S, am, T, bH, an, ao, U, i, j, bI, bJ, bK, bL int32
	var ap, bM, aq, ar, V, as, bN, c, bO, at, bP, bQ, au, av, bR, aw int32
	var bS, ax, bT, bU, ay, az, aA, f, bV, aB, bW, aC, bX, bY, aD, aE int32
	var aF, bZ, aG, b0, aH, b1, b2, aI, g, b3, aJ, b4, aK, b5, b6, aL int32
	var aM, aN, aO, b7, W, b8, n, aP, aQ, b9, ca, cb, aR, e, cc, cd int32
	var X, Y, aS, aT, aU, aV, o, aW, k, aX, h, aY, aZ, a0, a1, ce int32
	var a2, cf, a3, cg, ch, a4, a5, a6, a7, a8, a9, p, q, ba, bb, d int32
	var bc, l, v, bd, be, w, bf, bg, x, bh, bi, y, bj, bk, z, bl int32
	var bm, r, A, ci, cj, ck, B, bn, bo, C, bp, bq, D, br, bs, E int32
	var bt, bu, F, bv, bw, bx, s int32
	var by, cl, cm, cn int64
	_, _ = bE, ck
	Z = 0
	bz = m.G0
	b = bz - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	G = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	if l3 == Z {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto p
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29262
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, u+106450, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < br {
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	if bs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	bx = m.G1
	Fn2071(m, bx+84130, 418, bx+2406)
	a = m.M
	s = 0
e:
	m.G0 = b + 128
	return s
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	if bo != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 29262
	ci = m.G16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, A+106450, b+32)
	a = m.M
	goto c
H:
	r = j + 2
	goto b
I:
	r = j + 3
	goto b
f:
	bM = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[50])))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bO)+76))
	if at == 0 {
		goto J
	}
	bP = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, as)
	a = m.M
	au = bP
K:
	av = 0
	if av <= au {
		goto L
	}
	d = 419
a:
	bc = m.G1
	Fn2071(m, bc+84130, d, bc+2406)
	a = m.M
	l = av
u:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto n
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		s = l
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		s = l
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		s = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = l
	goto e
v:
	al = (1 - l2) & 3
	if al == 0 {
		U = l2
		goto M
	}
	S = b + 96 + l2<<2
	am = al
	T = l2
N:
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if bH == 0 {
		r = T
		goto b
	}
	an = T + 1
	ao = am + -1
	if ao != 0 {
		S = S + 4
		am = ao
		T = an
		goto N
	}
	U = an
M:
	if uint32(l2+-2) < 3 {
		goto f
	}
	i = b + 96 + U<<2
	j = U
O:
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if bI == 0 {
		r = j
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bJ != 0 {
		goto P
	}
	r = j + 1
	goto b
E:
	bF = m.G1
	bG = Fn2161(m, l3, aa, b+64, b+96, l2, t, bF+86927)
	a = m.M
	if bG < 0 {
		goto c
	}
	goto v
p:
	if l2 != 5 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	goto f
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	bA = m.G1
	bB = Fn2161(m, l3, aa, b+64, b+96, l2, t, bA+86927)
	a = m.M
	if bB < 0 {
		goto c
	}
	if 4 < uint32(l2) {
		goto f
	}
	goto v
r:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	goto q
s:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	goto r
t:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto s
F:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	goto t
P:
	bK = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bK == 0 {
		goto H
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bL == 0 {
		goto I
	}
	ap = j + 4
	if ap != 5 {
		i = i + 16
		j = ap
		goto O
	}
	goto f
J:
	bQ = m.Env.PyObject_SetAttr(m, c, aq, as)
	a = m.M
	au = bQ
	goto K
L:
	bR = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[51])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bS)+76))
	if ax == 0 {
		goto aa
	}
	bT = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, c, aw, V)
	a = m.M
	ay = bT
ab:
	if 0 <= ay {
		goto ac
	}
	d = 420
	goto a
aa:
	bU = m.Env.PyObject_SetAttr(m, c, aw, V)
	a = m.M
	ay = bU
	goto ab
ac:
	az = 421
	aA = m.Env.PyObject_Size(m, V)
	a = m.M
	if aA == -1 {
		d = az
		goto a
	}
	f = m.Env.PyLong_FromSsize_t(m, aA)
	a = m.M
	if f == 0 {
		d = az
		goto a
	}
	bV = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[52])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bW)+76))
	if aC == 0 {
		goto ad
	}
	bX = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, c, aB, f)
	a = m.M
	aD = bX
ae:
	if 0 <= aD {
		goto af
	}
	p = 421
	q = f
w:
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		d = p
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		d = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = p
	goto a
ad:
	bY = m.Env.PyObject_SetAttr(m, c, aB, f)
	a = m.M
	aD = bY
	goto ae
af:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	bZ = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[53])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(b0)+76))
	if aH == 0 {
		goto ag
	}
	b1 = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, ar)
	a = m.M
	aI = b1
ah:
	if 0 <= aI {
		goto ai
	}
	d = 422
	goto a
ag:
	b2 = m.Env.PyObject_SetAttr(m, c, aG, ar)
	a = m.M
	aI = b2
	goto ah
ai:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g == 0 {
		d = 423
		goto a
	}
	b3 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[54])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if aK == 0 {
		goto aj
	}
	b5 = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, c, aJ, g)
	a = m.M
	aL = b5
ak:
	if 0 <= aL {
		goto al
	}
	p = 423
	q = g
	goto w
aj:
	b6 = m.Env.PyObject_SetAttr(m, c, aJ, g)
	a = m.M
	aL = b6
	goto ak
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
	aO = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[55])))
	W = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[56])))
	b8 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, b7, W, b8)
	a = m.M
	if n == 0 {
		goto am
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		e = n
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aP + 1
	e = n
z:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = m.G32
	if cc == cd {
		goto an
	}
	o = e
	aW = b + 68
	k = 0
	aX = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	h = Fn2063(m, o, aW, aX)
	a = m.M
	if k == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if h != 0 {
		goto ap
	}
	d = 424
	goto a
am:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto B
	}
	b9 = m.G20
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aQ, ca)
	a = m.M
	if cb != 0 {
		goto aq
	}
	d = 424
	goto a
B:
	aR = Fn2074(m, W)
	a = m.M
	if aR != 0 {
		e = aR
		goto z
	}
	d = 424
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
an:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aS + 1
ar:
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aT {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aT + 1
as:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	o = X
	aW = b + 64
	k = Y
	aX = 2
	goto ao
ap:
	ce = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[57])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if a3 == 0 {
		goto at
	}
	cg = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, c, a2, h)
	a = m.M
	a4 = cg
au:
	if 0 <= a4 {
		goto av
	}
	p = 424
	q = h
	goto w
at:
	ch = m.Env.PyObject_SetAttr(m, c, a2, h)
	a = m.M
	a4 = ch
	goto au
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		l = a7
		goto u
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	l = a9
	goto u
}
func Fn3649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, bF, b, ag, P, Q, ah, R, ai, S, aj, bG, bH, ak, bI, al int32
	var bJ, am, T, an, bK, ao, bL, ap, U, bM, z, bN, bO, bP, A, aq int32
	var ar, B, as, at, C, au, V, W, X, av, bQ, aw, bR, ax, Y, bS int32
	var ay, bT, az, n, o, aA, aB, bU, Z, bV, p, aC, k, bW, aD, aE int32
	var aF, bX, bY, bZ, D, aG, aH, E, aI, aJ, aK, aL, b0, b1, b2, aM int32
	var h, b3, b4, b5, b6, aN, b7, b8, aO, aP, c, aQ, aR, b9, aS, ca int32
	var cb, q, r, aT, aU, aa, ab, aV, aW, i, f, F, G, aX, j, aY int32
	var aZ, a0, a1, ac, H, I, a2, a3, cc, ad, cd, s, a4, a5, ce, cf int32
	var cg, a6, a7, a8, d, ch, a9, ci, ba, cj, ck, e, cl, bb, bc, cm int32
	var cn, ae, af, bd, be, bf, bg, l, bh, t, bi, bj, bk, bl, bm, bn int32
	var bo, co, J, bp, u, bq, K, br, bs, bt, bu, bv, bw, v, w, bx int32
	var by, g, L, bz, bA, N, bB, bC, O, bD, bE, x int32
	var cp, cq int64
	_, _, _ = bP, bW, bZ
	y = 0
	bF = m.G0
	b = bF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ag = m.G1
	cp = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cq
	if l3 == y {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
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
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 59233
	bW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	aD = k + 7868
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	if l2 < 1 {
		goto M
	}
	aE = 3
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	if l2 < 1 {
		goto O
	}
	aF = k + 29262
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	bX = m.G16
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, k+106450, b)
	a = m.M
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if D == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aK = m.G1
	Fn3552(m, aK+59214, 43, aK+3459)
	a = m.M
	x = 0
c:
	m.G0 = b + 96
	return x
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		x = g
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		x = g
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bE
	if bE != 0 {
		x = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	x = g
	goto c
k:
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bx {
		g = w
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	if by != 0 {
		g = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g = w
	goto a
v:
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		goto w
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	bv = m.G1
	Fn3552(m, bv+59214, bs, bv+3459)
	a = m.M
	bw = 0
	if br != 0 {
		g = bw
		goto a
	}
	v = bq
	w = bw
	goto k
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	b9 = m.G5
	if c == b9 {
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
R:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G32
	if ca == cb {
		goto S
	}
	i = c
	f = 0
	F = b + 80 | 4
	G = -2147483645
l:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aX = 0
	j = Fn3548(m, i, F, G, aX)
	a = m.M
	if f == aX {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto m
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if j != 0 {
		goto T
	}
	J = 51
n:
	bp = m.G1
	Fn3552(m, bp+59214, J, bp+3459)
	a = m.M
	u = 0
d:
	v = c
	w = u
	goto k
A:
	aP = m.G1
	Fn3552(m, aP+59214, 49, aP+3459)
	a = m.M
	g = 0
	goto a
o:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[62])))
	b5 = m.Env.PyObject_GetOptionalAttr(m, h, b4, b+80)
	a = m.M
	if b5 != 0 {
		goto U
	}
	b6 = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aN {
		goto V
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = aN + 1
V:
	b8 = m.G5
	c = b8
	goto x
W:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto X
	}
	b0 = m.G20
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aL, b1)
	a = m.M
	if b2 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	aM = Fn3555(m, Z)
	a = m.M
	if aM == 0 {
		goto A
	}
	h = aM
	goto o
e:
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[60])))
	Z = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[61])))
	bV = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bU, Z, bV)
	a = m.M
	if p == 0 {
		goto W
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		h = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aC + 1
	h = p
	goto o
r:
	switch l2 + -1 {
	case 0:
		V = y
		W = 0
		goto B
	case 1:
		at = y
		goto C
	case 2:
		goto Y
	default:
		goto J
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
s:
	bG = m.G1
	bH = Fn3650(m, l3, l1+l2<<2, b+80, b+64, l2, P, bG+59233)
	a = m.M
	if bH < 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak != 0 {
		T = ak
		goto Z
	}
	bI = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < al {
		goto aa
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = al + 1
aa:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	T = am
Z:
	an = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if an != 0 {
		U = an
		goto ab
	}
	bK = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ao {
		goto ac
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = ao + 1
ac:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	U = ap
ab:
	if l2 != 0 {
		n = U
		o = T
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bM != 0 {
		n = U
		o = T
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 59233
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 107070
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, z+106450, b+32)
	a = m.M
	goto f
t:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	goto s
u:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto t
I:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	goto u
B:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	if W != 0 {
		Y = W
		goto ah
	}
	bQ = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aw {
		goto ai
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = aw + 1
ai:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	Y = ax
ah:
	if V != 0 {
		n = V
		o = Y
		goto e
	}
	bS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ay {
		goto aj
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = ay + 1
aj:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	n = az
	o = Y
	goto e
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = au + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	V = at
	W = C
	goto B
Y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < as {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = as + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	at = B
	goto C
K:
	aD = k + 8549
	goto L
M:
	aE = 1
	goto N
O:
	aF = k + 107070
	goto P
U:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aO != 0 {
		c = aO
		goto x
	}
	bq = 0
	K = h
	br = 1
	bs = 49
	goto v
p:
	ch = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[63])))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if ba == 0 {
		goto am
	}
	cj = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	e = cj
an:
	cl = m.G5
	if e != 0 {
		goto ao
	}
	bq = cl
	K = d
	br = 0
	bs = 52
	goto v
ap:
	if 1073741823 < I {
		goto D
	}
	a7 = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	a8 = m.G1
	Fn3552(m, a8+59214, 51, a8+3459)
	a = m.M
	u = 0
	goto d
Q:
	a3 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[60])))
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[61])))
	cd = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cc, ad, cd)
	a = m.M
	if s == 0 {
		goto aq
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a4 {
		d = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a4 + 1
	d = s
	goto p
S:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aT + 1
ar:
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aU + 1
as:
	aa = 4
	ab = b + 80
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		i = q
		f = r
		F = ab
		G = aa
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		i = q
		f = r
		F = ab
		G = aa
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = q
	f = r
	F = ab
	G = aa
	goto l
T:
	ac = 0
	H = Fn3651(m, j, ac, ac)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if H == ac {
		goto ap
	}
	if 1073741823 < I {
		u = H
		goto d
	}
	a2 = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		u = H
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	u = H
	goto d
aq:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto E
	}
	ce = m.G20
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, a5, cf)
	a = m.M
	if cg != 0 {
		goto at
	}
	J = 52
	goto n
E:
	a6 = Fn3555(m, ad)
	a = m.M
	if a6 != 0 {
		d = a6
		goto p
	}
	J = 52
	goto n
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
am:
	ck = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	e = ck
	goto an
ao:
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
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cn = m.G32
	if cm == cn {
		goto au
	}
	l = 0
	bh = b + 80 | 4
	t = e
	bi = -2147483645
av:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	bj = 0
	bk = Fn3548(m, t, bh, bi, bj)
	a = m.M
	if l == bj {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto G
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	co = m.G5
	if bk != 0 {
		v = co
		w = bk
		goto k
	}
	J = 52
	goto n
au:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bd {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bd + 1
aw:
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
ax:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto H
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	l = af
	bh = b + 80
	t = ae
	bi = 4
	goto av
}
func Fn4010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bA, b, O, P, Q, ah, R, ai, S, bB, bC, aj, bD, x, ak int32
	var al, am, bE, y, an, c, bF, T, bG, U, bH, bI, bJ, bK, z, bL int32
	var bM, bN, ao, A, bO, bP, bQ, B, ap, bR, bS, bT, bU, bV, C, aq int32
	var ar, D, as, at, E, au, av, F, aw, ax, G, ay, az, aA, aB, bW int32
	var V, aC, bX, W, bY, s, aD, aE, bZ, b0, b1, aF, f, b2, aG, b3 int32
	var aH, b4, b5, e, X, aI, b6, b7, q, i, aJ, aK, aL, aM, b8, aN int32
	var Y, b9, aO, t, j, aP, u, aQ, aR, k, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, ca, a0, cb, a1, cc, cd, d, a2, Z, a3, a4, ce, l, a5 int32
	var cf, cg, H, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, aa, bh int32
	var bi, ab, ac, ad, ae, af, bj, n, o, p, bk, bl, g, h, bm, r int32
	var v, bn, bo, I, bp, bq, J, br, bs, K, bt, bu, L, bv, bw, N int32
	var bx, by, w int32
	var bz, ch, ci, cj int64
	_, _, _, _ = bK, bN, bQ, bV
	ag = 0
	bA = m.G0
	b = bA - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ag
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bz
	O = m.G1
	ch = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cj
	if l3 == ag {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto b
	}
	if P == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + 74951
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z + 29262
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, z+106450, b+16)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if D == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if E == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if F == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if G == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	aA = m.G1
	Fn3811(m, aA+74922, 1348, aA+1634)
	a = m.M
	w = 0
d:
	m.G0 = b + 160
	return w
J:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + 1
K:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	V = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aC = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[68])))
	W = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[69])))
	bY = *(*int32)(unsafe.Add(a, uint32(W)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bX, W, bY)
	a = m.M
	if s == 0 {
		goto L
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		f = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aD + 1
	f = s
s:
	b2 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[70])))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aH == 0 {
		goto M
	}
	b4 = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, f, aG)
	a = m.M
	e = b4
N:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if e != 0 {
		goto O
	}
	ab = X
	ac = 0
	ad = c
	ae = f
	af = 1417
P:
	if 1073741823 < ab {
		goto t
	}
	bj = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bj
	if bj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
t:
	if ac == 0 {
		g = ad
		h = af
		goto a
	}
	n = ac
	o = ad
	p = af
e:
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		g = o
		h = p
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		g = o
		h = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = o
	h = p
a:
	bm = m.G1
	Fn3811(m, bm+74922, h, bm+1634)
	a = m.M
	r = 0
	v = g
u:
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		goto v
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bo
	if bo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if I == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto j
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if J == 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto k
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if K == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if L == 0 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	if bw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if N == 0 {
		w = r
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bx {
		w = r
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	if by != 0 {
		w = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	w = r
	goto d
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if C == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if B != 0 {
		goto J
	}
	ap = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap + 74951
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bS
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, ap+96562, b+48)
	a = m.M
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A + 74951
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A + 29262
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, A+106450, b+64)
	a = m.M
	goto b
p:
	if l2 != 2 {
		goto I
	}
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 74951
	bH = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, U+96562, b)
	a = m.M
	goto b
q:
	S = 0
	bB = m.G1
	bC = Fn3972(m, l3, l1+l2<<2, b+96, S, b+128, l2, P, bB+74951, S)
	a = m.M
	if bC < S {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aj != 0 {
		al = aj
		goto Q
	}
	bD = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[71])))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	al = x
Q:
	am = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if am != 0 {
		c = am
		goto S
	}
	bE = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[71])))
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < an {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = an + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = y
	c = y
S:
	if 2 <= uint32(l2) {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if bF == 0 {
		ao = l2
		goto w
	}
	T = l2 + 1
	if T == 2 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+128+T<<2)))
	if bG != 0 {
		goto n
	}
	ao = T
	goto w
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	goto q
H:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	goto r
L:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto x
	}
	bZ = m.G20
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aE, b0)
	a = m.M
	if b1 != 0 {
		goto W
	}
	g = c
	h = 1417
	goto a
x:
	aF = Fn3814(m, W)
	a = m.M
	if aF != 0 {
		f = aF
		goto s
	}
	g = c
	h = 1417
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
M:
	b5 = m.Env.PyObject_GetAttr(m, f, aG)
	a = m.M
	e = b5
	goto N
X:
	n = e
	o = c
	p = 1417
	goto e
O:
	if 1073741823 < X {
		goto y
	}
	aI = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = m.G32
	if b6 != b7 {
		goto Y
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ + 1
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aK + 1
aa:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	b8 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[72])))
	if aN == 0 {
		goto ab
	}
	t = q
	j = aN
	aP = b + 96
	u = i
	aQ = 1
ac:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aR + 1
ad:
	k = m.Env.PyObject_Vectorcall(m, t, aP, aQ, j)
	a = m.M
	if u == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto A
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	if k != 0 {
		goto ae
	}
	g = c
	h = 1417
	goto a
af:
	ab = a4
	ac = d
	ad = k
	ae = d
	af = 1420
	goto P
ab:
	aa = 1417
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if bh <= 1073741823 {
		goto ag
	}
	n = q
	o = c
	p = aa
	goto e
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	b9 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[72])))
	if aO == Y {
		goto X
	}
	t = e
	j = aO
	aP = b + 100
	u = Y
	aQ = -2147483648
	goto ac
ae:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	ca = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[73])))
	cb = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if a1 == 0 {
		goto ah
	}
	cc = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, V, a0)
	a = m.M
	d = cc
ai:
	a2 = 1420
	if d != 0 {
		goto aj
	}
	g = k
	h = a2
	goto a
ah:
	cd = m.Env.PyObject_GetAttr(m, V, a0)
	a = m.M
	d = cd
	goto ai
aj:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		a4 = Z
		goto ak
	}
	a3 = Z + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	a4 = a3
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	ce = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[74])))
	if l == 0 {
		goto af
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a5 + 1
al:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[75])))
	H = m.Env.PyObject_VectorcallMethod(m, cg, b+96, int32(-2147483646), l)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if H == 0 {
		g = k
		h = a2
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	be = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if !(bf <= 1073741823) {
		r = be
		v = k
		goto u
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf + 1
	r = bg
	v = k
	goto u
ag:
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		n = q
		o = c
		p = aa
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = q
	o = c
	p = aa
	goto e
}
func Fn4016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a3, b, d, j, v, w, R, x, S, y, a4, a5, a6, a7, z int32
	var T, a8, a9, U, ba, bb, bc, bd, V, be, bf, bg, bh, W, bi, bj int32
	var bk, bl, X, bm, bn, bo, bp, Y, bq, br, bs, A, Z, bt, bu, aa int32
	var bv, bw, ab, k, ac, l, ad, bx, ae, by, af, n, ag, bz, ah, bA int32
	var ai, o, bB, B, bC, C, aj, D, ak, bD, bE, E, al, bF, bG, am int32
	var bH, bI, bJ, bK, an, bL, bM, bN, bO, ao, bP, bQ, bR, bS, ap, bT int32
	var bU, bV, bW, aq, bX, bY, bZ, F, ar, b0, b1, as, b2, b3, at, p int32
	var au, G, av, b4, aw, b5, ax, H, ay, b6, az, b7, aA, q, b8, b9 int32
	var ca, g, h, i, cb, aB, cc, cd, ce, cf, cg, ch, ci, cj, ck, I int32
	var cl, aC, cm, cn, c, J, aD, K, co, e, aE, cp, cq, r, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, L, aQ, aR, aS, aT, N, O int32
	var s, aU, aV, aW, aX, t, cr, cs, ct, P, u, aY, aZ, a0, a1, a2 int32
	var f, cu, cv, cw, cx, cy, cz, cA int64
	_, _ = ca, ct
	Q = 0
	a3 = m.G0
	b = a3 - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Q
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	d = m.G1
	cu = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cA
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == Q {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 40588
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29262
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, q+106450, b)
	a = m.M
c:
	P = 0
q:
	u = *(*int32)(unsafe.Add(a, uint32(b+128+P)))
	if u == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	a0 = P + 4
	if a0 != 52 {
		P = a0
		goto q
	}
	a1 = m.G1
	Fn3811(m, a1+40559, 1593, a1+1634)
	a = m.M
	a2 = 0
r:
	m.G0 = b + 192
	return a2
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 40588
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29262
	cr = m.G16
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, t+106450, b+32)
	a = m.M
	goto c
b:
	cb = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[73])))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+132))
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aC == 0 {
		goto s
	}
	cm = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, I, aB)
	a = m.M
	c = cm
t:
	if c == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		K = J
		goto u
	}
	aD = J + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	K = aD
u:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	co = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[84])))
	if e == 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
w:
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[85])))
	r = m.Env.PyObject_VectorcallMethod(m, cq, b+64, int32(-2147483646), e)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if r == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		N = aN
		goto n
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	N = aP
n:
	O = 0
x:
	s = *(*int32)(unsafe.Add(a, uint32(b+128+O)))
	if s == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	aW = O + 4
	if aW != 52 {
		O = aW
		goto x
	}
	a2 = N
	goto r
f:
	if l2 != 2 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aj {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aj + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ak {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ak + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	bD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bD != 0 {
		goto A
	}
	bE = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[83])))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
A:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bF != 0 {
		goto C
	}
	bG = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < am {
		goto D
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = am + 1
D:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bI
C:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bJ != 0 {
		goto E
	}
	bK = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < an {
		goto F
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = an + 1
F:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bM
E:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bN != 0 {
		goto G
	}
	bO = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ao {
		goto H
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = ao + 1
H:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bQ
G:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bR != 0 {
		goto I
	}
	bS = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ap {
		goto J
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = ap + 1
J:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bU
I:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bV != 0 {
		goto K
	}
	bW = m.G26
	aq = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aq {
		goto L
	}
	bX = m.G26
	*(*int32)(unsafe.Add(a, uint32(bX))) = aq + 1
L:
	bY = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bY
K:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bZ != 0 {
		goto M
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ar {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ar + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = F
M:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b0 != 0 {
		goto O
	}
	b1 = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < as {
		goto P
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = as + 1
P:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b3
O:
	at = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if at != 0 {
		G = at
		goto Q
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = au + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = p
	G = p
Q:
	av = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if av != 0 {
		H = av
		goto S
	}
	b4 = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aw {
		goto T
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = aw + 1
T:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ax
	H = ax
S:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ay != 0 {
		g = ay
		h = H
		i = G
		goto b
	}
	b6 = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < az {
		goto U
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = az + 1
U:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aA
	g = aA
	h = H
	i = G
	goto b
g:
	y = 0
	a4 = m.G1
	a5 = Fn3972(m, l3, l1+l2<<2, b+64, y, b+128, l2, v, a4+40588, y)
	a = m.M
	if a5 < y {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a6 != 0 {
		goto V
	}
	a7 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[83])))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
V:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a8 != 0 {
		goto X
	}
	a9 = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < U {
		goto Y
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = U + 1
Y:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bb
X:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bc != 0 {
		goto Z
	}
	bd = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < V {
		goto aa
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = V + 1
aa:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bf
Z:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bg != 0 {
		goto ab
	}
	bh = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < W {
		goto ac
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = W + 1
ac:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bj
ab:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bk != 0 {
		goto ad
	}
	bl = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < X {
		goto ae
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = X + 1
ae:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bn
ad:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bo != 0 {
		goto af
	}
	bp = m.G26
	Y = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < Y {
		goto ag
	}
	bq = m.G26
	*(*int32)(unsafe.Add(a, uint32(bq))) = Y + 1
ag:
	br = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = br
af:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bs != 0 {
		goto ah
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Z {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Z + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = A
ah:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bt != 0 {
		goto aj
	}
	bu = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < aa {
		goto ak
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = aa + 1
ak:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bw
aj:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ab != 0 {
		l = ab
		goto al
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	l = k
al:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ad != 0 {
		n = ad
		goto an
	}
	bx = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ae {
		goto ao
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ae + 1
ao:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = af
	n = af
an:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ag != 0 {
		o = ag
		goto ap
	}
	bz = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ah {
		goto aq
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = ah + 1
aq:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ai
	o = ai
ap:
	if 1 < uint32(l2) {
		g = o
		h = n
		i = l
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if bB == 0 {
		aX = l2
		goto i
	}
	B = l2 + 1
	if B == 2 {
		g = o
		h = n
		i = l
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b+128+B<<2)))
	if bC == 0 {
		aX = B
		goto i
	}
	g = o
	h = n
	i = l
	goto b
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	goto g
o:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	goto h
s:
	cn = m.Env.PyObject_GetAttr(m, I, aB)
	a = m.M
	c = cn
	goto t
a:
	aT = m.G1
	Fn3811(m, aT+40559, 1809, aT+1634)
	a = m.M
	N = 0
	goto n
v:
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		aR = L
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto a
	}
	aR = aQ
at:
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn4765(m *base.Module, l0 int32) {
	a := m.M
	var bB, bC, bD, bE, bF, bG, bH, b, X, Y, c, Z, aa, d, ab, ac int32
	var e, ad, ae, f, af, ag, g, ah, ai, h, aj, ak, i, al, am, j int32
	var an, ao, k, ap, aq, l, ar, as, n, at, au, o, av, aw, p, ax int32
	var ay, q, az, aA, r, aB, aC, s, aD, aE, t, aF, aG, u, aH, aI int32
	var v, aJ, aK, w, aL, aM, x, aN, aO, y, aP, aQ, z, aR, aS, A int32
	var aT, aU, B, aV, aW, C, aX, aY, D, aZ, a0, E, a1, a2, F, a3 int32
	var a4, G, a5, a6, H, a7, a8, I, a9, ba, J, bb, bc, K, bd, be int32
	var L, bf, bg, N, bh, bi, O, bj, bk, P, bl, bm, Q, bn, bo, R int32
	var bp, bq, S, br, bs, T, bt, bu, U, bv, bw, V, bx, by, bI, bz int32
	var W, bJ, bA, bK int32
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+196))
	if bC == 0 {
		goto a
	}
	bD = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if bD != 0 {
		goto a
	}
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	if bG != bE+2502 {
		goto a
	}
	bH = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if bH != 0 {
		goto U
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto q
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if G == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ba
	if ba != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if J == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto I
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	if bc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if K == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if L == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if N == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto L
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if O == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto M
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if P == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if Q == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bn {
		goto O
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bo
	if bo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if R == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bp {
		goto P
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bq
	if bq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if S == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		goto Q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	if bs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if T == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if U == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bv {
		goto S
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bw
	if bw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if V == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bx {
		goto T
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = by
	if by != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	bI = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[86])))
	if 7 < W {
		goto V
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	if bJ != 196 {
		goto V
	}
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[86]))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(bA+943364+W<<2+3644))) = l0
	return
U:
	return
V:
	bK = *(*int32)(unsafe.Add(a, uint32(bz)+160))
	m.T0[bK].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto U
}
func Fn6420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if F == 0 {
		goto p
	}
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, F, l2)
	a = m.M
	if G != 0 {
		b = G
		goto a
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if H == 0 {
		goto q
	}
	I = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, H, l2)
	a = m.M
	if I != 0 {
		b = I
		goto a
	}
q:
	b = 0
a:
	return b
}
func Fn6800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, b, ae, bA, D, af, O, ag, P, ah, Q, bB, bC, R, ai, S int32
	var aj, E, bD, bE, bF, T, bG, bH, ak, U, V, al, bI, am, an, W int32
	var p, q, bJ, bK, bL, bM, ao, d, ap, n, aq, bN, X, bO, v, ar int32
	var as, bP, bQ, bR, at, k, Y, au, F, av, w, bS, c, aw, ax, ay int32
	var az, bT, Z, bU, x, aA, aB, bV, bW, bX, aC, r, bY, bZ, h, aD int32
	var aE, aF, aG, b0, b1, aH, b2, aa, b3, y, aI, aJ, b4, b5, b6, aK int32
	var j, b7, b8, ab, ac, aL, aM, aN, aO, z, s, aP, aQ, aR, i, aS int32
	var aT, aU, aV, aW, aX, b9, ca, G, aY, ad, aZ, a0, a1, a2, a3, l int32
	var o, a4, cb, cc, H, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, e, f, g, bl, A, t, u, bm, bn, bo, bp int32
	var I, bq, br, J, bs, bt, B, K, cd, ce, cf, L, bu, bv, N, bw int32
	var bx, by, C int32
	var cg int64
	_, _ = bF, cf
	bz = m.G0
	b = bz - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ae = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	cg = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cg
	if l3 == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto m
	}
	af = l1 + l2<<2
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
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 67384
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 29262
	bD = m.G16
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, E+106450, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bw {
		goto h
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bx
	if bx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	by = m.G1
	Fn6255(m, by+67368, 998, by+2714)
	a = m.M
	C = 0
e:
	m.G0 = b + 80
	return C
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bu {
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bv
	if bv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 67384
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 29262
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, K+106450, b+32)
	a = m.M
	goto c
K:
	B = p + 2
	goto b
L:
	B = p + 3
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
M:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aq = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[89])))
	X = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[90])))
	bO = *(*int32)(unsafe.Add(a, uint32(X)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bN, X, bO)
	a = m.M
	if v == 0 {
		goto N
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		k = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ar + 1
	k = v
o:
	Y = 0
	au = m.Env.PySequence_Contains(m, d, k)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if au < Y {
		goto O
	}
	if 1073741823 < F {
		goto p
	}
	av = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if au == 1 {
		goto P
	}
	l = d
	o = 0
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a4 + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	H = m.Env.PyObject_VectorcallMethod(m, cc, b+56, int32(-2147483646), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if H != 0 {
		goto R
	}
	e = l
	f = o
	g = 1004
a:
	bl = m.G1
	Fn6255(m, bl+67368, g, bl+2714)
	a = m.M
	A = e
	t = 0
	u = f
r:
	if u == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		goto s
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bp
	if bp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		goto j
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = br
	if br != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		C = t
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		C = t
		goto e
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		C = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	C = t
	goto e
t:
	ak = (2 - l2) & 3
	if ak == 0 {
		W = l2
		goto S
	}
	U = l2
	V = b + 72 + l2<<2
	al = ak
T:
	bI = *(*int32)(unsafe.Add(a, uint32(V)))
	if bI == 0 {
		B = U
		goto b
	}
	am = U + 1
	an = al + -1
	if an != 0 {
		U = am
		V = V + 4
		al = an
		goto T
	}
	W = am
S:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = W
	q = b + 72 + W<<2
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if bJ == 0 {
		B = p
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bK != 0 {
		goto V
	}
	B = p + 1
	goto b
H:
	T = 0
	bG = m.G1
	bH = Fn6687(m, l3, af, b+56, T, b+72, l2, D, bG+67384, T)
	a = m.M
	if bH < T {
		goto c
	}
	goto t
m:
	if l2 != 2 {
		goto J
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	goto f
n:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = 0
	bB = m.G1
	bC = Fn6687(m, l3, af, b+56, Q, b+72, l2, D, bB+67384, Q)
	a = m.M
	if bC < Q {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
I:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto n
V:
	bL = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bL == 0 {
		goto K
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bM == 0 {
		goto L
	}
	ao = p + 4
	if ao != 2 {
		p = ao
		q = q + 16
		goto U
	}
	goto f
u:
	e = d
	f = 0
	g = 999
	goto a
N:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto aa
	}
	bP = m.G20
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, as, bQ)
	a = m.M
	if bR == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	at = Fn6258(m, X)
	a = m.M
	if at == 0 {
		goto u
	}
	k = at
	goto o
v:
	e = c
	f = h
	g = 1003
	goto a
w:
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	e = bi
	f = 0
	g = bk
	goto a
ab:
	bg = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	bh = 1001
	if bg != 0 {
		e = c
		f = w
		g = bh
		goto a
	}
	bi = c
	bj = c
	bk = bh
	goto w
x:
	e = c
	f = bf
	g = 1001
	goto a
y:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be <= 1073741823 {
		goto ab
	}
	bf = w
	goto x
O:
	if F <= 1073741823 {
		goto ac
	}
	e = d
	f = Y
	g = 999
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	bS = m.G9
	c = Fn6235(m, bS, b+60, -2147483647, w)
	a = m.M
	if c == 0 {
		e = d
		f = w
		g = 1000
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
ad:
	az = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[89])))
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[90])))
	bU = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bT, Z, bU)
	a = m.M
	if x == 0 {
		goto ae
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		r = x
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
	r = x
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, bZ, b+56, int32(-2147483646), int32(0))
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto C
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	if h != 0 {
		goto af
	}
	bf = 0
	goto x
ae:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto ag
	}
	bV = m.G20
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, aB, bW)
	a = m.M
	if bX == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aC = Fn6258(m, Z)
	a = m.M
	if aC == 0 {
		goto y
	}
	r = aC
	goto A
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+87)))
	if b1&32 == 0 {
		l = c
		o = h
		goto g
	}
	aH = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[89])))
	aa = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[93])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, b2, aa, b3)
	a = m.M
	if y == 0 {
		goto ah
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		j = y
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aI + 1
	j = y
D:
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b8 = m.G32
	if b7 == b8 {
		goto ai
	}
	z = j
	s = 0
	aP = b + 60
	aQ = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aR = 0
	i = Fn6235(m, z, aP, aQ, aR)
	a = m.M
	if s == aR {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto E
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	aW = 1003
	if i != 0 {
		goto ak
	}
	e = c
	f = h
	g = aW
	goto a
ah:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto al
	}
	b4 = m.G20
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, aJ, b5)
	a = m.M
	if b6 == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aK = Fn6258(m, aa)
	a = m.M
	if aK == 0 {
		goto v
	}
	j = aK
	goto D
ai:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aL {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aL + 1
am:
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aM + 1
an:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto F
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	z = ab
	s = ac
	aP = b + 56
	aQ = 2
	goto aj
ak:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aX + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	G = m.Env.PyObject_VectorcallMethod(m, ca, b+56, int32(-2147483646), int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto l
	}
	ad = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		a0 = ad
		goto ap
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ
ap:
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if G == 0 {
		e = c
		f = h
		g = aW
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		l = c
		o = h
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		l = c
		o = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	l = c
	o = h
	goto g
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	a9 = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if !(ba <= 1073741823) {
		A = l
		t = a9
		u = o
		goto r
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba + 1
	A = l
	t = bb
	u = o
	goto r
ac:
	bc = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	bd = 999
	if bc == 0 {
		bi = d
		bj = k
		bk = bd
		goto w
	}
	e = d
	f = Y
	g = bd
	goto a
}
func Fn6923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, bJ, b, an, B, ao, U, ap, V, aq, W, ar, X, bK, bL, Y int32
	var as, Z, at, aa, au, C, bM, bN, bO, ab, bP, bQ, av, aw, ac, ad int32
	var bR, ae, af, l, n, bS, bT, bU, bV, ax, bW, bX, h, ay, bY, i int32
	var az, bZ, b0, c, aA, aB, aC, aD, aE, aF, b1, b2, aG, aH, D, aI int32
	var b3, ag, E, aJ, b4, aK, ah, aL, aM, q, b5, b6, b7, b8, aN, aO int32
	var b9, ca, cb, F, aP, G, aQ, ai, aR, aS, aT, aj, aU, r, s, t int32
	var aV, aW, d, aX, aY, cc, cd, H, j, aZ, ce, o, cf, u, cg, ch int32
	var a0, a1, a2, a3, a4, a5, e, f, k, p, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, I, ak, al, bf, bg, ci, cj, ck, cl, cm, J, K, v int32
	var L, bh, bi, bj, bk, bl, w, x, y, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, g, N, bw, bx, O, by, bz, P, bA, bB, z, Q, cn int32
	var co, cp, R, bC, bD, S, bE, bF, T, bG, bH, bI, A int32
	var cq, cr int64
	_, _, _, _, _ = bO, b8, cb, cm, cp
	am = 0
	bJ = m.G0
	b = bJ - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	an = m.G1
	cq = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cr
	if l3 == am {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto q
	}
	ao = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 4932
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C + 29262
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, C+106450, b+48)
	a = m.M
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if S == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if T == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	bI = m.G1
	Fn6255(m, bI+4896, 2520, bI+2714)
	a = m.M
	A = 0
d:
	m.G0 = b + 144
	return A
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if R == 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bC {
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bD
	if bD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q + 4932
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q + 29262
	cn = m.G16
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, Q+106450, b+80)
	a = m.M
	goto b
K:
	z = n + 2
	goto a
L:
	z = n + 3
	goto a
M:
	z = l2 + ad
	goto a
e:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+132))
	h = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ay + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	bY = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[96])))
	if i == 0 {
		aE = h
		goto O
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = az + 1
P:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[97])))
	c = m.Env.PyObject_VectorcallMethod(m, b0, b+112, int32(-2147483646), i)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if c != 0 {
		goto Q
	}
	aE = 0
O:
	J = aE
	K = 0
v:
	v = 0
	if J == v {
		w = K
		x = v
		y = v
		goto R
	}
	L = J
	bh = K
	bi = v
	bj = v
S:
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto w
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	w = bh
	x = bj
	y = bi
R:
	if w == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if x == 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		goto m
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	bs = m.G1
	Fn6255(m, bs+4896, 2521, bs+2714)
	a = m.M
	g = 0
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if N == 0 {
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bw {
		goto n
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bx
	if bx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if O == 0 {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto o
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if P == 0 {
		A = g
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bA {
		A = g
		goto d
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		A = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	A = g
	goto d
x:
	av = 3
	aw = l2 & av
	if aw == av {
		af = l2
		goto T
	}
	ac = b + 128 + l2<<2
	ad = 0
U:
	bR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bR == 0 {
		goto M
	}
	ae = ad + 1
	if aw^ae != 3 {
		ac = ac + 4
		ad = ae
		goto U
	}
	af = l2 + ae
T:
	if uint32(l2) < 3 {
		goto e
	}
	l = b + 128 + af<<2
	n = af
V:
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if bS == 0 {
		z = n
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bT != 0 {
		goto W
	}
	z = n + 1
	goto a
H:
	ab = 0
	bP = m.G1
	bQ = Fn6687(m, l3, ao, b+112, ab, b+128, l2, B, bP+4932, ab)
	a = m.M
	if bQ < ab {
		goto b
	}
	goto x
q:
	if l2 != 3 {
		goto J
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	goto e
r:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ar {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ar + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	X = 0
	bK = m.G1
	bL = Fn6687(m, l3, ao, b+112, X, b+128, l2, B, bK+4932, X)
	a = m.M
	if bL < X {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto x
s:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aq + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	goto r
I:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	goto s
W:
	bU = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bU == 0 {
		goto K
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bV == 0 {
		goto L
	}
	ax = n + 4
	if ax != 3 {
		l = l + 16
		n = ax
		goto V
	}
	goto e
g:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto y
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bv = m.G1
	Fn6255(m, bv+4896, 2521, bv+2714)
	a = m.M
	g = 0
	goto f
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G13
	if aF == b1 {
		goto ad
	}
	b2 = m.G11
	if aF != b2 {
		goto ae
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aG != 3 {
		q = aG
		goto z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aI {
		ag = aH
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aI + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = b3
af:
	E = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aJ {
		aK = ag
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aJ + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = b4
ag:
	ah = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aL <= 1073741823 {
		aS = E
		aT = D
		aj = ah
		aU = aL
		goto A
	}
	r = E
	s = D
	t = ah
B:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		e = r
		f = s
		k = t
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW == 0 {
		a2 = r
		a3 = s
		a4 = c
		a5 = t
		goto C
	}
	e = r
	f = s
	k = t
h:
	p = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if p == 0 {
		goto ah
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a6 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = f
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a7 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = e
ak:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		g = p
		goto f
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		g = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = p
	goto f
p:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	ci = Fn6738(m)
	a = m.M
	if ci != 0 {
		J = I
		K = j
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	cj = m.G1
	ck = m.G34
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, cj+55352, b+32)
	a = m.M
	J = I
	K = j
	goto v
C:
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	e = a2
	f = a3
	k = a5
	goto h
ae:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto G
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(cd)+112))
	j = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if j != 0 {
		goto al
	}
	aZ = 0
	I = aZ
	ak = cc + 29262
	al = aZ
	goto p
A:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU + 1
	r = aS
	s = aT
	t = aj
	goto B
am:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aP {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aP + 1
an:
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aQ + 1
ao:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741824 <= aR {
		r = G
		s = F
		t = ai
		goto B
	}
	aS = G
	aT = F
	aj = ai
	aU = aR
	goto A
z:
	if q < 4 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	b5 = m.G1
	b6 = m.G34
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, b5+106534, b)
	a = m.M
	goto g
ad:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aM == 3 {
		goto am
	}
	q = aM
	goto z
ap:
	if q < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	aN = m.G1
	if q == 1 {
		goto aq
	}
	aO = 29262
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN + aO
	b9 = m.G34
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, aN+55352, b+16)
	a = m.M
	goto g
aq:
	aO = 107070
	goto ar
al:
	ce = m.G1
	o = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if o == 0 {
		I = 0
		ak = ce + 107070
		al = 1
		goto p
	}
	cf = m.G1
	u = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if u == 0 {
		I = o
		ak = cf + 29262
		al = 2
		goto p
	}
	cg = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ch = Fn6741(m, cg, 3)
	a = m.M
	if ch < 0 {
		L = o
		bh = j
		bi = u
		bj = d
		goto S
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		e = o
		f = j
		k = u
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		e = o
		f = j
		k = u
		goto h
	}
	a2 = o
	a3 = j
	a4 = d
	a5 = u
	goto C
ah:
	a8 = m.G1
	Fn6255(m, a8+4896, 2522, a8+2714)
	a = m.M
	goto ak
}
func Fn7260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, bt, b, K, L, N, V, bu, bv, W, bw, X, bx, Y, f, Z int32
	var by, aa, bz, ab, O, ac, bA, ad, bB, ae, P, bC, Q, af, bD, bE int32
	var bF, bG, bH, R, bI, bJ, bK, bL, v, bM, bN, bO, w, bP, bQ, bR int32
	var x, ag, ah, y, ai, aj, z, ak, al, A, am, an, B, ao, ap, aq int32
	var ar, c, bS, S, bT, o, as, at, bU, bV, bW, au, g, bX, bY, C int32
	var j, av, aw, ax, ay, bZ, az, T, b0, aA, k, p, q, aB, aC, aD int32
	var l, aE, aF, aG, aH, aI, aJ, b1, aK, b2, aL, b3, b4, aM, aN, aO int32
	var b5, b6, b7, b8, aP, aQ, aR, aS, aT, b9, aU, ca, aV, cb, cc, i int32
	var cd, aW, ce, aX, cf, cg, h, aY, aZ, r, d, ch, a0, ci, a1, cj int32
	var ck, a2, a3, a4, cl, a5, cm, a6, cn, co, a7, a8, a9, ba, s, t int32
	var bb, bc, D, E, bd, be, bf, bg, e, bh, n, F, bi, bj, G, bk int32
	var bl, H, bm, bn, I, bo, bp, J, bq, br, u int32
	var bs, cp, cq, cr int64
	_, _, _, _ = bH, bL, bO, bR
	U = 0
	bt = m.G0
	b = bt - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	K = m.G1
	cp = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cr
	if l3 == U {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 107070
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, v+106450, b+16)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if y == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if z == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if A == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if B == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	aq = m.G1
	Fn7155(m, aq+85950, 72, aq+2472)
	a = m.M
	u = 0
e:
	m.G0 = b + 160
	return u
H:
	ar = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[102])))
	S = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[103])))
	bT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bS, S, bT)
	a = m.M
	if o == 0 {
		goto I
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		g = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = as + 1
	g = o
r:
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bY = m.G32
	if bX != bY {
		goto J
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
K:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
L:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	bZ = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[104])))
	if az == 0 {
		goto M
	}
	k = az
	p = C
	q = j
	aB = b + 96
	aC = 1
N:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
O:
	l = m.Env.PyObject_Vectorcall(m, p, aB, aC, k)
	a = m.M
	if q == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if l != 0 {
		goto P
	}
	e = 80
a:
	bh = m.G1
	Fn7155(m, bh+85950, e, bh+2472)
	a = m.M
	n = 0
v:
	F = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if F == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if G == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if H == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if I == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if J == 0 {
		u = n
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		u = n
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		u = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	u = n
	goto e
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if x == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 107070
	bP = m.G16
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, w+106450, b+48)
	a = m.M
	goto b
p:
	if l2 != 1 {
		goto G
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 86927
	bI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, R+96562, b)
	a = m.M
	goto b
q:
	bu = m.G1
	bv = Fn7261(m, l3, l1+l2<<2, b+96, b+128, l2, L, bu+86927)
	a = m.M
	if bv < 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if W != 0 {
		f = W
		goto R
	}
	bw = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < X {
		goto S
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = X + 1
S:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	f = Y
R:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Z != 0 {
		O = Z
		goto T
	}
	by = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < aa {
		goto U
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = aa + 1
U:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	O = ab
T:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ac != 0 {
		P = ac
		goto V
	}
	bA = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ad {
		goto W
	}
	bB = m.G26
	*(*int32)(unsafe.Add(a, uint32(bB))) = ad + 1
W:
	ae = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	P = ae
V:
	if l2 != 0 {
		goto X
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bC == 0 {
		goto Q
	}
X:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if Q != 0 {
		goto H
	}
	af = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, af+96562, b+80)
	a = m.M
	goto b
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	goto q
I:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto w
	}
	bU = m.G20
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, at, bV)
	a = m.M
	if bW != 0 {
		goto Z
	}
	e = 80
	goto a
w:
	au = Fn7158(m, S)
	a = m.M
	if au != 0 {
		g = au
		goto r
	}
	e = 80
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
x:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	e = bg
	goto a
y:
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		e = E
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		e = E
		goto a
	}
	bf = D
	bg = E
	goto x
o:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		e = t
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bc
	if bc != 0 {
		e = t
		goto a
	}
	bf = s
	bg = t
	goto x
z:
	if aS == 0 {
		goto aa
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aT + 1
	d = f
c:
	ch = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[105])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if a1 == 0 {
		goto ab
	}
	cj = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, d)
	a = m.M
	a2 = cj
ac:
	if 0 <= a2 {
		goto ad
	}
	D = d
	E = 81
	goto y
ae:
	s = g
	t = 80
	goto o
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	s = C
	t = 80
	goto o
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	b0 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[104])))
	if aA == T {
		goto ae
	}
	k = aA
	p = g
	q = T
	aB = b + 100
	aC = -2147483648
	goto N
P:
	b1 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[106])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b2)+76))
	if aL == 0 {
		goto af
	}
	b3 = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, l)
	a = m.M
	aM = b3
ag:
	if 0 <= aM {
		goto ah
	}
	D = l
	E = 80
	goto y
af:
	b4 = m.Env.PyObject_SetAttr(m, c, aK, l)
	a = m.M
	aM = b4
	goto ag
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	b5 = m.G26
	if f == b5 {
		goto C
	}
	b6 = m.G14
	if f == b6 {
		goto C
	}
	b7 = m.G5
	if f != b7 {
		goto ai
	}
C:
	b8 = m.G26
	aS = base.B2i32(f == b8)
	goto z
ai:
	aP = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aP {
		aS = aP
		goto z
	}
	e = 81
	goto a
aa:
	b9 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[107])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aV == 0 {
		goto aj
	}
	cb = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	i = cb
ak:
	if i != 0 {
		goto al
	}
	e = 81
	goto a
aj:
	cc = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	i = cc
	goto ak
al:
	cd = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[108])))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aX == 0 {
		goto am
	}
	cf = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, i, aW)
	a = m.M
	h = cf
an:
	if h != 0 {
		goto ao
	}
	s = i
	t = 81
	goto o
am:
	cg = m.Env.PyObject_GetAttr(m, i, aW)
	a = m.M
	h = cg
	goto an
ao:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	if r == 1073741823 {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if r != 0 {
		d = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = h
	goto c
ab:
	ck = m.Env.PyObject_SetAttr(m, c, a0, d)
	a = m.M
	a2 = ck
	goto ac
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cl = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[109])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cm)+76))
	if a6 == 0 {
		goto ap
	}
	cn = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, P)
	a = m.M
	a7 = cn
aq:
	if 0 <= a7 {
		goto ar
	}
	e = 82
	goto a
ap:
	co = m.Env.PyObject_SetAttr(m, c, a5, P)
	a = m.M
	a7 = co
	goto aq
ar:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		n = a8
		goto v
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	n = ba
	goto v
}
func Fn7269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bU, b, bV, e, bW, ak, bX, bY, bZ, b0, al, U, b1, am, b2, b3 int32
	var g, an, ao, ap, b4, b5, aq, ar, V, as, at, au, av, b6, W, b7 int32
	var u, aw, ax, b8, b9, ca, ay, i, cb, cc, X, Y, az, aA, aB, aC int32
	var v, aD, s, aE, cd, d, aF, aG, aH, aI, aJ, ce, cf, aK, aL, H int32
	var aM, cg, aN, Z, aO, aP, w, ch, ci, cj, ck, aQ, aR, aS, cl, cm int32
	var cn, I, aT, aa, aU, aV, aW, ab, x, y, aX, aY, f, aZ, a0, co int32
	var ac, j, z, cp, cq, a1, a2, a3, a4, a5, A, B, C, cr, cs, ct int32
	var cu, a6, a7, D, cv, cw, cx, cy, a8, a9, E, cz, cA, cB, cC, ba int32
	var bb, cD, cE, k, cF, bc, ad, cG, bd, cH, cI, h, cJ, cK, cL, cM int32
	var be, cN, cO, ae, af, bf, bg, bh, bi, t, bj, bk, J, cP, cQ, cR int32
	var l, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, K, bx, ag int32
	var cS, cT, F, L, ah, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, cU int32
	var bI, bJ, cV, cW, cX, N, O, P, ai, Q, R, S, T, bK, bL, n int32
	var o, p, bM, bN, bO, bP, q, r, bQ, bR, c, aj, cY, bS, G, bT int32
	_, _, _ = ck, cn, cX
	bU = m.G0
	b = bU - 64
	m.G0 = b
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bV != 0 {
		bT = 0
		goto F
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bW = m.G5
	if l2 == bW {
		goto G
	}
	ak = 94
	if l2 == 0 {
		c = ak
		goto a
	}
	bX = m.G1
	bY = m.G16
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+68036)
	a = m.M
	c = ak
a:
	aj = 0
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cY == aj {
		G = aj
		goto c
	}
	bS = m.G1
	Fn7273(m)
	a = m.M
	Fn7155(m, bS+94558, c, bS+2472)
	a = m.M
	G = aj
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7167(m, l0)
	a = m.M
	bT = G
F:
	m.G0 = b + 64
	return bT
G:
	b0 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[110])))
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if am == 0 {
		goto H
	}
	b2 = m.T0[am].(func(*base.Module, int32, int32) int32)(m, U, al)
	a = m.M
	g = b2
I:
	an = 97
	if g == 0 {
		c = an
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
J:
	ap = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	aq = m.Env.PyObject_VectorcallMethod(m, b5, b+52, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto f
	}
	V = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		at = V
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto f
	}
	at = as
K:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if aq == 0 {
		c = an
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq
	av = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[102])))
	W = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[113])))
	b7 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, b6, W, b7)
	a = m.M
	if u == 0 {
		goto L
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		i = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aw + 1
	i = u
k:
	cb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cc = m.G32
	if cb == cc {
		goto M
	}
	v = i
	aD = b + 56
	s = 0
	aE = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	cd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd
	d = Fn7159(m, v, aD, aE)
	a = m.M
	if s == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if d != 0 {
		goto O
	}
	c = 98
	goto a
H:
	b3 = m.Env.PyObject_GetAttr(m, U, al)
	a = m.M
	g = b3
	goto I
L:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto m
	}
	b8 = m.G20
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, ax, b9)
	a = m.M
	if ca != 0 {
		goto P
	}
	c = 98
	goto a
m:
	ay = Fn7158(m, W)
	a = m.M
	if ay != 0 {
		i = ay
		goto k
	}
	c = 98
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
M:
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aA {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aA + 1
R:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	v = X
	aD = b + 52
	s = Y
	aE = 2
	goto N
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = m.G13
	if aJ == ce {
		goto S
	}
	cf = m.G11
	if aJ != cf {
		goto T
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK != 2 {
		w = aK
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aM {
		aN = aL
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aM + 1
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = cg
U:
	Z = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aO <= 1073741823 {
		aV = H
		aW = aO
		ab = Z
		goto p
	}
	x = H
	y = Z
q:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		A = x
		B = y
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY == 0 {
		a3 = x
		a4 = d
		a5 = y
		goto r
	}
	A = x
	B = y
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cr = m.G26
	if C == cr {
		goto s
	}
	cs = m.G14
	if C == cs {
		goto s
	}
	ct = m.G5
	if C != ct {
		goto V
	}
s:
	cu = m.G26
	a7 = base.B2i32(C == cu)
W:
	if a7 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cv = m.G26
	if D == cv {
		goto t
	}
	cw = m.G14
	if D == cw {
		goto t
	}
	cx = m.G5
	if D != cx {
		goto X
	}
t:
	cy = m.G26
	a9 = base.B2i32(D == cy)
Y:
	if a9 == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cz = m.G26
	if E == cz {
		goto u
	}
	cA = m.G14
	if E == cA {
		goto u
	}
	cB = m.G5
	if E != cB {
		goto Z
	}
u:
	cC = m.G26
	bb = base.B2i32(E == cC)
aa:
	if bb == 0 {
		goto h
	}
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[114])))
	k = Fn7149(m, cE)
	a = m.M
	if k != 0 {
		goto ab
	}
	c = 104
	goto a
b:
	bQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bQ {
		c = r
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bR
	if bR != 0 {
		c = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = r
	goto a
e:
	if o == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if p == 0 {
		c = n
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		c = n
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = n
	goto a
v:
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bK {
		n = R
		o = S
		p = T
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	if bL != 0 {
		n = R
		o = S
		p = T
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	n = R
	o = S
	p = T
	goto e
j:
	ai = 0
	if N == ai {
		n = O
		o = P
		p = ai
		goto e
	}
	Q = N
	R = O
	S = P
	T = ai
	goto v
w:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	bG = 98
	bH = 0
	cU = Fn7272(m)
	a = m.M
	if cU != 0 {
		N = j
		O = bG
		P = bH
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD
	bI = m.G1
	if j != 0 {
		goto ac
	}
	bJ = 29262
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI + bJ
	cV = m.G34
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, bI+55352, b+32)
	a = m.M
	N = j
	O = bG
	P = bH
	goto j
r:
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	A = a3
	B = a5
	goto d
T:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto ae
	}
	q = d
	r = 98
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aW + 1
	x = aV
	y = ab
	goto q
af:
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aT {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aT + 1
ag:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741824 <= aU {
		x = I
		y = aa
		goto q
	}
	aV = I
	aW = aU
	ab = aa
	goto p
o:
	if w < 3 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ch = m.G1
	ci = m.G34
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, ch+106534, b)
	a = m.M
	q = d
	r = 98
	goto b
S:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aP == 2 {
		goto af
	}
	w = aP
	goto o
ah:
	aQ = 98
	if w < 0 {
		q = d
		r = aQ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	aR = m.G1
	if w == 1 {
		goto ai
	}
	aS = 29262
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR + aS
	cl = m.G34
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, aR+55352, b+16)
	a = m.M
	q = d
	r = aQ
	goto b
ai:
	aS = 107070
	goto aj
ae:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto y
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	co = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(co)+112))
	j = m.T0[ac].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if j == 0 {
		bD = 0
		goto w
	}
	z = m.T0[ac].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if z == 0 {
		bD = 1
		goto w
	}
	cp = m.T0[ac].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cq = Fn7271(m, cp, 2)
	a = m.M
	if !(0 <= cq) {
		Q = j
		R = 98
		S = z
		T = f
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		A = j
		B = z
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		A = j
		B = z
		goto d
	}
	a3 = j
	a4 = f
	a5 = z
	goto r
V:
	a6 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if 0 <= a6 {
		a7 = a6
		goto W
	}
	c = 99
	goto a
z:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto A
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if bu == 0 {
		goto ak
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bx + 1
al:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[115])))
	F = m.Env.PyObject_VectorcallMethod(m, cT, b+52, int32(-2147483647), ag)
	a = m.M
	Fn7137(m, K)
	a = m.M
	L = 101
	if F == ag {
		c = L
		goto a
	}
	ah = 0
	Fn7187(m, F, ah, ah, ah)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		c = L
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		c = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = L
	goto a
ab:
	cN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cO = m.G32
	if cN == cO {
		goto am
	}
	t = k
	bj = b + 56
	bk = -2147483648
	J = 0
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	cP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cQ
	cR = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[116])))
	if l == 0 {
		bs = t
		bt = J
		goto ao
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bl + 1
ap:
	bm = m.Env.PyObject_Vectorcall(m, t, bj, bk, l)
	a = m.M
	Fn7137(m, J)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bn {
		goto B
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	if bo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		goto C
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bq
	if bq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	if bm != 0 {
		G = bm
		goto c
	}
	br = 0
	bs = br
	bt = br
ao:
	N = bs
	O = 104
	P = bt
	goto j
h:
	cF = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[109])))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cG = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bd == 0 {
		goto aq
	}
	cH = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, ad, bc)
	a = m.M
	h = cH
ar:
	if h != 0 {
		goto as
	}
	c = 100
	goto a
X:
	a8 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if 0 <= a8 {
		a9 = a8
		goto Y
	}
	c = 99
	goto a
Z:
	ba = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= ba {
		bb = ba
		goto aa
	}
	c = 99
	goto a
aq:
	cI = m.Env.PyObject_GetAttr(m, ad, bc)
	a = m.M
	h = cI
	goto ar
as:
	cJ = m.G26
	if h == cJ {
		goto D
	}
	cK = m.G14
	if h == cK {
		goto D
	}
	cL = m.G5
	if h != cL {
		goto at
	}
D:
	cM = m.G26
	bu = base.B2i32(h == cM)
	goto z
at:
	be = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= be {
		bu = be
		goto z
	}
	q = h
	r = 100
	goto b
am:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bf {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bf + 1
au:
	bg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bg {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bg + 1
av:
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto E
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	t = ae
	bj = b + 52
	bk = 1
	J = af
	goto an
ak:
	bA = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < bB {
		G = bA
		goto c
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB + 1
	G = bC
	goto c
ac:
	bJ = 107070
	goto ad
}
func Fn7544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, bt, b, K, L, N, V, bu, bv, W, bw, X, bx, Y, f, Z int32
	var by, aa, bz, ab, O, ac, bA, ad, bB, ae, P, bC, Q, af, bD, bE int32
	var bF, bG, bH, R, bI, bJ, bK, bL, v, bM, bN, bO, w, bP, bQ, bR int32
	var x, ag, ah, y, ai, aj, z, ak, al, A, am, an, B, ao, ap, aq int32
	var ar, c, bS, S, bT, o, as, at, bU, bV, bW, au, g, bX, bY, C int32
	var j, av, aw, ax, ay, bZ, az, T, b0, aA, k, p, q, aB, aC, aD int32
	var l, aE, aF, aG, aH, aI, aJ, b1, aK, b2, aL, b3, b4, aM, aN, aO int32
	var b5, b6, b7, b8, aP, aQ, aR, aS, aT, b9, aU, ca, aV, cb, cc, i int32
	var cd, aW, ce, aX, cf, cg, h, aY, aZ, r, d, ch, a0, ci, a1, cj int32
	var ck, a2, a3, a4, cl, a5, cm, a6, cn, co, a7, a8, a9, ba, s, t int32
	var bb, bc, D, E, bd, be, bf, bg, e, bh, n, F, bi, bj, G, bk int32
	var bl, H, bm, bn, I, bo, bp, J, bq, br, u int32
	var bs, cp, cq, cr int64
	_, _, _, _ = bH, bL, bO, bR
	U = 0
	bt = m.G0
	b = bt - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	K = m.G1
	cp = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cr
	if l3 == U {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 107070
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, v+106450, b+16)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if y == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if z == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if A == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if B == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	aq = m.G1
	Fn7457(m, aq+83324, 22, aq+2538)
	a = m.M
	u = 0
e:
	m.G0 = b + 160
	return u
H:
	ar = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[121])))
	S = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[122])))
	bT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bS, S, bT)
	a = m.M
	if o == 0 {
		goto I
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		g = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = as + 1
	g = o
r:
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bY = m.G32
	if bX != bY {
		goto J
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
K:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
L:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	bZ = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[123])))
	if az == 0 {
		goto M
	}
	k = az
	p = C
	q = j
	aB = b + 96
	aC = 1
N:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
O:
	l = m.Env.PyObject_Vectorcall(m, p, aB, aC, k)
	a = m.M
	if q == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if l != 0 {
		goto P
	}
	e = 74
a:
	bh = m.G1
	Fn7457(m, bh+83324, e, bh+2538)
	a = m.M
	n = 0
v:
	F = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if F == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if G == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if H == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if I == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if J == 0 {
		u = n
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		u = n
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		u = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	u = n
	goto e
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if x == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 107070
	bP = m.G16
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, w+106450, b+48)
	a = m.M
	goto b
p:
	if l2 != 1 {
		goto G
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 86927
	bI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, R+96562, b)
	a = m.M
	goto b
q:
	bu = m.G1
	bv = Fn7545(m, l3, l1+l2<<2, b+96, b+128, l2, L, bu+86927)
	a = m.M
	if bv < 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if W != 0 {
		f = W
		goto R
	}
	bw = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < X {
		goto S
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = X + 1
S:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	f = Y
R:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Z != 0 {
		O = Z
		goto T
	}
	by = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < aa {
		goto U
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = aa + 1
U:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	O = ab
T:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ac != 0 {
		P = ac
		goto V
	}
	bA = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ad {
		goto W
	}
	bB = m.G26
	*(*int32)(unsafe.Add(a, uint32(bB))) = ad + 1
W:
	ae = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	P = ae
V:
	if l2 != 0 {
		goto X
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bC == 0 {
		goto Q
	}
X:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if Q != 0 {
		goto H
	}
	af = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, af+96562, b+80)
	a = m.M
	goto b
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	goto q
I:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto w
	}
	bU = m.G20
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, at, bV)
	a = m.M
	if bW != 0 {
		goto Z
	}
	e = 74
	goto a
w:
	au = Fn7459(m, S)
	a = m.M
	if au != 0 {
		g = au
		goto r
	}
	e = 74
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
x:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	e = bg
	goto a
y:
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		e = E
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		e = E
		goto a
	}
	bf = D
	bg = E
	goto x
o:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		e = t
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bc
	if bc != 0 {
		e = t
		goto a
	}
	bf = s
	bg = t
	goto x
z:
	if aS == 0 {
		goto aa
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aT + 1
	d = f
c:
	ch = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[124])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if a1 == 0 {
		goto ab
	}
	cj = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, d)
	a = m.M
	a2 = cj
ac:
	if 0 <= a2 {
		goto ad
	}
	D = d
	E = 77
	goto y
ae:
	s = g
	t = 74
	goto o
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	s = C
	t = 74
	goto o
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	b0 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[123])))
	if aA == T {
		goto ae
	}
	k = aA
	p = g
	q = T
	aB = b + 100
	aC = -2147483648
	goto N
P:
	b1 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[125])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b2)+76))
	if aL == 0 {
		goto af
	}
	b3 = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, l)
	a = m.M
	aM = b3
ag:
	if 0 <= aM {
		goto ah
	}
	D = l
	E = 74
	goto y
af:
	b4 = m.Env.PyObject_SetAttr(m, c, aK, l)
	a = m.M
	aM = b4
	goto ag
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	b5 = m.G26
	if f == b5 {
		goto C
	}
	b6 = m.G14
	if f == b6 {
		goto C
	}
	b7 = m.G5
	if f != b7 {
		goto ai
	}
C:
	b8 = m.G26
	aS = base.B2i32(f == b8)
	goto z
ai:
	aP = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aP {
		aS = aP
		goto z
	}
	e = 77
	goto a
aa:
	b9 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[126])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aV == 0 {
		goto aj
	}
	cb = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	i = cb
ak:
	if i != 0 {
		goto al
	}
	e = 77
	goto a
aj:
	cc = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	i = cc
	goto ak
al:
	cd = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[127])))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aX == 0 {
		goto am
	}
	cf = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, i, aW)
	a = m.M
	h = cf
an:
	if h != 0 {
		goto ao
	}
	s = i
	t = 77
	goto o
am:
	cg = m.Env.PyObject_GetAttr(m, i, aW)
	a = m.M
	h = cg
	goto an
ao:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	if r == 1073741823 {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if r != 0 {
		d = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = h
	goto c
ab:
	ck = m.Env.PyObject_SetAttr(m, c, a0, d)
	a = m.M
	a2 = ck
	goto ac
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cl = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[128])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cm)+76))
	if a6 == 0 {
		goto ap
	}
	cn = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, P)
	a = m.M
	a7 = cn
aq:
	if 0 <= a7 {
		goto ar
	}
	e = 78
	goto a
ap:
	co = m.Env.PyObject_SetAttr(m, c, a5, P)
	a = m.M
	a7 = co
	goto aq
ar:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		n = a8
		goto v
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	n = ba
	goto v
}
func Fn7598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bY, b, bZ, E, T, at, b0, b1, U, au, V, W, X, Y, av int32
	var Z, aw, aa, b2, ax, ay, az, ab, aA, ac, aB, aC, b3, p, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, F, aL, d, b4, b5, b6, b7, G, b8, b9 int32
	var ca, aM, aN, cb, ad, aO, cc, cd, aP, aQ, ce, cf, c, aR, aS, aT int32
	var cg, ch, aU, aV, H, aW, ci, ae, I, aX, cj, aY, af, aZ, a0, q int32
	var ck, cl, cm, cn, ag, a1, a2, a3, co, cp, cq, J, a4, K, a5, ah int32
	var a6, a7, ai, a8, a9, r, s, t, ba, bb, e, bc, bd, cr, cs, L int32
	var i, be, ct, o, cu, u, cv, cw, bf, bg, bh, bi, bj, bk, f, h int32
	var j, bl, bm, cx, cy, aj, bn, bo, bp, N, bq, ak, O, al, br, bs int32
	var cz, cA, cB, cC, cD, v, bt, bu, bv, bw, bx, w, x, y, by, bz int32
	var bA, bB, bC, bD, bE, am, an, bF, P, ao, ap, aq, bG, bH, bI, bJ int32
	var ar, z, A, B, C, bK, bL, k, l, n, bM, bN, bO, bP, bQ, bR int32
	var g, Q, bS, bT, R, cE, cF, cG, bU, cH, cI, cJ, S, bV, bW, bX int32
	var D int32
	var cK int64
	_, _, _, _, _, _ = ca, cn, cq, cD, cG, cJ
	as = 0
	bY = m.G0
	b = bY - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	bZ = m.G1
	cK = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cK
	if l3 == as {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 51969
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 107070
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, G+106450, b+48)
	a = m.M
c:
	bX = m.G1
	Fn7561(m, bX+51946, 1, bX+1790)
	a = m.M
	D = 0
d:
	m.G0 = b + 144
	return D
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if S == 0 {
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto c
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bU + 51969
	cH = m.G16
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, bU+107026, b+112)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R + 51969
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R + 107070
	cE = m.G16
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, R+106450, b+80)
	a = m.M
	goto b
a:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if Q == 0 {
		D = g
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		D = g
		goto d
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT
	if bT != 0 {
		D = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	D = g
	goto d
q:
	bR = m.G1
	Fn7561(m, bR+51946, bQ, bR+1790)
	a = m.M
	g = 0
	goto a
r:
	if aN != 0 {
		goto L
	}
	cb = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[130])))
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aO {
		g = ad
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO + 1
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[130])))
	g = cd
	goto a
M:
	aM = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aM {
		aN = aM
		goto r
	}
	bQ = 4
	goto q
N:
	if az != -1 {
		goto K
	}
	goto b
e:
	b4 = m.G26
	if d == b4 {
		goto s
	}
	b5 = m.G14
	if d == b5 {
		goto s
	}
	b6 = m.G5
	if d != b6 {
		goto M
	}
s:
	b7 = m.G26
	aN = base.B2i32(d == b7)
	goto r
n:
	if l2 != 1 {
		goto J
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aL + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	d = F
	goto e
o:
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+87)))
	if b1&4 == 0 {
		goto P
	}
	U = l2 << 2
	au = l1 + U
	V = b + 136 + U
	W = 0
Q:
	X = W << 2
	Y = *(*int32)(unsafe.Add(a, uint32(l3+16+X)))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if av == 0 {
		goto R
	}
	Z = V + 4
	aw = av
	aa = b + 128 + U
S:
	b2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if b2 == Y {
		goto T
	}
	ax = 4
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ay != 0 {
		Z = Z + ax
		aw = ay
		aa = aa + ax
		goto S
	}
R:
	az = Fn7599(m, Y, b+136, V, b+132)
	a = m.M
	if az != 1 {
		goto N
	}
	ab = *(*int32)(unsafe.Add(a, uint32(au+X)))
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aA {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
V:
	aC = W + 1
	if aC != E {
		W = aC
		goto Q
	}
W:
	p = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if 0 < l2 {
		d = p
		goto e
	}
	aD = (1 - l2) & 7
	if aD == 0 {
		aI = l2
		goto X
	}
	aE = l2
	aF = aD
Y:
	if p == 0 {
		goto p
	}
	aG = aE + 1
	aH = aF + -1
	if aH != 0 {
		aE = aG
		aF = aH
		goto Y
	}
	aI = aG
X:
	if uint32(l2+6) < 7 {
		d = p
		goto e
	}
	aJ = aI + -1
Z:
	if p == 0 {
		goto p
	}
	aK = aJ + 8
	if aK != 0 {
		aJ = aK
		goto Z
	}
	d = p
	goto e
I:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	goto o
P:
	b3 = Fn7600(m, l3, b+136, b+128, l2, E)
	a = m.M
	if b3 < 0 {
		goto b
	}
	goto W
T:
	ac = *(*int32)(unsafe.Add(a, uint32(au+X)))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aB {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac
	goto V
L:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 1
ac:
	aQ = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	c = m.Env.PyObject_VectorcallMethod(m, cf, b+136, int32(-2147483646), int32(0))
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if c == 0 {
		bQ = 6
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G13
	if aT == cg {
		goto ad
	}
	ch = m.G11
	if aT != ch {
		goto ae
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aU != 3 {
		q = aU
		goto u
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aW {
		ae = aV
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aW + 1
	ci = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = ci
af:
	I = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aX {
		aY = ae
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aX + 1
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = cj
ag:
	af = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if aZ <= 1073741823 {
		a7 = aZ
		ai = af
		a8 = H
		a9 = I
		goto v
	}
	r = af
	s = H
	t = I
w:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		f = r
		h = s
		j = t
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb == 0 {
		bh = c
		bi = r
		bj = s
		bk = t
		goto x
	}
	f = r
	h = s
	j = t
f:
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bl + 1
ah:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bm
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	aj = m.Env.PyObject_VectorcallMethod(m, cy, b+136, int32(-2147483647), bm)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto y
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if aj != 0 {
		goto ai
	}
	bp = m.G1
	Fn7561(m, bp+51946, 7, bp+1790)
	a = m.M
	z = 0
	A = f
	B = h
	C = j
z:
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bK {
		k = z
		l = A
		n = C
		goto g
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bL
	if bL != 0 {
		k = z
		l = A
		n = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = z
	l = A
	n = C
g:
	if n == 0 {
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto h
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bN
	if bN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if l == 0 {
		g = k
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bO {
		g = k
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	if bP != 0 {
		g = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = k
	goto a
A:
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto B
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
B:
	bJ = m.G1
	Fn7561(m, bJ+51946, bG, bJ+1790)
	a = m.M
	ar = 0
	if ap == ar {
		k = ar
		l = ao
		n = aq
		goto g
	}
	z = ar
	A = ao
	B = ap
	C = aq
	goto z
i:
	bF = 0
	P = c
	ao = bF
	ap = am
	aq = bF
	bG = an
	goto A
C:
	if y == 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto j
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	if x == 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bA {
		goto k
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bB
	if bB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if w == 0 {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto l
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	bE = m.G1
	Fn7561(m, bE+51946, 6, bE+1790)
	a = m.M
	g = 0
	goto a
D:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto E
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	w = bt
	x = bu
	y = bv
	goto C
m:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto F
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	cz = Fn7602(m)
	a = m.M
	if cz != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	cA = m.G1
	cB = m.G34
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, cA+55352, b+32)
	a = m.M
aj:
	v = 0
	if i == v {
		w = v
		x = v
		y = O
		goto C
	}
	bt = v
	bu = v
	bv = O
	goto D
x:
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	f = bi
	h = bj
	j = bk
	goto f
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(cs)+112))
	i = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if i != 0 {
		goto al
	}
	be = 0
	ak = cr + 29262
	O = be
	al = be
	goto m
H:
	am = 0
	an = 6
	goto i
ae:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto ak
	}
	goto H
v:
	*(*int32)(unsafe.Add(a, uint32(ai))) = a7 + 1
	r = ai
	s = a8
	t = a9
	goto w
am:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a4 + 1
an:
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a5 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a5 + 1
ao:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741824 <= a6 {
		r = ah
		s = J
		t = K
		goto w
	}
	a7 = a6
	ai = ah
	a8 = J
	a9 = K
	goto v
u:
	if q < 4 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	ck = m.G1
	cl = m.G34
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, ck+106534, b)
	a = m.M
	goto H
ad:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a0 == 3 {
		goto am
	}
	q = a0
	goto u
ap:
	ag = 0
	a1 = 6
	if q < ag {
		am = ag
		an = a1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	a2 = m.G1
	if q == 1 {
		goto aq
	}
	a3 = 29262
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2 + a3
	co = m.G34
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, a2+55352, b+16)
	a = m.M
	am = ag
	an = a1
	goto i
aq:
	a3 = 107070
	goto ar
al:
	ct = m.G1
	o = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if o == 0 {
		ak = ct + 107070
		O = 0
		al = 1
		goto m
	}
	cu = m.G1
	u = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if u == 0 {
		ak = cu + 29262
		O = o
		al = 2
		goto m
	}
	cv = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cw = Fn7601(m, cv)
	a = m.M
	if cw < 0 {
		bt = e
		bu = u
		bv = o
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		f = u
		h = i
		j = o
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		f = u
		h = i
		j = o
		goto f
	}
	bh = e
	bi = u
	bj = i
	bk = o
	goto x
ai:
	N = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if N == 0 {
		P = aj
		ao = f
		ap = h
		aq = j
		bG = 7
		goto A
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bq + 1
as:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = h
	z = N
	A = f
	B = h
	C = j
	goto z
}
func Fn7911(m *base.Module, l0 int32) {
	a := m.M
	var bB, bC, bD, bE, bF, bG, bH, b, X, Y, c, Z, aa, d, ab, ac int32
	var e, ad, ae, f, af, ag, g, ah, ai, h, aj, ak, i, al, am, j int32
	var an, ao, k, ap, aq, l, ar, as, n, at, au, o, av, aw, p, ax int32
	var ay, q, az, aA, r, aB, aC, s, aD, aE, t, aF, aG, u, aH, aI int32
	var v, aJ, aK, w, aL, aM, x, aN, aO, y, aP, aQ, z, aR, aS, A int32
	var aT, aU, B, aV, aW, C, aX, aY, D, aZ, a0, E, a1, a2, F, a3 int32
	var a4, G, a5, a6, H, a7, a8, I, a9, ba, J, bb, bc, K, bd, be int32
	var L, bf, bg, N, bh, bi, O, bj, bk, P, bl, bm, Q, bn, bo, R int32
	var bp, bq, S, br, bs, T, bt, bu, U, bv, bw, V, bx, by, bI, bz int32
	var W, bJ, bA, bK int32
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+196))
	if bC == 0 {
		goto a
	}
	bD = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if bD != 0 {
		goto a
	}
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	if bG != bE+4477 {
		goto a
	}
	bH = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if bH != 0 {
		goto U
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto q
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if G == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ba
	if ba != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if J == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto I
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	if bc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if K == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if L == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if N == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto L
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if O == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto M
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if P == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if Q == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bn {
		goto O
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bo
	if bo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if R == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bp {
		goto P
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bq
	if bq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if S == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		goto Q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	if bs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if T == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if U == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bv {
		goto S
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bw
	if bw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if V == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bx {
		goto T
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = by
	if by != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	bI = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[134])))
	if 7 < W {
		goto V
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	if bJ != 196 {
		goto V
	}
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[134]))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(bA+974116+W<<2+1912))) = l0
	return
U:
	return
V:
	bK = *(*int32)(unsafe.Add(a, uint32(bz)+160))
	m.T0[bK].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto U
}
func Fn8345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bK, b, am, bL, F, an, Q, ao, R, ap, bM, bN, S, aq, T, ar int32
	var G, bO, bP, bQ, bR, bS, as, U, V, at, bT, au, av, W, k, l int32
	var bU, bV, bW, bX, aw, d, w, ax, bY, bZ, ay, az, H, b0, aA, aB int32
	var aC, c, X, f, h, b1, b2, aD, b3, Y, aE, Z, aF, aa, aG, ab int32
	var aH, aI, b4, b5, b6, aJ, aK, aL, aM, aN, g, I, aO, aP, aQ, aR int32
	var b7, ac, b8, x, aS, aT, b9, ca, cb, aU, i, cc, aV, cd, aW, ce int32
	var cf, e, ad, aX, aY, cg, aZ, ch, a0, ci, cj, j, n, a1, ck, cl int32
	var ae, af, a2, a3, a4, a5, y, a6, o, a7, a8, z, a9, ba, bb, bc int32
	var bd, be, bf, bg, cm, cn, J, bh, bi, bj, bk, bl, bm, ag, ah, bn int32
	var bo, ai, aj, ak, al, bp, p, q, r, s, A, t, bq, br, bs, bt int32
	var bu, bv, bw, bx, B, C, by, u, v, bz, bA, K, bB, bC, L, bD int32
	var bE, D, N, co, cp, cq, O, bF, bG, P, bH, bI, bJ, E int32
	var cr int64
	_, _ = bQ, cq
	bK = m.G0
	b = bK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	am = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	cr = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	if l3 == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto q
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto r
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 16550
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 29262
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, G+106450, b)
	a = m.M
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	bJ = m.G1
	Fn8160(m, bJ+16525, 73, bJ+1010)
	a = m.M
	E = 0
d:
	m.G0 = b + 80
	return E
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bG
	if bG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 16550
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 29262
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, N+106450, b+32)
	a = m.M
	goto b
N:
	D = k + 2
	goto a
O:
	D = k + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bY = m.G11
	if ax == bY {
		goto P
	}
	bZ = m.G13
	if ax != bZ {
		goto Q
	}
P:
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		az = 0
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
	az = 0
R:
	aC = 0
	c = w
	X = az
S:
	f = 0
	h = aC
i:
	if X != 0 {
		goto T
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = m.G11
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b1 != b2 {
		goto U
	}
	if aD <= h {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(b3+h<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aE < 1073741824 {
		aa = Y
		aG = aE
		goto s
	}
	ab = Y
t:
	g = ab
	I = h + 1
V:
	if f == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ + 1
W:
	aR = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[137])))
	ac = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[138])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b7, ac, b8)
	a = m.M
	if x == 0 {
		goto X
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		i = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aS + 1
	i = x
u:
	cc = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[139])))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aW == 0 {
		goto Y
	}
	ce = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, i, aV)
	a = m.M
	e = ce
Z:
	ad = 75
	if e != 0 {
		goto aa
	}
	ag = i
	ah = 0
v:
	p = d
	q = ag
	r = ah
	s = g
	A = c
	t = ad
w:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto x
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if p == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	if q == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	if r == 0 {
		B = s
		C = t
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bw {
		B = s
		C = t
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bx
	if bx != 0 {
		B = s
		C = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	B = s
	C = t
g:
	by = m.G1
	Fn8160(m, by+16525, C, by+1010)
	a = m.M
	u = 0
	v = B
y:
	if v == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		E = u
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		E = u
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		E = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	E = u
	goto d
z:
	as = (2 - l2) & 3
	if as == 0 {
		W = l2
		goto ab
	}
	U = l2
	V = b + 56 + l2<<2
	at = as
ac:
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if bT == 0 {
		D = U
		goto a
	}
	au = U + 1
	av = at + -1
	if av != 0 {
		U = au
		V = V + 4
		at = av
		goto ac
	}
	W = au
ab:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = W
	l = b + 56 + W<<2
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if bU == 0 {
		D = k
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bV != 0 {
		goto ae
	}
	D = k + 1
	goto a
K:
	bR = m.G1
	bS = Fn8329(m, l3, an, b+64, b+56, l2, F, bR+16550)
	a = m.M
	if bS < 0 {
		goto b
	}
	goto z
q:
	if l2 != 2 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto e
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	bM = m.G1
	bN = Fn8329(m, l3, an, b+64, b+56, l2, F, bM+16550)
	a = m.M
	if bN < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto z
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto r
ae:
	bW = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bW == 0 {
		goto N
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bX == 0 {
		goto O
	}
	aw = k + 4
	if aw != 2 {
		k = aw
		l = l + 16
		goto ad
	}
	goto e
o:
	bp = 0
	p = bp
	q = bp
	r = ai
	s = aj
	A = ak
	t = al
	goto w
Q:
	H = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if H == 0 {
		B = 0
		C = 74
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+112))
	if aA != 0 {
		aC = -1
		c = H
		X = aA
		goto S
	}
	aB = 0
	ai = aB
	aj = aB
	ak = H
	al = 74
	goto o
A:
	p = d
	q = 0
	r = bn
	s = g
	A = c
	t = bo
	goto w
B:
	bn = 0
	bo = 75
	goto A
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto C
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		u = aL
		v = f
		goto y
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	u = aN
	v = f
	goto y
T:
	aH = m.T0[X].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aH != 0 {
		g = aH
		I = h
		goto V
	}
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto f
	}
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = Fn8194(m, aI, b5)
	a = m.M
	if b6 != 0 {
		goto aj
	}
	ai = 0
	aj = f
	ak = c
	al = 74
	goto o
s:
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG + 1
	ab = aa
	goto t
U:
	if aD <= h {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+16+h<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aF {
		ab = Z
		goto t
	}
	aa = Z
	aG = aF
	goto s
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
X:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto ak
	}
	b9 = m.G20
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aT, ca)
	a = m.M
	if cb == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aU = Fn8163(m, ac)
	a = m.M
	if aU == 0 {
		goto B
	}
	i = aU
	goto u
Y:
	cf = m.Env.PyObject_GetAttr(m, i, aV)
	a = m.M
	e = cf
	goto Z
aa:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	cg = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[140])))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if a0 == 0 {
		goto al
	}
	ci = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, d, aZ)
	a = m.M
	j = ci
am:
	if j != 0 {
		goto an
	}
	ag = 0
	ah = e
	goto v
al:
	cj = m.Env.PyObject_GetAttr(m, d, aZ)
	a = m.M
	j = cj
	goto am
an:
	n = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if n == 0 {
		ag = j
		ah = e
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = g
	ck = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = m.G32
	if ck == cl {
		goto ap
	}
	y = e
	a6 = -2147483645
	o = 0
	a7 = b + 64 | 4
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	a8 = 0
	z = Fn8153(m, y, a7, a6, a8)
	a = m.M
	if o == a8 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto p
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	if z != 0 {
		goto ar
	}
	bn = 0
	bo = ad
	goto A
ap:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a2 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a2 + 1
as:
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a3 + 1
at:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	y = ae
	a6 = 4
	o = af
	a7 = b + 64
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	J = m.Env.PyObject_VectorcallMethod(m, cn, b+64, int32(-2147483646), int32(0))
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	if J == 0 {
		ai = 0
		aj = g
		ak = c
		al = ad
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		f = g
		h = I
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		f = g
		h = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	f = g
	h = I
	goto i
}
func Fn8383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b2, b, b3, ae, af, ax, b4, b5, s, H, b6, b7, b8, I, ay int32
	var q, ag, j, az, b9, ca, aA, J, cb, cc, cd, aB, aC, aD, aE, K int32
	var L, N, ce, aF, ah, d, O, aG, h, i, t, cf, cg, aH, ch, ai int32
	var aI, aj, aJ, aK, ak, al, aL, aM, ci, cj, ck, aN, aO, aP, aQ, aR int32
	var aS, aT, c, aU, aV, cl, cm, aW, aX, P, aY, cn, aZ, am, a0, a1 int32
	var w, co, cp, cq, cr, an, a2, a3, cs, ct, cu, Q, a4, ao, a5, ap int32
	var a6, a7, x, y, a8, a9, g, ba, bb, cv, aq, u, z, bc, cw, cx int32
	var bd, be, bf, bg, bh, e, f, bi, bj, bk, bl, bm, bn, cy, cz, R int32
	var bo, bp, ar, bq, br, cA, cB, as, bs, bt, bu, bv, r, bw, cC, at int32
	var cD, au, bx, by, S, av, bz, bA, bB, cE, bC, bD, cF, cG, cH, bE int32
	var bF, bG, T, bH, U, V, W, X, Y, v, Z, aa, ab, ac, bI, bJ int32
	var A, B, C, D, E, bK, bL, k, l, n, o, p, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, F, ad, bZ, b0, b1, G int32
	var cI int64
	_, _, _, _, _ = b8, cd, cr, cu, cH
	aw = 0
	b2 = m.G0
	b = b2 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	b3 = m.G1
	cI = *(*int64)(unsafe.Add(a, uint32(b3)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cI
	if l3 == aw {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto a
	}
	if ae == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J + 6842
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J + 107070
	cb = m.G16
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, J+106450, b+48)
	a = m.M
a:
	b1 = m.G1
	Fn8160(m, b1+6826, 252, b1+1010)
	a = m.M
	G = 0
d:
	m.G0 = b + 112
	return G
w:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ad == 0 {
		G = F
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bZ {
		G = F
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b0
	if b0 != 0 {
		G = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	G = F
	goto d
c:
	bY = m.G1
	Fn8160(m, bY+6826, 253, bY+1010)
	a = m.M
	F = ag
	goto w
b:
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto x
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	if bN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if n == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	if bP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if k == 0 {
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto i
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	if bR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if p == 0 {
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bS {
		goto j
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bT
	if bT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bU {
		goto k
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	if bV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if o == 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
l:
	aG = 0
	h = aG
	i = aG
	t = ah
O:
	if O != 0 {
		goto P
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cg = m.G11
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cf != cg {
		goto Q
	}
	if aH <= t {
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(ch+t<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aI < 1073741824 {
		aK = aI
		ak = ai
		goto y
	}
	al = ai
z:
	c = al
	aU = t + 1
R:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = m.G13
	if aV == cl {
		goto S
	}
	cm = m.G11
	if aV != cm {
		goto T
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aW != 2 {
		w = aW
		goto A
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		aZ = aX
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aY + 1
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = cn
U:
	am = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a0 <= 1073741823 {
		ap = am
		a6 = P
		a7 = a0
		goto B
	}
	x = am
	y = P
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		e = x
		f = y
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 == 0 {
		bf = x
		bg = y
		bh = c
		goto D
	}
	e = x
	f = y
f:
	if i == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if h == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bm + 1
V:
	bn = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	R = m.Env.PyObject_VectorcallMethod(m, cz, b+104, int32(-2147483646), int32(0))
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	ar = 0
	if R != 0 {
		goto W
	}
	bu = 0
X:
	bv = 0
	Y = e
	v = f
	Z = bu
	aa = bv
	ab = ar
	ac = bv
o:
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		goto F
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ
	if bJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	A = Z
	B = aa
	C = ab
	D = ac
	E = Y
Y:
	if E == 0 {
		k = A
		l = B
		n = d
		o = C
		p = D
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bK {
		k = A
		l = B
		n = d
		o = C
		p = D
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bL
	if bL != 0 {
		k = A
		l = B
		n = d
		o = C
		p = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	k = A
	l = B
	n = d
	o = C
	p = D
	goto b
Z:
	aE = 0
	K = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if K != 0 {
		goto aa
	}
	L = 0
	k = aE
	l = L
	n = L
	o = L
	p = L
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(q))) = aA + 1
	aD = 0
	ah = aD
	d = q
	O = aD
	goto l
ac:
	if s == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
p:
	ag = 0
	j = m.Env.PyList_New(m, ag)
	a = m.M
	if j == ag {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b9 = m.G11
	if az == b9 {
		goto ad
	}
	ca = m.G13
	if az != ca {
		goto Z
	}
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if aA <= 1073741823 {
		goto ab
	}
	ah = 0
	d = q
	O = 0
	goto l
u:
	if l2 != 1 {
		goto N
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ay + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	q = I
	goto p
v:
	b4 = m.G1
	b5 = Fn8329(m, l3, l1+l2<<2, b+104, b+100, l2, ae, b4+6842)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if b5 < 0 {
		goto ac
	}
	if l2 != 0 {
		q = s
		goto p
	}
	if s != 0 {
		q = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 6842
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 107070
	b6 = m.G16
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, H+106450, b+80)
	a = m.M
	goto a
M:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	goto v
aa:
	N = 0
	ce = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ce)+112))
	if aF == N {
		k = aE
		l = N
		n = K
		o = N
		p = N
		goto b
	}
	ah = -1
	d = K
	O = aF
	goto l
q:
	if i == 0 {
		A = U
		B = V
		C = W
		D = X
		E = h
		goto Y
	}
	Y = h
	v = i
	Z = U
	aa = V
	ab = W
	ac = X
	goto o
g:
	bH = 0
	U = c
	V = bH
	W = bH
	X = T
	goto q
G:
	bG = 0
	U = bG
	V = bE
	W = bG
	X = bF
	goto q
ag:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	cE = Fn8362(m)
	a = m.M
	if cE != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bz
	bC = m.G1
	if u != 0 {
		goto ai
	}
	bD = 29262
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bC + bD
	cF = m.G34
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, bC+55352, b+32)
	a = m.M
ah:
	bE = 0
	bF = u
	goto G
e:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto I
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if i == 0 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto r
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto s
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	F = j
	goto w
P:
	aL = m.T0[O].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aL != 0 {
		c = aL
		aU = t
		goto R
	}
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto e
	}
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = Fn8194(m, aM, cj)
	a = m.M
	if ck != 0 {
		goto ak
	}
	aN = 0
	bE = aN
	bF = aN
	goto G
y:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
	al = ak
	goto z
Q:
	if aH <= t {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+16+t<<2)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aJ {
		al = aj
		goto z
	}
	aK = aJ
	ak = aj
	goto y
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
J:
	goto ag
D:
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	e = bf
	f = bg
	goto f
T:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if g != 0 {
		goto al
	}
	T = 0
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(ap))) = a7 + 1
	x = ap
	y = a6
	goto C
am:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a4 + 1
an:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741824 <= a5 {
		x = ao
		y = Q
		goto C
	}
	ap = ao
	a6 = Q
	a7 = a5
	goto B
A:
	if w < 3 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	co = m.G1
	cp = m.G34
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, co+106534, b)
	a = m.M
	T = 0
	goto g
S:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 == 2 {
		goto am
	}
	w = a1
	goto A
ao:
	an = 0
	if w < an {
		T = an
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	a2 = m.G1
	if w == 1 {
		goto ap
	}
	a3 = 29262
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2 + a3
	cs = m.G34
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, a2+55352, b+16)
	a = m.M
	T = an
	goto g
ap:
	a3 = 107070
	goto aq
al:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto K
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	cv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cv)+112))
	u = m.T0[aq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if u == 0 {
		bz = 0
		goto J
	}
	z = m.T0[aq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if z == 0 {
		bz = 1
		goto J
	}
	bc = 0
	cw = m.T0[aq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	cx = Fn8359(m, cw, 2)
	a = m.M
	if !(bc <= cx) {
		U = bc
		V = z
		W = g
		X = u
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		e = z
		f = u
		goto f
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		e = z
		f = u
		goto f
	}
	bf = z
	bg = u
	bh = g
	goto D
ar:
	r = m.Env.PyList_New(m, int32(2))
	a = m.M
	if r != 0 {
		goto as
	}
	Y = e
	v = f
	Z = R
	aa = as
	ab = ar
	ac = 0
	goto o
W:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bq + 1
at:
	br = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	as = m.Env.PyObject_VectorcallMethod(m, cB, b+104, int32(-2147483646), int32(0))
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	if as != 0 {
		goto ar
	}
	bu = R
	goto X
as:
	bw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(bw))) = R
	cC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cC <= at {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = at + 1
	cD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(cD+at<<2))) = r
	S = 0
t:
	av = 0
	if S == av {
		h = e
		i = f
		t = aU
		goto O
	}
	Y = e
	v = f
	Z = av
	aa = av
	ab = ar
	ac = r
	goto o
au:
	au = m.Env.PyList_Append(m, j, r)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		S = au
		goto t
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		S = au
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	S = au
	goto t
ai:
	bD = 107070
	goto aj
}
func Fn11562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, b, X, bw, y, Y, J, Z, K, aa, bx, by, L, ab, N, ac int32
	var z, bz, bA, bB, bC, bD, ad, O, P, ae, bE, af, ag, Q, q, r int32
	var bF, bG, bH, bI, ah, k, c, ai, bJ, bK, d, aj, ak, bL, bM, bN int32
	var bO, al, am, an, ao, ap, aq, ar, s, bP, R, l, bQ, as, S, at int32
	var T, au, bR, n, g, h, av, aw, ax, ay, bS, bT, bU, bV, j, az int32
	var aA, o, aB, aC, bW, aD, bX, aE, bY, bZ, i, U, aF, aG, aH, aI int32
	var b0, b1, b2, b3, e, aJ, aK, aL, b4, b5, aM, A, aN, V, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, a2, B, a3, a4, a5, ce, a6, cf, cg, a7, a8, a9 int32
	var p, t, C, ba, D, bb, bc, bd, be, bf, bg, bh, bi, bj, W, u int32
	var v, bk, bl, f, E, bm, bn, F, bo, bp, w, G, ch, ci, cj, H int32
	var bq, br, I, bs, bt, bu, x int32
	var ck int64
	_, _, _ = bB, ca, cj
	bv = m.G0
	b = bv - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	X = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw
	ck = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ck
	if l3 == 0 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto u
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto v
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + 88442
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z + 29262
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, z+106450, b+16)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if I == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bu = m.G1
	Fn11450(m, bu+88231, 120, bu+1690)
	a = m.M
	x = 0
e:
	m.G0 = b + 96
	return x
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 88442
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 29262
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, G+106450, b+48)
	a = m.M
	goto c
L:
	w = q + 2
	goto b
M:
	w = q + 3
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bK, b+72, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto w
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if d == 0 {
		goto g
	}
	bL = m.G26
	if d == bL {
		goto x
	}
	bM = m.G14
	if d == bM {
		goto x
	}
	bN = m.G5
	if d != bN {
		goto O
	}
x:
	bO = m.G26
	am = base.B2i32(d == bO)
P:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if am != 0 {
		goto Q
	}
	ap = m.G14
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		f = ap
		goto a
	}
	ar = m.G14
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	f = ar
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if F == 0 {
		x = f
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		x = f
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		x = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = f
	goto e
z:
	ad = (2 - l2) & 3
	if ad == 0 {
		Q = l2
		goto R
	}
	O = l2
	P = b + 88 + l2<<2
	ae = ad
S:
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if bE == 0 {
		w = O
		goto b
	}
	af = O + 1
	ag = ae + -1
	if ag != 0 {
		O = af
		P = P + 4
		ae = ag
		goto S
	}
	Q = af
R:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = Q
	r = b + 88 + Q<<2
T:
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if bF == 0 {
		w = q
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bG != 0 {
		goto U
	}
	w = q + 1
	goto b
I:
	bC = m.G1
	bD = Fn11546(m, l3, Y, b+72, b+88, l2, y, bC+88442)
	a = m.M
	if bD < 0 {
		goto c
	}
	goto z
u:
	if l2 != 2 {
		goto K
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	goto f
v:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	bx = m.G1
	by = Fn11546(m, l3, Y, b+72, b+88, l2, y, bx+88442)
	a = m.M
	if by < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
J:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	goto v
U:
	bH = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bH == 0 {
		goto L
	}
	bI = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bI == 0 {
		goto M
	}
	ah = q + 4
	if ah != 2 {
		q = ah
		r = r + 16
		goto T
	}
	goto f
k:
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		f = u
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		f = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	f = u
	goto a
h:
	ba = *(*int32)(unsafe.Add(a, uint32(s)+92))
	D = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = n
	if D == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	if g == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if h == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if p == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	bj = m.G1
	Fn11450(m, bj+88231, C, bj+1690)
	a = m.M
	W = 0
	if t == W {
		f = W
		goto a
	}
	u = W
	v = t
	goto k
g:
	a9 = m.G1
	Fn11450(m, a9+88231, 121, a9+1690)
	a = m.M
	f = 0
	goto a
Z:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
O:
	al = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if al < 0 {
		goto Z
	}
	am = al
	goto P
Q:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(s)+92))
	R = bP
aa:
	l = *(*int32)(unsafe.Add(a, uint32(R)))
	if l == 0 {
		goto ab
	}
	bQ = m.G5
	if l != bQ {
		goto ac
	}
ab:
	as = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if as != 0 {
		R = as
		goto aa
	}
	S = 0
	n = S
	g = S
	h = S
ad:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+52))
	ax = *(*int32)(unsafe.Add(a, uint32(av)+56))
	if ax == 0 {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if ay == 0 {
		goto A
	}
	bS = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	j = bS
B:
	if j == 0 {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+112))
	if aA == 0 {
		goto ae
	}
	o = m.T0[aA].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if o != 0 {
		goto af
	}
	Fn11565(m)
	a = m.M
C:
	Fn11435(m, j)
	a = m.M
	cb = m.G15
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = Fn11557(m, s, cc)
	a = m.M
	if cd != 0 {
		goto ag
	}
	a2 = 0
	p = a2
	t = a2
	C = 125
	goto h
ac:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at + 1
ah:
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
ai:
	bR = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	n = l
	g = T
	h = bR
	goto ad
A:
	if aw == 0 {
		goto aj
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if bT != 0 {
		bU = Fn11563(m, c, k)
		a = m.M
		j = bU
		goto B
	}
aj:
	bV = Fn11564(m, c, k)
	a = m.M
	j = bV
	goto B
ae:
	b6 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b6
	b7 = m.G1
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, b7+38550, b)
	a = m.M
	goto C
af:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto D
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	bW = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[148])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aE == 0 {
		goto ak
	}
	bY = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	i = bY
al:
	U = 129
	if i != 0 {
		goto am
	}
	p = 0
	t = o
	C = U
	goto h
ak:
	bZ = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	i = bZ
	goto al
am:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+52))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+56))
	if aH == 0 {
		goto E
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aI == 0 {
		goto E
	}
	b0 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, i, k)
	a = m.M
	e = b0
F:
	if e == 0 {
		p = i
		t = o
		C = U
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto G
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aL + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	aM = 0
	A = m.Env.PyObject_VectorcallMethod(m, b5, b+72, int32(-2147483646), aM)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto p
	}
	V = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		aP = V
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto p
	}
	aP = aO
ao:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if A == 0 {
		p = aM
		t = o
		C = U
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto H
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	if g == 0 {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto q
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if n == 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto r
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	aZ = m.G26
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		u = aZ
		v = o
		goto k
	}
	a1 = m.G26
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	u = a1
	v = o
	goto k
E:
	if aG == 0 {
		goto ap
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if b1 != 0 {
		b2 = Fn11563(m, i, k)
		a = m.M
		e = b2
		goto F
	}
ap:
	b3 = Fn11564(m, i, k)
	a = m.M
	e = b3
	goto F
ag:
	B = *(*int32)(unsafe.Add(a, uint32(s)+88))
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = a3
	if B == a3 {
		goto t
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto t
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	ce = m.G14
	a6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < a6 {
		goto aq
	}
	cf = m.G14
	*(*int32)(unsafe.Add(a, uint32(cf))) = a6 + 1
aq:
	Fn11558(m, s, g, n, h)
	a = m.M
	cg = m.G14
	f = cg
	goto a
}
func Fn12165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bw, c, bx, U, V, ag, by, bz, u, H, bA, bB, bC, I, ah int32
	var w, ai, J, aj, bD, ak, al, z, bE, K, bF, bG, bH, am, an, W int32
	var bI, ao, ap, aq, ar, as, at, b, au, bJ, L, bK, av, bL, aw, bM int32
	var bN, p, A, ax, bO, ay, bP, az, bQ, bR, i, aA, aB, aC, N, aD int32
	var bS, aE, aF, x, bT, bU, aG, aH, aI, aJ, r, aK, aL, bV, B, bW int32
	var bX, bY, bZ, b0, l, aM, aN, aO, aP, b1, b2, X, b3, b4, b5, C int32
	var O, aQ, aR, aS, b6, b7, Y, d, aT, aU, b8, b9, ca, cb, aV, aW int32
	var aX, v, aY, cc, aZ, Z, cd, a0, ce, cf, q, P, Q, cg, a1, ch int32
	var a2, ci, cj, j, a3, a4, a5, R, a6, ck, a7, a8, y, cl, cm, a9 int32
	var ba, bb, bc, s, bd, be, cn, D, co, cp, cq, cr, cs, n, bf, bg int32
	var bh, bi, ct, cu, aa, cv, cw, cx, E, S, bj, bk, bl, cy, cz, bm int32
	var t, bn, bo, F, ab, ac, ad, ae, e, f, g, h, bp, k, o, bq int32
	var br, T, bs, bt, G int32
	var cA, bu, bv int64
	_, _, _, _, _, _, _ = bC, bE, bH, bT, b7, cl, cz
	af = 0
	bw = m.G0
	c = bw - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = af
	bx = m.G1
	cA = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cA
	if l3 == af {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto c
	}
	if U == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 63189
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K + 107070
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, K+106450, c)
	a = m.M
c:
	at = m.G1
	Fn11792(m, at+63133, 1320, at+1278)
	a = m.M
	G = 0
d:
	m.G0 = c + 80
	return G
b:
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if T == 0 {
		G = k
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		G = k
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		G = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	G = k
	goto d
a:
	Fn11751(m, f)
	a = m.M
	Fn11751(m, g)
	a = m.M
	bp = m.G1
	Fn11792(m, bp+63133, h, bp+1278)
	a = m.M
	k = 0
	o = e
	goto b
e:
	e = ac
	f = ad
	g = 0
	h = ae
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		L = w
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = au + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = bJ
C:
	bK = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[153])))
	bL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aw == 0 {
		goto D
	}
	bM = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, L, av)
	a = m.M
	p = bM
E:
	A = 1338
	if p != 0 {
		goto F
	}
	ax = 0
	e = b
	f = ax
	g = ax
	h = A
	goto a
m:
	W = 0
	bI = *(*int32)(unsafe.Add(a, uint32(J)+152))
	ao = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, J, W)
	a = m.M
	if ao != 0 {
		b = ao
		goto l
	}
	ap = 1320
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		ac = aq
		ad = W
		ae = ap
		goto e
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	ac = as
	ad = W
	ae = ap
	goto e
G:
	if u == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
f:
	ai = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[151])))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[152])))
	if aj < 1 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if bD != 12 {
		goto m
	}
	ak = m.G1
	al = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[152]))) = al
	z = *(*int32)(unsafe.Add(a, uint32(ak+1024580+al<<2)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	bE = m.Env.PyObject_Init(m, z, J)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	b = z
	goto l
i:
	if l2 != 1 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = I
	w = I
	goto f
j:
	by = m.G1
	bz = Fn11978(m, l3, l1+l2<<2, c+64, c+76, l2, U, by+63189)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bz < 0 {
		goto G
	}
	if l2 != 0 {
		w = u
		goto f
	}
	if u != 0 {
		w = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H + 63189
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H + 107070
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, H+106450, c+32)
	a = m.M
	goto c
A:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ag {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ag + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = V
	goto j
D:
	bN = m.Env.PyObject_GetAttr(m, L, av)
	a = m.M
	p = bN
	goto E
F:
	bO = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[154])))
	bP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if az == 0 {
		goto J
	}
	bQ = m.T0[az].(func(*base.Module, int32, int32) int32)(m, p, ay)
	a = m.M
	i = bQ
K:
	if i == 0 {
		ac = b
		ad = p
		ae = A
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	aC = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[155])))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[156])))
	if aD < 1 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if bS != 20 {
		goto o
	}
	aE = m.G1
	aF = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[156]))) = aF
	x = *(*int32)(unsafe.Add(a, uint32(aE+1024580+aF<<2)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(x))) = bu
	bT = m.Env.PyObject_Init(m, x, N)
	a = m.M
	m.Env.PyObject_GC_Track(m, x)
	a = m.M
	r = x
L:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aK {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aK + 1
M:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aL + 1
N:
	bV = m.G2
	B = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[157])))
	bX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[158])))
	bY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[159])))
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[160])))
	b0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[161])))
	l = Fn11997(m, bW, bV+6751, bX, r, bY, bZ, b0)
	a = m.M
	if l == 0 {
		C = r
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto p
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto q
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+60)))
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(b2)
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = X
	if b1 == X {
		goto O
	}
	b3 = m.G1
	b4 = m.G34
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	m.Env.PyErr_SetString(m, b5, b3+57949)
	a = m.M
	e = b
	f = l
	g = X
	h = A
	goto a
J:
	bR = m.Env.PyObject_GetAttr(m, p, ay)
	a = m.M
	i = bR
	goto K
O:
	b6 = m.G5
	b7 = Fn11808(m, l, b6, c+64)
	a = m.M
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(Y)
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if d == Y {
		e = b
		f = l
		g = Y
		h = A
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	b8 = m.G26
	if d == b8 {
		goto s
	}
	b9 = m.G14
	if d == b9 {
		goto s
	}
	ca = m.G5
	if d != ca {
		goto P
	}
s:
	cb = m.G26
	aX = base.B2i32(d == cb)
Q:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX == 0 {
		goto R
	}
	if 1073741823 < v {
		goto t
	}
	aY = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	cc = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[153])))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if a0 == 0 {
		goto S
	}
	ce = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, Z, aZ)
	a = m.M
	q = ce
T:
	P = 1339
	Q = 0
	if q != 0 {
		goto U
	}
	e = b
	f = 0
	g = Q
	h = P
	goto a
g:
	O = 1338
	aQ = m.G1
	Fn11792(m, aQ+36098, O, aQ+1278)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if aR <= 1073741823 {
		goto V
	}
	e = b
	f = 0
	g = i
	h = O
	goto a
o:
	bU = *(*int32)(unsafe.Add(a, uint32(N)+152))
	aG = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, N, 0)
	a = m.M
	if aG != 0 {
		r = aG
		goto L
	}
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		C = aH
		goto g
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	C = aJ
	goto g
V:
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		e = b
		f = 0
		g = i
		h = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	e = b
	f = 0
	g = i
	h = O
	goto a
P:
	aV = 0
	aW = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aV <= aW {
		aX = aW
		goto Q
	}
	e = b
	f = aV
	g = d
	h = A
	goto a
u:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	k = ab
	o = b
	goto b
U:
	cg = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[164])))
	ch = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if a2 == 0 {
		goto W
	}
	ci = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, q, a1)
	a = m.M
	j = ci
X:
	if j != 0 {
		goto Y
	}
	e = b
	f = 0
	g = q
	h = P
	goto a
R:
	if 1073741823 < v {
		k = d
		o = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	if v == 1073741823 {
		k = d
		o = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v == 0 {
		ab = d
		goto u
	}
	k = d
	o = b
	goto b
S:
	cf = m.Env.PyObject_GetAttr(m, Z, aZ)
	a = m.M
	q = cf
	goto T
W:
	cj = m.Env.PyObject_GetAttr(m, q, a1)
	a = m.M
	j = cj
	goto X
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto v
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	a5 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[165])))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[166])))
	if a6 < 1 {
		goto w
	}
	ck = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if ck != 20 {
		goto w
	}
	a7 = m.G1
	a8 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[166]))) = a8
	y = *(*int32)(unsafe.Add(a, uint32(a7+1024580+a8<<2)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(y))) = bv
	cl = m.Env.PyObject_Init(m, y, R)
	a = m.M
	m.Env.PyObject_GC_Track(m, y)
	a = m.M
	s = y
Z:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bd {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bd + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = be + 1
ab:
	cn = m.G2
	D = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[157])))
	cp = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[168])))
	cq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[159])))
	cr = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[160])))
	cs = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[161])))
	n = Fn11997(m, co, cn+6752, cp, s, cq, cr, cs)
	a = m.M
	if n == 0 {
		E = s
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bf {
		goto x
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	if bg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto y
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(n)+60)))
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+60)) = uint8(cu)
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aa
	if ct != aa {
		cv = m.G1
		cw = m.G34
		cx = *(*int32)(unsafe.Add(a, uint32(cw)))
		m.Env.PyErr_SetString(m, cx, cv+57949)
		a = m.M
		e = b
		f = aa
		g = n
		h = P
		goto a
	}
	cy = m.G5
	cz = Fn11808(m, n, cy, c+64)
	a = m.M
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+60)) = uint8(bm)
	t = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if t != 0 {
		goto ac
	}
	e = b
	f = bm
	g = n
	h = P
	goto a
h:
	S = 1339
	bj = m.G1
	Fn11792(m, bj+36098, S, bj+1278)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		e = b
		f = j
		g = Q
		h = S
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		e = b
		f = j
		g = Q
		h = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	e = b
	f = j
	g = Q
	h = S
	goto a
w:
	cm = *(*int32)(unsafe.Add(a, uint32(R)+152))
	a9 = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, R, 0)
	a = m.M
	if a9 != 0 {
		s = a9
		goto Z
	}
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		E = ba
		goto h
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	E = bc
	goto h
ac:
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		k = t
		o = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
	if F == 1073741823 {
		k = t
		o = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	if F != 0 {
		k = t
		o = b
		goto b
	}
	ab = t
	goto u
}
func Fn12245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, bR, b, bS, af, ag, aB, bT, bU, o, J, bV, bW, bX, K, aC int32
	var g, bY, s, bZ, b0, L, b1, b2, b3, aD, aE, ah, b4, b5, b6, b7 int32
	var aF, h, b8, b9, ca, cb, cc, ai, aG, aH, aI, aJ, cd, aK, ce, d int32
	var cf, N, cg, aL, ch, ci, aj, cj, ck, cl, ak, aM, t, cm, cn, O int32
	var al, co, aN, cp, am, cq, u, aO, aP, cr, cs, ct, aQ, k, cu, an int32
	var aR, P, cv, cw, cx, aS, i, aT, aU, cy, aV, ao, Q, cz, cA, cB int32
	var aW, l, aX, cC, cD, aY, cE, cF, ap, aZ, a0, a1, a2, v, a3, a4 int32
	var a5, a6, cG, cH, w, a7, a8, a9, aq, ba, bb, bc, bd, be, bf, R int32
	var ar, as, at, c, x, bg, bh, bi, cI, cJ, y, z, bj, bk, au, av int32
	var bl, bm, f, S, j, T, aw, cK, cL, p, bn, U, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, cM, ax, bx, cN, cO, cP, cQ, cR, cS, by, bz int32
	var bA, ay, bB, A, V, W, X, Y, bC, bD, Z, aa, ab, ac, bE, bF int32
	var B, C, D, E, F, G, bG, bH, H, ad, bI, az, q, r, bJ, bK int32
	var bL, bM, e, bN, n, ae, bO, bP, bQ, I int32
	var cT int64
	_, _, _ = bX, b3, cS
	aA = 0
	bR = m.G0
	b = bR - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	bS = m.G1
	cT = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cT
	if l3 == aA {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto b
	}
	if af == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L + 88792
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L + 107070
	b1 = m.G16
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, L+106450, b+16)
	a = m.M
b:
	bQ = m.G1
	Fn11792(m, bQ+88765, 2425, bQ+1278)
	a = m.M
	I = 0
d:
	m.G0 = b + 96
	return I
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		I = n
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bO {
		I = n
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bP
	if bP != 0 {
		I = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	I = n
	goto d
a:
	bN = m.G1
	Fn11792(m, bN+88765, e, bN+1278)
	a = m.M
	n = 0
	goto c
s:
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	e = bL
	goto a
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bJ {
		n = r
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bK
	if bK != 0 {
		n = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	n = r
	goto c
f:
	bI = m.G1
	Fn11792(m, bI+88765, ad, bI+1278)
	a = m.M
	az = 0
	if H == az {
		n = az
		goto c
	}
	q = H
	r = az
	goto e
j:
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		H = E
		ad = G
		goto f
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		H = E
		ad = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	H = E
	ad = G
	goto f
g:
	if C == 0 {
		H = B
		ad = D
		goto f
	}
	E = B
	F = C
	G = D
	goto j
t:
	bE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bE {
		B = Z
		C = aa
		D = ac
		goto g
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bF
	if bF != 0 {
		B = Z
		C = aa
		D = ac
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	B = Z
	C = aa
	D = ac
	goto g
k:
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		goto u
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bD
	if bD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if X == 0 {
		B = V
		C = W
		D = Y
		goto g
	}
	Z = V
	aa = W
	ab = X
	ac = Y
	goto t
P:
	ay = 0
	bB = 2429
	if f == ay {
		Z = c
		aa = ay
		ab = j
		ac = bB
		goto t
	}
	A = f
	V = c
	W = ay
	X = j
	Y = bB
	goto k
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	cP = m.G1
	cQ = m.G3
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, cP+96598, b)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		e = aK
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	bA = 2427
	if bz == 0 {
		bL = bA
		bM = d
		goto s
	}
	e = bA
	goto a
w:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
	if x == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto x
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + 1
Q:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = m.G32
	if cI == cJ {
		goto R
	}
	f = 0
	S = b + 84
	j = c
	T = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aw = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cL
	p = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[172])))
	if p == 0 {
		goto P
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bn + 1
S:
	U = m.Env.PyObject_Vectorcall(m, j, S, T, p)
	a = m.M
	if f == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto y
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto z
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if U != 0 {
		goto T
	}
	bu = m.G1
	Fn11792(m, bu+88765, 2429, bu+1278)
	a = m.M
	q = c
	r = 0
	goto e
o:
	Fn11751(m, at)
	a = m.M
	Fn11751(m, as)
	a = m.M
	Fn11751(m, ar)
	a = m.M
	if R == 0 {
		goto v
	}
	c = R
	goto w
A:
	bf = 0
	R = ak
	ar = be
	as = bf
	at = bf
	goto o
B:
	be = 0
	goto A
U:
	aN = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[173])))
	am = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[174])))
	cq = *(*int32)(unsafe.Add(a, uint32(am)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cp, am, cq)
	a = m.M
	if u == 0 {
		goto V
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		k = u
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aO + 1
	k = u
C:
	cu = m.G1
	an = 0
	aR = 2431
	P = m.Env.PyObject_Repr(m, k)
	a = m.M
	if P == an {
		E = an
		F = k
		G = aR
		goto j
	}
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[175])))
	cw = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cx = m.G33
	if cw == cx {
		i = P
		goto W
	}
	aS = Fn11979(m, P, cv)
	a = m.M
	if aS == 0 {
		E = an
		F = k
		G = aR
		goto j
	}
	i = aS
W:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	cy = m.G1
	aV = 2431
	ao = 0
	Q = m.Env.PyObject_Repr(m, g)
	a = m.M
	if Q == ao {
		goto E
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[175])))
	cA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cB = m.G33
	if cA == cB {
		l = Q
		goto X
	}
	aW = Fn11979(m, Q, cz)
	a = m.M
	if aW == 0 {
		goto E
	}
	l = aW
X:
	aX = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	aY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	cE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = 25
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a0 = 31
	a1 = 2
	a2 = 7
	v = Fn12022(m, b+80, 4, cE+cF+ap, aZ<<(uint(ap)%32)>>(uint(a0)%32)+int32(uint32(aZ)>>(uint(a1)%32))&a2|(aY<<(uint(ap)%32)>>(uint(a0)%32)+int32(uint32(aY)>>(uint(a1)%32))&a2))
	a = m.M
	if v != 0 {
		goto Y
	}
	A = i
	V = ao
	W = l
	X = 0
	Y = aV
	goto k
h:
	aJ = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd
	aK = 2427
	ce = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[179])))
	d = Fn11779(m, ce, b+80, 1)
	a = m.M
	if d == 0 {
		e = aK
		goto a
	}
	cf = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[178])))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aL == 0 {
		goto Z
	}
	ch = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	aj = ch
aa:
	if aj != 0 {
		c = aj
		goto w
	}
	cj = m.G4
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_ExceptionMatches(m, ck)
	a = m.M
	if cl == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	ak = 0
	aM = m.Env.PyModule_GetName(m, d)
	a = m.M
	if aM == ak {
		goto B
	}
	t = m.Env.PyUnicode_FromString(m, aM)
	a = m.M
	if t == 0 {
		goto B
	}
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[180])))
	O = m.Env.PyUnicode_Concat(m, t, cn)
	a = m.M
	if O == 0 {
		be = t
		goto A
	}
	al = m.Env.PyUnicode_Concat(m, O, N)
	a = m.M
	if al != 0 {
		goto ab
	}
	R = ak
	ar = t
	as = O
	at = 0
	goto o
F:
	if aI == 0 {
		goto U
	}
	goto h
i:
	aF = 2426
	h = m.Env.PyObject_RichCompare(m, g, s, int32(2))
	a = m.M
	if h == 0 {
		e = aF
		goto a
	}
	b8 = m.G26
	if h == b8 {
		goto G
	}
	b9 = m.G14
	if h == b9 {
		goto G
	}
	ca = m.G5
	if h != ca {
		goto ac
	}
G:
	cb = m.G26
	ai = base.B2i32(h == cb)
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto H
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if ai < 0 {
		e = aF
		goto a
	}
	aI = ai
	goto F
ae:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b4 = m.G25
	if ah == b4 {
		goto i
	}
	b5 = m.G27
	if ah != b5 {
		goto af
	}
	if g == s {
		goto h
	}
	goto i
ag:
	if o == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
p:
	bY = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[170])))
	bZ = m.G5
	if s != bZ {
		goto ae
	}
	b0 = m.G5
	if g != b0 {
		goto i
	}
	goto h
q:
	if l2 != 1 {
		goto O
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aC + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	g = K
	goto p
r:
	bT = m.G1
	bU = Fn11978(m, l3, l1+l2<<2, b+80, b+68, l2, af, bT+88792)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bU < 0 {
		goto ag
	}
	if l2 != 0 {
		g = o
		goto p
	}
	if o != 0 {
		g = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J + 88792
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J + 107070
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, J+106450, b+48)
	a = m.M
	goto b
N:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aB + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	goto r
af:
	b6 = m.G33
	if ah != b6 {
		goto i
	}
	if g == s {
		goto h
	}
	b7 = m.Env.PyUnicode_Equal(m, g, s)
	a = m.M
	aI = base.B2i32(b7 != 0)
	goto F
ac:
	cc = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	ai = cc
	goto ad
Z:
	ci = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	aj = ci
	goto aa
ab:
	co = m.Env.PyImport_GetModule(m, al)
	a = m.M
	R = co
	ar = t
	as = O
	at = al
	goto o
V:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto I
	}
	cr = m.G20
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aP, cs)
	a = m.M
	if ct != 0 {
		goto aj
	}
	e = 2431
	goto a
I:
	aQ = Fn11799(m, am)
	a = m.M
	if aQ != 0 {
		k = aQ
		goto C
	}
	e = 2431
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
E:
	bd = 0
	A = i
	V = ao
	W = bd
	X = bd
	Y = aV
	goto k
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	cG = m.G4
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	w = Fn11785(m, cH, b+76, -2147483647)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a7 {
		goto L
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a8
	if a8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	a9 = 2431
	if w == 0 {
		e = a9
		goto a
	}
	aq = 0
	Fn11826(m, w, aq, aq, aq)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		e = a9
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	bc = 2431
	if bb != 0 {
		e = bc
		goto a
	}
	bL = bc
	bM = w
	goto s
R:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bj {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bj + 1
ak:
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bk + 1
al:
	au = 2
	av = b + 80
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		f = z
		S = av
		j = y
		T = au
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		f = z
		S = av
		j = y
		T = au
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = z
	S = av
	j = y
	T = au
	goto m
T:
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bv {
		goto M
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bw
	if bw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
M:
	cM = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[181])))
	bx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bx {
		q = c
		r = ax
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bx + 1
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[181])))
	q = c
	r = cO
	goto e
}
