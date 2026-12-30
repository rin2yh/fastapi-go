//go:build !arm64 && !amd64

package p95

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p94"
	"unsafe"
)

func Fn583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var co, b, n, cp, O, P, au, Q, av, R, aw, S, ax, T, ay, U int32
	var az, V, aA, W, aB, X, cq, cr, aC, cs, aD, ct, aE, Y, aF, cu int32
	var aG, cv, aH, Z, aI, cw, aJ, cx, aK, aa, aL, cy, aM, cz, aN, ab int32
	var aO, cA, aP, cB, aQ, ac, aR, cC, aS, cD, aT, ad, aU, cE, aV, cF int32
	var aW, ae, cG, r, cH, cI, cJ, s, aX, aY, af, aZ, ag, a0, ah, a1 int32
	var ai, a2, aj, a3, ak, a4, t, a5, a6, al, a7, cK, am, cL, a8, cM int32
	var a9, an, ba, cN, bb, cO, bc, ao, bd, cP, be, cQ, bf, ap, bg, cR int32
	var bh, cS, bi, aq, bj, cT, bk, cU, bl, ar, bm, cV, bn, cW, bo, as int32
	var bp, cX, bq, cY, br, e, f, g, h, i, j, k, bs, u, at, bt int32
	var cZ, bu, bv, v, c0, l, c1, bw, bx, by, c2, c3, c4, w, bz, bA int32
	var x, bB, bC, y, bD, bE, z, bF, bG, A, bH, bI, B, bJ, bK, C int32
	var bL, bM, bN, c5, bO, bP, bQ, bR, c, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, c6, o, c7, c8, c9, da, db, D, b0, b1, p, b2, b3, b4, b5 int32
	var b6, b7, d, E, b8, b9, F, ca, cb, G, cc, cd, H, ce, cf, I int32
	var cg, ch, J, ci, cj, K, ck, cl, L, cm, cn, q int32
	var N, dc, dd, de, df int64
	_, _, _, _ = cJ, c0, c1, c4
	co = m.G0
	b = co - 144
	m.G0 = b
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	n = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cp
	dc = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = de
	df = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = df
	if l3 == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto e
	}
	if O == 0 {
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
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 31445
	c1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto P
	}
	bw = l + 4913
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	if l2 < 1 {
		goto R
	}
	bx = 8
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	if l2 < 1 {
		goto T
	}
	by = l + 21592
U:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = by
	c2 = m.G15
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, l+102398, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bz {
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bA
	if bA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bB {
		goto g
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bC
	if bC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bD {
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bE
	if bE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bF {
		goto i
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bG
	if bG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if A == 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if B == 0 {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		goto k
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bK
	if bK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if C == 0 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bL {
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bM
	if bM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	bN = m.G1
	Fn359(m, bN+31418, 845, bN+2146)
	a = m.M
	q = 0
c:
	m.G0 = b + 144
	return q
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if E == 0 {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b8 {
		goto m
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b9
	if b9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if F == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ca {
		goto n
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cb
	if cb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if G == 0 {
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cc {
		goto o
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cd
	if cd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if H == 0 {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ce {
		goto p
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cf
	if cf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if I == 0 {
		goto q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cg {
		goto q
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ch
	if ch != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if J == 0 {
		goto r
	}
	ci = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ci {
		goto r
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cj
	if cj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if K == 0 {
		goto s
	}
	ck = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ck {
		goto s
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cl
	if cl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	L = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if L == 0 {
		q = d
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cm {
		q = d
		goto c
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cn
	if cn != 0 {
		q = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	q = d
	goto c
D:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	d = b7
	goto a
t:
	b2 = m.G1
	Fn359(m, b2+31418, 845, b2+2146)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		d = 0
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	b5 = 0
	if b4 != 0 {
		d = b5
		goto a
	}
	b6 = p
	b7 = b5
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = at
	bS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bS {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bS + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bT + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bU + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bV {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bV + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bW + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bX {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bX + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bY {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bY + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bZ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ + 1
ac:
	c6 = m.G2
	o = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	da = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	db = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	D = Fn526(m, c7, c6+76, c8, c, c9, da, db)
	a = m.M
	if D == 0 {
		p = c
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		d = D
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 == 0 {
		b6 = c
		b7 = D
		goto D
	}
	d = D
	goto a
F:
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+152))
	bO = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if bO != 0 {
		c = bO
		goto E
	}
	bP = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
		p = bP
		goto t
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	p = bR
	goto t
d:
	bs = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[5])))
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[6])))
	if bt < 1 {
		goto F
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if cZ != 84 {
		goto F
	}
	bu = m.G1
	bv = bt + -1
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[6]))) = bv
	v = *(*int32)(unsafe.Add(a, uint32(bu+860884+bv<<2)+3096))
	base.MemoryFill(m, v, int32(0), int32(84))
	c0 = m.Env.PyObject_Init(m, v, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	c = v
	goto E
u:
	switch l2 + -1 {
	case 0:
		a6 = 0
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	case 6:
		goto M
	case 7:
		goto ad
	default:
		goto O
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
v:
	X = 0
	cq = m.G1
	cr = Fn490(m, l3, l1+l2<<2, b+64, X, b+112, l2, O, cq+31445, X)
	a = m.M
	if cr < X {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aC != 0 {
		Y = aC
		goto ae
	}
	cs = m.G24
	aD = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aD {
		goto af
	}
	ct = m.G24
	*(*int32)(unsafe.Add(a, uint32(ct))) = aD + 1
af:
	aE = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	Y = aE
ae:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aF != 0 {
		Z = aF
		goto ag
	}
	cu = m.G24
	aG = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aG {
		goto ah
	}
	cv = m.G24
	*(*int32)(unsafe.Add(a, uint32(cv))) = aG + 1
ah:
	aH = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	Z = aH
ag:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aI != 0 {
		aa = aI
		goto ai
	}
	cw = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aJ {
		goto aj
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aJ + 1
aj:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aK
	aa = aK
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aL != 0 {
		ab = aL
		goto ak
	}
	cy = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aM {
		goto al
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aM + 1
al:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aN
	ab = aN
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aO != 0 {
		ac = aO
		goto am
	}
	cA = m.G24
	aP = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aP {
		goto an
	}
	cB = m.G24
	*(*int32)(unsafe.Add(a, uint32(cB))) = aP + 1
an:
	aQ = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	ac = aQ
am:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aR != 0 {
		ad = aR
		goto ao
	}
	cC = m.G24
	aS = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aS {
		goto ap
	}
	cD = m.G24
	*(*int32)(unsafe.Add(a, uint32(cD))) = aS + 1
ap:
	aT = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aT
	ad = aT
ao:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aU != 0 {
		ae = aU
		goto aq
	}
	cE = m.G24
	aV = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aV {
		goto ar
	}
	cF = m.G24
	*(*int32)(unsafe.Add(a, uint32(cF))) = aV + 1
ar:
	aW = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aW
	ae = aW
aq:
	if l2 != 0 {
		e = Z
		f = Y
		g = aa
		h = ab
		i = ac
		j = ad
		k = ae
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cG != 0 {
		e = Z
		f = Y
		g = aa
		h = ab
		i = ac
		j = ad
		k = ae
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 31445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 102944
	cH = m.G15
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, r+102398, b+32)
	a = m.M
	goto e
w:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aB {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aB + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	goto v
x:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aA {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aA + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	goto w
y:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	goto x
z:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ay {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ay + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	goto y
A:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ax {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ax + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	goto z
B:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aw {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aw + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = R
	goto A
C:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < av {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = av + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	goto B
N:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	goto C
G:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a7 {
		am = a6
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a7 + 1
	cK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	am = cK
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	if am != 0 {
		an = am
		goto aB
	}
	cL = m.G24
	a8 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < a8 {
		goto aC
	}
	cM = m.G24
	*(*int32)(unsafe.Add(a, uint32(cM))) = a8 + 1
aC:
	a9 = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a9
	an = a9
aB:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ba != 0 {
		ao = ba
		goto aD
	}
	cN = m.G24
	bb = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < bb {
		goto aE
	}
	cO = m.G24
	*(*int32)(unsafe.Add(a, uint32(cO))) = bb + 1
aE:
	bc = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	ao = bc
aD:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bd != 0 {
		ap = bd
		goto aF
	}
	cP = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < be {
		goto aG
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = be + 1
aG:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bf
	ap = bf
aF:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bg != 0 {
		aq = bg
		goto aH
	}
	cR = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < bh {
		goto aI
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = bh + 1
aI:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bi
	aq = bi
aH:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bj != 0 {
		ar = bj
		goto aJ
	}
	cT = m.G24
	bk = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < bk {
		goto aK
	}
	cU = m.G24
	*(*int32)(unsafe.Add(a, uint32(cU))) = bk + 1
aK:
	bl = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl
	ar = bl
aJ:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bm != 0 {
		as = bm
		goto aL
	}
	cV = m.G24
	bn = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < bn {
		goto aM
	}
	cW = m.G24
	*(*int32)(unsafe.Add(a, uint32(cW))) = bn + 1
aM:
	bo = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bo
	as = bo
aL:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bp != 0 {
		e = ao
		f = an
		g = ap
		h = aq
		i = ar
		j = as
		k = bp
		goto d
	}
	cX = m.G24
	bq = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < bq {
		goto aN
	}
	cY = m.G24
	*(*int32)(unsafe.Add(a, uint32(cY))) = bq + 1
aN:
	br = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = br
	e = ao
	f = an
	g = ap
	h = aq
	i = ar
	j = as
	k = br
	goto d
H:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a5 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a5 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	a6 = t
	goto G
I:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a4 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a4 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	goto H
J:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a3 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	goto I
K:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a2 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a2 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
	goto J
L:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a1 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a1 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	goto K
M:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a0 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ag
	goto L
ad:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aZ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aZ + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = af
	goto M
P:
	bw = l + 5666
	goto Q
R:
	bx = 1
	goto S
T:
	by = l + 102944
	goto U
}
func Fn1255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cn, b, r, co, aC, ap, aq, aD, ar, aE, as, cp, cq, aF, cr, aG int32
	var cs, aH, y, aI, ct, z, aJ, A, aK, cu, aL, cv, aM, B, aN, cw int32
	var aO, cx, aP, C, aQ, D, aR, E, aS, cy, aT, cz, aU, F, cA, at int32
	var cB, au, aV, av, aW, cC, aX, cD, cE, cF, G, aY, cG, aZ, cH, cI int32
	var cJ, a0, cK, cL, H, a1, cM, a2, cN, I, cO, J, cP, cQ, cR, K int32
	var L, N, O, P, Q, a3, cS, cT, cU, aw, cV, s, a4, a5, cW, cX int32
	var cY, a6, d, cZ, c0, ax, ay, a7, a8, a9, ba, c, e, bb, bc, c1 int32
	var i, bd, n, be, bf, bg, bh, bi, bj, bk, c2, az, c3, t, bl, bm int32
	var c4, c5, c6, bn, f, c7, c8, aA, aB, bo, bp, bq, br, j, g, bs int32
	var bt, c9, k, bu, bv, bw, bx, by, bz, bA, bB, bC, R, S, bD, bE int32
	var bF, o, p, q, l, bG, bH, T, U, V, bI, bJ, W, u, bK, bL int32
	var bM, v, w, bN, bO, h, X, bP, bQ, Y, bR, bS, Z, bT, bU, aa int32
	var bV, bW, ab, bX, bY, ac, bZ, b0, ad, b1, b2, ae, b3, b4, b5, af int32
	var da, db, dc, ag, b6, b7, ah, b8, b9, ai, ca, cb, aj, cc, cd, ak int32
	var ce, cf, al, cg, ch, am, ci, cj, an, ck, cl, cm, x int32
	var ao, dd, de, df, dg int64
	_, _ = cR, dc
	cn = m.G0
	b = cn - 144
	m.G0 = b
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	r = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = co
	dd = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = de
	df = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dg
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto g
	}
	if ap == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 21222
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 21592
	cP = m.G15
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, J+102398, b)
	a = m.M
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ah == 0 {
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b8 {
		goto h
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b9
	if b9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
h:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ai == 0 {
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ca {
		goto i
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cb
	if cb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aj == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cc {
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cd
	if cd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
j:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ak == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ce {
		goto k
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cf
	if cf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if al == 0 {
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cg {
		goto l
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ch
	if ch != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if am == 0 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ci {
		goto m
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cj
	if cj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if an == 0 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ck {
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cl
	if cl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	cm = m.G1
	Fn1196(m, cm+21204, 41, cm+1522)
	a = m.M
	x = 0
c:
	m.G0 = b + 144
	return x
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ag == 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b6 {
		goto b
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b7
	if b7 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 21222
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 21592
	da = m.G15
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, af+102398, b+32)
	a = m.M
	goto g
d:
	a3 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cU = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[18])))
	aw = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[19])))
	cV = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cU, aw, cV)
	a = m.M
	if s == 0 {
		goto Q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a4 {
		d = s
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a4 + 1
	d = s
C:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c0 = m.G28
	if cZ == c0 {
		goto R
	}
	c = 0
	e = d
	bb = b + 64 | 4
	bc = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	c1 = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[20])))
	if i == 0 {
		goto T
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bd + 1
U:
	n = m.Env.PyObject_Vectorcall(m, e, bb, bc, i)
	a = m.M
	if c == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto E
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	if n == 0 {
		goto p
	}
	bk = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[18])))
	az = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[21])))
	c3 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, c2, az, c3)
	a = m.M
	if t == 0 {
		goto V
	}
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bl {
		f = t
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bl + 1
	f = t
F:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c8 = m.G28
	if c7 == c8 {
		goto W
	}
	j = f
	g = 0
	bs = b + 64 | 4
	bt = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	c9 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[22])))
	if k == 0 {
		goto Y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bu + 1
Z:
	bv = m.Env.PyObject_Vectorcall(m, j, bs, bt, k)
	a = m.M
	if g == 0 {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if bv != 0 {
		v = bv
		w = n
		goto I
	}
J:
	bC = m.G1
	Fn1196(m, bC+21204, 60, bC+1522)
	a = m.M
	v = 0
	w = n
I:
	bN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bN {
		h = v
		goto e
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bO
	if bO != 0 {
		h = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	h = v
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if X == 0 {
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bP {
		goto r
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bQ
	if bQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Y == 0 {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bR {
		goto s
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bS
	if bS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Z == 0 {
		goto t
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bT {
		goto t
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bU
	if bU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aa == 0 {
		goto u
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bV {
		goto u
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bW
	if bW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
u:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ab == 0 {
		goto v
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bX {
		goto v
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bY
	if bY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ac == 0 {
		goto w
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bZ {
		goto w
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b0
	if b0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
w:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ad == 0 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b1 {
		goto x
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b2
	if b2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ae == 0 {
		x = h
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b3 {
		x = h
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b4
	if b4 != 0 {
		x = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	x = h
	goto c
y:
	if l2 != 2 {
		goto P
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aV {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aV + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aW {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aW + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	cC = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aX {
		goto ac
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aX + 1
ac:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cE
	cF = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[17])))
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aY {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aY + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	cG = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aZ {
		goto ae
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aZ + 1
ae:
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cI
	cJ = m.G24
	a0 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < a0 {
		goto af
	}
	cK = m.G24
	*(*int32)(unsafe.Add(a, uint32(cK))) = a0 + 1
af:
	cL = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cL
	H = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a1 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	cM = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < a2 {
		goto ah
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = a2 + 1
ah:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I
	cO = m.G24
	K = I
	L = G
	N = H
	O = I
	P = I
	Q = cO
	goto d
z:
	as = 0
	cp = m.G1
	cq = Fn1247(m, l3, l1+l2<<2, b+64, as, b+112, l2, ap, cp+21222, as)
	a = m.M
	if cq < as {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aF != 0 {
		y = aF
		goto ai
	}
	cr = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aG {
		goto aj
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = aG + 1
aj:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	y = aH
ai:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aI != 0 {
		A = aI
		goto ak
	}
	ct = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[17])))
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	A = z
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aK != 0 {
		B = aK
		goto am
	}
	cu = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aL {
		goto an
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aL + 1
an:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	B = aM
am:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aN != 0 {
		C = aN
		goto ao
	}
	cw = m.G24
	aO = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aO {
		goto ap
	}
	cx = m.G24
	*(*int32)(unsafe.Add(a, uint32(cx))) = aO + 1
ap:
	aP = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	C = aP
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aQ != 0 {
		E = aQ
		goto aq
	}
	D = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aR + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = D
	E = D
aq:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aS != 0 {
		F = aS
		goto as
	}
	cy = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aT {
		goto at
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aT + 1
at:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aU
	F = aU
as:
	if 1 < uint32(l2) {
		K = F
		L = A
		N = E
		O = y
		P = B
		Q = C
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if cA == 0 {
		b5 = l2
		goto B
	}
	at = l2 + 1
	if at == 2 {
		K = F
		L = A
		N = E
		O = y
		P = B
		Q = C
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b+112+at<<2)))
	if cB == 0 {
		b5 = at
		goto B
	}
	K = F
	L = A
	N = E
	O = y
	P = B
	Q = C
	goto d
A:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aE + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	goto z
O:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aD + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	goto A
p:
	bM = m.G1
	Fn1196(m, bM+21204, 52, bM+1522)
	a = m.M
	h = 0
	goto e
Q:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto aw
	}
	cW = m.G17
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, a5, cX)
	a = m.M
	if cY == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	a6 = Fn1198(m, aw)
	a = m.M
	if a6 == 0 {
		goto p
	}
	d = a6
	goto C
R:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7 + 1
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a8 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a8 + 1
ay:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto K
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	c = ay
	e = ax
	bb = b + 64
	bc = 2
	goto S
f:
	bK = m.G1
	Fn1196(m, bK+21204, W, bK+1522)
	a = m.M
	bL = 0
	if u != 0 {
		v = bL
		w = u
		goto I
	}
	h = bL
	goto e
L:
	bI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bI {
		W = T
		u = U
		goto f
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bJ
	if bJ != 0 {
		W = T
		u = U
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	W = T
	u = U
	goto f
a:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	if q == 0 {
		W = o
		u = p
		goto f
	}
	T = o
	U = p
	V = q
	goto L
Y:
	bF = 60
	if g == 0 {
		T = bF
		U = n
		V = j
		goto L
	}
	o = bF
	p = n
	q = j
	l = g
	goto a
T:
	R = 52
	S = 0
	if c != 0 {
		goto az
	}
	o = R
	p = 0
	q = S
	l = e
	goto a
V:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aA
	}
	c4 = m.G17
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, bm, c5)
	a = m.M
	if c6 == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bn = Fn1198(m, az)
	a = m.M
	if bn == 0 {
		goto J
	}
	f = bn
	goto F
W:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bo {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bo + 1
aB:
	bp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bp {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bp + 1
aC:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	j = aA
	g = aB
	bs = b + 64
	bt = 3
	goto X
az:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bD <= 1073741823) {
		o = R
		p = 0
		q = S
		l = e
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		o = R
		p = 0
		q = S
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = R
	p = 0
	q = S
	l = e
	goto a
}
func Fn1673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var co, b, aE, cp, R, aF, ai, aG, aj, aH, cq, cr, ak, aI, al, aJ int32
	var S, cs, ct, cu, cv, cw, aK, am, an, aL, cx, aM, aN, ao, x, y int32
	var cy, cz, cA, cB, aO, k, cC, aP, T, cD, ap, s, cE, aQ, aq, aR int32
	var ar, aS, cF, z, e, f, aT, cG, as, cH, D, aU, aV, cI, cJ, cK int32
	var aW, d, aX, aY, cL, cM, c, aZ, a0, a1, a2, a3, a4, a5, cN, cO int32
	var cP, cQ, A, a6, a7, a8, a9, at, ba, bb, bc, bd, be, bf, au, av int32
	var bg, bh, bi, bj, bk, g, bl, cR, U, t, l, cS, bm, cT, cU, cV int32
	var cW, cX, aw, bn, bo, ax, cY, bp, ay, bq, cZ, c0, az, V, c1, aA int32
	var c2, E, br, bs, c3, c4, c5, bt, h, c6, bu, c7, bv, c8, c9, i int32
	var F, bw, bx, da, db, aB, aC, by, bz, bA, bB, B, bC, u, bD, dc int32
	var v, bE, G, bF, bG, bH, bI, bJ, bK, W, bL, bM, bN, bO, bP, n int32
	var o, bQ, bR, bS, H, I, J, K, bT, X, bU, bV, bW, bX, bY, bZ int32
	var L, Y, b0, b1, p, q, C, r, N, Z, b2, b3, aa, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, aD, ab, ac, cd, ce, w, j, ad, cf, cg int32
	var ae, ch, ci, O, af, dd, de, df, ag, cj, ck, ah, cl, cm, cn, P int32
	var Q int32
	var dg int64
	_, _ = cu, df
	co = m.G0
	b = co - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aE = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	dg = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dg
	if l3 == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto d
	}
	if R == 0 {
		goto z
	}
	aF = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto A
	case 2:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 35405
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 21592
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, S+102398, b)
	a = m.M
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah == 0 {
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cl {
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cm
	if cm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	cn = m.G1
	Fn1309(m, cn+35378, 1145, cn+1774)
	a = m.M
	P = 0
	Q = b
f:
	m.G0 = Q + 96
	return P
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag == 0 {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cj {
		goto e
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ck
	if ck != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 35405
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 21592
	dd = m.G15
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, af+102398, b+32)
	a = m.M
	goto d
V:
	O = x + 2
	goto b
W:
	O = x + 3
	goto b
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	T = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(T)+92))
	ap = cD
X:
	s = *(*int32)(unsafe.Add(a, uint32(ap)))
	if s == 0 {
		goto Y
	}
	cE = m.G5
	if s != cE {
		goto Z
	}
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if aQ != 0 {
		ap = aQ
		goto X
	}
	aq = 0
	z = aq
	e = aq
	f = aq
aa:
	aT = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[25])))
	as = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[26])))
	cH = *(*int32)(unsafe.Add(a, uint32(as)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cG, as, cH)
	a = m.M
	if D == 0 {
		goto ab
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aU + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	d = D
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aX + 1
ae:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	c = m.Env.PyObject_VectorcallMethod(m, cM, b+56, int32(-2147483647), aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	if c == a1 {
		goto C
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	if a4 == 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if a5 == 0 {
		goto D
	}
	cN = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	A = cN
E:
	if A == 0 {
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	if e == at {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if f == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	au = m.Env.PyNumber_TrueDivide(m, cC, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	if au != 0 {
		goto af
	}
	av = 0
	p = av
	q = av
	C = A
	r = av
	N = 1151
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Z == 0 {
		goto n
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b2 {
		goto n
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b3
	if b3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if q == 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		goto q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if p == 0 {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ca {
		goto r
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cb
	if cb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	cc = m.G1
	Fn1309(m, cc+35378, N, cc+1774)
	a = m.M
	aD = 0
	if C == aD {
		w = aD
		j = b
		goto s
	}
	ab = aD
	ac = C
ag:
	cd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cd {
		w = ab
		j = b
		goto s
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ce
	if ce != 0 {
		w = ab
		j = b
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	w = ab
	j = b
s:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if ad == 0 {
		goto t
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cf {
		goto t
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cg
	if cg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
t:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+76))
	if ae == 0 {
		P = w
		Q = j
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ch {
		P = w
		Q = j
		goto f
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ci
	if ci != 0 {
		P = w
		Q = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	P = w
	Q = j
	goto f
H:
	aK = (2 - l2) & 3
	if aK == 0 {
		ao = l2
		goto ah
	}
	am = l2
	an = b + 72 + l2<<2
	aL = aK
ai:
	cx = *(*int32)(unsafe.Add(a, uint32(an)))
	if cx == 0 {
		O = am
		goto b
	}
	aM = am + 1
	aN = aL + -1
	if aN != 0 {
		am = aM
		an = an + 4
		aL = aN
		goto ai
	}
	ao = aM
ah:
	if uint32(l2+1) < 3 {
		goto g
	}
	x = ao
	y = b + 72 + ao<<2
aj:
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	if cy == 0 {
		O = x
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if cz != 0 {
		goto ak
	}
	O = x + 1
	goto b
S:
	cv = m.G1
	cw = Fn1520(m, l3, aF, b+56, b+72, l2, R, cv+35405)
	a = m.M
	if cw < 0 {
		goto d
	}
	goto H
z:
	if l2 != 2 {
		goto U
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aI {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aI + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aJ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aJ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	goto g
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aH {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aH + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	cq = m.G1
	cr = Fn1520(m, l3, aF, b+56, b+72, l2, R, cq+35405)
	a = m.M
	if cr < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto H
T:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aG {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aG + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	goto A
ak:
	cA = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if cA == 0 {
		goto V
	}
	cB = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if cB == 0 {
		goto W
	}
	aO = x + 4
	if aO != 2 {
		x = aO
		y = y + 16
		goto aj
	}
	goto g
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aR + 1
ap:
	ar = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aS + 1
aq:
	cF = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	z = s
	e = ar
	f = cF
	goto aa
c:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	bl = *(*int32)(unsafe.Add(a, uint32(T)+88))
	cR = m.G31
	U = 1147
	if bl == g {
		n = g
		o = U
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	l = *(*int32)(unsafe.Add(a, uint32(cR)))
	if t == l {
		goto u
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cS)+84))
	if bm&67108864 == 0 {
		goto ar
	}
	cT = Fn1588(m, t, l)
	a = m.M
	az = cT
I:
	if az == 0 {
		n = g
		o = U
		goto a
	}
u:
	V = m.G1
	Fn1309(m, V+35378, 1147, V+1774)
	a = m.M
	Fn1533(m, T, b+84, b+88, b+92)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[25])))
	aA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[28])))
	c2 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c1, aA, c2)
	a = m.M
	if E == 0 {
		goto as
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		h = E
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = br + 1
	h = E
J:
	c6 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[29])))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bv == 0 {
		goto at
	}
	c8 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, h, bu)
	a = m.M
	i = c8
au:
	F = 1149
	if i == 0 {
		bQ = h
		bR = g
		bS = F
		goto K
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	da = *(*int32)(unsafe.Add(a, uint32(i)+4))
	db = m.G28
	if da == db {
		goto av
	}
	B = i
	bC = -2147483648
	u = 0
	bD = b + 60
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	dc = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[30])))
	if v == 0 {
		bL = B
		bM = u
		goto ax
	}
	bE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bE {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bE + 1
ay:
	G = m.Env.PyObject_Vectorcall(m, B, bD, bC, v)
	a = m.M
	if u == 0 {
		goto v
	}
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		goto v
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bG
	if bG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	W = 0
	if G != 0 {
		goto az
	}
	bL = 0
	bM = W
ax:
	H = bL
	I = 0
	J = bM
	K = F
aA:
	bT = *(*int32)(unsafe.Add(a, uint32(T)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = z
	if X == 0 {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bU {
		goto w
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bV
	if bV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		goto x
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto y
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	L = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Y == L {
		p = H
		q = I
		C = L
		r = J
		N = K
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b0 {
		p = H
		q = I
		C = L
		r = J
		N = K
		goto h
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b1
	if b1 != 0 {
		p = H
		q = I
		C = L
		r = J
		N = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	p = H
	q = I
	C = L
	r = J
	N = K
	goto h
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ab = au
	ac = A
	goto ag
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto c
ab:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto aB
	}
	cI = m.G17
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, aV, cJ)
	a = m.M
	if cK == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	aW = Fn1312(m, as)
	a = m.M
	if aW == 0 {
		goto O
	}
	d = aW
	goto ad
C:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto P
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	if c == bi {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
D:
	if a3 == 0 {
		goto aC
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if cO != 0 {
		cP = Fn1313(m, d, c)
		a = m.M
		A = cP
		goto E
	}
aC:
	cQ = Fn1314(m, d, c)
	a = m.M
	A = cQ
	goto E
K:
	H = 0
	I = bQ
	J = bR
	K = bS
	goto aA
a:
	bQ = 0
	bR = n
	bS = o
	goto K
ar:
	cU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+84))
	if -1 < cV {
		goto i
	}
	if -1 < bm {
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if cW&1073741824 == 0 {
		goto i
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if cX&64 == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if aw == 0 {
		goto aD
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if bn < 1 {
		n = g
		o = U
		goto a
	}
	bo = bn
	ax = aw + 16
aE:
	cY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cY == l {
		goto u
	}
	bp = bo + -1
	if bp == 0 {
		n = g
		o = U
		goto a
	}
	bo = bp
	ax = ax + 4
	goto aE
i:
	c0 = m.Env.PyErr_GivenExceptionMatches(m, t, l)
	a = m.M
	az = c0
	goto I
aD:
	ay = t
aF:
	if ay == 0 {
		goto aG
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bq != l {
		ay = bq
		goto aF
	}
	goto u
aG:
	cZ = m.G20
	az = base.B2i32(l == cZ)
	goto I
Q:
	n = g
	o = 1149
	goto a
as:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aH
	}
	c3 = m.G17
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, bs, c4)
	a = m.M
	if c5 == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bt = Fn1312(m, aA)
	a = m.M
	if bt == 0 {
		goto Q
	}
	h = bt
	goto J
at:
	c9 = m.Env.PyObject_GetAttr(m, h, bu)
	a = m.M
	i = c9
	goto au
av:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < by {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = by + 1
aI:
	bz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bz {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bz + 1
aJ:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto R
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	B = aB
	bC = 1
	u = aC
	bD = b + 56
	goto aw
az:
	bN = 0
	Fn1350(m, G, bN, bN)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bO {
		n = W
		o = F
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bP
	if bP != 0 {
		n = W
		o = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	n = W
	o = F
	goto a
}
func Fn1683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, b, av, bY, F, aw, X, ax, Y, ay, bZ, b0, Z, az, aa, aA int32
	var G, b1, b2, b3, b4, b5, aB, ab, ac, aC, b6, aD, aE, ad, p, q int32
	var b7, b8, b9, ca, aF, aG, d, cb, ae, cc, v, aH, aI, cd, ce, cf int32
	var aJ, g, cg, aK, ch, aL, ci, cj, h, H, aM, ck, cl, af, ag, aN int32
	var aO, aP, aQ, w, r, aR, aS, ah, c, aT, aU, aV, aW, aX, x, cm int32
	var aY, cn, co, ai, aZ, cp, a0, a1, i, cq, cr, cs, ct, cu, I, a2 int32
	var a3, cv, J, a4, cw, y, aj, a5, ak, a6, a7, a8, a9, z, ba, al int32
	var am, an, cx, cy, ao, bb, cz, ap, bc, cA, bd, be, j, cB, cC, cD int32
	var cE, cF, K, bf, bg, cG, cH, cI, bh, cJ, cK, bi, cL, cM, cN, cO int32
	var cP, bj, cQ, cR, cS, cT, k, cU, cV, cW, cX, cY, L, bk, bl, aq int32
	var ar, o, bm, bn, bo, bp, bq, cZ, c0, A, br, N, e, bs, bt, O int32
	var c1, c2, l, c3, bu, c4, bv, c5, c6, n, P, bw, c7, c8, as, at int32
	var bx, by, bz, bA, B, bB, bC, au, bD, C, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, Q, R, f, bN, s, S, bO, bP, T, bQ, bR, D, U int32
	var c9, da, db, V, bS, bT, W, bU, bV, bW, E int32
	var dc int64
	var dd, de, t, u float64
	_, _ = b3, db
	bX = m.G0
	b = bX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	av = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	dc = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dc
	if l3 == 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto h
	}
	if F == 0 {
		goto s
	}
	aw = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto t
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 21592
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, G+102398, b)
	a = m.M
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto n
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
n:
	bW = m.G1
	Fn1309(m, bW+51463, 1180, bW+1774)
	a = m.M
	E = 0
j:
	m.G0 = b + 80
	return E
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bS {
		goto i
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bT
	if bT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 21592
	c9 = m.G15
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, U+102398, b+32)
	a = m.M
	goto h
L:
	D = p + 2
	goto f
M:
	D = p + 3
	goto f
k:
	aG = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cb = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[25])))
	ae = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[33])))
	cc = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cb, ae, cc)
	a = m.M
	if v == 0 {
		goto N
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		g = v
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aH + 1
	g = v
u:
	cg = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[34])))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aL == 0 {
		goto O
	}
	ci = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, g, aK)
	a = m.M
	h = ci
P:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto Q
	}
	if 1073741823 < H {
		goto v
	}
	aM = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	ck = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cl = m.G28
	if ck == cl {
		goto R
	}
	w = h
	r = 0
	aR = b + 60
	aS = -2147483648
S:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	c = Fn1298(m, w, aR, aS, ah)
	a = m.M
	if r == ah {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	aX = 1182
	if c == 0 {
		f = aX
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cm = m.G22
	if x != cm {
		goto T
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = m.G22
	if aY != cn {
		goto U
	}
	dd = *(*float64)(unsafe.Add(a, uint32(d)+8))
	de = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_le(dd, de) == 0 {
		goto c
	}
	e = 1
a:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto x
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if e == 0 {
		goto V
	}
	O = 1183
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[28])))
	l = Fn1296(m, c2)
	a = m.M
	if l == 0 {
		f = O
		goto b
	}
	c3 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[35])))
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if bv == 0 {
		goto W
	}
	c5 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, l, bu)
	a = m.M
	n = c5
X:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto Y
	}
	if 1073741823 < P {
		goto y
	}
	bw = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c8 = m.G28
	if c7 == c8 {
		goto Z
	}
	B = n
	bB = -2147483648
	bC = b + 60
	au = 0
aa:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	C = Fn1298(m, B, bC, bB, bD)
	a = m.M
	Fn1261(m, au)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bE {
		goto z
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bF
	if bF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if C == 0 {
		f = O
		goto b
	}
	bG = 0
	Fn1350(m, C, bG, bG)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bH {
		f = O
		goto b
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bI
	bJ = 1183
	if bI == 0 {
		Q = C
		R = bJ
		goto l
	}
	f = bJ
b:
	bN = m.G1
	Fn1309(m, bN+51463, f, bN+1774)
	a = m.M
	s = 0
A:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bO {
		goto p
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bP
	if bP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		E = s
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bQ {
		E = s
		goto j
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bR
	if bR != 0 {
		E = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	E = s
	goto j
B:
	aB = (2 - l2) & 3
	if aB == 0 {
		ad = l2
		goto ab
	}
	ab = l2
	ac = b + 72 + l2<<2
	aC = aB
ac:
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b6 == 0 {
		D = ab
		goto f
	}
	aD = ab + 1
	aE = aC + -1
	if aE != 0 {
		ab = aD
		ac = ac + 4
		aC = aE
		goto ac
	}
	ad = aD
ab:
	if uint32(l2+1) < 3 {
		goto k
	}
	p = ad
	q = b + 72 + ad<<2
ad:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b7 == 0 {
		D = p
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if b8 != 0 {
		goto ae
	}
	D = p + 1
	goto f
I:
	b4 = m.G1
	b5 = Fn1520(m, l3, aw, b+56, b+72, l2, F, b4+51538)
	a = m.M
	if b5 < 0 {
		goto h
	}
	goto B
s:
	if l2 != 2 {
		goto K
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	goto k
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ay {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	bZ = m.G1
	b0 = Fn1520(m, l3, aw, b+56, b+72, l2, F, bZ+51538)
	a = m.M
	if b0 < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto B
J:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	goto t
ae:
	b9 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if b9 == 0 {
		goto L
	}
	ca = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if ca == 0 {
		goto M
	}
	aF = p + 4
	if aF != 2 {
		p = aF
		q = q + 16
		goto ad
	}
	goto k
N:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto C
	}
	cd = m.G17
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aI, ce)
	a = m.M
	if cf != 0 {
		goto aj
	}
	f = 1182
	goto b
C:
	aJ = Fn1312(m, ae)
	a = m.M
	if aJ != 0 {
		g = aJ
		goto u
	}
	f = 1182
	goto b
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
O:
	cj = m.Env.PyObject_GetAttr(m, g, aK)
	a = m.M
	h = cj
	goto P
l:
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	f = R
	goto b
m:
	e = base.B2i32(N < 1)
	goto a
q:
	if A != 0 {
		goto ak
	}
	e = 1
	goto a
c:
	e = 0
	goto a
al:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = cZ - c0
	goto q
Q:
	if H <= 1073741823 {
		goto am
	}
	f = 1182
	goto b
R:
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aN + 1
an:
	aO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aO {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aO + 1
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	w = af
	r = ag
	aR = b + 56
	aS = 1
	goto S
g:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		f = aX
		goto b
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	bo = 1182
	if bn == 0 {
		Q = c
		R = bo
		goto l
	}
	f = bo
	goto b
d:
	if 0 <= o {
		e = o
		goto a
	}
	goto g
r:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	o = aq
	goto d
e:
	k = m.Env.PyObject_RichCompare(m, d, c, int32(1))
	a = m.M
	if k == 0 {
		goto g
	}
	cU = m.G23
	if k == cU {
		goto E
	}
	cV = m.G24
	if k == cV {
		goto E
	}
	cW = m.G5
	if k != cW {
		goto ap
	}
E:
	cX = m.G23
	L = base.B2i32(k == cX)
aq:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		o = L
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		o = L
		goto d
	}
	aq = L
	ar = k
	goto r
T:
	cv = m.G25
	if x != cv {
		goto ar
	}
	J = 1
	if d == c {
		e = J
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = m.G25
	if a4 != cw {
		goto as
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != aj {
		goto at
	}
	z = int32(uint32(y) >> 3)
au:
	if z == 0 {
		e = J
		goto a
	}
	if z == 1 {
		goto al
	}
	ba = z<<2 + 8
	al = d + ba
	am = z
	an = c + ba
av:
	cx = *(*int32)(unsafe.Add(a, uint32(al)))
	cy = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = cx - cy
	if uint32(am) < 2 {
		A = ao
		goto q
	}
	bb = -4
	if ao == 0 {
		al = al + bb
		am = am + -1
		an = an + bb
		goto av
	}
	A = ao
	goto q
U:
	co = m.G25
	if aY != co {
		goto e
	}
	t = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ai) {
		goto aw
	}
	aZ = 1
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_le(t, base.F64_convert_i32_s(cp*(aZ-ai&3))) == 0 {
		goto c
	}
	e = aZ
	goto a
aw:
	if uint64(base.I64_reinterpret_f64(t)<<1) < 18437736874454810624 {
		goto ax
	}
	if base.F64_le(t, float64(0)) == 0 {
		goto c
	}
	e = 1
	goto a
ax:
	a0 = ai & 3
	if base.F64_ge(t, float64(0)) == 0 {
		goto ay
	}
	a1 = 1
	if uint32(a1) < uint32(a0) {
		goto c
	}
	if base.F64_lt(t, float64(1.073741824e+09)) != 0 {
		e = a1
		goto a
	}
az:
	i = m.Env.PyObject_RichCompare(m, d, c, int32(1))
	a = m.M
	if i == 0 {
		goto g
	}
	cq = m.G23
	if i == cq {
		goto F
	}
	cr = m.G24
	if i == cr {
		goto F
	}
	cs = m.G5
	if i != cs {
		goto aA
	}
F:
	ct = m.G23
	I = base.B2i32(i == ct)
aB:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		o = I
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 == 0 {
		aq = I
		ar = i
		goto r
	}
	o = I
	goto d
ay:
	if a0 == 0 {
		e = 1
		goto a
	}
	if base.F64_gt(t, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto az
aA:
	cu = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	I = cu
	goto aB
ar:
	cG = m.G11
	if x != cG {
		goto aC
	}
	if d != c {
		goto aD
	}
	e = 1
	goto a
as:
	cz = m.G22
	if a4 != cz {
		goto e
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ap) {
		goto aE
	}
	bc = 1
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ge(u, base.F64_convert_i32_s(cA*(bc-ap&3))) != 0 {
		e = bc
		goto a
	}
	goto c
at:
	a5 = 3
	ak = y & a5
	a6 = aj & a5
	if !(uint32(ak) <= uint32(a6)) {
		N = -1
		goto m
	}
	if !(uint32(a6) <= uint32(ak)) {
		N = 1
		goto m
	}
	a7 = 3
	a8 = int32(uint32(y) >> (uint(a7) % 32))
	a9 = (a8 - int32(uint32(aj)>>(uint(a7)%32))) * (1 - ak)
	if a9 != 0 {
		N = a9
		goto m
	}
	z = a8
	goto au
aE:
	if uint64(base.I64_reinterpret_f64(u)<<1) < 18437736874454810624 {
		goto aF
	}
	if base.F64_ge(u, float64(0)) == 0 {
		goto c
	}
	e = J
	goto a
aF:
	bd = ap & 3
	if base.F64_ge(u, float64(0)) == 0 {
		goto aG
	}
	be = 1
	if uint32(be) < uint32(bd) {
		e = be
		goto a
	}
	if base.F64_lt(u, float64(1.073741824e+09)) != 0 {
		goto c
	}
aH:
	j = m.Env.PyObject_RichCompare(m, d, c, int32(1))
	a = m.M
	if j == 0 {
		goto g
	}
	cB = m.G23
	if j == cB {
		goto G
	}
	cC = m.G24
	if j == cC {
		goto G
	}
	cD = m.G5
	if j != cD {
		goto aI
	}
G:
	cE = m.G23
	K = base.B2i32(j == cE)
aJ:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		o = K
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg == 0 {
		aq = K
		ar = j
		goto r
	}
	o = K
	goto d
aG:
	if bd == 0 {
		goto c
	}
	if base.F64_gt(u, float64(-1.073741824e+09)) != 0 {
		e = J
		goto a
	}
	goto aH
aI:
	cF = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	K = cF
	goto aJ
aC:
	cK = m.G10
	if x != cK {
		goto aK
	}
	if d != c {
		goto aL
	}
	e = 1
	goto a
aD:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = m.G11
	if cH != cI {
		goto e
	}
	bh = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if bh != -1 {
		goto aM
	}
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ != 0 {
		goto g
	}
aM:
	e = base.B2i32(bh < 1)
	goto a
aK:
	cP = m.G26
	if x != cP {
		goto e
	}
	if d != c {
		goto aN
	}
	e = 1
	goto a
aL:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = m.G10
	if bi == cL {
		cM = Fn1684(m, d, c)
		a = m.M
		e = cM
		goto a
	}
	cN = m.G26
	if bi != cN {
		goto e
	}
	cO = Fn1685(m, d, c)
	a = m.M
	e = cO
	goto a
aN:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = m.G26
	if bj == cQ {
		cR = Fn1686(m, d, c)
		a = m.M
		e = cR
		goto a
	}
	cS = m.G10
	if bj != cS {
		goto e
	}
	cT = Fn1687(m, d, c)
	a = m.M
	e = cT
	goto a
ap:
	cY = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	L = cY
	goto aq
am:
	bp = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	bq = 1182
	if bp != 0 {
		f = bq
		goto b
	}
	Q = g
	R = bq
	goto l
ak:
	if y&2 != 0 {
		goto aO
	}
	br = A
aP:
	N = br
	goto m
aO:
	br = 0 - A
	goto aP
Y:
	if 1073741823 < P {
		f = O
		goto b
	}
	bL = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	bM = 1183
	if bL != 0 {
		f = bM
		goto b
	}
	Q = l
	R = bM
	goto l
V:
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		s = d
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bK + 1
	s = d
	goto A
W:
	c6 = m.Env.PyObject_GetAttr(m, l, bu)
	a = m.M
	n = c6
	goto X
Z:
	as = *(*int32)(unsafe.Add(a, uint32(n)+8))
	at = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bx {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bx + 1
aQ:
	by = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < by {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = by + 1
aR:
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	B = as
	bB = 1
	bC = b + 56
	au = at
	goto aa
}
func Fn2070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bC, b, am, O, P, an, Q, ao, R, bD, bE, ap, bF, v, aq int32
	var w, bG, S, bH, T, ar, U, as, bI, x, at, y, bJ, bK, bL, d int32
	var g, e, au, bM, z, bN, bO, bP, av, bQ, aw, ax, bR, bS, bT, bU int32
	var bV, ay, az, bW, aA, aB, bX, aC, bY, aD, bZ, aE, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, V, ca, p, aF, cb, aG, aH, cc, cd, ce int32
	var aI, cf, aJ, aK, cg, ch, aL, ci, cj, ck, aM, aN, cl, aO, cm, aP int32
	var cn, aQ, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, h, cy, cz, cA int32
	var cB, aR, i, A, aS, aT, cC, l, B, W, X, C, Y, aU, c, q int32
	var cD, aV, cE, cF, cG, Z, cH, cI, cJ, aW, cK, cL, cM, cN, aX, cO int32
	var r, aa, cP, aY, ab, aZ, a0, a1, a2, s, cQ, a3, ac, ad, ae, cR int32
	var cS, af, a4, cT, ag, cU, cV, cW, a5, cX, cY, cZ, c0, c1, c2, a6 int32
	var c3, c4, c5, a7, c6, c7, a8, c8, D, ah, E, c9, da, db, ai, a9 int32
	var dc, F, dd, ba, de, df, dg, dh, di, bb, dj, dk, dl, dm, bc, dn int32
	var do, bd, be, bf, bg, t, dp, bh, bi, dq, dr, j, bj, f, bk, bl int32
	var k, G, bm, bn, H, bo, bp, I, bq, br, bs, J, ds, dt, du, K int32
	var bt, bu, L, bv, bw, N, bx, by, bz, u int32
	var dv, dw int64
	var dx, dy, bA, aj, dz, bB, ak, dA, dB, dC, n, o float64
	_, _, _, _ = bL, b8, cw, du
	al = 0
	bC = m.G0
	b = bC - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	am = m.G1
	dv = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dw
	if l3 == al {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto m
	}
	if O == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 13873
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21592
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, y+102398, b+32)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if L == 0 {
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		goto n
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	if bw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if N == 0 {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bx {
		goto o
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	if by != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	bz = m.G1
	Fn1902(m, bz+13855, 229, bz+1577)
	a = m.M
	u = 0
h:
	m.G0 = b + 128
	return u
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J + 13873
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J + 21592
	ds = m.G15
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, J+102398, b+64)
	a = m.M
	goto m
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = m.G22
	if au != bM {
		goto L
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bN = m.G22
	if z != bN {
		goto M
	}
	dx = *(*float64)(unsafe.Add(a, uint32(e)+8))
	dy = *(*float64)(unsafe.Add(a, uint32(g)+8))
	bO = m.Env.PyFloat_FromDouble(m, base.F64_sub(dx, dy))
	a = m.M
	h = bO
e:
	if h == 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cz = m.G25
	if cy == cz {
		goto N
	}
	cA = m.Env.PyNumber_Absolute(m, h)
	a = m.M
	l = h
	B = cA
B:
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if B == 0 {
		goto O
	}
	X = l
	C = B
	Y = W
P:
	if 1073741823 < Y {
		c = C
		goto p
	}
	aU = Y + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aU
	if aU != 0 {
		c = C
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	c = C
p:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = m.G22
	if q != cD {
		goto Q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G22
	if aV != cE {
		goto R
	}
	dB = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dC = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cF = m.G23
	if base.F64_le(dC, dB) == 0 {
		goto c
	}
	f = cF
a:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		k = f
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		k = f
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if H == 0 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		goto s
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if I == 0 {
		u = k
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		u = k
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = br
	if br != 0 {
		u = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	u = k
	goto h
x:
	if l2 != 2 {
		goto K
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	bI = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[38])))
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = at + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	d = x
	goto i
y:
	R = 0
	bD = m.G1
	bE = Fn2040(m, l3, l1+l2<<2, b+96, R, b+112, l2, O, bD+13873, R)
	a = m.M
	if bE < R {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ap != 0 {
		w = ap
		goto V
	}
	bF = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[38])))
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aq + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	w = v
V:
	if 1 < uint32(l2) {
		d = w
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bG == 0 {
		bs = l2
		goto A
	}
	S = l2 + 1
	if S == 2 {
		d = w
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b+112+S<<2)))
	if bH == 0 {
		bs = S
		goto A
	}
	d = w
	goto i
z:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	goto y
J:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	goto z
f:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		f = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bj + 1
	f = j
	goto a
C:
	dr = m.G24
	j = dr
	goto f
D:
	dq = m.G23
	if bi < 1 {
		j = dq
		goto f
	}
	goto C
t:
	dp = m.G23
	if t == 0 {
		j = dp
		goto f
	}
	if r&2 != 0 {
		goto Z
	}
	bh = t
aa:
	bi = bh
	goto D
b:
	bg = m.G1
	Fn1902(m, bg+13855, 233, bg+1577)
	a = m.M
	k = 0
	goto q
E:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
d:
	bd = m.Env.PyObject_RichCompare(m, c, d, int32(1))
	a = m.M
	if bd != 0 {
		f = bd
		goto a
	}
	goto E
ab:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	do = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = dn - do
	goto t
O:
	if 1073741823 < W {
		goto b
	}
	bc = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	if A&2 != 0 {
		goto ac
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if aS <= 1073741823 {
		goto ad
	}
	c = i
	goto p
F:
	*(*int32)(unsafe.Add(a, uint32(e))) = aR + 1
	i = e
	A = p
	goto j
L:
	b9 = m.G25
	if au != b9 {
		goto ae
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ca = m.G25
	if V != ca {
		goto af
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(p) {
		goto ag
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(aF) {
		goto G
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aG = cb * (1 - aF&3)
	if aG != 0 {
		goto ah
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= aH {
		i = e
		A = p
		goto j
	}
	aR = aH
	goto F
M:
	bP = m.G25
	if z != bP {
		goto ai
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(av) {
		goto aj
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aw = bQ * (1 - av&3)
	if aw != 0 {
		goto ak
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
al:
	bR = m.Env.PyNumber_Absolute(m, e)
	a = m.M
	l = e
	B = bR
	goto B
ai:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if bU&1 == 0 {
		goto u
	}
	bV = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(bV)+48))
	if ay == 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if az == 0 {
		goto u
	}
	bW = m.T0[az].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	h = bW
	goto e
v:
	dz = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bT = m.Env.PyFloat_FromDouble(m, base.F64_sub(dz, aj))
	a = m.M
	h = bT
	goto e
aj:
	bA = m.Env.PyLong_AsDouble(m, g)
	a = m.M
	if base.F64_ne(bA, float64(-1)) != 0 {
		aj = bA
		goto v
	}
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS != 0 {
		goto b
	}
	aj = float64(-1)
	goto v
ak:
	aj = base.F64_convert_i32_s(aw)
	goto v
u:
	aA = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if aA == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if aB == 0 {
		goto k
	}
	bX = m.G42
	aC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	if bX != aC {
		h = aC
		goto e
	}
	bY = m.G42
	aD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aD {
		goto k
	}
	bZ = m.G42
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aE
	if aE != 0 {
		goto k
	}
	b0 = m.G42
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 45
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	b5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, b5+102789, b)
	a = m.M
	goto b
ae:
	cx = m.Env.PyNumber_Subtract(m, e, g)
	a = m.M
	h = cx
	goto e
w:
	aM = *(*int32)(unsafe.Add(a, uint32(V)+48))
	if aM == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if aN == 0 {
		goto l
	}
	cl = m.G42
	aO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	if cl != aO {
		h = aO
		goto e
	}
	cm = m.G42
	aP = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aP {
		goto l
	}
	cn = m.G42
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = aQ
	if aQ != 0 {
		goto l
	}
	co = m.G42
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 45
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cq
	ct = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, ct+102789, b+16)
	a = m.M
	goto b
af:
	ch = m.G22
	if V != ch {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aL) {
		goto am
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = base.F64_convert_i32_s(ci * (1 - aL&3))
H:
	dA = *(*float64)(unsafe.Add(a, uint32(g)+8))
	ck = m.Env.PyFloat_FromDouble(m, base.F64_sub(ak, dA))
	a = m.M
	h = ck
	goto e
G:
	cf = m.G25
	aJ = *(*int32)(unsafe.Add(a, uint32(cf)+48))
	if aJ == 0 {
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if aK == 0 {
		goto w
	}
	cg = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	h = cg
	goto e
ag:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ce&1 == 0 {
		goto G
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI < 1073741824 {
		aR = aI
		goto F
	}
	i = e
	A = p
	goto j
ah:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cd = m.Env.PyLong_FromSsize_t(m, cc*(1-p&3)-aG)
	a = m.M
	h = cd
	goto e
am:
	bB = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(bB, float64(-1)) != 0 {
		ak = bB
		goto H
	}
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj != 0 {
		goto b
	}
	ak = float64(-1)
	goto H
N:
	cB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = h
	A = cB
	goto j
ac:
	cC = Fn2071(m, i)
	a = m.M
	l = i
	B = cC
	goto B
ad:
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	X = i
	C = i
	Y = aT
	goto P
an:
	dh = m.G26
	if q != dh {
		goto d
	}
	di = m.G23
	if c == d {
		f = di
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = m.G26
	if bb != dj {
		goto ao
	}
	dk = Fn2073(m, c, d)
	a = m.M
	f = dk
	goto a
ap:
	df = m.G26
	if a8 != df {
		goto d
	}
	dg = Fn2072(m, c, d)
	a = m.M
	f = dg
	goto a
c:
	de = m.G24
	f = de
	goto a
Q:
	cM = m.G25
	if q != cM {
		goto aq
	}
	cN = m.G23
	if c == d {
		f = cN
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cO = m.G25
	if aX != cO {
		goto ar
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r != aa {
		goto as
	}
	s = int32(uint32(r) >> 3)
at:
	cQ = m.G23
	if s == 0 {
		j = cQ
		goto f
	}
	if s == 1 {
		goto ab
	}
	a3 = s<<2 + 8
	ac = d + a3
	ad = c + a3
	ae = s
au:
	cR = *(*int32)(unsafe.Add(a, uint32(ad)))
	cS = *(*int32)(unsafe.Add(a, uint32(ac)))
	af = cR - cS
	if uint32(ae) < 2 {
		t = af
		goto t
	}
	a4 = -4
	if af == 0 {
		ac = ac + a4
		ad = ad + a4
		ae = ae + -1
		goto au
	}
	t = af
	goto t
R:
	cG = m.G25
	if aV != cG {
		goto d
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Z) {
		goto av
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cI = m.G23
	if base.F64_le(n, base.F64_convert_i32_s(cH*(1-Z&3))) == 0 {
		goto c
	}
	f = cI
	goto a
av:
	if uint64(base.I64_reinterpret_f64(n)<<1) < 18437736874454810624 {
		goto aw
	}
	cJ = m.G23
	if base.F64_le(n, float64(0)) == 0 {
		goto c
	}
	f = cJ
	goto a
aw:
	aW = Z & 3
	if base.F64_ge(n, float64(0)) == 0 {
		goto ax
	}
	if 1 < uint32(aW) {
		goto c
	}
	cK = m.G23
	if base.F64_lt(n, float64(1.073741824e+09)) == 0 {
		goto d
	}
	f = cK
	goto a
ax:
	cL = m.G23
	if aW == 0 {
		f = cL
		goto a
	}
	if base.F64_gt(n, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	goto c
aq:
	cZ = m.G11
	if q != cZ {
		goto ay
	}
	c0 = m.G23
	if c == d {
		f = c0
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c2 = m.G11
	if c1 != c2 {
		goto d
	}
	a6 = m.Env.PyUnicode_Compare(m, c, d)
	a = m.M
	if a6 != -1 {
		goto az
	}
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 != 0 {
		goto E
	}
az:
	c4 = m.G24
	c5 = m.G23
	if a6 < 1 {
		goto aA
	}
	a7 = c4
aB:
	f = a7
	goto a
ar:
	cT = m.G22
	if aX != cT {
		goto d
	}
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ag) {
		goto aC
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cV = m.G23
	if base.F64_ge(o, base.F64_convert_i32_s(cU*(1-ag&3))) == 0 {
		goto c
	}
	f = cV
	goto a
as:
	cP = m.G23
	aY = 3
	ab = r & aY
	aZ = aa & aY
	if uint32(aZ) < uint32(ab) {
		j = cP
		goto f
	}
	if uint32(ab) < uint32(aZ) {
		goto C
	}
	a0 = 3
	a1 = int32(uint32(r) >> (uint(a0) % 32))
	a2 = (a1 - int32(uint32(aa)>>(uint(a0)%32))) * (1 - ab)
	if a2 != 0 {
		bi = a2
		goto D
	}
	s = a1
	goto at
aC:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto aD
	}
	cW = m.G23
	if base.F64_ge(o, float64(0)) == 0 {
		goto c
	}
	f = cW
	goto a
aD:
	a5 = ag & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto aE
	}
	cX = m.G23
	if 1 < uint32(a5) {
		f = cX
		goto a
	}
	if base.F64_lt(o, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto d
aE:
	if a5 == 0 {
		goto c
	}
	cY = m.G23
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	f = cY
	goto a
ay:
	c6 = m.G10
	if q != c6 {
		goto an
	}
	c7 = m.G23
	if c == d {
		f = c7
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = m.G10
	if a8 != c8 {
		goto ap
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D < ah {
		goto aF
	}
	E = ah
aG:
	if E != 0 {
		goto aH
	}
	c9 = m.G23
	if D != 0 {
		goto c
	}
	f = c9
	goto a
aA:
	a7 = c5
	goto aB
aH:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ai = da - db
	if E < 2 {
		F = ai
		goto I
	}
	if ai != 0 {
		F = ai
		goto I
	}
	a9 = 16
	dc = m.Env.Memcmp(m, c+a9, d+a9, E)
	a = m.M
	F = dc
I:
	dd = m.G23
	if F != 0 {
		goto aI
	}
	ba = D - ah
aJ:
	if ba < 1 {
		f = dd
		goto a
	}
	goto c
aF:
	E = D
	goto aG
aI:
	ba = F
	goto aJ
ao:
	dl = m.G10
	if bb != dl {
		goto d
	}
	dm = Fn2074(m, c, d)
	a = m.M
	f = dm
	goto a
Z:
	bh = 0 - t
	goto aa
}
func Fn2140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cP, b, aO, cQ, X, aP, am, aQ, an, aR, ao, cR, cS, ap, aS, aq int32
	var aT, Y, cT, cU, cV, ar, cW, cX, aU, as, at, aV, cY, aW, aX, au int32
	var F, G, cZ, c0, c1, c2, aY, aZ, c3, c4, c5, av, c6, K, a0, a1 int32
	var c7, c8, c9, a2, i, a3, da, aw, db, L, a4, a5, dc, dd, de, a6 int32
	var n, df, dg, ax, ay, a7, a8, a9, ba, bb, v, bc, o, dh, w, bd int32
	var g, be, bf, bg, bh, bi, bj, bk, bl, bm, di, dj, bn, bo, bp, bq int32
	var Z, br, dk, bs, dl, aa, az, ab, ac, bt, ad, c, N, bu, x, e int32
	var f, dm, dn, bv, do, aA, bw, aB, bx, aC, by, aD, bz, bA, dp, dq int32
	var dr, bB, bC, bD, bE, bF, bG, bH, d, bI, ds, dt, bJ, bK, ae, bL int32
	var du, bM, aE, bN, bO, O, dv, dw, dx, dy, bP, bQ, dz, dA, dB, af int32
	var bR, aF, bS, bT, aG, bU, P, Q, bV, bW, h, bX, bY, dC, aH, p int32
	var R, dD, dE, bZ, b0, b1, b2, b3, j, k, b4, b5, b6, b7, dF, b8 int32
	var dG, b9, dH, ca, dI, dJ, y, cb, cc, cd, ce, cf, ag, cg, ch, ci int32
	var cj, ck, cl, dK, cm, cn, dL, dM, dN, q, z, A, B, co, cp, cq int32
	var aI, aJ, aK, cr, r, s, C, t, u, cs, ct, cu, cv, cw, cx, S int32
	var T, cy, cz, cA, cB, aL, aM, aN, H, I, J, cC, cD, D, l, E int32
	var cE, cF, ah, cG, cH, ai, cI, cJ, U, aj, dO, dP, dQ, ak, cK, cL int32
	var al, cM, cN, cO, V, W int32
	var dR int64
	_, _, _, _, _ = cV, dy, dB, dN, dQ
	cP = m.G0
	b = cP - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aO = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cQ
	dR = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dR
	if l3 == 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto e
	}
	if X == 0 {
		goto w
	}
	aP = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto x
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + 43189
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y + 21592
	cT = m.G15
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, Y+102398, b+48)
	a = m.M
f:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al == 0 {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cM {
		goto k
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cN
	if cN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
k:
	cO = m.G1
	Fn1902(m, cO+43171, 724, cO+1577)
	a = m.M
	V = 0
	W = b
g:
	m.G0 = W + 128
	return V
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak == 0 {
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cK {
		goto f
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cL
	if cL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj + 43189
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj + 21592
	dO = m.G15
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, aj+102398, b+80)
	a = m.M
	goto e
aa:
	U = F + 2
	goto b
ab:
	U = F + 3
	goto b
h:
	aZ = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c5 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[41])))
	av = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[42])))
	c6 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, c5, av, c6)
	a = m.M
	if K == 0 {
		goto ac
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		i = K
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	i = K
y:
	a3 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[41])))
	aw = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[43])))
	db = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, da, aw, db)
	a = m.M
	if L == 0 {
		goto ad
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a4 {
		n = L
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a4 + 1
	n = L
z:
	df = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dg = m.G28
	if df == dg {
		goto ae
	}
	bb = b + 112 | 4
	v = i
	bc = -2147483646
	o = 0
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	dh = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[44])))
	if w == 0 {
		goto ag
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bd {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bd + 1
ah:
	g = m.Env.PyObject_Vectorcall(m, v, bb, bc, w)
	a = m.M
	if o == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if g == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	di = m.G12
	if bm == di {
		goto ai
	}
	dj = m.G29
	if bm != dj {
		goto aj
	}
ai:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if bn <= 1073741823 {
		goto ak
	}
	ad = 0
	c = g
	N = 0
n:
	bu = 0
	x = ad
	e = bu
	f = bu
al:
	if N != 0 {
		goto am
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = m.G12
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dm != dn {
		goto an
	}
	if bv <= x {
		goto i
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(do+x<<2)))
	bw = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bw < 1073741824 {
		aC = aA
		by = bw
		goto D
	}
	aD = aA
E:
	bH = x + 1
	d = aD
ao:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ds = m.G29
	if bI == ds {
		goto ap
	}
	dt = m.G12
	if bI != dt {
		goto aq
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bJ != 2 {
		O = bJ
		goto F
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bL {
		bM = bK
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bL + 1
	du = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bM = du
ar:
	aE = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bN <= 1073741823 {
		bT = ae
		aG = aE
		bU = bN
		goto G
	}
	P = ae
	Q = aE
H:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		j = P
		k = Q
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW == 0 {
		b1 = P
		b2 = d
		b3 = Q
		goto I
	}
	j = P
	k = Q
j:
	if e == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if j == k {
		x = bH
		e = j
		f = k
		goto al
	}
	dF = m.G24
	b8 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < b8 {
		goto as
	}
	dG = m.G24
	*(*int32)(unsafe.Add(a, uint32(dG))) = b8 + 1
as:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	dH = m.G24
	if 1073741823 < b9 {
		H = j
		I = dH
		J = k
		goto q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	dI = m.G24
	if ca != 0 {
		H = j
		I = dI
		J = k
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	dJ = m.G24
	H = j
	I = dJ
	J = k
q:
	cC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cC {
		D = I
		l = b
		E = J
		goto r
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cD
	if cD != 0 {
		D = I
		l = b
		E = J
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	D = I
	l = b
	E = J
r:
	if E == 0 {
		goto s
	}
	cE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cE {
		goto s
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cF
	if cF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+104))
	if ah == 0 {
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cG {
		goto t
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cH
	if cH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
t:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+108))
	if ai == 0 {
		V = D
		W = l
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cI {
		V = D
		W = l
		goto g
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cJ
	if cJ != 0 {
		V = D
		W = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	V = D
	W = l
	goto g
J:
	aU = (2 - l2) & 3
	if aU == 0 {
		au = l2
		goto at
	}
	as = l2
	at = b + 104 + l2<<2
	aV = aU
au:
	cY = *(*int32)(unsafe.Add(a, uint32(at)))
	if cY == 0 {
		U = as
		goto b
	}
	aW = as + 1
	aX = aV + -1
	if aX != 0 {
		as = aW
		at = at + 4
		aV = aX
		goto au
	}
	au = aW
at:
	if uint32(l2+1) < 3 {
		goto h
	}
	F = au
	G = b + 104 + au<<2
av:
	cZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if cZ == 0 {
		U = F
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if c0 != 0 {
		goto aw
	}
	U = F + 1
	goto b
X:
	ar = 0
	cW = m.G1
	cX = Fn2040(m, l3, aP, b+112, ar, b+104, l2, X, cW+43189, ar)
	a = m.M
	if cX < ar {
		goto e
	}
	goto J
w:
	if l2 != 2 {
		goto Z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	goto h
x:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aR {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aR + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	ao = 0
	cR = m.G1
	cS = Fn2040(m, l3, aP, b+112, ao, b+104, l2, X, cR+43189, ao)
	a = m.M
	if cS < ao {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto J
Y:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aQ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aQ + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	goto x
aw:
	c1 = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if c1 == 0 {
		goto aa
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if c2 == 0 {
		goto ab
	}
	aY = F + 4
	if aY != 2 {
		F = aY
		G = G + 16
		goto av
	}
	goto h
K:
	if aL == 0 {
		D = aM
		l = b
		E = aN
		goto r
	}
	H = aL
	I = aM
	J = aN
	goto q
L:
	cB = m.G1
	Fn1902(m, cB+43171, 734, cB+1577)
	a = m.M
	aL = cz
	aM = 0
	aN = cA
	goto K
m:
	cy = 0
	cz = cy
	cA = cy
	goto L
ac:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto aB
	}
	c7 = m.G17
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, a1, c8)
	a = m.M
	if c9 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	a2 = Fn1905(m, av)
	a = m.M
	if a2 == 0 {
		goto m
	}
	i = a2
	goto y
c:
	cz = S
	cA = T
	goto L
d:
	cs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cs {
		goto M
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ct
	if ct != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	if s == 0 {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cu {
		goto u
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cv
	if cv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if r == 0 {
		S = t
		T = u
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		S = t
		T = u
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		S = t
		T = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	S = t
	T = u
	goto c
v:
	cr = 0
	r = cr
	s = cr
	C = aI
	t = aJ
	u = aK
	goto d
N:
	cq = 0
	aI = i
	aJ = cq
	aK = cq
	goto v
ad:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto aC
	}
	dc = m.G17
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, a5, dd)
	a = m.M
	if de == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	a6 = Fn1905(m, aw)
	a = m.M
	if a6 == 0 {
		goto N
	}
	n = a6
	goto z
ae:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7 + 1
aD:
	a8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a8 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a8 + 1
aE:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto O
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	bb = b + 112
	v = ax
	bc = 3
	o = ay
	goto af
a:
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < co {
		goto P
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	if cp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	if z == 0 {
		S = A
		T = B
		goto c
	}
	aI = z
	aJ = A
	aK = B
	goto v
Q:
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cj {
		goto R
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	cl = 0
	dK = Fn2047(m)
	a = m.M
	if dK != 0 {
		r = p
		s = cl
		C = c
		t = e
		u = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ci
	cm = m.G1
	if p != 0 {
		goto aF
	}
	cn = 21592
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cm + cn
	dL = m.G35
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, cm+44210, b+32)
	a = m.M
	r = p
	s = cl
	C = c
	t = e
	u = f
	goto d
S:
	cg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cg {
		goto T
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ch
	if ch != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
T:
	r = cc
	s = ce
	C = cf
	t = cb
	u = cd
	goto d
ag:
	y = 0
	if o == y {
		r = y
		s = n
		C = v
		t = y
		u = y
		goto d
	}
	cb = y
	cc = y
	cd = y
	ce = n
	cf = v
	ag = o
	goto S
U:
	if 1073741823 < az {
		ad = aa
		c = ab
		N = ac
		goto n
	}
	bt = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		ad = aa
		c = ab
		N = ac
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ad = aa
	c = ab
	N = ac
	goto n
aj:
	bq = 0
	Z = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if Z != 0 {
		goto aH
	}
	br = 0
	q = g
	z = br
	A = bq
	B = br
	goto a
ak:
	bo = bn + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	bp = 0
	aa = bp
	az = bo
	ab = g
	ac = bp
	goto U
aH:
	dk = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dk)+112))
	if bs == 0 {
		q = g
		z = Z
		A = bq
		B = 0
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = -1
	az = dl
	ab = Z
	ac = bs
	goto U
i:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto V
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	bD = m.G23
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		bG = bD
		goto aI
	}
	bF = m.G23
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE + 1
	bG = bF
aI:
	aL = e
	aM = bG
	aN = f
	goto K
am:
	bz = m.T0[N].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bz != 0 {
		bH = x
		d = bz
		goto ao
	}
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto i
	}
	dp = m.G30
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = Fn1927(m, bA, dq)
	a = m.M
	if dr == 0 {
		aI = c
		aJ = e
		aK = f
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(aC))) = by + 1
	aD = aC
	goto E
an:
	if bv <= x {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+16+x<<2)))
	bx = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bx {
		aD = aB
		goto E
	}
	aC = aB
	by = bx
	goto D
I:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	j = b1
	k = b3
	goto j
aq:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h == 0 {
		q = d
		z = c
		A = e
		B = f
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto W
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	dC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(dC)+112))
	p = m.T0[aH].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if p != 0 {
		goto aJ
	}
	ci = 0
	goto Q
G:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bU + 1
	P = bT
	Q = aG
	goto H
aK:
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bR {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bR + 1
aL:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741824 <= bS {
		P = af
		Q = aF
		goto H
	}
	bT = af
	aG = aF
	bU = bS
	goto G
F:
	if O < 3 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dv = m.G1
	dw = m.G35
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, dv+102482, b)
	a = m.M
	q = d
	z = c
	A = e
	B = f
	goto a
ap:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bO == 2 {
		goto aK
	}
	O = bO
	goto F
aM:
	if O < 0 {
		q = d
		z = c
		A = e
		B = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	bP = m.G1
	if O == 1 {
		goto aN
	}
	bQ = 21592
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bP + bQ
	dz = m.G35
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, bP+44210, b+16)
	a = m.M
	q = d
	z = c
	A = e
	B = f
	goto a
aN:
	bQ = 102944
	goto aO
aJ:
	R = m.T0[aH].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if R == 0 {
		ci = 1
		goto Q
	}
	dD = m.T0[aH].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dE = Fn2041(m, dD)
	a = m.M
	if !(0 <= dE) {
		cb = e
		cc = p
		cd = f
		ce = R
		cf = c
		ag = h
		goto S
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bZ {
		j = p
		k = R
		goto j
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b0
	if b0 != 0 {
		j = p
		k = R
		goto j
	}
	b1 = p
	b2 = h
	b3 = R
	goto I
aF:
	cn = 102944
	goto aG
}
func Fn3363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b8, b, P, b9, aj, Q, R, ak, S, al, T, am, U, an, ca, cb int32
	var ao, cc, ap, cd, aq, V, ar, ce, as, cf, at, W, au, y, av, X int32
	var cg, z, ch, ci, cj, A, aw, ax, l, B, ay, az, C, aA, aB, aC int32
	var D, aD, Y, Z, aa, ab, aE, ck, aF, cl, aG, ac, cm, aH, cn, aI int32
	var ad, E, aJ, f, g, q, j, co, cp, cq, n, cr, aK, aL, aM, cs int32
	var ct, cu, F, aN, aO, G, aP, aQ, H, aR, aS, aT, d, aU, aV, aW int32
	var I, ae, cv, cw, cx, aX, aY, cy, cz, e, aZ, a0, a1, a2, a3, cA int32
	var cB, J, a4, af, a5, a6, a7, a8, a9, ba, cC, ag, cD, r, bb, bc int32
	var cE, cF, cG, bd, h, cH, be, cI, bf, cJ, cK, bg, bh, bi, cL, bj int32
	var cM, bk, cN, cO, cP, cQ, bl, cR, bm, bn, i, cS, bo, cT, bp, cU int32
	var cV, bq, br, bs, bt, cW, ah, cX, s, bu, bv, cY, cZ, c0, bw, k int32
	var bx, by, bz, c1, c2, bA, c3, ai, c4, bB, c5, c6, c7, c8, o, t int32
	var bC, c9, da, u, bD, bE, bF, bG, bH, db, bI, dc, bJ, dd, de, bK int32
	var bL, bM, bN, df, bO, dg, dh, bP, di, bQ, dj, bR, dk, dl, bS, bT int32
	var bU, bV, v, w, bW, bX, c, bY, p, K, bZ, b0, L, b1, b2, N int32
	var b3, b4, O, b5, b6, x int32
	var b7, dm, dn int64
	_, _, _ = cj, cr, cu
	b8 = m.G0
	b = b8 - 112
	m.G0 = b
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b7
	P = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	dm = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dn
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto e
	}
	if Q == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 78734
	cr = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	aK = n + 4913
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	if l2 < 1 {
		goto O
	}
	aL = 4
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	if l2 < 1 {
		goto Q
	}
	aM = n + 21592
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, n+102398, b)
	a = m.M
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aN {
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aO
	if aO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	aT = m.G1
	Fn3161(m, aT+74685, 824, aT+811)
	a = m.M
	x = 0
c:
	m.G0 = b + 112
	return x
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if K == 0 {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		goto j
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b0
	if b0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		goto k
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b2
	if b2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 0 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto l
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		x = p
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b5 {
		x = p
		goto c
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b6
	if b6 != 0 {
		x = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	x = p
	goto c
a:
	bY = m.G1
	Fn3161(m, bY+74685, c, bY+811)
	a = m.M
	p = 0
	goto i
S:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aU + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aV = b + 68
	aW = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[48])))
	ae = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[49])))
	if ae != cv {
		goto U
	}
	aX = 24
V:
	aY = *(*int32)(unsafe.Add(a, uint32(I+aX)))
	if aY == 0 {
		goto t
	}
	cy = m.T0[aY].(func(*base.Module, int32, int32, int32, int32) int32)(m, I, aV, -2147483646, 0)
	a = m.M
	e = cy
W:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto u
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	a1 = 830
	if e == 0 {
		c = a1
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
X:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	J = m.Env.PyObject_VectorcallMethod(m, cB, b+64, int32(-2147483647), a3)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto m
	}
	af = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		a6 = af
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5
Y:
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if J == 0 {
		c = a1
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	ba = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[51])))
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[52])))
	cD = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cC, ag, cD)
	a = m.M
	if r == 0 {
		goto Z
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		h = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bb + 1
	h = r
w:
	cH = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[53])))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cI)+76))
	if bf == 0 {
		goto aa
	}
	cJ = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, d, be, h)
	a = m.M
	bg = cJ
ab:
	if 0 <= bg {
		goto ac
	}
	v = 831
	w = h
x:
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		c = v
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		c = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = v
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto S
	}
	co = m.G1
	cp = m.G6
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	m.Env.PyErr_SetString(m, cq, co+42410)
	a = m.M
	c = 830
	goto a
o:
	l = 0
	switch l2 + -1 {
	case 0:
		Y = l
		Z = l
		aa = l
		goto y
	case 1:
		aB = l
		aC = l
		goto z
	case 2:
		az = l
		goto A
	case 3:
		goto ad
	default:
		goto L
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aw {
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ax
	if ax != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
p:
	ca = m.G1
	cb = Fn3268(m, l3, l1+l2<<2, b+64, b+96, l2, Q, ca+78734)
	a = m.M
	if cb < 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao != 0 {
		V = ao
		goto ae
	}
	cc = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ap {
		goto af
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = ap + 1
af:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	V = aq
ae:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ar != 0 {
		W = ar
		goto ag
	}
	ce = m.G24
	as = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < as {
		goto ah
	}
	cf = m.G24
	*(*int32)(unsafe.Add(a, uint32(cf))) = as + 1
ah:
	at = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	W = at
ag:
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if au != 0 {
		X = au
		goto ai
	}
	y = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = av + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	X = y
ai:
	if l2 != 0 {
		f = X
		g = V
		q = W
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cg != 0 {
		f = X
		g = V
		q = W
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 102944
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, z+102398, b+32)
	a = m.M
	goto e
q:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	goto p
r:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	goto q
s:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	goto r
K:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	goto s
y:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aE {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aE + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	if Z != 0 {
		ac = Z
		goto ap
	}
	ck = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aF {
		goto aq
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = aF + 1
aq:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	ac = aG
ap:
	if aa != 0 {
		ad = aa
		goto ar
	}
	cm = m.G24
	aH = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aH {
		goto as
	}
	cn = m.G24
	*(*int32)(unsafe.Add(a, uint32(cn))) = aH + 1
as:
	aI = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	ad = aI
ar:
	if Y != 0 {
		f = Y
		g = ac
		q = ad
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aJ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	f = E
	g = ac
	q = ad
	goto d
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aD + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	Y = aB
	Z = D
	aa = aC
	goto y
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aA {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aA + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	aB = az
	aC = C
	goto z
ad:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ay {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ay + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	az = B
	goto A
M:
	aK = n + 5666
	goto N
O:
	aL = 1
	goto P
Q:
	aM = n + 102944
	goto R
t:
	cz = m.Env.PyObject_VectorcallDict(m, I, aV, int32(-2147483646), int32(0))
	a = m.M
	e = cz
	goto W
U:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+85)))
	if cw&8 == 0 {
		goto t
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	aX = cx
	goto V
Z:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto B
	}
	cE = m.G17
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, bc, cF)
	a = m.M
	if cG != 0 {
		goto ax
	}
	c = 831
	goto a
B:
	bd = Fn3164(m, ag)
	a = m.M
	if bd != 0 {
		h = bd
		goto w
	}
	c = 831
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
aa:
	cK = m.Env.PyObject_SetAttr(m, d, be, h)
	a = m.M
	bg = cK
	goto ab
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto C
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	cL = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[54])))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cM)+76))
	if bk == 0 {
		goto ay
	}
	cN = m.G24
	cO = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, d, bj, cN)
	a = m.M
	bl = cO
az:
	if 0 <= bl {
		goto aA
	}
	c = 832
	goto a
ay:
	cP = m.G24
	cQ = m.Env.PyObject_SetAttr(m, d, bj, cP)
	a = m.M
	bl = cQ
	goto az
aA:
	cR = m.G5
	if g != cR {
		goto aB
	}
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm != 0 {
		i = bm
		goto n
	}
	c = 834
	goto a
n:
	cS = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[55])))
	cT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cT)+76))
	if bp == 0 {
		goto aC
	}
	cU = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, d, bo, i)
	a = m.M
	bq = cU
aD:
	if 0 <= bq {
		goto aE
	}
	v = 834
	w = i
	goto x
aB:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		i = g
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bn + 1
	i = g
	goto n
aC:
	cV = m.Env.PyObject_SetAttr(m, d, bo, i)
	a = m.M
	bq = cV
	goto aD
aE:
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto D
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bt = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[51])))
	ah = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[56])))
	cX = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cW, ah, cX)
	a = m.M
	if s == 0 {
		goto aF
	}
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		k = s
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bu + 1
	k = s
E:
	bx = m.Env.PyObject_IsInstance(m, f, k)
	a = m.M
	if bx != -1 {
		goto aG
	}
	v = 837
	w = k
	goto x
aF:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto F
	}
	cY = m.G17
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, bv, cZ)
	a = m.M
	if c0 != 0 {
		goto aH
	}
	c = 837
	goto a
F:
	bw = Fn3164(m, ah)
	a = m.M
	if bw != 0 {
		k = bw
		goto E
	}
	c = 837
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aG:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	if bx == 0 {
		goto H
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[57])))
	bA = Fn3355(m, f, c2)
	a = m.M
	if 0 <= bA {
		goto aI
	}
	c = 837
	goto a
aJ:
	db = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[58])))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dc)+76))
	if bJ == 0 {
		goto aK
	}
	dd = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, d, bI, f)
	a = m.M
	bK = dd
aL:
	if 0 <= bK {
		goto aM
	}
	c = 839
	goto a
H:
	c3 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[59])))
	c4 = m.G5
	if ai == c4 {
		goto aN
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(bB)+84))
	c6 = m.G11
	if bB == c6 {
		goto I
	}
	if c5&268435456 == 0 {
		goto I
	}
aN:
	c7 = m.Env.PyNumber_Remainder(m, ai, f)
	a = m.M
	o = c7
aO:
	t = 838
	if o == 0 {
		c = t
		goto a
	}
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	c9 = m.G35
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	u = Fn3151(m, da, b+68, -2147483647, bC)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	if u == 0 {
		c = t
		goto a
	}
	bF = 0
	Fn3198(m, u, bF, bF)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bG {
		c = t
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bH
	if bH != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = t
	goto a
aI:
	if bA == 0 {
		goto aJ
	}
	goto H
I:
	c8 = m.Env.PyUnicode_Format(m, ai, f)
	a = m.M
	o = c8
	goto aO
aK:
	de = m.Env.PyObject_SetAttr(m, d, bI, f)
	a = m.M
	bK = de
	goto aL
aM:
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[60])))
	bN = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[61])))
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(df)+76))
	if bO == 0 {
		goto aP
	}
	dg = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, d, bN, bM)
	a = m.M
	bP = dg
aQ:
	if 0 <= bP {
		goto aR
	}
	c = 840
	goto a
aP:
	dh = m.Env.PyObject_SetAttr(m, d, bN, bM)
	a = m.M
	bP = dh
	goto aQ
aR:
	di = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[62])))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dj)+76))
	if bR == 0 {
		goto aS
	}
	dk = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, d, bQ, q)
	a = m.M
	bS = dk
aT:
	if 0 <= bS {
		goto aU
	}
	c = 843
	goto a
aS:
	dl = m.Env.PyObject_SetAttr(m, d, bQ, q)
	a = m.M
	bS = dl
	goto aT
aU:
	bT = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < bU {
		p = bT
		goto i
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU + 1
	p = bV
	goto i
}
func Fn5413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, bM, d, bN, Y, Z, ap, bO, bP, r, J, bQ, bR, bS, K, aq int32
	var o, ar, bT, bU, as, bV, bW, L, bX, bY, bZ, at, au, b0, c, b1 int32
	var av, b2, aw, b3, b4, h, b5, ax, b6, ay, b7, b8, az, b9, ca, cb int32
	var cc, aA, aB, b, aC, aD, cd, ce, cf, cg, aE, aF, aG, N, ch, ci int32
	var i, aH, aI, cj, ck, cl, cm, aJ, aK, aL, aM, aN, v, cn, aO, co int32
	var cp, aa, cq, aP, j, cr, cs, ct, cu, cv, O, aQ, aR, cw, aS, cx int32
	var P, ab, aT, aU, aV, aW, w, aX, ac, ad, ae, cy, cz, aY, aZ, cA int32
	var af, cB, a0, k, cC, cD, cE, cF, cG, Q, a1, a2, cH, cI, cJ, cK int32
	var cL, a3, cM, cN, cO, cP, cQ, a4, cR, cS, cT, cU, l, cV, cW, cX int32
	var cY, cZ, R, a5, a6, ag, ah, p, c0, c1, a7, a8, a9, ba, e, c2 int32
	var bb, c3, c4, c5, c6, x, ai, bc, bd, c7, be, c8, c9, da, db, dc int32
	var bf, dd, bg, de, y, df, bh, z, bi, bj, A, bk, bl, aj, dg, B int32
	var bm, C, bn, bo, dh, bp, bq, br, bs, di, dj, dk, dl, dm, f, g int32
	var bt, dn, ak, bu, do, dp, S, T, bv, bw, U, bx, by, bz, bA, bB int32
	var bC, bD, D, E, bE, bF, V, W, dq, al, am, an, bG, s, t, u int32
	var bH, bI, q, n, X, bJ, bK, bL, F, G int32
	var dr int64
	var ds, dt, H, I float64
	_, _, _ = bS, bZ, dm
	ao = 0
	bM = m.G0
	d = bM - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ao
	bN = m.G1
	dr = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = dr
	if l3 == ao {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto e
	}
	if Y == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(d+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L + 44997
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = L + 2979
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = L + 102944
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, L+102398, d+16)
	a = m.M
e:
	bL = m.G1
	Fn5247(m, bL+44980, 137, bL+1550)
	a = m.M
	F = 0
	G = d
h:
	m.G0 = G + 80
	return F
t:
	if c == 0 {
		goto O
	}
	b1 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[64])))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aw == 0 {
		goto P
	}
	b3 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, o, av)
	a = m.M
	h = b3
Q:
	if h != 0 {
		goto R
	}
	f = 0
	g = 139
c:
	bt = m.G1
	Fn5247(m, bt+44980, g, bt+1550)
	a = m.M
	bF = f
S:
	V = 0
	W = bF
m:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	al = V
	am = W
	an = dq
T:
	if 1073741823 < an {
		goto u
	}
	bG = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	if bG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if am == 0 {
		q = al
		n = d
		goto i
	}
	s = al
	t = am
	u = d
n:
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		q = s
		n = u
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		q = s
		n = u
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	q = s
	n = u
i:
	X = *(*int32)(unsafe.Add(a, uint32(n)+68))
	if X == 0 {
		F = q
		G = n
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		F = q
		G = n
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		F = q
		G = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	F = q
	G = n
	goto h
U:
	b0 = m.Env.PyObject_GetItem(m, o, as)
	a = m.M
	c = b0
	goto t
V:
	if r == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto e
o:
	ar = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bT = m.G9
	bU = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[65])))
	if ar == bT {
		goto W
	}
	bV = m.G33
	if ar != bV {
		goto U
	}
W:
	bW = Fn5412(m, o, as)
	a = m.M
	c = bW
	goto t
r:
	if l2 != 1 {
		goto N
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + 1
X:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = K
	o = K
	goto o
s:
	bO = m.G1
	bP = Fn5387(m, l3, l1+l2<<2, d+72, d+68, l2, Y, bO+44997)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if bP < 0 {
		goto V
	}
	if l2 != 0 {
		o = r
		goto o
	}
	if r != 0 {
		o = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = J + 44997
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = J + 2979
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = J + 102944
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, J+102398, d+48)
	a = m.M
	goto e
M:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ap + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = Z
	goto s
g:
	bE = m.G1
	Fn5247(m, bE+44980, E, bE+1550)
	a = m.M
	bF = D
	goto S
v:
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	D = bC
	E = bD
	goto g
j:
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if bx <= 1073741823 {
		goto Z
	}
	D = 0
	E = 139
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	al = c
	am = b
	an = U
	goto T
w:
	bv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bv {
		D = b
		E = T
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bw
	if bw == 0 {
		bB = S
		bC = b
		bD = T
		goto v
	}
	D = b
	E = T
	goto g
b:
	dn = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[66])))
	bu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bu {
		V = ak
		W = b
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bu + 1
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[66])))
	V = dp
	W = b
	goto m
x:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG != 0 {
		goto aa
	}
	if N <= 1073741823 {
		goto ab
	}
	s = c
	t = b
	u = d
	goto n
O:
	aF = m.G1
	Fn5247(m, aF+44980, 138, aF+1550)
	a = m.M
	q = 0
	n = d
	goto i
P:
	b4 = m.Env.PyObject_GetAttr(m, o, av)
	a = m.M
	h = b4
	goto Q
R:
	b5 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[67])))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b6)+64))
	if ay == 0 {
		goto ac
	}
	b7 = m.G1
	b8 = m.Env.Py_EnterRecursiveCall(m, b7+10679)
	a = m.M
	if b8 != 0 {
		goto j
	}
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, h, ax, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if az != 0 {
		b = az
		goto y
	}
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 != 0 {
		goto j
	}
	ca = m.G1
	cb = m.G16
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	m.Env.PyErr_SetString(m, cc, ca+42561)
	a = m.M
	goto j
y:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto z
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	cd = m.G23
	if b == cd {
		goto A
	}
	ce = m.G24
	if b == ce {
		goto A
	}
	cf = m.G5
	if b != cf {
		goto ad
	}
A:
	cg = m.G23
	aG = base.B2i32(b == cg)
	goto x
ac:
	aA = 0
	aB = m.Env.PyObject_Call(m, h, ax, aA)
	a = m.M
	if aB == aA {
		goto j
	}
	b = aB
	goto y
ad:
	aE = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= aE {
		aG = aE
		goto x
	}
	f = b
	g = 140
	goto c
aa:
	if 1073741823 < N {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = b
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = c
	i = m.Env.PyObject_VectorcallMethod(m, ci, d+72, int32(-2147483646), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto B
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if i != 0 {
		goto af
	}
	f = b
	g = 143
	goto c
ab:
	U = N + 1
	goto p
af:
	cj = m.G23
	if i == cj {
		goto C
	}
	ck = m.G24
	if i == ck {
		goto C
	}
	cl = m.G5
	if i != cl {
		goto ag
	}
C:
	cm = m.G23
	aK = base.B2i32(i == cm)
ah:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto D
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	if aK != 0 {
		goto ai
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN <= 1073741823 {
		goto aj
	}
	s = c
	t = b
	u = d
	goto n
ag:
	aJ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aJ {
		aK = aJ
		goto ah
	}
	S = i
	T = 143
	goto w
ai:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = m.G22
	if v != cn {
		goto ak
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	co = m.G22
	if aO != co {
		goto al
	}
	ds = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dt = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_eq(ds, dt) != 0 {
		goto b
	}
a:
	a8 = 149
	a9 = m.Env.PyObject_Size(m, b)
	a = m.M
	if a9 == -1 {
		f = b
		g = a8
		goto c
	}
	ba = 1
	e = Fn5382(m, c, a9, ba)
	a = m.M
	if e == 0 {
		f = b
		g = a8
		goto c
	}
	c2 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[69])))
	if e == bb {
		z = ba
		goto k
	}
	c3 = m.G5
	if e == c3 {
		z = 0
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c5 = m.G11
	if c4 != c5 {
		goto am
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c6 != 1 {
		goto an
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = x & 32
	bc = int32(uint32(x)>>2) & 7
	if bc == 1 {
		goto ao
	}
	if bc != 2 {
		goto ap
	}
	if ai == 0 {
		goto aq
	}
	if x&64 != 0 {
		goto ar
	}
	bd = 28
as:
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(e+bd))))
	y = c7
l:
	if y == 47 {
		z = 1
		goto k
	}
an:
	z = 0
k:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto E
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	if z == 0 {
		goto at
	}
	A = 150
	bk = m.Env.PyObject_Size(m, b)
	a = m.M
	if bk == -1 {
		f = b
		g = A
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bl)+56))
	if aj == 0 {
		goto F
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if dg == 0 {
		goto F
	}
	B = m.Env.PyLong_FromSsize_t(m, bk)
	a = m.M
	if B == 0 {
		f = b
		g = A
		goto c
	}
	bm = m.G5
	C = m.Env.PySlice_New(m, B, bm, bm)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		goto G
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	if bo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	if C == 0 {
		f = b
		g = A
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bp = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	if bp == 0 {
		f = b
		g = A
		goto c
	}
	V = bp
	W = b
	goto m
aj:
	U = aN + 1
	goto p
I:
	if a7 != 0 {
		goto b
	}
	goto a
au:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c0-c1 == 0 {
		goto b
	}
	goto a
d:
	if 0 <= p {
		a7 = p
		goto I
	}
	f = b
	g = 146
	goto c
q:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	p = ah
	goto d
f:
	l = m.Env.PyObject_RichCompare(m, c, b, int32(2))
	a = m.M
	if l != 0 {
		goto av
	}
	f = b
	g = 146
	goto c
ak:
	cw = m.G25
	if v != cw {
		goto aw
	}
	if c == b {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cx = m.G25
	if aS != cx {
		goto ax
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if P != ab {
		goto ay
	}
	w = int32(uint32(P) >> 3)
az:
	if w == 0 {
		goto b
	}
	if w == 1 {
		goto au
	}
	aX = w<<2 + 8
	ac = w
	ad = c + aX
	ae = b + aX
aA:
	cy = *(*int32)(unsafe.Add(a, uint32(ad)))
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	aY = cy - cz
	if uint32(ac) < 2 {
		goto aB
	}
	aZ = -4
	if aY == 0 {
		ac = ac + -1
		ad = ad + aZ
		ae = ae + aZ
		goto aA
	}
aB:
	if aY == 0 {
		goto b
	}
	goto a
al:
	cp = m.G25
	if aO != cp {
		goto f
	}
	H = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(aa) {
		goto aC
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_eq(H, base.F64_convert_i32_s(cq*(1-aa&3))) != 0 {
		goto b
	}
	goto a
aC:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(H)<<1) {
		goto a
	}
	aP = aa & 3
	if base.F64_ge(H, float64(0)) == 0 {
		goto aD
	}
	if 1 < uint32(aP) {
		goto a
	}
	if base.F64_lt(H, float64(1.073741824e+09)) != 0 {
		goto a
	}
aE:
	j = m.Env.PyObject_RichCompare(m, c, b, int32(2))
	a = m.M
	if j != 0 {
		goto aF
	}
	f = b
	g = 146
	goto c
aD:
	if aP == 0 {
		goto a
	}
	if base.F64_gt(H, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aE
aF:
	cr = m.G23
	if j == cr {
		goto J
	}
	cs = m.G24
	if j == cs {
		goto J
	}
	ct = m.G5
	if j != ct {
		goto aG
	}
J:
	cu = m.G23
	O = base.B2i32(j == cu)
aH:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		p = O
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR == 0 {
		ag = j
		ah = O
		goto q
	}
	p = O
	goto d
aG:
	cv = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	O = cv
	goto aH
aw:
	cH = m.G11
	if v != cH {
		goto aI
	}
	if c == b {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cJ = m.G11
	if cI != cJ {
		goto f
	}
	cK = m.Env.PyUnicode_Equal(m, c, b)
	a = m.M
	if cK != 0 {
		goto b
	}
	goto a
ax:
	cA = m.G22
	if aS != cA {
		goto f
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(af) {
		goto aJ
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(I, base.F64_convert_i32_s(cB*(1-af&3))) != 0 {
		goto a
	}
	goto b
ay:
	aT = 3
	aU = P & aT
	if aU != ab&aT {
		goto a
	}
	aV = 3
	aW = int32(uint32(P) >> (uint(aV) % 32))
	if base.B2i32(aW-int32(uint32(ab)>>(uint(aV)%32)) != 0)&base.B2i32(aU != 1) != 0 {
		goto a
	}
	w = aW
	goto az
aJ:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(I)<<1) {
		goto a
	}
	a0 = af & 3
	if base.F64_ge(I, float64(0)) == 0 {
		goto aK
	}
	if 1 < uint32(a0) {
		goto a
	}
	if base.F64_lt(I, float64(1.073741824e+09)) != 0 {
		goto a
	}
aL:
	k = m.Env.PyObject_RichCompare(m, c, b, int32(2))
	a = m.M
	if k != 0 {
		goto aM
	}
	f = b
	g = 146
	goto c
aK:
	if a0 == 0 {
		goto a
	}
	if base.F64_gt(I, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aL
aM:
	cC = m.G23
	if k == cC {
		goto K
	}
	cD = m.G24
	if k == cD {
		goto K
	}
	cE = m.G5
	if k != cE {
		goto aN
	}
K:
	cF = m.G23
	Q = base.B2i32(k == cF)
aO:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		p = Q
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 == 0 {
		ag = k
		ah = Q
		goto q
	}
	p = Q
	goto d
aN:
	cG = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	Q = cG
	goto aO
aI:
	cL = m.G10
	if v != cL {
		goto aP
	}
	if c == b {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cM = m.G10
	if a3 != cM {
		goto aQ
	}
	cN = Fn5414(m, c, b)
	a = m.M
	if cN != 0 {
		goto b
	}
	goto a
aP:
	cQ = m.G26
	if v != cQ {
		goto f
	}
	if c == b {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cR = m.G26
	if a4 != cR {
		goto aR
	}
	cS = Fn5416(m, c, b)
	a = m.M
	if cS != 0 {
		goto b
	}
	goto a
aQ:
	cO = m.G26
	if a3 != cO {
		goto f
	}
	cP = Fn5415(m, c, b)
	a = m.M
	if cP != 0 {
		goto b
	}
	goto a
aR:
	cT = m.G10
	if a4 != cT {
		goto f
	}
	cU = Fn5417(m, c, b)
	a = m.M
	a7 = cU
	goto I
av:
	cV = m.G23
	if l == cV {
		goto L
	}
	cW = m.G24
	if l == cW {
		goto L
	}
	cX = m.G5
	if l != cX {
		goto aS
	}
L:
	cY = m.G23
	R = base.B2i32(l == cY)
aT:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		p = R
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		p = R
		goto d
	}
	ag = l
	ah = R
	goto q
aS:
	cZ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	R = cZ
	goto aT
am:
	df = m.Env.PyObject_RichCompare(m, e, bb, int32(2))
	a = m.M
	bh = Fn5239(m, df)
	a = m.M
	if 0 <= bh {
		z = bh
		goto k
	}
	S = e
	T = 149
	goto w
ap:
	if ai == 0 {
		goto aU
	}
	if x&64 != 0 {
		goto aV
	}
	bf = 28
aW:
	bg = e + bf
aX:
	de = *(*int32)(unsafe.Add(a, uint32(bg)))
	y = de
	goto l
aq:
	db = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(db))))
	y = dc
	goto l
ao:
	if ai == 0 {
		goto aY
	}
	if x&64 != 0 {
		goto aZ
	}
	be = 28
a0:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(e+be))))
	y = c8
	goto l
ar:
	bd = 20
	goto as
aY:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	y = da
	goto l
aZ:
	be = 20
	goto a0
aU:
	dd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bg = dd
	goto aX
aV:
	bf = 20
	goto aW
F:
	di = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = di
	dj = m.G1
	dk = m.G15
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, dj+60018, d)
	a = m.M
	f = b
	g = A
	goto c
at:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bs <= 1073741823) {
		s = c
		t = b
		u = d
		goto n
	}
	U = bs + 1
	goto p
Z:
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	bz = 0
	bA = 139
	if by != 0 {
		D = bz
		E = bA
		goto g
	}
	bB = h
	bC = bz
	bD = bA
	goto v
}
func Fn5757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, b, av, b3, I, aw, X, ax, Y, ay, b4, b5, Z, az, aa, aA int32
	var J, b6, b7, b8, b9, ca, aB, ab, ac, aC, cb, aD, aE, ad, u, v int32
	var cc, cd, ce, cf, aF, d, ae, aG, af, cg, ch, aH, K, ci, cj, aI int32
	var ck, aJ, cl, ag, cm, ah, e, aK, L, cn, co, w, cp, cq, k, cr int32
	var aL, cs, aM, ct, cu, i, aN, aO, cv, cw, ai, aj, aP, aQ, aR, aS int32
	var x, ak, aT, aU, aV, aW, aX, cx, g, cy, cz, cA, cB, aY, aZ, a0 int32
	var a1, a2, y, cC, cD, cE, cF, cG, cH, z, cI, cJ, l, cK, a3, cL int32
	var a4, cM, cN, j, a5, a6, cO, cP, al, am, a7, a8, a9, ba, an, bb int32
	var A, bc, bd, be, bf, cQ, h, cR, cS, cT, cU, bg, bh, bi, bj, bk int32
	var ao, cV, cW, cX, cY, cZ, c0, ap, bl, c1, c2, bm, c3, c4, c5, c6 int32
	var c7, aq, c8, bn, c9, da, db, dc, f, N, bo, bp, dd, de, ar, c int32
	var bq, as, br, bs, bt, bu, df, dg, bv, dh, di, dj, dk, bw, bx, dl int32
	var dm, at, B, by, au, bz, bA, bB, bC, dn, do, bD, dp, dq, dr, ds int32
	var bE, bF, n, o, O, P, Q, bG, bH, p, q, r, s, t, R, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, C, D, bQ, E, F, bR, bS, S, bT int32
	var bU, T, bV, bW, G, U, dt, du, dv, V, bX, bY, W, bZ, b0, b1 int32
	var H int32
	var dw int64
	_, _, _, _ = b8, dk, ds, dv
	b2 = m.G0
	b = b2 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	av = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b3
	dw = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dw
	if l3 == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto c
	}
	if I == 0 {
		goto t
	}
	aw = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 45922
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 21592
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, J+102398, b+32)
	a = m.M
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if W == 0 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	b1 = m.G1
	Fn5690(m, b1+45660, 61, b1+1117)
	a = m.M
	H = 0
e:
	m.G0 = b + 128
	return H
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if V == 0 {
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bX {
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bY
	if bY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U + 45922
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U + 21592
	dt = m.G15
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, U+102398, b+64)
	a = m.M
	goto c
N:
	G = u + 2
	goto b
O:
	G = u + 3
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		af = ae
		goto P
	}
	aG = ae + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	af = aG
P:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ch = m.G22
	if cg != ch {
		goto Q
	}
	if 1073741823 < af {
		ag = d
		goto l
	}
	aH = af + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	ah = aH
	e = d
R:
	if 1073741823 < ah {
		goto v
	}
	aK = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[72])))
	if co == L {
		goto g
	}
	w = 63
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[73])))
	k = Fn5682(m, cq)
	a = m.M
	if k == 0 {
		bG = w
		goto w
	}
	cr = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[74])))
	cs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aM == 0 {
		goto S
	}
	ct = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, k, aL)
	a = m.M
	i = ct
T:
	if i != 0 {
		goto U
	}
	p = 0
	q = k
	r = e
	s = L
	t = w
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if R == 0 {
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bI {
		goto m
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bJ
	if bJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		goto n
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	if bL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bM {
		goto o
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bN
	if bN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if p == 0 {
		C = r
		D = t
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		C = r
		D = t
		goto i
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		C = r
		D = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	C = r
	D = t
i:
	bQ = m.G1
	Fn5690(m, bQ+45660, D, bQ+1117)
	a = m.M
	E = C
	F = 0
V:
	if E == 0 {
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto p
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if S == 0 {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bT {
		goto q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bU
	if bU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if T == 0 {
		H = F
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bV {
		H = F
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bW
	if bW != 0 {
		H = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	H = F
	goto e
x:
	aB = (2 - l2) & 3
	if aB == 0 {
		ad = l2
		goto W
	}
	ab = l2
	ac = b + 112 + l2<<2
	aC = aB
X:
	cb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cb == 0 {
		G = ab
		goto b
	}
	aD = ab + 1
	aE = aC + -1
	if aE != 0 {
		ab = aD
		ac = ac + 4
		aC = aE
		goto X
	}
	ad = aD
W:
	if uint32(l2+1) < 3 {
		goto f
	}
	u = ad
	v = b + 112 + ad<<2
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	if cc == 0 {
		G = u
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cd != 0 {
		goto Z
	}
	G = u + 1
	goto b
K:
	b9 = m.G1
	ca = Fn5735(m, l3, aw, b+96, b+112, l2, I, b9+45922)
	a = m.M
	if ca < 0 {
		goto c
	}
	goto x
t:
	if l2 != 2 {
		goto M
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	goto f
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ay {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	b4 = m.G1
	b5 = Fn5735(m, l3, aw, b+96, b+112, l2, I, b4+45922)
	a = m.M
	if b5 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto x
L:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	goto u
Z:
	ce = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if ce == 0 {
		goto N
	}
	cf = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cf == 0 {
		goto O
	}
	aF = u + 4
	if aF != 2 {
		u = aF
		v = v + 16
		goto Y
	}
	goto f
l:
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = cm
	e = ag
	goto R
Q:
	K = Fn5751(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	if K == 0 {
		C = d
		D = 62
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cj = m.G22
	if ci == cj {
		ag = K
		goto l
	}
	aI = 0
	ck = Fn5752(m, b+124)
	a = m.M
	if !(aI <= ck) {
		aJ = 0
		p = aI
		q = aJ
		r = d
		s = aJ
		t = 62
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ag = cl
	goto l
w:
	bH = 0
	p = bH
	q = bH
	r = e
	s = L
	t = bG
	goto h
j:
	p = O
	q = P
	r = e
	s = 0
	t = Q
	goto h
a:
	O = n
	P = 0
	Q = o
	goto j
y:
	n = 0
	o = bF
	goto a
g:
	c7 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[75])))
	c8 = m.G5
	if aq == c8 {
		goto ae
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(bn)+84))
	da = m.G11
	if bn == da {
		goto z
	}
	if c9&268435456 == 0 {
		goto z
	}
ae:
	db = m.Env.PyNumber_Remainder(m, aq, e)
	a = m.M
	f = db
af:
	N = 66
	if f == 0 {
		bG = N
		goto w
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
ag:
	bp = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	ar = 0
	c = m.Env.PyObject_VectorcallMethod(m, de, b+96, int32(-2147483646), ar)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto r
	}
	as = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		bs = as
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto r
	}
	bs = br
ah:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if c == 0 {
		bE = ar
		goto A
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	df = m.G11
	if bu == df {
		goto B
	}
	dg = m.G5
	if c == dg {
		goto B
	}
	bv = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bv + 21735
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dh
	di = m.G15
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, bv+21363, b+16)
	a = m.M
	O = c
	P = ar
	Q = N
	goto j
S:
	cu = m.Env.PyObject_GetAttr(m, k, aL)
	a = m.M
	i = cu
	goto T
U:
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	cv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cw = m.G28
	if cv == cw {
		goto ai
	}
	x = i
	ak = 0
	aT = b + 100
	aU = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	aV = Fn5683(m, x, aT, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	Fn5676(m, ak)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		g = aV
		goto ak
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
al:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	g = cx
ak:
	if g == 0 {
		bF = w
		goto y
	}
	cy = m.G23
	if g == cy {
		goto D
	}
	cz = m.G24
	if g == cz {
		goto D
	}
	cA = m.G5
	if g != cA {
		goto am
	}
D:
	cB = m.G23
	a0 = base.B2i32(g == cB)
an:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = y
	if a0 == y {
		goto ao
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[78])))
	cE = m.G44
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	Fn5736(m, cF, cD)
	a = m.M
	n = y
	o = w
	goto a
ai:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aP + 1
ap:
	aQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aQ + 1
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto F
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	x = ai
	ak = aj
	aT = b + 96
	aU = 2
	goto aj
am:
	aY = 0
	aZ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aZ < aY {
		n = aY
		o = w
		goto a
	}
	a0 = aZ
	goto an
ao:
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[72])))
	if cH == 0 {
		goto g
	}
	z = 64
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[73])))
	l = Fn5682(m, cJ)
	a = m.M
	if l == 0 {
		n = y
		o = z
		goto a
	}
	cK = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[79])))
	cL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if a4 == 0 {
		goto ar
	}
	cM = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, l, a3)
	a = m.M
	j = cM
as:
	if j != 0 {
		goto at
	}
	p = y
	q = 0
	r = e
	s = l
	t = z
	goto h
ar:
	cN = m.Env.PyObject_GetAttr(m, l, a3)
	a = m.M
	j = cN
	goto as
at:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cP = m.G28
	if cO == cP {
		goto au
	}
	an = 0
	bb = b + 100
	A = j
	bc = -2147483647
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	bd = Fn5683(m, A, bb, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	Fn5676(m, an)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		h = bd
		goto aw
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	h = cQ
aw:
	if h == 0 {
		bF = z
		goto y
	}
	cR = m.G23
	if h == cR {
		goto H
	}
	cS = m.G24
	if h == cS {
		goto H
	}
	cT = m.G5
	if h != cT {
		goto ay
	}
H:
	cU = m.G23
	bi = base.B2i32(h == cU)
az:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	if bi == ao {
		goto aA
	}
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[80])))
	cX = m.G44
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	Fn5736(m, cY, cW)
	a = m.M
	n = ao
	o = z
	goto a
au:
	al = *(*int32)(unsafe.Add(a, uint32(j)+8))
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a7 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a7 + 1
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a8 + 1
aC:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	an = am
	bb = b + 96
	A = al
	bc = 2
	goto av
ay:
	bg = 0
	bh = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bh < bg {
		n = bg
		o = z
		goto a
	}
	bi = bh
	goto az
aA:
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[72])))
	if c0 == 0 {
		goto g
	}
	ap = 0
	bl = 65
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[81])))
	bm = Fn5758(m, e, c2)
	a = m.M
	if bm < ap {
		n = ap
		o = bl
		goto a
	}
	if bm != 0 {
		goto g
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[82])))
	c5 = m.G44
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	Fn5736(m, c6, c4)
	a = m.M
	n = ap
	o = bl
	goto a
z:
	dc = m.Env.PyUnicode_Format(m, aq, e)
	a = m.M
	f = dc
	goto af
A:
	O = 0
	P = bE
	Q = N
	goto j
B:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
aD:
	bx = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	at = 0
	B = m.Env.PyObject_VectorcallMethod(m, dm, b+96, int32(-2147483646), at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto s
	}
	au = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		bA = au
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto s
	}
	bA = bz
aE:
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if B == 0 {
		bE = at
		goto A
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dn = m.G11
	if bC == dn {
		goto aF
	}
	do = m.G5
	if B != do {
		bD = m.G1
		dp = *(*int32)(unsafe.Add(a, uint32(bC)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = bD + 21735
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = dp
		dq = m.G15
		dr = *(*int32)(unsafe.Add(a, uint32(dq)))
		ds = m.Env.PyErr_Format(m, dr, bD+21363, b)
		a = m.M
		O = 0
		P = at
		Q = N
		goto j
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	E = e
	F = B
	goto V
}
func Fn5993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cR, b, aT, cS, R, aU, aq, aV, ar, aW, as, cT, cU, at, aX, au int32
	var aY, S, cV, cW, cX, av, cY, cZ, aZ, aw, ax, a0, c0, a1, a2, ay int32
	var z, A, c1, c2, c3, c4, a3, a4, l, a5, c, c5, a6, c6, a7, c7 int32
	var c8, f, p, az, a8, a9, c9, da, ba, bb, bc, T, db, bd, dc, aA int32
	var U, V, W, be, X, e, D, bf, n, g, h, dd, de, bg, df, aB int32
	var bh, aC, bi, bj, aD, aE, bk, bl, dg, dh, di, bm, bn, bo, bp, bq int32
	var br, bs, dj, bt, dk, bu, dl, dm, bv, bw, bx, by, dn, bz, do, bA int32
	var dp, dq, w, bB, dr, bC, bD, bE, bF, bG, bH, bI, bJ, bK, Y, d int32
	var bL, ds, dt, bM, bN, Z, bO, du, bP, aF, bQ, bR, E, dv, dw, dx int32
	var dy, aG, bS, bT, dz, dA, dB, aa, bU, aH, bV, bW, aI, bX, F, G int32
	var bY, bZ, j, b0, b1, dC, aJ, x, H, b2, dD, dE, b3, b4, b5, b6 int32
	var b7, i, k, b8, b9, ca, cb, aK, cc, o, cd, ce, dF, aL, dG, dH int32
	var cf, cg, aM, aN, ch, ci, cj, dI, ck, cl, dJ, dK, dL, cm, cn, co int32
	var ab, cp, ac, ad, ae, af, I, aO, aP, aQ, aR, aS, cq, cr, J, K int32
	var L, N, O, cs, ct, ag, ah, ai, aj, ak, cu, q, r, y, s, t int32
	var u, v, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, B, cH int32
	var C, al, cI, cJ, am, cK, cL, P, an, dM, dN, dO, ao, cM, cN, ap int32
	var cO, cP, cQ, Q int32
	var dP int64
	_, _, _, _, _ = cX, dy, dB, dL, dO
	cR = m.G0
	b = cR - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aT = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cS
	dP = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dP
	if l3 == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto c
	}
	if R == 0 {
		goto z
	}
	aU = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto A
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S + 89757
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S + 21592
	cV = m.G15
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, S+102398, b+48)
	a = m.M
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ap == 0 {
		goto k
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cO {
		goto k
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cP
	if cP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	cQ = m.G1
	Fn5790(m, cQ+89627, 350, cQ+1713)
	a = m.M
	Q = 0
e:
	m.G0 = b + 128
	return Q
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ao == 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cM {
		goto d
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cN
	if cN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an + 89757
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an + 21592
	dM = m.G15
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, an+102398, b+80)
	a = m.M
	goto c
aa:
	P = z + 2
	goto a
ab:
	P = z + 3
	goto a
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	l = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a5 = 0
	c = m.Env.PyList_New(m, a5)
	a = m.M
	if c != 0 {
		goto ac
	}
	B = 351
b:
	cH = m.G1
	Fn5790(m, cH+89627, B, cH+1713)
	a = m.M
	C = a5
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if al == 0 {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cI {
		goto l
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cJ
	if cJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if am == 0 {
		Q = C
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cK {
		Q = C
		goto e
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cL
	if cL != 0 {
		Q = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	Q = C
	goto e
C:
	aZ = (2 - l2) & 3
	if aZ == 0 {
		ay = l2
		goto ad
	}
	aw = l2
	ax = b + 120 + l2<<2
	a0 = aZ
ae:
	c0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if c0 == 0 {
		P = aw
		goto a
	}
	a1 = aw + 1
	a2 = a0 + -1
	if a2 != 0 {
		aw = a1
		ax = ax + 4
		a0 = a2
		goto ae
	}
	ay = a1
ad:
	if uint32(l2+1) < 3 {
		goto f
	}
	z = ay
	A = b + 120 + ay<<2
af:
	c1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if c1 == 0 {
		P = z
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if c2 != 0 {
		goto ag
	}
	P = z + 1
	goto a
X:
	av = 0
	cY = m.G1
	cZ = Fn5908(m, l3, aU, b+104, av, b+120, l2, R, cY+89757, av)
	a = m.M
	if cZ < av {
		goto c
	}
	goto C
z:
	if l2 != 2 {
		goto Z
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aX {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aX + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aY {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aY + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	goto f
A:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aW + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	as = 0
	cT = m.G1
	cU = Fn5908(m, l3, aU, b+104, as, b+120, l2, R, cT+89757, as)
	a = m.M
	if cU < as {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto C
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aV {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aV + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	goto A
ag:
	c3 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if c3 == 0 {
		goto aa
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if c4 == 0 {
		goto ab
	}
	a3 = z + 4
	if a3 != 2 {
		z = a3
		A = A + 16
		goto af
	}
	goto f
ac:
	c5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[86])))
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if a7 == 0 {
		goto al
	}
	c7 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, l, a6)
	a = m.M
	f = c7
am:
	p = 351
	az = 0
	if f != 0 {
		goto an
	}
	a8 = 0
	ag = a8
	ah = a8
	ai = c
	aj = p
	ak = az
m:
	cu = 0
	q = ag
	r = ah
	y = ai
	s = aj
	t = ak
	u = cu
	v = cu
g:
	cv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cv {
		goto D
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cw
	if cw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if q == 0 {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		goto n
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cy
	if cy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if r == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cz {
		goto o
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cA
	if cA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if u == 0 {
		goto p
	}
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cB {
		goto p
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cC
	if cC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cD {
		goto q
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cE
	if cE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if t == 0 {
		B = s
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		B = s
		goto b
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		B = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	B = s
	goto b
al:
	c8 = m.Env.PyObject_GetAttr(m, l, a6)
	a = m.M
	f = c8
	goto am
an:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c9 = m.G12
	if a9 == c9 {
		goto ao
	}
	da = m.G29
	if a9 != da {
		goto ap
	}
ao:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if ba <= 1073741823 {
		goto aq
	}
	X = 0
	e = f
	D = 0
r:
	bf = 0
	n = X
	g = bf
	h = bf
s:
	if D != 0 {
		goto ar
	}
	dd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	de = m.G12
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dd != de {
		goto as
	}
	if bg <= n {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(df+n<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bh < 1073741824 {
		bj = bh
		aD = aB
		goto E
	}
	aE = aB
F:
	Y = n + 1
	d = aE
at:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ds = m.G29
	if bL == ds {
		goto au
	}
	dt = m.G12
	if bL != dt {
		goto av
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bM != 2 {
		E = bM
		goto G
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bO {
		bP = bN
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bO + 1
	du = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bP = du
aw:
	aF = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bQ <= 1073741823 {
		bW = Z
		aI = aF
		bX = bQ
		goto H
	}
	F = Z
	G = aF
I:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		i = F
		k = G
		goto i
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ == 0 {
		b5 = F
		b6 = d
		b7 = G
		goto J
	}
	i = F
	k = G
i:
	if h == 0 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto u
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aK = 0
	cc = Fn5994(m, i, a4)
	a = m.M
	if cc < aK {
		goto K
	}
	if cc == 0 {
		n = Y
		g = k
		h = i
		goto s
	}
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o == 0 {
		goto K
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cd {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cd + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = i
	ce = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ce {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ce + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = k
	dF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dF <= aL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL + 1
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dG+aL<<2))) = o
	n = Y
	g = k
	h = i
	goto s
L:
	if 1073741823 < aA {
		X = U
		e = V
		D = W
		goto r
	}
	be = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		X = U
		e = V
		D = W
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	X = U
	e = V
	D = W
	goto r
ap:
	T = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if T != 0 {
		goto aA
	}
	ag = f
	ah = 0
	ai = c
	aj = p
	ak = az
	goto m
aq:
	bb = ba + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	bc = 0
	aA = bb
	U = bc
	V = f
	W = bc
	goto L
aA:
	db = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(db)+112))
	if bd == 0 {
		ag = f
		ah = T
		ai = c
		aj = p
		ak = az
		goto m
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = dc
	U = -1
	V = T
	W = bd
	goto L
M:
	if K == 0 {
		q = J
		r = e
		y = c
		s = p
		t = L
		u = N
		v = O
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cs {
		q = J
		r = e
		y = c
		s = p
		t = L
		u = N
		v = O
		goto g
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ct
	if ct != 0 {
		q = J
		r = e
		y = c
		s = p
		t = L
		u = N
		v = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	q = J
	r = e
	y = c
	s = p
	t = L
	u = N
	v = O
	goto g
v:
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cq {
		goto N
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cr
	if cr != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	J = aO
	K = aP
	L = aQ
	N = aR
	O = aS
	goto M
w:
	if h == 0 {
		J = ac
		K = g
		L = ad
		N = ae
		O = af
		goto M
	}
	I = h
	aO = ac
	aP = g
	aQ = ad
	aR = ae
	aS = af
	goto v
j:
	cp = 0
	ac = d
	ad = cp
	ae = ab
	af = cp
	goto w
O:
	co = 0
	ac = co
	ad = co
	ae = cm
	af = cn
	goto w
P:
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ci {
		goto Q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cj
	if cj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	dI = Fn5917(m)
	a = m.M
	if dI != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ch
	ck = m.G1
	if x != 0 {
		goto aC
	}
	cl = 21592
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ck + cl
	dJ = m.G35
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ck+44210, b+32)
	a = m.M
aB:
	cm = x
	cn = 0
	goto O
aE:
	aN = 0
	I = i
	aO = aN
	aP = k
	aQ = aK
	aR = aN
	aS = aN
	goto v
h:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto R
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	if h == 0 {
		goto x
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto x
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if g == 0 {
		goto y
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	dj = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[86])))
	dk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dk)+76))
	if bu == 0 {
		goto aF
	}
	dl = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, l, bt, c)
	a = m.M
	bv = dl
aG:
	bw = 0
	if bv < bw {
		bH = bw
		bI = c
		bJ = p
		goto S
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto T
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	dn = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[87])))
	do = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bA == 0 {
		goto aH
	}
	dp = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, l, bz)
	a = m.M
	w = dp
aI:
	if w != 0 {
		goto aJ
	}
	B = 352
	goto b
ar:
	bk = m.T0[D].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bk != 0 {
		Y = n
		d = bk
		goto at
	}
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto h
	}
	dg = m.G30
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = Fn5825(m, bl, dh)
	a = m.M
	if di != 0 {
		goto aK
	}
	bm = 0
	cm = bm
	cn = bm
	goto O
E:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bj + 1
	aE = aD
	goto F
as:
	if bg <= n {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e+16+n<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bi {
		aE = aC
		goto F
	}
	bj = bi
	aD = aC
	goto E
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aF:
	dm = m.Env.PyObject_SetAttr(m, l, bt, c)
	a = m.M
	bv = dm
	goto aG
S:
	bK = 0
	ag = bH
	ah = bK
	ai = bI
	aj = bJ
	ak = bK
	goto m
aH:
	dq = m.Env.PyObject_GetAttr(m, l, bz)
	a = m.M
	w = dq
	goto aI
aJ:
	bB = 0
	dr = m.Env.PyObject_DelItem(m, w, a4)
	a = m.M
	if !(bB <= dr) {
		bH = bB
		bI = w
		bJ = 352
		goto S
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto U
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	bE = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
		C = bE
		goto B
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF + 1
	C = bG
	goto B
J:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	i = b5
	k = b7
	goto i
av:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aL
	}
	ab = 0
	goto j
H:
	*(*int32)(unsafe.Add(a, uint32(aI))) = bX + 1
	F = bW
	G = aI
	goto I
aM:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bU {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bU + 1
aN:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741824 <= bV {
		F = aa
		G = aH
		goto I
	}
	bW = aa
	aI = aH
	bX = bV
	goto H
G:
	if E < 3 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dv = m.G1
	dw = m.G35
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, dv+102482, b)
	a = m.M
	ab = 0
	goto j
au:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bR == 2 {
		goto aM
	}
	E = bR
	goto G
aO:
	aG = 0
	if E < aG {
		ab = aG
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	bS = m.G1
	if E == 1 {
		goto aP
	}
	bT = 21592
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS + bT
	dz = m.G35
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, bS+44210, b+16)
	a = m.M
	ab = aG
	goto j
aP:
	bT = 102944
	goto aQ
aL:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto V
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	dC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(dC)+112))
	x = m.T0[aJ].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if x == 0 {
		ch = 0
		goto P
	}
	H = m.T0[aJ].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if H == 0 {
		ch = 1
		goto P
	}
	b2 = 0
	dD = m.T0[aJ].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	dE = Fn5914(m, dD, 2)
	a = m.M
	if !(b2 <= dE) {
		ac = b2
		ad = j
		ae = x
		af = H
		goto w
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b3 {
		i = x
		k = H
		goto i
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b4
	if b4 != 0 {
		i = x
		k = H
		goto i
	}
	b5 = x
	b6 = j
	b7 = H
	goto J
K:
	goto aE
az:
	dH = m.Env.PyList_Append(m, c, o)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cf {
		goto W
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	if cg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	aM = 0
	if dH == aM {
		n = Y
		g = k
		h = i
		goto s
	}
	I = i
	aO = o
	aP = k
	aQ = aK
	aR = aM
	aS = aM
	goto v
aC:
	cl = 102944
	goto aD
}
func Fn6040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cH, b, aQ, cI, U, aR, ap, aS, aq, aT, ar, cJ, cK, as, aU, at int32
	var aV, V, cL, cM, cN, au, cO, cP, aW, av, aw, aX, cQ, aY, aZ, ax int32
	var x, y, cR, cS, cT, cU, a0, q, a1, ay, a2, cV, cW, j, a3, a4 int32
	var a5, a6, cX, cY, G, a7, az, a8, a9, ba, bb, cZ, bc, c0, bd, c1 int32
	var c2, h, be, bf, bg, c3, c4, bh, bi, bj, bk, W, bl, c5, bm, c6 int32
	var X, Y, aA, Z, bn, aa, c, H, bo, r, e, f, c7, c8, bp, c9 int32
	var aB, bq, aC, br, aD, bs, aE, bt, bu, da, db, dc, bv, bw, ab, dd int32
	var de, I, bx, by, bz, bA, bB, d, bC, df, dg, bD, bE, ac, bF, dh int32
	var bG, aF, bH, bI, J, di, dj, dk, dl, bJ, bK, dm, dn, do, ad, bL int32
	var aG, bM, bN, aH, bO, K, L, bP, bQ, i, bR, bS, dp, aI, l, N int32
	var dq, dr, bT, bU, bV, bW, bX, n, g, bY, bZ, b0, b1, b2, b3, b4 int32
	var ds, dt, b5, b6, b7, b8, b9, ca, cb, cc, du, cd, ce, dv, dw, dx int32
	var aJ, ae, af, aK, cf, cg, z, o, A, B, ch, ci, ag, ah, ai, aj int32
	var aL, aM, aN, aO, aP, s, C, t, u, v, w, cj, ck, cl, cm, cn int32
	var co, O, P, Q, cp, cq, cr, D, E, F, cs, ct, cu, cv, cw, cx int32
	var p, k, ak, cy, cz, al, cA, cB, R, am, dy, dz, dA, an, cC, cD int32
	var ao, cE, cF, cG, S, T int32
	var dB int64
	_, _, _, _, _ = cN, dl, do, dx, dA
	cH = m.G0
	b = cH - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aQ = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cI
	dB = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dB
	if l3 == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto c
	}
	if U == 0 {
		goto v
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto w
	case 2:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V + 89537
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V + 21592
	cL = m.G15
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, V+102398, b+48)
	a = m.M
d:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ao == 0 {
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cE {
		goto l
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cF
	if cF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
l:
	cG = m.G1
	Fn5790(m, cG+89278, 568, cG+1713)
	a = m.M
	S = 0
	T = b
e:
	m.G0 = T + 128
	return S
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if an == 0 {
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cC {
		goto d
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cD
	if cD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am + 89537
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am + 21592
	dy = m.G15
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, am+102398, b+80)
	a = m.M
	goto c
V:
	R = x + 2
	goto b
W:
	R = x + 3
	goto b
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a1 + 1
X:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	j = m.Env.PyObject_VectorcallMethod(m, cW, b+104, int32(-2147483647), a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if j == 0 {
		goto Y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a5 + 1
Z:
	a6 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	G = m.Env.PyObject_VectorcallMethod(m, cY, b+104, int32(-2147483646), int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto m
	}
	az = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		a9 = az
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8
aa:
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if G != 0 {
		goto ab
	}
Y:
	bb = m.G1
	Fn5790(m, bb+89278, 569, bb+1713)
	a = m.M
	p = 0
	k = b
g:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+120))
	if ak == 0 {
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cy {
		goto n
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cz
	if cz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)+124))
	if al == 0 {
		S = p
		T = k
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cA {
		S = p
		T = k
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cB
	if cB != 0 {
		S = p
		T = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	S = p
	T = k
	goto e
y:
	aW = (2 - l2) & 3
	if aW == 0 {
		ax = l2
		goto ac
	}
	av = l2
	aw = b + 120 + l2<<2
	aX = aW
ad:
	cQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cQ == 0 {
		R = av
		goto b
	}
	aY = av + 1
	aZ = aX + -1
	if aZ != 0 {
		av = aY
		aw = aw + 4
		aX = aZ
		goto ad
	}
	ax = aY
ac:
	if uint32(l2+1) < 3 {
		goto f
	}
	x = ax
	y = b + 120 + ax<<2
ae:
	cR = *(*int32)(unsafe.Add(a, uint32(y)))
	if cR == 0 {
		R = x
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if cS != 0 {
		goto af
	}
	R = x + 1
	goto b
S:
	au = 0
	cO = m.G1
	cP = Fn5908(m, l3, aR, b+104, au, b+120, l2, U, cO+89537, au)
	a = m.M
	if cP < au {
		goto c
	}
	goto y
v:
	if l2 != 2 {
		goto U
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aU {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aU + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aV {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aV + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	goto f
w:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = 0
	cJ = m.G1
	cK = Fn5908(m, l3, aR, b+104, ar, b+120, l2, U, cJ+89537, ar)
	a = m.M
	if cK < ar {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto y
T:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	goto w
af:
	cT = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if cT == 0 {
		goto V
	}
	cU = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if cU == 0 {
		goto W
	}
	a0 = x + 4
	if a0 != 2 {
		x = a0
		y = y + 16
		goto ae
	}
	goto f
ab:
	cZ = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[86])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if bd == 0 {
		goto ak
	}
	c1 = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, ay, bc)
	a = m.M
	h = c1
al:
	if h != 0 {
		goto am
	}
	be = m.G1
	Fn5790(m, be+89278, 570, be+1713)
	a = m.M
	bf = 0
	cq = bf
	cr = bf
an:
	D = 0
	E = cq
	F = cr
z:
	cs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cs {
		goto A
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ct
	if ct != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if E == 0 {
		goto o
	}
	cu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cu {
		goto o
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cv
	if cv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if F == 0 {
		p = D
		k = b
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cw {
		p = D
		k = b
		goto g
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cx
	if cx != 0 {
		p = D
		k = b
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	p = D
	k = b
	goto g
ak:
	c2 = m.Env.PyObject_GetAttr(m, ay, bc)
	a = m.M
	h = c2
	goto al
am:
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c3 = m.G12
	if bg == c3 {
		goto ao
	}
	c4 = m.G29
	if bg != c4 {
		goto ap
	}
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if bh <= 1073741823 {
		goto aq
	}
	aa = 0
	c = h
	H = 0
p:
	bo = 0
	r = aa
	e = bo
	f = bo
ar:
	if H != 0 {
		goto as
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = m.G12
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c7 != c8 {
		goto at
	}
	if bp <= r {
		goto h
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(c9+r<<2)))
	bq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bq < 1073741824 {
		aD = aB
		bs = bq
		goto B
	}
	aE = aB
C:
	bB = r + 1
	d = aE
au:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	df = m.G29
	if bC == df {
		goto av
	}
	dg = m.G12
	if bC != dg {
		goto aw
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bD != 2 {
		J = bD
		goto D
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bF {
		bG = bE
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bF + 1
	dh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bG = dh
ax:
	aF = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bH <= 1073741823 {
		bN = ac
		aH = aF
		bO = bH
		goto E
	}
	K = ac
	L = aF
F:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		n = K
		g = L
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ == 0 {
		bV = d
		bW = K
		bX = L
		goto G
	}
	n = K
	g = L
i:
	if e == 0 {
		goto q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		goto q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if f == 0 {
		goto r
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto r
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	b2 = Fn5916(m, n, G)
	a = m.M
	if 0 <= b2 {
		goto ay
	}
	ag = 571
	ah = c
	ai = n
	aj = g
H:
	if ah != 0 {
		goto az
	}
	O = ag
	P = ai
	Q = aj
j:
	cp = m.G1
	Fn5790(m, cp+89278, O, cp+1713)
	a = m.M
	cq = P
	cr = Q
	goto an
k:
	cj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cj {
		goto I
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ck
	if ck != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	if t == 0 {
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if w == 0 {
		O = s
		P = u
		Q = v
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cn {
		O = s
		P = u
		Q = v
		goto j
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = co
	if co != 0 {
		O = s
		P = u
		Q = v
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	O = s
	P = u
	Q = v
	goto j
t:
	s = aL
	C = aM
	t = aN
	u = aO
	v = aP
	w = 0
	goto k
a:
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto J
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	ag = 570
	ah = z
	ai = A
	aj = B
	goto H
K:
	if 1073741823 < aA {
		aa = X
		c = Y
		H = Z
		goto p
	}
	bn = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		aa = X
		c = Y
		H = Z
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aa = X
	c = Y
	H = Z
	goto p
ap:
	bk = 0
	W = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if W != 0 {
		goto aA
	}
	bl = 0
	z = bl
	o = h
	A = bk
	B = bl
	goto a
aq:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	bj = 0
	X = bj
	Y = h
	aA = bi
	Z = bj
	goto K
aA:
	c5 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(c5)+112))
	if bm == 0 {
		z = W
		o = h
		A = bk
		B = 0
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	X = -1
	Y = W
	aA = c6
	Z = bm
	goto K
aB:
	aL = 570
	aM = c
	aN = aJ
	aO = e
	aP = f
	goto t
L:
	aK = 570
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cf {
		s = aK
		C = c
		t = ae
		u = e
		v = f
		w = af
		goto k
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	if cg != 0 {
		s = aK
		C = c
		t = ae
		u = e
		v = f
		w = af
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	s = aK
	C = c
	t = ae
	u = e
	v = f
	w = af
	goto k
M:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto N
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	du = Fn5917(m)
	a = m.M
	if du != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ca
	cd = m.G1
	if l != 0 {
		goto aD
	}
	ce = 21592
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cd + ce
	dv = m.G35
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, cd+44210, b+32)
	a = m.M
aC:
	aJ = 0
	if l == aJ {
		goto aB
	}
	ae = aJ
	af = 0
	goto L
aF:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b3 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b3 + 1
aG:
	b4 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	b5 = m.Env.PyObject_VectorcallMethod(m, dt, b+104, int32(-2147483646), int32(0))
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto O
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if b5 != 0 {
		goto aH
	}
	ag = 572
	ah = c
	ai = n
	aj = g
	goto H
h:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto P
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	dd = m.G31
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	I = Fn5785(m, de, b+108, -2147483647, ab)
	a = m.M
	if I == ab {
		goto u
	}
	bx = 0
	Fn5824(m, I, bx, bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < by {
		goto u
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bz
	if bz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	bA = m.G1
	Fn5790(m, bA+89278, 573, bA+1713)
	a = m.M
	D = ab
	E = e
	F = f
	goto z
as:
	bt = m.T0[H].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bt != 0 {
		bB = r
		d = bt
		goto au
	}
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto h
	}
	da = m.G30
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = Fn5825(m, bu, db)
	a = m.M
	if dc != 0 {
		goto aI
	}
	aL = 570
	aM = c
	aN = 0
	aO = e
	aP = f
	goto t
B:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bs + 1
	aE = aD
	goto C
at:
	if bp <= r {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+16+r<<2)))
	br = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < br {
		aE = aC
		goto C
	}
	aD = aC
	bs = br
	goto B
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
G:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	n = bW
	g = bX
	goto i
aw:
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i == 0 {
		z = c
		o = d
		A = e
		B = f
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	dp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(dp)+112))
	l = m.T0[aI].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if l != 0 {
		goto aJ
	}
	ca = 0
	goto M
E:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bO + 1
	K = bN
	L = aH
	goto F
aK:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bL {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bL + 1
aL:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741824 <= bM {
		K = ad
		L = aG
		goto F
	}
	bN = ad
	aH = aG
	bO = bM
	goto E
D:
	if J < 3 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	di = m.G1
	dj = m.G35
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, di+102482, b)
	a = m.M
	z = c
	o = d
	A = e
	B = f
	goto a
av:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bI == 2 {
		goto aK
	}
	J = bI
	goto D
aM:
	if J < 0 {
		z = c
		o = d
		A = e
		B = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	bJ = m.G1
	if J == 1 {
		goto aN
	}
	bK = 21592
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bJ + bK
	dm = m.G35
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, bJ+44210, b+16)
	a = m.M
	z = c
	o = d
	A = e
	B = f
	goto a
aN:
	bK = 102944
	goto aO
aJ:
	N = m.T0[aI].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if N == 0 {
		ca = 1
		goto M
	}
	dq = m.T0[aI].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	dr = Fn5914(m, dq, 2)
	a = m.M
	if !(0 <= dr) {
		ae = N
		af = i
		goto L
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		n = l
		g = N
		goto i
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU != 0 {
		n = l
		g = N
		goto i
	}
	bV = i
	bW = l
	bX = N
	goto G
ay:
	if b2 == 0 {
		r = bB
		e = n
		f = g
		goto ar
	}
	goto aF
aH:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	D = b5
	E = n
	F = g
	goto z
aD:
	ce = 102944
	goto aE
az:
	aL = ag
	aM = ah
	aN = 0
	aO = ai
	aP = aj
	goto t
}
func Fn6539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, b8, e, g, b9, ca, al, cb, cc, cd, ce, am, Q, cf, an, cg int32
	var ch, x, ao, ap, aq, ci, cj, ar, R, ck, as, cl, cm, p, cn, at int32
	var S, co, au, cp, cq, r, av, aw, ax, ay, az, aA, aB, K, cr, cs int32
	var E, aC, aD, aE, y, aF, aG, ct, cu, F, aH, aI, aJ, aK, aL, aM int32
	var cv, L, aN, aO, aP, z, aQ, cw, cx, aR, cy, cz, cA, f, cB, G int32
	var cC, cD, T, cE, cF, cG, aS, n, cH, cI, cJ, cK, cL, U, aT, aU int32
	var aV, cM, H, aW, aX, cN, aY, V, cO, aZ, cP, cQ, b, cR, a0, W int32
	var cS, a1, cT, cU, l, s, cV, a2, cW, a3, cX, cY, X, a4, cZ, c0 int32
	var c1, c2, Y, a5, A, a6, a7, a8, a9, ba, c, bb, c3, c4, bc, c5 int32
	var bd, be, c6, c7, c8, c9, bf, bg, da, db, bh, dc, bi, dd, bj, de int32
	var df, bk, dg, dh, bl, di, bm, bn, bo, dj, bp, bq, dk, dl, br, dm int32
	var bs, bt, dn, do, bu, bv, dp, bw, dq, bx, dr, by, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, dB, o, dC, N, O, Z, bz, k, bA, bB, dD int32
	var bC, aa, dE, bD, dF, dG, bE, ab, bF, bG, dH, bH, ac, dI, bI, dJ int32
	var dK, q, dL, bJ, ad, dM, bK, dN, dO, t, bL, bM, bN, bO, bP, bQ int32
	var bR, dP, I, ae, bS, dQ, bT, bU, bV, P, dR, dS, J, bW, bX, bY int32
	var af, ag, ah, ai, B, u, C, D, bZ, b0, h, i, j, b1, b2, v int32
	var w, b3, b4, d, dT, b5, dU, b6 int32
	var b7, aj, dV float64
	_ = dA
	ak = 0
	b8 = m.G0
	e = b8 - 32
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ak
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch b9 {
	case 0:
		goto M
	case 1:
		goto N
	default:
		b6 = ak
	}
O:
	m.G0 = e + 32
	return b6
s:
	dU = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b6 = dU
	goto O
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6414(m, l0)
	a = m.M
	goto s
a:
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dT == 0 {
		goto d
	}
	b5 = m.G1
	Fn6520(m)
	a = m.M
	Fn6403(m, b5+8534, d, b5+848)
	a = m.M
	goto d
g:
	if w == 0 {
		d = v
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		d = v
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b4
	if b4 != 0 {
		d = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d = v
	goto a
b:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		v = i
		w = j
		goto g
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b2
	if b2 != 0 {
		v = i
		w = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	v = i
	w = j
	goto g
e:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bZ {
		goto t
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b0
	if b0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if B == 0 {
		v = C
		w = D
		goto g
	}
	h = B
	i = C
	j = D
	goto b
l:
	B = ag
	u = ah
	C = ai
	D = 0
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cw = m.G9
	cx = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[94])))
	if aQ == cw {
		goto P
	}
	cy = m.G33
	if aQ != cy {
		goto Q
	}
P:
	cz = Fn6518(m, z, aR)
	a = m.M
	f = cz
R:
	if f != 0 {
		goto S
	}
	d = 109
	goto a
N:
	if l2 != 0 {
		goto T
	}
	d = 108
	goto a
M:
	ca = m.G5
	if l2 == ca {
		goto U
	}
	al = 104
	if l2 == 0 {
		d = al
		goto a
	}
	cb = m.G1
	cc = m.G15
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	m.Env.PyErr_SetString(m, cd, cb+56199)
	a = m.M
	d = al
	goto a
U:
	ce = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[92])))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	an = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if an == 0 {
		goto V
	}
	cg = m.T0[an].(func(*base.Module, int32, int32) int32)(m, Q, am)
	a = m.M
	x = cg
W:
	ao = 105
	if x == 0 {
		d = ao
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	ci = m.G5
	if x == ci {
		goto v
	}
	cj = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[92])))
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(R)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if as == 0 {
		goto X
	}
	cl = m.T0[as].(func(*base.Module, int32, int32) int32)(m, R, ar)
	a = m.M
	p = cl
Y:
	if p == 0 {
		d = ao
		goto a
	}
	cn = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[95])))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	co = *(*int32)(unsafe.Add(a, uint32(S)+4))
	au = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if au == 0 {
		goto Z
	}
	cp = m.T0[au].(func(*base.Module, int32, int32) int32)(m, S, at)
	a = m.M
	r = cp
aa:
	av = 105
	if r != 0 {
		goto ab
	}
	ag = 0
	ah = p
	ai = av
	goto l
V:
	ch = m.Env.PyObject_GetAttr(m, Q, am)
	a = m.M
	x = ch
	goto W
v:
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aF + 1
ac:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aG
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	F = m.Env.PyObject_VectorcallMethod(m, cu, e+20, int32(-2147483647), aG)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	aJ = 108
	if F == 0 {
		d = aJ
		goto a
	}
	aK = Fn6519(m, l0, F, e+28)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	if aK == 1 {
		goto ad
	}
	if aK != 0 {
		d = aJ
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	z = cv
	goto m
X:
	cm = m.Env.PyObject_GetAttr(m, R, ar)
	a = m.M
	p = cm
	goto Y
Z:
	cq = m.Env.PyObject_GetAttr(m, S, at)
	a = m.M
	r = cq
	goto aa
ab:
	aw = 0
	ax = Fn6529(m, p, r)
	a = m.M
	if ax < aw {
		B = r
		u = p
		C = av
		D = aw
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto z
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if ax == 0 {
		goto v
	}
	K = 106
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[96])))
	E = Fn6397(m, cs)
	a = m.M
	if E == 0 {
		d = K
		goto a
	}
	aC = 0
	Fn6436(m, E, aC, aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		d = K
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aE
	if aE != 0 {
		d = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	d = K
	goto a
ad:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto s
T:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aP {
		z = l2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aP + 1
	z = l2
	goto m
Q:
	cA = m.Env.PyObject_GetItem(m, z, aR)
	a = m.M
	f = cA
	goto R
S:
	cB = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[97])))
	cC = m.G5
	if G != cC {
		goto ae
	}
	cD = m.G5
	if f != cD {
		goto h
	}
	H = 1
i:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if H != 0 {
		goto af
	}
	I = 0
ag:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bS {
		bT = ae
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bS + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bT = dQ
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bT
	if I == 0 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bU {
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bV
	if bV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
ai:
	cM = m.Env.PyUnicode_Equal(m, f, G)
	a = m.M
	H = base.B2i32(cM != 0)
	goto i
h:
	aS = 109
	n = m.Env.PyObject_RichCompare(m, f, G, int32(2))
	a = m.M
	if n != 0 {
		goto aj
	}
	h = f
	i = aS
	j = 0
	goto b
ae:
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cE = m.G22
	if T == cE {
		goto h
	}
	cF = m.G25
	if T != cF {
		goto ak
	}
	if f != G {
		goto h
	}
	H = 1
	goto i
ak:
	cG = m.G11
	if T != cG {
		goto h
	}
	if f != G {
		goto ai
	}
	H = 1
	goto i
aj:
	cH = m.G23
	if n == cH {
		goto B
	}
	cI = m.G24
	if n == cI {
		goto B
	}
	cJ = m.G5
	if n != cJ {
		goto al
	}
B:
	cK = m.G23
	U = base.B2i32(n == cK)
am:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	aV = 0
	if aV <= U {
		H = U
		goto i
	}
	h = f
	i = aS
	j = aV
	goto b
al:
	cL = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	U = cL
	goto am
o:
	B = b
	u = l
	C = 110
	D = af
	goto e
an:
	P = 112
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[96])))
	J = Fn6397(m, dS)
	a = m.M
	if J == 0 {
		d = P
		goto a
	}
	bW = 0
	Fn6436(m, J, bW, bW)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bX {
		d = P
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bY
	if bY != 0 {
		d = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = P
	goto a
af:
	cN = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[98])))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if aZ == 0 {
		goto ao
	}
	cP = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, V, aY)
	a = m.M
	b = cP
ap:
	if b != 0 {
		goto aq
	}
	d = 110
	goto a
ao:
	cQ = m.Env.PyObject_GetAttr(m, V, aY)
	a = m.M
	b = cQ
	goto ap
aq:
	cR = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[99])))
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if a1 == 0 {
		goto ar
	}
	cT = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, W, a0)
	a = m.M
	l = cT
as:
	s = 110
	if l != 0 {
		goto at
	}
	h = b
	i = s
	j = 0
	goto b
ar:
	cU = m.Env.PyObject_GetAttr(m, W, a0)
	a = m.M
	l = cU
	goto as
at:
	cV = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[100])))
	cW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cW)+64))
	if a3 == 0 {
		goto au
	}
	cX = m.G1
	cY = m.Env.Py_EnterRecursiveCall(m, cX+10679)
	a = m.M
	if cY == 0 {
		goto av
	}
	B = b
	u = l
	C = 110
	D = 0
	goto e
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	a8 = m.Env.PyObject_Size(m, A)
	a = m.M
	if a8 != -1 {
		goto aw
	}
	h = b
	i = s
	j = A
	goto b
au:
	Y = 0
	a5 = m.Env.PyObject_Call(m, l, a2, Y)
	a = m.M
	if a5 == Y {
		af = Y
		goto o
	}
	A = a5
	goto D
av:
	X = 0
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, l, a2, X)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a4 != 0 {
		A = a4
		goto D
	}
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ != 0 {
		af = X
		goto o
	}
	c0 = m.G1
	c1 = m.G16
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	m.Env.PyErr_SetString(m, c2, c0+42561)
	a = m.M
	af = X
	goto o
aw:
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	c = m.Env.PyLong_FromSsize_t(m, a8)
	a = m.M
	if c == 0 {
		h = b
		i = s
		j = 0
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c3 = m.G22
	if bb != c3 {
		goto ax
	}
	c4 = m.G5
	if c == c4 {
		goto ay
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bc) {
		goto az
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = c5 * (1 - bc&3)
	if bd != 0 {
		goto aA
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	if be <= 1073741823 {
		goto aB
	}
	k = b
f:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto G
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	dD = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[98])))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dE)+76))
	if bD == 0 {
		goto aC
	}
	dF = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, aa, bC, k)
	a = m.M
	bE = dF
aD:
	ab = 0
	if ab <= bE {
		goto aE
	}
	ag = ab
	ah = k
	ai = 110
	goto l
H:
	if 1073741823 < Z {
		k = O
		goto f
	}
	bz = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	if bz != 0 {
		k = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	k = O
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	O = b
	Z = N
	goto H
c:
	if o == 0 {
		h = b
		i = s
		j = c
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)))
	O = o
	Z = dC
	goto H
ax:
	dg = m.G25
	if bb != dg {
		goto aF
	}
	dh = m.G5
	if c == dh {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(bl) {
		goto aG
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bm = di * (1 - bl&3)
	if bm != 0 {
		goto aH
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		o = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
	o = c
	goto c
ay:
	c8 = m.G5
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(c9)+48))
	if bf == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg == 0 {
		goto j
	}
	da = m.G42
	db = m.G5
	bh = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, b, db)
	a = m.M
	if da != bh {
		o = bh
		goto c
	}
	dc = m.G42
	bi = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < bi {
		goto j
	}
	dd = m.G42
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = bj
	if bj != 0 {
		goto j
	}
	de = m.G42
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
j:
	df = m.G1
	bk = m.G5
	Fn6537(m, b, bk, df+102312, 1)
	a = m.M
	h = b
	i = s
	j = bk
	goto b
r:
	dV = *(*float64)(unsafe.Add(a, uint32(b)+8))
	c7 = m.Env.PyFloat_FromDouble(m, base.F64_add(aj, dV))
	a = m.M
	o = c7
	goto c
aA:
	aj = base.F64_convert_i32_s(bd)
	goto r
az:
	b7 = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(b7, float64(-1)) != 0 {
		aj = b7
		goto r
	}
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		aj = float64(-1)
		goto r
	}
	h = b
	i = s
	j = c
	goto b
aB:
	N = be + 1
	goto p
aF:
	dB = m.Env.PyNumber_InPlaceAdd(m, b, c)
	a = m.M
	o = dB
	goto c
q:
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(do)+48))
	if bu == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv == 0 {
		goto k
	}
	dp = m.G42
	bw = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	if dp != bw {
		o = bw
		goto c
	}
	dq = m.G42
	bx = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < bx {
		goto k
	}
	dr = m.G42
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = by
	if by != 0 {
		goto k
	}
	ds = m.G42
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 15659
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = du
	dx = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 20
	dy = m.G15
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, dx+102789, e)
	a = m.M
	h = b
	i = s
	j = c
	goto b
I:
	dm = m.G25
	bs = *(*int32)(unsafe.Add(a, uint32(dm)+48))
	if bs == 0 {
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt == 0 {
		goto q
	}
	dn = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	o = dn
	goto c
aG:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dl&1 == 0 {
		goto I
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)))
	if br <= 1073741823 {
		goto aI
	}
	k = b
	goto f
aH:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bo) {
		goto I
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bp = dj * (1 - bo&3)
	if bp != 0 {
		goto aJ
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	if bq <= 1073741823 {
		goto aK
	}
	k = b
	goto f
aJ:
	dk = m.Env.PyLong_FromSsize_t(m, bp+bm)
	a = m.M
	o = dk
	goto c
aK:
	N = bq + 1
	goto p
aI:
	N = br + 1
	goto p
aC:
	dG = m.Env.PyObject_SetAttr(m, aa, bC, k)
	a = m.M
	bE = dG
	goto aD
aE:
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto J
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	dH = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[98])))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bI == 0 {
		goto aL
	}
	dJ = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, ac, bH)
	a = m.M
	q = dJ
aM:
	if q != 0 {
		goto aN
	}
	d = 111
	goto a
aL:
	dK = m.Env.PyObject_GetAttr(m, ac, bH)
	a = m.M
	q = dK
	goto aM
aN:
	dL = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[95])))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bK == 0 {
		goto aO
	}
	dN = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, ad, bJ)
	a = m.M
	t = dN
aP:
	bL = 111
	if t == 0 {
		ag = ab
		ah = q
		ai = bL
		goto l
	}
	bM = 0
	bN = Fn6529(m, q, t)
	a = m.M
	if bN < bM {
		B = bM
		u = q
		C = bL
		D = t
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto K
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bQ {
		goto L
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bR
	if bR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if bN != 0 {
		goto an
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	I = dP
	goto ag
aO:
	dO = m.Env.PyObject_GetAttr(m, ad, bJ)
	a = m.M
	t = dO
	goto aP
}
func Fn6844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, cn, b, aD, I, aE, ad, aF, ae, aG, af, aH, co, cp, ag, aI int32
	var ah, aJ, ai, aK, J, cq, cr, cs, ct, cu, aL, aM, aj, ak, cv, al int32
	var am, w, x, cw, cx, cy, cz, aN, cA, aO, aP, c, an, cB, aQ, cC int32
	var cD, d, aR, cE, aS, cF, aT, cG, cH, e, K, aU, cI, aV, cJ, aW int32
	var ao, cK, cL, ap, aX, cM, cN, cO, cP, aY, aZ, f, a0, a1, a2, cQ int32
	var cR, a3, L, cS, cT, a4, k, a5, a6, a7, cU, aq, cV, A, a8, a9 int32
	var cW, cX, cY, ba, g, cZ, c0, ar, as, bb, bc, bd, be, j, l, bf int32
	var bg, bh, c1, n, bi, bj, bk, bl, bm, bn, bo, bp, bq, c2, c3, y int32
	var br, bs, bt, c4, at, c5, B, bu, bv, c6, c7, c8, bw, bx, by, bz int32
	var h, c9, da, au, av, bA, bB, bC, bD, o, bE, z, bF, bG, db, p int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, C, D, bT, N int32
	var O, bU, P, bV, bW, bX, bY, bZ, b0, aw, ax, ay, az, aA, Q, R int32
	var S, T, U, b1, b2, E, F, V, q, b3, b4, b5, aB, r, s, t int32
	var b6, b7, u, v, b8, b9, i, W, ca, cb, X, cc, cd, Y, ce, cf int32
	var G, Z, dc, dd, de, aa, cg, ch, ab, ci, cj, ac, ck, cl, cm, H int32
	var df, dg int64
	_, _ = cs, de
	aC = 0
	cn = m.G0
	b = cn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aD = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dg
	if l3 == aC {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto d
	}
	if I == 0 {
		goto t
	}
	aE = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 53767
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 21592
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, J+102398, b)
	a = m.M
e:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ab == 0 {
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ci {
		goto i
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cj
	if cj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ac == 0 {
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ck {
		goto j
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cl
	if cl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	cm = m.G1
	Fn6706(m, cm+53717, 249, cm+1201)
	a = m.M
	H = 0
f:
	m.G0 = b + 96
	return H
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aa == 0 {
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cg {
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ch
	if ch != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 53767
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 21592
	dc = m.G15
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, Z+102398, b+32)
	a = m.M
	goto d
R:
	G = x + 2
	goto a
S:
	G = x + 3
	goto a
T:
	G = l2 + ak
	goto a
g:
	cA = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[103])))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cB = *(*int32)(unsafe.Add(a, uint32(an)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aQ == 0 {
		goto U
	}
	cC = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, an, aO)
	a = m.M
	d = cC
V:
	if d != 0 {
		goto W
	}
	aR = m.G1
	Fn6706(m, aR+53717, 250, aR+1201)
	a = m.M
	i = 0
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if W == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		goto k
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	if cb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if X == 0 {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cc {
		goto l
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cd
	if cd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y == 0 {
		H = i
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ce {
		H = i
		goto f
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cf
	if cf != 0 {
		H = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	H = i
	goto f
w:
	aL = 3
	aM = l2 & aL
	if aM == aL {
		am = l2
		goto X
	}
	aj = b + 80 + l2<<2
	ak = 0
Y:
	cv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cv == 0 {
		goto T
	}
	al = ak + 1
	if aM^al != 3 {
		aj = aj + 4
		ak = al
		goto Y
	}
	am = l2 + al
X:
	if uint32(l2) < 3 {
		goto g
	}
	w = b + 80 + am<<2
	x = am
Z:
	cw = *(*int32)(unsafe.Add(a, uint32(w)))
	if cw == 0 {
		G = x
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cx != 0 {
		goto aa
	}
	G = x + 1
	goto a
O:
	ct = m.G1
	cu = Fn6815(m, l3, aE, b+64, b+80, l2, I, ct+53767)
	a = m.M
	if cu < 0 {
		goto d
	}
	goto w
t:
	if l2 != 3 {
		goto Q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aJ + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aK {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	goto g
u:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aH + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	co = m.G1
	cp = Fn6815(m, l3, aE, b+64, b+80, l2, I, co+53767)
	a = m.M
	if cp < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto w
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	goto u
P:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	goto v
aa:
	cy = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cy == 0 {
		goto R
	}
	cz = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cz == 0 {
		goto S
	}
	aN = x + 4
	if aN != 3 {
		w = w + 16
		x = aN
		goto Z
	}
	goto g
U:
	cD = m.Env.PyObject_GetAttr(m, an, aO)
	a = m.M
	d = cD
	goto V
W:
	cE = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[104])))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if aT == 0 {
		goto ah
	}
	cG = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, d, aS)
	a = m.M
	e = cG
ai:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto aj
	}
	if 1073741823 < K {
		goto x
	}
	aU = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	cI = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[105])))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cJ)+64))
	if aW == 0 {
		goto ak
	}
	ao = 250
	cK = m.G1
	cL = m.Env.Py_EnterRecursiveCall(m, cK+10679)
	a = m.M
	if cL == 0 {
		goto al
	}
	N = ao
	O = 0
m:
	bU = 0
	P = e
	bV = bU
	bW = bU
	bX = N
	bY = O
am:
	bZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bZ {
		goto y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	aw = bV
	ax = bY
	ay = bW
	az = bX
	aA = 0
an:
	if aw == 0 {
		E = ax
		F = ay
		V = az
		q = aA
		goto n
	}
	Q = aw
	R = ax
	S = ay
	T = az
	U = aA
ao:
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b1 {
		E = R
		F = S
		V = T
		q = U
		goto n
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b2
	if b2 != 0 {
		E = R
		F = S
		V = T
		q = U
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	E = R
	F = S
	V = T
	q = U
n:
	if q == 0 {
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b3 {
		goto o
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b4
	if b4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	b5 = m.G1
	Fn6706(m, b5+53717, V, b5+1201)
	a = m.M
	aB = 0
	if E == aB {
		u = F
		v = aB
		goto p
	}
	r = E
	s = F
	t = aB
h:
	b6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b6 {
		u = s
		v = t
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b7
	if b7 != 0 {
		u = s
		v = t
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	u = s
	v = t
p:
	if u == 0 {
		i = v
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		i = v
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 != 0 {
		i = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	i = v
	goto b
ah:
	cH = m.Env.PyObject_GetAttr(m, d, aS)
	a = m.M
	e = cH
	goto ai
c:
	bT = m.G1
	Fn6706(m, bT+53717, C, bT+1201)
	a = m.M
	r = f
	s = D
	t = a2
	goto h
z:
	C = bS
	D = 0
	goto c
A:
	C = 254
	D = k
	goto c
q:
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	da = m.G28
	if c9 == da {
		goto ap
	}
	o = 0
	bE = b + 68
	z = h
	bF = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	bG = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = db
	p = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[107])))
	if p == 0 {
		bQ = o
		bR = z
		goto ar
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bH + 1
as:
	bI = m.Env.PyObject_Vectorcall(m, z, bE, bF, p)
	a = m.M
	if o == 0 {
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		goto r
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	bL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bL {
		goto B
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bM
	if bM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto C
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bO
	if bO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	if bI != 0 {
		r = f
		s = y
		t = bI
		goto h
	}
	bP = 0
	bQ = bP
	bR = bP
ar:
	aw = bQ
	ax = f
	ay = y
	az = 256
	aA = bR
	goto an
at:
	bz = 254
	if j == 0 {
		goto au
	}
	P = j
	bV = l
	bW = k
	bX = bz
	bY = f
	goto am
aj:
	if 1073741823 < K {
		goto D
	}
	bx = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	by = m.G1
	Fn6706(m, by+53717, 250, by+1201)
	a = m.M
	i = 0
	goto b
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	a2 = 0
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[108])))
	a3 = m.Env.PySequence_Contains(m, f, cR)
	a = m.M
	if a2 <= a3 {
		goto av
	}
	bS = 252
	goto z
ak:
	aY = 0
	aZ = m.Env.PyObject_Call(m, e, aV, aY)
	a = m.M
	if aZ != 0 {
		f = aZ
		goto E
	}
	N = 250
	O = aY
	goto m
al:
	ap = 0
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, e, aV, ap)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aX != 0 {
		f = aX
		goto E
	}
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM != 0 {
		N = ao
		O = ap
		goto m
	}
	cN = m.G1
	cO = m.G16
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	m.Env.PyErr_SetString(m, cP, cN+42561)
	a = m.M
	N = ao
	O = ap
	goto m
av:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3 != 1 {
		goto aw
	}
	if 1073741823 < L {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a4 = 0
	k = m.Env.PyObject_VectorcallMethod(m, cT, b+64, int32(-2147483646), a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if k != 0 {
		goto ay
	}
	C = 253
	D = a4
	goto c
aw:
	if 1073741823 < L {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	y = m.Env.PyObject_VectorcallMethod(m, c3, b+64, int32(-2147483646), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	if y != 0 {
		goto aA
	}
	bS = 255
	goto z
ay:
	a7 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[111])))
	aq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[112])))
	cV = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cU, aq, cV)
	a = m.M
	if A == 0 {
		goto aB
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		g = A
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a8 + 1
	g = A
I:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c0 = m.G28
	if cZ == c0 {
		goto aC
	}
	j = 0
	l = g
	bf = b + 68
	bg = -2147483647
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bh = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c1
	n = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[107])))
	if n == 0 {
		goto at
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bi + 1
aE:
	bj = m.Env.PyObject_Vectorcall(m, l, bf, bg, n)
	a = m.M
	if j == 0 {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bm {
		goto J
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	if bj == 0 {
		goto aF
	}
	r = f
	s = k
	t = bj
	goto h
aB:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto aG
	}
	cW = m.G17
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, a9, cX)
	a = m.M
	if cY == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	ba = Fn6749(m, aq)
	a = m.M
	if ba == 0 {
		goto A
	}
	g = ba
	goto I
aC:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bb {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bb + 1
aH:
	bc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bc {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bc + 1
aI:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto L
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	j = as
	l = ar
	bf = b + 64
	bg = 2
	goto aD
aF:
	bq = m.G1
	Fn6706(m, bq+53717, 254, bq+1201)
	a = m.M
	r = f
	s = k
	t = 0
	goto h
aA:
	bt = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[111])))
	at = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[113])))
	c5 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, c4, at, c5)
	a = m.M
	if B == 0 {
		goto aJ
	}
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		h = B
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bu + 1
	h = B
	goto q
aJ:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto M
	}
	c6 = m.G17
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bv, c7)
	a = m.M
	if c8 != 0 {
		goto aK
	}
	C = 256
	D = y
	goto c
M:
	bw = Fn6749(m, at)
	a = m.M
	if bw != 0 {
		h = bw
		goto q
	}
	C = 256
	D = y
	goto c
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
au:
	Q = l
	R = f
	S = k
	T = bz
	U = 0
	goto ao
ap:
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bA + 1
aL:
	bB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bB {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bB + 1
aM:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	o = av
	bE = b + 64
	z = au
	bF = 2
	goto aq
}
func Fn7988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, cq, b, ac, ad, ae, ay, af, az, ag, aA, ah, aB, ai, aC, cr int32
	var cs, aD, ct, D, aE, E, aF, cu, aG, cv, aH, F, aI, cw, aJ, cx int32
	var aK, G, cy, aj, cz, ak, H, aL, aM, I, aN, aO, aP, J, aQ, al int32
	var am, an, ao, aR, ap, aS, cA, K, aT, aq, cB, aU, cC, aV, ar, cD int32
	var aW, cE, aX, t, cF, aY, aZ, cG, cH, cI, u, v, w, h, cJ, cK int32
	var cL, L, a0, p, a1, a2, N, as, cM, cN, cO, a3, a4, cP, cQ, c int32
	var a5, a6, a7, a8, cR, i, a9, cS, cT, O, ba, bb, bc, bd, be, bf int32
	var at, bg, bh, bi, cU, au, cV, x, bj, bk, cW, cX, cY, bl, d, cZ int32
	var c0, bm, bn, j, c1, c2, av, aw, bo, bp, bq, br, q, k, bs, bt int32
	var bu, c3, l, bv, f, bw, bx, by, bz, bA, bB, bC, bD, ax, bE, bF int32
	var bG, y, z, A, B, bH, bI, bJ, bK, c4, bL, c5, bM, c6, c7, e int32
	var c8, c9, da, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var n, o, P, Q, b0, b1, g, b2, r, R, b3, b4, S, b5, b6, T int32
	var b7, b8, U, b9, ca, V, cb, cc, cd, W, db, dc, dd, X, ce, cf int32
	var Y, cg, ch, Z, ci, cj, aa, ck, cl, ab, cm, cn, co, C int32
	var cp, de, df, dg int64
	_, _, _ = cF, cI, dd
	s = 0
	cq = m.G0
	b = cq - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cp
	ac = m.G1
	de = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = de
	df = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dg
	if l3 == s {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto f
	}
	if ad == 0 {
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
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21592
	cF = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto U
	}
	aY = t + 4913
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 2 {
		goto W
	}
	aZ = 5
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	cG = m.G15
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, t+102398, b)
	a = m.M
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Y == 0 {
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cg {
		goto g
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ch
	if ch != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z == 0 {
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ci {
		goto h
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cj
	if cj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
h:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa == 0 {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ck {
		goto i
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cl
	if cl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ab == 0 {
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cm {
		goto j
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cn
	if cn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	co = m.G1
	Fn7741(m, co+76754, 210, co+1683)
	a = m.M
	C = 0
e:
	m.G0 = b + 128
	return C
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if X == 0 {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ce {
		goto d
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cf
	if cf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 21592
	db = m.G15
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, W+102398, b+32)
	a = m.M
	goto f
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto Y
	}
	cJ = m.G1
	cK = m.G6
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	m.Env.PyErr_SetString(m, cL, cJ+42410)
	a = m.M
	g = 217
a:
	b2 = m.G1
	Fn7741(m, b2+76754, g, b2+1683)
	a = m.M
	r = 0
x:
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if R == 0 {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b3 {
		goto k
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b4
	if b4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if S == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b5 {
		goto l
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b6
	if b6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if T == 0 {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b7 {
		goto m
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b8
	if b8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U == 0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		goto n
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ca
	if ca != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if V == 0 {
		C = r
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		C = r
		goto e
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cc
	if cc != 0 {
		C = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	C = r
	goto e
q:
	ak = 0
	switch l2 + -2 {
	case 0:
		al = ak
		am = s
		an = ak
		goto y
	case 1:
		aO = s
		aP = ak
		goto z
	case 2:
		aM = s
		goto A
	case 3:
		goto Z
	default:
		goto T
	}
r:
	cr = m.G1
	cs = Fn7951(m, l3, l1+l2<<2, b+64, b+96, l2, ad, cr+78734)
	a = m.M
	if cs < 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD != 0 {
		E = aD
		goto aa
	}
	ct = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[117])))
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aE + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	E = D
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aF != 0 {
		F = aF
		goto ac
	}
	cu = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aG {
		goto ad
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aG + 1
ad:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	F = aH
ac:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aI != 0 {
		G = aI
		goto ae
	}
	cw = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aJ {
		goto af
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aJ + 1
af:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	G = aK
ae:
	if 1 < uint32(l2) {
		u = F
		v = G
		w = E
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cy == 0 {
		cd = l2
		goto w
	}
	aj = l2 + 1
	if aj == 2 {
		u = F
		v = G
		w = E
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b+96+aj<<2)))
	if cz == 0 {
		cd = aj
		goto w
	}
	u = F
	v = G
	w = E
	goto b
s:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aC + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	goto r
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aB + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	goto s
u:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aA {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aA + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	goto t
v:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < az {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = az + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	goto u
S:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ay {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ay + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	goto v
y:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	if an != 0 {
		aq = an
		goto an
	}
	cA = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[117])))
	aT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	aq = K
an:
	if al != 0 {
		ar = al
		goto ap
	}
	cB = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aU {
		goto aq
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aU + 1
aq:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	ar = aV
ap:
	if am != 0 {
		u = ar
		v = am
		w = aq
		goto b
	}
	cD = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aW {
		goto ar
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aW + 1
ar:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aX
	u = ar
	v = aX
	w = aq
	goto b
z:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aQ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aQ + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	al = aP
	am = aO
	an = J
	goto y
A:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aN {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aN + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	aO = aM
	aP = I
	goto z
Z:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aL {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aL + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	aM = H
	goto A
U:
	aY = t + 5666
	goto V
W:
	aZ = 2
	goto X
Y:
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a0 + 1
av:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	a1 = b + 68
	a2 = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[118])))
	as = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[119])))
	if as != cM {
		goto aw
	}
	a3 = 24
ax:
	a4 = *(*int32)(unsafe.Add(a, uint32(N+a3)))
	if a4 == 0 {
		goto B
	}
	cP = m.T0[a4].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, a1, -2147483646, 0)
	a = m.M
	c = cP
ay:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	if c != 0 {
		goto az
	}
	g = 217
	goto a
B:
	cQ = m.Env.PyObject_VectorcallDict(m, N, a1, int32(-2147483646), int32(0))
	a = m.M
	c = cQ
	goto ay
aw:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(as)+85)))
	if cN&8 == 0 {
		goto B
	}
	cO = *(*int32)(unsafe.Add(a, uint32(as)+28))
	a3 = cO
	goto ax
az:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	a8 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cR
	i = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[121])))
	if i == 0 {
		at = c
		goto aB
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a9 + 1
aC:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[122])))
	O = m.Env.PyObject_VectorcallMethod(m, cT, b+64, int32(-2147483647), i)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if O != 0 {
		goto aD
	}
	at = 0
aB:
	y = 0
	z = at
	A = 217
	B = at
aE:
	if z == 0 {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bH {
		goto o
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bI
	if bI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	if B == 0 {
		n = y
		o = A
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		n = y
		o = A
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bK
	if bK == 0 {
		bX = y
		bY = A
		bZ = B
		goto G
	}
	n = y
	o = A
c:
	if n == 0 {
		g = o
		goto a
	}
	P = n
	Q = o
aF:
	b0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b0 {
		g = Q
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b1
	if b1 != 0 {
		g = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	g = Q
	goto a
G:
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	n = bX
	o = bY
	goto c
aG:
	c4 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[123])))
	c5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bM == 0 {
		goto aH
	}
	c6 = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, L, bL)
	a = m.M
	e = c6
aI:
	if e == 0 {
		goto H
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[124])))
	da = m.Env.PyObject_SetItem(m, e, c9, f)
	a = m.M
	if da < 0 {
		goto H
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bN {
		goto I
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	if bO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto J
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
		r = bR
		goto x
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	r = bT
	goto x
aD:
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bg {
		goto K
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bh
	if bh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
K:
	bi = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[125])))
	au = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[126])))
	cV = *(*int32)(unsafe.Add(a, uint32(au)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cU, au, cV)
	a = m.M
	if x == 0 {
		goto aJ
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bj {
		d = x
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bj + 1
	d = x
L:
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c0 = m.G11
	if cZ != c0 {
		goto aK
	}
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		j = p
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bm + 1
	j = p
M:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c2 = m.G28
	if c1 == c2 {
		goto aL
	}
	q = d
	k = 0
	bs = -2147483647
	bt = b + 68
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	bu = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c3
	l = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[128])))
	if l != 0 {
		goto aN
	}
	bE = q
	bF = j
	bG = k
aO:
	y = bE
	z = bF
	A = 218
	B = bG
	goto aE
aJ:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto N
	}
	cW = m.G17
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, bk, cX)
	a = m.M
	if cY != 0 {
		goto aP
	}
	g = 218
	goto a
N:
	bl = Fn7748(m, au)
	a = m.M
	if bl != 0 {
		d = bl
		goto L
	}
	g = 218
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aK:
	bn = m.Env.PyObject_Str(m, p)
	a = m.M
	if bn == 0 {
		P = d
		Q = 218
		goto aF
	}
	j = bn
	goto M
aL:
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bo {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bo + 1
aQ:
	bp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bp {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bp + 1
aR:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto O
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	q = av
	k = aw
	bs = 2
	bt = b + 64
	goto aM
aN:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bv + 1
aS:
	f = m.Env.PyObject_Vectorcall(m, q, bt, bs, l)
	a = m.M
	if k == 0 {
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto p
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto P
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bA {
		goto Q
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	if bB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto R
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	if f != 0 {
		goto aG
	}
	ax = 0
	bE = ax
	bF = ax
	bG = ax
	goto aO
aH:
	c7 = m.Env.PyObject_GetAttr(m, L, bL)
	a = m.M
	e = c7
	goto aI
H:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		n = e
		o = 218
		goto c
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	bW = 218
	if bV != 0 {
		n = e
		o = bW
		goto c
	}
	bX = e
	bY = bW
	bZ = f
	goto G
}
func Fn9414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cb, e, Y, ax, cc, Z, ay, az, cd, aA, ce, cf, S, aB, aC, cg int32
	var ch, aD, ci, F, c, aa, aE, d, aF, aG, aH, aI, aJ, cj, ab, ck int32
	var G, aK, aL, cl, cm, cn, aM, f, co, aN, cp, aO, cq, cr, r, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, cs, ac, ct, H, aY, aZ, cu, cv int32
	var cw, a0, g, cx, a1, cy, a2, cz, cA, h, a3, a4, a5, a6, cB, cC int32
	var ad, ae, a7, a8, a9, ba, bb, I, z, bc, T, bd, be, bf, bg, bh int32
	var bi, b, cD, cE, cF, af, cG, cH, cI, cJ, J, bj, cK, U, bk, cL int32
	var bl, bm, bn, cM, bo, cN, bp, cO, bq, br, cP, ag, cQ, cR, cS, cT int32
	var K, bs, cU, V, bt, cV, bu, bv, bw, cW, bx, cX, by, cY, bz, bA int32
	var bB, ah, L, N, bC, cZ, c0, i, ai, A, bD, c1, bE, c2, aj, c3 int32
	var O, bF, c4, bG, bH, c5, c6, c7, c8, c9, ak, da, P, al, bI, db int32
	var dc, bJ, dd, am, de, Q, bK, df, dg, bL, bM, dh, di, dj, dk, dl int32
	var an, dm, W, ao, dn, ap, bN, X, aq, bO, do, ar, bP, dp, as, bQ int32
	var dq, bR, bS, bT, bU, at, j, k, l, n, bV, s, t, u, v, w int32
	var x, bW, bX, bY, bZ, b0, b1, b2, b3, o, p, q, b4, au, av, aw int32
	var B, C, D, b5, b6, y, E, b7, b8, b9, ca, R int32
	cb = m.G0
	e = cb - 16
	m.G0 = e
	if l2 == 0 {
		goto s
	}
	Y = 0
	ax = m.Env.PyDict_Size(m, l2)
	a = m.M
	if ax < Y {
		R = Y
		goto c
	}
	if ax == 0 {
		goto s
	}
	cc = m.G1
	Fn9415(m, cc+55063, l2)
	a = m.M
	R = Y
c:
	m.G0 = e + 16
	return R
s:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < Z {
		az = Z
		goto N
	}
	ay = Z + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	az = ay
N:
	cd = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < aA {
		S = az
		goto O
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = aA + 1
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = cf
O:
	if 1073741823 < S {
		aC = S
		goto P
	}
	aB = S + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aB
	aC = aB
P:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = m.G5
	if 1 <= cg {
		goto Q
	}
	i = 0
	ai = aC
	A = ch
R:
	if 1073741823 < ai {
		goto t
	}
	bD = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bD
	if bD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
t:
	c1 = m.G5
	if A != c1 {
		goto S
	}
	bE = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[129])))
	aj = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[130])))
	c3 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, c2, aj, c3)
	a = m.M
	if O == 0 {
		goto T
	}
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if bF < 1073741824 {
		goto U
	}
	c4 = m.G5
	if O != c4 {
		goto f
	}
g:
	aq = m.G11
	bO = *(*int32)(unsafe.Add(a, uint32(aq)))
	do = m.G5
	if bO < 1073741824 {
		as = aq
		bQ = bO
		goto u
	}
	B = i
	C = aq
	D = do
h:
	b5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b5 {
		y = B
		E = C
		goto i
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b6
	if b6 != 0 {
		y = B
		E = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	y = B
	E = C
i:
	if y == 0 {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		goto j
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b8
	if b8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < b9 {
		R = E
		goto c
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ca
	if ca != 0 {
		R = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	R = E
	goto c
v:
	if aw == 0 {
		y = au
		E = av
		goto i
	}
	B = au
	C = av
	D = aw
	goto h
a:
	b4 = m.G1
	Fn9284(m, b4+55054, q, b4+2460)
	a = m.M
	au = o
	av = 0
	aw = p
	goto v
d:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
w:
	if t == 0 {
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bY {
		goto k
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bZ
	if bZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if v == 0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if x == 0 {
		o = s
		p = u
		q = w
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b2 {
		o = s
		p = u
		q = w
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b3
	if b3 != 0 {
		o = s
		p = u
		q = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = s
	p = u
	q = w
	goto a
b:
	bV = 0
	s = j
	t = k
	u = l
	v = bV
	w = n
	x = bV
	goto d
m:
	j = d
	k = 0
	l = c
	n = at
	goto b
x:
	at = 94
	goto m
y:
	at = 95
	goto m
z:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	j = b
	k = 0
	l = bT
	n = bU
	goto b
Q:
	aD = 0
	ci = m.G5
	F = aD
	c = ci
	aa = l1 + 16
	aE = aD
V:
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
W:
	if F == 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	aI = m.G5
	if d == aI {
		L = aI
		N = c
		goto e
	}
	aJ = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[129])))
	ab = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[131])))
	ck = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cj, ab, ck)
	a = m.M
	if G == 0 {
		goto X
	}
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		f = G
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aK + 1
	f = G
A:
	co = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[132])))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aO == 0 {
		goto Y
	}
	cq = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, f, aN)
	a = m.M
	r = cq
Z:
	aP = 94
	if r != 0 {
		goto aa
	}
	aQ = 0
	s = d
	t = f
	u = c
	v = aQ
	w = aP
	x = aQ
	goto d
ab:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = L
	ai = c0
	A = N
	goto R
e:
	bC = aE + 1
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bC < cZ {
		F = L
		c = N
		aa = aa + 4
		aE = bC
		goto V
	}
	goto ab
X:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto ac
	}
	cl = m.G17
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, aL, cm)
	a = m.M
	if cn == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aM = Fn9297(m, ab)
	a = m.M
	if aM == 0 {
		goto x
	}
	f = aM
	goto A
Y:
	cr = m.Env.PyObject_GetAttr(m, f, aN)
	a = m.M
	r = cr
	goto Z
aa:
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
	aT = m.Env.PyObject_IsInstance(m, d, r)
	a = m.M
	if aT == -1 {
		aU = 0
		s = d
		t = aU
		u = c
		v = r
		w = aP
		x = aU
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto C
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	if aW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	if aT != 0 {
		goto ad
	}
	b = d
o:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+87)))
	if cE&8 == 0 {
		goto ae
	}
	cF = m.G11
	if c != cF {
		goto af
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cH
	cI = m.G15
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	J = Fn9278(m, cJ, e+12, -2147483647)
	a = m.M
	bj = 99
	cK = m.G11
	if J == af {
		j = b
		k = af
		l = cK
		n = bj
		goto b
	}
	U = 0
	Fn9328(m, J, U, U)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	cL = m.G11
	if 1073741823 < bk {
		j = b
		k = U
		l = cL
		n = bj
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bl
	bm = 99
	bn = m.G11
	if bl != 0 {
		j = b
		k = U
		l = bn
		n = bm
		goto b
	}
	bS = J
	bT = bn
	bU = bm
	goto z
ad:
	aX = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[129])))
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[131])))
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cs, ac, ct)
	a = m.M
	if H == 0 {
		goto ag
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		g = H
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aY + 1
	g = H
D:
	cx = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[134])))
	cy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if a2 == 0 {
		goto ah
	}
	cz = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, g, a1)
	a = m.M
	h = cz
ai:
	a3 = 95
	if h != 0 {
		goto aj
	}
	a4 = 0
	s = d
	t = a4
	u = c
	v = a4
	w = a3
	x = g
	goto d
ag:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto ak
	}
	cu = m.G17
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, aZ, cv)
	a = m.M
	if cw == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	a0 = Fn9297(m, ac)
	a = m.M
	if a0 == 0 {
		goto y
	}
	g = a0
	goto D
ah:
	cA = m.Env.PyObject_GetAttr(m, g, a1)
	a = m.M
	h = cA
	goto ai
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	cB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cC = m.G28
	if cB == cC {
		goto al
	}
	bb = -2147483647
	I = h
	z = 0
	bc = e + 12
am:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	T = Fn9278(m, I, bc, bb)
	a = m.M
	if z == 0 {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		goto p
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	if T == 0 {
		at = a3
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		b = T
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi != 0 {
		b = T
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = T
	goto o
al:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a7 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a7 + 1
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a8 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a8 + 1
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	bb = 2
	I = ad
	z = ae
	bc = e + 8
	goto am
q:
	L = b
	N = ah
	goto e
H:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ah = bB
	goto q
ae:
	cP = m.G10
	if c != cP {
		goto ap
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cR
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	K = Fn9278(m, cT, e+12, -2147483647)
	a = m.M
	bs = 104
	cU = m.G10
	if K == ag {
		j = b
		k = ag
		l = cU
		n = bs
		goto b
	}
	V = 0
	Fn9328(m, K, V, V)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	cV = m.G10
	if 1073741823 < bt {
		j = b
		k = V
		l = cV
		n = bs
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	bv = 104
	bw = m.G10
	if bu == 0 {
		bS = K
		bT = bw
		bU = bv
		goto z
	}
	j = b
	k = V
	l = bw
	n = bv
	goto b
af:
	cM = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < bo {
		goto aq
	}
	cN = m.G10
	*(*int32)(unsafe.Add(a, uint32(cN))) = bo + 1
aq:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	cO = m.G10
	if !(bp <= 1073741823) {
		L = b
		N = cO
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	br = m.G10
	if bq == 0 {
		bB = br
		goto H
	}
	ah = br
	goto q
ap:
	cW = m.G11
	bx = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < bx {
		goto ar
	}
	cX = m.G11
	*(*int32)(unsafe.Add(a, uint32(cX))) = bx + 1
ar:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	cY = m.G11
	if !(by <= 1073741823) {
		L = b
		N = cY
		goto e
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	bA = m.G11
	if bz != 0 {
		ah = bA
		goto q
	}
	bB = bA
	goto H
S:
	bR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bR {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bR + 1
as:
	au = i
	av = A
	aw = A
	goto v
u:
	*(*int32)(unsafe.Add(a, uint32(as))) = bQ + 1
	dq = m.G5
	B = i
	C = as
	D = dq
	goto h
at:
	ar = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(ar)))
	dp = m.G5
	if 1073741824 <= bP {
		B = i
		C = ar
		D = dp
		goto h
	}
	as = ar
	bQ = bP
	goto u
f:
	bJ = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[129])))
	am = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[130])))
	de = *(*int32)(unsafe.Add(a, uint32(am)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dd, am, de)
	a = m.M
	if Q == 0 {
		goto au
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bK < 1073741824 {
		goto av
	}
	df = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+84))
	X = dg
r:
	if X&268435456 == 0 {
		goto at
	}
	goto g
I:
	if 1073741823 < al {
		goto J
	}
	bI = al + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	db = m.G5
	if P != db {
		goto f
	}
	goto g
T:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto K
	}
	c5 = m.G17
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.G5
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bH, c6)
	a = m.M
	if c8 != 0 {
		goto aw
	}
	o = i
	p = c7
	q = 108
	goto a
U:
	bG = bF + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = bG
	P = O
	al = bG
	goto I
K:
	c9 = m.G5
	ak = Fn9297(m, aj)
	a = m.M
	if ak != 0 {
		goto ax
	}
	o = i
	p = c9
	q = 108
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ax:
	da = *(*int32)(unsafe.Add(a, uint32(ak)))
	P = ak
	al = da
	goto I
J:
	dc = m.G5
	if P == dc {
		goto g
	}
	goto f
L:
	dn = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(dn)+84))
	if 1073741823 < ao {
		X = ap
		goto r
	}
	bN = ao + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bN
	if bN != 0 {
		X = ap
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	X = ap
	goto r
au:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto M
	}
	dh = m.G17
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.G5
	dk = m.Env.PyErr_GivenExceptionMatches(m, bM, di)
	a = m.M
	if dk != 0 {
		goto ay
	}
	o = i
	p = dj
	q = 108
	goto a
av:
	bL = bK + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	W = Q
	ao = bL
	goto L
M:
	dl = m.G5
	an = Fn9297(m, am)
	a = m.M
	if an != 0 {
		goto az
	}
	o = i
	p = dl
	q = 108
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
az:
	dm = *(*int32)(unsafe.Add(a, uint32(an)))
	W = an
	ao = dm
	goto L
}
func Fn9893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b0, b, b1, R, S, ae, T, b2, b3, n, D, b4, b5, b6, E int32
	var af, f, U, b7, ag, b8, ah, b9, F, ca, cb, cc, ai, aj, cd, j int32
	var ce, ak, al, o, cf, am, an, ao, c, cg, ap, aq, p, ar, as, at int32
	var G, ch, q, au, ci, H, V, av, aw, ax, ay, A, u, az, aA, aB int32
	var B, aC, aD, aE, aF, aG, aH, aI, aJ, aK, I, cj, W, r, ck, aL int32
	var X, aM, Y, aN, cl, s, d, e, cm, aO, cn, aP, co, cp, cq, cr int32
	var aQ, cs, aR, ct, aS, cu, cv, g, aT, aU, aV, cw, cx, J, aW, Z int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, cy, ba, cz int32
	var bb, cA, cB, cC, bc, cD, cE, cF, cG, v, bd, be, bf, bg, cH, cI int32
	var aa, bh, bi, cJ, cK, ab, bj, w, k, x, y, cL, bk, cM, cN, cO int32
	var bl, cP, cQ, cR, cS, h, bm, bn, bo, bp, cT, cU, cV, cW, cX, ac int32
	var bq, br, cY, K, t, bs, L, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, N, bG, bH, bI, bJ, bK, bL, bM, i, O, bN, bO int32
	var l, P, bP, bQ, bR, bS, bT, bU, bV, bW, z, Q, bX, bY, bZ, C int32
	var cZ int64
	_, _ = b6, cc
	ad = 0
	b0 = m.G0
	b = b0 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	b1 = m.G1
	cZ = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cZ
	if l3 == ad {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 9616
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 102944
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, F+102398, b)
	a = m.M
b:
	bZ = m.G1
	Fn9710(m, bZ+9600, 625, bZ+2355)
	a = m.M
	C = 0
d:
	m.G0 = b + 80
	return C
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	if j != 0 {
		goto U
	}
	l = 0
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		goto f
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ
	if bQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	if l == 0 {
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	bT = m.G1
	Fn9710(m, bT+9600, 632, bT+2355)
	a = m.M
	z = 0
A:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q == 0 {
		C = z
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bX {
		C = z
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY
	if bY != 0 {
		C = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	C = z
	goto d
V:
	cd = m.Env.PyObject_GetAttr(m, f, ag)
	a = m.M
	j = cd
	goto z
W:
	if n == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
h:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	b7 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[136])))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if ah == U {
		goto V
	}
	b9 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, f, ag)
	a = m.M
	j = b9
	goto z
x:
	if l2 != 1 {
		goto T
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	f = E
	goto h
y:
	T = 0
	b2 = m.G1
	b3 = Fn9802(m, l3, l1+l2<<2, b+56, T, b+52, l2, R, b2+9616, T)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b3 < T {
		goto W
	}
	if l2 != 0 {
		f = n
		goto h
	}
	if n != 0 {
		f = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 9616
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 102944
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, D+102398, b+32)
	a = m.M
	goto b
S:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	goto y
c:
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		z = bU
		goto A
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	z = bW
	goto A
U:
	ce = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[137])))
	o = m.Env.X_PyType_Lookup(m, ak, al)
	a = m.M
	if o == 0 {
		goto Z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	am = *(*int32)(unsafe.Add(a, uint32(cf)+136))
	if am != 0 {
		goto aa
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		c = o
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
	c = o
B:
	cg = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[138])))
	p = m.Env.X_PyType_Lookup(m, ap, aq)
	a = m.M
	if p == 0 {
		goto ab
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+136))
	if as != 0 {
		goto ac
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = at + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	q = p
	au = ar
ae:
	ci = m.G28
	if au == ci {
		goto af
	}
	A = q
	u = 0
	az = b + 60
	aA = -2147483648
ag:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	B = Fn9722(m, A, az, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if u == aB {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto C
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	if B == aG {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aH {
		goto D
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aI
	if aI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto E
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(I)+92))
	W = cj
ah:
	r = *(*int32)(unsafe.Add(a, uint32(W)))
	if r == 0 {
		goto ai
	}
	ck = m.G5
	if r != ck {
		goto aj
	}
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aL != 0 {
		W = aL
		goto ah
	}
	X = 0
	s = X
	d = X
	e = X
ak:
	cm = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[139])))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aP == 0 {
		goto al
	}
	co = m.G23
	cp = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, f, aO, co)
	a = m.M
	aQ = cp
am:
	if 0 <= aQ {
		goto an
	}
	ab = 633
F:
	bj = m.G1
	Fn9710(m, bj+9600, ab, bj+2355)
	a = m.M
	Fn9711(m, I, b+76, b+68, b+72)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	y = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if y == 0 {
		t = k
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cL)+64))
	if bk != 0 {
		goto ao
	}
	cM = m.Env.PyObject_Call(m, c, y, int32(0))
	a = m.M
	h = cM
G:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	if h == 0 {
		t = k
		goto k
	}
	cT = m.G23
	if h == cT {
		goto J
	}
	cU = m.G24
	if h == cU {
		goto J
	}
	cV = m.G5
	if h != cV {
		goto ap
	}
J:
	cW = m.G23
	ac = base.B2i32(h == cW)
aq:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	if ac < 0 {
		t = k
		goto k
	}
	if ac != 0 {
		goto ar
	}
	cY = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9800(m, cY, w, k, x)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	t = K
k:
	bs = *(*int32)(unsafe.Add(a, uint32(I)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = s
	if L == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bt {
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bu
	if bu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	if e == 0 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		i = t
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		i = t
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by != 0 {
		i = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = t
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		l = i
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		l = i
		goto e
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bO
	if bO != 0 {
		l = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	l = i
	goto e
L:
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	goto c
n:
	i = 0
	goto a
Z:
	cJ = m.G4
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	m.Env.PyErr_SetObject(m, cK, al)
	a = m.M
	goto n
aa:
	ao = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, o, j, ak)
	a = m.M
	if ao == 0 {
		goto n
	}
	c = ao
	goto B
j:
	aa = 0
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		i = aa
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		i = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = aa
	goto a
ab:
	cH = m.G4
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	m.Env.PyErr_SetObject(m, cI, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto j
ac:
	G = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, p, j, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	if G == 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(G)+4))
	q = G
	au = ch
	goto ae
af:
	H = *(*int32)(unsafe.Add(a, uint32(q)+8))
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = av + 1
as:
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aw {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aw + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto M
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	A = H
	u = V
	az = b + 56
	aA = 1
	goto ag
aj:
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aM + 1
au:
	Y = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
av:
	cl = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	s = r
	d = cl
	e = Y
	goto ak
al:
	cq = m.G23
	cr = m.Env.PyObject_SetAttr(m, f, aO, cq)
	a = m.M
	aQ = cr
	goto am
an:
	cs = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[136])))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aS == 0 {
		goto aw
	}
	cu = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, f, aR)
	a = m.M
	g = cu
ax:
	aT = 634
	if g == 0 {
		ab = aT
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aU + 1
ay:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	J = m.Env.PyObject_VectorcallMethod(m, cx, b+56, int32(-2147483647), aV)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if aW < 1073741824 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
o:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	if J == a0 {
		ab = aT
		goto F
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		goto N
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	if a2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a3
	if e == a3 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if s == 0 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto q
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto r
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	cy = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[141])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cz)+64))
	if bb != 0 {
		goto aA
	}
	cA = m.Env.PyObject_Call(m, c, ba, int32(0))
	a = m.M
	v = cA
O:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto P
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	if v == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bg
	if bg != 0 {
		goto c
	}
	bM = v
	goto L
aw:
	cv = m.Env.PyObject_GetAttr(m, f, aR)
	a = m.M
	g = cv
	goto ax
az:
	Z = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aY = Z
aC:
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto o
aB:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto o
	}
	aY = aX
	goto aC
aA:
	cB = m.G1
	cC = m.Env.Py_EnterRecursiveCall(m, cB+10679)
	a = m.M
	if cC != 0 {
		goto Q
	}
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, ba, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bc != 0 {
		v = bc
		goto O
	}
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD != 0 {
		goto Q
	}
	cE = m.G1
	cF = m.G16
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	m.Env.PyErr_SetString(m, cG, cE+42561)
	a = m.M
Q:
	v = 0
	goto O
ar:
	if w == 0 {
		goto s
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bz {
		goto s
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bA
	if bA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if k == 0 {
		goto t
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto t
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bC
	if bC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if x == 0 {
		goto u
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		goto u
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	bF = *(*int32)(unsafe.Add(a, uint32(I)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = s
	if N == 0 {
		goto v
	}
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bG {
		goto v
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bH
	if bH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto w
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	if bJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if d == 0 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		goto c
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto c
	}
	bM = d
	goto L
ao:
	cN = m.G1
	cO = m.Env.Py_EnterRecursiveCall(m, cN+10679)
	a = m.M
	if cO != 0 {
		goto R
	}
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bl != 0 {
		h = bl
		goto G
	}
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP != 0 {
		goto R
	}
	cQ = m.G1
	cR = m.G16
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	m.Env.PyErr_SetString(m, cS, cQ+42561)
	a = m.M
R:
	h = 0
	goto G
ap:
	cX = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	ac = cX
	goto aq
}
func Fn9939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ci, b, aq, cj, T, U, ar, V, as, W, ck, cl, at, cm, au, cn int32
	var av, X, co, H, cp, cq, cr, I, aw, ax, J, ay, Y, Z, az, cs int32
	var aA, ct, aB, c, j, aC, cu, aD, cv, aE, cw, s, cx, aF, aG, aH int32
	var cy, cz, cA, K, aI, aJ, aK, cB, g, cC, cD, cE, cF, aL, aM, aN int32
	var aO, aP, aQ, cG, cH, aR, cI, cJ, u, aS, aT, aU, cK, aV, cL, aW int32
	var cM, cN, h, aX, aY, aZ, cO, cP, k, a0, aa, a1, a2, a3, cQ, cR int32
	var cS, cT, a4, a5, a6, a7, a8, a9, cU, cV, ba, cW, cX, v, bb, bc int32
	var bd, be, cY, ab, cZ, w, bf, bg, c0, c1, c2, bh, l, c3, c4, ac int32
	var ad, bi, bj, bk, bl, t, x, bm, bn, bo, y, bp, bq, br, bs, bt int32
	var bu, bv, c5, c6, bw, c7, c8, z, bx, by, bz, bA, bB, ae, f, c9 int32
	var af, bC, da, A, ag, bD, ah, bE, bF, bG, bH, B, bI, ai, aj, ak int32
	var db, dc, al, bJ, dd, de, df, dg, am, dh, di, C, bK, L, D, bL int32
	var bM, an, bN, dj, bO, bP, n, ao, bQ, E, bR, bS, o, dk, bT, dl int32
	var bU, dm, dn, i, bV, bW, do, dp, N, bX, ap, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, r, p, q, b7, b8, b9, ca, O, P, d, e, cb int32
	var F, Q, cc, cd, R, ce, cf, S, cg, ch, G int32
	var dq int64
	_, _, _ = cr, cx, cA
	ci = m.G0
	b = ci - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aq = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cj
	dq = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dq
	if l3 == 0 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto i
	}
	if T == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 40079
	cx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto O
	}
	aF = s + 4913
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	if l2 < 1 {
		goto Q
	}
	aG = 2
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	if l2 < 1 {
		goto S
	}
	aH = s + 21592
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	cy = m.G15
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, s+102398, b)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	aK = m.G1
	Fn9710(m, aK+40062, 1234, aK+2355)
	a = m.M
	G = 0
e:
	m.G0 = b + 80
	return G
t:
	if g != 0 {
		goto U
	}
	d = c
	e = 1258
a:
	cb = m.G1
	Fn9710(m, cb+40062, e, cb+2355)
	a = m.M
	F = 0
	Q = d
V:
	cc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cc {
		goto u
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cd
	if cd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ce {
		goto k
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cf
	if cf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		G = F
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cg {
		G = F
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ch
	if ch != 0 {
		G = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	G = F
	goto e
W:
	cB = m.Env.PyObject_GetAttr(m, j, aD)
	a = m.M
	g = cB
	goto t
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
X:
	cu = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[144])))
	cv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aE == 0 {
		goto W
	}
	cw = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, j, aD)
	a = m.M
	g = cw
	goto t
q:
	switch l2 + -1 {
	case 0:
		Y = 0
		goto v
	case 1:
		goto Y
	default:
		goto N
	}
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
r:
	W = 0
	ck = m.G1
	cl = Fn9802(m, l3, l1+l2<<2, b+56, W, b+72, l2, T, ck+40079, W)
	a = m.M
	if cl < W {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at != 0 {
		X = at
		goto Z
	}
	cm = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < au {
		goto aa
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = au + 1
aa:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	X = av
Z:
	if l2 != 0 {
		c = X
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if co != 0 {
		c = X
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 40079
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 102944
	cp = m.G15
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, H+102398, b+32)
	a = m.M
	goto i
s:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	goto r
M:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ar + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto s
v:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	if Y != 0 {
		c = Y
		goto f
	}
	cs = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aA {
		goto ae
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = aA + 1
ae:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	c = aB
	goto f
Y:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ay + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	Y = J
	goto v
O:
	aF = s + 5666
	goto P
Q:
	aG = 1
	goto R
S:
	aH = s + 102944
	goto T
U:
	cC = m.G23
	if g == cC {
		goto w
	}
	cD = m.G24
	if g == cD {
		goto w
	}
	cE = m.G5
	if g != cE {
		goto ag
	}
w:
	cF = m.G23
	aN = base.B2i32(g == cF)
ah:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if aN != 0 {
		goto ai
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cH
	aR = 1259
	cI = m.G6
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	u = Fn9722(m, cJ, b+60, -2147483647)
	a = m.M
	if u == aQ {
		d = c
		e = aR
		goto a
	}
	Fn9836(m, u, 0)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		d = c
		e = aR
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	aU = 1259
	if aT == 0 {
		O = aU
		P = u
		goto g
	}
	d = c
	e = aU
	goto a
g:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	d = c
	e = O
	goto a
b:
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b7 {
		goto y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b8
	if b8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if q == 0 {
		d = c
		e = p
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b9 {
		d = c
		e = p
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ca
	if ca != 0 {
		d = c
		e = p
		goto a
	}
	O = p
	P = q
	goto g
ag:
	aL = 0
	aM = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aL <= aM {
		aN = aM
		goto ah
	}
	r = g
	p = 1258
	q = aL
	goto b
ai:
	cK = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[146])))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if aW == 0 {
		goto aj
	}
	cM = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, j, aV)
	a = m.M
	h = cM
ak:
	aX = 1260
	if h == 0 {
		d = c
		e = aX
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aY + 1
al:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	k = m.Env.PyObject_VectorcallMethod(m, cP, b+56, int32(-2147483647), aZ)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto l
	}
	aa = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		a2 = aa
		goto am
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1
am:
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if k == 0 {
		d = c
		e = aX
		goto a
	}
	cQ = m.G23
	if k == cQ {
		goto z
	}
	cR = m.G24
	if k == cR {
		goto z
	}
	cS = m.G5
	if k != cS {
		goto an
	}
z:
	cT = m.G23
	a6 = base.B2i32(k == cT)
ao:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto A
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if a6 != 0 {
		goto ap
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a9
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cV
	ba = 1261
	cW = m.G6
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	v = Fn9722(m, cX, b+60, -2147483647)
	a = m.M
	if v == a9 {
		d = c
		e = ba
		goto a
	}
	Fn9836(m, v, 0)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		d = c
		e = ba
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	bd = 1261
	if bc == 0 {
		O = bd
		P = v
		goto g
	}
	d = c
	e = bd
	goto a
aj:
	cN = m.Env.PyObject_GetAttr(m, j, aV)
	a = m.M
	h = cN
	goto ak
an:
	a4 = 0
	a5 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if a4 <= a5 {
		a6 = a5
		goto ao
	}
	r = k
	p = 1260
	q = a4
	goto b
ap:
	be = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[149])))
	ab = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[150])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cY, ab, cZ)
	a = m.M
	if w == 0 {
		goto aq
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		l = w
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bf + 1
	l = w
B:
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c4 = m.G28
	if c3 == c4 {
		goto ar
	}
	t = 0
	x = l
	bm = b + 60
	bn = -2147483648
as:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	y = Fn9722(m, x, bm, bn)
	a = m.M
	if t == bo {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < br {
		goto C
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bs
	if bs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	if y != 0 {
		goto at
	}
	d = c
	e = 1262
	goto a
aq:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto D
	}
	c0 = m.G17
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, bg, c1)
	a = m.M
	if c2 != 0 {
		goto au
	}
	d = c
	e = 1262
	goto a
D:
	bh = Fn9729(m, ab)
	a = m.M
	if bh != 0 {
		l = bh
		goto B
	}
	d = c
	e = 1262
	goto a
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ar:
	ac = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bi {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bi + 1
av:
	bj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bj {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bj + 1
aw:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	t = ad
	x = ac
	bm = b + 56
	bn = 1
	goto as
at:
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto F
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	if j != y {
		goto ax
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bv
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c6
	bw = 1263
	c7 = m.G6
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	z = Fn9722(m, c8, b+60, -2147483647)
	a = m.M
	if z == bv {
		d = c
		e = bw
		goto a
	}
	Fn9836(m, z, 0)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		d = c
		e = bw
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	bz = 1263
	if by == 0 {
		O = bz
		P = z
		goto g
	}
	d = c
	e = bz
	goto a
ax:
	bA = m.G5
	if c == bA {
		o = bA
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
ay:
	ae = 1268
	f = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	if f != 0 {
		goto az
	}
	r = c
	p = ae
	q = 0
	goto b
c:
	dk = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[152])))
	dl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bU == 0 {
		goto aA
	}
	dm = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, j, bT)
	a = m.M
	i = dm
aB:
	bV = 1270
	if i != 0 {
		goto aC
	}
	d = o
	e = bV
	goto a
az:
	c9 = m.G5
	if f == c9 {
		goto G
	}
	af = 0
	if f == c {
		D = af
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = m.G25
	if bC != da {
		goto aD
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A != ag {
		goto aE
	}
	B = int32(uint32(A) >> 3)
aF:
	if B == 0 {
		D = af
		goto h
	}
	if B == 1 {
		goto aG
	}
	bI = B<<2 + 8
	ai = f + bI
	aj = B
	ak = c + bI
aH:
	db = *(*int32)(unsafe.Add(a, uint32(ai)))
	dc = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = db - dc
	if uint32(aj) < 2 {
		C = al
		goto H
	}
	bJ = -4
	if al == 0 {
		ai = ai + bJ
		aj = aj + -1
		ak = ak + bJ
		goto aH
	}
	C = al
H:
	if C == 0 {
		D = af
		goto h
	}
	if A&2 != 0 {
		goto aI
	}
	bK = C
aJ:
	L = bK
n:
	D = base.B2i32(0 < L)
h:
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		goto I
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if D == 0 {
		goto aK
	}
	an = 0
	bN = m.Env.PyLong_FromLong(m, an)
	a = m.M
	if bN == an {
		r = c
		p = ae
		q = an
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	n = bN
	ao = dj
aL:
	if 1073741823 < ao {
		goto J
	}
	bQ = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < E {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = E + 1
	if E == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	if E != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		o = n
		goto c
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	if bS != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = n
	goto c
aG:
	dh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	di = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = dh - di
	goto H
K:
	if 0 <= am {
		D = am
		goto h
	}
	r = c
	p = ae
	q = f
	goto b
G:
	df = m.Env.PyObject_RichCompare(m, f, c, int32(4))
	a = m.M
	dg = Fn9833(m, df)
	a = m.M
	am = dg
	goto K
aD:
	dd = m.G22
	if bC != dd {
		goto G
	}
	de = Fn9883(m, f, c)
	a = m.M
	am = de
	goto K
aE:
	bD = 3
	ah = A & bD
	bE = ag & bD
	if !(uint32(ah) <= uint32(bE)) {
		L = -1
		goto n
	}
	if !(uint32(bE) <= uint32(ah)) {
		L = 1
		goto n
	}
	bF = 3
	bG = int32(uint32(A) >> (uint(bF) % 32))
	bH = (bG - int32(uint32(ag)>>(uint(bF)%32))) * (1 - ah)
	if bH != 0 {
		L = bH
		goto n
	}
	B = bG
	goto aF
aI:
	bK = 0 - C
	goto aJ
aK:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bO <= 1073741823) {
		o = c
		goto c
	}
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	n = c
	ao = bP
	goto aL
aA:
	dn = m.Env.PyObject_GetAttr(m, j, bT)
	a = m.M
	i = dn
	goto aB
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bW {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bW + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	N = m.Env.PyObject_VectorcallMethod(m, dp, b+56, int32(-2147483646), int32(0))
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bX {
		goto p
	}
	ap = bX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		bZ = ap
		goto aN
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY
aN:
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if N == 0 {
		d = o
		e = bV
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b1 {
		goto L
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b2
	if b2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	b3 = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < b4 {
		b6 = b3
		goto aO
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = b4 + 1
	b6 = b5
aO:
	F = b6
	Q = o
	goto V
}
func Fn11555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ce, b, av, cf, P, aw, ag, ax, ah, ay, cg, ch, ai, az, aj, aA int32
	var Q, ci, cj, ck, cl, cm, aB, ak, al, aC, cn, aD, aE, am, y, z int32
	var co, cp, cq, cr, aF, c, e, aG, cs, aH, ct, aI, cu, cv, s, aJ int32
	var cw, cx, aK, aL, aM, cy, an, aN, cz, cA, cB, aO, cC, aP, cD, cE int32
	var j, aQ, aR, aS, aT, cF, aU, aV, R, ao, aW, d, aX, aY, D, aZ int32
	var a0, cG, a1, cH, a2, cI, cJ, k, a3, a4, a5, a6, cK, a7, a8, S int32
	var ap, a9, f, ba, bb, E, bc, bd, cL, be, cM, bf, cN, cO, h, bg int32
	var bh, cP, cQ, g, bi, aq, bj, bk, bl, cR, bm, cS, bn, cT, cU, p int32
	var bo, bp, bq, A, t, br, bs, bt, bu, cV, bv, cW, bw, cX, cY, bx int32
	var by, bz, bA, cZ, c0, c1, c2, bB, bC, c3, c4, ar, c5, bD, c6, bE int32
	var c7, c8, B, bF, bG, c9, bH, da, db, T, bI, bJ, bK, bL, q, bM int32
	var bN, bO, bP, bQ, bR, bS, F, G, C, H, I, J, bT, bU, U, V int32
	var W, X, Y, bV, bW, u, v, w, x, bX, bY, n, o, r, bZ, b0 int32
	var as, dc, Z, aa, at, au, b1, K, L, b2, l, i, b3, b4, ab, b5 int32
	var b6, ac, b7, b8, N, ad, dd, de, df, ae, b9, ca, af, cb, cc, cd int32
	var O int32
	var dg int64
	_, _ = ck, df
	ce = m.G0
	b = ce - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	av = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cf
	dg = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dg
	if l3 == 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto d
	}
	if P == 0 {
		goto s
	}
	aw = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto t
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 94969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 21592
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, Q+102398, b)
	a = m.M
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cb {
		goto i
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cc
	if cc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
i:
	cd = m.G1
	Fn11252(m, cd+94950, 1223, cd+2891)
	a = m.M
	O = 0
f:
	m.G0 = b + 80
	return O
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == 0 {
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b9 {
		goto e
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ca
	if ca != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 94969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 21592
	dd = m.G15
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, ad+102398, b+32)
	a = m.M
	goto d
O:
	N = y + 2
	goto c
P:
	N = y + 3
	goto c
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aG + 1
Q:
	cs = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[156])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aI == 0 {
		goto R
	}
	cu = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	s = cu
S:
	if s != 0 {
		goto T
	}
	K = e
	L = 1224
h:
	b2 = m.G1
	Fn11252(m, b2+94950, L, b2+2891)
	a = m.M
	l = K
	i = 0
a:
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b3 {
		goto u
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b4
	if b4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		O = i
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b7 {
		O = i
		goto f
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b8
	if b8 != 0 {
		O = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	O = i
	goto f
v:
	aB = (2 - l2) & 3
	if aB == 0 {
		am = l2
		goto U
	}
	ak = l2
	al = b + 72 + l2<<2
	aC = aB
V:
	cn = *(*int32)(unsafe.Add(a, uint32(al)))
	if cn == 0 {
		N = ak
		goto c
	}
	aD = ak + 1
	aE = aC + -1
	if aE != 0 {
		ak = aD
		al = al + 4
		aC = aE
		goto V
	}
	am = aD
U:
	if uint32(l2+1) < 3 {
		goto g
	}
	y = am
	z = b + 72 + am<<2
W:
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	if co == 0 {
		N = y
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if cp != 0 {
		goto X
	}
	N = y + 1
	goto c
L:
	cl = m.G1
	cm = Fn11405(m, l3, aw, b+56, b+72, l2, P, cl+94969)
	a = m.M
	if cm < 0 {
		goto d
	}
	goto v
s:
	if l2 != 2 {
		goto N
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < az {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = az + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aA + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	goto g
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ay + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	cg = m.G1
	ch = Fn11405(m, l3, aw, b+56, b+72, l2, P, cg+94969)
	a = m.M
	if ch < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
M:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ax + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	goto t
X:
	cq = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if cq == 0 {
		goto O
	}
	cr = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if cr == 0 {
		goto P
	}
	aF = y + 4
	if aF != 2 {
		y = aF
		z = z + 16
		goto W
	}
	goto g
R:
	cv = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	s = cv
	goto S
T:
	aJ = 0
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[157])))
	aK = Fn11552(m, s, cx)
	a = m.M
	if aJ <= aK {
		goto ac
	}
	bP = aJ
	bQ = s
	bR = 0
	bS = 1224
ad:
	F = e
	G = bP
	C = bQ
	H = 0
	I = bR
	J = bS
k:
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if I == 0 {
		u = F
		v = G
		w = H
		x = J
		goto l
	}
	U = F
	V = G
	W = H
	X = I
	Y = J
ae:
	bV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bV {
		u = U
		v = V
		w = W
		x = Y
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bW
	if bW != 0 {
		u = U
		v = V
		w = W
		x = Y
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	u = U
	v = V
	w = W
	x = Y
l:
	if v == 0 {
		n = u
		o = w
		r = x
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bX {
		n = u
		o = w
		r = x
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		n = u
		o = w
		r = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = u
	o = w
	r = x
b:
	bZ = m.G1
	Fn11252(m, bZ+94950, r, bZ+2891)
	a = m.M
	if o != 0 {
		b0 = n
		as = o
		goto x
	}
	l = n
	i = 0
	goto a
y:
	if 1073741823 < at {
		l = Z
		i = aa
		goto a
	}
	b1 = at + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = b1
	if b1 != 0 {
		l = Z
		i = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	l = Z
	i = aa
	goto a
x:
	dc = *(*int32)(unsafe.Add(a, uint32(as)))
	Z = b0
	aa = 0
	at = dc
	au = as
	goto y
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	if aK == 0 {
		goto af
	}
	cy = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[158])))
	aN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aN {
		l = e
		i = an
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aN + 1
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[158])))
	l = e
	i = cA
	goto a
af:
	cB = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[159])))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aP == 0 {
		goto ag
	}
	cD = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	j = cD
ah:
	if j != 0 {
		goto ai
	}
	K = e
	L = 1227
	goto h
ag:
	cE = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	j = cE
	goto ah
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ + 1
aj:
	aR = 0
	aS = Fn11462(m, j, e)
	a = m.M
	if !(aR <= aS) {
		bP = aR
		bQ = j
		bR = e
		bS = 1227
		goto ad
	}
	if aS == 0 {
		goto ak
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aT + 1
al:
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	R = j
	ao = cF
am:
	if 1073741823 < ao {
		d = R
		goto m
	}
	aW = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		d = R
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = R
m:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
	if D == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	cG = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[156])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if a2 == 0 {
		goto an
	}
	cI = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	k = cI
ao:
	if k != 0 {
		goto ap
	}
	K = d
	L = 1228
	goto h
ak:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		d = e
		goto m
	}
	aV = aU + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	R = e
	ao = aV
	goto am
an:
	cJ = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	k = cJ
	goto ao
ap:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a3 + 1
aq:
	a4 = 0
	a5 = Fn11556(m, k, d)
	a = m.M
	if !(a4 <= a5) {
		F = d
		G = d
		C = k
		H = 0
		I = a4
		J = 1228
		goto k
	}
	if a5 == 0 {
		goto ar
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a6 + 1
as:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	S = k
	ap = cK
at:
	if 1073741823 < ap {
		f = S
		goto o
	}
	a9 = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		f = S
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = S
o:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
	if E == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	cL = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[160])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if bf == 0 {
		goto au
	}
	cN = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, c, be)
	a = m.M
	h = cN
av:
	bg = 1230
	if h == 0 {
		K = f
		L = bg
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bh + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	g = m.Env.PyObject_VectorcallMethod(m, cQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto q
	}
	aq = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		bk = aq
		goto ax
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto q
	}
	bk = bj
ax:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if g == 0 {
		K = f
		L = bg
		goto h
	}
	cR = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[156])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if bn == 0 {
		goto ay
	}
	cT = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, bm)
	a = m.M
	p = cT
az:
	if p != 0 {
		goto aA
	}
	bo = m.G1
	Fn11252(m, bo+94950, 1231, bo+2891)
	a = m.M
	b0 = f
	as = g
	goto x
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		f = d
		goto o
	}
	a8 = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	S = d
	ap = a8
	goto at
au:
	cO = m.Env.PyObject_GetAttr(m, c, be)
	a = m.M
	h = cO
	goto av
ay:
	cU = m.Env.PyObject_GetAttr(m, c, bm)
	a = m.M
	p = cU
	goto az
aA:
	bp = 1231
	bq = m.Env.PyObject_Size(m, g)
	a = m.M
	if bq == -1 {
		goto E
	}
	A = m.Env.PyLong_FromSsize_t(m, bq)
	a = m.M
	if A == 0 {
		goto E
	}
	t = Fn11546(m, p, A, 1)
	a = m.M
	if t != 0 {
		goto aB
	}
	F = f
	G = A
	C = p
	H = g
	I = 0
	J = bp
	goto k
E:
	bO = 0
	F = f
	G = bO
	C = p
	H = g
	I = bO
	J = bp
	goto k
aB:
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto F
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	bt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bt {
		goto G
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bu
	if bu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	cV = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[156])))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(cW)+76))
	if bw == 0 {
		goto aC
	}
	cX = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, c, bv, t)
	a = m.M
	bx = cX
aD:
	by = 0
	if by <= bx {
		goto aE
	}
	U = f
	V = by
	W = g
	X = t
	Y = 1231
	goto ae
aC:
	cY = m.Env.PyObject_SetAttr(m, c, bv, t)
	a = m.M
	bx = cY
	goto aD
aE:
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	cZ = m.G23
	if g == cZ {
		goto I
	}
	c0 = m.G24
	if g == c0 {
		goto I
	}
	c1 = m.G5
	if g != c1 {
		goto aF
	}
I:
	c2 = m.G23
	bC = base.B2i32(g == c2)
aG:
	if bC != 0 {
		goto aH
	}
	c3 = m.G87
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	ar = 0
	Fn11302(m, c4, ar, ar, ar)
	a = m.M
	n = f
	o = g
	r = 1233
	goto b
aF:
	bB = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bB {
		bC = bB
		goto aG
	}
	n = f
	o = g
	r = 1232
	goto b
aH:
	c5 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[162])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bE == 0 {
		goto aI
	}
	c7 = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, c, bD)
	a = m.M
	B = c7
aJ:
	if B != 0 {
		goto aK
	}
	n = f
	o = g
	r = 1235
	goto b
aI:
	c8 = m.Env.PyObject_GetAttr(m, c, bD)
	a = m.M
	B = c8
	goto aJ
aK:
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		goto J
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	c9 = m.G5
	if B != c9 {
		goto aL
	}
	q = g
r:
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bM {
		l = f
		i = q
		goto a
	}
	bN = bM + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = bN
	Z = f
	aa = q
	at = bN
	au = q
	goto y
aL:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	T = m.Env.PyObject_VectorcallMethod(m, db, b+56, int32(-2147483646), int32(0))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto K
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if T == 0 {
		n = f
		o = g
		r = 1236
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		q = T
		goto r
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		q = T
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = T
	goto r
}
