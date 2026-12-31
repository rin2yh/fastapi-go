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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 24116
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
	be = k + 29040
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, k+106331, b)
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
	Fn277(m, bp+24112, 766, bp+2009)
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
	Fn277(m, bD+24112, 766, bD+2009)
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
	z = *(*int32)(unsafe.Add(a, uint32(ba+905140+bb<<2)+3088))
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
	bY = Fn411(m, l3, l1+l2<<2, b+64, V, b+96, l2, O, bX+24116, V)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 24116
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 106951
	b9 = m.G16
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, q+106331, b+32)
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
	be = k + 106951
	goto M
}
func Fn509(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, K, s, L, N, O, j, P, Q, R, t, S, T, U, V, W int32
	var u, X, g, k, Y, v, l, w, x, y, z, h, Z, A, n, o int32
	var p, aa, ab, q, B, ac, r, ad, ae, af, C, ag, ah, ai, aj, ak int32
	var al, am, D, an, ao, ap, E, aq, ar, F, as, at, au, av, aw, ax int32
	var G, ay, az, aA, aB, aC, aD, aE, aF, i, aG, H, I, aH, aI, c int32
	var J, b int32
	var aJ, aK, d, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = m.G25
	if f != K {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = m.G25
	if s != L {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	N = m.G26
	if base.F64_le(aK, aJ) == 0 {
		goto b
	}
	b = N
a:
	return b
d:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	return c
f:
	aI = m.G14
	c = aI
	goto d
g:
	aH = m.G26
	if I < 1 {
		c = aH
		goto d
	}
	goto f
e:
	aG = m.G26
	if i == 0 {
		c = aG
		goto d
	}
	if g&2 != 0 {
		goto k
	}
	H = i
l:
	I = H
	goto g
b:
	aF = m.G14
	return aF
m:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = aD - aE
	goto e
c:
	aC = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	b = aC
	goto a
i:
	V = m.G27
	if f != V {
		goto n
	}
	W = m.G26
	if l0 == l1 {
		b = W
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G27
	if u != X {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != k {
		goto p
	}
	h = int32(uint32(g) >> 3)
q:
	Z = m.G26
	if h == 0 {
		c = Z
		goto d
	}
	if h == 1 {
		goto m
	}
	A = h<<2 + 8
	n = l0 + A
	o = l1 + A
	p = h
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	q = aa - ab
	if uint32(p) < 2 {
		i = q
		goto e
	}
	B = -4
	if q == 0 {
		n = n + B
		o = o + B
		p = p + -1
		goto r
	}
	i = q
	goto e
j:
	O = m.G27
	if s != O {
		goto c
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(j) {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = m.G26
	if base.F64_le(d, base.F64_convert_i32_s(P*(1-j&3))) == 0 {
		goto b
	}
	b = Q
	goto a
s:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto t
	}
	R = m.G26
	if base.F64_le(d, float64(0)) == 0 {
		goto b
	}
	b = R
	goto a
t:
	t = j & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto u
	}
	if 1 < uint32(t) {
		goto b
	}
	S = m.G26
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		b = S
		goto a
	}
v:
	U = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	return U
u:
	T = m.G26
	if t == 0 {
		b = T
		goto a
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto v
n:
	aj = m.G33
	if f != aj {
		goto w
	}
	ak = m.G26
	if l0 == l1 {
		b = ak
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G33
	if al != am {
		goto c
	}
	D = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if D != -1 {
		goto h
	}
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto h
	}
	return 0
o:
	ac = m.G25
	if u != ac {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = m.G26
	if base.F64_ge(e, base.F64_convert_i32_s(ad*(1-r&3))) != 0 {
		b = ae
		goto a
	}
	goto b
p:
	Y = m.G26
	v = 3
	l = g & v
	w = k & v
	if uint32(w) < uint32(l) {
		c = Y
		goto d
	}
	if uint32(l) < uint32(w) {
		goto f
	}
	x = 3
	y = int32(uint32(g) >> (uint(x) % 32))
	z = (y - int32(uint32(k)>>(uint(x)%32))) * (1 - l)
	if z != 0 {
		I = z
		goto g
	}
	h = y
	goto q
x:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto y
	}
	af = m.G26
	if base.F64_ge(e, float64(0)) == 0 {
		goto b
	}
	b = af
	goto a
y:
	C = r & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto z
	}
	ag = m.G26
	if 1 < uint32(C) {
		b = ag
		goto a
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		goto b
	}
A:
	ai = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	return ai
z:
	if C == 0 {
		goto b
	}
	ah = m.G26
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		b = ah
		goto a
	}
	goto A
w:
	aq = m.G42
	if f != aq {
		goto B
	}
	ar = m.G26
	if l0 == l1 {
		b = ar
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G42
	if F != as {
		goto C
	}
	at = Fn510(m, l0, l1)
	a = m.M
	return at
h:
	ao = m.G14
	ap = m.G26
	if D < 1 {
		goto D
	}
	E = ao
E:
	return E
D:
	E = ap
	goto E
B:
	aw = m.G38
	if f != aw {
		goto c
	}
	ax = m.G26
	if l0 == l1 {
		b = ax
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = m.G38
	if G != ay {
		goto F
	}
	az = Fn512(m, l0, l1)
	a = m.M
	return az
C:
	au = m.G38
	if F != au {
		goto c
	}
	av = Fn511(m, l0, l1)
	a = m.M
	return av
F:
	aA = m.G42
	if G != aA {
		goto c
	}
	aB = Fn513(m, l0, l1)
	a = m.M
	return aB
k:
	H = 0 - i
	goto l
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
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 79744
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K + 106951
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, K+106331, c)
	a = m.M
b:
	ar = m.G1
	Fn780(m, ar+79661, 457, ar+2244)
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
	Fn780(m, bC+79661, bB, bC+2244)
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
	bK = Fn927(m, l3, l1+l2<<2, c+56, S, c+52, l2, Q, bJ+79744, S)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I + 79744
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = I + 106951
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, I+106331, c+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 96160
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 29040
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, F+106331, b)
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
	Fn1193(m, bI+96100, 546, bI+2429)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 96160
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 29040
	cy = m.G16
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, V+106331, b+32)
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
	Fn1193(m, bw+96100, B, bw+2429)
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
	bR = Fn1234(m, l3, ar, b+56, b+72, l2, E, bQ+96160)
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
	bM = Fn1234(m, l3, ar, b+56, b+72, l2, E, bL+96160)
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
	Fn1193(m, bp+96100, 548, bp+2429)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	cA = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[26])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 72811
	bW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	au = n + 7696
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
	aw = n + 29040
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	bX = m.G16
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, n+106331, b)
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
	Fn1463(m, az+72794, 59, az+2859)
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
	Fn1463(m, bz+72794, y, bz+2859)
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
	Z = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[27])))
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aD {
		l = c
		d = b
		i = Z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[27])))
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
	bL = Fn1510(m, l3, l1+l2<<2, b+64, b+56, l2, T, bK+72811)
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
	E = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 72811
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 106951
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, F+106331, b+32)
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
	I = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[28])))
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
	au = n + 8377
	goto L
M:
	av = 1
	goto N
O:
	aw = n + 106951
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
	b7 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[29])))
	aa = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[30])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[32])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[33])))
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
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[33])))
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
	co = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[36])))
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
	ct = *(*int32)(unsafe.Add(a, uint32(P+185136+ag<<2)))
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
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[37])))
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
	m.Env.PyErr_SetString(m, cz, cx+58617)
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
func Fn2427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, by, b, d, S, T, i, U, V, bz, L, N, W, X, Y, bA int32
	var bB, j, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, B, aj, C, bC int32
	var bD, bE, g, q, bF, bG, bH, ak, al, am, D, O, bI, bJ, bK, an int32
	var ao, bL, bM, k, ap, aq, bN, ar, bO, as, bP, bQ, e, at, au, av int32
	var h, bR, aw, bS, bT, ax, bU, bV, bW, bX, ay, E, az, aA, aB, aC int32
	var aD, aE, aF, bY, P, bZ, w, aG, aH, b0, b1, b2, aI, l, b3, aJ int32
	var b4, aK, b5, b6, f, aL, aM, b7, aN, b8, aO, b9, ca, n, cb, aP int32
	var cc, aQ, cd, ce, t, aR, aS, cf, cg, Q, R, aT, aU, aV, aW, aX int32
	var u, x, aY, aZ, o, a0, a1, a2, a3, a4, a5, F, ch, a6, ci, a7 int32
	var cj, ck, a8, G, a9, ba, bb, bc, bd, r, be, bf, bg, y, v, z int32
	var bh, bi, H, I, bj, bk, c, bl, A, J, bm, bn, bo, bp, bq, br int32
	var bs, K, cl, cm, cn, bt, bu, bv, bw, bx, s int32
	var co int64
	_, _ = bE, cn
	p = 0
	by = m.G0
	b = by - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == p {
		s = p
		goto c
	}
	S = 1
	if S < l2 {
		goto G
	}
	T = S
H:
	i = m.Env.PyTuple_FromArray(m, l1+4, T+-1)
	a = m.M
	if i != 0 {
		goto I
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		s = p
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V == 0 {
		bs = p
		goto i
	}
	s = p
c:
	m.G0 = b + 80
	return s
b:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	bx = m.G1
	Fn2266(m, bx+11606, 514, bx+777)
	a = m.M
	s = p
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 11825
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 106951
	cl = m.G16
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, K+106331, b+32)
	a = m.M
	goto b
i:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = bs
	goto c
I:
	bz = m.G1
	co = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto m
	}
	if l2 == 0 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
J:
	X = 1
	if l2 < X {
		goto L
	}
	Y = X
M:
	bA = m.G1
	bB = Fn2356(m, l3, l1+l2<<2, b+64, d, b+60, Y, L, bA+11825, 1)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bB < 0 {
		goto N
	}
	if 0 < l2 {
		g = j
		goto e
	}
	Z = (1 - l2) & 7
	if Z == 0 {
		ae = l2
		goto O
	}
	aa = l2
	ab = Z
P:
	if j == 0 {
		goto l
	}
	ac = aa + 1
	ad = ab + -1
	if ad != 0 {
		aa = ac
		ab = ad
		goto P
	}
	ae = ac
O:
	if uint32(l2+6) < 7 {
		g = j
		goto e
	}
	af = ae + -1
Q:
	if j == 0 {
		goto l
	}
	ag = af + 8
	if ag != 0 {
		af = ag
		goto Q
	}
	g = j
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto R
	}
	bF = m.G1
	bG = m.G6
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+52997)
	a = m.M
	c = 515
a:
	bl = m.G1
	Fn2266(m, bl+11606, c, bl+777)
	a = m.M
	A = 0
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bn
	if bn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		s = A
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		s = A
		goto c
	}
	bs = A
	goto i
G:
	T = l2
	goto H
m:
	if l2 < 1 {
		goto S
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	g = B
	goto e
L:
	Y = l2
	goto M
N:
	if j == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 11825
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 106951
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, C+106331, b)
	a = m.M
	goto b
R:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	al = b + 68
	am = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[39])))
	O = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[40])))
	if O != bI {
		goto V
	}
	an = 24
W:
	ao = *(*int32)(unsafe.Add(a, uint32(D+an)))
	if ao == 0 {
		goto p
	}
	bL = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, D, al, -2147483646, 0)
	a = m.M
	k = bL
X:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if k != 0 {
		goto Y
	}
	c = 515
	goto a
p:
	bM = m.Env.PyObject_VectorcallDict(m, D, al, int32(-2147483646), int32(0))
	a = m.M
	k = bM
	goto X
V:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+85)))
	if bJ&8 == 0 {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(O)+28))
	an = bK
	goto W
Y:
	bN = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[41])))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if as == 0 {
		goto Z
	}
	bP = m.T0[as].(func(*base.Module, int32, int32) int32)(m, k, ar)
	a = m.M
	e = bP
aa:
	if e == 0 {
		r = k
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	av = 0
	h = m.Env.PyDict_Copy(m, d)
	a = m.M
	if h != 0 {
		goto ab
	}
	y = av
	v = e
	z = 515
g:
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if y == 0 {
		c = z
		goto a
	}
	H = y
	I = z
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		c = I
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		c = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	c = I
	goto a
Z:
	bQ = m.Env.PyObject_GetAttr(m, k, ar)
	a = m.M
	e = bQ
	goto aa
d:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	bg = 515
	if e == 0 {
		c = bg
		goto a
	}
	y = 0
	v = e
	z = bg
	goto g
ab:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+64))
	if aw == 0 {
		goto ad
	}
	bS = m.G1
	bT = m.Env.Py_EnterRecursiveCall(m, bS+14034)
	a = m.M
	if bT != 0 {
		r = h
		goto d
	}
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, e, i, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ax != 0 {
		E = ax
		goto u
	}
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU != 0 {
		r = h
		goto d
	}
	bV = m.G1
	bW = m.G24
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	m.Env.PyErr_SetString(m, bX, bV+53150)
	a = m.M
	r = h
	goto d
u:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	aF = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[42])))
	P = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[43])))
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bY, P, bZ)
	a = m.M
	if w == 0 {
		goto ae
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		l = w
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aG + 1
	l = w
y:
	b3 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[44])))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aK == 0 {
		goto af
	}
	b5 = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, l, aJ)
	a = m.M
	f = b5
ag:
	if f != 0 {
		goto ah
	}
	y = av
	v = l
	z = 516
	goto g
ad:
	ay = m.Env.PyObject_Call(m, e, i, h)
	a = m.M
	if ay == 0 {
		r = h
		goto d
	}
	E = ay
	goto u
ae:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto z
	}
	b0 = m.G20
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aH, b1)
	a = m.M
	if b2 != 0 {
		goto ai
	}
	c = 516
	goto a
z:
	aI = Fn2273(m, P)
	a = m.M
	if aI != 0 {
		l = aI
		goto y
	}
	c = 516
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
af:
	b6 = m.Env.PyObject_GetAttr(m, l, aJ)
	a = m.M
	f = b6
	goto ag
ah:
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	b7 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[45])))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aO == 0 {
		goto aj
	}
	b9 = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, g, aN)
	a = m.M
	n = b9
ak:
	if n != 0 {
		goto al
	}
	H = f
	I = 516
	goto ac
aj:
	ca = m.Env.PyObject_GetAttr(m, g, aN)
	a = m.M
	n = ca
	goto ak
al:
	cb = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[46])))
	cc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aQ == 0 {
		goto am
	}
	cd = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, n, aP)
	a = m.M
	t = cd
an:
	if t != 0 {
		goto ao
	}
	y = f
	v = n
	z = 516
	goto g
am:
	ce = m.Env.PyObject_GetAttr(m, n, aP)
	a = m.M
	t = ce
	goto an
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	cf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cg = m.G32
	if cf == cg {
		goto ap
	}
	aX = -2147483647
	u = 0
	x = f
	aY = b + 68
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	aZ = 0
	o = Fn2257(m, x, aY, aX, aZ)
	a = m.M
	if u == aZ {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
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
	F = 516
	if o == 0 {
		c = F
		goto a
	}
	ch = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[47])))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if a7 == 0 {
		goto ar
	}
	cj = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, g, a6, o)
	a = m.M
	a8 = cj
as:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if a8 < 0 {
		goto at
	}
	if 1073741823 < G {
		goto E
	}
	a9 = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		A = ba
		goto n
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	A = bc
	goto n
ap:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aT {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aT + 1
au:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
av:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto F
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aX = 2
	u = R
	x = Q
	aY = b + 64
	goto aq
ar:
	ck = m.Env.PyObject_SetAttr(m, g, a6, o)
	a = m.M
	a8 = ck
	goto as
at:
	if 1073741823 < G {
		c = F
		goto a
	}
	bd = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		c = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = F
	goto a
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
	cp = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[49])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 59185
	bW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	aD = k + 7696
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
	aF = k + 29040
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	bX = m.G16
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, k+106331, b)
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
	Fn3552(m, aK+59166, 43, aK+3459)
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
	Fn3552(m, bv+59166, bs, bv+3459)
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
	Fn3552(m, bp+59166, J, bp+3459)
	a = m.M
	u = 0
d:
	v = c
	w = u
	goto k
A:
	aP = m.G1
	Fn3552(m, aP+59166, 49, aP+3459)
	a = m.M
	g = 0
	goto a
o:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[52])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[50])))
	Z = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[51])))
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
	bH = Fn3650(m, l3, l1+l2<<2, b+80, b+64, l2, P, bG+59185)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 59185
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 106951
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, z+106331, b+32)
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
	aD = k + 8377
	goto L
M:
	aE = 1
	goto N
O:
	aF = k + 106951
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
	a9 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[53])))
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
	Fn3552(m, a8+59166, 51, a8+3459)
	a = m.M
	u = 0
	goto d
Q:
	a3 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[50])))
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[51])))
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
	cu = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 40445
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29040
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, q+106331, b)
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
	Fn3811(m, a1+40416, 1593, a1+1634)
	a = m.M
	a2 = 0
r:
	m.G0 = b + 192
	return a2
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 40445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29040
	cr = m.G16
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, t+106331, b+32)
	a = m.M
	goto c
b:
	cb = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[62])))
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
	e = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[63])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[64])))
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
	E = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[61])))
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
	a5 = Fn3972(m, l3, l1+l2<<2, b+64, y, b+128, l2, v, a4+40445, y)
	a = m.M
	if a5 < y {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a6 != 0 {
		goto V
	}
	a7 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[61])))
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
	Fn3811(m, aT+40416, 1809, aT+1634)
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
	W = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[65])))
	if 7 < W {
		goto V
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	if bJ != 196 {
		goto V
	}
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[65]))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(bA+943348+W<<2+3644))) = l0
	return
U:
	return
V:
	bK = *(*int32)(unsafe.Add(a, uint32(bz)+160))
	m.T0[bK].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto U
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
	bA = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	cg = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[67])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 67336
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 29040
	bD = m.G16
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, E+106331, b)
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
	Fn6255(m, by+67320, 998, by+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 67336
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 29040
	cd = m.G16
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, K+106331, b+32)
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
	bN = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[68])))
	X = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[69])))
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
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[70])))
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
	Fn6255(m, bl+67320, g, bl+2714)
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
	bH = Fn6687(m, l3, af, b+56, T, b+72, l2, D, bG+67336, T)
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
	bC = Fn6687(m, l3, af, b+56, Q, b+72, l2, D, bB+67336, Q)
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
	bT = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[68])))
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[69])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[71])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[68])))
	aa = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[72])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[70])))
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
	cp = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[75])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 106951
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, v+106331, b+16)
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
	Fn7155(m, aq+85831, 72, aq+2472)
	a = m.M
	u = 0
e:
	m.G0 = b + 160
	return u
H:
	ar = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[77])))
	S = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[78])))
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
	az = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[79])))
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
	Fn7155(m, bh+85831, e, bh+2472)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 106951
	bP = m.G16
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, w+106331, b+48)
	a = m.M
	goto b
p:
	if l2 != 1 {
		goto G
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 86808
	bI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, R+96443, b)
	a = m.M
	goto b
q:
	bu = m.G1
	bv = Fn7261(m, l3, l1+l2<<2, b+96, b+128, l2, L, bu+86808)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, af+96443, b+80)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[80])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[79])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[81])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[82])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[83])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[84])))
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
	m.Env.PyErr_SetString(m, bZ, bX+67988)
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
	Fn7155(m, bS+94439, c, bS+2472)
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
	al = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[85])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[87])))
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
	b6 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[77])))
	W = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[88])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[89])))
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
	bJ = 29040
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI + bJ
	cV = m.G34
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, bI+55460, b+32)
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
	ck = m.Env.PyErr_Format(m, cj, ch+106415, b)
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
	aS = 29040
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR + aS
	cl = m.G34
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, aR+55460, b+16)
	a = m.M
	q = d
	r = aQ
	goto b
ai:
	aS = 106951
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
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[90])))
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
	l = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[91])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[84])))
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
	bJ = 106951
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
	cp = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[94])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 106951
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, v+106331, b+16)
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
	Fn7457(m, aq+83238, 22, aq+2538)
	a = m.M
	u = 0
e:
	m.G0 = b + 160
	return u
H:
	ar = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[96])))
	S = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[97])))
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
	az = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[98])))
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
	Fn7457(m, bh+83238, e, bh+2538)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 106951
	bP = m.G16
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, w+106331, b+48)
	a = m.M
	goto b
p:
	if l2 != 1 {
		goto G
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 86808
	bI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, R+96443, b)
	a = m.M
	goto b
q:
	bu = m.G1
	bv = Fn7545(m, l3, l1+l2<<2, b+96, b+128, l2, L, bu+86808)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, af+96443, b+80)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[99])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[98])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[100])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[101])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[102])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[103])))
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
	W = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[104])))
	if 7 < W {
		goto V
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	if bJ != 196 {
		goto V
	}
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[104]))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(bA+974100+W<<2+1912))) = l0
	return
U:
	return
V:
	bK = *(*int32)(unsafe.Add(a, uint32(bz)+160))
	m.T0[bK].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto U
}
func Fn8341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	cr = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[106])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 16354
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 29040
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, G+106331, b)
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
	Fn8159(m, bJ+16329, 75, bJ+1010)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 16354
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 29040
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, N+106331, b+32)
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
	b7 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[107])))
	ac = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[108])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[109])))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aW == 0 {
		goto Y
	}
	ce = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, i, aV)
	a = m.M
	e = ce
Z:
	ad = 77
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
	Fn8159(m, by+16329, C, by+1010)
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
	bS = Fn8325(m, l3, an, b+64, b+56, l2, F, bR+16354)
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
	bN = Fn8325(m, l3, an, b+64, b+56, l2, F, bM+16354)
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
		C = 76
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
	al = 76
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
	bo = 77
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
	b6 = Fn8193(m, aI, b5)
	a = m.M
	if b6 != 0 {
		goto aj
	}
	ai = 0
	aj = f
	ak = c
	al = 76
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
	aU = Fn8162(m, ac)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[110])))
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
	z = Fn8152(m, y, a7, a6, a8)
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
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[111])))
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
func Fn8771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bF, b, ac, bG, ad, S, T, ae, U, af, bH, bI, ag, C, ah, V int32
	var bJ, D, bK, bL, bM, E, ai, aj, F, ak, W, X, al, G, am, c int32
	var bN, an, d, bO, ao, bP, p, bQ, ap, aq, ar, bR, bS, bT, H, as int32
	var at, au, bU, h, av, bV, bW, aw, I, ax, J, bX, ay, bY, az, bZ int32
	var b0, i, aA, j, aB, aC, aD, b1, aE, b2, aF, b3, b4, k, q, aG int32
	var aH, aI, aJ, u, aK, aL, b5, b6, Y, Z, aM, aN, aO, aP, r, aQ int32
	var v, aR, aS, aT, aU, aV, aW, aX, aY, b7, aZ, b8, a0, b9, ca, e int32
	var cb, a1, cc, a2, cd, ce, f, w, a3, a4, a5, a6, cf, cg, aa, ab int32
	var a7, a8, a9, ba, bb, s, bc, x, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, K, bo, y, z, A, bp, bq, br, L, N, O, P, bs int32
	var bt, l, n, o, bu, bv, bw, bx, by, bz, g, bA, t, Q, bB, bC int32
	var R, bD, bE, B int32
	var ch int64
	_, _, _ = bM, bQ, bT
	bF = m.G0
	b = bF - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ac = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	ch = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ch
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto f
	}
	if S == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 81744
	bQ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	ap = p + 7696
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	if l2 < 1 {
		goto M
	}
	aq = 2
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	if l2 < 1 {
		goto O
	}
	ar = p + 29040
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, p+106331, b)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	au = m.G1
	Fn8569(m, au+81725, 947, au+1614)
	a = m.M
	B = 0
c:
	m.G0 = b + 80
	return B
q:
	av = 949
	if h == 0 {
		g = av
		goto a
	}
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[115])))
	aw = Fn8700(m, h, bW)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if aw < 0 {
		goto Q
	}
	if 1073741823 < I {
		goto r
	}
	ax = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw == 0 {
		goto R
	}
	if 1073741823 < J {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
S:
	bX = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[114])))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if az == 0 {
		goto T
	}
	bZ = m.T0[az].(func(*base.Module, int32, int32) int32)(m, d, ay)
	a = m.M
	i = bZ
U:
	aA = 0
	if i != 0 {
		goto V
	}
	bo = 0
W:
	y = bo
	z = 0
	A = aA
h:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	br = 950
	if A == 0 {
		l = y
		n = z
		o = br
		goto i
	}
	L = y
	N = z
	O = br
	P = A
X:
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bs {
		l = L
		n = N
		o = O
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bt
	if bt != 0 {
		l = L
		n = N
		o = O
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	l = L
	n = N
	o = O
i:
	if n == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		g = o
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		g = o
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		g = o
		goto a
	}
	by = l
	bz = o
Y:
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	g = bz
a:
	bA = m.G1
	Fn8569(m, bA+81725, g, bA+1614)
	a = m.M
	t = 0
t:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bB {
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bC
	if bC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		B = t
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bD {
		B = t
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bE
	if bE != 0 {
		B = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	B = t
	goto c
Z:
	bU = m.Env.PyObject_GetAttr(m, d, an)
	a = m.M
	h = bU
	goto q
d:
	bN = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[114])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if ao == 0 {
		goto Z
	}
	bP = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, an)
	a = m.M
	h = bP
	goto q
n:
	switch l2 + -1 {
	case 0:
		W = 0
		goto u
	case 1:
		goto aa
	default:
		goto J
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
o:
	bH = m.G1
	bI = Fn8670(m, l3, l1+l2<<2, b+56, b+72, l2, S, bH+81744)
	a = m.M
	if bI < 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag != 0 {
		V = ag
		goto ab
	}
	C = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	V = C
ab:
	if l2 != 0 {
		c = V
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bJ != 0 {
		c = V
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 81744
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 106951
	bK = m.G16
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, D+106331, b+32)
	a = m.M
	goto f
p:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < af {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = af + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	goto o
I:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ae {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ae + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto p
u:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < al {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = al + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	if W != 0 {
		c = W
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < am {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = am + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	c = G
	goto d
aa:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	W = F
	goto u
K:
	ap = p + 8377
	goto L
M:
	aq = 1
	goto N
O:
	ar = p + 106951
	goto P
e:
	L = K
	N = 0
	O = 952
	P = c
	goto X
v:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		K = f
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		K = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	K = f
	goto e
Q:
	if 1073741823 < I {
		g = av
		goto a
	}
	bk = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	bl = 949
	if bk == 0 {
		by = h
		bz = bl
		goto Y
	}
	g = bl
	goto a
R:
	if 1073741823 < J {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
ai:
	b7 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[114])))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if a0 == 0 {
		goto aj
	}
	b9 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, d, aZ)
	a = m.M
	e = b9
ak:
	if e != 0 {
		goto al
	}
	K = 0
	goto e
T:
	b0 = m.Env.PyObject_GetAttr(m, d, ay)
	a = m.M
	i = b0
	goto U
V:
	j = m.Env.PyNumber_Negative(m, i)
	a = m.M
	if j == 0 {
		aB = 0
		y = aB
		z = aB
		A = i
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	b1 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[116])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aF == 0 {
		goto am
	}
	b3 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	k = b3
an:
	if k != 0 {
		goto ao
	}
	y = 0
	z = j
	A = aA
	goto h
am:
	b4 = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	k = b4
	goto an
ao:
	q = m.Env.PyNumber_FloorDivide(m, j, k)
	a = m.M
	if q == 0 {
		y = 0
		z = j
		A = k
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	u = m.Env.PyNumber_Negative(m, q)
	a = m.M
	if u == 0 {
		bo = q
		goto W
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G32
	if b5 == b6 {
		goto ap
	}
	r = 0
	aQ = b + 60
	v = c
	aR = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	aS = Fn8555(m, v, aQ, aR)
	a = m.M
	if r == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	if aS != 0 {
		t = aS
		goto t
	}
	g = 950
	goto a
ap:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aM {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aM + 1
ar:
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
as:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	r = Z
	aQ = b + 56
	v = Y
	aR = 2
	goto aq
aj:
	ca = m.Env.PyObject_GetAttr(m, d, aZ)
	a = m.M
	e = ca
	goto ak
al:
	cb = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[116])))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if a2 == 0 {
		goto at
	}
	cd = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, d, a1)
	a = m.M
	f = cd
au:
	if f == 0 {
		goto v
	}
	w = m.Env.PyNumber_FloorDivide(m, e, f)
	a = m.M
	if w == 0 {
		goto v
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G32
	if cf == cg {
		goto av
	}
	bb = -2147483647
	s = 0
	bc = b + 60
	x = c
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	bd = Fn8555(m, x, bc, bb)
	a = m.M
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
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	if bd != 0 {
		t = bd
		goto t
	}
	g = 952
	goto a
at:
	ce = m.Env.PyObject_GetAttr(m, d, a1)
	a = m.M
	f = ce
	goto au
av:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a7 + 1
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a8 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a8 + 1
ay:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	bb = 2
	s = ab
	bc = b + 56
	x = aa
	goto aw
}
func Fn9641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bB, b, ah, u, ai, J, aj, K, ak, L, al, bC, bD, N, am int32
	var O, an, P, ao, v, bE, bF, bG, bH, bI, ap, aq, Q, R, bJ, S int32
	var T, o, p, bK, bL, bM, bN, ar, f, g, as, at, au, av, aw, ax int32
	var bO, bP, bQ, bR, h, ay, az, aA, aB, aC, aD, d, j, k, aE, aF int32
	var bS, bT, aG, U, bU, aH, aI, bV, bW, bX, bY, bZ, b0, b1, b2, aJ int32
	var aK, b3, c, b4, b5, b6, aL, V, aM, aN, aO, aP, b7, b8, b9, ca int32
	var cb, aQ, W, cc, cd, q, X, w, Y, aR, e, aS, aT, aU, aV, aW int32
	var aX, ce, cf, cg, ch, i, aY, aZ, a0, ci, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, Z, aa, x, y, cj, ab, ac, ad, ae, a9, ba, bb, bc, l int32
	var z, n, A, bd, be, bf, bg, bh, bi, B, r, bj, bk, C, bl, bm int32
	var D, bn, bo, E, bp, bq, s, F, ck, cl, cm, G, br, bs, H, bt int32
	var bu, I, bv, bw, bx, t int32
	var cn, co, cp, cq, by, bz, cr, cs, bA, af int64
	var ct float64
	_, _ = bG, cm
	ag = 0
	bB = m.G0
	b = bB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ah = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == ag {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto u
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 47484
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29040
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, v+106331, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bx = m.G1
	Fn9529(m, bx+47478, 221, bx+2456)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 47484
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 29040
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, F+106331, b+32)
	a = m.M
	goto c
M:
	s = p + 2
	goto a
N:
	s = p + 3
	goto a
O:
	s = l2 + R
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = as + 1
P:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+52))
	aw = *(*int32)(unsafe.Add(a, uint32(au)+56))
	if aw == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ax == 0 {
		goto x
	}
	bO = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	h = bO
y:
	if h == 0 {
		goto Q
	}
	ay = 0
	az = 225
	aA = Fn9644(m, g, at)
	a = m.M
	if ay <= aA {
		goto R
	}
	aB = 0
	ab = aB
	ac = g
	ad = aB
	ae = az
z:
	a9 = m.G1
	Fn9529(m, a9+47478, ae, a9+2456)
	a = m.M
	l = ab
	z = ac
	n = ad
	A = ay
k:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if l == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if n == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	B = z
	r = A
S:
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto B
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		t = r
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		t = r
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		t = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = r
	goto e
C:
	ap = 3
	aq = l2 & ap
	if aq == ap {
		T = l2
		goto T
	}
	Q = b + 80 + l2<<2
	R = 0
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bJ == 0 {
		goto O
	}
	S = R + 1
	if aq^S != 3 {
		Q = Q + 4
		R = S
		goto U
	}
	T = l2 + S
T:
	if uint32(l2) < 3 {
		goto f
	}
	o = b + 80 + T<<2
	p = T
V:
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if bK == 0 {
		s = p
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bL != 0 {
		goto W
	}
	s = p + 1
	goto a
J:
	bH = m.G1
	bI = Fn9608(m, l3, ai, b+64, b+80, l2, u, bH+47484)
	a = m.M
	if bI < 0 {
		goto c
	}
	goto C
u:
	if l2 != 3 {
		goto L
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto f
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	bC = m.G1
	bD = Fn9608(m, l3, ai, b+64, b+80, l2, u, bC+47484)
	a = m.M
	if bD < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto C
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	goto v
K:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	goto w
W:
	bM = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bM == 0 {
		goto M
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bN == 0 {
		goto N
	}
	ar = p + 4
	if ar != 3 {
		o = o + 16
		p = ar
		goto V
	}
	goto f
x:
	if av == 0 {
		goto ad
	}
	bP = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if bP != 0 {
		bQ = Fn9642(m, f, g)
		a = m.M
		h = bQ
		goto y
	}
ad:
	bR = Fn9643(m, f, g)
	a = m.M
	h = bR
	goto y
ae:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		l = x
		z = d
		n = y
		A = ba
		goto k
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	l = x
	z = d
	n = y
	A = bc
	goto k
R:
	aD = 0
	d = g
	j = aD
	k = aD
	aE = aA
af:
	if aE != 0 {
		goto ag
	}
	x = k
	y = j
ah:
	cj = m.Env.PyObject_SetItem(m, f, d, h)
	a = m.M
	if 0 <= cj {
		goto ae
	}
	ab = x
	ac = d
	ad = y
	ae = 233
	goto z
Q:
	aC = m.G1
	Fn9529(m, aC+47478, 222, aC+2456)
	a = m.M
	B = g
	r = 0
	goto S
p:
	ab = e
	ac = Z
	ad = i
	ae = aa
	goto z
D:
	a8 = m.G1
	Fn9529(m, a8+47478, a7, a8+2456)
	a = m.M
	l = a6
	z = d
	n = j
	A = 0
	goto k
g:
	a6 = k
	a7 = 226
	goto D
ai:
	if 1073741823 < X {
		goto g
	}
	a5 = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto g
E:
	Z = e
	aa = az
	goto p
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = m.G27
	bT = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[119])))
	if aF != bS {
		goto aj
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if U&1 == 0 {
		goto ak
	}
	bU = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	c = bU
b:
	if c == 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G27
	b6 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[119])))
	if b4 != b5 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V&1 == 0 {
		goto al
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= 1073741823 {
		goto am
	}
	e = c
r:
	if k == 0 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto s
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+52))
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+56))
	if aW == 0 {
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if aX == 0 {
		goto F
	}
	ce = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	i = ce
G:
	if i != 0 {
		goto an
	}
	a6 = e
	a7 = 227
	goto D
ao:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aH != 0 {
		goto ap
	}
	aK = aJ
aq:
	b3 = m.Env.PyLong_FromLong(m, aK+-1)
	a = m.M
	c = b3
	goto b
aj:
	b0 = m.G25
	if aF != b0 {
		goto ar
	}
	ct = *(*float64)(unsafe.Add(a, uint32(d)+8))
	b1 = m.Env.PyFloat_FromDouble(m, base.F64_add(ct, float64(-1)))
	a = m.M
	c = b1
	goto b
ak:
	aH = U & 2
	aI = int32(uint32(U) >> 3)
	if aI == 1 {
		goto ao
	}
	if aI != 2 {
		goto as
	}
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	by = cp<<30 | cq
	if aH != 0 {
		goto at
	}
	bz = by
au:
	bV = m.Env.PyLong_FromLongLong(m, bz+-1)
	a = m.M
	c = bV
	goto b
as:
	bW = m.G27
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+48))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bZ = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, d, aG)
	a = m.M
	c = bZ
	goto b
at:
	bz = 0 - by
	goto au
ar:
	b2 = m.Env.PyNumber_Subtract(m, d, aG)
	a = m.M
	c = b2
	goto b
ap:
	aK = 0 - aJ
	goto aq
H:
	if 1073741823 < Y {
		e = w
		goto r
	}
	aR = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		e = w
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = w
	goto r
h:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if q == 0 {
		goto ai
	}
	w = q
	Y = X
	goto H
av:
	cd = m.Env.PyLong_FromLong(m, int32(uint32(W)>>1))
	a = m.M
	q = cd
	goto h
q:
	cc = m.Env.PyNumber_Rshift(m, c, aL)
	a = m.M
	q = cc
	goto h
al:
	aO = V & 2
	aP = int32(uint32(V) >> 3)
	if aP == 1 {
		goto aw
	}
	if aP != 2 {
		goto ax
	}
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bA = cr<<30 | cs
	if aO != 0 {
		goto ay
	}
	af = bA
az:
	if af < 0 {
		goto q
	}
	b7 = m.Env.PyLong_FromLongLong(m, int64(uint64(af)>>1))
	a = m.M
	q = b7
	goto h
am:
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	w = c
	Y = aN
	goto H
aw:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aO != 0 {
		goto aA
	}
	W = aQ
aB:
	if 0 <= W {
		goto av
	}
	goto q
ax:
	b8 = m.G27
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+48))
	cb = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	q = cb
	goto h
ay:
	af = 0 - bA
	goto az
aA:
	W = 0 - aQ
	goto aB
F:
	if aV == 0 {
		goto aC
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if cf != 0 {
		cg = Fn9642(m, f, e)
		a = m.M
		i = cg
		goto G
	}
aC:
	ch = Fn9643(m, f, e)
	a = m.M
	i = ch
	goto G
an:
	if j == 0 {
		goto t
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto t
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	a0 = Fn9627(m, h, i)
	a = m.M
	if !(0 <= a0) {
		Z = d
		aa = 228
		goto p
	}
	if a0 == 0 {
		x = e
		y = i
		goto ah
	}
	ci = m.Env.PyObject_SetItem(m, f, d, i)
	a = m.M
	if !(0 <= ci) {
		Z = d
		aa = 229
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a1 + 1
aD:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	a4 = Fn9644(m, e, at)
	a = m.M
	if 0 <= a4 {
		d = e
		j = i
		k = e
		aE = a4
		goto af
	}
	goto E
	goto E
}
func Fn9652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bB, b, ah, u, ai, J, aj, K, ak, L, al, bC, bD, N, am int32
	var O, an, P, ao, v, bE, bF, bG, bH, bI, ap, aq, Q, R, bJ, S int32
	var T, o, p, bK, bL, bM, bN, ar, f, g, as, at, au, av, aw, ax int32
	var bO, bP, bQ, bR, h, ay, az, aA, aB, aC, aD, d, j, k, aE, aF int32
	var bS, bT, aG, U, bU, aH, aI, bV, bW, bX, bY, bZ, b0, b1, b2, aJ int32
	var aK, b3, c, b4, b5, b6, aL, V, aM, aN, aO, aP, b7, b8, b9, ca int32
	var cb, aQ, W, cc, cd, q, X, w, Y, aR, e, aS, aT, aU, aV, aW int32
	var aX, ce, cf, cg, ch, i, aY, aZ, a0, ci, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, Z, aa, x, y, cj, ab, ac, ad, ae, a9, ba, bb, bc, l int32
	var z, n, A, bd, be, bf, bg, bh, bi, B, r, bj, bk, C, bl, bm int32
	var D, bn, bo, E, bp, bq, s, F, ck, cl, cm, G, br, bs, H, bt int32
	var bu, I, bv, bw, bx, t int32
	var cn, co, cp, cq, by, bz, cr, cs, bA, af int64
	var ct float64
	_, _ = bG, cm
	ag = 0
	bB = m.G0
	b = bB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ah = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == ag {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto u
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 5263
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29040
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, v+106331, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bx = m.G1
	Fn9529(m, bx+5257, 294, bx+2456)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 5263
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 29040
	ck = m.G16
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, F+106331, b+32)
	a = m.M
	goto c
M:
	s = p + 2
	goto a
N:
	s = p + 3
	goto a
O:
	s = l2 + R
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = as + 1
P:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+52))
	aw = *(*int32)(unsafe.Add(a, uint32(au)+56))
	if aw == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ax == 0 {
		goto x
	}
	bO = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	h = bO
y:
	if h == 0 {
		goto Q
	}
	ay = 0
	az = 299
	aA = Fn9644(m, g, at)
	a = m.M
	if ay <= aA {
		goto R
	}
	aB = 0
	ab = aB
	ac = g
	ad = aB
	ae = az
z:
	a9 = m.G1
	Fn9529(m, a9+5257, ae, a9+2456)
	a = m.M
	l = ab
	z = ac
	n = ad
	A = ay
k:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if l == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if n == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	B = z
	r = A
S:
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto B
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		t = r
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		t = r
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		t = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = r
	goto e
C:
	ap = 3
	aq = l2 & ap
	if aq == ap {
		T = l2
		goto T
	}
	Q = b + 80 + l2<<2
	R = 0
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bJ == 0 {
		goto O
	}
	S = R + 1
	if aq^S != 3 {
		Q = Q + 4
		R = S
		goto U
	}
	T = l2 + S
T:
	if uint32(l2) < 3 {
		goto f
	}
	o = b + 80 + T<<2
	p = T
V:
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if bK == 0 {
		s = p
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bL != 0 {
		goto W
	}
	s = p + 1
	goto a
J:
	bH = m.G1
	bI = Fn9608(m, l3, ai, b+64, b+80, l2, u, bH+5263)
	a = m.M
	if bI < 0 {
		goto c
	}
	goto C
u:
	if l2 != 3 {
		goto L
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto f
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	bC = m.G1
	bD = Fn9608(m, l3, ai, b+64, b+80, l2, u, bC+5263)
	a = m.M
	if bD < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto C
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	goto v
K:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	goto w
W:
	bM = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bM == 0 {
		goto M
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bN == 0 {
		goto N
	}
	ar = p + 4
	if ar != 3 {
		o = o + 16
		p = ar
		goto V
	}
	goto f
x:
	if av == 0 {
		goto ad
	}
	bP = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if bP != 0 {
		bQ = Fn9642(m, f, g)
		a = m.M
		h = bQ
		goto y
	}
ad:
	bR = Fn9643(m, f, g)
	a = m.M
	h = bR
	goto y
ae:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		l = x
		z = d
		n = y
		A = ba
		goto k
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	l = x
	z = d
	n = y
	A = bc
	goto k
R:
	aD = 0
	d = g
	j = aD
	k = aD
	aE = aA
af:
	if aE != 0 {
		goto ag
	}
	x = k
	y = j
ah:
	cj = m.Env.PyObject_SetItem(m, f, d, h)
	a = m.M
	if 0 <= cj {
		goto ae
	}
	ab = x
	ac = d
	ad = y
	ae = 307
	goto z
Q:
	aC = m.G1
	Fn9529(m, aC+5257, 296, aC+2456)
	a = m.M
	B = g
	r = 0
	goto S
p:
	ab = e
	ac = Z
	ad = i
	ae = aa
	goto z
D:
	a8 = m.G1
	Fn9529(m, a8+5257, a7, a8+2456)
	a = m.M
	l = a6
	z = d
	n = j
	A = 0
	goto k
g:
	a6 = k
	a7 = 300
	goto D
ai:
	if 1073741823 < X {
		goto g
	}
	a5 = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto g
E:
	Z = e
	aa = az
	goto p
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = m.G27
	bT = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[119])))
	if aF != bS {
		goto aj
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if U&1 == 0 {
		goto ak
	}
	bU = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	c = bU
b:
	if c == 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G27
	b6 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[119])))
	if b4 != b5 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V&1 == 0 {
		goto al
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= 1073741823 {
		goto am
	}
	e = c
r:
	if k == 0 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto s
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+52))
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+56))
	if aW == 0 {
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if aX == 0 {
		goto F
	}
	ce = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	i = ce
G:
	if i != 0 {
		goto an
	}
	a6 = e
	a7 = 301
	goto D
ao:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aH != 0 {
		goto ap
	}
	aK = aJ
aq:
	b3 = m.Env.PyLong_FromLong(m, aK+-1)
	a = m.M
	c = b3
	goto b
aj:
	b0 = m.G25
	if aF != b0 {
		goto ar
	}
	ct = *(*float64)(unsafe.Add(a, uint32(d)+8))
	b1 = m.Env.PyFloat_FromDouble(m, base.F64_add(ct, float64(-1)))
	a = m.M
	c = b1
	goto b
ak:
	aH = U & 2
	aI = int32(uint32(U) >> 3)
	if aI == 1 {
		goto ao
	}
	if aI != 2 {
		goto as
	}
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	by = cp<<30 | cq
	if aH != 0 {
		goto at
	}
	bz = by
au:
	bV = m.Env.PyLong_FromLongLong(m, bz+-1)
	a = m.M
	c = bV
	goto b
as:
	bW = m.G27
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+48))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bZ = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, d, aG)
	a = m.M
	c = bZ
	goto b
at:
	bz = 0 - by
	goto au
ar:
	b2 = m.Env.PyNumber_Subtract(m, d, aG)
	a = m.M
	c = b2
	goto b
ap:
	aK = 0 - aJ
	goto aq
H:
	if 1073741823 < Y {
		e = w
		goto r
	}
	aR = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		e = w
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = w
	goto r
h:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if q == 0 {
		goto ai
	}
	w = q
	Y = X
	goto H
av:
	cd = m.Env.PyLong_FromLong(m, int32(uint32(W)>>1))
	a = m.M
	q = cd
	goto h
q:
	cc = m.Env.PyNumber_Rshift(m, c, aL)
	a = m.M
	q = cc
	goto h
al:
	aO = V & 2
	aP = int32(uint32(V) >> 3)
	if aP == 1 {
		goto aw
	}
	if aP != 2 {
		goto ax
	}
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bA = cr<<30 | cs
	if aO != 0 {
		goto ay
	}
	af = bA
az:
	if af < 0 {
		goto q
	}
	b7 = m.Env.PyLong_FromLongLong(m, int64(uint64(af)>>1))
	a = m.M
	q = b7
	goto h
am:
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	w = c
	Y = aN
	goto H
aw:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aO != 0 {
		goto aA
	}
	W = aQ
aB:
	if 0 <= W {
		goto av
	}
	goto q
ax:
	b8 = m.G27
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+48))
	cb = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	q = cb
	goto h
ay:
	af = 0 - bA
	goto az
aA:
	W = 0 - aQ
	goto aB
F:
	if aV == 0 {
		goto aC
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if cf != 0 {
		cg = Fn9642(m, f, e)
		a = m.M
		i = cg
		goto G
	}
aC:
	ch = Fn9643(m, f, e)
	a = m.M
	i = ch
	goto G
an:
	if j == 0 {
		goto t
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto t
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	a0 = Fn9627(m, i, h)
	a = m.M
	if !(0 <= a0) {
		Z = d
		aa = 302
		goto p
	}
	if a0 == 0 {
		x = e
		y = i
		goto ah
	}
	ci = m.Env.PyObject_SetItem(m, f, d, i)
	a = m.M
	if !(0 <= ci) {
		Z = d
		aa = 303
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a1 + 1
aD:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	a4 = Fn9644(m, e, at)
	a = m.M
	if 0 <= a4 {
		d = e
		j = i
		k = e
		aE = a4
		goto af
	}
	goto E
	goto E
}
func Fn10677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, ab, bk, y, ac, L, ad, N, ae, bl, bm, O, af, P, ag int32
	var z, bn, bo, bp, bq, br, ah, Q, R, ai, bs, aj, ak, S, n, o int32
	var bt, bu, bv, bw, al, bx, by, f, p, bz, d, T, am, an, bA, bB int32
	var U, bC, bD, j, ao, bE, bF, A, ap, aq, ar, as, at, au, bG, av int32
	var bH, aw, bI, bJ, g, bK, ax, bL, ay, bM, bN, e, az, aA, aB, bO int32
	var V, bP, t, aC, aD, bQ, bR, bS, aE, aF, h, bT, aG, bU, aH, bV int32
	var bW, q, aI, aJ, aK, aL, aM, aN, bX, bY, aO, bZ, b0, i, aP, aQ int32
	var aR, b1, b2, u, b3, b4, b5, b6, v, b7, b8, aS, aT, b9, ca, cb int32
	var cc, cd, c, W, aU, ce, cf, aV, aW, aX, cg, B, X, aY, C, aZ int32
	var a0, a1, r, s, a2, a3, D, a4, E, Y, Z, a5, F, a6, aa, a7 int32
	var k, a8, a9, l, G, ba, bb, H, bc, bd, w, I, ch, ci, cj, J int32
	var be, bf, K, bg, bh, bi, x int32
	var ck int64
	_, _ = bp, cj
	bj = m.G0
	b = bj - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ab = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bk
	ck = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	if l3 == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto p
	}
	ac = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + 68498
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z + 29040
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, z+106331, b+16)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	bi = m.G1
	Fn10603(m, bi+68471, 220, bi+3015)
	a = m.M
	x = 0
e:
	m.G0 = b + 96
	return x
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 68498
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 29040
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, I+106331, b+48)
	a = m.M
	goto c
L:
	w = n + 2
	goto a
M:
	w = n + 3
	goto a
f:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	p = 0
	bz = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[122])))
	d = Fn10599(m, bz, p, p, p, p)
	a = m.M
	if d == p {
		goto N
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		an = T
		goto O
	}
	am = T + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	an = am
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bA = m.G49
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	U = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bD
	j = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[125])))
	if j == 0 {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ao + 1
Q:
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[126])))
	A = m.Env.PyObject_VectorcallMethod(m, bF, b+80, int32(-2147483645), j)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if A != 0 {
		goto R
	}
	F = 223
k:
	a6 = m.G1
	Fn10603(m, a6+68471, F, a6+3015)
	a = m.M
t:
	k = 0
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		l = k
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		l = k
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = k
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		x = l
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		x = l
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bd
	if bd != 0 {
		x = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	x = l
	goto e
u:
	ah = (2 - l2) & 3
	if ah == 0 {
		S = l2
		goto S
	}
	Q = l2
	R = b + 72 + l2<<2
	ai = ah
T:
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	if bs == 0 {
		w = Q
		goto a
	}
	aj = Q + 1
	ak = ai + -1
	if ak != 0 {
		Q = aj
		R = R + 4
		ai = ak
		goto T
	}
	S = aj
S:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = S
	o = b + 72 + S<<2
U:
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if bt == 0 {
		w = n
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bu != 0 {
		goto V
	}
	w = n + 1
	goto a
I:
	bq = m.G1
	br = Fn10659(m, l3, ac, b+80, b+72, l2, y, bq+68498)
	a = m.M
	if br < 0 {
		goto c
	}
	goto u
p:
	if l2 != 2 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto f
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	bl = m.G1
	bm = Fn10659(m, l3, ac, b+80, b+72, l2, y, bl+68498)
	a = m.M
	if bm < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
J:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto q
V:
	bv = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bv == 0 {
		goto L
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bw == 0 {
		goto M
	}
	al = n + 4
	if al != 2 {
		n = al
		o = o + 16
		goto U
	}
	goto f
n:
	a7 = m.G1
	Fn10603(m, a7+68471, aa, a7+3015)
	a = m.M
	goto t
v:
	if 1073741823 < Z {
		F = E
		goto k
	}
	a5 = Z + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a5
	if a5 != 0 {
		F = E
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	F = E
	goto k
h:
	a4 = m.G1
	Fn10603(m, a4+68471, D, a4+3015)
	a = m.M
	goto t
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		D = s
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		D = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	D = s
	goto h
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto x
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	a1 = 226
	if e == 0 {
		D = a1
		goto h
	}
	r = e
	s = a1
	goto i
o:
	bT = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[127])))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aH == 0 {
		goto aa
	}
	bV = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, h, aG)
	a = m.M
	q = bV
ab:
	if q == 0 {
		C = h
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if e != q {
		goto ac
	}
	bX = m.G71
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	Fn10670(m, bY)
	a = m.M
	aa = 227
	goto n
N:
	aF = m.G1
	Fn10603(m, aF+68471, 222, aF+3015)
	a = m.M
	l = p
	goto l
P:
	E = 223
	Y = d
	Z = an
	goto v
R:
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		goto B
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = au
	if au != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	bG = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[127])))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aw == 0 {
		goto ad
	}
	bI = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	g = bI
ae:
	if g != 0 {
		goto af
	}
	aa = 226
	goto n
ad:
	bJ = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	g = bJ
	goto ae
af:
	bK = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[128])))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if ay == 0 {
		goto ag
	}
	bM = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, g, ax)
	a = m.M
	e = bM
ah:
	if e == 0 {
		C = g
		goto w
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto C
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aB = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[129])))
	V = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[130])))
	bP = *(*int32)(unsafe.Add(a, uint32(V)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bO, V, bP)
	a = m.M
	if t == 0 {
		goto ai
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		h = t
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aC + 1
	h = t
	goto o
ag:
	bN = m.Env.PyObject_GetAttr(m, g, ax)
	a = m.M
	e = bN
	goto ah
ai:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto D
	}
	bQ = m.G20
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aD, bR)
	a = m.M
	if bS != 0 {
		goto aj
	}
	r = e
	s = 226
	goto i
D:
	aE = Fn10620(m, V)
	a = m.M
	if aE != 0 {
		h = aE
		goto o
	}
	r = e
	s = 226
	goto i
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
aa:
	bW = m.Env.PyObject_GetAttr(m, h, aG)
	a = m.M
	q = bW
	goto ab
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aO + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	i = m.Env.PyObject_VectorcallMethod(m, b0, b+80, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if i == 0 {
		aa = 228
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b1 = m.G9
	b2 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[131])))
	if aR == b1 {
		goto al
	}
	b3 = m.G10
	if aR != b3 {
		goto am
	}
al:
	b4 = m.Env.PyDict_GetItemRef(m, i, u, b+80)
	a = m.M
	if b4 != 0 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+87)))
	if b6&4 == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.Env.PyTuple_Pack(m, int32(1), b)
	a = m.M
	if v == 0 {
		goto b
	}
	b7 = m.G21
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	m.Env.PyErr_SetObject(m, b8, v)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = b9
F:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if c != 0 {
		goto ao
	}
	E = 228
	Y = i
	Z = W
	goto v
am:
	cd = m.Env.PyObject_GetItem(m, i, u)
	a = m.M
	c = cd
	goto F
b:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = cc
	goto F
an:
	ca = m.G21
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	m.Env.PyErr_SetObject(m, cb, u)
	a = m.M
	goto b
ao:
	if 1073741823 < W {
		goto G
	}
	aU = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = m.G27
	if ce != cf {
		goto ap
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV <= 1073741823 {
		goto aq
	}
	k = c
	goto g
H:
	if 1073741823 < X {
		k = B
		goto g
	}
	aY = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		k = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = B
	goto g
ap:
	aX = m.Env.PyNumber_Long(m, c)
	a = m.M
	if aX != 0 {
		goto ar
	}
	r = c
	s = 228
	goto i
aq:
	aW = aV + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	B = c
	X = aW
	goto H
ar:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aX
	X = cg
	goto H
}
func Fn11552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bw = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw
	ck = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[133])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + 88323
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z + 29040
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, z+106331, b+16)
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
	Fn11440(m, bu+88112, 120, bu+1690)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 88323
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 29040
	ch = m.G16
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, G+106331, b+48)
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
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[134])))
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
	bD = Fn11536(m, l3, Y, b+72, b+88, l2, y, bC+88323)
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
	by = Fn11536(m, l3, Y, b+72, b+88, l2, y, bx+88323)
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
	Fn11440(m, bj+88112, C, bj+1690)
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
	Fn11440(m, a9+88112, 121, a9+1690)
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
	Fn11555(m)
	a = m.M
C:
	Fn11425(m, j)
	a = m.M
	cb = m.G15
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = Fn11547(m, s, cc)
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
		bU = Fn11553(m, c, k)
		a = m.M
		j = bU
		goto B
	}
aj:
	bV = Fn11554(m, c, k)
	a = m.M
	j = bV
	goto B
ae:
	b6 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b6
	b7 = m.G1
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, b7+38407, b)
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
	aD = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[135])))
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
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[136])))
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
		b2 = Fn11553(m, i, k)
		a = m.M
		e = b2
		goto F
	}
ap:
	b3 = Fn11554(m, i, k)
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
	Fn11548(m, s, g, n, h)
	a = m.M
	cg = m.G14
	f = cg
	goto a
}
func Fn12075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bW, b, at, bX, G, au, T, av, U, aw, bY, bZ, V, ax, W, ay int32
	var H, b0, b1, b2, b3, b4, az, X, Y, aA, b5, aB, aC, Z, t, u int32
	var b6, b7, b8, b9, aD, aE, d, c, ca, aa, cb, w, aF, aG, cc, cd int32
	var ce, aH, p, aI, aJ, aK, cf, I, aL, cg, aM, ch, aN, ci, cj, h int32
	var ab, ac, ck, aO, cl, aP, cm, cn, q, aQ, aR, aS, ad, aT, aU, aV int32
	var aW, aX, aY, aZ, co, a0, J, K, cp, cq, cr, a1, e, cs, L, ct int32
	var cu, cv, a2, i, a3, cw, cx, a4, x, cy, cz, a5, a6, a7, a8, a9 int32
	var y, ba, bb, bc, bd, be, cA, cB, z, bf, bg, v, bh, bi, cC, bj int32
	var cD, bk, cE, cF, j, ae, af, cG, bl, cH, bm, cI, cJ, r, bn, bo int32
	var bp, bq, br, bs, bt, cK, bu, cL, bv, cM, cN, k, ag, N, cO, bw int32
	var cP, bx, cQ, cR, s, O, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, l, n, bK, A, B, C, D, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, bL, as, bM, f, g, bN, bO, o, P, bP, bQ, E int32
	var Q, cS, cT, cU, R, bR, bS, S, bT, bU, bV, F int32
	var cV int64
	_, _ = b2, cU
	bW = m.G0
	b = bW - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	at = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bX
	cV = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	if l3 == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto e
	}
	if G == 0 {
		goto l
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto m
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 82003
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 29040
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, H+106331, b)
	a = m.M
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	bV = m.G1
	Fn11782(m, bV+81789, 576, bV+1278)
	a = m.M
	F = 0
g:
	m.G0 = b + 96
	return F
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bR {
		goto f
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bS
	if bS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 82003
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 29040
	cS = m.G16
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, Q+106331, b+32)
	a = m.M
	goto e
G:
	E = t + 2
	goto c
H:
	E = t + 3
	goto c
h:
	aE = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ca = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[139])))
	aa = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[140])))
	cb = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ca, aa, cb)
	a = m.M
	if w == 0 {
		goto I
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		p = w
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aF + 1
	p = w
n:
	aI = m.Env.PyObject_IsInstance(m, d, p)
	a = m.M
	if aI != -1 {
		goto J
	}
	aQ = p
	aR = 0
	aS = 577
K:
	ad = 0
	am = ad
	an = aQ
	ao = ad
	ap = ad
	aq = aR
	ar = aS
o:
	Fn11741(m, an)
	a = m.M
	Fn11741(m, am)
	a = m.M
	Fn11741(m, ao)
	a = m.M
	Fn11741(m, aq)
	a = m.M
	Fn11741(m, ap)
	a = m.M
	bL = m.G1
	Fn11782(m, bL+81789, ar, bL+1278)
	a = m.M
	as = 0
	bM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bM == as {
		o = as
		goto i
	}
	f = as
	g = bM
b:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		o = f
		goto i
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		o = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = f
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		F = o
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		F = o
		goto g
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ
	if bQ != 0 {
		F = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	F = o
	goto g
p:
	az = (2 - l2) & 3
	if az == 0 {
		Z = l2
		goto L
	}
	X = l2
	Y = b + 64 + l2<<2
	aA = az
M:
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b5 == 0 {
		E = X
		goto c
	}
	aB = X + 1
	aC = aA + -1
	if aC != 0 {
		X = aB
		Y = Y + 4
		aA = aC
		goto M
	}
	Z = aB
L:
	if uint32(l2+1) < 3 {
		goto h
	}
	t = Z
	u = b + 64 + Z<<2
N:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if b6 == 0 {
		E = t
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if b7 != 0 {
		goto O
	}
	E = t + 1
	goto c
D:
	b3 = m.G1
	b4 = Fn11968(m, l3, au, b+80, b+64, l2, G, b3+82003)
	a = m.M
	if b4 < 0 {
		goto e
	}
	goto p
l:
	if l2 != 2 {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ax + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ay {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ay + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto h
m:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aw {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aw + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	bY = m.G1
	bZ = Fn11968(m, l3, au, b+80, b+64, l2, G, bY+82003)
	a = m.M
	if bZ < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
E:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	goto m
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if b8 == 0 {
		goto G
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if b9 == 0 {
		goto H
	}
	aD = t + 4
	if aD != 2 {
		t = aD
		u = u + 16
		goto N
	}
	goto h
k:
	am = ah
	an = 0
	ao = ai
	ap = aj
	aq = ak
	ar = al
	goto o
d:
	ah = 0
	ai = A
	aj = B
	ak = C
	al = D
	goto k
a:
	bK = 0
	A = bK
	B = bK
	C = l
	D = n
	goto d
q:
	l = 0
	n = 577
	goto a
I:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto T
	}
	cc = m.G20
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, aG, cd)
	a = m.M
	if ce == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	aH = Fn11789(m, aa)
	a = m.M
	if aH == 0 {
		goto q
	}
	p = aH
	goto n
U:
	aT = 0
	aU = Fn11989(m, h, q)
	a = m.M
	if aT <= aU {
		goto V
	}
	aV = 0
	am = q
	an = h
	ao = aV
	ap = aV
	aq = aT
	ar = ab
	goto o
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if aI != 0 {
		goto W
	}
	cf = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[141])))
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aL {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aL + 1
X:
	if c != 0 {
		f = I
		g = c
		goto b
	}
	o = I
	goto i
W:
	cg = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[142])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aN == 0 {
		goto Y
	}
	ci = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, aM)
	a = m.M
	h = ci
Z:
	ab = 579
	ac = 0
	if h == ac {
		l = ac
		n = ab
		goto a
	}
	ck = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[142])))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aP == 0 {
		goto aa
	}
	cm = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, d, aO)
	a = m.M
	q = cm
ab:
	if q != 0 {
		goto U
	}
	aQ = h
	aR = ac
	aS = ab
	goto K
Y:
	cj = m.Env.PyObject_GetAttr(m, c, aM)
	a = m.M
	h = cj
	goto Z
aa:
	cn = m.Env.PyObject_GetAttr(m, d, aO)
	a = m.M
	q = cn
	goto ab
V:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto s
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto t
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if aU == 0 {
		goto ac
	}
	co = m.G1
	a0 = 581
	J = 0
	K = m.Env.PyObject_Str(m, c)
	a = m.M
	if K == J {
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[143])))
	cq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cr = m.G33
	if cq == cr {
		e = K
		goto ad
	}
	a1 = Fn11969(m, K, cp)
	a = m.M
	if a1 == 0 {
		goto u
	}
	e = a1
ad:
	cs = m.G1
	L = m.Env.PyObject_Str(m, d)
	a = m.M
	if L == 0 {
		goto v
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[143])))
	cu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cv = m.G33
	if cu == cv {
		i = L
		goto ae
	}
	a2 = Fn11969(m, L, ct)
	a = m.M
	if a2 == 0 {
		goto v
	}
	i = a2
ae:
	a3 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	x = 580
	cy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a6 = 25
	a7 = 31
	a8 = 2
	a9 = 7
	y = Fn12012(m, b+80, 4, cy+cz+33, a5<<(uint(a6)%32)>>(uint(a7)%32)+int32(uint32(a5)>>(uint(a8)%32))&a9|(a4<<(uint(a6)%32)>>(uint(a7)%32)+int32(uint32(a4)>>(uint(a8)%32))&a9))
	a = m.M
	if y == 0 {
		A = e
		B = J
		C = i
		D = x
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto w
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto x
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	cA = m.G16
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	z = Fn11775(m, cB, b+76, -2147483647)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto y
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	if z == 0 {
		l = be
		n = x
		goto a
	}
	v = 0
	Fn11816(m, z, v, v, v)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		l = v
		n = x
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	if bi != 0 {
		l = v
		n = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = v
	n = x
	goto a
u:
	bJ = 0
	A = bJ
	B = J
	C = bJ
	D = a0
	goto d
v:
	A = e
	B = J
	C = 0
	D = a0
	goto d
ac:
	cC = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[146])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if bk == 0 {
		goto af
	}
	cE = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	j = cE
ag:
	ae = 582
	af = 0
	if j == af {
		l = af
		n = ae
		goto a
	}
	cG = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[146])))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if bm == 0 {
		goto ah
	}
	cI = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, d, bl)
	a = m.M
	r = cI
ai:
	if r != 0 {
		goto aj
	}
	bn = 0
	ah = j
	ai = bn
	aj = bn
	ak = af
	al = ae
	goto k
af:
	cF = m.Env.PyObject_GetAttr(m, c, bj)
	a = m.M
	j = cF
	goto ag
ah:
	cJ = m.Env.PyObject_GetAttr(m, d, bl)
	a = m.M
	r = cJ
	goto ai
aj:
	bo = 0
	bp = Fn11989(m, j, r)
	a = m.M
	if bp < bo {
		bF = j
		bG = r
		bH = bo
		bI = ae
		goto z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto A
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		goto B
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	if bp == 0 {
		goto ak
	}
	cK = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[146])))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if bv == 0 {
		goto al
	}
	cM = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	k = cM
am:
	ag = 583
	N = 0
	if k == N {
		l = N
		n = ag
		goto a
	}
	cO = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[146])))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if bx == 0 {
		goto an
	}
	cQ = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, d, bw)
	a = m.M
	s = cQ
ao:
	if s != 0 {
		goto ap
	}
	A = 0
	B = k
	C = N
	D = ag
	goto d
z:
	ah = bF
	ai = 0
	aj = bG
	ak = bH
	al = bI
	goto k
ak:
	bC = m.G14
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		f = bC
		g = c
		goto b
	}
	bE = m.G14
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	f = bE
	g = c
	goto b
al:
	cN = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	k = cN
	goto am
an:
	cR = m.Env.PyObject_GetAttr(m, d, bw)
	a = m.M
	s = cR
	goto ao
ap:
	O = Fn12076(m, k, s)
	a = m.M
	if O == 0 {
		bF = s
		bG = k
		bH = N
		bI = ag
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto C
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bA {
		f = O
		g = c
		goto b
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bB
	if bB != 0 {
		f = O
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = O
	g = c
	goto b
}
func Fn12216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, bJ, b, bK, Y, Z, ap, bL, bM, l, P, bN, bO, bP, Q, aq int32
	var e, bQ, ar, bR, as, bS, R, bT, bU, bV, at, au, bW, n, bX, bY int32
	var f, aa, av, aw, bZ, ax, ay, b0, b1, b2, az, b3, aA, b4, B, aB int32
	var aC, aD, aE, aF, aG, b5, ab, b6, C, aH, aI, b7, b8, b9, aJ, c int32
	var ca, aK, cb, aL, cc, cd, o, ac, ad, aM, ce, cf, v, aN, aO, cg int32
	var ch, D, aP, aQ, ci, cj, ae, af, aR, aS, aT, aU, w, aV, E, aW int32
	var j, aX, aY, aZ, a0, a1, a2, a3, ck, ag, cl, F, a4, a5, cm, cn int32
	var co, a6, d, cp, a7, cq, a8, cr, cs, p, ah, a9, x, ba, bb, ct int32
	var cu, G, bc, bd, cv, cw, ai, aj, be, bf, bg, bh, y, H, bi, bj int32
	var ak, bk, bl, bm, bn, bo, bp, bq, S, al, am, an, br, z, I, J int32
	var K, L, bs, bt, N, T, U, V, W, bu, bv, bw, q, A, r, s int32
	var t, bx, by, bz, bA, g, h, i, bB, bC, bD, bE, k, bF, u, X int32
	var bG, bH, bI, O int32
	var cx int64
	var cy float64
	_, _ = bP, bV
	ao = 0
	bJ = m.G0
	b = bJ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	bK = m.G1
	cx = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cx
	if l3 == ao {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto b
	}
	if Y == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 47300
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 106951
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, R+106331, b)
	a = m.M
b:
	bI = m.G1
	Fn11782(m, bI+47278, 2178, bI+1278)
	a = m.M
	O = 0
d:
	m.G0 = b + 64
	return O
p:
	if n != 0 {
		goto M
	}
	k = 2188
a:
	bF = m.G1
	Fn11782(m, bF+47278, k, bF+1278)
	a = m.M
	u = 0
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X == 0 {
		O = u
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bG {
		O = u
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bH
	if bH != 0 {
		O = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	O = u
	goto d
N:
	bW = m.Env.PyObject_GetAttr(m, e, ar)
	a = m.M
	n = bW
	goto p
O:
	if l == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
g:
	bQ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[146])))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if as == 0 {
		goto N
	}
	bS = m.T0[as].(func(*base.Module, int32, int32) int32)(m, e, ar)
	a = m.M
	n = bS
	goto p
n:
	if l2 != 1 {
		goto L
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	e = Q
	goto g
o:
	bL = m.G1
	bM = Fn11968(m, l3, l1+l2<<2, b+56, b+52, l2, Y, bL+47300)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bM < 0 {
		goto O
	}
	if l2 != 0 {
		e = l
		goto g
	}
	if l != 0 {
		e = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 47300
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 106951
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, P+106331, b+32)
	a = m.M
	goto b
K:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ap {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ap + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	goto o
M:
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[148])))
	f = m.Env.PyNumber_Rshift(m, n, bY)
	a = m.M
	if f != 0 {
		goto R
	}
	aa = 0
	z = n
	I = aa
	J = aa
	K = aa
	L = 2188
h:
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	if I == 0 {
		g = J
		h = K
		i = L
		goto c
	}
	N = I
	T = 0
	U = J
	V = K
	W = L
r:
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		goto s
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
s:
	bw = 0
	if T == bw {
		g = U
		h = V
		i = W
		goto c
	}
	q = bw
	A = T
	r = U
	s = V
	t = W
i:
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bx {
		goto t
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = by
	if by != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	if q == 0 {
		g = r
		h = s
		i = t
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		g = r
		h = s
		i = t
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		g = r
		h = s
		i = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = r
	h = s
	i = t
c:
	if g == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if h == 0 {
		k = i
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		k = i
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		k = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = i
	goto a
R:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	bZ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[149])))
	if f != ax {
		goto S
	}
	B = 0
e:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if B == 0 {
		goto T
	}
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		u = aD
		goto f
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	u = aF
	goto f
k:
	br = 0
	N = al
	T = br
	U = br
	V = am
	W = an
	goto r
S:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b0 = m.G27
	if ay != b0 {
		goto U
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b1&-6 != 8 {
		B = 1
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = base.B2i32(b4 != 536936448)
	goto e
U:
	b2 = m.G25
	if ay == b2 {
		cy = *(*float64)(unsafe.Add(a, uint32(f)+8))
		B = base.F64_ne(cy, float64(5.36936448e+08))
		goto e
	}
	az = 0
	b3 = m.Env.PyObject_RichCompare(m, f, ax, int32(3))
	a = m.M
	aA = Fn11997(m, b3)
	a = m.M
	if az <= aA {
		B = aA
		goto e
	}
	al = f
	am = az
	an = 2188
	goto k
T:
	aG = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[139])))
	ab = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[150])))
	b6 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, b5, ab, b6)
	a = m.M
	if C == 0 {
		goto V
	}
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aH {
		c = C
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aH + 1
	c = C
w:
	ca = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[146])))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aL == 0 {
		goto W
	}
	cc = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, e, aK)
	a = m.M
	o = cc
X:
	ac = 2190
	ad = 0
	if o != 0 {
		goto Y
	}
	aM = 0
	q = aM
	A = c
	r = aM
	s = ad
	t = ac
	goto i
V:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto x
	}
	b7 = m.G20
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aI, b8)
	a = m.M
	if b9 != 0 {
		goto Z
	}
	k = 2190
	goto a
x:
	aJ = Fn11789(m, ab)
	a = m.M
	if aJ != 0 {
		c = aJ
		goto w
	}
	k = 2190
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
W:
	cd = m.Env.PyObject_GetAttr(m, e, aK)
	a = m.M
	o = cd
	goto X
Y:
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[151])))
	v = m.Env.PyNumber_Rshift(m, o, cf)
	a = m.M
	if v == 0 {
		q = o
		A = c
		r = 0
		s = ad
		t = ac
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[152])))
	D = Fn12215(m, v, ch)
	a = m.M
	if D == 0 {
		q = 0
		A = c
		r = v
		s = ad
		t = ac
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = m.G32
	if ci == cj {
		goto aa
	}
	w = 0
	aV = b + 60
	E = c
	aW = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	j = Fn11775(m, E, aV, aW)
	a = m.M
	if w == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto A
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	if j != 0 {
		goto ac
	}
	k = 2190
	goto a
aa:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aR {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aS {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aS + 1
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	w = af
	aV = b + 56
	E = ae
	aW = 2
	goto ab
ac:
	a3 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[139])))
	ag = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[150])))
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ag, cl)
	a = m.M
	if F == 0 {
		goto af
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		d = F
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a4 + 1
	d = F
D:
	cp = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[146])))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if a8 == 0 {
		goto ag
	}
	cr = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, e, a7)
	a = m.M
	p = cr
ah:
	ah = 2191
	a9 = 0
	if p != 0 {
		goto ai
	}
	z = d
	I = j
	J = a9
	K = 0
	L = ah
	goto h
E:
	al = j
	am = 0
	an = 2191
	goto k
af:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto aj
	}
	cm = m.G20
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, a5, cn)
	a = m.M
	if co == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	a6 = Fn11789(m, ag)
	a = m.M
	if a6 == 0 {
		goto E
	}
	d = a6
	goto D
ag:
	cs = m.Env.PyObject_GetAttr(m, e, a7)
	a = m.M
	p = cs
	goto ah
ai:
	x = m.Env.PyNumber_Invert(m, p)
	a = m.M
	if x == 0 {
		z = d
		I = j
		J = p
		K = 0
		L = ah
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[152])))
	G = Fn12215(m, x, cu)
	a = m.M
	if G == 0 {
		z = d
		I = j
		J = a9
		K = x
		L = ah
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cw = m.G32
	if cv == cw {
		goto ak
	}
	y = 0
	H = d
	bi = b + 60
	bj = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	ak = Fn11775(m, H, bi, bj)
	a = m.M
	if y == 0 {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	bq = 0
	if ak != 0 {
		goto am
	}
	al = j
	am = bq
	an = 2191
	goto k
ak:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < be {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = be + 1
an:
	bf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bf {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bf + 1
ao:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	y = aj
	H = ai
	bi = b + 56
	bj = 2
	goto al
am:
	S = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if S == 0 {
		N = j
		T = ak
		U = 0
		V = bq
		W = 2190
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = j
	u = S
	goto f
}
func Fn12235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cT = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[153])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L + 88673
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L + 106951
	b1 = m.G16
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, L+106331, b+16)
	a = m.M
b:
	bQ = m.G1
	Fn11782(m, bQ+88646, 2425, bQ+1278)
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
	Fn11782(m, bN+88646, e, bN+1278)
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
	Fn11782(m, bI+88646, ad, bI+1278)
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
	cS = m.Env.PyErr_Format(m, cR, cP+96479, b)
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
	cK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cL
	p = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[156])))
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
	Fn11782(m, bu+88646, 2429, bu+1278)
	a = m.M
	q = c
	r = 0
	goto e
o:
	Fn11741(m, at)
	a = m.M
	Fn11741(m, as)
	a = m.M
	Fn11741(m, ar)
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
	cp = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[139])))
	am = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[157])))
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
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[143])))
	cw = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cx = m.G33
	if cw == cx {
		i = P
		goto W
	}
	aS = Fn11969(m, P, cv)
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
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[143])))
	cA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cB = m.G33
	if cA == cB {
		l = Q
		goto X
	}
	aW = Fn11969(m, Q, cz)
	a = m.M
	if aW == 0 {
		goto E
	}
	l = aW
X:
	aX = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[159])))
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
	v = Fn12012(m, b+80, 4, cE+cF+ap, aZ<<(uint(ap)%32)>>(uint(a0)%32)+int32(uint32(aZ)>>(uint(a1)%32))&a2|(aY<<(uint(ap)%32)>>(uint(a0)%32)+int32(uint32(aY)>>(uint(a1)%32))&a2))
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
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd
	aK = 2427
	ce = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[161])))
	d = Fn11769(m, ce, b+80, 1)
	a = m.M
	if d == 0 {
		e = aK
		goto a
	}
	cf = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[160])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[162])))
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
	s = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[154])))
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
	bU = Fn11968(m, l3, l1+l2<<2, b+80, b+68, l2, af, bT+88673)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J + 88673
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J + 106951
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, J+106331, b+48)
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
	aQ = Fn11789(m, am)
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
	w = Fn11775(m, cH, b+76, -2147483647)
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
	Fn11816(m, w, aq, aq, aq)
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
	ax = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[163])))
	bx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bx {
		q = c
		r = ax
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bx + 1
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[163])))
	q = c
	r = cO
	goto e
}
