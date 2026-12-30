//go:build !arm64 && !amd64

package p100

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p99"
	"unsafe"
)

func Fn359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, c, ak, bs, N, O, al, P, am, bt, bu, an, bv, ao, bw, ap int32
	var Q, bx, A, by, bz, bA, B, aq, ar, C, as, R, S, at, bB, au int32
	var bC, av, b, aw, o, bD, bE, ax, bF, bG, l, bH, ay, az, aA, bI int32
	var bJ, bK, D, aB, aC, aD, bL, bM, T, bN, bO, aE, bP, f, bQ, bR int32
	var bS, bT, bU, E, aF, aG, bV, bW, bX, aH, bY, bZ, F, U, aI, aJ int32
	var aK, aL, p, V, G, b0, b1, b2, W, b3, X, b4, b5, aM, b6, g int32
	var b7, b8, b9, ca, cb, H, aN, aO, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, aP, cm, cn, Y, co, cp, cq, cr, aQ, cs, ct, cu, cv, cw int32
	var cx, cy, aR, cz, cA, cB, cC, cD, h, cE, cF, cG, cH, cI, I, aS int32
	var aT, Z, aa, j, cJ, cK, cL, aU, ab, cM, q, cN, cO, ac, cP, cQ int32
	var cR, cS, aV, i, cT, cU, cV, cW, cX, ad, aW, aX, aY, aZ, cY, a0 int32
	var cZ, c0, c1, c2, r, ae, a1, a2, c3, a3, c4, c5, c6, c7, c8, a4 int32
	var c9, a5, da, s, db, a6, J, a7, a8, t, dc, dd, k, de, df, af int32
	var ag, a9, ba, bb, bc, ah, bd, u, be, dg, dh, v, bf, bg, w, ai int32
	var bh, bi, d, e, bj, bk, bl, di, aj, bm, dj, dk, n, K, bn, bo int32
	var L, bp, bq, x int32
	var dl int64
	var dm, dn, y, z float64
	_, _, _ = bA, bH, bK
	br = m.G0
	c = br - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	ak = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bs
	dl = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dl
	if l3 == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto k
	}
	if N == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 65976
	bH = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto I
	}
	ay = l + 6745
J:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay
	if l2 < 1 {
		goto K
	}
	az = 2
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = az
	if l2 < 1 {
		goto M
	}
	aA = l + 27635
N:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aA
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, l+124861, c)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if D == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	aD = m.G1
	Fn249(m, aD+65969, 86, aD+3523)
	a = m.M
	x = 0
g:
	m.G0 = c + 80
	return x
m:
	K = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if K == 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if L == 0 {
		x = n
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		x = n
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		x = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	x = n
	goto g
h:
	di = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[2])))
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bm {
		n = aj
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bm + 1
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[2])))
	n = dk
	goto m
b:
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto h
c:
	Fn233(m, d)
	a = m.M
	bj = m.G1
	Fn249(m, bj+65969, e, bj+3523)
	a = m.M
	n = 0
	goto m
a:
	cM = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[3])))
	cN = m.G5
	if q != cN {
		goto O
	}
	cO = m.G5
	if b == cO {
		goto b
	}
o:
	aV = 90
	i = m.Env.PyObject_RichCompare(m, b, q, int32(3))
	a = m.M
	if i == 0 {
		d = b
		e = aV
		goto c
	}
	cT = m.G18
	if i == cT {
		goto v
	}
	cU = m.G17
	if i == cU {
		goto v
	}
	cV = m.G5
	if i != cV {
		goto P
	}
v:
	cW = m.G18
	ad = base.B2i32(i == cW)
Q:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if ad < 0 {
		d = b
		e = aV
		goto c
	}
	aY = ad
R:
	if aY == 0 {
		goto b
	}
	aZ = 0
	cY = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[2])))
	if b == a0 {
		J = aZ
		goto p
	}
	cZ = m.G5
	if b == cZ {
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c1 = m.G27
	if c0 != c1 {
		goto S
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c2 != 1 {
		goto x
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = r & 32
	a1 = int32(uint32(r)>>2) & 7
	if a1 == 1 {
		goto T
	}
	if a1 != 2 {
		goto U
	}
	if ae == 0 {
		goto V
	}
	if r&64 != 0 {
		goto W
	}
	a2 = 28
X:
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(b+a2))))
	s = c3
i:
	if s == 67 {
		J = aZ
		goto p
	}
x:
	J = 1
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a7 {
		goto y
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	if a8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
y:
	if J == 0 {
		goto h
	}
	t = 91
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[4])))
	k = Fn252(m, dd)
	a = m.M
	if k != 0 {
		goto Y
	}
	d = 0
	e = t
	goto c
q:
	if ab == 0 {
		goto b
	}
	goto a
z:
	if aU != 0 {
		goto a
	}
	goto b
Z:
	cJ = m.G5
	cK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	ab = cK - cL
	goto q
d:
	if 0 <= j {
		aU = j
		goto z
	}
	d = b
	e = 90
	goto c
r:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	j = Z
	goto d
e:
	cD = m.G5
	h = m.Env.PyObject_RichCompare(m, b, cD, int32(3))
	a = m.M
	if h != 0 {
		goto aa
	}
	d = b
	e = 90
	goto c
ab:
	bV = m.G26
	if o != bV {
		goto ac
	}
	bW = m.G5
	if b == bW {
		goto b
	}
	bX = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bY = m.G26
	if aH != bY {
		goto ad
	}
	bZ = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if F != U {
		goto ae
	}
	p = int32(uint32(F) >> 3)
af:
	if p == 0 {
		goto b
	}
	if p == 1 {
		goto Z
	}
	V = p
	G = p<<2 + 8
ag:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b+G)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b0+G)))
	W = b1 - b2
	if uint32(V) < 2 {
		ab = W
		goto q
	}
	if W == 0 {
		V = V + -1
		G = G + -4
		goto ag
	}
	ab = W
	goto q
ah:
	bL = m.G26
	if ax != bL {
		goto e
	}
	bM = m.G5
	y = *(*float64)(unsafe.Add(a, uint32(b)+8))
	T = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if 15 < uint32(T) {
		goto ai
	}
	bN = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	if base.F64_ne(y, base.F64_convert_i32_s(bO*(1-T&3))) != 0 {
		goto a
	}
	goto b
j:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 1
aj:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = m.G10
	if o != bD {
		goto ab
	}
	bE = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	bF = m.G10
	if ax != bF {
		goto ah
	}
	bG = m.G5
	dm = *(*float64)(unsafe.Add(a, uint32(b)+8))
	dn = *(*float64)(unsafe.Add(a, uint32(bG)+8))
	if base.F64_ne(dm, dn) != 0 {
		goto a
	}
	goto b
s:
	switch l2 + -1 {
	case 0:
		R = 0
		goto A
	case 1:
		goto ak
	default:
		goto H
	}
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if B == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto f
t:
	bt = m.G1
	bu = Fn346(m, l3, l1+l2<<2, c+56, c+72, l2, N, bt+65976)
	a = m.M
	if bu < 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if an != 0 {
		Q = an
		goto al
	}
	bv = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ao {
		goto am
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ao + 1
am:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ap
	Q = ap
al:
	if l2 != 0 {
		b = Q
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bx != 0 {
		b = Q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A + 65976
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = A + 7219
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A + 125320
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, A+124861, c+32)
	a = m.M
	goto k
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
an:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = P
	goto t
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = O
	goto u
A:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = S
	if R != 0 {
		b = R
		goto j
	}
	bB = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < au {
		goto aq
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = au + 1
aq:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = av
	b = av
	goto j
ak:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < as {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = as + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = C
	R = C
	goto A
I:
	ay = l + 7219
	goto J
K:
	az = 1
	goto L
M:
	aA = l + 125320
	goto N
ai:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(y)<<1) {
		goto a
	}
	aE = T & 3
	if base.F64_ge(y, float64(0)) == 0 {
		goto as
	}
	if 1 < uint32(aE) {
		goto a
	}
	if base.F64_lt(y, float64(1.073741824e+09)) != 0 {
		goto a
	}
at:
	bP = m.G5
	f = m.Env.PyObject_RichCompare(m, b, bP, int32(3))
	a = m.M
	if f != 0 {
		goto au
	}
	d = b
	e = 90
	goto c
as:
	if aE == 0 {
		goto a
	}
	if base.F64_gt(y, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto at
au:
	bQ = m.G18
	if f == bQ {
		goto B
	}
	bR = m.G17
	if f == bR {
		goto B
	}
	bS = m.G5
	if f != bS {
		goto av
	}
B:
	bT = m.G18
	E = base.B2i32(f == bT)
aw:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		j = E
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG == 0 {
		Z = E
		aa = f
		goto r
	}
	j = E
	goto d
av:
	bU = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	E = bU
	goto aw
ac:
	cc = m.G27
	if o != cc {
		goto ax
	}
	cd = m.G5
	if b == cd {
		goto b
	}
	ce = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	cg = m.G27
	if cf != cg {
		goto e
	}
	ch = m.G5
	ci = m.Env.PyUnicode_Equal(m, b, ch)
	a = m.M
	if ci == 0 {
		goto a
	}
	goto b
ad:
	b3 = m.G10
	if aH != b3 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b4 = m.G5
	z = *(*float64)(unsafe.Add(a, uint32(b4)+8))
	if 15 < uint32(X) {
		goto ay
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_eq(z, base.F64_convert_i32_s(b5*(1-X&3))) != 0 {
		goto b
	}
	goto a
ae:
	aI = 3
	aJ = F & aI
	if aJ != U&aI {
		goto a
	}
	aK = 3
	aL = int32(uint32(F) >> (uint(aK) % 32))
	if base.B2i32(aL-int32(uint32(U)>>(uint(aK)%32)) != 0)&base.B2i32(aJ != 1) != 0 {
		goto a
	}
	p = aL
	goto af
ay:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(z)<<1) {
		goto a
	}
	aM = X & 3
	if base.F64_ge(z, float64(0)) == 0 {
		goto az
	}
	if 1 < uint32(aM) {
		goto a
	}
	if base.F64_lt(z, float64(1.073741824e+09)) != 0 {
		goto a
	}
aA:
	b6 = m.G5
	g = m.Env.PyObject_RichCompare(m, b, b6, int32(3))
	a = m.M
	if g != 0 {
		goto aB
	}
	d = b
	e = 90
	goto c
az:
	if aM == 0 {
		goto a
	}
	if base.F64_gt(z, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aA
aB:
	b7 = m.G18
	if g == b7 {
		goto C
	}
	b8 = m.G17
	if g == b8 {
		goto C
	}
	b9 = m.G5
	if g != b9 {
		goto aC
	}
C:
	ca = m.G18
	H = base.B2i32(g == ca)
aD:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		j = H
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO == 0 {
		Z = H
		aa = g
		goto r
	}
	j = H
	goto d
aC:
	cb = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	H = cb
	goto aD
ax:
	cj = m.G31
	if o != cj {
		goto aE
	}
	ck = m.G5
	if b == ck {
		goto b
	}
	cl = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	cm = m.G31
	if aP != cm {
		goto aF
	}
	cn = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if Y != co {
		goto a
	}
	cp = m.G5
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+16)))
	if cq != cr {
		goto a
	}
	if Y == 1 {
		goto b
	}
	aQ = 16
	cs = m.G5
	ct = m.Env.Memcmp(m, b+aQ, cs+aQ, Y)
	a = m.M
	if ct != 0 {
		goto a
	}
	goto b
aE:
	cw = m.G32
	if o != cw {
		goto e
	}
	cx = m.G5
	if b == cx {
		goto b
	}
	cy = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	cz = m.G32
	if aR != cz {
		goto aG
	}
	cA = Fn361(m, b)
	a = m.M
	if cA != 0 {
		goto a
	}
	goto b
aF:
	cu = m.G32
	if aP != cu {
		goto e
	}
	cv = Fn360(m, b)
	a = m.M
	if cv != 0 {
		goto a
	}
	goto b
aG:
	cB = m.G31
	if aR != cB {
		goto e
	}
	cC = Fn362(m, b)
	a = m.M
	aU = cC
	goto z
aa:
	cE = m.G18
	if h == cE {
		goto D
	}
	cF = m.G17
	if h == cF {
		goto D
	}
	cG = m.G5
	if h != cG {
		goto aH
	}
D:
	cH = m.G18
	I = base.B2i32(h == cH)
aI:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		j = I
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		j = I
		goto d
	}
	Z = I
	aa = h
	goto r
aH:
	cI = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	I = cI
	goto aI
O:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cP = m.G10
	if ac == cP {
		goto o
	}
	cQ = m.G26
	if ac != cQ {
		goto aJ
	}
	if b == q {
		goto b
	}
	goto o
aJ:
	cR = m.G27
	if ac != cR {
		goto o
	}
	if b == q {
		goto b
	}
	cS = m.Env.PyUnicode_Equal(m, b, q)
	a = m.M
	aY = base.B2i32(cS == 0)
	goto R
P:
	cX = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	ad = cX
	goto Q
S:
	db = m.Env.PyObject_RichCompare(m, b, a0, int32(3))
	a = m.M
	a6 = Fn363(m, db)
	a = m.M
	if 0 <= a6 {
		J = a6
		goto p
	}
	d = b
	e = 90
	goto c
U:
	if ae == 0 {
		goto aK
	}
	if r&64 != 0 {
		goto aL
	}
	a4 = 28
aM:
	a5 = b + a4
aN:
	da = *(*int32)(unsafe.Add(a, uint32(a5)))
	s = da
	goto i
V:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c7))))
	s = c8
	goto i
T:
	if ae == 0 {
		goto aO
	}
	if r&64 != 0 {
		goto aP
	}
	a3 = 28
aQ:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+a3))))
	s = c4
	goto i
W:
	a2 = 20
	goto X
aO:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	s = c6
	goto i
aP:
	a3 = 20
	goto aQ
aK:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a5 = c9
	goto aN
aL:
	a4 = 20
	goto aM
Y:
	de = *(*int32)(unsafe.Add(a, uint32(k)+4))
	df = m.G12
	if de == df {
		goto aR
	}
	ah = 0
	bd = c + 60
	u = k
	be = -2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ah
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dh
	v = Fn253(m, u, bd, be)
	a = m.M
	Fn233(m, ah)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	w = 0
	if v == w {
		d = w
		e = t
		goto c
	}
	ai = 0
	Fn294(m, v, ai, ai, ai)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		d = w
		e = t
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		d = w
		e = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = w
	e = t
	goto c
aR:
	af = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a9 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a9 + 1
aT:
	ba = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ba {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ba + 1
aU:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto F
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	ah = ag
	bd = c + 56
	u = af
	be = 2
	goto aS
}
func Fn890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bO, b, bP, S, T, am, bQ, bR, l, F, bS, bT, bU, G, an int32
	var e, U, bV, ao, bW, ap, bX, H, bY, bZ, b0, aq, ar, b1, h, b2 int32
	var b3, b4, b5, as, at, au, av, aw, b6, I, b7, ax, b8, b9, n, x int32
	var ay, az, ca, aA, cb, cc, i, k, cd, aB, aC, o, ce, aD, aE, aF int32
	var c, cf, aG, aH, p, aI, aJ, aK, J, cg, q, aL, ch, K, V, aM int32
	var aN, aO, aP, y, u, aQ, aR, aS, z, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, A, ci, W, r, cj, a2, X, a3, Y, a4, ck, L, s, t int32
	var cl, a5, cm, a6, cn, co, d, Z, cp, cq, cr, aa, a7, a8, ab, cs int32
	var ac, B, a9, ba, C, ct, ad, ae, bb, bc, af, ag, ah, D, j, bd int32
	var be, bf, bg, cu, cv, cw, cx, bh, bi, bj, N, ai, bk, bl, bm, bn int32
	var bo, bp, cy, bq, cz, br, cA, cB, aj, bs, bt, cC, ak, cD, cE, bu int32
	var cF, cG, cH, cI, v, bv, bw, bx, by, cJ, cK, bz, bA, bB, bC, bD int32
	var cL, cM, f, O, bE, bF, w, P, bG, bH, Q, bI, bJ, bK, g, R int32
	var bL, bM, bN, E int32
	var cN int64
	_, _ = bU, b0
	al = 0
	bO = m.G0
	b = bO - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	bP = m.G1
	cN = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cN
	if l3 == al {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto c
	}
	if S == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 100421
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 125320
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, H+124861, b)
	a = m.M
c:
	bN = m.G1
	Fn764(m, bN+100212, 224, bN+3943)
	a = m.M
	E = 0
e:
	m.G0 = b + 80
	return E
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	if h != 0 {
		goto L
	}
	w = 225
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		goto f
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bH
	if bH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q == 0 {
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bI {
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bJ
	if bJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	bK = m.G1
	Fn764(m, bK+100212, w, bK+3943)
	a = m.M
	g = 0
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		E = g
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bL {
		E = g
		goto e
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bM
	if bM != 0 {
		E = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	E = g
	goto e
M:
	b1 = m.Env.PyObject_GetAttr(m, e, ao)
	a = m.M
	h = b1
	goto r
N:
	if l == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
h:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	bV = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[7])))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ap == U {
		goto M
	}
	bX = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, e, ao)
	a = m.M
	h = bX
	goto r
p:
	if l2 != 1 {
		goto K
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = an + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	e = G
	goto h
q:
	bQ = m.G1
	bR = Fn852(m, l3, l1+l2<<2, b+56, b+52, l2, S, bQ+100421)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bR < 0 {
		goto N
	}
	if l2 != 0 {
		e = l
		goto h
	}
	if l != 0 {
		e = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 100421
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 125320
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, F+124861, b+32)
	a = m.M
	goto c
J:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto q
L:
	b2 = m.G18
	if h == b2 {
		goto s
	}
	b3 = m.G17
	if h == b3 {
		goto s
	}
	b4 = m.G5
	if h != b4 {
		goto Q
	}
s:
	b5 = m.G18
	at = base.B2i32(h == b5)
R:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if at == aw {
		goto S
	}
	b7 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[8])))
	if I == 0 {
		goto T
	}
	b8 = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, ax)
	a = m.M
	n = b8
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	if n != 0 {
		goto V
	}
	w = 226
	goto d
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		w = f
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		w = f
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bF
	if bF != 0 {
		w = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	w = f
	goto d
Q:
	as = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= as {
		at = as
		goto R
	}
	f = 225
	goto a
S:
	ca = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[9])))
	if I == 0 {
		goto W
	}
	cb = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, aA)
	a = m.M
	i = cb
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	k = 227
	if i == 0 {
		f = k
		goto a
	}
	cd = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[10])))
	o = m.Env.X_PyType_Lookup(m, aB, aC)
	a = m.M
	if o == 0 {
		goto Y
	}
	ce = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ce)+136))
	if aD != 0 {
		goto Z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		c = o
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aE + 1
	c = o
u:
	cf = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[11])))
	p = m.Env.X_PyType_Lookup(m, aG, aH)
	a = m.M
	if p == 0 {
		goto aa
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+136))
	if aJ != 0 {
		goto ab
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aK + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	q = p
	aL = aI
ad:
	ch = m.G12
	if aL == ch {
		goto ae
	}
	y = q
	u = 0
	aQ = b + 60
	aR = -2147483648
af:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	z = Fn757(m, y, aQ, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	if u == aS {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto v
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	if z == aX {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		goto x
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(A)+92))
	W = ci
ag:
	r = *(*int32)(unsafe.Add(a, uint32(W)))
	if r == 0 {
		goto ah
	}
	cj = m.G5
	if r != cj {
		goto ai
	}
ah:
	a2 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if a2 != 0 {
		W = a2
		goto ag
	}
	X = 0
	L = X
	s = X
	t = X
aj:
	cl = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[8])))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if a6 == 0 {
		goto ak
	}
	cn = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, e, a5)
	a = m.M
	d = cn
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	Z = 0
	if d == Z {
		ad = Z
		ae = Z
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cq = m.G14
	if cp != cq {
		goto z
	}
	cr = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, d)
	a = m.M
	if cr == 0 {
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		a8 = aa
		goto am
	}
	a7 = aa + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	a8 = a7
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	ac = a8
	B = d
an:
	if 1073741823 < ac {
		goto A
	}
	a9 = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	C = m.Env.PyObject_GetIter(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	if C != 0 {
		goto ao
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ad = ct
	ae = ba
y:
	Fn745(m, ad)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	Fn745(m, ae)
	a = m.M
	bc = m.G1
	Fn764(m, bc+100212, 228, bc+3943)
	a = m.M
	Fn871(m, A, b+72, b+76, b+68)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	D = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if D == bb {
		goto k
	}
	j = Fn800(m, c, D)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto B
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	if j == 0 {
		goto k
	}
	cu = m.G18
	if j == cu {
		goto D
	}
	cv = m.G17
	if j == cv {
		goto D
	}
	cw = m.G5
	if j != cw {
		goto ap
	}
D:
	cx = m.G18
	aj = base.B2i32(j == cx)
aq:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	if aj < 0 {
		goto k
	}
	if aj != 0 {
		goto ar
	}
	cC = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn789(m, cC, af, ag, ah)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
k:
	Fn883(m, A, s, L, t)
	a = m.M
	f = k
	goto a
T:
	b9 = m.Env.PyObject_GetAttr(m, e, ax)
	a = m.M
	n = b9
	goto U
V:
	x = m.Env.PyObject_GetIter(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	if x == 0 {
		f = 226
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		g = x
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		g = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = x
	goto b
W:
	cc = m.Env.PyObject_GetAttr(m, e, aA)
	a = m.M
	i = cc
	goto X
Y:
	cL = m.G4
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	m.Env.PyErr_SetObject(m, cM, aC)
	a = m.M
	f = k
	goto a
Z:
	aF = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, o, i, aB)
	a = m.M
	if aF == 0 {
		f = k
		goto a
	}
	c = aF
	goto u
ar:
	Fn745(m, af)
	a = m.M
	Fn745(m, ag)
	a = m.M
	Fn745(m, ah)
	a = m.M
	Fn883(m, A, s, L, t)
	a = m.M
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		g = bB
		goto b
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	g = bD
	goto b
j:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		f = k
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
	goto a
aa:
	cJ = m.G4
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	m.Env.PyErr_SetObject(m, cK, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto j
ab:
	J = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, p, i, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	if J == 0 {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(J)+4))
	q = J
	aL = cg
	goto ad
ae:
	K = *(*int32)(unsafe.Add(a, uint32(q)+8))
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aM {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aM + 1
as:
	aN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aN {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aN + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto F
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	y = K
	u = V
	aQ = b + 56
	aR = 1
	goto af
ai:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a3 + 1
au:
	Y = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4 + 1
av:
	ck = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	L = r
	s = Y
	t = ck
	goto aj
ak:
	co = m.Env.PyObject_GetAttr(m, e, a5)
	a = m.M
	d = co
	goto al
l:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto G
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if v == 0 {
		f = k
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bx {
		g = C
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	if by != 0 {
		g = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g = C
	goto b
aw:
	cD = m.G1
	cE = m.Env.Py_EnterRecursiveCall(m, cD+12782)
	a = m.M
	if cE != 0 {
		goto H
	}
	bu = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, c, bq, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bu != 0 {
		v = bu
		goto l
	}
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF != 0 {
		goto H
	}
	cG = m.G1
	cH = m.G20
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	m.Env.PyErr_SetString(m, cI, cG+51519)
	a = m.M
H:
	v = 0
	goto l
ap:
	cB = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	aj = cB
	goto aq
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	bj = *(*int32)(unsafe.Add(a, uint32(A)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = L
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	if N == ai {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		goto n
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	cy = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[12])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cz)+64))
	if br != 0 {
		goto aw
	}
	cA = m.Env.PyObject_Call(m, c, bq, int32(0))
	a = m.M
	v = cA
	goto l
z:
	ab = m.Env.PySequence_List(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	if ab == 0 {
		ad = 0
		ae = d
		goto y
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = cs
	B = ab
	goto an
}
func Fn1738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cb, b, at, cc, F, au, W, av, X, aw, cd, ce, Y, ax, Z, ay int32
	var G, cf, cg, ch, ci, cj, az, aa, ab, aA, ck, aB, aC, ac, p, q int32
	var cl, cm, cn, co, aD, cp, aE, c, ad, cq, aF, cr, cs, g, aG, ct int32
	var aH, cu, aI, cv, cw, i, H, cx, aJ, cy, aK, cz, cA, d, cB, aL int32
	var cC, aM, cD, cE, f, cF, aN, cG, aO, cH, cI, h, aP, cJ, ae, cK int32
	var A, aQ, aR, cL, cM, cN, aS, j, cO, aT, cP, aU, cQ, cR, l, I int32
	var aV, cS, cT, af, ag, aW, aX, aY, aZ, r, a0, n, a1, cU, o, a2 int32
	var e, a3, a4, a5, a6, a7, a8, a9, ba, ah, bb, bc, bd, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, J, be, bf, ai, c3, K, bg, bh, bi, k, c4 int32
	var c5, aj, ak, bj, bk, bl, bm, B, s, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, L, N int32
	var O, P, Q, al, am, an, ao, ap, aq, bI, t, u, v, w, ar, x int32
	var y, z, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, as, b1, C, R, b2, b3, S, b4, b5, D, T, c6 int32
	var c7, c8, U, b6, b7, V, b8, b9, ca, E int32
	var c9 int64
	_, _ = ch, c8
	cb = m.G0
	b = cb - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	at = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cc
	c9 = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c9
	if l3 == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto t
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto u
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 8789
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27635
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, G+124861, b)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
g:
	ca = m.G1
	Fn1615(m, ca+8374, 411, ca+1428)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b6 {
		goto d
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b7
	if b7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 8789
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 27635
	c6 = m.G15
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, T+124861, b+32)
	a = m.M
	goto c
R:
	D = p + 2
	goto a
S:
	D = p + 3
	goto a
f:
	cp = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[15])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cq = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aF == 0 {
		goto T
	}
	cr = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, ad, aE)
	a = m.M
	g = cr
U:
	aG = 412
	if g == 0 {
		as = aG
		goto v
	}
	ct = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[16])))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aI == 0 {
		goto V
	}
	cv = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	i = cv
W:
	H = 0
	if i != 0 {
		goto X
	}
	bE = 413
Y:
	bF = 0
	bG = bE
Z:
	bH = 0
	L = H
	N = bF
	O = bG
	P = bH
	Q = bH
h:
	al = L
	am = N
	an = O
	ao = P
	ap = Q
	aq = 0
w:
	bI = 0
	t = bI
	u = al
	v = bI
	w = am
	ar = an
	x = ao
	y = ap
	z = aq
x:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		goto y
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if i == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if w == 0 {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bN {
		goto j
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bO
	if bO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	if x == 0 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bP {
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ
	if bQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bR {
		goto l
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bS
	if bS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if u == 0 {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto m
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	if bU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	if z == 0 {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bV {
		goto n
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	if bW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bX {
		goto o
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bY
	if bY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if v == 0 {
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bZ {
		goto p
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b0
	if b0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	as = ar
v:
	b1 = m.G1
	Fn1615(m, b1+8374, as, b1+1428)
	a = m.M
	C = 0
aa:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		goto q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b3
	if b3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
q:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		E = C
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b4 {
		E = C
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b5
	if b5 != 0 {
		E = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	E = C
	goto e
z:
	az = (2 - l2) & 3
	if az == 0 {
		ac = l2
		goto ab
	}
	aa = l2
	ab = b + 56 + l2<<2
	aA = az
ac:
	ck = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ck == 0 {
		D = aa
		goto a
	}
	aB = aa + 1
	aC = aA + -1
	if aC != 0 {
		aa = aB
		ab = ab + 4
		aA = aC
		goto ac
	}
	ac = aB
ab:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = ac
	q = b + 56 + ac<<2
ad:
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	if cl == 0 {
		D = p
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cm != 0 {
		goto ae
	}
	D = p + 1
	goto a
O:
	ci = m.G1
	cj = Fn1701(m, l3, au, b+64, b+56, l2, F, ci+8789)
	a = m.M
	if cj < 0 {
		goto c
	}
	goto z
t:
	if l2 != 2 {
		goto Q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ay + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto f
u:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aw {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aw + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	cd = m.G1
	ce = Fn1701(m, l3, au, b+64, b+56, l2, F, cd+8789)
	a = m.M
	if ce < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
P:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = av + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto u
ae:
	cn = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cn == 0 {
		goto R
	}
	co = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if co == 0 {
		goto S
	}
	aD = p + 4
	if aD != 2 {
		p = aD
		q = q + 16
		goto ad
	}
	goto f
T:
	cs = m.Env.PyObject_GetAttr(m, ad, aE)
	a = m.M
	g = cs
	goto U
V:
	cw = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	i = cw
	goto W
X:
	cx = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[17])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aK == 0 {
		goto aj
	}
	cz = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, aJ)
	a = m.M
	d = cz
ak:
	if d != 0 {
		goto al
	}
	bE = 414
	goto Y
aj:
	cA = m.Env.PyObject_GetAttr(m, c, aJ)
	a = m.M
	d = cA
	goto ak
al:
	cB = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[18])))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aM == 0 {
		goto am
	}
	cD = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	f = cD
an:
	if f != 0 {
		goto ao
	}
	bF = d
	bG = 415
	goto Z
am:
	cE = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	f = cE
	goto an
ao:
	cF = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[19])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if aO == 0 {
		goto ap
	}
	cH = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	h = cH
aq:
	if h != 0 {
		goto ar
	}
	L = H
	N = d
	O = 416
	P = f
	Q = 0
	goto h
ap:
	cI = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	h = cI
	goto aq
ar:
	aP = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[20])))
	ae = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[21])))
	cK = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ae, cK)
	a = m.M
	if A == 0 {
		goto as
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		j = A
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ + 1
	j = A
A:
	cO = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[22])))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if aU == 0 {
		goto at
	}
	cQ = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	l = cQ
au:
	I = 417
	if l != 0 {
		goto av
	}
	aV = 0
	t = j
	u = H
	v = aV
	w = d
	ar = I
	x = f
	y = h
	z = aV
	goto x
B:
	L = H
	N = d
	O = 417
	P = f
	Q = h
	goto h
as:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto aw
	}
	cL = m.G22
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aR, cM)
	a = m.M
	if cN == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aS = Fn1618(m, ae)
	a = m.M
	if aS == 0 {
		goto B
	}
	j = aS
	goto A
at:
	cR = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	l = cR
	goto au
av:
	cS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cT = m.G12
	if cS == cT {
		goto ax
	}
	r = j
	a0 = b + 68
	n = 0
	a1 = -2147483648
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	cU = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[23])))
	if o == 0 {
		bb = r
		bc = l
		bd = n
		goto az
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a2 + 1
aA:
	e = m.Env.PyObject_Vectorcall(m, r, a0, a1, o)
	a = m.M
	if n == 0 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if e != 0 {
		goto aB
	}
	ah = 0
	bb = ah
	bc = ah
	bd = ah
az:
	t = bb
	u = 0
	v = bc
	w = d
	ar = I
	x = f
	y = h
	z = bd
	goto x
ax:
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aW {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aW + 1
aC:
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aX {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aX + 1
aD:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	r = af
	a0 = b + 64
	n = ag
	a1 = 1
	goto ay
aB:
	cV = m.G5
	if e == cV {
		cW = m.G1
		cX = m.G15
		cY = *(*int32)(unsafe.Add(a, uint32(cX)))
		m.Env.PyErr_SetString(m, cY, cW+62604)
		a = m.M
		cZ = m.G5
		al = cZ
		am = d
		an = I
		ao = f
		ap = h
		aq = 0
		goto w
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c1 = m.G16
	if c0 != c1 {
		goto aE
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c2 != 1 {
		goto aF
	}
	k = e
b:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c5 = m.G12
	if c4 == c5 {
		goto aG
	}
	B = g
	s = 0
	bn = b + 64 | 4
	bo = -2147483644
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bp = m.Env.PyObject_VectorcallDict(m, B, bn, bo, k)
	a = m.M
	if s == 0 {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto G
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto J
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	if bp != 0 {
		C = bp
		goto aa
	}
	as = aG
	goto v
M:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = bi
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	c3 = m.G16
	K = Fn1605(m, c3, b+68, -2147483647, ai)
	a = m.M
	if K != 0 {
		goto aI
	}
	al = e
	am = d
	an = 412
	ao = f
	ap = h
	aq = ai
	goto w
aF:
	J = m.Env.PyDict_Copy(m, e)
	a = m.M
	if J == 0 {
		L = e
		N = d
		O = I
		P = f
		Q = h
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		k = J
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf == 0 {
		bi = J
		goto M
	}
	k = J
	goto b
aI:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		k = K
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		k = K
		goto b
	}
	bi = K
	goto M
aG:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bj {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bj + 1
aJ:
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bk {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bk + 1
aK:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	B = aj
	s = ak
	bn = b + 64
	bo = 5
	goto aH
}
func Fn1747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cb, b, at, cc, F, au, W, av, X, aw, cd, ce, Y, ax, Z, ay int32
	var G, cf, cg, ch, ci, cj, az, aa, ab, aA, ck, aB, aC, ac, p, q int32
	var cl, cm, cn, co, aD, cp, aE, c, ad, cq, aF, cr, cs, g, aG, ct int32
	var aH, cu, aI, cv, cw, i, H, cx, aJ, cy, aK, cz, cA, d, cB, aL int32
	var cC, aM, cD, cE, f, cF, aN, cG, aO, cH, cI, h, aP, cJ, ae, cK int32
	var A, aQ, aR, cL, cM, cN, aS, j, cO, aT, cP, aU, cQ, cR, l, I int32
	var aV, cS, cT, af, ag, aW, aX, aY, aZ, r, a0, n, a1, cU, o, a2 int32
	var e, a3, a4, a5, a6, a7, a8, a9, ba, ah, bb, bc, bd, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, J, be, bf, ai, c3, K, bg, bh, bi, k, c4 int32
	var c5, aj, ak, bj, bk, bl, bm, B, s, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, L, N int32
	var O, P, Q, al, am, an, ao, ap, aq, bI, t, u, v, w, ar, x int32
	var y, z, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, as, b1, C, R, b2, b3, S, b4, b5, D, T, c6 int32
	var c7, c8, U, b6, b7, V, b8, b9, ca, E int32
	var c9 int64
	_, _ = ch, c8
	cb = m.G0
	b = cb - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	at = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cc
	c9 = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c9
	if l3 == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto t
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto u
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 8789
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27635
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, G+124861, b)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
g:
	ca = m.G1
	Fn1615(m, ca+8724, 549, ca+1428)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b6 {
		goto d
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b7
	if b7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 8789
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 27635
	c6 = m.G15
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, T+124861, b+32)
	a = m.M
	goto c
R:
	D = p + 2
	goto a
S:
	D = p + 3
	goto a
f:
	cp = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[24])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cq = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aF == 0 {
		goto T
	}
	cr = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, ad, aE)
	a = m.M
	g = cr
U:
	aG = 550
	if g == 0 {
		as = aG
		goto v
	}
	ct = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[16])))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aI == 0 {
		goto V
	}
	cv = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	i = cv
W:
	H = 0
	if i != 0 {
		goto X
	}
	bE = 551
Y:
	bF = 0
	bG = bE
Z:
	bH = 0
	L = H
	N = bF
	O = bG
	P = bH
	Q = bH
h:
	al = L
	am = N
	an = O
	ao = P
	ap = Q
	aq = 0
w:
	bI = 0
	t = bI
	u = al
	v = bI
	w = am
	ar = an
	x = ao
	y = ap
	z = aq
x:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		goto y
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if i == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if w == 0 {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bN {
		goto j
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bO
	if bO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	if x == 0 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bP {
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ
	if bQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bR {
		goto l
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bS
	if bS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if u == 0 {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto m
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	if bU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	if z == 0 {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bV {
		goto n
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	if bW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bX {
		goto o
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bY
	if bY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if v == 0 {
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bZ {
		goto p
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b0
	if b0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	as = ar
v:
	b1 = m.G1
	Fn1615(m, b1+8724, as, b1+1428)
	a = m.M
	C = 0
aa:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		goto q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b3
	if b3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
q:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		E = C
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b4 {
		E = C
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b5
	if b5 != 0 {
		E = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	E = C
	goto e
z:
	az = (2 - l2) & 3
	if az == 0 {
		ac = l2
		goto ab
	}
	aa = l2
	ab = b + 56 + l2<<2
	aA = az
ac:
	ck = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ck == 0 {
		D = aa
		goto a
	}
	aB = aa + 1
	aC = aA + -1
	if aC != 0 {
		aa = aB
		ab = ab + 4
		aA = aC
		goto ac
	}
	ac = aB
ab:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = ac
	q = b + 56 + ac<<2
ad:
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	if cl == 0 {
		D = p
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cm != 0 {
		goto ae
	}
	D = p + 1
	goto a
O:
	ci = m.G1
	cj = Fn1701(m, l3, au, b+64, b+56, l2, F, ci+8789)
	a = m.M
	if cj < 0 {
		goto c
	}
	goto z
t:
	if l2 != 2 {
		goto Q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ay + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto f
u:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aw {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aw + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	cd = m.G1
	ce = Fn1701(m, l3, au, b+64, b+56, l2, F, cd+8789)
	a = m.M
	if ce < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
P:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = av + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto u
ae:
	cn = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cn == 0 {
		goto R
	}
	co = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if co == 0 {
		goto S
	}
	aD = p + 4
	if aD != 2 {
		p = aD
		q = q + 16
		goto ad
	}
	goto f
T:
	cs = m.Env.PyObject_GetAttr(m, ad, aE)
	a = m.M
	g = cs
	goto U
V:
	cw = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	i = cw
	goto W
X:
	cx = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[17])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aK == 0 {
		goto aj
	}
	cz = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, aJ)
	a = m.M
	d = cz
ak:
	if d != 0 {
		goto al
	}
	bE = 552
	goto Y
aj:
	cA = m.Env.PyObject_GetAttr(m, c, aJ)
	a = m.M
	d = cA
	goto ak
al:
	cB = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[18])))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aM == 0 {
		goto am
	}
	cD = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	f = cD
an:
	if f != 0 {
		goto ao
	}
	bF = d
	bG = 553
	goto Z
am:
	cE = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	f = cE
	goto an
ao:
	cF = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[19])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if aO == 0 {
		goto ap
	}
	cH = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	h = cH
aq:
	if h != 0 {
		goto ar
	}
	L = H
	N = d
	O = 554
	P = f
	Q = 0
	goto h
ap:
	cI = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	h = cI
	goto aq
ar:
	aP = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[20])))
	ae = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[21])))
	cK = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ae, cK)
	a = m.M
	if A == 0 {
		goto as
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		j = A
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ + 1
	j = A
A:
	cO = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[22])))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if aU == 0 {
		goto at
	}
	cQ = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	l = cQ
au:
	I = 555
	if l != 0 {
		goto av
	}
	aV = 0
	t = j
	u = H
	v = aV
	w = d
	ar = I
	x = f
	y = h
	z = aV
	goto x
B:
	L = H
	N = d
	O = 555
	P = f
	Q = h
	goto h
as:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto aw
	}
	cL = m.G22
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aR, cM)
	a = m.M
	if cN == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aS = Fn1618(m, ae)
	a = m.M
	if aS == 0 {
		goto B
	}
	j = aS
	goto A
at:
	cR = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	l = cR
	goto au
av:
	cS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cT = m.G12
	if cS == cT {
		goto ax
	}
	r = j
	a0 = b + 68
	n = 0
	a1 = -2147483648
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	cU = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[23])))
	if o == 0 {
		bb = r
		bc = l
		bd = n
		goto az
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a2 + 1
aA:
	e = m.Env.PyObject_Vectorcall(m, r, a0, a1, o)
	a = m.M
	if n == 0 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if e != 0 {
		goto aB
	}
	ah = 0
	bb = ah
	bc = ah
	bd = ah
az:
	t = bb
	u = 0
	v = bc
	w = d
	ar = I
	x = f
	y = h
	z = bd
	goto x
ax:
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aW {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aW + 1
aC:
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aX {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aX + 1
aD:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	r = af
	a0 = b + 64
	n = ag
	a1 = 1
	goto ay
aB:
	cV = m.G5
	if e == cV {
		cW = m.G1
		cX = m.G15
		cY = *(*int32)(unsafe.Add(a, uint32(cX)))
		m.Env.PyErr_SetString(m, cY, cW+62604)
		a = m.M
		cZ = m.G5
		al = cZ
		am = d
		an = I
		ao = f
		ap = h
		aq = 0
		goto w
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c1 = m.G16
	if c0 != c1 {
		goto aE
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c2 != 1 {
		goto aF
	}
	k = e
b:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c5 = m.G12
	if c4 == c5 {
		goto aG
	}
	B = g
	s = 0
	bn = b + 64 | 4
	bo = -2147483644
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bp = m.Env.PyObject_VectorcallDict(m, B, bn, bo, k)
	a = m.M
	if s == 0 {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto G
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto J
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	if bp != 0 {
		C = bp
		goto aa
	}
	as = aG
	goto v
M:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = bi
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	c3 = m.G16
	K = Fn1605(m, c3, b+68, -2147483647, ai)
	a = m.M
	if K != 0 {
		goto aI
	}
	al = e
	am = d
	an = 550
	ao = f
	ap = h
	aq = ai
	goto w
aF:
	J = m.Env.PyDict_Copy(m, e)
	a = m.M
	if J == 0 {
		L = e
		N = d
		O = I
		P = f
		Q = h
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		k = J
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf == 0 {
		bi = J
		goto M
	}
	k = J
	goto b
aI:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		k = K
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		k = K
		goto b
	}
	bi = K
	goto M
aG:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bj {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bj + 1
aJ:
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bk {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bk + 1
aK:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	B = aj
	s = ak
	bn = b + 64
	bo = 5
	goto aH
}
func Fn2580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, b, aj, bR, C, ak, Q, al, R, am, bS, bT, S, an, T, ao int32
	var D, bU, bV, bW, bX, bY, ap, U, V, aq, bZ, ar, as, W, n, o int32
	var b0, b1, b2, b3, at, b4, au, X, f, b5, av, b6, b7, l, aw, ax int32
	var ay, az, aA, b8, Y, b9, t, aB, aC, ca, cb, cc, aD, cd, aE, ce int32
	var aF, cf, cg, e, aG, aH, aI, ch, ci, c, aJ, Z, aK, aL, aM, aN int32
	var cj, ck, aO, E, aP, aQ, aR, aS, aT, aa, cl, cm, d, aU, aV, cn int32
	var co, cp, aW, aX, aY, cq, ab, F, aZ, j, a0, cr, ac, cs, u, a1 int32
	var a2, ct, cu, cv, a3, h, cw, cx, ad, ae, a4, a5, a6, a7, a8, v int32
	var p, a9, ba, bb, bc, bd, be, w, x, bf, g, cy, bg, cz, bh, cA int32
	var cB, i, G, bi, cC, cD, af, ag, bj, bk, bl, bm, q, y, bn, bo int32
	var cE, cF, H, bp, bq, br, bs, bt, bu, bv, bw, bx, I, by, ah, bz int32
	var bA, bB, J, ai, r, z, bC, bD, bE, bF, s, bG, k, K, bH, bI int32
	var L, bJ, bK, A, N, cG, cH, cI, O, bL, bM, P, bN, bO, bP, B int32
	var cJ int64
	_, _ = bW, cI
	bQ = m.G0
	b = bQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	cJ = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	if l3 == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto p
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto q
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 59954
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 27635
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, D+124861, b)
	a = m.M
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bN {
		goto i
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bO
	if bO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	bP = m.G1
	Fn2451(m, bP+59918, 351, bP+3214)
	a = m.M
	B = 0
e:
	m.G0 = b + 80
	return B
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		goto d
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bM
	if bM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 59954
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 27635
	cG = m.G15
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, N+124861, b+32)
	a = m.M
	goto c
P:
	A = n + 2
	goto a
Q:
	A = n + 3
	goto a
f:
	b4 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[27])))
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if av == 0 {
		goto R
	}
	b6 = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	l = b6
S:
	if l != 0 {
		goto T
	}
	s = 364
b:
	bG = m.G1
	Fn2451(m, bG+59918, s, bG+3214)
	a = m.M
U:
	k = 0
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		B = k
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bJ {
		B = k
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bK
	if bK != 0 {
		B = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = k
	goto e
r:
	ap = (2 - l2) & 3
	if ap == 0 {
		W = l2
		goto V
	}
	U = l2
	V = b + 56 + l2<<2
	aq = ap
W:
	bZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if bZ == 0 {
		A = U
		goto a
	}
	ar = U + 1
	as = aq + -1
	if as != 0 {
		U = ar
		V = V + 4
		aq = as
		goto W
	}
	W = ar
V:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = W
	o = b + 56 + W<<2
X:
	b0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if b0 == 0 {
		A = n
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if b1 != 0 {
		goto Y
	}
	A = n + 1
	goto a
M:
	bX = m.G1
	bY = Fn2537(m, l3, ak, b+64, b+56, l2, C, bX+59954)
	a = m.M
	if bY < 0 {
		goto c
	}
	goto r
p:
	if l2 != 2 {
		goto O
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto f
q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	bS = m.G1
	bT = Fn2537(m, l3, ak, b+64, b+56, l2, C, bS+59954)
	a = m.M
	if bT < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
N:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto q
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if b2 == 0 {
		goto P
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if b3 == 0 {
		goto Q
	}
	at = n + 4
	if at != 2 {
		n = at
		o = o + 16
		goto X
	}
	goto f
R:
	b7 = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	l = b7
	goto S
T:
	aw = 0
	ax = m.Env.PySequence_Contains(m, l, X)
	a = m.M
	if aw <= ax {
		goto ad
	}
	I = l
	by = 364
	ah = aw
ae:
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		goto s
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	bB = m.G1
	Fn2451(m, bB+59918, by, bB+3214)
	a = m.M
	J = 0
	if ah == J {
		k = J
		goto g
	}
	ai = J
	r = J
	z = ah
t:
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bC {
		goto u
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bD
	if bD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if r == 0 {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bE {
		goto k
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bF
	if bF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	k = ai
	goto g
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if ax != 0 {
		goto af
	}
	aA = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[28])))
	Y = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[29])))
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b8, Y, b9)
	a = m.M
	if t == 0 {
		goto ag
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		g = t
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aB + 1
	g = t
w:
	cy = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[30])))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if bh == 0 {
		goto ah
	}
	cA = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, g, bg)
	a = m.M
	i = cA
ai:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto aj
	}
	if 1073741823 < G {
		goto x
	}
	bi = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	cC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cD = m.G12
	if cC == cD {
		goto ak
	}
	q = 0
	y = i
	bn = b + 68
	bo = -2147483646
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cF
	H = Fn2440(m, y, bn, bo)
	a = m.M
	if q == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	if H != 0 {
		goto am
	}
	s = 365
	goto b
af:
	cd = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[27])))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aF == 0 {
		goto an
	}
	cf = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, f, aE)
	a = m.M
	e = cf
ao:
	aG = 367
	if e == 0 {
		s = aG
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1
ap:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = m.Env.PyObject_VectorcallMethod(m, ci, b+64, int32(-2147483647), aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto m
	}
	Z = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		aL = Z
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK
aq:
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if c == 0 {
		s = aG
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aO = 0
	E = m.Env.PyObject_VectorcallMethod(m, ck, b+64, int32(-2147483646), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if E != 0 {
		goto as
	}
	w = 368
	x = aO
h:
	bf = m.G1
	Fn2451(m, bf+59918, w, bf+3214)
	a = m.M
	ai = 0
	r = x
	z = c
	goto t
ag:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto A
	}
	ca = m.G22
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aC, cb)
	a = m.M
	if cc != 0 {
		goto at
	}
	s = 365
	goto b
A:
	aD = Fn2454(m, Y)
	a = m.M
	if aD != 0 {
		g = aD
		goto w
	}
	s = 365
	goto b
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
an:
	cg = m.Env.PyObject_GetAttr(m, f, aE)
	a = m.M
	e = cg
	goto ao
as:
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
au:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, cm, b+64, int32(-2147483647), aa)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if d == 0 {
		w = 369
		x = aa
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G14
	if cn != co {
		goto D
	}
	cp = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, d)
	a = m.M
	if cp == 0 {
		goto D
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW <= 1073741823 {
		goto av
	}
	j = d
n:
	a0 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[28])))
	ac = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[35])))
	cs = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cr, ac, cs)
	a = m.M
	if u == 0 {
		goto aw
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		h = u
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a1 + 1
	h = u
E:
	cw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cx = m.G12
	if cw == cx {
		goto ax
	}
	a8 = b + 68
	v = h
	p = 0
	a9 = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	ba = Fn2440(m, v, a8, a9)
	a = m.M
	if p == 0 {
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	if bc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if ba != 0 {
		ai = ba
		r = j
		z = c
		goto t
	}
	w = 370
	x = j
	goto h
G:
	if 1073741823 < ab {
		j = F
		goto n
	}
	aZ = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		j = F
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = F
	goto n
D:
	aY = m.Env.PySequence_List(m, d)
	a = m.M
	if aY != 0 {
		goto az
	}
	I = d
	by = 369
	ah = c
	goto ae
av:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	ab = aX
	F = d
	goto G
az:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = cq
	F = aY
	goto G
aw:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto H
	}
	ct = m.G22
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, a2, cu)
	a = m.M
	if cv != 0 {
		goto aA
	}
	w = 370
	x = j
	goto h
H:
	a3 = Fn2454(m, ac)
	a = m.M
	if a3 != 0 {
		h = a3
		goto E
	}
	w = 370
	x = j
	goto h
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
ax:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a4 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4 + 1
aB:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a5 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a5 + 1
aC:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto I
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	a8 = b + 64
	v = ad
	p = ae
	a9 = 2
	goto ay
ah:
	cB = m.Env.PyObject_GetAttr(m, g, bg)
	a = m.M
	i = cB
	goto ai
aj:
	if 1073741823 < G {
		goto J
	}
	bw = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	bx = m.G1
	Fn2451(m, bx+59918, 365, bx+3214)
	a = m.M
	goto U
ak:
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bj {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bj + 1
aD:
	bk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bk {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bk + 1
aE:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	q = ag
	y = af
	bn = b + 64
	bo = 3
	goto al
am:
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto L
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
L:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		k = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bv + 1
	k = f
	goto g
}
func Fn3658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, cd, b, ce, Z, aa, ax, ab, cf, cg, q, G, ch, ci, cj, H int32
	var ay, c, az, v, ck, ac, r, cl, aA, ad, I, cm, cn, co, aB, aC int32
	var aD, ae, aE, cp, J, s, t, cq, aF, cr, aG, cs, ct, w, af, cu int32
	var cv, cw, aH, K, aI, aJ, aK, aL, aM, aN, aO, aP, cx, aQ, cy, aR int32
	var cz, cA, x, p, ag, cB, cC, d, aS, aT, aU, aV, ah, aW, cD, cE int32
	var aX, aY, L, aZ, cF, ai, N, a0, cG, a1, aj, a2, a3, A, cH, cI int32
	var cJ, cK, ak, a4, a5, cL, cM, cN, O, a6, P, a7, al, a8, a9, am int32
	var ba, bb, B, C, D, bc, bd, e, be, bf, cO, cP, Q, y, bg, cQ int32
	var z, cR, E, bh, cS, cT, bi, bj, bk, bl, bm, bn, f, h, g, cU int32
	var bo, cV, bp, cW, cX, bq, br, bs, bt, cY, bu, cZ, bv, c0, c1, bw int32
	var bx, by, bz, bA, c2, bB, c3, bC, c4, c5, bD, bE, bF, bG, c6, bH int32
	var c7, bI, c8, c9, an, bJ, ao, bK, bL, ap, bM, bN, aq, bO, bP, R int32
	var S, T, ar, as, at, au, bQ, bR, da, db, dc, dd, de, bS, U, av int32
	var i, j, u, k, l, n, V, bT, bU, W, bV, bW, X, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, o, Y, ca, cb, cc, F int32
	var df int64
	_, _, _, _, _ = cj, co, cK, cN, de
	aw = 0
	cd = m.G0
	b = cd - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	ce = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(ce)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = df
	if l3 == aw {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto a
	}
	if Z == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 58440
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 125320
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, I+124861, b+48)
	a = m.M
a:
	cc = m.G1
	Fn3457(m, cc+58423, 344, cc+4472)
	a = m.M
	F = 0
d:
	m.G0 = b + 128
	return F
v:
	cq = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[37])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aG == 0 {
		goto M
	}
	cs = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	w = cs
N:
	if w != 0 {
		goto O
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	cu = m.G4
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = Fn3456(m, v, cv)
	a = m.M
	if cw != 0 {
		goto P
	}
	R = af
	S = 348
	T = 0
g:
	ar = 0
	i = ar
	j = R
	u = S
	k = T
	l = ar
	n = ar
b:
	Fn3459(m, v, s, J, t)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if V == 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto h
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if W == 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bV {
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bW
	if bW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto l
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b7 {
		goto o
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b8
	if b8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	b9 = m.G1
	Fn3457(m, b9+58423, u, b9+4472)
	a = m.M
	o = 0
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Y == 0 {
		F = o
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ca {
		F = o
		goto d
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb
	if cb != 0 {
		F = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	F = o
	goto d
Q:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
R:
	ae = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
S:
	cp = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	J = r
	s = ae
	t = cp
	goto v
T:
	if q == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
p:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ac = ck
U:
	r = *(*int32)(unsafe.Add(a, uint32(ac)))
	if r == 0 {
		goto V
	}
	cl = m.G5
	if r != cl {
		goto Q
	}
V:
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aA != 0 {
		ac = aA
		goto U
	}
	ad = 0
	J = ad
	s = ad
	t = ad
	goto v
t:
	if l2 != 1 {
		goto L
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	c = H
	goto p
u:
	ab = 0
	cf = m.G1
	cg = Fn3584(m, l3, l1+l2<<2, b+104, ab, b+100, l2, Z, cf+58440, ab)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cg < ab {
		goto T
	}
	if l2 != 0 {
		c = q
		goto p
	}
	if q != 0 {
		c = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G + 58440
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G + 125320
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, G+124861, b+80)
	a = m.M
	goto a
K:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	goto u
M:
	ct = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	w = ct
	goto N
e:
	av = 0
	i = d
	j = U
	u = p
	k = av
	l = av
	n = av
	goto b
q:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto w
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	da = Fn3653(m)
	a = m.M
	if da != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	db = m.G1
	dc = m.G9
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, db+53039, b+32)
	a = m.M
Y:
	bS = 0
	i = bS
	j = 0
	u = p
	k = bS
	l = y
	n = au
	goto b
P:
	aO = m.G1
	Fn3457(m, aO+58423, 348, aO+4472)
	a = m.M
	Fn3458(m, v, b+124, b+120, b+116)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + 1
Z:
	cx = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[38])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aR == 0 {
		goto aa
	}
	cz = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	x = cz
ab:
	p = 350
	if x != 0 {
		goto ac
	}
	ag = 0
	i = ag
	j = af
	u = p
	k = ag
	l = ag
	n = c
	goto b
O:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+92))
	K = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = J
	if K == 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	if s == 0 {
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if t == 0 {
		o = w
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		o = w
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		o = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = w
	goto c
aa:
	cA = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	x = cA
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	d = m.Env.PyObject_VectorcallMethod(m, cC, b+104, int32(-2147483646), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto x
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	ah = 0
	if d == 0 {
		R = ah
		S = p
		T = 0
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = m.G13
	if aW == cD {
		goto ad
	}
	cE = m.G14
	if aW != cE {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aX != 3 {
		A = aX
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aZ {
		ai = aY
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aZ + 1
	cF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = cF
af:
	N = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		a1 = ai
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a0 + 1
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = cG
ag:
	aj = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if a2 <= 1073741823 {
		a9 = a2
		am = aj
		ba = L
		bb = N
		goto A
	}
	B = aj
	C = L
	D = N
B:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		f = B
		h = C
		g = D
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd == 0 {
		bk = d
		bl = B
		bm = C
		bn = D
		goto C
	}
	f = B
	h = C
	g = D
f:
	cU = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[37])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cV)+76))
	if bp == 0 {
		goto ah
	}
	cW = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, c, bo, h)
	a = m.M
	bq = cW
ai:
	br = 0
	if br <= bq {
		goto aj
	}
	i = 0
	j = br
	u = p
	k = f
	l = h
	n = g
	goto b
C:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	f = bl
	h = bm
	g = bn
	goto f
ae:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e == 0 {
		U = ah
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(cP)+112))
	y = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if y != 0 {
		goto ak
	}
	bg = 0
	as = cO + 27635
	at = bg
	au = bg
	goto q
A:
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
	B = am
	C = ba
	D = bb
	goto B
al:
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a6 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a6 + 1
am:
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a7 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a7 + 1
an:
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741824 <= a8 {
		B = al
		C = O
		D = P
		goto B
	}
	a9 = a8
	am = al
	ba = O
	bb = P
	goto A
z:
	if A < 4 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	cH = m.G1
	cI = m.G9
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, cH+124945, b)
	a = m.M
	U = ah
	goto e
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a3 == 3 {
		goto al
	}
	A = a3
	goto z
ao:
	ak = 0
	if A < ak {
		U = ak
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	a4 = m.G1
	if A == 1 {
		goto ap
	}
	a5 = 27635
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a4 + a5
	cL = m.G9
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, a4+53039, b+16)
	a = m.M
	U = ak
	goto e
ap:
	a5 = 125320
	goto aq
ak:
	cQ = m.G1
	z = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if z == 0 {
		as = cQ + 125320
		at = 1
		au = 0
		goto q
	}
	cR = m.G1
	E = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if E == 0 {
		as = cR + 27635
		at = 2
		au = z
		goto q
	}
	bh = 0
	cS = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cT = Fn3652(m, cS, 3)
	a = m.M
	if !(bh <= cT) {
		i = bh
		j = e
		u = p
		k = E
		l = y
		n = z
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		f = E
		h = y
		g = z
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		f = E
		h = y
		g = z
		goto f
	}
	bk = e
	bl = E
	bm = y
	bn = z
	goto C
ah:
	cX = m.Env.PyObject_SetAttr(m, c, bo, h)
	a = m.M
	bq = cX
	goto ai
aj:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cY = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[40])))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cZ)+76))
	if bv == 0 {
		goto ar
	}
	c0 = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, g)
	a = m.M
	bw = c0
as:
	bx = 0
	if bx <= bw {
		goto at
	}
	by = 0
	i = by
	j = bx
	u = p
	k = f
	l = by
	n = g
	goto b
ar:
	c1 = m.Env.PyObject_SetAttr(m, c, bu, g)
	a = m.M
	bw = c1
	goto as
at:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto F
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	c2 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[41])))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(c3)+76))
	if bC == 0 {
		goto au
	}
	c4 = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, c, bB, f)
	a = m.M
	bD = c4
av:
	bE = 0
	if bD < bE {
		R = bE
		S = p
		T = f
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		goto G
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	c6 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[37])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bI == 0 {
		goto aw
	}
	c8 = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, bH)
	a = m.M
	an = c8
ax:
	if an != 0 {
		goto ay
	}
	bJ = 0
	R = bJ
	S = 351
	T = bJ
	goto g
au:
	c5 = m.Env.PyObject_SetAttr(m, c, bB, f)
	a = m.M
	bD = c5
	goto av
aw:
	c9 = m.Env.PyObject_GetAttr(m, c, bH)
	a = m.M
	an = c9
	goto ax
ay:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
H:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bM {
		goto I
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bN
	if bN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
I:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bO {
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bP
	if bP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
J:
	Fn3459(m, v, s, J, t)
	a = m.M
	o = an
	goto c
}
func Fn3659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, cd, b, ce, Z, aa, ax, ab, cf, cg, q, G, ch, ci, cj, H int32
	var ay, c, az, v, ck, ac, r, cl, aA, ad, I, cm, cn, co, aB, aC int32
	var aD, ae, aE, cp, J, s, t, cq, aF, cr, aG, cs, ct, w, af, cu int32
	var cv, cw, aH, K, aI, aJ, aK, aL, aM, aN, aO, aP, cx, aQ, cy, aR int32
	var cz, cA, x, p, ag, cB, cC, d, aS, aT, aU, aV, ah, aW, cD, cE int32
	var aX, aY, L, aZ, cF, ai, N, a0, cG, a1, aj, a2, a3, A, cH, cI int32
	var cJ, cK, ak, a4, a5, cL, cM, cN, O, a6, P, a7, al, a8, a9, am int32
	var ba, bb, B, C, D, bc, bd, e, be, bf, cO, cP, Q, y, bg, cQ int32
	var z, cR, E, bh, cS, cT, bi, bj, bk, bl, bm, bn, f, h, g, cU int32
	var bo, cV, bp, cW, cX, bq, br, bs, bt, cY, bu, cZ, bv, c0, c1, bw int32
	var bx, by, bz, bA, c2, bB, c3, bC, c4, c5, bD, bE, bF, bG, c6, bH int32
	var c7, bI, c8, c9, an, bJ, ao, bK, bL, ap, bM, bN, aq, bO, bP, R int32
	var S, T, ar, as, at, au, bQ, bR, da, db, dc, dd, de, bS, U, av int32
	var i, j, u, k, l, n, V, bT, bU, W, bV, bW, X, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, o, Y, ca, cb, cc, F int32
	var df int64
	_, _, _, _, _ = cj, co, cK, cN, de
	aw = 0
	cd = m.G0
	b = cd - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	ce = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(ce)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = df
	if l3 == aw {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto a
	}
	if Z == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 7467
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 125320
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, I+124861, b+48)
	a = m.M
a:
	cc = m.G1
	Fn3457(m, cc+7450, 353, cc+4472)
	a = m.M
	F = 0
d:
	m.G0 = b + 128
	return F
v:
	cq = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[40])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aG == 0 {
		goto M
	}
	cs = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	w = cs
N:
	if w != 0 {
		goto O
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	cu = m.G4
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = Fn3456(m, v, cv)
	a = m.M
	if cw != 0 {
		goto P
	}
	R = af
	S = 357
	T = 0
g:
	ar = 0
	i = ar
	j = R
	u = S
	k = T
	l = ar
	n = ar
b:
	Fn3459(m, v, s, J, t)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if V == 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto h
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if W == 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bV {
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bW
	if bW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto l
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b7 {
		goto o
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b8
	if b8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	b9 = m.G1
	Fn3457(m, b9+7450, u, b9+4472)
	a = m.M
	o = 0
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Y == 0 {
		F = o
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ca {
		F = o
		goto d
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb
	if cb != 0 {
		F = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	F = o
	goto d
Q:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
R:
	ae = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
S:
	cp = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	J = r
	s = ae
	t = cp
	goto v
T:
	if q == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
p:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ac = ck
U:
	r = *(*int32)(unsafe.Add(a, uint32(ac)))
	if r == 0 {
		goto V
	}
	cl = m.G5
	if r != cl {
		goto Q
	}
V:
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aA != 0 {
		ac = aA
		goto U
	}
	ad = 0
	J = ad
	s = ad
	t = ad
	goto v
t:
	if l2 != 1 {
		goto L
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	c = H
	goto p
u:
	ab = 0
	cf = m.G1
	cg = Fn3584(m, l3, l1+l2<<2, b+104, ab, b+100, l2, Z, cf+7467, ab)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cg < ab {
		goto T
	}
	if l2 != 0 {
		c = q
		goto p
	}
	if q != 0 {
		c = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G + 7467
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G + 125320
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, G+124861, b+80)
	a = m.M
	goto a
K:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	goto u
M:
	ct = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	w = ct
	goto N
e:
	av = 0
	i = d
	j = U
	u = p
	k = av
	l = av
	n = av
	goto b
q:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto w
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	da = Fn3653(m)
	a = m.M
	if da != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	db = m.G1
	dc = m.G9
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, db+53039, b+32)
	a = m.M
Y:
	bS = 0
	i = bS
	j = 0
	u = p
	k = bS
	l = y
	n = au
	goto b
P:
	aO = m.G1
	Fn3457(m, aO+7450, 357, aO+4472)
	a = m.M
	Fn3458(m, v, b+124, b+120, b+116)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + 1
Z:
	cx = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[38])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aR == 0 {
		goto aa
	}
	cz = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	x = cz
ab:
	p = 359
	if x != 0 {
		goto ac
	}
	ag = 0
	i = ag
	j = af
	u = p
	k = ag
	l = ag
	n = c
	goto b
O:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+92))
	K = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = J
	if K == 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	if s == 0 {
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if t == 0 {
		o = w
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		o = w
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		o = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = w
	goto c
aa:
	cA = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	x = cA
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	d = m.Env.PyObject_VectorcallMethod(m, cC, b+104, int32(-2147483646), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto x
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	ah = 0
	if d == 0 {
		R = ah
		S = p
		T = 0
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = m.G13
	if aW == cD {
		goto ad
	}
	cE = m.G14
	if aW != cE {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aX != 3 {
		A = aX
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aZ {
		ai = aY
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aZ + 1
	cF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = cF
af:
	N = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		a1 = ai
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a0 + 1
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = cG
ag:
	aj = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if a2 <= 1073741823 {
		a9 = a2
		am = aj
		ba = L
		bb = N
		goto A
	}
	B = aj
	C = L
	D = N
B:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		f = B
		h = C
		g = D
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd == 0 {
		bk = d
		bl = B
		bm = C
		bn = D
		goto C
	}
	f = B
	h = C
	g = D
f:
	cU = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[37])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cV)+76))
	if bp == 0 {
		goto ah
	}
	cW = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, c, bo, h)
	a = m.M
	bq = cW
ai:
	br = 0
	if br <= bq {
		goto aj
	}
	i = 0
	j = br
	u = p
	k = f
	l = h
	n = g
	goto b
C:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	f = bl
	h = bm
	g = bn
	goto f
ae:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e == 0 {
		U = ah
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(cP)+112))
	y = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if y != 0 {
		goto ak
	}
	bg = 0
	as = cO + 27635
	at = bg
	au = bg
	goto q
A:
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
	B = am
	C = ba
	D = bb
	goto B
al:
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a6 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a6 + 1
am:
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a7 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a7 + 1
an:
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741824 <= a8 {
		B = al
		C = O
		D = P
		goto B
	}
	a9 = a8
	am = al
	ba = O
	bb = P
	goto A
z:
	if A < 4 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	cH = m.G1
	cI = m.G9
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, cH+124945, b)
	a = m.M
	U = ah
	goto e
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a3 == 3 {
		goto al
	}
	A = a3
	goto z
ao:
	ak = 0
	if A < ak {
		U = ak
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	a4 = m.G1
	if A == 1 {
		goto ap
	}
	a5 = 27635
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a4 + a5
	cL = m.G9
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, a4+53039, b+16)
	a = m.M
	U = ak
	goto e
ap:
	a5 = 125320
	goto aq
ak:
	cQ = m.G1
	z = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if z == 0 {
		as = cQ + 125320
		at = 1
		au = 0
		goto q
	}
	cR = m.G1
	E = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if E == 0 {
		as = cR + 27635
		at = 2
		au = z
		goto q
	}
	bh = 0
	cS = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cT = Fn3652(m, cS, 3)
	a = m.M
	if !(bh <= cT) {
		i = bh
		j = e
		u = p
		k = E
		l = y
		n = z
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		f = E
		h = y
		g = z
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		f = E
		h = y
		g = z
		goto f
	}
	bk = e
	bl = E
	bm = y
	bn = z
	goto C
ah:
	cX = m.Env.PyObject_SetAttr(m, c, bo, h)
	a = m.M
	bq = cX
	goto ai
aj:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cY = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[40])))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cZ)+76))
	if bv == 0 {
		goto ar
	}
	c0 = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, g)
	a = m.M
	bw = c0
as:
	bx = 0
	if bx <= bw {
		goto at
	}
	by = 0
	i = by
	j = bx
	u = p
	k = f
	l = by
	n = g
	goto b
ar:
	c1 = m.Env.PyObject_SetAttr(m, c, bu, g)
	a = m.M
	bw = c1
	goto as
at:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto F
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	c2 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[41])))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(c3)+76))
	if bC == 0 {
		goto au
	}
	c4 = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, c, bB, f)
	a = m.M
	bD = c4
av:
	bE = 0
	if bD < bE {
		R = bE
		S = p
		T = f
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		goto G
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	c6 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[40])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bI == 0 {
		goto aw
	}
	c8 = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, bH)
	a = m.M
	an = c8
ax:
	if an != 0 {
		goto ay
	}
	bJ = 0
	R = bJ
	S = 360
	T = bJ
	goto g
au:
	c5 = m.Env.PyObject_SetAttr(m, c, bB, f)
	a = m.M
	bD = c5
	goto av
aw:
	c9 = m.Env.PyObject_GetAttr(m, c, bH)
	a = m.M
	an = c9
	goto ax
ay:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
H:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bM {
		goto I
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bN
	if bN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
I:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bO {
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bP
	if bP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
J:
	Fn3459(m, v, s, J, t)
	a = m.M
	o = an
	goto c
}
func Fn3660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, cd, b, ce, Z, aa, ax, ab, cf, cg, q, G, ch, ci, cj, H int32
	var ay, c, az, v, ck, ac, r, cl, aA, ad, I, cm, cn, co, aB, aC int32
	var aD, ae, aE, cp, J, s, t, cq, aF, cr, aG, cs, ct, w, af, cu int32
	var cv, cw, aH, K, aI, aJ, aK, aL, aM, aN, aO, aP, cx, aQ, cy, aR int32
	var cz, cA, x, p, ag, cB, cC, d, aS, aT, aU, aV, ah, aW, cD, cE int32
	var aX, aY, L, aZ, cF, ai, N, a0, cG, a1, aj, a2, a3, A, cH, cI int32
	var cJ, cK, ak, a4, a5, cL, cM, cN, O, a6, P, a7, al, a8, a9, am int32
	var ba, bb, B, C, D, bc, bd, e, be, bf, cO, cP, Q, y, bg, cQ int32
	var z, cR, E, bh, cS, cT, bi, bj, bk, bl, bm, bn, f, h, g, cU int32
	var bo, cV, bp, cW, cX, bq, br, bs, bt, cY, bu, cZ, bv, c0, c1, bw int32
	var bx, by, bz, bA, c2, bB, c3, bC, c4, c5, bD, bE, bF, bG, c6, bH int32
	var c7, bI, c8, c9, an, bJ, ao, bK, bL, ap, bM, bN, aq, bO, bP, R int32
	var S, T, ar, as, at, au, bQ, bR, da, db, dc, dd, de, bS, U, av int32
	var i, j, u, k, l, n, V, bT, bU, W, bV, bW, X, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, o, Y, ca, cb, cc, F int32
	var df int64
	_, _, _, _, _ = cj, co, cK, cN, de
	aw = 0
	cd = m.G0
	b = cd - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	ce = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(ce)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = df
	if l3 == aw {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto a
	}
	if Z == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 51579
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 125320
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, I+124861, b+48)
	a = m.M
a:
	cc = m.G1
	Fn3457(m, cc+51562, 362, cc+4472)
	a = m.M
	F = 0
d:
	m.G0 = b + 128
	return F
v:
	cq = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[41])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aG == 0 {
		goto M
	}
	cs = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	w = cs
N:
	if w != 0 {
		goto O
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	cu = m.G4
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = Fn3456(m, v, cv)
	a = m.M
	if cw != 0 {
		goto P
	}
	R = af
	S = 365
	T = 0
g:
	ar = 0
	i = ar
	j = R
	u = S
	k = T
	l = ar
	n = ar
b:
	Fn3459(m, v, s, J, t)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if V == 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto h
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if W == 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bV {
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bW
	if bW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto l
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b7 {
		goto o
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b8
	if b8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	b9 = m.G1
	Fn3457(m, b9+51562, u, b9+4472)
	a = m.M
	o = 0
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Y == 0 {
		F = o
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ca {
		F = o
		goto d
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb
	if cb != 0 {
		F = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	F = o
	goto d
Q:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
R:
	ae = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
S:
	cp = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	J = r
	s = ae
	t = cp
	goto v
T:
	if q == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
p:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ac = ck
U:
	r = *(*int32)(unsafe.Add(a, uint32(ac)))
	if r == 0 {
		goto V
	}
	cl = m.G5
	if r != cl {
		goto Q
	}
V:
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aA != 0 {
		ac = aA
		goto U
	}
	ad = 0
	J = ad
	s = ad
	t = ad
	goto v
t:
	if l2 != 1 {
		goto L
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	c = H
	goto p
u:
	ab = 0
	cf = m.G1
	cg = Fn3584(m, l3, l1+l2<<2, b+104, ab, b+100, l2, Z, cf+51579, ab)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cg < ab {
		goto T
	}
	if l2 != 0 {
		c = q
		goto p
	}
	if q != 0 {
		c = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G + 51579
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G + 125320
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, G+124861, b+80)
	a = m.M
	goto a
K:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	goto u
M:
	ct = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	w = ct
	goto N
e:
	av = 0
	i = d
	j = U
	u = p
	k = av
	l = av
	n = av
	goto b
q:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto w
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	da = Fn3653(m)
	a = m.M
	if da != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	db = m.G1
	dc = m.G9
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, db+53039, b+32)
	a = m.M
Y:
	bS = 0
	i = bS
	j = 0
	u = p
	k = bS
	l = y
	n = au
	goto b
P:
	aO = m.G1
	Fn3457(m, aO+51562, 365, aO+4472)
	a = m.M
	Fn3458(m, v, b+124, b+120, b+116)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + 1
Z:
	cx = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[38])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aR == 0 {
		goto aa
	}
	cz = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	x = cz
ab:
	p = 367
	if x != 0 {
		goto ac
	}
	ag = 0
	i = ag
	j = af
	u = p
	k = ag
	l = ag
	n = c
	goto b
O:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+92))
	K = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = J
	if K == 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	if s == 0 {
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if t == 0 {
		o = w
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		o = w
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		o = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = w
	goto c
aa:
	cA = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	x = cA
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	d = m.Env.PyObject_VectorcallMethod(m, cC, b+104, int32(-2147483646), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto x
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	ah = 0
	if d == 0 {
		R = ah
		S = p
		T = 0
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = m.G13
	if aW == cD {
		goto ad
	}
	cE = m.G14
	if aW != cE {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aX != 3 {
		A = aX
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aZ {
		ai = aY
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aZ + 1
	cF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = cF
af:
	N = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		a1 = ai
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a0 + 1
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = cG
ag:
	aj = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if a2 <= 1073741823 {
		a9 = a2
		am = aj
		ba = L
		bb = N
		goto A
	}
	B = aj
	C = L
	D = N
B:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		f = B
		h = C
		g = D
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd == 0 {
		bk = d
		bl = B
		bm = C
		bn = D
		goto C
	}
	f = B
	h = C
	g = D
f:
	cU = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[37])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cV)+76))
	if bp == 0 {
		goto ah
	}
	cW = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, c, bo, h)
	a = m.M
	bq = cW
ai:
	br = 0
	if br <= bq {
		goto aj
	}
	i = 0
	j = br
	u = p
	k = f
	l = h
	n = g
	goto b
C:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	f = bl
	h = bm
	g = bn
	goto f
ae:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e == 0 {
		U = ah
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(cP)+112))
	y = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if y != 0 {
		goto ak
	}
	bg = 0
	as = cO + 27635
	at = bg
	au = bg
	goto q
A:
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
	B = am
	C = ba
	D = bb
	goto B
al:
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a6 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a6 + 1
am:
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a7 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a7 + 1
an:
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741824 <= a8 {
		B = al
		C = O
		D = P
		goto B
	}
	a9 = a8
	am = al
	ba = O
	bb = P
	goto A
z:
	if A < 4 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	cH = m.G1
	cI = m.G9
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, cH+124945, b)
	a = m.M
	U = ah
	goto e
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a3 == 3 {
		goto al
	}
	A = a3
	goto z
ao:
	ak = 0
	if A < ak {
		U = ak
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	a4 = m.G1
	if A == 1 {
		goto ap
	}
	a5 = 27635
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a4 + a5
	cL = m.G9
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, a4+53039, b+16)
	a = m.M
	U = ak
	goto e
ap:
	a5 = 125320
	goto aq
ak:
	cQ = m.G1
	z = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if z == 0 {
		as = cQ + 125320
		at = 1
		au = 0
		goto q
	}
	cR = m.G1
	E = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if E == 0 {
		as = cR + 27635
		at = 2
		au = z
		goto q
	}
	bh = 0
	cS = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cT = Fn3652(m, cS, 3)
	a = m.M
	if !(bh <= cT) {
		i = bh
		j = e
		u = p
		k = E
		l = y
		n = z
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		f = E
		h = y
		g = z
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		f = E
		h = y
		g = z
		goto f
	}
	bk = e
	bl = E
	bm = y
	bn = z
	goto C
ah:
	cX = m.Env.PyObject_SetAttr(m, c, bo, h)
	a = m.M
	bq = cX
	goto ai
aj:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cY = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[40])))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cZ)+76))
	if bv == 0 {
		goto ar
	}
	c0 = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, g)
	a = m.M
	bw = c0
as:
	bx = 0
	if bx <= bw {
		goto at
	}
	by = 0
	i = by
	j = bx
	u = p
	k = f
	l = by
	n = g
	goto b
ar:
	c1 = m.Env.PyObject_SetAttr(m, c, bu, g)
	a = m.M
	bw = c1
	goto as
at:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto F
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	c2 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[41])))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(c3)+76))
	if bC == 0 {
		goto au
	}
	c4 = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, c, bB, f)
	a = m.M
	bD = c4
av:
	bE = 0
	if bD < bE {
		R = bE
		S = p
		T = f
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		goto G
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	c6 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[41])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bI == 0 {
		goto aw
	}
	c8 = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, bH)
	a = m.M
	an = c8
ax:
	if an != 0 {
		goto ay
	}
	bJ = 0
	R = bJ
	S = 368
	T = bJ
	goto g
au:
	c5 = m.Env.PyObject_SetAttr(m, c, bB, f)
	a = m.M
	bD = c5
	goto av
aw:
	c9 = m.Env.PyObject_GetAttr(m, c, bH)
	a = m.M
	an = c9
	goto ax
ay:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
H:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bM {
		goto I
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bN
	if bN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
I:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bO {
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bP
	if bP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
J:
	Fn3459(m, v, s, J, t)
	a = m.M
	o = an
	goto c
}
func Fn4421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, cq, b, cr, ao, ap, aP, cs, ct, q, Q, cu, cv, cw, R, aQ int32
	var g, aR, B, cx, cy, e, aS, aT, S, cz, cA, cB, aU, aV, cC, aW int32
	var cD, aX, cE, cF, n, aY, aZ, aq, h, T, a0, a1, r, cG, ar, s int32
	var cH, a2, as, a3, at, a4, cI, i, U, j, cJ, a5, cK, a6, cL, cM int32
	var d, cN, cO, cP, a7, cQ, cR, H, I, a8, a9, au, av, ba, bb, t int32
	var o, V, W, X, bc, bd, be, bf, bg, bh, cS, bi, cT, bj, Y, bk int32
	var bl, bm, bn, bo, cU, bp, cV, bq, cW, cX, Z, br, bs, bt, cY, bu int32
	var cZ, bv, c0, c1, c, aw, bw, bx, c2, c3, by, bz, bA, aa, c4, bB int32
	var ax, bC, u, bD, f, ay, ab, k, l, c5, c6, bE, c7, az, bF, aA int32
	var bG, bH, aB, aC, bI, bJ, c8, c9, da, bK, bL, bM, bN, bO, bP, C int32
	var ac, bQ, bR, bS, db, dc, J, K, bT, bU, aD, aE, bV, bW, v, p int32
	var ad, ae, af, bX, bY, bZ, b0, b1, b2, L, N, O, b3, b4, aF, ag int32
	var aG, b5, ah, b6, b7, b8, b9, ca, cb, aH, aI, aJ, aK, aL, aM, aN int32
	var D, E, F, G, ai, aj, ak, al, am, cc, w, x, y, z, A, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, an, cn, co, cp, P int32
	var dd int64
	_, _ = cw, cB
	aO = 0
	cq = m.G0
	b = cq - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	cr = m.G1
	dd = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dd
	if l3 == aO {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto a
	}
	if ao == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 26009
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 125320
	cz = m.G15
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, S+124861, b)
	a = m.M
a:
	cp = m.G1
	Fn4121(m, cp+25991, 1810, cp+3506)
	a = m.M
	P = 0
c:
	m.G0 = b + 64
	return P
d:
	if e == 0 {
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto h
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if z == 0 {
		goto i
	}
	cf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cf {
		goto i
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cg
	if cg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	if x == 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ch {
		goto j
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ci
	if ci != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cj {
		goto k
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	if ck != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cl {
		goto l
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cm
	if cm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if an == 0 {
		P = A
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cn {
		P = A
		goto c
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = co
	if co != 0 {
		P = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	P = A
	goto c
e:
	cc = m.G1
	Fn4121(m, cc+25991, am, cc+3506)
	a = m.M
	w = ai
	x = aj
	y = ak
	z = al
	A = 0
	goto d
P:
	h = Fn4131(m, n, -1, 1)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if h == 0 {
		goto Q
	}
	if 1073741823 < T {
		goto D
	}
	a0 = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	a1 = b + 60
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(r)+92))
	ar = cG
R:
	s = *(*int32)(unsafe.Add(a, uint32(ar)))
	if s == 0 {
		goto S
	}
	cH = m.G5
	if s != cH {
		goto T
	}
S:
	a2 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if a2 != 0 {
		ar = a2
		goto R
	}
	as = 0
	i = as
	U = as
	j = as
U:
	cJ = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[43])))
	cK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if a6 == 0 {
		goto V
	}
	cL = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, h, a5)
	a = m.M
	d = cL
W:
	if d != 0 {
		goto X
	}
	cN = m.G4
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = Fn4120(m, r, cO)
	a = m.M
	if cP != 0 {
		goto Y
	}
	aG = 1814
Z:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = U
	if ah == 0 {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b6 {
		goto m
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b7
	if b7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b8 {
		goto n
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b9
	if b9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if i == 0 {
		aN = B
		goto o
	}
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		aN = B
		goto o
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	aH = 0
	if cb != 0 {
		aN = aH
		goto o
	}
	aI = i
	aJ = aH
	aK = d
	aL = aH
	aM = aG
E:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	D = aJ
	E = aK
	F = aL
	G = aM
b:
	ai = D
	aj = E
	ak = F
	al = h
	am = G
	goto e
F:
	aq = 0
	ai = aq
	aj = aq
	ak = B
	al = aq
	am = aZ
	goto e
aa:
	cC = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[44])))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aX == 0 {
		goto ab
	}
	cE = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, g, aW)
	a = m.M
	n = cE
ac:
	aY = 1812
	if n != 0 {
		goto P
	}
	aZ = aY
	goto F
ad:
	if q == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
p:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aR + 1
ae:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	e = m.Env.PyObject_VectorcallMethod(m, cy, b+56, int32(-2147483647), B)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto G
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	if e != 0 {
		goto aa
	}
	aZ = 1811
	goto F
B:
	if l2 != 1 {
		goto O
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aQ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aQ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	g = R
	goto p
C:
	cs = m.G1
	ct = Fn4214(m, l3, l1+l2<<2, b+56, b+52, l2, ao, cs+26009)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ct < 0 {
		goto ad
	}
	if l2 != 0 {
		g = q
		goto p
	}
	if q != 0 {
		g = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 26009
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 125320
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, Q+124861, b+32)
	a = m.M
	goto a
N:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aP + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	goto C
ab:
	cF = m.Env.PyObject_GetAttr(m, g, aW)
	a = m.M
	n = cF
	goto ac
o:
	D = 0
	E = d
	F = aN
	G = aG
	goto b
f:
	w = 0
	x = d
	y = bo
	z = h
	A = ag
	goto d
q:
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		D = c
		E = aw
		F = N
		G = O
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b4
	aF = 0
	if b4 == aF {
		aI = L
		aJ = c
		aK = aF
		aL = N
		aM = O
		goto E
	}
	D = c
	E = aF
	F = N
	G = O
	goto b
r:
	k = 0
	l = ay
s:
	if ab != 0 {
		goto ah
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c6 = m.G14
	bE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c5 != c6 {
		goto ai
	}
	if bE <= l {
		goto g
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c7+l<<2)))
	bF = *(*int32)(unsafe.Add(a, uint32(az)))
	if bF < 1073741824 {
		bH = bF
		aB = az
		goto H
	}
	aC = az
I:
	C = aC
	ac = l + 1
aj:
	if k == 0 {
		goto t
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto t
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	if bR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
ak:
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = m.G12
	if db == dc {
		goto al
	}
	v = c
	p = 0
	ad = -2147483647
	ae = a1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	af = Fn4130(m, v, ae, ad)
	a = m.M
	if p == 0 {
		goto v
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto v
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bY
	if bY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	bZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bZ {
		goto J
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b0
	if b0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
J:
	if af != 0 {
		goto am
	}
	L = f
	N = C
	O = 1825
	goto q
Q:
	ax = 0
	if 1073741823 < T {
		ai = ax
		aj = ax
		ak = B
		al = ax
		am = aY
		goto e
	}
	bC = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	u = 0
	bD = 1812
	if bC != 0 {
		ai = u
		aj = u
		ak = u
		al = u
		am = bD
		goto e
	}
	aI = n
	aJ = u
	aK = u
	aL = u
	aM = bD
	goto E
T:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a3 + 1
an:
	at = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a4 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a4 + 1
ao:
	cI = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	i = cI
	U = s
	j = at
	goto U
V:
	cM = m.Env.PyObject_GetAttr(m, h, a5)
	a = m.M
	d = cM
	goto W
Y:
	Z = *(*int32)(unsafe.Add(a, uint32(r)+88))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = br
	if Z == br {
		goto w
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bs {
		goto w
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bt
	if bt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	Fn4123(m, r, j, U, i)
	a = m.M
	cY = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[46])))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if bv == 0 {
		goto ap
	}
	c0 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, h, bu)
	a = m.M
	c = c0
aq:
	aw = 0
	if c != 0 {
		goto ar
	}
	bw = 0
	D = bw
	E = aw
	F = bw
	G = 1823
	goto b
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a7 + 1
as:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cR = m.G12
	if cQ == cR {
		goto at
	}
	t = d
	o = 0
	V = a1
	W = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	X = Fn4130(m, t, V, W)
	a = m.M
	if o == 0 {
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto K
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	if bf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	if X != 0 {
		goto au
	}
	aG = 1818
	goto Z
at:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a8 + 1
av:
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a9 + 1
aw:
	au = 2
	av = b + 56
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		t = H
		o = I
		V = av
		W = au
		goto x
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		t = H
		o = I
		V = av
		W = au
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = H
	o = I
	V = av
	W = au
	goto x
au:
	bg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bg {
		goto L
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bh
	if bh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	cS = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < bi {
		goto ax
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = bi + 1
ax:
	bj = *(*int32)(unsafe.Add(a, uint32(r)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = U
	if Y == 0 {
		goto z
	}
	bk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bk {
		goto z
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bl
	if bl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	if j == 0 {
		goto A
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto A
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	bo = 0
	cU = m.G5
	if i == bo {
		ag = cU
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	cV = m.G5
	if 1073741823 < bp {
		ag = cV
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	cW = m.G5
	if bq != 0 {
		ag = cW
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	cX = m.G5
	ag = cX
	goto f
ap:
	c1 = m.Env.PyObject_GetAttr(m, h, bu)
	a = m.M
	c = c1
	goto aq
ar:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c2 = m.G14
	if bx == c2 {
		goto ay
	}
	c3 = m.G13
	if bx != c3 {
		goto az
	}
ay:
	by = 0
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		f = e
		ay = by
		ab = by
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bz + 1
	bA = 0
	f = e
	ay = bA
	ab = bA
	goto r
az:
	aa = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if aa == 0 {
		D = c
		E = aw
		F = 0
		G = 1824
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(c4)+112))
	if bB != 0 {
		f = aa
		ay = -1
		ab = bB
		goto r
	}
	L = aa
	N = 0
	O = 1824
	goto q
g:
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bK {
		goto M
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bL
	if bL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	bM = 0
	bN = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if bO <= 1073741823 {
		goto aA
	}
	w = c
	x = bM
	y = k
	z = h
	A = bN
	goto d
ah:
	bI = m.T0[ab].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if bI != 0 {
		C = bI
		ac = l
		goto aj
	}
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto g
	}
	c8 = m.G25
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = Fn4159(m, bJ, c9)
	a = m.M
	if da != 0 {
		goto aB
	}
	L = f
	N = k
	O = 1824
	goto q
H:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bH + 1
	aC = aB
	goto I
ai:
	if bE <= l {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f+16+l<<2)))
	bG = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bG {
		aC = aA
		goto I
	}
	bH = bG
	aB = aA
	goto H
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aA:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO + 1
	w = c
	x = bM
	y = k
	z = h
	A = bP
	goto d
al:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bT {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bT + 1
aC:
	bU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bU {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bU + 1
aD:
	aD = 2
	aE = b + 56
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		v = J
		p = K
		ad = aD
		ae = aE
		goto u
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		v = J
		p = K
		ad = aD
		ae = aE
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	v = J
	p = K
	ad = aD
	ae = aE
	goto u
am:
	b1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b1 {
		k = C
		l = ac
		goto s
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b2
	if b2 != 0 {
		k = C
		l = ac
		goto s
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	k = C
	l = ac
	goto s
}
func Fn4601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bZ, b, aj, Q, R, ak, S, al, b0, b1, am, b2, an, b3, ao int32
	var E, b4, T, b5, U, ap, V, aq, b6, ar, b7, as, F, b8, b9, ca int32
	var h, cb, at, d, cc, cd, ce, au, av, cf, aw, cg, W, ch, t, ax int32
	var ay, ci, cj, ck, az, cl, X, cm, u, aA, aB, cn, co, cp, aC, e int32
	var aD, cq, Y, cr, v, aE, aF, cs, ct, cu, aG, o, cv, cw, w, x int32
	var aH, aI, Z, aa, aJ, aK, i, j, G, H, k, aL, aM, aN, aO, aP int32
	var aQ, cx, aR, cy, aS, cz, cA, aT, aU, aV, aW, aX, aY, g, cB, cC int32
	var ab, ac, aZ, a0, a1, a2, y, a3, p, a4, l, a5, a6, a7, a8, cD int32
	var a9, cE, ba, cF, cG, bb, bc, bd, be, bf, cH, ad, cI, z, bg, bh int32
	var cJ, cK, cL, bi, f, cM, bj, cN, bk, cO, cP, q, cQ, cR, ae, af int32
	var bl, bm, bn, bo, A, r, bp, bq, n, br, bs, bt, bu, bv, bw, cS int32
	var bx, cT, by, cU, cV, bz, bA, bB, bC, bD, bE, bF, bG, bH, B, C int32
	var bI, bJ, ag, ah, c, bK, s, I, bL, bM, J, bN, bO, K, bP, bQ int32
	var bR, L, cW, cX, cY, N, bS, bT, O, bU, bV, P, bW, bX, bY, D int32
	var cZ, c0 int64
	_, _ = ca, cY
	ai = 0
	bZ = m.G0
	b = bZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aj = m.G1
	cZ = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c0
	if l3 == ai {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto f
	}
	if Q == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 27635
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, F+124861, b)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bU {
		goto g
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bV
	if bV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		goto h
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bX
	if bX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	bY = m.G1
	Fn4518(m, bY+91066, 140, bY+3249)
	a = m.M
	D = 0
d:
	m.G0 = b + 96
	return D
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bS {
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bT
	if bT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 27635
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, L+124861, b+32)
	a = m.M
	goto f
e:
	cb = m.G18
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h == cb {
		goto u
	}
	cc = m.G17
	if h == cc {
		goto u
	}
	cd = m.G5
	if h != cd {
		goto P
	}
u:
	ce = m.G18
	av = base.B2i32(h == ce)
Q:
	cf = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[49])))
	if av == 0 {
		goto R
	}
	cg = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[54])))
	ch = *(*int32)(unsafe.Add(a, uint32(W)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, aw, W, ch)
	a = m.M
	if t == 0 {
		goto S
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		g = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ax + 1
	g = t
v:
	cB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cC = m.G12
	if cB == cC {
		goto T
	}
	y = g
	a3 = b + 68
	p = 0
	a4 = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	l = Fn4517(m, y, a3, a4)
	a = m.M
	if p == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a6
	if a6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	if l != 0 {
		goto V
	}
	c = 142
a:
	bK = m.G1
	Fn4518(m, bK+91066, c, bK+3249)
	a = m.M
	s = 0
x:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bL {
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bM
	if bM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		goto k
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bO
	if bO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		D = s
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bP {
		D = s
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	if bQ != 0 {
		D = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	D = s
	goto d
q:
	if l2 != 2 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aq + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	b6 = m.G18
	ar = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ar {
		goto Y
	}
	b7 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b7))) = ar + 1
Y:
	as = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	h = as
	goto e
r:
	b0 = m.G1
	b1 = Fn4602(m, l3, l1+l2<<2, b+64, b+80, l2, Q, b0+94045)
	a = m.M
	if b1 < 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am != 0 {
		E = am
		goto Z
	}
	b2 = m.G18
	an = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < an {
		goto aa
	}
	b3 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b3))) = an + 1
aa:
	ao = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	E = ao
Z:
	if 1 < uint32(l2) {
		h = E
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if b4 == 0 {
		bR = l2
		goto t
	}
	T = l2 + 1
	if T == 2 {
		h = E
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b+80+T<<2)))
	if b5 == 0 {
		bR = T
		goto t
	}
	h = E
	goto e
s:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	goto r
N:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	goto s
P:
	au = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= au {
		av = au
		goto Q
	}
	c = 141
	goto a
l:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	c = ag
	goto a
m:
	bI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bI {
		c = B
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bJ
	if bJ != 0 {
		c = B
		goto a
	}
	ag = B
	ah = C
	goto l
b:
	bf = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[49])))
	ad = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[53])))
	cI = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cH, ad, cI)
	a = m.M
	if z == 0 {
		goto ad
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		f = z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bg + 1
	f = z
y:
	cM = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[52])))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bk == 0 {
		goto ae
	}
	cO = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, d, bj)
	a = m.M
	q = cO
af:
	if q == 0 {
		goto ag
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cR = m.G12
	if cQ == cR {
		goto ah
	}
	A = f
	r = 0
	bp = b + 68
	bq = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	n = Fn4517(m, A, bp, bq)
	a = m.M
	if r == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < br {
		goto n
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bs
	if bs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		goto z
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bv {
		goto A
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bw
	if bw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	if n != 0 {
		goto aj
	}
	c = 145
	goto a
B:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto b
R:
	cl = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[50])))
	cm = *(*int32)(unsafe.Add(a, uint32(X)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, aw, X, cm)
	a = m.M
	if u == 0 {
		goto ak
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		e = u
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
	e = u
C:
	aD = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[49])))
	Y = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[51])))
	cr = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cq, Y, cr)
	a = m.M
	if v == 0 {
		goto al
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		o = v
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aE + 1
	o = v
D:
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cw = m.G12
	if cv == cw {
		goto am
	}
	i = 0
	j = e
	G = b + 68
	H = -2147483646
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	k = Fn4517(m, j, G, H)
	a = m.M
	if i == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto F
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if k != 0 {
		goto an
	}
	c = 144
	goto a
S:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto G
	}
	ci = m.G22
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, ay, cj)
	a = m.M
	if ck != 0 {
		goto ao
	}
	c = 142
	goto a
G:
	az = Fn4521(m, W)
	a = m.M
	if az != 0 {
		g = az
		goto v
	}
	c = 142
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ak:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto H
	}
	cn = m.G22
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aB, co)
	a = m.M
	if cp != 0 {
		goto ap
	}
	c = 144
	goto a
H:
	aC = Fn4521(m, X)
	a = m.M
	if aC != 0 {
		e = aC
		goto C
	}
	c = 144
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
I:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if aW <= 1073741823 {
		goto aq
	}
	c = 144
	goto a
al:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto ar
	}
	cs = m.G22
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aF, ct)
	a = m.M
	if cu == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	aG = Fn4521(m, Y)
	a = m.M
	if aG == 0 {
		goto I
	}
	o = aG
	goto D
am:
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aH + 1
as:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aI + 1
at:
	Z = 3
	aa = b + 64
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		i = x
		j = w
		G = aa
		H = Z
		goto o
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		i = x
		j = w
		G = aa
		H = Z
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = x
	j = w
	G = aa
	H = Z
	goto o
an:
	cx = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[52])))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cy)+76))
	if aS == 0 {
		goto au
	}
	cz = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, d, aR, k)
	a = m.M
	aT = cz
av:
	if 0 <= aT {
		goto aw
	}
	B = 144
	C = k
	goto m
au:
	cA = m.Env.PyObject_SetAttr(m, d, aR, k)
	a = m.M
	aT = cA
	goto av
aw:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		goto b
	}
	be = k
	goto B
aq:
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	aY = 144
	if aX == 0 {
		ag = aY
		ah = e
		goto l
	}
	c = aY
	goto a
T:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aZ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aZ + 1
ax:
	a0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a0 + 1
ay:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto J
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	y = ab
	a3 = b + 64
	p = ac
	a4 = 2
	goto U
V:
	cD = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[52])))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cE)+76))
	if ba == 0 {
		goto az
	}
	cF = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, d, a9, l)
	a = m.M
	bb = cF
aA:
	if 0 <= bb {
		goto aB
	}
	B = 142
	C = l
	goto m
az:
	cG = m.Env.PyObject_SetAttr(m, d, a9, l)
	a = m.M
	bb = cG
	goto aA
aB:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto b
	}
	be = l
	goto B
ad:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto K
	}
	cJ = m.G22
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, bh, cK)
	a = m.M
	if cL != 0 {
		goto aC
	}
	c = 145
	goto a
K:
	bi = Fn4521(m, ad)
	a = m.M
	if bi != 0 {
		f = bi
		goto y
	}
	c = 145
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ae:
	cP = m.Env.PyObject_GetAttr(m, d, bj)
	a = m.M
	q = cP
	goto af
ag:
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if bF <= 1073741823 {
		goto aD
	}
	c = 145
	goto a
ah:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bl {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bl + 1
aE:
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bm {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bm + 1
aF:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	A = ae
	r = af
	bp = b + 64
	bq = 2
	goto ai
aj:
	cS = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[55])))
	cT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = *(*int32)(unsafe.Add(a, uint32(cT)+76))
	if by == 0 {
		goto aG
	}
	cU = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, d, bx, n)
	a = m.M
	bz = cU
aH:
	if 0 <= bz {
		goto aI
	}
	B = 145
	C = n
	goto m
aG:
	cV = m.Env.PyObject_SetAttr(m, d, bx, n)
	a = m.M
	bz = cV
	goto aH
aI:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		s = bC
		goto x
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	s = bE
	goto x
aD:
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	bH = 145
	if bG != 0 {
		c = bH
		goto a
	}
	ag = bH
	ah = f
	goto l
}
func Fn5529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, ci, b, aw, ae, af, ax, ag, ay, ah, az, cj, ck, aA, cl, aB int32
	var cm, aC, H, cn, ai, co, I, aD, aj, ak, aE, al, aF, cp, aG, cq int32
	var aH, t, cr, aI, aJ, cs, ct, cu, u, h, cv, aK, aL, cw, am, cx int32
	var v, aM, aN, cy, cz, cA, aO, an, j, cB, cC, J, ao, aP, aQ, aR int32
	var aS, w, d, aT, aU, cD, k, aV, c, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, cE, a8, cF, cG, cH, a9, cI, cJ, ba, cK, bb int32
	var bc, bd, be, o, bf, bg, cL, cM, ap, aq, bh, bi, cN, K, L, x int32
	var ar, as, bj, bk, bl, bm, bn, bo, l, bp, bq, at, e, f, cO, n int32
	var br, bs, bt, g, bu, bv, cP, bw, cQ, bx, cR, cS, p, by, bz, bA int32
	var cT, bB, bC, bD, bE, bF, cU, cV, cW, cX, i, bG, cY, bH, cZ, bI int32
	var c0, c1, bJ, bK, bL, bM, bN, bO, bP, bQ, N, O, P, Q, bR, bS int32
	var y, z, A, B, R, bT, bU, S, T, U, au, V, bV, bW, bX, av int32
	var C, D, E, F, bY, bZ, q, r, s, b0, b1, b2, b3, W, b4, b5 int32
	var X, b6, b7, Y, b8, b9, ca, Z, c2, c3, c4, aa, cb, cc, ab, cd int32
	var ce, ac, cf, cg, ch, G int32
	var c5, c6 int64
	_, _, _, _ = cr, cu, cH, c4
	ad = 0
	ci = m.G0
	b = ci - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aw = m.G1
	c5 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c6
	if l3 == ad {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto g
	}
	if ae == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 22041
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27635
	cr = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto S
	}
	aI = t + 6745
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	if l2 < 2 {
		goto U
	}
	aJ = 3
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, t+124861, b)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab == 0 {
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cd {
		goto h
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce
	if ce != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ac == 0 {
		goto i
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cf {
		goto i
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cg
	if cg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	ch = m.G1
	Fn5410(m, ch+22014, 152, ch+2478)
	a = m.M
	G = 0
d:
	m.G0 = b + 128
	return G
g:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aa == 0 {
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cb {
		goto c
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cc
	if cc != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z + 22041
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z + 27635
	c2 = m.G15
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, Z+124861, b+48)
	a = m.M
	goto g
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	aL = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[58])))
	am = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[59])))
	cx = *(*int32)(unsafe.Add(a, uint32(am)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cw, am, cx)
	a = m.M
	if v == aK {
		goto W
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aM + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	j = v
Y:
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cC = m.G12
	if cB == cC {
		goto Z
	}
	w = j
	d = 0
	aT = b + 84
	aU = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	cD = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	if k == 0 {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aV + 1
ac:
	c = m.Env.PyObject_Vectorcall(m, w, aT, aU, k)
	a = m.M
	if d == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if c != 0 {
		goto ad
	}
	a3 = a0
ae:
	a4 = a3
	a5 = 153
af:
	a6 = 0
	S = a6
	T = a4
	U = a6
	au = a5
C:
	V = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if V == 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto k
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bW
	if bW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	bX = m.G1
	Fn5410(m, bX+22014, au, bX+2478)
	a = m.M
	av = 0
	if T == av {
		q = S
		r = av
		s = U
		goto l
	}
	C = S
	D = av
	E = T
	F = U
D:
	bY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bY {
		q = C
		r = D
		s = F
		goto l
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bZ
	if bZ != 0 {
		q = C
		r = D
		s = F
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	q = C
	r = D
	s = F
l:
	if s == 0 {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b0 {
		goto m
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b1
	if b1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b2 {
		goto n
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b3
	if b3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if W == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if X == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Y == 0 {
		G = r
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b8 {
		G = r
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b9
	if b9 != 0 {
		G = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	G = r
	goto d
v:
	switch l2 + -2 {
	case 0:
		aj = ad
		goto E
	case 1:
		goto ag
	default:
		goto R
	}
w:
	cj = m.G1
	ck = Fn5520(m, l3, l1+l2<<2, b+80, b+104, l2, ae, cj+22041)
	a = m.M
	if ck < 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aA != 0 {
		H = aA
		goto ah
	}
	cl = m.G17
	aB = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aB {
		goto ai
	}
	cm = m.G17
	*(*int32)(unsafe.Add(a, uint32(cm))) = aB + 1
ai:
	aC = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	H = aC
ah:
	if 1 < uint32(l2) {
		u = H
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b+104+l2<<2)))
	if cn == 0 {
		ca = l2
		goto z
	}
	ai = l2 + 1
	if ai == 2 {
		u = H
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b+104+ai<<2)))
	if co == 0 {
		ca = ai
		goto z
	}
	u = H
	goto a
x:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < az {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = az + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	goto w
y:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ay {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ay + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	goto x
Q:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ax {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ax + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	goto y
E:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aE {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aE + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aF {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aF + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	if aj != 0 {
		u = aj
		goto a
	}
	cp = m.G17
	aG = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aG {
		goto ao
	}
	cq = m.G17
	*(*int32)(unsafe.Add(a, uint32(cq))) = aG + 1
ao:
	aH = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	u = aH
	goto a
ag:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aD {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aD + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	aj = I
	goto E
S:
	aI = t + 7219
	goto T
U:
	aJ = 2
	goto V
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if R == 0 {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bT {
		goto q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bU
	if bU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
q:
	S = y
	T = A
	U = z
	au = B
	goto C
F:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	e = at
	f = at
r:
	cO = Fn5530(m, l, bq, b+116, b+124, b+120, bp)
	a = m.M
	switch cO + 1 {
	case 0:
		O = e
		P = f
		Q = 154
		goto G
	case 1:
		goto aq
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if f == 0 {
		goto s
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto s
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bt
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if e == bt {
		goto t
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto t
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	cP = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[61])))
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if bx == 0 {
		goto ar
	}
	cR = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, g, bw)
	a = m.M
	p = cR
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	by = 155
	if p == 0 {
		N = by
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cT = m.G5
	if p != cT {
		e = g
		f = n
		goto r
	}
	bB = m.Env.PySequence_Contains(m, c, n)
	a = m.M
	if bB < 0 {
		N = by
		goto e
	}
	if bB != 1 {
		e = g
		f = n
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+52))
	bE = *(*int32)(unsafe.Add(a, uint32(bC)+56))
	if bE == 0 {
		goto I
	}
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if bF == 0 {
		goto I
	}
	cU = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, c, n)
	a = m.M
	i = cU
J:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	bG = 156
	if i == 0 {
		N = bG
		goto e
	}
	cY = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[61])))
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(cZ)+76))
	if bI == 0 {
		goto at
	}
	c0 = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, g, bH, i)
	a = m.M
	bJ = c0
au:
	if bJ < 0 {
		N = bG
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto K
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	e = g
	f = n
	goto r
L:
	l = o
	bp = be
	bq = 0
	goto F
ab:
	bl = 0
	if d == bl {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto u
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bo = 0
	y = bl
	z = bo
	A = bo
	B = 153
	goto b
ad:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	cE = m.G5
	if h != cE {
		goto av
	}
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8 + 20102
	cF = m.G4
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, a8+125025, b+32)
	a = m.M
	y = a7
	z = 0
	A = c
	B = 154
	goto b
W:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto M
	}
	cy = m.G22
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aN, cz)
	a = m.M
	if cA != 0 {
		goto aw
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aO
	a3 = aO
	goto ae
M:
	an = Fn5413(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	if an != 0 {
		j = an
		goto Y
	}
	a4 = 0
	a5 = 153
	goto af
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
Z:
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aP {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aP + 1
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aQ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aQ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto N
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	w = J
	d = ao
	aT = b + 80
	aU = 2
	goto aa
av:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cI = m.G16
	cJ = m.G1
	if a9 == cI {
		goto az
	}
	ba = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[62])))
	cK = m.G35
	if a9 != cK {
		goto aA
	}
az:
	bb = m.Env.PyDict_Size(m, h)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		x = h
		ar = 1
		as = bb
		goto O
	}
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc + bd
	x = h
	ar = bd
	as = bb
O:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	if x != 0 {
		l = x
		bp = ar
		bq = as
		goto F
	}
	bj = 0
	bk = 154
aB:
	S = 0
	T = c
	U = bj
	au = bk
	goto C
aA:
	if ba == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	be = 0
	o = m.Env.PyObject_VectorcallMethod(m, ba, b+80, int32(-2147483647), be)
	a = m.M
	if o != 0 {
		goto aD
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bf
	bj = bf
	bk = 154
	goto aB
f:
	x = K
	ar = 0
	as = L
	goto O
aC:
	cN = m.Env.PyObject_GetIter(m, h)
	a = m.M
	K = cN
	L = 0
	goto f
aD:
	bg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cL = m.G13
	if bg == cL {
		goto L
	}
	cM = m.G14
	if bg == cM {
		goto L
	}
	ap = m.Env.PyObject_GetIter(m, o)
	a = m.M
	aq = 0
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bh {
		K = ap
		L = aq
		goto f
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bi
	if bi != 0 {
		K = ap
		L = aq
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	K = ap
	L = aq
	goto f
G:
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		y = O
		z = P
		A = c
		B = Q
		goto b
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		y = O
		z = P
		A = c
		B = Q
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	y = O
	z = P
	A = c
	B = Q
	goto b
e:
	O = g
	P = n
	Q = N
	goto G
aq:
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto P
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	bO = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if bP <= 1073741823 {
		goto aE
	}
	C = e
	D = bO
	E = c
	F = f
	goto D
ar:
	cS = m.Env.PyObject_GetAttr(m, g, bw)
	a = m.M
	p = cS
	goto as
I:
	if bD == 0 {
		goto aF
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	if cV != 0 {
		cW = Fn5531(m, c, n)
		a = m.M
		i = cW
		goto J
	}
aF:
	cX = Fn5532(m, c, n)
	a = m.M
	i = cX
	goto J
at:
	c1 = m.Env.PyObject_SetAttr(m, g, bH, i)
	a = m.M
	bJ = c1
	goto au
aE:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bP + 1
	C = e
	D = bQ
	E = c
	F = f
	goto D
}
func Fn5568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, l, n, f, o, p, q, r, s, g, h, b, d, i, j int32
	var c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = m.G55
	if e == k {
		goto c
	}
	l = m.G55
	n = m.Env.PyType_IsSubtype(m, e, l)
	a = m.M
	if n == 0 {
		return -1
	}
c:
	f = -1
	o = m.G15
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = m.Env.PyErr_ExceptionMatches(m, p)
	a = m.M
	if q == 0 {
		c = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = m.G48
	if r != s {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		b = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
b:
	d = m.Env.PySet_Contains(m, l0, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		c = d
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = d
a:
	return c
d:
	h = m.Env.PyFrozenSet_New(m, l1)
	a = m.M
	if h == 0 {
		c = f
		goto a
	}
	b = h
	goto b
}
func Fn6695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bY, b, bZ, R, S, ad, T, b0, b1, t, J, b2, b3, b4, K int32
	var ae, g, b5, af, b6, ag, b7, L, b8, b9, ca, ah, ai, cb, p, aj int32
	var cc, cd, ak, N, al, am, an, ao, ap, ce, U, cf, B, aq, ar, cg int32
	var ch, ci, as, at, au, f, cj, av, ck, aw, cl, cm, x, cn, co, V int32
	var W, ax, ay, az, aA, C, y, aB, aC, cp, cq, aD, u, aE, aF, aG int32
	var aH, aI, aJ, aK, cr, X, cs, D, aL, aM, ct, cu, cv, aN, h, cw int32
	var aO, cx, aP, cy, cz, z, aQ, cA, cB, Y, Z, aR, aS, aT, aU, aV int32
	var E, A, aW, cC, cD, aX, d, aY, aZ, a0, a1, a2, a3, a4, cE, cF int32
	var a5, cG, a6, cH, cI, aa, a7, a8, a9, e, ba, O, bb, cJ, bc, bd int32
	var F, cK, cL, be, bf, bg, bh, bi, bj, bk, bl, bm, n, bn, v, bo int32
	var cM, G, cN, cO, cP, cQ, cR, o, bp, bq, cS, cT, br, cU, cV, cW int32
	var H, ab, bs, bt, bu, cX, cY, bv, c, bw, bx, cZ, c0, c1, c2, by int32
	var bz, w, bA, bB, bC, bD, bE, bF, bG, P, bH, bI, bJ, bK, bL, bM int32
	var q, r, s, bN, i, j, k, bO, bP, bQ, bR, bS, bT, l, Q, bU int32
	var bV, bW, I int32
	var c3, bX int64
	_, _, _, _ = b4, ca, cK, cY
	ac = 0
	bY = m.G0
	b = bY - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	bZ = m.G1
	c3 = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c3
	if l3 == ac {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto d
	}
	if R == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 105188
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 125320
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, L+124861, b)
	a = m.M
d:
	bW = m.G1
	Fn6546(m, bW+105055, 335, bW+2985)
	a = m.M
	I = 0
f:
	m.G0 = b + 80
	return I
p:
	aj = 341
	if p == 0 {
		n = aj
		goto a
	}
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[65])))
	ak = m.Env.PySequence_Contains(m, p, cd)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if ak < 0 {
		goto O
	}
	if 1073741823 < N {
		goto q
	}
	al = N + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if ak != 0 {
		goto P
	}
	am = m.G17
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		l = am
		goto e
	}
	ao = m.G17
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	l = ao
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		I = l
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bU {
		I = l
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bV
	if bV != 0 {
		I = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	I = l
	goto f
Q:
	cb = m.Env.PyObject_GetAttr(m, g, af)
	a = m.M
	p = cb
	goto p
R:
	if t == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
g:
	b5 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[64])))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if ag == 0 {
		goto Q
	}
	b7 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, g, af)
	a = m.M
	p = b7
	goto p
n:
	if l2 != 1 {
		goto N
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	g = K
	goto g
o:
	T = 0
	b0 = m.G1
	b1 = Fn6648(m, l3, l1+l2<<2, b+64, T, b+60, l2, R, b0+105188, T)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b1 < T {
		goto R
	}
	if l2 != 0 {
		g = t
		goto g
	}
	if t != 0 {
		g = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 105188
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 125320
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, J+124861, b+32)
	a = m.M
	goto d
M:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto o
c:
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if i == 0 {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bQ {
		goto h
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bR
	if bR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if k == 0 {
		l = j
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		l = j
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = j
	goto e
b:
	bN = m.G1
	Fn6546(m, bN+105055, r, bN+2985)
	a = m.M
	i = q
	j = 0
	k = s
	goto c
s:
	bM = 0
	q = bM
	r = 346
	s = bM
	goto b
t:
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		goto u
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bK
	if bK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	bL = m.G1
	Fn6546(m, bL+105055, bH, bL+2985)
	a = m.M
	i = bG
	j = 0
	k = bI
	goto c
v:
	bG = d
	P = o
	bH = 352
	bI = e
	goto t
w:
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	q = d
	r = 352
	s = e
	goto b
U:
	cX = m.G5
	cY = Fn6562(m, o, cX, b+64)
	a = m.M
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+60)) = uint8(bv)
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if c == bv {
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bw {
		goto x
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bx
	if bx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	cZ = m.G18
	if c == cZ {
		goto y
	}
	c0 = m.G17
	if c == c0 {
		goto y
	}
	c1 = m.G5
	if c != c1 {
		goto V
	}
y:
	c2 = m.G18
	bz = base.B2i32(c == c2)
W:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz == 0 {
		goto X
	}
	if 1073741823 < w {
		goto z
	}
	bA = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bB {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bB + 1
Y:
	i = d
	j = e
	k = e
	goto c
i:
	ab = 352
	bs = m.G1
	Fn6546(m, bs+35805, ab, bs+2985)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		q = d
		r = ab
		s = e
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu == 0 {
		bF = H
		goto w
	}
	q = d
	r = ab
	s = e
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bo + 1
Z:
	cM = m.G2
	G = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[66])))
	cO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[67])))
	cP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[68])))
	cQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[69])))
	cR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[70])))
	o = Fn6674(m, cN, cM+3576, cO, v, cP, cQ, cR)
	a = m.M
	if o == 0 {
		H = v
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		goto B
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+60)))
	cT = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+60)) = uint8(cT)
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	if cS == br {
		goto U
	}
	cU = m.G1
	cV = m.G9
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	m.Env.PyErr_SetString(m, cW, cU+54900)
	a = m.M
	goto v
a:
	bn = m.G1
	Fn6546(m, bn+105055, n, bn+2985)
	a = m.M
	l = 0
	goto e
C:
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	n = bm
	goto a
j:
	cj = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[65])))
	ck = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aw == 0 {
		goto aa
	}
	cl = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, g, av)
	a = m.M
	x = cl
ab:
	if x == 0 {
		goto ac
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	co = m.G12
	if cn == co {
		goto ad
	}
	C = f
	y = 0
	aB = b + 68
	aC = -2147483646
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cq
	aD = 0
	u = Fn6537(m, C, aB, aC, aD)
	a = m.M
	if y == aD {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto D
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		goto E
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	if u != 0 {
		goto af
	}
	n = 344
	goto a
O:
	if 1073741823 < N {
		n = aj
		goto a
	}
	at = N + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	au = 341
	if at == 0 {
		bl = p
		bm = au
		goto C
	}
	n = au
	goto a
P:
	ap = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[72])))
	U = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[73])))
	cf = *(*int32)(unsafe.Add(a, uint32(U)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, ce, U, cf)
	a = m.M
	if B == 0 {
		goto ag
	}
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aq {
		f = B
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aq + 1
	f = B
	goto j
ag:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto F
	}
	cg = m.G22
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, ar, ch)
	a = m.M
	if ci != 0 {
		goto ah
	}
	n = 344
	goto a
F:
	as = Fn6549(m, U)
	a = m.M
	if as != 0 {
		f = as
		goto j
	}
	n = 344
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aa:
	cm = m.Env.PyObject_GetAttr(m, g, av)
	a = m.M
	x = cm
	goto ab
ac:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if bi <= 1073741823 {
		goto ai
	}
	n = 344
	goto a
ad:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ax + 1
aj:
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ay {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ay + 1
ak:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto G
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	C = V
	y = W
	aB = b + 64
	aC = 3
	goto ae
af:
	aK = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[72])))
	X = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[73])))
	cs = *(*int32)(unsafe.Add(a, uint32(X)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cr, X, cs)
	a = m.M
	if D == 0 {
		goto al
	}
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aL {
		h = D
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aL + 1
	h = D
H:
	cw = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[74])))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aP == 0 {
		goto am
	}
	cy = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, g, aO)
	a = m.M
	z = cy
an:
	if z != 0 {
		goto ao
	}
	aQ = 0
	bG = aQ
	P = h
	bH = 346
	bI = aQ
	goto t
al:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ap
	}
	ct = m.G22
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, aM, cu)
	a = m.M
	if cv == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aN = Fn6549(m, X)
	a = m.M
	if aN == 0 {
		goto s
	}
	h = aN
	goto H
am:
	cz = m.Env.PyObject_GetAttr(m, g, aO)
	a = m.M
	z = cz
	goto an
ao:
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cB = m.G12
	if cA == cB {
		goto aq
	}
	aV = b + 68
	E = h
	A = 0
	aW = -2147483646
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cD
	aX = 0
	d = Fn6537(m, E, aV, aW, aX)
	a = m.M
	if A == aX {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto I
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto J
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	if a3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	if d != 0 {
		goto as
	}
	a4 = 0
	q = a4
	r = 346
	s = a4
	goto b
aq:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR + 1
at:
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aS {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aS + 1
au:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto K
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	aV = b + 64
	E = Y
	A = Z
	aW = 3
	goto ar
as:
	cE = m.G5
	if d == cE {
		goto av
	}
	cF = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[76])))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if a6 == 0 {
		goto aw
	}
	cH = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	aa = cH
ax:
	if aa != 0 {
		e = aa
		goto m
	}
	q = d
	r = 348
	s = 0
	goto b
m:
	ba = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[77])))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[78])))
	if bb < 1 {
		goto L
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if cJ != 16 {
		goto L
	}
	bc = m.G1
	bd = bb + -1
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[78]))) = bd
	F = *(*int32)(unsafe.Add(a, uint32(bc+1011108+bd<<2)+2344))
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(F))) = bX
	cK = m.Env.PyObject_Init(m, F, O)
	a = m.M
	m.Env.PyObject_GC_Track(m, F)
	a = m.M
	v = F
	goto A
av:
	a7 = m.G18
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		e = a7
		goto m
	}
	a9 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	e = a9
	goto m
aw:
	cI = m.Env.PyObject_GetAttr(m, d, a5)
	a = m.M
	aa = cI
	goto ax
L:
	cL = *(*int32)(unsafe.Add(a, uint32(O)+152))
	be = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, O, 0)
	a = m.M
	if be != 0 {
		v = be
		goto A
	}
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		H = bf
		goto i
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	H = bh
	goto i
ai:
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	bk = 344
	if bj != 0 {
		n = bk
		goto a
	}
	bl = f
	bm = bk
	goto C
ay:
	bC = 352
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		q = d
		r = bC
		s = e
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		q = d
		r = bC
		s = e
		goto b
	}
	bF = c
	goto w
V:
	by = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if by < 0 {
		goto ay
	}
	bz = by
	goto W
X:
	if 1073741823 < w {
		i = d
		j = c
		k = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
	if w == 1073741823 {
		i = d
		j = c
		k = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = d
		j = c
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = d
	j = c
	k = e
	goto c
}
func Fn7429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, cr, b, aD, aE, d, cs, aj, ak, aF, aG, aH, ct, aI, cu, h int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, P, aR, i, aS, aT, aU, cv, cw int32
	var c, aV, aW, Q, R, cx, cy, cz, aX, aY, al, aZ, a0, cA, am, S int32
	var G, an, ao, ap, e, a1, a2, a3, cB, a4, cC, cD, cE, a5, cF, cG int32
	var a6, cH, a7, a8, a9, t, ba, bb, cI, cJ, aq, ar, bc, bd, cK, T int32
	var U, H, as, at, k, be, bf, bg, V, W, X, l, n, cL, f, bh int32
	var bi, bj, j, bk, bl, I, bm, bn, bo, bp, bq, br, cM, cN, cO, cP int32
	var o, cQ, cR, bs, bt, bu, cS, cT, bv, bw, cU, au, cV, J, bx, by int32
	var cW, cX, cY, bz, g, bA, bB, bC, bD, cZ, c0, c1, c2, u, av, c3 int32
	var c4, Y, aw, bE, bF, bG, bH, bI, bJ, K, bK, c5, Z, bL, bM, bN int32
	var bO, bP, bQ, L, bR, c6, ax, bS, bT, bU, c7, bV, bW, c8, c9, ay int32
	var az, aA, aB, bX, bY, bZ, B, C, b0, b1, v, w, x, y, z, b2 int32
	var b3, b4, b5, D, E, p, F, N, aa, b6, b7, ab, b8, b9, ca, cb int32
	var cc, da, ac, ad, ae, af, aC, cd, q, r, A, s, ce, cf, cg, ch int32
	var ci, cj, ag, ck, cl, cm, cn, ah, db, dc, dd, co, cp, cq, O int32
	var de int64
	_, _, _ = cz, cE, dd
	ai = 0
	cr = m.G0
	b = cr - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	aD = 1
	if aD < l2 {
		goto R
	}
	aE = aD
S:
	d = m.Env.PyTuple_FromArray(m, l1+4, aE+-1)
	a = m.M
	if d == 0 {
		O = ai
		goto c
	}
	cs = m.G1
	de = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = de
	if l3 == 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto a
	}
	if aj == 0 {
		goto v
	}
	if l2 == 0 {
		goto T
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aF {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aF + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
T:
	aG = 1
	if l2 < aG {
		goto V
	}
	aH = aG
W:
	ct = m.G1
	aI = 0
	cu = Fn7404(m, l3, l1+l2<<2, b+72, 0, b+68, aH, aj, ct+60281, aI)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cu < aI {
		goto X
	}
	if 0 < l2 {
		i = h
		goto h
	}
	aJ = (1 - l2) & 7
	if aJ == 0 {
		aO = l2
		goto Y
	}
	aK = l2
	aL = aJ
Z:
	if h == 0 {
		goto w
	}
	aM = aK + 1
	aN = aL + -1
	if aN != 0 {
		aK = aM
		aL = aN
		goto Z
	}
	aO = aM
Y:
	if uint32(l2+6) < 7 {
		i = h
		goto h
	}
	aP = aO + -1
aa:
	if h == 0 {
		goto w
	}
	aQ = aP + 8
	if aQ != 0 {
		aP = aQ
		goto aa
	}
	i = h
h:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aT + 1
ab:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	c = m.Env.PyObject_VectorcallMethod(m, cw, b+72, int32(-2147483647), aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if c != 0 {
		goto ac
	}
	Q = 0
	D = Q
	E = Q
	p = Q
	F = Q
	N = 132
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aa == 0 {
		goto i
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b6 {
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b7
	if b7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ab == 0 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto j
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	if p == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ca {
		goto k
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cb
	if cb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	cc = m.G1
	Fn7353(m, cc+60255, N, cc+2057)
	a = m.M
	if c != 0 {
		goto ad
	}
	q = D
	r = E
	A = 0
	s = F
e:
	if q == 0 {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ce {
		goto l
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cf
	if cf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	if s == 0 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cg {
		goto m
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ch
	if ch != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ci {
		goto n
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cj
	if cj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ag == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ck {
		goto o
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cl
	if cl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		O = A
		goto c
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		O = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	O = A
c:
	m.G0 = b + 96
	return O
R:
	aE = l2
	goto S
a:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	cq = m.G1
	Fn7353(m, cq+60255, 131, cq+2057)
	a = m.M
	O = ai
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah + 60281
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah + 125320
	db = m.G15
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, ah+124861, b+48)
	a = m.M
	goto a
z:
	if 1073741823 < aC {
		q = ac
		r = ad
		A = ae
		s = af
		goto e
	}
	cd = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd != 0 {
		q = ac
		r = ad
		A = ae
		s = af
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = ac
	r = ad
	A = ae
	s = af
	goto e
ac:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		a0 = al
		goto ae
	}
	aZ = al + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	a0 = aZ
ae:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= cA {
		goto af
	}
	am = 0
	ay = am
	az = am
	aA = a0
	aB = am
ag:
	if 1073741823 < aA {
		goto A
	}
	bX = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if bY <= 1073741823 {
		goto ah
	}
	q = ay
	r = az
	A = c
	s = aB
	goto e
X:
	if h == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 60281
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 125320
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, R+124861, b)
	a = m.M
	goto a
v:
	if l2 < 1 {
		goto ai
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aR {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aR + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	i = P
	goto h
V:
	aH = l2
	goto W
f:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto B
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if y == 0 {
		D = e
		E = v
		p = w
		F = x
		N = z
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b4 {
		D = e
		E = v
		p = w
		F = x
		N = z
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b5
	if b5 != 0 {
		D = e
		E = v
		p = w
		F = x
		N = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	D = e
	E = v
	p = w
	F = x
	N = z
	goto d
C:
	v = an
	w = 0
	x = ao
	y = b0
	z = b1
	goto f
b:
	v = j
	w = B
	x = f
	y = k
	z = C
	goto f
D:
	B = I
	C = 136
	goto b
af:
	S = 0
	G = S
	an = S
	ao = S
	ap = S
ak:
	e = *(*int32)(unsafe.Add(a, uint32(d+16+ap<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a1 + 1
al:
	if G == 0 {
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cB = m.G5
	if e != cB {
		goto am
	}
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 20102
	cC = m.G4
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, a4+125025, b+32)
	a = m.M
an:
	b0 = 0
	b1 = 134
	goto C
ao:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = e
	az = l
	aA = c9
	aB = n
	goto ag
E:
	bg = ap + 1
	V = an
	W = b + 88
	X = ao
q:
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	l = V
	n = X
ap:
	cL = Fn7430(m, k, be, b+92, b+88, b+84, bf)
	a = m.M
	switch cL + 1 {
	case 0:
		v = l
		w = 0
		x = n
		y = k
		z = 134
		goto f
	case 1:
		goto aq
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if n == 0 {
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto r
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	if bi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == bj {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	bm = 135
	bn = m.Env.PySequence_Contains(m, c, f)
	a = m.M
	if bn < I {
		B = I
		C = bm
		goto b
	}
	if bn != 1 {
		goto t
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+52))
	bq = *(*int32)(unsafe.Add(a, uint32(bo)+56))
	if bq == 0 {
		goto F
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if br == 0 {
		goto F
	}
	cM = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	o = cM
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	if o == 0 {
		B = I
		C = bm
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+84))
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto H
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	if cR&536870912 == bu {
		goto t
	}
	cS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+87)))
	if cT&32 == 0 {
		goto t
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[81])))
	au = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[82])))
	cV = *(*int32)(unsafe.Add(a, uint32(au)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cU, au, cV)
	a = m.M
	if J == bv {
		goto ar
	}
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		g = J
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bx + 1
	g = J
I:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+52))
	bC = *(*int32)(unsafe.Add(a, uint32(bA)+56))
	if bC == 0 {
		goto J
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if bD == 0 {
		goto J
	}
	cZ = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	u = cZ
K:
	av = 136
	if u != 0 {
		goto as
	}
	v = j
	w = g
	x = f
	y = k
	z = av
	goto f
L:
	k = t
	be = 0
	bf = 0
	goto E
am:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cF = m.G16
	cG = m.G1
	if a5 == cF {
		goto at
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[83])))
	cH = m.G35
	if a5 != cH {
		goto au
	}
at:
	a7 = m.Env.PyDict_Size(m, e)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a8 <= 1073741823 {
		goto av
	}
	H = e
	as = a7
	at = 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	if H != 0 {
		k = H
		be = as
		bf = at
		goto E
	}
	goto an
au:
	if a6 == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	t = m.Env.PyObject_VectorcallMethod(m, a6, b+72, int32(-2147483647), int32(0))
	a = m.M
	if t != 0 {
		goto ax
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	b0 = ba
	b1 = 134
	goto C
av:
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8 + a9
	H = e
	as = a7
	at = a9
	goto M
g:
	H = T
	as = U
	at = 0
	goto M
aw:
	cK = m.Env.PyObject_GetIter(m, e)
	a = m.M
	T = cK
	U = 0
	goto g
ax:
	bb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cI = m.G13
	if bb == cI {
		goto L
	}
	cJ = m.G14
	if bb == cJ {
		goto L
	}
	aq = m.Env.PyObject_GetIter(m, t)
	a = m.M
	ar = 0
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		T = aq
		U = ar
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		T = aq
		U = ar
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	T = aq
	U = ar
	goto g
aq:
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bg < c8 {
		G = e
		an = l
		ao = n
		ap = bg
		goto ak
	}
	goto ao
ay:
	B = bU
	C = 138
	goto b
t:
	bU = 0
	c7 = m.Env.PyObject_SetItem(m, c, f, j)
	a = m.M
	if bU <= c7 {
		l = j
		n = f
		goto ap
	}
	goto ay
F:
	if bp == 0 {
		goto az
	}
	cN = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if cN != 0 {
		cO = Fn7356(m, c, f)
		a = m.M
		o = cO
		goto G
	}
az:
	cP = Fn7357(m, c, f)
	a = m.M
	o = cP
	goto G
ar:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aA
	}
	cW = m.G22
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, by, cX)
	a = m.M
	if cY == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bz = Fn7355(m, au)
	a = m.M
	if bz == 0 {
		goto D
	}
	g = bz
	goto I
J:
	if bB == 0 {
		goto aB
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if c0 != 0 {
		c1 = Fn7356(m, c, f)
		a = m.M
		u = c1
		goto K
	}
aB:
	c2 = Fn7357(m, c, f)
	a = m.M
	u = c2
	goto K
as:
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c4 = m.G12
	if c3 == c4 {
		goto aC
	}
	bI = -2147483646
	bJ = 0
	K = g
	bK = b + 76
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	c5 = Fn7346(m, K, bK, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c5
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Z == 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bL {
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bM
	if bM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L != 0 {
		goto aE
	}
	B = 0
	C = av
	goto b
aC:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bE + 1
aF:
	bF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bF {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bF + 1
aG:
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	bI = 3
	bJ = Y
	K = aw
	bK = b + 72
	goto aD
aE:
	bR = 0
	c6 = m.Env.PyObject_SetItem(m, c, f, L)
	a = m.M
	if c6 < bR {
		B = bR
		C = av
		goto b
	}
	ax = b + 84
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		V = j
		W = ax
		X = f
		goto q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bT
	if bT != 0 {
		V = j
		W = ax
		X = f
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	V = j
	W = ax
	X = f
	goto q
ah:
	bZ = bY + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	ac = ay
	ad = az
	ae = c
	af = aB
	aC = bZ
	goto z
ad:
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = D
	ad = E
	ae = 0
	af = F
	aC = da
	goto z
}
func Fn7637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, b, al, bT, z, am, P, an, Q, ao, bU, bV, R, ap, S, aq int32
	var A, bW, bX, bY, bZ, b0, ar, T, U, as, b1, at, au, V, k, l int32
	var b2, b3, b4, b5, av, b6, j, b7, c, d, aw, b8, b9, ca, s, W int32
	var ax, X, ay, az, aA, aB, t, aC, Y, Z, aa, cb, cc, ab, aD, cd int32
	var ce, ac, cf, cg, u, aE, B, aF, aG, ch, C, ci, aH, cj, aI, ck int32
	var aJ, aK, cl, aL, cm, cn, aM, aN, aO, aP, aQ, co, aR, cp, aS, cq int32
	var aT, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, ad, cB, aU, cC, aV int32
	var aW, aX, cD, aY, aZ, a0, cE, a1, cF, a2, a3, a4, cG, a5, cH, a6 int32
	var a7, v, n, cI, a8, a9, ba, cJ, bb, cK, bc, cL, bd, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, D, cW, cX, cY, be, bf, cZ, c0, E int32
	var c1, ae, F, e, bg, bh, bi, c2, bj, bk, af, G, bl, g, bm, bn int32
	var o, bo, bp, bq, br, bs, bt, bu, ag, bv, f, H, ah, p, I, bw int32
	var bx, by, bz, bA, c3, ai, bB, c4, c5, bC, bD, q, r, bE, bF, bG int32
	var i, h, J, bH, bI, K, bJ, bK, w, L, c6, c7, c8, N, bL, bM int32
	var O, bN, bO, bP, x, y int32
	var c9 int64
	var da, db, bQ, aj, dc, bR, ak, dd float64
	_, _, _, _ = bY, cz, cU, c8
	bS = m.G0
	b = bS - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	al = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bT
	c9 = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c9
	if l3 == 0 {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto f
	}
	if z == 0 {
		goto x
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto y
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 16058
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27635
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, A+124861, b+32)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	bP = m.G1
	Fn7487(m, bP+16027, 335, bP+1676)
	a = m.M
	x = 0
	y = b
h:
	m.G0 = y + 112
	return x
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bL {
		goto g
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bM
	if bM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L + 16058
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L + 27635
	c6 = m.G15
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, L+124861, b+64)
	a = m.M
	goto f
P:
	w = k + 2
	goto c
Q:
	w = k + 3
	goto c
i:
	b6 = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[86])))
	b7 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if j == b7 {
		goto z
	}
	if c == j {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = m.G10
	if aw != b8 {
		goto R
	}
	b9 = Fn7620(m, c, j)
	a = m.M
	ac = b9
S:
	if 0 <= ac {
		aF = ac
		goto A
	}
	ag = 336
B:
	bv = m.G1
	Fn7487(m, bv+16027, ag, bv+1676)
	a = m.M
	i = 0
	h = b
d:
	J = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if J == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	K = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if K == 0 {
		x = i
		y = h
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		x = i
		y = h
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bK
	if bK != 0 {
		x = i
		y = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = i
	y = h
	goto h
C:
	ar = (2 - l2) & 3
	if ar == 0 {
		V = l2
		goto T
	}
	T = l2
	U = b + 104 + l2<<2
	as = ar
U:
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if b1 == 0 {
		w = T
		goto c
	}
	at = T + 1
	au = as + -1
	if au != 0 {
		T = at
		U = U + 4
		as = au
		goto U
	}
	V = at
T:
	if uint32(l2+1) < 3 {
		goto i
	}
	k = V
	l = b + 104 + V<<2
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if b2 == 0 {
		w = k
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if b3 != 0 {
		goto W
	}
	w = k + 1
	goto c
M:
	bZ = m.G1
	b0 = Fn7579(m, l3, am, b+88, b+104, l2, z, bZ+16058)
	a = m.M
	if b0 < 0 {
		goto f
	}
	goto C
x:
	if l2 != 2 {
		goto O
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	goto i
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	bU = m.G1
	bV = Fn7579(m, l3, am, b+88, b+104, l2, z, bU+16058)
	a = m.M
	if bV < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto C
N:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	goto y
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if b4 == 0 {
		goto P
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if b5 == 0 {
		goto Q
	}
	av = k + 4
	if av != 2 {
		k = av
		l = l + 16
		goto V
	}
	goto i
ab:
	bG = m.G1
	Fn7487(m, bG+16027, ah, bG+1676)
	a = m.M
	i = 0
	h = b
	goto d
k:
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bE {
		i = q
		h = b
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bF
	if bF != 0 {
		i = q
		h = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = q
	h = b
	goto d
D:
	q = 0
	r = bD
	goto k
ac:
	c3 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[86])))
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bB {
		bC = ai
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bB + 1
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[86])))
	bC = c5
ad:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = bC
	i = H
	h = b
	goto d
E:
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		goto F
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	if bx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	if p == 0 {
		goto ab
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	bA = m.G1
	Fn7487(m, bA+16027, ah, bA+1676)
	a = m.M
	bD = p
	goto D
a:
	H = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if H != 0 {
		goto ac
	}
	ah = 339
	p = 0
	I = f
	goto E
b:
	ag = 339
	goto B
ae:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cX = m.G26
	if cW != cX {
		goto af
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cY&2 != 0 {
		goto ag
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		e = c
		goto H
	}
	bf = be + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	ae = bf
	F = c
ah:
	if 1073741823 < ae {
		e = F
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
	e = F
H:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bg + 1
ai:
	bh = Fn7613(m, e, d)
	a = m.M
	if 0 <= bh {
		goto aj
	}
	ah = 348
	p = e
	I = d
	goto E
j:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ch = m.G10
	if aG != ch {
		goto ak
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = m.G10
	if C != ci {
		goto al
	}
	da = *(*float64)(unsafe.Add(a, uint32(c)+8))
	db = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aH = m.Env.PyFloat_FromDouble(m, base.F64_add(da, db))
	a = m.M
	if aH != 0 {
		f = aH
		goto a
	}
	goto b
A:
	if aF == 0 {
		goto ae
	}
	goto j
l:
	aF = int32(uint32(B^-1) >> 31)
	goto A
q:
	if u == 0 {
		goto j
	}
	if s&2 != 0 {
		goto am
	}
	aE = u
an:
	B = aE
	goto l
ao:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	u = cf - cg
	goto q
z:
	cd = m.Env.PyObject_RichCompare(m, c, j, int32(5))
	a = m.M
	ce = Fn7485(m, cd)
	a = m.M
	ac = ce
	goto S
R:
	ca = m.G26
	if aw != ca {
		goto z
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if s != W {
		goto ap
	}
	t = int32(uint32(s) >> 3)
aq:
	if t == 0 {
		goto j
	}
	if t == 1 {
		goto ao
	}
	aC = t<<2 + 8
	Y = t
	Z = j + aC
	aa = c + aC
ar:
	cb = *(*int32)(unsafe.Add(a, uint32(aa)))
	cc = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = cb - cc
	if uint32(Y) < 2 {
		u = ab
		goto q
	}
	aD = -4
	if ab == 0 {
		Y = Y + -1
		Z = Z + aD
		aa = aa + aD
		goto ar
	}
	u = ab
	goto q
ap:
	ax = 3
	X = s & ax
	ay = W & ax
	if !(uint32(X) <= uint32(ay)) {
		B = -1
		goto l
	}
	if !(uint32(ay) <= uint32(X)) {
		B = 1
		goto l
	}
	az = 3
	aA = int32(uint32(s) >> (uint(az) % 32))
	aB = (aA - int32(uint32(W)>>(uint(az)%32))) * (1 - X)
	if aB != 0 {
		B = aB
		goto l
	}
	t = aA
	goto aq
am:
	aE = 0 - u
	goto an
r:
	if D != 0 {
		f = D
		goto a
	}
	goto b
as:
	cV = m.Env.PyNumber_Add(m, d, c)
	a = m.M
	D = cV
	goto r
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)+48))
	if a9 == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ba == 0 {
		goto m
	}
	cJ = m.G33
	bb = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if cJ != bb {
		D = bb
		goto r
	}
	cK = m.G33
	bc = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < bc {
		goto m
	}
	cL = m.G33
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = bd
	if bd != 0 {
		goto m
	}
	cM = m.G33
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 43
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cO
	cR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 88
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, cR+125165, b+16)
	a = m.M
	goto b
t:
	dd = *(*float64)(unsafe.Add(a, uint32(c)+8))
	a8 = m.Env.PyFloat_FromDouble(m, base.F64_add(ak, dd))
	a = m.M
	if a8 != 0 {
		f = a8
		goto a
	}
	goto b
at:
	ak = base.F64_convert_i32_s(a6)
	goto t
au:
	bR = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(bR, float64(-1)) != 0 {
		ak = bR
		goto t
	}
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		ak = float64(-1)
		goto t
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(n))) = v + 1
	f = n
	goto a
ak:
	cA = m.G26
	if aG != cA {
		goto as
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = m.G26
	if ad != cB {
		goto av
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aU) {
		goto aw
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = cC * (1 - aU&3)
	if aV != 0 {
		goto ax
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aW {
		f = c
		goto a
	}
	v = aW
	n = c
	goto e
al:
	cj = m.G26
	if C != cj {
		goto ay
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aI) {
		goto az
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = ck * (1 - aI&3)
	if aJ != 0 {
		goto aA
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aK {
		f = d
		goto a
	}
	v = aK
	n = d
	goto e
ay:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if cm&1 == 0 {
		goto u
	}
	cn = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(cn)+48))
	if aM == 0 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN == 0 {
		goto u
	}
	aO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if aO != 0 {
		f = aO
		goto a
	}
	goto b
v:
	dc = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aL = m.Env.PyFloat_FromDouble(m, base.F64_add(aj, dc))
	a = m.M
	if aL != 0 {
		f = aL
		goto a
	}
	goto b
aA:
	aj = base.F64_convert_i32_s(aJ)
	goto v
az:
	bQ = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(bQ, float64(-1)) != 0 {
		aj = bQ
		goto v
	}
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		aj = float64(-1)
		goto v
	}
	goto b
u:
	aP = *(*int32)(unsafe.Add(a, uint32(C)+48))
	if aP == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ == 0 {
		goto n
	}
	co = m.G33
	aR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if co != aR {
		D = aR
		goto r
	}
	cp = m.G33
	aS = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aS {
		goto n
	}
	cq = m.G33
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = aT
	if aT != 0 {
		goto n
	}
	cr = m.G33
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 43
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	cw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 88
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, cw+125165, b)
	a = m.M
	goto b
av:
	cG = m.G10
	if ad != cG {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(a5) {
		goto au
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a6 = cH * (1 - a5&3)
	if a6 != 0 {
		goto at
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a7 {
		f = c
		goto a
	}
	v = a7
	n = c
	goto e
I:
	cF = m.G26
	a2 = *(*int32)(unsafe.Add(a, uint32(cF)+48))
	if a2 == 0 {
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 == 0 {
		goto s
	}
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if a4 != 0 {
		f = a4
		goto a
	}
	goto b
aw:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cE&1 == 0 {
		goto I
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= a1 {
		f = d
		goto a
	}
	v = a1
	n = d
	goto e
ax:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aX) {
		goto I
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = cD * (1 - aX&3)
	if aY != 0 {
		goto aB
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aZ < 1073741824 {
		v = aZ
		n = d
		goto e
	}
	f = d
	goto a
aB:
	a0 = m.Env.PyLong_FromSsize_t(m, aY+aV)
	a = m.M
	if a0 != 0 {
		f = a0
		goto a
	}
	goto b
J:
	if E != 0 {
		goto aC
	}
	ag = 347
	goto B
af:
	c0 = m.Env.PyNumber_Absolute(m, c)
	a = m.M
	E = c0
	goto J
ag:
	cZ = Fn7638(m, c)
	a = m.M
	E = cZ
	goto J
aC:
	c1 = *(*int32)(unsafe.Add(a, uint32(E)))
	ae = c1
	F = E
	goto ah
aj:
	if bh == 0 {
		goto aD
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bi + 1
aE:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	af = c2
	G = e
aF:
	if 1073741823 < af {
		g = G
		goto w
	}
	bl = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		g = G
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = G
w:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o == 0 {
		goto aG
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bo + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = e
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bp + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = g
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		q = o
		r = e
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		q = o
		r = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = o
	r = e
	goto k
aD:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(bj <= 1073741823) {
		g = d
		goto w
	}
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	af = bk
	G = d
	goto aF
aG:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	bu = m.G1
	Fn7487(m, bu+16027, 348, bu+1676)
	a = m.M
	bD = e
	goto D
}
func Fn8383(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, K, L, b7, N, O, c, P, Q, b8, R, S, d, T, U, b9 int32
	var V, W, e, X, Y, ca, Z, aa, f, ab, ac, cb, ad, ae, g, af int32
	var ag, cc, ah, ai, h, aj, ak, cd, al, am, i, an, ao, ce, ap, aq int32
	var j, ar, as, cf, at, au, k, av, aw, cg, ax, ay, l, az, aA, ch int32
	var aB, aC, n, aD, aE, ci, aF, aG, o, aH, aI, cj, aJ, aK, p, aL int32
	var aM, ck, aN, aO, q, aP, aQ, cl, aR, aS, r, aT, aU, cm, aV, aW int32
	var s, aX, aY, cn, aZ, a0, t, a1, a2, co, a3, a4, u, a5, a6, cp int32
	var a7, a8, v, a9, ba, cq, bb, bc, w, bd, be, cr, bf, bg, x, bh int32
	var bi, cs, bj, bk, y, bl, bm, ct, bn, bo, z, bp, bq, cu, br, bs int32
	var A, bt, bu, cv, bv, bw, B, bx, by, cw, bz, bA, C, bB, bC, cx int32
	var bD, bE, D, bF, bG, cy, bH, bI, E, bJ, bK, cz, bL, bM, F, bN int32
	var bO, cA, bP, bQ, G, bR, bS, cB, bT, bU, H, bV, bW, cC, bX, bY int32
	var I, bZ, b0, cD, b1, b2, J, b3, b4, cE, b5, b6 int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
	} else {
		b7 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b7))) = L + 1
	}
	if b == 0 {
	} else {
		N = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < N {
		} else {
			O = N + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = O
			if O != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
	} else {
		b8 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b8))) = Q + 1
	}
	if c == 0 {
	} else {
		R = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < R {
		} else {
			S = R + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = S
			if S != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = T
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
	} else {
		b9 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b9))) = U + 1
	}
	if d == 0 {
	} else {
		V = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < V {
		} else {
			W = V + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = W
			if W != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
	} else {
		ca = m.G5
		*(*int32)(unsafe.Add(a, uint32(ca))) = Y + 1
	}
	if e == 0 {
	} else {
		Z = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < Z {
		} else {
			aa = Z + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = aa
			if aa != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
	} else {
		cb = m.G5
		*(*int32)(unsafe.Add(a, uint32(cb))) = ac + 1
	}
	if f == 0 {
	} else {
		ad = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < ad {
		} else {
			ae = ad + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = ae
			if ae != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
	} else {
		cc = m.G5
		*(*int32)(unsafe.Add(a, uint32(cc))) = ag + 1
	}
	if g == 0 {
	} else {
		ah = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < ah {
		} else {
			ai = ah + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = ai
			if ai != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
	} else {
		cd = m.G5
		*(*int32)(unsafe.Add(a, uint32(cd))) = ak + 1
	}
	if h == 0 {
	} else {
		al = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < al {
		} else {
			am = al + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = am
			if am != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
	} else {
		ce = m.G5
		*(*int32)(unsafe.Add(a, uint32(ce))) = ao + 1
	}
	if i == 0 {
	} else {
		ap = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < ap {
		} else {
			aq = ap + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = aq
			if aq != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
	} else {
		cf = m.G5
		*(*int32)(unsafe.Add(a, uint32(cf))) = as + 1
	}
	if j == 0 {
	} else {
		at = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < at {
		} else {
			au = at + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = au
			if au != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
	} else {
		cg = m.G5
		*(*int32)(unsafe.Add(a, uint32(cg))) = aw + 1
	}
	if k == 0 {
	} else {
		ax = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < ax {
		} else {
			ay = ax + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = ay
			if ay != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
	} else {
		ch = m.G5
		*(*int32)(unsafe.Add(a, uint32(ch))) = aA + 1
	}
	if l == 0 {
	} else {
		aB = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < aB {
		} else {
			aC = aB + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = aC
			if aC != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
	} else {
		ci = m.G5
		*(*int32)(unsafe.Add(a, uint32(ci))) = aE + 1
	}
	if n == 0 {
	} else {
		aF = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < aF {
		} else {
			aG = aF + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = aG
			if aG != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
	} else {
		cj = m.G5
		*(*int32)(unsafe.Add(a, uint32(cj))) = aI + 1
	}
	if o == 0 {
	} else {
		aJ = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < aJ {
		} else {
			aK = aJ + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = aK
			if aK != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
	} else {
		ck = m.G5
		*(*int32)(unsafe.Add(a, uint32(ck))) = aM + 1
	}
	if p == 0 {
	} else {
		aN = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < aN {
		} else {
			aO = aN + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aO
			if aO != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
	} else {
		cl = m.G5
		*(*int32)(unsafe.Add(a, uint32(cl))) = aQ + 1
	}
	if q == 0 {
	} else {
		aR = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < aR {
		} else {
			aS = aR + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = aS
			if aS != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, q)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
	} else {
		cm = m.G5
		*(*int32)(unsafe.Add(a, uint32(cm))) = aU + 1
	}
	if r == 0 {
	} else {
		aV = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aV {
		} else {
			aW = aV + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aW
			if aW != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, r)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
	} else {
		cn = m.G5
		*(*int32)(unsafe.Add(a, uint32(cn))) = aY + 1
	}
	if s == 0 {
	} else {
		aZ = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < aZ {
		} else {
			a0 = aZ + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = a0
			if a0 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, s)
				a = m.M
			}
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
	} else {
		co = m.G5
		*(*int32)(unsafe.Add(a, uint32(co))) = a2 + 1
	}
	if t == 0 {
	} else {
		a3 = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < a3 {
		} else {
			a4 = a3 + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = a4
			if a4 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, t)
				a = m.M
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
	} else {
		cp = m.G5
		*(*int32)(unsafe.Add(a, uint32(cp))) = a6 + 1
	}
	if u == 0 {
	} else {
		a7 = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < a7 {
		} else {
			a8 = a7 + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = a8
			if a8 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, u)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ba {
	} else {
		cq = m.G5
		*(*int32)(unsafe.Add(a, uint32(cq))) = ba + 1
	}
	if v == 0 {
	} else {
		bb = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < bb {
		} else {
			bc = bb + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = bc
			if bc != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, v)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < be {
	} else {
		cr = m.G5
		*(*int32)(unsafe.Add(a, uint32(cr))) = be + 1
	}
	if w == 0 {
	} else {
		bf = *(*int32)(unsafe.Add(a, uint32(w)))
		if 1073741823 < bf {
		} else {
			bg = bf + -1
			*(*int32)(unsafe.Add(a, uint32(w))) = bg
			if bg != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, w)
				a = m.M
			}
		}
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bi {
	} else {
		cs = m.G5
		*(*int32)(unsafe.Add(a, uint32(cs))) = bi + 1
	}
	if x == 0 {
	} else {
		bj = *(*int32)(unsafe.Add(a, uint32(x)))
		if 1073741823 < bj {
		} else {
			bk = bj + -1
			*(*int32)(unsafe.Add(a, uint32(x))) = bk
			if bk != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, x)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
	} else {
		ct = m.G5
		*(*int32)(unsafe.Add(a, uint32(ct))) = bm + 1
	}
	if y == 0 {
	} else {
		bn = *(*int32)(unsafe.Add(a, uint32(y)))
		if 1073741823 < bn {
		} else {
			bo = bn + -1
			*(*int32)(unsafe.Add(a, uint32(y))) = bo
			if bo != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, y)
				a = m.M
			}
		}
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
	} else {
		cu = m.G5
		*(*int32)(unsafe.Add(a, uint32(cu))) = bq + 1
	}
	if z == 0 {
	} else {
		br = *(*int32)(unsafe.Add(a, uint32(z)))
		if 1073741823 < br {
		} else {
			bs = br + -1
			*(*int32)(unsafe.Add(a, uint32(z))) = bs
			if bs != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, z)
				a = m.M
			}
		}
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < bu {
	} else {
		cv = m.G5
		*(*int32)(unsafe.Add(a, uint32(cv))) = bu + 1
	}
	if A == 0 {
	} else {
		bv = *(*int32)(unsafe.Add(a, uint32(A)))
		if 1073741823 < bv {
		} else {
			bw = bv + -1
			*(*int32)(unsafe.Add(a, uint32(A))) = bw
			if bw != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, A)
				a = m.M
			}
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < by {
	} else {
		cw = m.G5
		*(*int32)(unsafe.Add(a, uint32(cw))) = by + 1
	}
	if B == 0 {
	} else {
		bz = *(*int32)(unsafe.Add(a, uint32(B)))
		if 1073741823 < bz {
		} else {
			bA = bz + -1
			*(*int32)(unsafe.Add(a, uint32(B))) = bA
			if bA != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, B)
				a = m.M
			}
		}
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
	} else {
		cx = m.G5
		*(*int32)(unsafe.Add(a, uint32(cx))) = bC + 1
	}
	if C == 0 {
	} else {
		bD = *(*int32)(unsafe.Add(a, uint32(C)))
		if 1073741823 < bD {
		} else {
			bE = bD + -1
			*(*int32)(unsafe.Add(a, uint32(C))) = bE
			if bE != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, C)
				a = m.M
			}
		}
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < bG {
	} else {
		cy = m.G5
		*(*int32)(unsafe.Add(a, uint32(cy))) = bG + 1
	}
	if D == 0 {
	} else {
		bH = *(*int32)(unsafe.Add(a, uint32(D)))
		if 1073741823 < bH {
		} else {
			bI = bH + -1
			*(*int32)(unsafe.Add(a, uint32(D))) = bI
			if bI != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, D)
				a = m.M
			}
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
	} else {
		cz = m.G5
		*(*int32)(unsafe.Add(a, uint32(cz))) = bK + 1
	}
	if E == 0 {
	} else {
		bL = *(*int32)(unsafe.Add(a, uint32(E)))
		if 1073741823 < bL {
		} else {
			bM = bL + -1
			*(*int32)(unsafe.Add(a, uint32(E))) = bM
			if bM != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, E)
				a = m.M
			}
		}
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < bO {
	} else {
		cA = m.G5
		*(*int32)(unsafe.Add(a, uint32(cA))) = bO + 1
	}
	if F == 0 {
	} else {
		bP = *(*int32)(unsafe.Add(a, uint32(F)))
		if 1073741823 < bP {
		} else {
			bQ = bP + -1
			*(*int32)(unsafe.Add(a, uint32(F))) = bQ
			if bQ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, F)
				a = m.M
			}
		}
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
	} else {
		cB = m.G5
		*(*int32)(unsafe.Add(a, uint32(cB))) = bS + 1
	}
	if G == 0 {
	} else {
		bT = *(*int32)(unsafe.Add(a, uint32(G)))
		if 1073741823 < bT {
		} else {
			bU = bT + -1
			*(*int32)(unsafe.Add(a, uint32(G))) = bU
			if bU != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, G)
				a = m.M
			}
		}
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
	} else {
		cC = m.G5
		*(*int32)(unsafe.Add(a, uint32(cC))) = bW + 1
	}
	if H == 0 {
	} else {
		bX = *(*int32)(unsafe.Add(a, uint32(H)))
		if 1073741823 < bX {
		} else {
			bY = bX + -1
			*(*int32)(unsafe.Add(a, uint32(H))) = bY
			if bY != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, H)
				a = m.M
			}
		}
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < b0 {
	} else {
		cD = m.G5
		*(*int32)(unsafe.Add(a, uint32(cD))) = b0 + 1
	}
	if I == 0 {
	} else {
		b1 = *(*int32)(unsafe.Add(a, uint32(I)))
		if 1073741823 < b1 {
		} else {
			b2 = b1 + -1
			*(*int32)(unsafe.Add(a, uint32(I))) = b2
			if b2 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, I)
				a = m.M
			}
		}
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < b4 {
	} else {
		cE = m.G5
		*(*int32)(unsafe.Add(a, uint32(cE))) = b4 + 1
	}
	if J == 0 {
	} else {
		b5 = *(*int32)(unsafe.Add(a, uint32(J)))
		if 1073741823 < b5 {
		} else {
			b6 = b5 + -1
			*(*int32)(unsafe.Add(a, uint32(J))) = b6
			if b6 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, J)
				a = m.M
			}
		}
	}
	return 0
}
func Fn9273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, b1, b, n, R, S, ab, b2, b3, ac, b4, ad, b5, ae, af, ag int32
	var b6, ah, b7, ai, aj, ak, b8, al, b9, am, an, ao, ca, ap, cb, aq int32
	var ar, as, cc, at, cd, au, av, aw, ce, ax, cf, ay, az, cg, aA, aB int32
	var T, ch, ci, cj, ck, u, cl, cm, cn, v, co, cp, cq, c, aC, aD int32
	var cr, U, cs, o, aE, aF, ct, cu, cv, aG, d, cw, aH, cx, aI, cy int32
	var cz, e, aJ, aK, aL, cA, cB, V, W, aM, aN, aO, aP, h, f, aQ int32
	var aR, cC, g, aS, p, aT, aU, aV, aW, aX, aY, aZ, a0, a1, cD, cE int32
	var X, Y, a2, a3, a4, a5, i, q, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, Z, j, k, l, bf, bg, bh, bi, bj, bk, w, bl, bm, r, bn int32
	var s, x, bo, bp, y, bq, br, z, bs, bt, A, bu, bv, B, bw, bx int32
	var C, by, bz, D, bA, bB, E, bC, bD, F, bE, bF, bG, bH, cF, cG int32
	var cH, cI, cJ, G, bI, bJ, H, bK, bL, I, bM, bN, J, bO, bP, K int32
	var bQ, bR, L, bS, bT, N, bU, bV, O, bW, bX, P, bY, bZ, b0, t int32
	var Q, cK, cL, cM, cN, cO int64
	_, _, _, _ = ck, cn, cq, cJ
	aa = 0
	b1 = m.G0
	b = b1 - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aa
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	n = m.G1
	cK = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cO
	if l3 == aa {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto a
	}
	if R == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 69957
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 125320
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, u+124861, b+16)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if H == 0 {
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bK {
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bL
	if bL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if I == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bM {
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bN
	if bN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if J == 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bO {
		goto g
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bP
	if bP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if K == 0 {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bQ {
		goto h
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bR
	if bR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if L == 0 {
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		goto i
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bT
	if bT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if N == 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bU {
		goto j
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bV
	if bV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if O == 0 {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bW {
		goto k
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bX
	if bX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if P == 0 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		goto l
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ
	if bZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	b0 = m.G1
	Fn9155(m, b0+69930, 303, b0+2093)
	a = m.M
	t = 0
c:
	m.G0 = b + 192
	return t
a:
	G = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if G == 0 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bI {
		goto b
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ
	if bJ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
A:
	bH = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(bG)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH + 69957
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cG
	cH = m.G15
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, bH+109862, b+80)
	a = m.M
	goto a
O:
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aC {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
P:
	aD = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[93])))
	U = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[94])))
	cs = *(*int32)(unsafe.Add(a, uint32(U)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, cr, U, cs)
	a = m.M
	if o == 0 {
		goto Q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		d = o
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aE + 1
	d = o
B:
	cw = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[95])))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aI == 0 {
		goto R
	}
	cy = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, d, aH)
	a = m.M
	e = cy
S:
	if e != 0 {
		goto T
	}
	aJ = 0
	j = aJ
	k = d
	l = aJ
C:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto D
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if l == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto n
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	w = 332
	if j == 0 {
		r = w
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		r = w
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		r = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	r = w
d:
	bn = m.G1
	Fn9155(m, bn+69930, r, bn+2093)
	a = m.M
	s = 0
U:
	x = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if x == 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if y == 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bq {
		goto p
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = br
	if br != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if z == 0 {
		goto q
	}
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
	A = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if A == 0 {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bu {
		goto r
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bv
	if bv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if B == 0 {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto s
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if C == 0 {
		goto t
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < by {
		goto t
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bz
	if bz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	D = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if D == 0 {
		goto u
	}
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bA {
		goto u
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	if bB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	E = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if E == 0 {
		goto v
	}
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bC {
		goto v
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bD
	if bD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	F = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if F == 0 {
		t = s
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		t = s
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = s
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 69957
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 125320
	co = m.G15
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, v+124861, b+48)
	a = m.M
	goto a
y:
	if l2 != 1 {
		goto N
	}
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 69957
	ch = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, T+109862, b)
	a = m.M
	goto a
z:
	b2 = m.G1
	b3 = Fn9212(m, l3, l1+l2<<2, b+96, b+144, l2, R, b2+69957)
	a = m.M
	if b3 < 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ac != 0 {
		af = ac
		goto W
	}
	b4 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ad {
		goto X
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = ad + 1
X:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ae
	af = ae
W:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ag != 0 {
		aj = ag
		goto Y
	}
	b6 = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ah {
		goto Z
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = ah + 1
Z:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = ai
Y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ak != 0 {
		an = ak
		goto aa
	}
	b8 = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < al {
		goto ab
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = al + 1
ab:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = am
	an = am
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ao != 0 {
		ar = ao
		goto ac
	}
	ca = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ap {
		goto ad
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = ap + 1
ad:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aq
	ar = aq
ac:
	as = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if as != 0 {
		av = as
		goto ae
	}
	cc = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < at {
		goto af
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = at + 1
af:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = au
	av = au
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aw != 0 {
		az = aw
		goto ag
	}
	ce = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ax {
		goto ah
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = ax + 1
ah:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ay
	az = ay
ag:
	if l2 != 0 {
		goto ai
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cg == 0 {
		goto V
	}
ai:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aA != 0 {
		goto aj
	}
	bG = b + 96 | 4
	goto A
M:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ab {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ab + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = S
	goto z
aj:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aB != 0 {
		goto O
	}
	bG = b + 96 | 8
	goto A
E:
	Z = 0
	j = Z
	k = Z
	l = Z
	goto C
Q:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto al
	}
	ct = m.G22
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, aF, cu)
	a = m.M
	if cv == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aG = Fn9158(m, U)
	a = m.M
	if aG == 0 {
		goto E
	}
	d = aG
	goto B
R:
	cz = m.Env.PyObject_GetAttr(m, d, aH)
	a = m.M
	e = cz
	goto S
T:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto F
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cB = m.G12
	if cA == cB {
		goto am
	}
	h = e
	f = 0
	aQ = b + 96 | 4
	aR = -2147483648
an:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	cC = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[96])))
	if g == 0 {
		a0 = h
		a1 = f
		goto ao
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aS + 1
ap:
	p = m.Env.PyObject_Vectorcall(m, h, aQ, aR, g)
	a = m.M
	if f == 0 {
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto G
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto H
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if p != 0 {
		goto aq
	}
	aZ = 0
	a0 = aZ
	a1 = aZ
ao:
	j = a0
	k = 0
	l = a1
	goto C
am:
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aM {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aM + 1
ar:
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aN + 1
as:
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
	h = V
	f = W
	aQ = b + 96
	aR = 1
	goto an
aq:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = m.G12
	if cD == cE {
		goto at
	}
	i = 0
	q = c
	a6 = b + 100
	a7 = -2147483647
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	a8 = Fn9148(m, q, a6, a7)
	a = m.M
	if i == 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto x
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bb {
		goto J
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	if bc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto K
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	if be != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	if a8 != 0 {
		s = a8
		goto U
	}
	r = 331
	goto d
at:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a2 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a2 + 1
av:
	a3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a3 + 1
aw:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto L
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	i = Y
	q = X
	a6 = b + 96
	a7 = 2
	goto au
}
func Fn9775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b9, b, p, ca, P, ak, cb, cc, k, cd, al, ce, am, Q, an, cf int32
	var ao, cg, ap, R, aq, ch, ar, ci, as, S, at, cj, au, ck, av, T int32
	var aw, cl, ax, cm, ay, U, az, cn, aA, co, aB, V, aC, cp, aD, cq int32
	var aE, W, aF, cr, aG, cs, aH, ct, c, cu, aI, cv, aJ, cw, aK, cx int32
	var aL, cy, aM, cz, aN, cA, aO, cB, f, x, cC, cD, cE, aP, aQ, y int32
	var aR, aS, z, aT, aU, A, aV, aW, B, aX, aY, C, aZ, a0, D, a1 int32
	var a2, E, a3, a4, a5, X, Y, Z, aa, ab, ac, ad, ae, a6, cF, af int32
	var cG, q, a7, a8, cH, cI, cJ, a9, d, ba, cK, ag, cL, r, bb, bc int32
	var cM, cN, cO, bd, g, cP, cQ, ah, ai, be, bf, bg, bh, h, l, bi int32
	var bj, cR, i, bk, aj, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, e int32
	var cS, bv, cT, cU, bw, bx, by, bz, cV, cW, cX, cY, n, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, s, t, u, v, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, o, bS, j, F, bT, bU, G, bV, bW, H, bX, bY, I int32
	var bZ, b0, J, b1, b2, K, b3, b4, L, b5, b6, N, b7, b8, w int32
	var O, cZ, c0, c1, c2 int64
	_ = cE
	b9 = m.G0
	b = b9 - 112
	m.G0 = b
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	p = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ca
	cZ = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c2
	if l3 == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P <= -1 {
		goto a
	}
	if P == 0 {
		goto v
	}
	if l2 != 0 {
		goto w
	}
	ak = 0
	cb = m.G1
	cc = Fn9762(m, l3, l1+l2<<2, b+64, b+32, ak, P, cb+27865)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cc < ak {
		goto L
	}
	if k != 0 {
		Q = k
		goto M
	}
	cd = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < al {
		goto N
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = al + 1
N:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	Q = am
M:
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if an != 0 {
		R = an
		goto O
	}
	cf = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ao {
		goto P
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = ao + 1
P:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	R = ap
O:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aq != 0 {
		S = aq
		goto Q
	}
	ch = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ar {
		goto R
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = ar + 1
R:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	S = as
Q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if at != 0 {
		T = at
		goto S
	}
	cj = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < au {
		goto T
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = au + 1
T:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	T = av
S:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aw != 0 {
		U = aw
		goto U
	}
	cl = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ax {
		goto V
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = ax + 1
V:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	U = ay
U:
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az != 0 {
		V = az
		goto W
	}
	cn = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aA {
		goto X
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = aA + 1
X:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	V = aB
W:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC != 0 {
		W = aC
		goto Y
	}
	cp = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aD {
		goto Z
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aD + 1
Z:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	W = aE
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF != 0 {
		X = aF
		Y = Q
		Z = R
		aa = S
		ab = T
		ac = U
		ad = V
		ae = W
		goto x
	}
	cr = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aG {
		goto aa
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = aG + 1
aa:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	X = aH
	Y = Q
	Z = R
	aa = S
	ab = T
	ac = U
	ad = V
	ae = W
x:
	a6 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[102])))
	af = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[103])))
	cG = *(*int32)(unsafe.Add(a, uint32(af)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, cF, af, cG)
	a = m.M
	if q == 0 {
		goto ab
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		d = q
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a7 + 1
	d = q
y:
	ba = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[102])))
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[104])))
	cL = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cK, ag, cL)
	a = m.M
	if r == 0 {
		goto ac
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		g = r
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bb + 1
	g = r
z:
	cP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cQ = m.G12
	if cP == cQ {
		goto ad
	}
	h = 0
	l = g
	bi = b + 64 | 4
	bj = -2147483648
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	cR = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[105])))
	if i == 0 {
		bs = h
		bt = l
		goto af
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bk + 1
ag:
	aj = m.Env.PyObject_Vectorcall(m, l, bi, bj, i)
	a = m.M
	if h == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto A
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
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
	if aj != 0 {
		goto ah
	}
	br = 0
	bs = br
	bt = br
af:
	bE = bs
	bF = bt
	bG = 831
ai:
	s = bE
	t = bF
	u = 0
	v = bG
aj:
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		goto C
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	if u == 0 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bM {
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bN
	if bN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	if s == 0 {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bO {
		goto f
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bP
	if bP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	if t == 0 {
		o = v
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bQ {
		o = v
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bR
	if bR != 0 {
		o = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = v
b:
	bS = m.G1
	Fn9657(m, bS+27850, o, bS+2429)
	a = m.M
	j = 0
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if F == 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		goto h
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bU
	if bU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if G == 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bV {
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bW
	if bW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if H == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if I == 0 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if J == 0 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto l
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b5 {
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b6
	if b6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		w = j
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b7 {
		w = j
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b8
	if b8 != 0 {
		w = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	w = j
c:
	m.G0 = b + 112
	return w
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if y == 0 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto o
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if z == 0 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto p
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if A == 0 {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto q
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if B == 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto s
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto u
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto u
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	a5 = m.G1
	Fn9657(m, a5+27850, 759, a5+2429)
	a = m.M
	w = 0
	goto c
L:
	if k == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 27865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27635
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, x+124861, b)
	a = m.M
	goto a
v:
	if l2 != 0 {
		goto w
	}
	ct = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(ct)))
	if c < 1073741824 {
		goto ak
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cu
al:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cv
am:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cw
an:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cx
ao:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cy
ap:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cz
aq:
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cA
D:
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	X = f
	Y = f
	Z = f
	aa = f
	ab = f
	ac = f
	ad = f
	ae = f
	goto x
ar:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	if c == 1073741817 {
		goto D
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = c + 8
	goto D
as:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	if c < 1073741818 {
		goto ar
	}
	goto aq
at:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	if c != 1073741819 {
		goto as
	}
	goto ap
au:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL
	if c < 1073741820 {
		goto at
	}
	goto ao
av:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK
	if c != 1073741821 {
		goto au
	}
	goto an
aw:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	if c < 1073741822 {
		goto av
	}
	goto am
ak:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	if c != 1073741823 {
		goto aw
	}
	goto al
ab:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto E
	}
	cH = m.G22
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, a8, cI)
	a = m.M
	if cJ != 0 {
		goto ax
	}
	o = 829
	goto b
E:
	a9 = Fn9660(m, af)
	a = m.M
	if a9 != 0 {
		d = a9
		goto y
	}
	o = 829
	goto b
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
F:
	bJ = 0
	s = bJ
	t = bJ
	u = bH
	v = bI
	goto aj
G:
	bH = 0
	bI = 831
	goto F
ac:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto ay
	}
	cM = m.G22
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, bc, cN)
	a = m.M
	if cO == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bd = Fn9660(m, ag)
	a = m.M
	if bd == 0 {
		goto G
	}
	g = bd
	goto z
ad:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < be {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = be + 1
az:
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bf {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bf + 1
aA:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	h = ai
	l = ah
	bi = b + 64
	bj = 1
	goto ae
ah:
	bu = 829
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		bH = aj
		bI = bu
		goto F
	}
	cS = m.G27
	bv = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < bv {
		goto aB
	}
	cT = m.G27
	*(*int32)(unsafe.Add(a, uint32(cT))) = bv + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aj
	cU = m.G27
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cU
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+52))
	by = *(*int32)(unsafe.Add(a, uint32(bw)+56))
	if by == 0 {
		goto I
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if bz == 0 {
		goto I
	}
	cV = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	n = cV
J:
	if n != 0 {
		goto aC
	}
	bE = 0
	bF = e
	bG = bu
	goto ai
I:
	if bx == 0 {
		goto aD
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if cW != 0 {
		cX = Fn9665(m, d, e)
		a = m.M
		n = cX
		goto J
	}
aD:
	cY = Fn9666(m, d, e)
	a = m.M
	n = cY
	goto J
aC:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bC {
		j = n
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	if bD != 0 {
		j = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = n
	goto g
}
func Fn9870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b5, b, ay, b6, J, az, ad, aA, ae, aB, b7, b8, af, aC, ag, aD int32
	var K, b9, ca, cb, cc, cd, aE, ah, ai, aF, ce, aG, aH, aj, w, x int32
	var cf, cg, ch, ci, aI, k, L, N, cj, ak, r, ck, aJ, al, aK, am int32
	var aL, cl, y, i, j, cm, aM, cn, aN, co, cp, c, aO, aP, cq, cr int32
	var d, aQ, aR, aS, aT, aU, aV, aW, cs, ct, cu, cv, z, aX, aY, aZ int32
	var a0, an, a1, a2, a3, a4, a5, a6, ao, a7, a8, a9, ba, bb, bc, l int32
	var bd, cw, O, s, n, cx, be, cy, cz, cA, cB, cC, ap, bf, bg, aq int32
	var cD, bh, ar, bi, cE, cF, as, P, cG, at, cH, B, bj, bk, cI, cJ int32
	var cK, bl, e, au, t, bm, cL, cM, cN, cO, cP, C, D, bn, bo, av int32
	var aw, bp, bq, u, o, Q, R, br, cQ, cR, E, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, f, g, h, bC, S, bD, bE, bF, bG, bH, bI int32
	var F, T, bJ, bK, p, A, q, G, U, bL, bM, V, bN, bO, bP, bQ int32
	var bR, bS, bT, ax, W, X, bU, bV, v, Y, bW, bX, Z, bY, bZ, H int32
	var aa, cS, cT, cU, ab, b0, b1, ac, b2, b3, b4, I int32
	var cV int64
	_, _ = cb, cU
	b5 = m.G0
	b = b5 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ay = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b6
	cV = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cV
	if l3 == 0 {
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto c
	}
	if J == 0 {
		goto A
	}
	az = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto B
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 46136
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27635
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, K+124861, b)
	a = m.M
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b2 {
		goto k
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b3
	if b3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
k:
	b4 = m.G1
	Fn9657(m, b4+46112, 2213, b4+2429)
	a = m.M
	I = 0
e:
	m.G0 = b + 96
	return I
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab == 0 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b0 {
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b1
	if b1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 46136
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 27635
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, aa+124861, b+32)
	a = m.M
	goto c
S:
	H = w + 2
	goto b
T:
	H = w + 3
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(N)+92))
	ak = cj
U:
	r = *(*int32)(unsafe.Add(a, uint32(ak)))
	if r == 0 {
		goto V
	}
	ck = m.G5
	if r != ck {
		goto W
	}
V:
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aJ != 0 {
		ak = aJ
		goto U
	}
	al = 0
	y = al
	i = al
	j = al
X:
	cm = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[108])))
	cn = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aN == 0 {
		goto Y
	}
	co = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, L, aM)
	a = m.M
	c = co
Z:
	if c != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
g:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	bd = *(*int32)(unsafe.Add(a, uint32(N)+88))
	cw = m.G36
	O = 2226
	if bd != 0 {
		goto ab
	}
	f = 0
	g = l
	h = O
a:
	bC = *(*int32)(unsafe.Add(a, uint32(N)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = y
	if S == 0 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bD {
		goto l
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bE
	if bE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	if i == 0 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto m
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	if bG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto n
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	F = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if T == F {
		p = f
		A = F
		q = g
		G = h
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bJ {
		p = f
		A = F
		q = g
		G = h
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bK
	if bK != 0 {
		p = f
		A = F
		q = g
		G = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	p = f
	A = F
	q = g
	G = h
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		goto o
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bM
	if bM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if V == 0 {
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bN {
		goto p
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bO
	if bO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	if p == 0 {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		goto q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if q == 0 {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bR {
		goto r
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bS
	if bS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	bT = m.G1
	Fn9657(m, bT+46112, G, bT+2429)
	a = m.M
	ax = 0
	if A == ax {
		v = ax
		goto s
	}
	W = ax
	X = A
ac:
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bU {
		v = W
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bV
	if bV != 0 {
		v = W
		goto s
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	v = W
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto t
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bW {
		goto t
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bX
	if bX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		I = v
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bY {
		I = v
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bZ
	if bZ != 0 {
		I = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	I = v
	goto e
C:
	aE = (2 - l2) & 3
	if aE == 0 {
		aj = l2
		goto ad
	}
	ah = l2
	ai = b + 56 + l2<<2
	aF = aE
ae:
	ce = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ce == 0 {
		H = ah
		goto b
	}
	aG = ah + 1
	aH = aF + -1
	if aH != 0 {
		ah = aG
		ai = ai + 4
		aF = aH
		goto ae
	}
	aj = aG
ad:
	if uint32(l2+1) < 3 {
		goto f
	}
	w = aj
	x = b + 56 + aj<<2
af:
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	if cf == 0 {
		H = w
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cg != 0 {
		goto ag
	}
	H = w + 1
	goto b
P:
	cc = m.G1
	cd = Fn9762(m, l3, az, b+64, b+56, l2, J, cc+46136)
	a = m.M
	if cd < 0 {
		goto c
	}
	goto C
A:
	if l2 != 2 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aC {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto f
B:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	b7 = m.G1
	b8 = Fn9762(m, l3, az, b+64, b+56, l2, J, b7+46136)
	a = m.M
	if b8 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto C
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	goto B
ag:
	ch = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if ch == 0 {
		goto S
	}
	ci = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if ci == 0 {
		goto T
	}
	aI = w + 4
	if aI != 2 {
		w = aI
		x = x + 16
		goto af
	}
	goto f
W:
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aK + 1
al:
	am = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aL {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aL + 1
am:
	cl = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	y = r
	i = am
	j = cl
	goto X
Y:
	cp = m.Env.PyObject_GetAttr(m, L, aM)
	a = m.M
	c = cp
	goto Z
i:
	P = m.G1
	Fn9657(m, P+46112, 2226, P+2429)
	a = m.M
	Fn9774(m, N, b+84, b+88, b+92)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[102])))
	at = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[109])))
	cH = *(*int32)(unsafe.Add(a, uint32(at)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cG, at, cH)
	a = m.M
	if B == 0 {
		goto an
	}
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		e = B
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bj + 1
	e = B
D:
	au = 2228
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		f = e
		g = l
		h = au
		goto a
	}
	bm = 0
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[110])))
	cN = m.Env.PyDict_SetItem(m, t, cM, k)
	a = m.M
	if bm <= cN {
		goto ao
	}
	f = e
	g = t
	h = au
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	W = ao
	X = z
	goto ac
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aO + 1
aq:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	d = m.Env.PyObject_VectorcallMethod(m, cr, b+64, int32(-2147483647), aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	if d == aS {
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+52))
	aV = *(*int32)(unsafe.Add(a, uint32(aT)+56))
	if aV == 0 {
		goto G
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if aW == 0 {
		goto G
	}
	cs = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	z = cs
H:
	if z == 0 {
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto J
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	if i == an {
		goto u
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if y == 0 {
		goto v
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto v
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if j == 0 {
		goto w
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		goto w
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	ao = m.Env.PyNumber_TrueDivide(m, L, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	if ao != 0 {
		goto ap
	}
	a7 = 0
	p = a7
	A = z
	q = a7
	G = 2230
	goto h
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto K
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba
	if d == ba {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
G:
	if aU == 0 {
		goto ar
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if ct != 0 {
		cu = Fn9665(m, c, d)
		a = m.M
		z = cu
		goto H
	}
ar:
	cv = Fn9666(m, c, d)
	a = m.M
	z = cv
	goto H
ab:
	s = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	n = *(*int32)(unsafe.Add(a, uint32(cw)))
	if s == n {
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cx)+84))
	if be&67108864 == 0 {
		goto as
	}
	cy = Fn9856(m, s, n)
	a = m.M
	as = cy
L:
	if as != 0 {
		goto i
	}
	f = 0
	g = l
	h = O
	goto a
as:
	cz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+84))
	if -1 < cA {
		goto j
	}
	if -1 < be {
		goto j
	}
	cB = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if cB&1073741824 == 0 {
		goto j
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if cC&64 == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if ap == 0 {
		goto at
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if 1 <= bf {
		goto au
	}
	f = 0
	g = l
	h = O
	goto a
j:
	cF = m.Env.PyErr_GivenExceptionMatches(m, s, n)
	a = m.M
	as = cF
	goto L
at:
	ar = s
av:
	if ar == 0 {
		goto aw
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	if bi == n {
		goto i
	}
	ar = bi
	goto av
au:
	bg = bf
	aq = ap + 16
ax:
	cD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cD == n {
		goto i
	}
	bh = bg + -1
	if bh != 0 {
		bg = bh
		aq = aq + 4
		goto ax
	}
	f = 0
	g = l
	h = O
	goto a
aw:
	cE = m.G24
	as = base.B2i32(n == cE)
	goto L
M:
	f = 0
	g = l
	h = 2228
	goto a
an:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto ay
	}
	cI = m.G22
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, bk, cJ)
	a = m.M
	if cK == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bl = Fn9660(m, at)
	a = m.M
	if bl == 0 {
		goto M
	}
	e = bl
	goto D
ao:
	cO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cP = m.G12
	if cO == cP {
		goto az
	}
	u = e
	o = bm
	Q = -2147483645
	R = b + 64 | 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	br = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cR
	E = Fn9643(m, u, R, Q)
	a = m.M
	if o == 0 {
		goto y
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto y
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bu {
		goto N
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	if bv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto O
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	by = 0
	if E == by {
		goto z
	}
	bz = 0
	Fn9698(m, E, bz, bz)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto z
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	f = by
	g = 0
	h = au
	goto a
az:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bn + 1
aA:
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bo + 1
aB:
	av = 4
	aw = b + 64
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		u = C
		o = D
		Q = av
		R = aw
		goto x
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		u = C
		o = D
		Q = av
		R = aw
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = C
	o = D
	Q = av
	R = aw
	goto x
}
func Fn10730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b3, b, i, P, Q, ap, R, b4, b5, aq, b6, ar, b7, as, S int32
	var at, b8, au, b9, av, T, aw, ca, ax, cb, ay, U, az, cc, aA, cd int32
	var aB, V, aC, ce, aD, cf, aE, W, aF, cg, aG, ch, aH, X, aI, ci int32
	var aJ, cj, aK, Y, aL, ck, aM, cl, aN, Z, aO, cm, aP, cn, aQ, aa int32
	var aR, co, aS, cp, aT, ab, aU, cq, aV, cr, aW, ac, aX, ad, aY, aZ int32
	var ae, I, cs, j, ct, a0, cu, a1, cv, cw, cx, k, cy, a2, cz, a3 int32
	var cA, cB, cC, l, cD, a4, cE, a5, cF, cG, cH, a6, cI, t, af, ag int32
	var n, cJ, a7, a8, cK, cL, cM, ah, J, a9, ba, bb, bc, u, v, w int32
	var x, y, K, z, A, B, ai, C, bd, L, be, cN, bf, bg, f, cO int32
	var cP, bh, bi, bj, bk, bl, c, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, cQ, aj, cR, D, bw, bx, cS, cT, cU, by, g, cV, cW, ak, al int32
	var bz, bA, bB, bC, bD, E, o, bE, bF, bG, bH, bI, bJ, bK, d, bL int32
	var cX, cY, cZ, bM, c0, c1, c2, F, bN, c3, c4, c5, c6, e, G, c7 int32
	var bO, bP, bQ, bR, bS, bT, bU, c8, N, am, bV, p, q, bW, r, h int32
	var bX, bY, an, O, bZ, b0, b1, b2 int32
	var H, c9, da, db, dc, dd, de, s int64
	_, _ = cM, cO
	ao = 0
	b3 = m.G0
	b = b3 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	i = m.G1
	c9 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = da
	db = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = de
	if l3 == ao {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto k
	}
	if P == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 16631
	cJ = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cJ
	if -1 < l2 {
		goto A
	}
	a7 = n + 7219
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	if -1 < l2 {
		goto C
	}
	a8 = n + 27635
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	cK = m.G15
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, n+124861, b)
	a = m.M
k:
	ah = 0
E:
	J = *(*int32)(unsafe.Add(a, uint32(b+80+ah)))
	if J == 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ba
	if ba != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
c:
	bb = ah + 4
	if bb != 44 {
		ah = bb
		goto E
	}
	bc = m.G1
	Fn10601(m, bc+16607, 175, bc+2275)
	a = m.M
	b2 = 0
F:
	m.G0 = b + 128
	return b2
d:
	bd = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[120])))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[121])))
	if be < 1 {
		goto m
	}
	cN = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if cN != 48 {
		goto m
	}
	bf = m.G1
	bg = be + -1
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[121]))) = bg
	f = *(*int32)(unsafe.Add(a, uint32(bf+1055396+bg<<2)+1492))
	s = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(f))) = s
	cO = m.Env.PyObject_Init(m, f, L)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bm {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bm + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bn + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bo + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bp + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = A
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bq + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	br = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < br {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = br + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bs + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bt {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bt + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bu + 1
P:
	bv = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[122])))
	aj = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[123])))
	cR = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, aj, cR)
	a = m.M
	if D == 0 {
		goto Q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bw {
		g = D
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bw + 1
	g = D
n:
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = m.G12
	if cV == cW {
		goto R
	}
	bD = b + 36
	E = g
	o = 0
	bE = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	bF = 0
	bG = Fn10598(m, E, bD, bE, bF)
	a = m.M
	if o == bF {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bH {
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bI
	if bI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		goto o
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	if bK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if bG != 0 {
		goto T
	}
	p = 196
	q = c
a:
	bW = m.G1
	Fn10601(m, bW+16607, p, bW+2275)
	a = m.M
	r = 0
	h = q
b:
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		goto p
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	if bY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	an = 0
U:
	O = *(*int32)(unsafe.Add(a, uint32(b+80+an)))
	if O == 0 {
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bZ {
		goto f
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b0
	if b0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
f:
	b1 = an + 4
	if b1 != 44 {
		an = b1
		goto U
	}
	b2 = r
	goto F
j:
	switch l2 {
	case 0:
		goto V
	case 1:
		goto W
	default:
		goto z
	}
l:
	R = 0
	b4 = m.G1
	b5 = Fn10720(m, l3, l1+l2<<2, b+32, R, b+80, l2, P, b4+16631, R)
	a = m.M
	if b5 < R {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aq != 0 {
		S = aq
		goto X
	}
	b6 = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ar {
		goto Y
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = ar + 1
Y:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	S = as
X:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if at != 0 {
		T = at
		goto Z
	}
	b8 = m.G18
	au = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < au {
		goto aa
	}
	b9 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b9))) = au + 1
aa:
	av = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	T = av
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw != 0 {
		U = aw
		goto ab
	}
	ca = m.G18
	ax = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ax {
		goto ac
	}
	cb = m.G18
	*(*int32)(unsafe.Add(a, uint32(cb))) = ax + 1
ac:
	ay = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	U = ay
ab:
	az = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if az != 0 {
		V = az
		goto ad
	}
	cc = m.G18
	aA = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < aA {
		goto ae
	}
	cd = m.G18
	*(*int32)(unsafe.Add(a, uint32(cd))) = aA + 1
ae:
	aB = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	V = aB
ad:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aC != 0 {
		W = aC
		goto af
	}
	ce = m.G17
	aD = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aD {
		goto ag
	}
	cf = m.G17
	*(*int32)(unsafe.Add(a, uint32(cf))) = aD + 1
ag:
	aE = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	W = aE
af:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aF != 0 {
		X = aF
		goto ah
	}
	cg = m.G17
	aG = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aG {
		goto ai
	}
	ch = m.G17
	*(*int32)(unsafe.Add(a, uint32(ch))) = aG + 1
ai:
	aH = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	X = aH
ah:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI != 0 {
		Y = aI
		goto aj
	}
	ci = m.G17
	aJ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aJ {
		goto ak
	}
	cj = m.G17
	*(*int32)(unsafe.Add(a, uint32(cj))) = aJ + 1
ak:
	aK = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	Y = aK
aj:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aL != 0 {
		Z = aL
		goto al
	}
	ck = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aM {
		goto am
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = aM + 1
am:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	Z = aN
al:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aO != 0 {
		aa = aO
		goto an
	}
	cm = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aP {
		goto ao
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = aP + 1
ao:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aQ
	aa = aQ
an:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aR != 0 {
		ab = aR
		goto ap
	}
	co = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aS {
		goto aq
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = aS + 1
aq:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	ab = aT
ap:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aU != 0 {
		u = ab
		v = aU
		w = V
		x = T
		y = U
		K = S
		z = W
		A = X
		B = Y
		ai = Z
		C = aa
		goto d
	}
	cq = m.G17
	aV = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aV {
		goto ar
	}
	cr = m.G17
	*(*int32)(unsafe.Add(a, uint32(cr))) = aV + 1
ar:
	aW = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	u = ab
	v = aW
	w = V
	x = T
	y = U
	K = S
	z = W
	A = X
	B = Y
	ai = Z
	C = aa
	goto d
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	goto l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	cs = m.G18
	j = *(*int32)(unsafe.Add(a, uint32(cs)))
	if j < 1073741824 {
		goto at
	}
	ct = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ct
au:
	cu = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cu
q:
	cw = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cw
	cx = m.G17
	k = *(*int32)(unsafe.Add(a, uint32(cx)))
	if k < 1073741824 {
		goto av
	}
	cy = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cy
aw:
	cz = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cz
r:
	cB = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cB
	cC = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(cC)))
	if l < 1073741824 {
		goto ax
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cD
ay:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cE
s:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cG
	cH = m.G17
	a6 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < a6 {
		goto az
	}
	cI = m.G17
	*(*int32)(unsafe.Add(a, uint32(cI))) = a6 + 1
az:
	t = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	af = m.G18
	ag = m.G5
	u = ag
	v = t
	w = af
	x = af
	y = af
	K = I
	z = t
	A = t
	B = t
	ai = ag
	C = ag
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aZ + 1
	I = ae
	goto g
V:
	ad = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aY {
		I = ad
		goto g
	}
	aZ = aY
	ae = ad
	goto t
W:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aX < 1073741824 {
		aZ = aX
		ae = ac
		goto t
	}
	I = ac
	goto g
aA:
	a1 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a1))) = j + 2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	if 1073741821 < j {
		goto q
	}
	cv = m.G18
	*(*int32)(unsafe.Add(a, uint32(cv))) = j + 3
	goto q
at:
	a0 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a0))) = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	if j != 1073741823 {
		goto aA
	}
	goto au
aB:
	a3 = m.G17
	*(*int32)(unsafe.Add(a, uint32(a3))) = k + 2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	if 1073741821 < k {
		goto r
	}
	cA = m.G17
	*(*int32)(unsafe.Add(a, uint32(cA))) = k + 3
	goto r
av:
	a2 = m.G17
	*(*int32)(unsafe.Add(a, uint32(a2))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2
	if k != 1073741823 {
		goto aB
	}
	goto aw
aC:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = l + 2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	if 1073741821 < l {
		goto s
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = l + 3
	goto s
ax:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	if l != 1073741823 {
		goto aC
	}
	goto ay
A:
	a7 = n + 6745
	goto B
C:
	a8 = n + 125320
	goto D
m:
	cP = *(*int32)(unsafe.Add(a, uint32(L)+152))
	bh = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, L, 0)
	a = m.M
	if bh != 0 {
		c = bh
		goto G
	}
	bi = 175
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		p = bi
		q = bj
		goto a
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	p = bi
	q = bl
	goto a
Q:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto u
	}
	cS = m.G22
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, bx, cT)
	a = m.M
	if cU != 0 {
		goto aD
	}
	p = 196
	q = c
	goto a
u:
	by = Fn10607(m, aj)
	a = m.M
	if by != 0 {
		g = by
		goto n
	}
	p = 196
	q = c
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
R:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bz {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bz + 1
aE:
	bA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bA {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bA + 1
aF:
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto v
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	bD = b + 32
	E = ak
	o = al
	bE = 2
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bG
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		p = 198
		q = c
		goto a
	}
	bL = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[124])))
	cY = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[125])))
	cZ = m.Env.PyDict_SetItem(m, d, cX, cY)
	a = m.M
	if cZ < 0 {
		goto h
	}
	bM = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[126])))
	c1 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[127])))
	c2 = m.Env.PyDict_SetItem(m, d, c0, c1)
	a = m.M
	if c2 < 0 {
		goto h
	}
	F = m.G1
	bN = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[128])))
	c4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[129])))
	c5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[122])))
	c6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[130])))
	e = Fn10594(m, F+929024, bN, c3, c, c4, c5, c6)
	a = m.M
	if e == bN {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
	if G == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	c7 = m.G5
	if K != c7 {
		goto aG
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if bO <= 1073741823 {
		goto aH
	}
	r = e
	h = c
	goto b
w:
	if 1073741823 < am {
		r = N
		h = c
		goto b
	}
	bV = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		r = N
		h = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = N
	h = c
	goto b
aG:
	bT = Fn10731(m, e, K)
	a = m.M
	if bT != 0 {
		goto aI
	}
	bU = m.G1
	Fn10601(m, bU+16607, 239, bU+2275)
	a = m.M
aI:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)))
	N = bT
	am = c8
	goto w
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto x
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	bS = m.G1
	Fn10601(m, bS+16607, 198, bS+2275)
	a = m.M
	r = 0
	h = c
	goto b
aH:
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bP
	N = e
	am = bP
	goto w
}
