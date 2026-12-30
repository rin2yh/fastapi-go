//go:build !arm64 && !amd64

package p46

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p45"
	"unsafe"
)

func Fn845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, bG, b, N, O, P, ak, Q, al, R, am, S, an, T, ao, bH int32
	var ap, bI, aq, bJ, o, ar, U, as, bK, at, bL, au, V, av, bM, aw int32
	var bN, ax, W, ay, bO, az, bP, aA, X, bQ, p, bR, bS, bT, q, aB int32
	var aC, g, r, aD, aE, s, aF, aG, aH, t, aI, aJ, aK, aL, u, aM int32
	var Y, Z, aa, ab, ac, aN, bU, v, aO, ad, bV, aP, bW, aQ, ae, bX int32
	var aR, bY, aS, af, bZ, aT, b0, aU, w, x, e, y, b1, aV, b2, aW int32
	var b3, ag, b4, j, aX, h, b5, aY, aZ, a0, b6, b7, b8, z, a1, a2 int32
	var A, a3, a4, B, a5, a6, C, a7, a8, a9, ba, b9, ca, cb, cc, cd int32
	var bb, d, ce, cf, ah, ai, bc, bd, be, bf, k, i, bg, bh, aj, D int32
	var bi, bj, bk, bl, cg, ch, bm, ci, bn, cj, c, bo, ck, cl, bp, bq int32
	var br, E, F, bs, l, G, bt, bu, H, bv, bw, I, bx, by, J, bz int32
	var bA, K, bB, bC, L, bD, bE, n int32
	var bF, cm, cn, co int64
	_, _, _ = bT, b5, b8
	f = 0
	bG = m.G0
	b = bG - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	N = m.G1
	cm = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == f {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto f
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
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 40702
	b5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto I
	}
	aY = h + 6388
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 1 {
		goto K
	}
	aZ = 5
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	if l2 < 1 {
		goto M
	}
	a0 = h + 27185
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, h+122245, b)
	a = m.M
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	a9 = m.G1
	Fn750(m, a9+40670, 983, a9+3987)
	a = m.M
	n = 0
b:
	m.G0 = b + 128
	return n
w:
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bt {
		goto x
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bu
	if bu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == 0 {
		n = l
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		n = l
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		n = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	n = l
	goto b
c:
	bs = m.G1
	Fn750(m, bs+40670, E, bs+3987)
	a = m.M
	l = 0
	G = F
	goto w
d:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bo + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bp = m.Env.PyObject_VectorcallMethod(m, cl, b+64, int32(-2147483643), int32(0))
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto y
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if bp == 0 {
		goto P
	}
	l = bp
	G = c
	goto w
o:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = m.G27
	if ce == cf {
		goto Q
	}
	k = d
	i = 0
	bg = b + 68
	bh = -2147483648
R:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	D = Fn742(m, k, bg, bh, aj)
	a = m.M
	if i == aj {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto z
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	cg = m.G5
	if D != 0 {
		goto S
	}
	E = 998
	F = cg
	goto c
T:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto A
	}
	b9 = m.G13
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.G5
	cc = m.Env.PyErr_GivenExceptionMatches(m, ba, ca)
	a = m.M
	if cc != 0 {
		goto U
	}
	E = 998
	F = cb
	goto c
e:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aV + 1
V:
	b2 = m.G5
	if e != b2 {
		c = e
		goto d
	}
	aW = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[5])))
	ag = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[6])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, b3, ag, b4)
	a = m.M
	if j == 0 {
		goto T
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		d = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aX + 1
	d = j
	goto o
q:
	g = 0
	switch l2 + -1 {
	case 0:
		Y = g
		Z = f
		aa = g
		ab = g
		goto B
	case 1:
		aJ = f
		aK = g
		aL = g
		goto C
	case 2:
		aG = f
		aH = g
		goto D
	case 3:
		aE = f
		goto E
	case 4:
		goto W
	default:
		goto H
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
r:
	bH = m.G1
	ap = 0
	bI = Fn799(m, l3, l1+l2<<2, b+64, b+96, l2, O, bH+40702, ap)
	a = m.M
	if bI < ap {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aq != 0 {
		U = aq
		goto X
	}
	bJ = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[3])))
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ar + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	U = o
X:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as != 0 {
		V = as
		goto Z
	}
	bK = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < at {
		goto aa
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = at + 1
aa:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	V = au
Z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av != 0 {
		W = av
		goto ab
	}
	bM = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < aw {
		goto ac
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = aw + 1
ac:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	W = ax
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ay != 0 {
		X = ay
		goto ad
	}
	bO = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < az {
		goto ae
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = az + 1
ae:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	X = aA
ad:
	if l2 != 0 {
		w = U
		x = X
		e = V
		y = W
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bQ != 0 {
		w = U
		x = X
		e = V
		y = W
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 40702
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 122704
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, p+122245, b+32)
	a = m.M
	goto f
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	goto r
t:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	goto s
u:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	goto t
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	goto u
G:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	goto v
B:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	if Y != 0 {
		ad = Y
		goto al
	}
	bU = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[3])))
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aO + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	ad = v
al:
	if aa != 0 {
		ae = aa
		goto an
	}
	bV = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < aP {
		goto ao
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = aP + 1
ao:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	ae = aQ
an:
	if ab != 0 {
		af = ab
		goto ap
	}
	bX = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aR {
		goto aq
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aR + 1
aq:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	af = aS
ap:
	if Z != 0 {
		w = ad
		x = Z
		e = ae
		y = af
		goto e
	}
	bZ = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aT {
		goto ar
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aT + 1
ar:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	w = ad
	x = aU
	e = ae
	y = af
	goto e
C:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aM + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	Y = u
	Z = aJ
	aa = aL
	ab = aK
	goto B
D:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aI + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	aJ = aG
	aK = aH
	aL = t
	goto C
E:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aF + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	aG = aE
	aH = s
	goto D
W:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	aE = r
	goto E
I:
	aY = h + 6849
	goto J
K:
	aZ = 1
	goto L
M:
	a0 = h + 122704
	goto N
A:
	cd = m.G5
	bb = Fn752(m, ag)
	a = m.M
	if bb != 0 {
		d = bb
		goto o
	}
	E = 998
	F = cd
	goto c
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bc {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bc + 1
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bd {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bd + 1
ax:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	k = ah
	i = ai
	bg = b + 64
	bh = 1
	goto R
S:
	ch = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < bm {
		c = D
		goto d
	}
	ci = m.G5
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = bn
	if bn != 0 {
		c = D
		goto d
	}
	cj = m.G5
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	c = D
	goto d
P:
	E = 999
	F = c
	goto c
}
func Fn4429(m *base.Module, l0 int32) int32 {
	a := m.M
	var iC, e, iD, da, iE, iF, iG, db, dc, bM, cb, dd, de, df, dg, dh int32
	var di, cc, iH, iI, iJ, iK, cd, dj, ce, dk, iL, dl, cf, iM, dm, iN int32
	var dn, do, dp, dq, dr, ds, dt, cg, w, a3, du, dv, ch, iO, iP, aP int32
	var bN, ax, iQ, iR, dw, dx, iS, dy, dz, ci, a4, iT, iU, cj, bO, ck int32
	var cl, bP, bQ, cm, cn, bR, co, iV, iW, dA, dB, bS, iX, bT, dC, dD int32
	var iY, dE, dF, cp, bU, dG, iZ, dH, dI, cq, cr, dJ, dK, dL, dM, dN int32
	var cs, dO, dP, i0, i1, i2, dQ, i3, dR, dS, i4, a5, a6, dT, dU, dV int32
	var dW, dX, i5, dY, i6, i7, i8, i9, dZ, a7, d0, d1, d2, d3, ja, jb int32
	var d4, jc, jd, je, jf, ct, jg, jh, ji, jj, cu, jk, jl, d5, jm, jn int32
	var jo, jp, jq, ay, jr, bV, js, jt, ju, bW, d6, jv, x, cv, d7, d8 int32
	var aQ, d9, aR, ea, jw, jx, jy, eb, ec, aS, ed, jz, jA, jB, ee, ef int32
	var aT, eg, jC, jD, jE, eh, ei, ej, ek, cw, jF, jG, cx, jH, Z, el int32
	var em, bX, en, aU, eo, jI, jJ, jK, ep, eq, aV, er, jL, jM, jN, es int32
	var et, eu, ev, cy, jO, jP, jQ, az, ew, jR, ex, aW, ey, jS, jT, jU int32
	var ez, eA, eB, eC, cz, jV, jW, eD, jX, aA, eE, jY, eF, aX, eG, jZ int32
	var j0, j1, eH, eI, eJ, eK, cA, j2, j3, eL, j4, aB, eM, j5, eN, aY int32
	var cB, j6, j7, j8, eO, eP, eQ, eR, j9, ka, aa, kb, kc, kd, ke, eS int32
	var eT, eU, eV, eW, cC, kf, kg, kh, aC, eX, ki, eY, aZ, eZ, kj, kk int32
	var kl, e0, e1, e2, e3, cD, km, kn, e4, ko, aD, e5, kp, e6, a0, e7 int32
	var kq, kr, ks, e8, e9, fa, fb, kt, ku, p, fc, bY, q, cE, fd, fe int32
	var ff, s, cF, cG, fg, kv, kw, r, fh, fi, kx, ky, fj, fk, fl, G int32
	var a8, N, fm, fn, kz, kA, kB, cH, fo, kC, kD, kE, a9, kF, kG, kH int32
	var kI, ab, kJ, kK, ba, kL, kM, kN, fp, kO, kP, fq, fr, fs, ft, kQ int32
	var kR, at, kS, fu, fv, fw, fx, kT, kU, kV, fy, fz, fA, fB, fC, fD int32
	var fE, fF, y, fG, bZ, fH, kW, kX, kY, fI, fJ, kZ, k0, k1, cI, fK int32
	var k2, k3, k4, bb, k5, k6, k7, k8, au, k9, bc, fL, fM, la, lb, lc int32
	var fN, fO, H, fP, fQ, fR, ld, le, lf, fS, fT, lg, lh, li, fU, fV int32
	var lj, lk, ll, fW, fX, lm, ln, lo, bd, lp, lq, lr, ls, af, lt, lu int32
	var cJ, fY, be, fZ, f0, lv, lw, lx, f1, f2, f3, b0, ly, f4, lz, lA int32
	var b, O, f5, cK, f6, lB, lC, lD, cL, f7, lE, lF, lG, bf, lH, lI int32
	var lJ, lK, ag, lL, bg, lM, lN, lO, f8, lP, lQ, f9, ga, gb, gc, b1 int32
	var P, gd, ge, lR, lS, lT, cM, gf, lU, lV, lW, bh, lX, lY, lZ, l1 int32
	var ah, l2, bi, l3, l4, l5, gg, l6, l7, gh, gi, gj, gk, Q, gl, cN int32
	var gm, l8, l9, ma, cO, gn, mb, mc, md, bj, me, mf, mg, mh, ai, mi int32
	var bk, mj, mk, ml, gp, mm, mn, gq, gr, gs, gt, b2, R, gu, gv, mo int32
	var mp, mq, cP, gw, mr, ms, mt, bl, mu, mv, mw, mx, aj, my, bm, mz int32
	var mA, mB, gx, mC, mD, gy, gz, gA, gB, S, gC, cQ, gD, mE, mF, mG int32
	var cR, gE, mH, mI, mJ, bn, mK, mL, mM, mN, ak, mO, bo, mP, mQ, mR int32
	var gF, mS, mT, gG, gH, gI, gJ, bp, z, gK, gL, mU, mV, mW, gM, gN int32
	var mX, mY, mZ, cS, gO, m0, m1, m2, bq, m3, m4, m5, m6, al, m7, br int32
	var m8, m9, na, gP, nb, nc, gQ, gR, gS, gT, A, gU, b3, gV, nd, ne int32
	var nf, gW, gX, ng, nh, ni, cT, gY, nj, nk, nl, bs, nm, nn, no, np int32
	var ac, nq, nr, cU, gZ, bt, ns, nt, nu, g0, nv, nw, g1, g2, g3, g4 int32
	var bu, B, g5, g6, nx, ny, nz, g7, g8, nA, nB, nC, cV, g9, nD, nE int32
	var nF, bv, nG, nH, nI, nJ, ad, nK, nL, cW, ha, bw, nM, nN, nO, hb int32
	var nP, nQ, hc, hd, he, hf, C, hg, b4, hh, nR, nS, nT, hi, hj, nU int32
	var nV, nW, cX, hk, nX, nY, nZ, bx, n0, n1, n2, n3, ae, n4, n5, cY int32
	var hl, by, n6, n7, n8, hm, n9, oa, hn, ho, hp, hq, bz, D, hr, hs int32
	var ob, oc, od, ht, hu, oe, of, og, cZ, hv, oh, oi, oj, bA, ok, ol int32
	var om, on, am, oo, bB, op, oq, or, hw, os, ot, hx, hy, hz, hA, E int32
	var hB, b5, hC, ou, ov, ow, hD, hE, ox, oy, oz, c0, hF, oA, oB, oC int32
	var bC, oD, oE, oF, oG, an, oH, bD, oI, oJ, oK, hG, oL, oM, hH, hI int32
	var hJ, hK, bE, F, hL, hM, oN, oO, oP, hN, hO, oQ, oR, oS, c1, hP int32
	var oT, oU, oV, bF, oW, oX, oY, oZ, ao, o0, bG, o1, o2, o3, hQ, o4 int32
	var o5, hR, hS, hT, hU, hV, o6, o7, o8, aE, o9, hW, hX, pa, pb, pc int32
	var hY, hZ, h0, h1, a1, h2, h3, pd, pe, pf, h4, h5, a2, I, J, K int32
	var h6, c2, k, l, n, o, h7, t, u, v, h8, c3, c4, c5, av, aw int32
	var ap, aq, ar, as, h9, ia, ib, ic, id, ie, b6, b7, b8, b9, T, U int32
	var L, V, W, X, Y, ig, ih, aF, aG, aH, aI, aJ, aK, ii, ij, bH int32
	var bI, bJ, bK, bL, f, g, h, i, j, ik, il, aL, aM, aN, aO, im int32
	var in, io, ip, iq, ir, is, pg, ph, pi, c6, c7, it, iu, iv, iw, c int32
	var d, pj, ix, pk, pl, c8, iy, ca, pm, iz, iA, pn, po, pp, pq, pr int32
	var ps, iB, c9 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iL, kJ, kK, kS, k9, lt, lL, l2, mi, my, mO, m7, nq, nK, n4, oo
	_, _, _ = oH, o0, o9
	iC = m.G0
	e = iC - 256
	m.G0 = e
	iD = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[7])))
	if da == 0 {
		goto aM
	}
	if da != l0 {
		goto aN
	}
	c9 = 0
K:
	m.G0 = e + 256
	return c9
aM:
	db = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < db {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = db + 1
aO:
	dc = m.G1
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[7]))) = l0
	bM = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[8]))) = bM
	cb = 0
	if bM != 0 {
		goto aP
	}
	c = cb
	d = 1
a:
	pj = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[7])))
	if ix == 0 {
		goto aQ
	}
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[8])))
	if c^1|base.B2i32(pl == 0) != 0 {
		ca = ix
		goto aR
	}
	c8 = m.G1
	Fn4444(m, c8+48787, d, c8+2932)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[7])))
	if iy == 0 {
		goto i
	}
	ca = iy
aR:
	pm = m.G1
	*(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[7]))) = 0
	iz = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iz {
		goto i
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iA
	if iA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
i:
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[7])))
	if ps != 0 {
		goto aS
	}
	iB = -1
aT:
	c9 = iB
	goto K
aN:
	iE = m.G1
	iF = m.G6
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	m.Env.PyErr_SetString(m, iG, iE+120199)
	a = m.M
	c9 = -1
	goto K
aP:
	dd = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dd {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dd + 1
aU:
	de = m.G1
	df = m.Env.PyImport_AddModuleRef(m, de+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[9]))) = df
	if df == 0 {
		c = cb
		d = 1
		goto a
	}
	dg = m.G1
	dh = m.Env.PyImport_AddModuleRef(m, dg+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[10]))) = dh
	if dh == 0 {
		c = cb
		d = 1
		goto a
	}
	di = 0
	cc = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[7])))
	iI = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[9])))
	iJ = m.Env.PyObject_SetAttrString(m, iH, cc+93996, iI)
	a = m.M
	if !(di <= iJ) {
		c = di
		d = 1
		goto a
	}
	iK = m.G7
	cd = *(*int32)(unsafe.Add(a, uint32(iK)))
	if cd&-65536 == 51314688 {
		goto aV
	}
	dj = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(cd) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(cd)>>(uint(dj)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ce + 48792
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ce + 53884
	dk = e + 48
	iL = m.Env.PyOS_snprintf(m, dk, int32(200), ce+71310, e+dj)
	a = m.M
	dl = 1
	cf = 0
	iM = m.Env.PyErr_WarnEx(m, cf, dk, dl)
	a = m.M
	if iM < cf {
		c = cf
		d = dl
		goto a
	}
aV:
	dm = 0
	iN = m.G1
	dn = m.Env.PyTuple_New(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[11]))) = dn
	if dn == 0 {
		c = dm
		d = 1
		goto a
	}
	do = 0
	dp = m.G1
	dq = m.Env.PyBytes_FromStringAndSize(m, dp+122704, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[12]))) = dq
	if dq == 0 {
		c = do
		d = 1
		goto a
	}
	dr = 0
	ds = m.G1
	dt = m.Env.PyUnicode_FromStringAndSize(m, ds+122704, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[13]))) = dt
	if dt == 0 {
		c = dr
		d = 1
		goto a
	}
	cg = 0
	w = m.Env.PyBytes_FromStringAndSize(m, cg, int32(7666))
	a = m.M
	if w == cg {
		c = cg
		d = 1
		goto a
	}
	a3 = w + 16
	du = 0
	dv = du
	ch = du
aW:
	iO = m.G1
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(iO+320416+ch))))
	aP = dv
	bN = iP | 65280
	ax = ch + 1
aX:
	if bN&1 == 0 {
		goto aY
	}
	iQ = m.G1
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(iQ+320416+ax))))
	*(*uint8)(unsafe.Add(a, uint32(a3+aP))) = uint8(iR)
	dw = 1
	bP = aP + dw
	bQ = ax + dw
aZ:
	if 7666 <= uint32(bP) {
		goto a0
	}
	if bN&512 == 0 {
		dv = bP
		ch = bQ
		goto aW
	}
	aP = bP
	bN = int32(uint32(bN) >> 1)
	ax = bQ
	goto aX
a0:
	if bQ != 4532 {
		goto a1
	}
	cm = 0
	cn = cm
	bR = cm
	co = cm
a2:
	iV = m.G1
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(iV+319488+bR))))
	dA = iW & 1023
	dB = 0
	bS = m.Env.PyUnicode_DecodeUTF8(m, a3+cn, dA, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bS
	if bS == dB {
		bT = bS
		goto L
	}
	if uint32(co) < 61 {
		bT = bS
		goto L
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bT = iX
L:
	if bT != 0 {
		goto a3
	}
	dC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dC {
		goto M
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dD
	if dD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	c = 0
	d = 1
	goto a
aY:
	dx = ax + 2
	iS = m.G1
	dy = iS + 320416 + ax
	dz = int32(*(*int8)(unsafe.Add(a, uint32(dy))))
	ci = dz & 255
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(dy+1))))
	if dz <= -1 {
		goto a4
	}
	cj = dx
	bO = a4
	ck = ci
N:
	cl = bO + 3
	if cl == 0 {
		goto a5
	}
	base.MemoryCopy(m, a3+aP, a3+(aP-(ck+bO))+-3, cl)
a5:
	bP = cl + aP
	bQ = cj
	goto aZ
a4:
	if !(base.I32_extend8_s(a4) < 0) {
		cj = dx
		bO = a4 & 31
		ck = a4<<2&384 + ci
		goto N
	}
	iT = m.G1
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(iT+320416+ax+2))))
	cj = ax + 3
	bO = iU
	ck = a4<<7&16256 + ci
	goto N
O:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = iv
	d = iw
	goto a
a1:
	pg = m.G1
	ph = m.G6
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	m.Env.PyErr_SetString(m, pi, pg+70322)
	a = m.M
	c6 = 0
	c7 = 1
	it = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < it {
		c = c6
		d = c7
		goto a
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iu
	if iu != 0 {
		c = c6
		d = c7
		goto a
	}
	iv = c6
	iw = c7
	goto O
a6:
	cp = dE
	bU = -60
a7:
	dG = m.G1
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32(dG+320352+bU+60))))
	dH = iZ & 1023
	dI = m.Env.PyBytes_FromStringAndSize(m, a3+cp, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG+935940+bU+1108))) = dI
	if dI != 0 {
		goto a8
	}
	cq = 0
	cr = 1
	dJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dJ {
		c = cq
		d = cr
		goto a
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dK
	if dK == 0 {
		iv = cq
		iw = cr
		goto O
	}
	c = cq
	d = cr
	goto a
a3:
	iY = m.G1
	*(*int32)(unsafe.Add(a, uint32(iY+935940+bR+188))) = bT
	dE = cn + dA
	dF = co + 1
	if dF != 215 {
		cn = dE
		bR = bR + 4
		co = dF
		goto a2
	}
	goto a6
a9:
	dM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dM {
		goto P
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dN
	if dN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	cs = 188
ba:
	dO = 0
	dP = 1
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0+935940+cs)))
	i2 = m.Env.PyObject_Hash(m, i1)
	a = m.M
	if i2 == -1 {
		c = dO
		d = dP
		goto a
	}
	dQ = cs + 4
	if dQ != 1108 {
		cs = dQ
		goto ba
	}
	i3 = m.G1
	dR = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[14]))) = dR
	if dR == 0 {
		c = dO
		d = dP
		goto a
	}
	dS = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if dS == 0 {
		goto m
	}
	i4 = m.G1
	a5 = m.Env.PyUnicode_FromStringAndSize(m, i4+102922, int32(9))
	a = m.M
	if a5 == 0 {
		goto m
	}
	a6 = m.Env.PyObject_GetItem(m, dS, a5)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dT {
		goto Q
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dU
	if dU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
Q:
	if a6 == 0 {
		goto m
	}
	dV = m.Env.PyObject_IsTrue(m, a6)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dW {
		goto R
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dX
	if dX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
R:
	if dV == -1 {
		goto m
	}
	i5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[15]))) = dV
bb:
	i8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i8 != 0 {
		goto g
	}
	i9 = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = i9
	dZ = 1
	a7 = m.Env.PyTuple_Pack(m, dZ, e)
	a = m.M
	if a7 == 0 {
		goto bc
	}
	d0 = m.G1
	d1 = Fn4430(m, 0, d0+793552, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[16]))) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < d2 {
		d4 = d1
		goto bd
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = d3
	if d3 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
be:
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[16])))
	d4 = jb
bd:
	if d4 != 0 {
		goto S
	}
bc:
	jc = m.Env.PyErr_Occurred(m)
	a = m.M
	if jc == 0 {
		goto S
	}
	c = 1
	d = dZ
	goto a
a8:
	dL = bU + 4
	if dL != 0 {
		cp = cp + dH
		bU = dL
		goto a7
	}
	goto a9
m:
	dY = 1
	i6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[15]))) = dY
	i7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i7 == 0 {
		goto bb
	}
	c = 1
	d = dY
	goto a
g:
	is = 1
	c = is
	d = is
	goto a
S:
	jd = m.Env.PyErr_Occurred(m)
	a = m.M
	if jd != 0 {
		goto g
	}
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[17])))
	if jf == 0 {
		goto bf
	}
	ct = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[7])))
	jh = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[18])))
	ji = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[19])))
	jj = m.Env.PyObject_SetAttr(m, jg, jh, ji)
	a = m.M
	if jj < 0 {
		goto g
	}
bf:
	cu = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cu == 0 {
		goto g
	}
	jk = m.G1
	jl = m.Env.PyDict_GetItemString(m, cu, jk+48792)
	a = m.M
	if jl != 0 {
		goto bg
	}
	d5 = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[7])))
	jn = m.Env.PyDict_SetItemString(m, cu, d5+48792, jm)
	a = m.M
	if jn < 0 {
		goto g
	}
bg:
	jo = Fn4431(m)
	a = m.M
	if jo < 0 {
		goto g
	}
	jp = Fn4432(m)
	a = m.M
	if jp < 0 {
		goto g
	}
	jq = Fn4433(m)
	a = m.M
	if jq < 0 {
		goto g
	}
	ay = 1
	jr = Fn4434(m)
	a = m.M
	if !(0 <= jr) {
		c = ay
		d = 1
		goto a
	}
	bV = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ju
	bW = 0
	d6 = 3
	jv = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[23])))
	x = Fn4435(m, jv, e+48, d6, bW, bW)
	a = m.M
	if x == bW {
		c = ay
		d = d6
		goto a
	}
	cv = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[22])))
	d8 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[21])))
	aQ = 3
	d9 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[20])))
	aR = Fn4436(m, x, d9)
	a = m.M
	if aR == 0 {
		b6 = aQ
		b7 = x
		b8 = bW
		goto n
	}
	ea = 0
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[8])))
	jy = m.Env.PyDict_SetItem(m, jx, d9, aR)
	a = m.M
	if jy < ea {
		ap = aR
		aq = aQ
		ar = x
		as = ea
		goto h
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eb {
		goto T
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ec
	if ec != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
T:
	aS = Fn4436(m, x, d8)
	a = m.M
	if aS == 0 {
		av = aQ
		aw = x
		goto j
	}
	ed = 0
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[8])))
	jB = m.Env.PyDict_SetItem(m, jA, d8, aS)
	a = m.M
	if jB < ed {
		ap = aS
		aq = aQ
		ar = x
		as = ed
		goto h
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ee {
		goto U
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ef
	if ef != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
U:
	aT = Fn4436(m, x, d7)
	a = m.M
	if aT == 0 {
		av = aQ
		aw = x
		goto j
	}
	eg = 0
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[8])))
	jE = m.Env.PyDict_SetItem(m, jD, d7, aT)
	a = m.M
	if jE < eg {
		ap = aT
		aq = aQ
		ar = x
		as = eg
		goto h
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eh {
		goto V
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ei
	if ei != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
V:
	ej = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ej {
		goto W
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ek
	if ek != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
W:
	cw = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = jG
	cx = 0
	jH = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[26])))
	Z = Fn4435(m, jH, e+48, 2, cx, cx)
	a = m.M
	if Z != 0 {
		goto bh
	}
	c = ay
	d = 5
	goto a
o:
	if aM == 0 {
		goto r
	}
	im = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < im {
		goto r
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = in
	if in != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
r:
	if aO == 0 {
		goto s
	}
	io = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < io {
		goto s
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ip
	if ip != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
s:
	if aN == 0 {
		c = ay
		d = aL
		goto a
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iq {
		c = ay
		d = aL
		goto a
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ir
	if ir != 0 {
		c = ay
		d = aL
		goto a
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	c = ay
	d = aL
	goto a
b:
	ik = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ik {
		aL = f
		aM = g
		aN = h
		aO = i
		goto o
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = il
	if il != 0 {
		aL = f
		aM = g
		aN = h
		aO = i
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aL = f
	aM = g
	aN = h
	aO = i
	goto o
p:
	if bL == 0 {
		aL = bH
		aM = bI
		aN = bJ
		aO = bK
		goto o
	}
	f = bH
	g = bI
	h = bJ
	i = bK
	j = bL
	goto b
l:
	ii = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ii {
		bH = aG
		bI = aH
		bJ = aI
		bK = aJ
		bL = aK
		goto p
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ij
	if ij != 0 {
		bH = aG
		bI = aH
		bJ = aI
		bK = aJ
		bL = aK
		goto p
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	bH = aG
	bI = aH
	bJ = aI
	bK = aJ
	bL = aK
	goto p
f:
	ig = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ig {
		goto X
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ih
	if ih != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	if T == 0 {
		bH = U
		bI = V
		bJ = W
		bK = X
		bL = Y
		goto p
	}
	aF = T
	aG = U
	aH = V
	aI = W
	aJ = X
	aK = Y
	goto l
n:
	b9 = 0
	T = b9
	U = b6
	L = b7
	V = b9
	W = b8
	X = b9
	Y = b9
	goto f
Y:
	ie = 0
	T = h9
	U = ia
	L = ib
	V = ie
	W = ic
	X = id
	Y = ie
	goto f
h:
	h9 = ap
	ia = aq
	ib = ar
	ic = as
	id = 0
	goto Y
j:
	b6 = av
	b7 = aw
	b8 = 0
	goto n
bh:
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[25])))
	bX = 5
	en = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[24])))
	aU = Fn4436(m, Z, en)
	a = m.M
	if aU == 0 {
		b6 = bX
		b7 = Z
		b8 = cx
		goto n
	}
	eo = 0
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[8])))
	jK = m.Env.PyDict_SetItem(m, jJ, en, aU)
	a = m.M
	if jK < eo {
		ap = aU
		aq = bX
		ar = Z
		as = eo
		goto h
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ep {
		goto Z
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eq
	if eq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Z:
	aV = Fn4436(m, Z, em)
	a = m.M
	if aV == 0 {
		av = bX
		aw = Z
		goto j
	}
	er = 0
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[8])))
	jN = m.Env.PyDict_SetItem(m, jM, em, aV)
	a = m.M
	if jN < er {
		ap = aV
		aq = bX
		ar = Z
		as = er
		goto h
	}
	es = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < es {
		goto aa
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = et
	if et != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aa:
	eu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eu {
		goto ab
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ev
	if ev != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ab:
	cy = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[28])))
	jQ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[29])))
	az = Fn4435(m, jP, e+48, 1, jQ, 2)
	a = m.M
	if az == 0 {
		c = 1
		d = 7
		goto a
	}
	ew = 7
	jR = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[27])))
	aW = Fn4436(m, az, ex)
	a = m.M
	if aW == 0 {
		av = ew
		aw = az
		goto j
	}
	ey = 0
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[8])))
	jU = m.Env.PyDict_SetItem(m, jT, ex, aW)
	a = m.M
	if jU < ey {
		ap = aW
		aq = ew
		ar = az
		as = ey
		goto h
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ez {
		goto ac
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eA
	if eA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ac:
	eB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eB {
		goto ad
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eC
	if eC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ad:
	cz = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[31])))
	eD = 1
	jX = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[32])))
	aA = Fn4435(m, jW, e+48, eD, jX, eD)
	a = m.M
	if aA == 0 {
		c = 1
		d = 8
		goto a
	}
	eE = 8
	jY = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[30])))
	aX = Fn4436(m, aA, eF)
	a = m.M
	if aX == 0 {
		av = eE
		aw = aA
		goto j
	}
	eG = 0
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[8])))
	j1 = m.Env.PyDict_SetItem(m, j0, eF, aX)
	a = m.M
	if j1 < eG {
		ap = aX
		aq = eE
		ar = aA
		as = eG
		goto h
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eH {
		goto ae
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eI
	if eI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ae:
	eJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eJ {
		goto af
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eK
	if eK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
af:
	cA = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[30])))
	eL = 1
	j4 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[34])))
	aB = Fn4435(m, j3, e+48, eL, j4, eL)
	a = m.M
	if aB == 0 {
		c = 1
		d = 9
		goto a
	}
	eM = 9
	j5 = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[33])))
	aY = Fn4436(m, aB, eN)
	a = m.M
	if aY == 0 {
		av = eM
		aw = aB
		goto j
	}
	cB = 0
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[8])))
	j8 = m.Env.PyDict_SetItem(m, j7, eN, aY)
	a = m.M
	if !(cB <= j8) {
		h9 = aY
		ia = eM
		ib = aB
		ic = 0
		id = cB
		goto Y
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eO {
		goto ag
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eP
	if eP != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ag:
	eQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eQ {
		goto ah
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eR
	if eR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ah:
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[20])))
	aa = Fn4437(m, ka)
	a = m.M
	if aa == 0 {
		c = 1
		d = 13
		goto a
	}
	kb = m.G22
	if aa == kb {
		goto ai
	}
	kc = m.G21
	if aa == kc {
		goto ai
	}
	kd = m.G5
	if aa != kd {
		goto bi
	}
ai:
	ke = m.G22
	eU = base.B2i32(aa == ke)
bj:
	eV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eV {
		goto aj
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eW
	if eW != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aj:
	if eU == 0 {
		goto q
	}
	cC = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[36])))
	kh = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[37])))
	aC = Fn4435(m, kg, e+48, 1, kh, 2)
	a = m.M
	if aC != 0 {
		goto bk
	}
	c = 1
	d = 14
	goto a
bi:
	eS = 0
	eT = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if eS <= eT {
		eU = eT
		goto bj
	}
	b6 = 13
	b7 = aa
	b8 = eS
	goto n
q:
	kt = m.G13
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ku
	p = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if p != 0 {
		goto bl
	}
	c = 1
	d = 18
	goto a
bk:
	eX = 14
	ki = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[35])))
	aZ = Fn4436(m, aC, eY)
	a = m.M
	if aZ == 0 {
		av = eX
		aw = aC
		goto j
	}
	eZ = 0
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[8])))
	kl = m.Env.PyDict_SetItem(m, kk, eY, aZ)
	a = m.M
	if kl < eZ {
		ap = aZ
		aq = eX
		ar = aC
		as = eZ
		goto h
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e0 {
		goto ak
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e1
	if e1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ak:
	e2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e2 {
		goto al
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = e3
	if e3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
al:
	cD = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[39])))
	e4 = 1
	ko = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[40])))
	aD = Fn4435(m, kn, e+48, e4, ko, e4)
	a = m.M
	if aD == 0 {
		c = 1
		d = 15
		goto a
	}
	e5 = 15
	kp = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[38])))
	a0 = Fn4436(m, aD, e6)
	a = m.M
	if a0 == 0 {
		av = e5
		aw = aD
		goto j
	}
	e7 = 0
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[8])))
	ks = m.Env.PyDict_SetItem(m, kr, e6, a0)
	a = m.M
	if ks < e7 {
		ap = a0
		aq = e5
		ar = aD
		as = e7
		goto h
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e8 {
		goto am
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e9
	if e9 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
am:
	fa = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fa {
		goto q
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fb
	if fb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto q
bl:
	fc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fc {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = fc + 1
bm:
	bY = 18
	q = Fn4438(m, p)
	a = m.M
	if q == 0 {
		cE = 0
		T = p
		U = bY
		L = p
		V = cE
		W = cE
		X = cB
		Y = cE
		goto f
	}
	fd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fd {
		goto an
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fe
	if fe != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
an:
	ff = 0
	s = Fn4439(m, q)
	a = m.M
	if s == 0 {
		cF = 0
		T = cF
		U = bY
		L = p
		V = cF
		W = ff
		X = cF
		Y = q
		goto f
	}
	cG = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[41])))
	kv = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[42])))
	kw = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[43])))
	r = Fn4440(m, s, q, fg, fg, kv, kw)
	a = m.M
	if r == 0 {
		fh = 0
		T = s
		U = bY
		L = p
		V = fh
		W = ff
		X = fh
		Y = q
		goto f
	}
	if q == p {
		goto bn
	}
	fi = 0
	kx = m.G1
	ky = m.Env.PyDict_SetItemString(m, r, kx+95045, p)
	a = m.M
	if ky < fi {
		c3 = bY
		c4 = p
		c5 = fi
		goto t
	}
bn:
	fj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fj {
		goto ao
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fk
	if fk != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	fl = 0
	G = m.Env.PyList_New(m, fl)
	a = m.M
	if G != 0 {
		goto bo
	}
	aF = s
	aG = 18
	aH = r
	aI = 0
	aJ = fl
	aK = q
	goto l
t:
	T = s
	U = c3
	L = c4
	V = r
	W = c5
	X = 0
	Y = q
	goto f
bo:
	a8 = 23
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		c3 = a8
		c4 = G
		c5 = 0
		goto t
	}
	fm = 0
	fn = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[44])))
	kA = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[45])))
	kB = m.Env.PyDict_SetItem(m, N, kz, kA)
	a = m.M
	if kB < fm {
		T = s
		U = a8
		L = G
		V = r
		W = fm
		X = N
		Y = q
		goto f
	}
	cH = 0
	fo = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[46])))
	kD = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[47])))
	kE = m.Env.PyDict_SetItem(m, N, kC, kD)
	a = m.M
	if kE < cH {
		T = s
		U = a8
		L = G
		V = r
		W = cH
		X = N
		Y = q
		goto f
	}
	a9 = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[48])))
	kG = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[42])))
	kH = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[8])))
	kI = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[49])))
	ab = Fn4441(m, a9+793312, kF, kG, kH, kI)
	a = m.M
	if ab == 0 {
		T = s
		U = a8
		L = G
		V = r
		W = cH
		X = N
		Y = q
		goto f
	}
	kJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	kK = m.Env.PyList_Append(m, G, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = N
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ba {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ba + 1
	if ba == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ba
	if ba != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	kL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kM = m.G9
	kN = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[50])))
	if kL != kM {
		goto bp
	}
	kO = m.Env.PyDict_SetItem(m, r, fp, ab)
	a = m.M
	fq = kO
bq:
	fr = 0
	if fr <= fq {
		goto br
	}
	T = s
	U = a8
	L = G
	V = r
	W = ab
	X = fr
	Y = q
	goto f
bp:
	kP = m.Env.PyObject_SetItem(m, r, fp, ab)
	a = m.M
	fq = kP
	goto bq
br:
	fs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fs {
		goto ap
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ft
	if ft != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ap:
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[41])))
	at = Fn4442(m, s, kR, q, r)
	a = m.M
	if at == 0 {
		c3 = 18
		c4 = G
		c5 = 0
		goto t
	}
	kS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	Fn4443(m, G, at)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fu {
		goto aq
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fv
	if fv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aq:
	fw = 0
	fx = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[8])))
	kU = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[41])))
	kV = m.Env.PyDict_SetItem(m, kT, kU, at)
	a = m.M
	if !(fw <= kV) {
		aF = s
		aG = 18
		aH = r
		aI = at
		aJ = fw
		aK = q
		goto l
	}
	fy = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fy {
		goto ar
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fz
	if fz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ar:
	fA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fA {
		goto as
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fB
	if fB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	fC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fC {
		goto at
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fD
	if fD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
at:
	fE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fE {
		goto au
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fF
	if fF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
au:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		c = 1
		d = 28
		goto a
	}
	fG = 0
	bZ = 28
	fH = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[51])))
	kX = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[24])))
	kY = m.Env.PyDict_SetItem(m, y, kW, kX)
	a = m.M
	if kY < fG {
		t = bZ
		u = fG
		v = y
		goto d
	}
	fI = 0
	fJ = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[52])))
	k0 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[21])))
	k1 = m.Env.PyDict_SetItem(m, y, kZ, k0)
	a = m.M
	if k1 < fI {
		t = bZ
		u = fI
		v = y
		goto d
	}
	cI = 0
	fK = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[46])))
	k3 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[47])))
	k4 = m.Env.PyDict_SetItem(m, y, k2, k3)
	a = m.M
	if k4 < cI {
		t = bZ
		u = cI
		v = y
		goto d
	}
	bb = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[53])))
	k6 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[42])))
	k7 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[8])))
	k8 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[54])))
	au = Fn4441(m, bb+793328, k5, k6, k7, k8)
	a = m.M
	if au == 0 {
		t = bZ
		u = cI
		v = y
		goto d
	}
	k9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = y
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bc + 1
	if bc == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	fL = 0
	fM = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[8])))
	lb = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[53])))
	lc = m.Env.PyDict_SetItem(m, la, lb, au)
	a = m.M
	if fL <= lc {
		goto bs
	}
	k = au
	l = 28
	n = 0
	o = fL
c:
	h7 = 0
	aF = k
	aG = l
	aH = n
	aI = h7
	aJ = h7
	aK = o
	goto l
d:
	h8 = 0
	f = t
	g = h8
	h = u
	i = h8
	j = v
	goto b
bs:
	fN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fN {
		goto av
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fO
	if fO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
av:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		c = 1
		d = 33
		goto a
	}
	fP = 0
	fQ = 33
	fR = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[51])))
	le = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[55])))
	lf = m.Env.PyDict_SetItem(m, H, ld, le)
	a = m.M
	if lf < fP {
		c2 = fP
		goto w
	}
	fS = 0
	fT = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[52])))
	lh = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[56])))
	li = m.Env.PyDict_SetItem(m, H, lg, lh)
	a = m.M
	if li < fS {
		c2 = fS
		goto w
	}
	fU = 0
	fV = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[57])))
	lk = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[58])))
	ll = m.Env.PyDict_SetItem(m, H, lj, lk)
	a = m.M
	if ll < fU {
		c2 = fU
		goto w
	}
	fW = 0
	fX = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[46])))
	ln = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[55])))
	lo = m.Env.PyDict_SetItem(m, H, lm, ln)
	a = m.M
	if lo < fW {
		goto aw
	}
	bd = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[59])))
	lq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[42])))
	lr = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[8])))
	ls = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[60])))
	af = Fn4441(m, bd+793344, lp, lq, lr, ls)
	a = m.M
	if af == 0 {
		goto aw
	}
	lt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	lu = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = cJ
	fY = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fY {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fY + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = H
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = be + 1
	if be == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	if be != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	fZ = 0
	f0 = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[8])))
	lw = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[59])))
	lx = m.Env.PyDict_SetItem(m, lv, lw, af)
	a = m.M
	if fZ <= lx {
		goto bu
	}
	t = 33
	u = fZ
	v = af
	goto d
w:
	k = H
	l = fQ
	n = 0
	o = c2
	goto c
aw:
	k = H
	l = fQ
	n = fW
	o = 0
	goto c
bu:
	f1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f1 {
		goto ax
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f2
	if f2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ax:
	f3 = 0
	b0 = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[11])))
	f4 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[62])))
	lz = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[42])))
	lA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[63])))
	b = Fn4440(m, f3, ly, f4, f4, lz, lA)
	a = m.M
	if b == 0 {
		c = 1
		d = 72
		goto a
	}
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		t = 85
		u = f3
		v = b
		goto d
	}
	f5 = 0
	cK = 85
	f6 = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[52])))
	lC = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[45])))
	lD = m.Env.PyDict_SetItem(m, O, lB, lC)
	a = m.M
	if lD < f5 {
		k = O
		l = cK
		n = f5
		o = b
		goto c
	}
	cL = 0
	f7 = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[57])))
	lF = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[64])))
	lG = m.Env.PyDict_SetItem(m, O, lE, lF)
	a = m.M
	if lG < cL {
		I = O
		J = cK
		K = cL
		goto e
	}
	bf = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[65])))
	lI = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[42])))
	lJ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[8])))
	lK = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[66])))
	ag = Fn4441(m, bf+793360, lH, lI, lJ, lK)
	a = m.M
	if ag == 0 {
		I = O
		J = cK
		K = cL
		goto e
	}
	lL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = O
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bg {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bg + 1
	if bg == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bg
	if bg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	lM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lN = m.G9
	lO = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[50])))
	if lM != lN {
		goto bv
	}
	lP = m.Env.PyDict_SetItem(m, b, f8, ag)
	a = m.M
	f9 = lP
bw:
	ga = 0
	if ga <= f9 {
		goto bx
	}
	f = 85
	g = ag
	h = ga
	i = 0
	j = b
	goto b
e:
	h6 = 0
	aF = I
	aG = J
	aH = h6
	aI = h6
	aJ = K
	aK = b
	goto l
bv:
	lQ = m.Env.PyObject_SetItem(m, b, f8, ag)
	a = m.M
	f9 = lQ
	goto bw
bx:
	gb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gb {
		goto ay
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gc
	if gc != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ay:
	b1 = 144
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		a2 = b1
		goto k
	}
	gd = 0
	ge = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[51])))
	lS = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[55])))
	lT = m.Env.PyDict_SetItem(m, P, lR, lS)
	a = m.M
	if gd <= lT {
		goto by
	}
	f = b1
	g = P
	h = gd
	i = 0
	j = b
	goto b
k:
	t = a2
	u = 0
	v = b
	goto d
by:
	cM = 0
	gf = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[46])))
	lV = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[55])))
	lW = m.Env.PyDict_SetItem(m, P, lU, lV)
	a = m.M
	if !(cM <= lW) {
		f = b1
		g = P
		h = cM
		i = 0
		j = b
		goto b
	}
	bh = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[67])))
	lY = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[42])))
	lZ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[8])))
	l1 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[68])))
	ah = Fn4441(m, bh+793376, lX, lY, lZ, l1)
	a = m.M
	if ah == 0 {
		f = b1
		g = P
		h = cM
		i = 0
		j = b
		goto b
	}
	l2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = P
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bi {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bi + 1
	if bi == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bi
	if bi != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l4 = m.G9
	l5 = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[69])))
	if l3 != l4 {
		goto bz
	}
	l6 = m.Env.PyDict_SetItem(m, b, gg, ah)
	a = m.M
	gh = l6
bA:
	gi = 0
	if gi <= gh {
		goto bB
	}
	k = ah
	l = 144
	n = gi
	o = b
	goto c
bz:
	l7 = m.Env.PyObject_SetItem(m, b, gg, ah)
	a = m.M
	gh = l7
	goto bA
bB:
	gj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gj {
		goto az
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gk
	if gk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
az:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		t = 176
		u = 0
		v = b
		goto d
	}
	gl = 0
	cN = 176
	gm = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[51])))
	l9 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[55])))
	ma = m.Env.PyDict_SetItem(m, Q, l8, l9)
	a = m.M
	if ma < gl {
		k = Q
		l = cN
		n = gl
		o = b
		goto c
	}
	cO = 0
	gn = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[46])))
	mc = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[55])))
	md = m.Env.PyDict_SetItem(m, Q, mb, mc)
	a = m.M
	if md < cO {
		I = Q
		J = cN
		K = cO
		goto e
	}
	bj = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[70])))
	mf = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[42])))
	mg = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[8])))
	mh = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[71])))
	ai = Fn4441(m, bj+793392, me, mf, mg, mh)
	a = m.M
	if ai == 0 {
		I = Q
		J = cN
		K = cO
		goto e
	}
	mi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = Q
	bk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bk {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bk + 1
	if bk == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bk
	if bk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	mj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mk = m.G9
	ml = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[72])))
	if mj != mk {
		goto bC
	}
	mm = m.Env.PyDict_SetItem(m, b, gp, ai)
	a = m.M
	gq = mm
bD:
	gr = 0
	if gr <= gq {
		goto bE
	}
	f = 176
	g = ai
	h = gr
	i = 0
	j = b
	goto b
bC:
	mn = m.Env.PyObject_SetItem(m, b, gp, ai)
	a = m.M
	gq = mn
	goto bD
bE:
	gs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gs {
		goto aA
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gt
	if gt != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aA:
	b2 = 250
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		a2 = b2
		goto k
	}
	gu = 0
	gv = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[73])))
	mp = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[55])))
	mq = m.Env.PyDict_SetItem(m, R, mo, mp)
	a = m.M
	if !(gu <= mq) {
		f = b2
		g = R
		h = gu
		i = 0
		j = b
		goto b
	}
	cP = 0
	gw = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[46])))
	ms = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[47])))
	mt = m.Env.PyDict_SetItem(m, R, mr, ms)
	a = m.M
	if !(cP <= mt) {
		f = b2
		g = R
		h = cP
		i = 0
		j = b
		goto b
	}
	bl = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[74])))
	mv = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[42])))
	mw = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[8])))
	mx = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[75])))
	aj = Fn4441(m, bl+793408, mu, mv, mw, mx)
	a = m.M
	if aj == 0 {
		f = b2
		g = R
		h = cP
		i = 0
		j = b
		goto b
	}
	my = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = R
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bm {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bm + 1
	if bm == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	mz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mA = m.G9
	mB = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[76])))
	if mz != mA {
		goto bF
	}
	mC = m.Env.PyDict_SetItem(m, b, gx, aj)
	a = m.M
	gy = mC
bG:
	gz = 0
	if gz <= gy {
		goto bH
	}
	k = aj
	l = 250
	n = gz
	o = b
	goto c
bF:
	mD = m.Env.PyObject_SetItem(m, b, gx, aj)
	a = m.M
	gy = mD
	goto bG
bH:
	gA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gA {
		goto aB
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gB
	if gB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aB:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		t = 309
		u = 0
		v = b
		goto d
	}
	gC = 0
	cQ = 309
	gD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[73])))
	mF = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[77])))
	mG = m.Env.PyDict_SetItem(m, S, mE, mF)
	a = m.M
	if mG < gC {
		k = S
		l = cQ
		n = gC
		o = b
		goto c
	}
	cR = 0
	gE = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[46])))
	mI = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[78])))
	mJ = m.Env.PyDict_SetItem(m, S, mH, mI)
	a = m.M
	if mJ < cR {
		I = S
		J = cQ
		K = cR
		goto e
	}
	bn = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[79])))
	mL = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[42])))
	mM = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[8])))
	mN = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[80])))
	ak = Fn4441(m, bn+793424, mK, mL, mM, mN)
	a = m.M
	if ak == 0 {
		I = S
		J = cQ
		K = cR
		goto e
	}
	mO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = S
	bo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bo {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bo + 1
	if bo == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
C:
	mP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mQ = m.G9
	mR = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[81])))
	if mP != mQ {
		goto bI
	}
	mS = m.Env.PyDict_SetItem(m, b, gF, ak)
	a = m.M
	gG = mS
bJ:
	gH = 0
	if gH <= gG {
		goto bK
	}
	f = 309
	g = ak
	h = gH
	i = 0
	j = b
	goto b
bI:
	mT = m.Env.PyObject_SetItem(m, b, gF, ak)
	a = m.M
	gG = mT
	goto bJ
bK:
	gI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gI {
		goto aC
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gJ
	if gJ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aC:
	bp = 321
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		a2 = bp
		goto k
	}
	gK = 0
	gL = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[73])))
	mV = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[55])))
	mW = m.Env.PyDict_SetItem(m, z, mU, mV)
	a = m.M
	if !(gK <= mW) {
		f = bp
		g = z
		h = gK
		i = 0
		j = b
		goto b
	}
	gM = 0
	gN = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[82])))
	mY = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[83])))
	mZ = m.Env.PyDict_SetItem(m, z, mX, mY)
	a = m.M
	if !(gM <= mZ) {
		f = bp
		g = z
		h = gM
		i = 0
		j = b
		goto b
	}
	cS = 0
	gO = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[46])))
	m1 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[84])))
	m2 = m.Env.PyDict_SetItem(m, z, m0, m1)
	a = m.M
	if !(cS <= m2) {
		f = bp
		g = z
		h = cS
		i = 0
		j = b
		goto b
	}
	bq = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[85])))
	m4 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[42])))
	m5 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[8])))
	m6 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[86])))
	al = Fn4441(m, bq+793440, m3, m4, m5, m6)
	a = m.M
	if al == 0 {
		f = bp
		g = z
		h = cS
		i = 0
		j = b
		goto b
	}
	m7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = z
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < br {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = br + 1
	if br == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m9 = m.G9
	na = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[87])))
	if m8 != m9 {
		goto bL
	}
	nb = m.Env.PyDict_SetItem(m, b, gP, al)
	a = m.M
	gQ = nb
bM:
	gR = 0
	if gR <= gQ {
		goto bN
	}
	k = al
	l = 321
	n = gR
	o = b
	goto c
bL:
	nc = m.Env.PyObject_SetItem(m, b, gP, al)
	a = m.M
	gQ = nc
	goto bM
bN:
	gS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gS {
		goto aD
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gT
	if gT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aD:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		t = 396
		u = 0
		v = b
		goto d
	}
	gU = 0
	b3 = 396
	gV = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[73])))
	ne = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[88])))
	nf = m.Env.PyDict_SetItem(m, A, nd, ne)
	a = m.M
	if nf < gU {
		k = A
		l = b3
		n = gU
		o = b
		goto c
	}
	gW = 0
	gX = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[82])))
	nh = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[83])))
	ni = m.Env.PyDict_SetItem(m, A, ng, nh)
	a = m.M
	if ni < gW {
		k = A
		l = b3
		n = gW
		o = b
		goto c
	}
	cT = 0
	gY = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[46])))
	nk = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[84])))
	nl = m.Env.PyDict_SetItem(m, A, nj, nk)
	a = m.M
	if nl < cT {
		I = A
		J = b3
		K = cT
		goto e
	}
	bs = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[89])))
	nn = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[42])))
	no = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[8])))
	np = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[90])))
	ac = Fn4441(m, bs+793456, nm, nn, no, np)
	a = m.M
	if ac == 0 {
		I = A
		J = b3
		K = cT
		goto e
	}
	nq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	nr = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = cU
	gZ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < gZ {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = gZ + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = A
	bt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bt {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bt + 1
	if bt == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	ns = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nt = m.G9
	nu = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[91])))
	if ns != nt {
		goto bP
	}
	nv = m.Env.PyDict_SetItem(m, b, g0, ac)
	a = m.M
	g1 = nv
bQ:
	g2 = 0
	if g2 <= g1 {
		goto bR
	}
	f = 396
	g = ac
	h = g2
	i = 0
	j = b
	goto b
bP:
	nw = m.Env.PyObject_SetItem(m, b, g0, ac)
	a = m.M
	g1 = nw
	goto bQ
bR:
	g3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < g3 {
		goto aE
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = g4
	if g4 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aE:
	bu = 410
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		a2 = bu
		goto k
	}
	g5 = 0
	g6 = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[73])))
	ny = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[92])))
	nz = m.Env.PyDict_SetItem(m, B, nx, ny)
	a = m.M
	if !(g5 <= nz) {
		f = bu
		g = B
		h = g5
		i = 0
		j = b
		goto b
	}
	g7 = 0
	g8 = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[82])))
	nB = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[83])))
	nC = m.Env.PyDict_SetItem(m, B, nA, nB)
	a = m.M
	if !(g7 <= nC) {
		f = bu
		g = B
		h = g7
		i = 0
		j = b
		goto b
	}
	cV = 0
	g9 = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[46])))
	nE = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[84])))
	nF = m.Env.PyDict_SetItem(m, B, nD, nE)
	a = m.M
	if !(cV <= nF) {
		f = bu
		g = B
		h = cV
		i = 0
		j = b
		goto b
	}
	bv = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[93])))
	nH = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[42])))
	nI = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[8])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[94])))
	ad = Fn4441(m, bv+793472, nG, nH, nI, nJ)
	a = m.M
	if ad == 0 {
		f = bu
		g = B
		h = cV
		i = 0
		j = b
		goto b
	}
	nK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	nL = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = cW
	ha = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ha {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = ha + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = B
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bw + 1
	if bw == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bw
	if bw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	nM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nN = m.G9
	nO = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[95])))
	if nM != nN {
		goto bT
	}
	nP = m.Env.PyDict_SetItem(m, b, hb, ad)
	a = m.M
	hc = nP
bU:
	hd = 0
	if hd <= hc {
		goto bV
	}
	k = ad
	l = 410
	n = hd
	o = b
	goto c
bT:
	nQ = m.Env.PyObject_SetItem(m, b, hb, ad)
	a = m.M
	hc = nQ
	goto bU
bV:
	he = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < he {
		goto aF
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hf
	if hf != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aF:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		t = 421
		u = 0
		v = b
		goto d
	}
	hg = 0
	b4 = 421
	hh = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[73])))
	nS = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[96])))
	nT = m.Env.PyDict_SetItem(m, C, nR, nS)
	a = m.M
	if nT < hg {
		k = C
		l = b4
		n = hg
		o = b
		goto c
	}
	hi = 0
	hj = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[82])))
	nV = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[83])))
	nW = m.Env.PyDict_SetItem(m, C, nU, nV)
	a = m.M
	if nW < hi {
		k = C
		l = b4
		n = hi
		o = b
		goto c
	}
	cX = 0
	hk = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[46])))
	nY = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[84])))
	nZ = m.Env.PyDict_SetItem(m, C, nX, nY)
	a = m.M
	if nZ < cX {
		I = C
		J = b4
		K = cX
		goto e
	}
	bx = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[97])))
	n1 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[42])))
	n2 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[8])))
	n3 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[98])))
	ae = Fn4441(m, bx+793488, n0, n1, n2, n3)
	a = m.M
	if ae == 0 {
		I = C
		J = b4
		K = cX
		goto e
	}
	n4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	n5 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = cY
	hl = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hl {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = hl + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = C
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < by {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = by + 1
	if by == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n7 = m.G9
	n8 = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[99])))
	if n6 != n7 {
		goto bX
	}
	n9 = m.Env.PyDict_SetItem(m, b, hm, ae)
	a = m.M
	hn = n9
bY:
	ho = 0
	if ho <= hn {
		goto bZ
	}
	f = 421
	g = ae
	h = ho
	i = 0
	j = b
	goto b
bX:
	oa = m.Env.PyObject_SetItem(m, b, hm, ae)
	a = m.M
	hn = oa
	goto bY
bZ:
	hp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hp {
		goto aG
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hq
	if hq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aG:
	bz = 434
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		a2 = bz
		goto k
	}
	hr = 0
	hs = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[100])))
	oc = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[33])))
	od = m.Env.PyDict_SetItem(m, D, ob, oc)
	a = m.M
	if !(hr <= od) {
		f = bz
		g = D
		h = hr
		i = 0
		j = b
		goto b
	}
	ht = 0
	hu = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[101])))
	of = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[45])))
	og = m.Env.PyDict_SetItem(m, D, oe, of)
	a = m.M
	if !(ht <= og) {
		f = bz
		g = D
		h = ht
		i = 0
		j = b
		goto b
	}
	cZ = 0
	hv = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[46])))
	oi = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[84])))
	oj = m.Env.PyDict_SetItem(m, D, oh, oi)
	a = m.M
	if !(cZ <= oj) {
		f = bz
		g = D
		h = cZ
		i = 0
		j = b
		goto b
	}
	bA = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[102])))
	ol = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[42])))
	om = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[8])))
	on = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[103])))
	am = Fn4441(m, bA+793504, ok, ol, om, on)
	a = m.M
	if am == 0 {
		f = bz
		g = D
		h = cZ
		i = 0
		j = b
		goto b
	}
	oo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = D
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bB + 1
	if bB == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	op = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oq = m.G9
	or = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[104])))
	if op != oq {
		goto b0
	}
	os = m.Env.PyDict_SetItem(m, b, hw, am)
	a = m.M
	hx = os
b1:
	hy = 0
	if hy <= hx {
		goto b2
	}
	k = am
	l = 434
	n = hy
	o = b
	goto c
b0:
	ot = m.Env.PyObject_SetItem(m, b, hw, am)
	a = m.M
	hx = ot
	goto b1
b2:
	hz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hz {
		goto aH
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hA
	if hA != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aH:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		t = 453
		u = 0
		v = b
		goto d
	}
	hB = 0
	b5 = 453
	hC = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[51])))
	ov = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[55])))
	ow = m.Env.PyDict_SetItem(m, E, ou, ov)
	a = m.M
	if ow < hB {
		k = E
		l = b5
		n = hB
		o = b
		goto c
	}
	hD = 0
	hE = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[101])))
	oy = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[45])))
	oz = m.Env.PyDict_SetItem(m, E, ox, oy)
	a = m.M
	if oz < hD {
		k = E
		l = b5
		n = hD
		o = b
		goto c
	}
	c0 = 0
	hF = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[46])))
	oB = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[84])))
	oC = m.Env.PyDict_SetItem(m, E, oA, oB)
	a = m.M
	if oC < c0 {
		I = E
		J = b5
		K = c0
		goto e
	}
	bC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[105])))
	oE = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[42])))
	oF = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[8])))
	oG = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[106])))
	an = Fn4441(m, bC+793520, oD, oE, oF, oG)
	a = m.M
	if an == 0 {
		I = E
		J = b5
		K = c0
		goto e
	}
	oH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = E
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bD {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bD + 1
	if bD == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bD
	if bD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	oI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oJ = m.G9
	oK = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[107])))
	if oI != oJ {
		goto b3
	}
	oL = m.Env.PyDict_SetItem(m, b, hG, an)
	a = m.M
	hH = oL
b4:
	hI = 0
	if hI <= hH {
		goto b5
	}
	f = 453
	g = an
	h = hI
	i = 0
	j = b
	goto b
b3:
	oM = m.Env.PyObject_SetItem(m, b, hG, an)
	a = m.M
	hH = oM
	goto b4
b5:
	hJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hJ {
		goto aI
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hK
	if hK != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aI:
	bE = 494
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		a2 = bE
		goto k
	}
	hL = 0
	hM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[73])))
	oO = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[55])))
	oP = m.Env.PyDict_SetItem(m, F, oN, oO)
	a = m.M
	if !(hL <= oP) {
		f = bE
		g = F
		h = hL
		i = 0
		j = b
		goto b
	}
	hN = 0
	hO = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[108])))
	oR = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[84])))
	oS = m.Env.PyDict_SetItem(m, F, oQ, oR)
	a = m.M
	if !(hN <= oS) {
		f = bE
		g = F
		h = hN
		i = 0
		j = b
		goto b
	}
	c1 = 0
	hP = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[46])))
	oU = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[47])))
	oV = m.Env.PyDict_SetItem(m, F, oT, oU)
	a = m.M
	if !(c1 <= oV) {
		f = bE
		g = F
		h = c1
		i = 0
		j = b
		goto b
	}
	bF = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[109])))
	oX = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[42])))
	oY = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[8])))
	oZ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[110])))
	ao = Fn4441(m, bF+793536, oW, oX, oY, oZ)
	a = m.M
	if ao == 0 {
		f = bE
		g = F
		h = c1
		i = 0
		j = b
		goto b
	}
	o0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = F
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bG + 1
	if bG == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o2 = m.G9
	o3 = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[111])))
	if o1 != o2 {
		goto b6
	}
	o4 = m.Env.PyDict_SetItem(m, b, hQ, ao)
	a = m.M
	hR = o4
b7:
	hS = 0
	if hS <= hR {
		goto b8
	}
	k = ao
	l = 494
	n = hS
	o = b
	goto c
b6:
	o5 = m.Env.PyObject_SetItem(m, b, hQ, ao)
	a = m.M
	hR = o5
	goto b7
b8:
	hT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hT {
		goto aJ
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hU
	if hU != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aJ:
	hV = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[11])))
	o7 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[62])))
	o8 = m.G8
	aE = Fn4442(m, o8, o7, o6, b)
	a = m.M
	if aE == 0 {
		t = 72
		u = 0
		v = b
		goto d
	}
	o9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	hW = 0
	hX = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[8])))
	pb = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[62])))
	pc = m.Env.PyDict_SetItem(m, pa, pb, aE)
	a = m.M
	if !(hW <= pc) {
		k = aE
		l = 72
		n = hW
		o = b
		goto c
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hY {
		goto aK
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hZ
	if hZ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aK:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h0 {
		goto aL
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h1
	if h1 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aL:
	a1 = m.Env.PyDict_New(m)
	a = m.M
	if a1 == 0 {
		goto g
	}
	h2 = 0
	h3 = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[8])))
	pe = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[112])))
	pf = m.Env.PyDict_SetItem(m, pd, pe, a1)
	a = m.M
	if !(h2 <= pf) {
		t = 1
		u = h2
		v = a1
		goto d
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < h4 {
		goto i
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = h5
	if h5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto i
aQ:
	pn = m.Env.PyErr_Occurred(m)
	a = m.M
	if pn != 0 {
		goto i
	}
	po = m.G1
	pp = m.G3
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	m.Env.PyErr_SetString(m, pq, po+48787)
	a = m.M
	goto i
aS:
	iB = 0
	goto aT
}
func Fn5360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, kp, b, kq, dH, kr, dI, ks, kt, J, ku, dJ, kv, dK, kw, kx int32
	var au, dL, dM, dN, ky, cn, kz, a6, dO, dP, kA, kB, kC, dQ, aL, dR int32
	var dS, dT, dU, kD, dV, kE, dW, kF, kG, K, co, kH, dX, kI, dY, kJ int32
	var kK, bF, dZ, d0, d1, bG, kL, cp, av, kM, d2, cq, d3, cr, d4, kN int32
	var aM, L, N, d5, kO, cs, kP, a7, d6, d7, kQ, kR, kS, d8, O, kT int32
	var d9, kU, ea, kV, kW, x, eb, ec, kX, ed, kY, ee, kZ, k0, u, k1 int32
	var ef, k2, eg, k3, k4, P, k5, eh, k6, ei, k7, k8, Q, ej, ek, k9 int32
	var la, bH, ct, el, em, en, eo, a8, ep, y, eq, lb, ac, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, ad, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, eN, eO, ae, eP, eQ, eR, eS, bI, eT, eU, eV, bJ int32
	var eW, eX, eY, eZ, lc, bK, aw, af, ld, e0, le, lf, lg, lh, li, cu int32
	var e1, e2, cv, lj, e3, cw, e4, lk, ll, cx, e5, ax, e6, e7, lm, cy int32
	var ln, a9, e8, e9, lo, lp, lq, fa, R, lr, fb, ls, fc, lt, lu, S int32
	var fd, fe, lv, lw, cz, cA, ff, fg, fh, fi, ba, aN, fj, fk, bb, fl int32
	var fm, fn, fo, bc, fp, fq, fr, z, bd, bL, fs, ft, fu, T, fv, lx int32
	var fw, fx, fy, cB, fz, be, fA, cC, fB, bf, fC, bg, fD, fE, fF, bM int32
	var fG, fH, fI, fJ, fK, fL, aO, bN, bO, ly, lz, bP, fM, fN, fO, fP int32
	var fQ, fR, cD, aP, fS, bQ, fT, fU, fV, fW, cE, fX, fY, fZ, f0, n int32
	var f1, lA, cF, lB, bh, cG, f2, f3, lC, lD, lE, cH, bR, lF, bi, bS int32
	var f4, f5, lG, lH, U, bT, lI, lJ, bU, bV, f6, f7, f8, f9, cI, ga int32
	var bj, gb, cJ, lK, lL, ay, gc, aQ, gd, ge, gf, gg, gh, cK, gi, gj int32
	var cL, gk, gl, lM, cM, lN, bk, gm, gn, lO, lP, lQ, gp, A, lR, gq int32
	var lS, gr, lT, lU, bW, gs, lV, lW, bX, cN, gt, gu, gv, gw, bl, gx int32
	var gy, gz, lX, bY, gA, gB, cO, gC, gD, gE, gF, c, gG, gH, gI, gJ int32
	var lY, cP, lZ, bm, gK, gL, l3, l4, l5, cQ, cR, gM, az, l6, gN, l7 int32
	var gO, l8, l9, B, gP, cS, gQ, gR, ma, gS, mb, gT, mc, md, aA, me int32
	var mf, bZ, cT, gU, gV, gW, gX, aB, bn, gY, gZ, mg, aC, g0, g1, g2 int32
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, mh, hg, bo int32
	var mi, hh, mj, mk, hi, hj, hk, hl, hm, ml, mm, hn, V, ho, hp, hq int32
	var hr, hs, mn, cU, mo, bp, ht, hu, mp, mq, mr, hv, v, hw, b0, ms int32
	var mt, aR, hx, hy, cV, mu, hz, mv, hA, mw, mx, aS, b1, my, mz, b2 int32
	var cW, hB, hC, hD, hE, hF, bq, hG, hH, br, b3, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, bs, mA, mB, hQ, e, hR, hS, hT, hU, hV, hW, b4, mC int32
	var mD, W, C, mE, hX, mF, hY, mG, mH, aT, mI, mJ, b5, cX, hZ, h0 int32
	var h1, h2, h3, bt, h4, cY, l, h5, h6, h7, h8, bu, h9, mK, mL, ia int32
	var ib, bv, ic, mM, id, cZ, ie, ig, bw, mN, mO, mP, mQ, c0, ih, ii int32
	var mR, mS, mT, bx, ij, c1, ik, il, im, c2, by, bz, in, io, p, ip int32
	var iq, c3, mU, c4, aU, bA, ir, is, it, c5, mV, iu, mW, mX, iv, iw int32
	var ix, iy, mY, mZ, m0, iz, iA, iB, iC, d, f, iD, k, iE, c6, m1 int32
	var m2, ag, c7, o, c8, m3, m4, m5, m6, c9, m7, m8, m9, na, iF, iG int32
	var iH, iI, iJ, X, nb, nc, nd, ne, nf, iK, ng, iL, nh, ni, nj, nk int32
	var nl, nm, nn, no, np, iM, iN, nq, nr, da, bB, iO, iP, db, dc, iQ int32
	var iR, b6, aV, b7, ns, aD, iS, b8, bC, iT, iU, iV, iW, iX, iY, dd int32
	var de, df, dg, dh, di, dj, iZ, i0, i1, nt, i2, nu, i3, nv, nw, Y int32
	var i4, nx, i5, ny, i6, nz, nA, w, i7, i8, dk, nB, nC, ah, nD, i9 int32
	var nE, ja, nF, nG, q, jb, jc, nH, jd, nI, je, nJ, nK, Z, nL, jf int32
	var nM, jg, nN, nO, aa, jh, nP, ji, nQ, jj, nR, nS, aE, jk, jl, nT int32
	var nU, b9, dl, jm, jn, jo, jp, jq, aW, jr, js, nV, aF, jt, nW, nX int32
	var ju, jv, jw, jx, jy, jz, jA, jB, jC, dm, jD, jE, jF, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, jG, dw, jH, jI, jJ, jK, jL, bD, dx, bE int32
	var jM, jN, jO, aX, jP, jQ, jR, jS, jT, jU, jV, jW, dy, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, jX, jY, dz, g, h, i, j, dA int32
	var dB, dC, dD, dE, dF, aY, aZ, a0, a1, a2, a3, a4, a5, jZ, r, s int32
	var t, D, ab, E, F, G, H, I, ca, j0, j1, j2, j3, cb, j4, j5 int32
	var cc, j6, j7, j8, j9, ka, kb, kc, dG, cd, ce, cf, cg, ch, ci, cj int32
	var ck, kd, ke, cl, cm, aG, aH, aI, aJ, aK, kf, kg, kh, ki, kj, kk int32
	var kl, km, kn, ko int32
	_, _, _, _, _ = lz, mQ, mT, m0, np
	at = 0
	kp = m.G0
	b = kp - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	kq = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[113])))
	kr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if dI == at {
		goto bu
	}
	ks = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, l1, dH)
	a = m.M
	J = ks
bv:
	if J == 0 {
		goto m
	}
	ku = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[114])))
	kv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if dK == 0 {
		goto bw
	}
	kw = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, J, dJ)
	a = m.M
	au = kw
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	if au != 0 {
		goto by
	}
	jN = J
	jO = 2283
bz:
	aX = 0
	jP = jN
	jQ = aX
	jR = jO
	jS = aX
	jT = aX
	jU = aX
	jV = aX
	jW = aX
bA:
	dy = 0
	ai = dy
	aj = dy
	ak = dy
	al = jP
	am = jQ
	an = jR
	ao = jS
	ap = jT
	aq = jU
	ar = jV
	as = jW
f:
	jX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jX {
		r = ai
		s = aj
		t = ak
		D = am
		ab = an
		E = ao
		F = ap
		G = aq
		H = ar
		I = as
		goto b
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jY
	if jY != 0 {
		r = ai
		s = aj
		t = ak
		D = am
		ab = an
		E = ao
		F = ap
		G = aq
		H = ar
		I = as
		goto b
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	r = ai
	s = aj
	t = ak
	D = am
	ab = an
	E = ao
	F = ap
	G = aq
	H = ar
	I = as
b:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ca == 0 {
		goto n
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < j0 {
		goto n
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = j1
	if j1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
n:
	if r == 0 {
		goto o
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < j2 {
		goto o
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = j3
	if j3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cb == 0 {
		goto p
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < j4 {
		goto p
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = j5
	if j5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
p:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cc == 0 {
		goto q
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < j6 {
		goto q
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = j7
	if j7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
q:
	if t == 0 {
		goto r
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < j8 {
		goto r
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = j9
	if j9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if s == 0 {
		goto s
	}
	ka = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ka {
		goto s
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kb
	if kb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	kc = m.G1
	Fn4944(m, kc+83601, ab, kc+3579)
	a = m.M
	dG = 0
	if E == dG {
		cl = b
		cm = dG
		aG = D
		aH = F
		aI = G
		aJ = H
		aK = I
		goto t
	}
	cd = b
	ce = dG
	cf = D
	cg = E
	ch = F
	ci = G
	cj = H
	ck = I
bB:
	kd = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < kd {
		cl = cd
		cm = ce
		aG = cf
		aH = ch
		aI = ci
		aJ = cj
		aK = ck
		goto t
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ke
	if ke != 0 {
		cl = cd
		cm = ce
		aG = cf
		aH = ch
		aI = ci
		aJ = cj
		aK = ck
		goto t
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	cl = cd
	cm = ce
	aG = cf
	aH = ch
	aI = ci
	aJ = cj
	aK = ck
t:
	if aH == 0 {
		goto u
	}
	kf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kf {
		goto u
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kg
	if kg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
u:
	if aG == 0 {
		goto v
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kh {
		goto v
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ki
	if ki != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
v:
	if aJ == 0 {
		goto w
	}
	kj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kj {
		goto w
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kk
	if kk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
w:
	if aI == 0 {
		goto x
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kl {
		goto x
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = km
	if km != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
x:
	if aK == 0 {
		goto y
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kn {
		goto y
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ko
	if ko != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
y:
	m.G0 = cl + 112
	return cm
bu:
	kt = m.Env.PyObject_GetAttr(m, l1, dH)
	a = m.M
	J = kt
	goto bv
c:
	jZ = 0
	r = aY
	s = jZ
	t = jZ
	D = aZ
	ab = a0
	E = a1
	F = a2
	G = a3
	H = a4
	I = a5
	goto b
z:
	dF = 0
	aY = dF
	aZ = dA
	a0 = dB
	a1 = dC
	a2 = dD
	a3 = dF
	a4 = dE
	a5 = dF
	goto c
a:
	dA = g
	dB = h
	dC = i
	dD = j
	dE = 0
	goto z
m:
	dz = 0
	g = dz
	h = 2283
	i = dz
	j = dz
	goto a
bw:
	kx = m.Env.PyObject_GetAttr(m, J, dJ)
	a = m.M
	au = kx
	goto bx
by:
	dL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dL {
		goto ae
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dM
	if dM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	dN = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[115])))
	cn = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[116])))
	kz = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, ky, cn, kz)
	a = m.M
	if a6 == 0 {
		goto bC
	}
	dO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dO {
		aL = a6
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dO + 1
	aL = a6
af:
	dR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dR {
		goto ag
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dS
	if dS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dT {
		goto ah
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dU
	if dU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ah:
	if au == aL {
		goto bD
	}
	kD = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[113])))
	kE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(kE)+72))
	if dW == 0 {
		goto bE
	}
	kF = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, l1, dV)
	a = m.M
	K = kF
bF:
	if K != 0 {
		goto bG
	}
	co = 0
	g = co
	h = 2284
	i = co
	j = co
	goto a
bC:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto bH
	}
	kA = m.G13
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_GivenExceptionMatches(m, dP, kB)
	a = m.M
	if kC == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	dQ = Fn4947(m, cn)
	a = m.M
	if dQ == 0 {
		goto m
	}
	aL = dQ
	goto af
g:
	f1 = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[115])))
	cF = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[116])))
	lB = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, lA, cF, lB)
	a = m.M
	if bh == 0 {
		goto bI
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cG {
		bi = bh
		bS = cG
		goto ai
	}
	f2 = cG + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f2
	bi = bh
	bS = f2
ai:
	if 1073741823 < bS {
		goto aj
	}
	f4 = bS + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f4
	if f4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aj:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f5
	if n != bi {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[117])))
	U = Fn4925(m, lH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	bT = 2294
	if U != 0 {
		goto bK
	}
	g = 0
	h = bT
	i = n
	j = f5
	goto a
bD:
	d1 = b + 68
	bG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kL = *(*int32)(unsafe.Add(a, uint32(bG)+92))
	cp = kL
bL:
	av = *(*int32)(unsafe.Add(a, uint32(cp)))
	if av == 0 {
		goto bM
	}
	kM = m.G5
	if av != kM {
		goto bN
	}
bM:
	d2 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if d2 != 0 {
		cp = d2
		goto bL
	}
	cq = 0
	aM = cq
	L = cq
	N = cq
bO:
	d5 = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[115])))
	cs = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[118])))
	kP = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, kO, cs, kP)
	a = m.M
	if a7 == 0 {
		goto bP
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < d6 {
		O = a7
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = d6 + 1
	O = a7
ak:
	kT = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[119])))
	kU = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(kU)+72))
	if ea == 0 {
		goto bQ
	}
	kV = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, O, d9)
	a = m.M
	x = kV
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	if x == 0 {
		ae = O
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eb {
		goto al
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ec
	if ec != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
al:
	kX = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[120])))
	kY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if ee == 0 {
		goto bS
	}
	kZ = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, l1, ed)
	a = m.M
	u = kZ
bT:
	if u == 0 {
		goto A
	}
	k1 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[121])))
	k2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(k2)+72))
	if eg == 0 {
		goto bU
	}
	k3 = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, l0, ef)
	a = m.M
	P = k3
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	if P == 0 {
		ae = u
		goto d
	}
	k5 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[122])))
	k6 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if ei == 0 {
		goto bW
	}
	k7 = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, P, eh)
	a = m.M
	Q = k7
bX:
	if Q == 0 {
		ae = u
		goto d
	}
	ej = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ej {
		goto am
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ek
	if ek != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	k9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	la = m.G27
	if k9 == la {
		goto bY
	}
	a8 = x
	ep = d1
	y = 0
	eq = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	lb = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	if ac == 0 {
		goto b0
	}
	er = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < er {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = er + 1
b1:
	es = m.Env.PyObject_Vectorcall(m, a8, ep, eq, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = es
	if y == 0 {
		goto B
	}
	et = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < et {
		goto B
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eu
	if eu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	ev = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ev {
		goto an
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ew
	if ew != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	ex = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ex {
		goto ao
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ey
	if ey != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	ez = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ez {
		goto ap
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eA
	if eA != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eB {
		goto aq
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eC
	if eC != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aq:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eD
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if es == eD {
		goto b2
	}
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eE
	if L == eE {
		goto C
	}
	eF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eF {
		goto C
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eG
	if eG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	if aM == 0 {
		goto D
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eH {
		goto D
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eI
	if eI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
D:
	if N == 0 {
		n = ad
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eJ {
		n = ad
		goto g
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eK
	if eK != 0 {
		n = ad
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	n = ad
	goto g
bE:
	kG = m.Env.PyObject_GetAttr(m, l1, dV)
	a = m.M
	K = kG
	goto bF
bG:
	kH = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[114])))
	kI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if dY == 0 {
		goto b3
	}
	kJ = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, K, dX)
	a = m.M
	bF = kJ
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bF
	if bF != 0 {
		goto b5
	}
	jN = K
	jO = 2284
	goto bz
b3:
	kK = m.Env.PyObject_GetAttr(m, K, dX)
	a = m.M
	bF = kK
	goto b4
b5:
	dZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dZ {
		goto ar
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d0
	if d0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	n = bF
	goto g
bN:
	d3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d3 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = d3 + 1
b6:
	cr = *(*int32)(unsafe.Add(a, uint32(av)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < d4 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = d4 + 1
b7:
	kN = m.Env.PyException_GetTraceback(m, av)
	a = m.M
	aM = av
	L = cr
	N = kN
	goto bO
h:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bI == 0 {
		goto E
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eT {
		goto E
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = eU
	if eU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
E:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eV
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bJ == eV {
		goto F
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eW {
		goto F
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eX
	if eX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
F:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(bG)+88))
	lc = m.G11
	bK = 2290
	if eZ == eY {
		aP = bK
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	af = *(*int32)(unsafe.Add(a, uint32(lc)))
	if aw == af {
		goto G
	}
	ld = *(*int32)(unsafe.Add(a, uint32(af)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(ld)+84))
	if e0&67108864 == 0 {
		goto b8
	}
	le = Fn5253(m, aw, af)
	a = m.M
	cx = le
as:
	if cx == 0 {
		aP = bK
		goto j
	}
G:
	e5 = m.G1
	Fn4944(m, e5+83601, 2290, e5+3579)
	a = m.M
	Fn5254(m, bG, b+108, b+104, b+100)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e6 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = e6 + 1
b9:
	e7 = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[115])))
	cy = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[124])))
	ln = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, lm, cy, ln)
	a = m.M
	if a9 == 0 {
		goto ca
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e8 {
		R = a9
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = e8 + 1
	R = a9
at:
	lr = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[125])))
	ls = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(ls)+72))
	if fc == 0 {
		goto cb
	}
	lt = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, R, fb)
	a = m.M
	S = lt
cc:
	if S == 0 {
		z = R
		goto e
	}
	fd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fd {
		goto au
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fe
	if fe != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
au:
	lv = *(*int32)(unsafe.Add(a, uint32(S)+4))
	lw = m.G27
	if lv == lw {
		goto cd
	}
	ba = S
	aN = 0
	fj = -2147483647
	fk = d1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	bb = Fn4931(m, ba, fk, fj)
	a = m.M
	if aN == 0 {
		goto H
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fl {
		goto H
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fm
	if fm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	fn = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fn {
		goto av
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fo
	if fo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
av:
	bc = 0
	if bb == bc {
		z = bc
		goto e
	}
	fp = 0
	Fn4979(m, bb, fp, fp, ax)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fq {
		z = bc
		goto e
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fr
	if fr != 0 {
		z = bc
		goto e
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	z = bc
e:
	bd = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bL
	if z == bL {
		goto I
	}
	fs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fs {
		goto I
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ft
	if ft != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	fu = *(*int32)(unsafe.Add(a, uint32(bd)+92))
	T = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(fu))) = fv
	if T == fv {
		goto cf
	}
	lx = m.G5
	if T != lx {
		goto cg
	}
cf:
	fw = 0
	if T == fw {
		goto J
	}
	fx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fx {
		goto J
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fy
	if fy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	fB = 0
	bf = fB
	fC = fw
	bg = fB
ch:
	Fn5254(m, bd, b+96, b+92, b+88)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fD {
		goto aw
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fE
	if fE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aw:
	fF = *(*int32)(unsafe.Add(a, uint32(bd)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fC
	if bM == 0 {
		goto K
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fG {
		goto K
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fH
	if fH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
K:
	if bg == 0 {
		goto L
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fI {
		goto L
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fJ
	if fJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
L:
	if bf == 0 {
		goto M
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fK {
		goto M
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fL
	if fL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
M:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bO == 0 {
		goto ax
	}
	ly = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	if ly == aO {
		goto ax
	}
	lz = m.Env.PyException_SetTraceback(m, bO, aO)
	a = m.M
ax:
	bP = *(*int32)(unsafe.Add(a, uint32(bd)+88))
	*(*int32)(unsafe.Add(a, uint32(bd)+88)) = bO
	if bP == 0 {
		goto N
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fM {
		goto N
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = fN
	if fN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
N:
	if bN == 0 {
		goto O
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fO {
		goto O
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fP
	if fP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
O:
	if aO == 0 {
		goto P
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fQ {
		goto P
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fR
	if fR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
P:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	aP = 2292
j:
	fS = *(*int32)(unsafe.Add(a, uint32(bG)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = aM
	if bQ == 0 {
		goto Q
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fT {
		goto Q
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fU
	if fU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
Q:
	if L == 0 {
		goto R
	}
	fV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fV {
		goto R
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fW
	if fW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
R:
	cE = 0
	if N == cE {
		goto S
	}
	fX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fX {
		goto S
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fY
	if fY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	fZ = 0
	g = fZ
	h = aP
	i = cE
	j = fZ
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto h
bP:
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 == 0 {
		goto ci
	}
	kQ = m.G13
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.Env.PyErr_GivenExceptionMatches(m, d7, kR)
	a = m.M
	if kS == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	d8 = Fn4947(m, cs)
	a = m.M
	if d8 == 0 {
		goto A
	}
	O = d8
	goto ak
bQ:
	kW = m.Env.PyObject_GetAttr(m, O, d9)
	a = m.M
	x = kW
	goto bR
b2:
	if ad == 0 {
		goto T
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eR {
		goto T
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eS
	if eS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eP {
		goto h
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eQ
	if eQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto h
bS:
	k0 = m.Env.PyObject_GetAttr(m, l1, ed)
	a = m.M
	u = k0
	goto bT
bU:
	k4 = m.Env.PyObject_GetAttr(m, l0, ef)
	a = m.M
	P = k4
	goto bV
bW:
	k8 = m.Env.PyObject_GetAttr(m, P, eh)
	a = m.M
	Q = k8
	goto bX
bY:
	bH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(x)+12))
	el = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < el {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = el + 1
cj:
	em = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < em {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = em + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bH
	en = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < en {
		goto ay
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eo
	if eo != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ay:
	a8 = bH
	ep = b + 64
	y = ct
	eq = 2
	goto bZ
b0:
	if y == 0 {
		goto U
	}
	eL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eL {
		goto U
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eM
	if eM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	eN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eN {
		ae = u
		goto d
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eO
	if eO != 0 {
		ae = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ae = u
	goto d
b8:
	lf = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+84))
	if -1 < lg {
		goto k
	}
	if -1 < e0 {
		goto k
	}
	lh = *(*int32)(unsafe.Add(a, uint32(aw)+84))
	if lh&1073741824 == 0 {
		goto k
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if li&64 == 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aw)+172))
	if cu == 0 {
		goto cl
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	if e1 < 1 {
		aP = bK
		goto j
	}
	e2 = e1
	cv = cu + 16
cm:
	lj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if lj == af {
		goto G
	}
	e3 = e2 + -1
	if e3 == 0 {
		aP = bK
		goto j
	}
	e2 = e3
	cv = cv + 4
	goto cm
k:
	ll = m.Env.PyErr_GivenExceptionMatches(m, aw, af)
	a = m.M
	cx = ll
	goto as
cl:
	cw = aw
cn:
	if cw == 0 {
		goto co
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(cw)+128))
	if e4 != af {
		cw = e4
		goto cn
	}
	goto G
co:
	lk = m.G15
	cx = base.B2i32(af == lk)
	goto as
ca:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto az
	}
	lo = m.G13
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = m.Env.PyErr_GivenExceptionMatches(m, e9, lp)
	a = m.M
	if lq != 0 {
		goto cp
	}
	z = 0
	goto e
az:
	fa = Fn4947(m, cy)
	a = m.M
	if fa != 0 {
		R = fa
		goto at
	}
	z = 0
	goto e
cp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
cb:
	lu = m.Env.PyObject_GetAttr(m, R, fb)
	a = m.M
	S = lu
	goto cc
cd:
	cz = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ff {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ff + 1
cq:
	fg = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fg {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fg + 1
cr:
	fh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fh {
		goto aA
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fi
	if fi != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aA:
	ba = cz
	aN = cA
	fj = 2
	fk = b + 64
	goto ce
cg:
	cB = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fz {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fz + 1
cs:
	be = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if be != 0 {
		goto ct
	}
	cC = 0
aB:
	bf = cC
	fC = T
	bg = cB
	goto ch
ct:
	fA = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fA {
		cC = be
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = fA + 1
	cC = be
	goto aB
S:
	f0 = 0
	g = f0
	h = aP
	i = cE
	j = f0
	goto a
i:
	jM = 0
	g = jM
	h = bE
	i = n
	j = jM
	goto a
bI:
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 == 0 {
		goto aC
	}
	lC = m.G13
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_GivenExceptionMatches(m, f3, lD)
	a = m.M
	if lE != 0 {
		goto cu
	}
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH
	g = cH
	h = 2293
	i = n
	j = cH
	goto a
aC:
	bR = Fn4947(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bR
	if bR != 0 {
		goto cv
	}
	bE = 2293
	goto i
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
cv:
	lF = *(*int32)(unsafe.Add(a, uint32(bR)))
	bi = bR
	bS = lF
	goto ai
bJ:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gk
	gl = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[115])))
	cM = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[126])))
	lN = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, lM, cM, lN)
	a = m.M
	if bk == gk {
		goto cw
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gm {
		A = bk
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gm + 1
	A = bk
aD:
	lR = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[127])))
	lS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if gr == 0 {
		goto cx
	}
	lT = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, l0, gq)
	a = m.M
	bW = lT
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	gs = 2300
	if bW != 0 {
		goto cz
	}
	hc = A
	hd = gs
	he = n
	hf = 0
cA:
	jH = hc
	jI = 0
	jJ = hd
	jK = he
	jL = hf
cB:
	bD = 0
	r = bD
	s = bD
	t = jH
	D = jI
	ab = jJ
	E = jK
	F = jL
	G = bD
	H = bD
	I = bD
	goto b
bK:
	lI = *(*int32)(unsafe.Add(a, uint32(U)+4))
	lJ = m.G27
	if lI == lJ {
		goto cC
	}
	cI = 0
	ga = b + 68
	bj = U
	gb = -2147483647
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cI
	cJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lL
	ay = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[130])))
	if ay == 0 {
		bE = bT
		goto i
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gc {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gc + 1
cE:
	aQ = m.Env.PyObject_Vectorcall(m, bj, ga, gb, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	Fn4894(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gd {
		goto aE
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ge
	if ge != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aE:
	gf = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gf {
		goto aF
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gg
	if gg != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aF:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gh
	if aQ == gh {
		bE = bT
		goto i
	}
	cK = 0
	Fn4979(m, aQ, cK, cK, cK)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gi {
		goto aG
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gj
	if gj != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aG:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cL
	g = cL
	h = bT
	i = n
	j = cL
	goto a
cC:
	bU = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(U)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < f6 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = f6 + 1
cF:
	f7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < f7 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = f7 + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	f8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f8 {
		goto aH
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f9
	if f9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aH:
	cI = bU
	ga = b + 64
	bj = bV
	gb = 2
	goto cD
aI:
	bE = 2300
	goto i
cw:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto cH
	}
	lO = m.G13
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = m.Env.PyErr_GivenExceptionMatches(m, gn, lP)
	a = m.M
	if lQ == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	gp = Fn4947(m, cM)
	a = m.M
	if gp == 0 {
		goto aI
	}
	A = gp
	goto aD
cx:
	lU = m.Env.PyObject_GetAttr(m, l0, gq)
	a = m.M
	bW = lU
	goto cy
V:
	g = 0
	h = gP
	i = c
	j = dx
	goto a
cI:
	mh = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[113])))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+100))
	mi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(mi)+76))
	if hh == 0 {
		goto cJ
	}
	mj = m.T0[hh].(func(*base.Module, int32, int32, int32) int32)(m, l1, hg, bo)
	a = m.M
	hi = mj
cK:
	hj = 0
	if hi < hj {
		dx = hj
		goto V
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hk {
		goto aJ
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hl
	if hl != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
	hm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hm {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hm + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	hn = 0
	V = m.Env.PyObject_VectorcallMethod(m, mm, b+64, int32(-2147483646), hn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	ho = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ho {
		goto aK
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hp
	if hp != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if V != 0 {
		goto cM
	}
	g = 0
	h = 2304
	i = c
	j = hn
	goto a
cz:
	lV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	lW = m.G27
	if lV == lW {
		goto cN
	}
	bl = A
	gx = b + 68
	gy = 0
	gz = -2147483646
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gy
	lX = Fn4931(m, bl, gx, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lX
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY == 0 {
		goto W
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gA {
		goto W
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gB
	if gB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gC = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gC {
		goto aL
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = gD
	if gD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gE = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gE {
		goto aM
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gF
	if gF != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aM:
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c == 0 {
		bE = gs
		goto i
	}
	gG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gG {
		goto aN
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gH
	if gH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aN:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gI
	gJ = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[115])))
	cP = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[132])))
	lZ = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, lY, cP, lZ)
	a = m.M
	if bm == gI {
		goto cP
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gK {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = gK + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	az = bm
cR:
	l6 = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[133])))
	l7 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if gO == 0 {
		goto cS
	}
	l8 = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, az, gN)
	a = m.M
	B = l8
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	gP = 2303
	cS = 0
	if B == cS {
		dx = cS
		goto V
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gQ {
		goto aO
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gR
	if gR != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aO:
	ma = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[113])))
	mb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(mb)+72))
	if gT == 0 {
		goto cU
	}
	mc = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, l1, gS)
	a = m.M
	aA = mc
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	if aA == 0 {
		dx = cS
		goto V
	}
	me = *(*int32)(unsafe.Add(a, uint32(B)+4))
	mf = m.G27
	if me == mf {
		goto cW
	}
	aB = 0
	bn = B
	gY = -2147483647
	gZ = b + 68
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	mg = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[134])))
	if aC == 0 {
		hb = aB
		goto cY
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < g0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = g0 + 1
cZ:
	g1 = m.Env.PyObject_Vectorcall(m, bn, gZ, gY, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g1
	if aB == 0 {
		goto X
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < g2 {
		goto X
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = g3
	if g3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
X:
	g4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < g4 {
		goto aP
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = g5
	if g5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < g6 {
		goto aQ
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g7
	if g7 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aQ:
	g8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g8 {
		goto aR
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = g9
	if g9 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aR:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ha
	if g1 != 0 {
		goto cI
	}
	hb = ha
cY:
	hc = hb
	hd = gP
	he = c
	hf = 0
	goto cA
cN:
	bX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bX
	cN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gt {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = gt + 1
c0:
	gu = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gu {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gu + 1
c1:
	gv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gv {
		goto aS
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gw
	if gw != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aS:
	bl = cN
	gx = b + 64
	gy = bX
	gz = 3
	goto cO
cP:
	gL = m.Env.PyErr_Occurred(m)
	a = m.M
	if gL == 0 {
		goto aT
	}
	l3 = m.G13
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = m.Env.PyErr_GivenExceptionMatches(m, gL, l4)
	a = m.M
	if l5 != 0 {
		goto c2
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	g = cQ
	h = 2303
	i = c
	j = cQ
	goto a
aT:
	cR = Fn4947(m, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cR
	if cR != 0 {
		az = cR
		goto cR
	}
	gM = 0
	g = gM
	h = 2303
	i = c
	j = gM
	goto a
c2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
cS:
	l9 = m.Env.PyObject_GetAttr(m, az, gN)
	a = m.M
	B = l9
	goto cT
cU:
	md = m.Env.PyObject_GetAttr(m, l1, gS)
	a = m.M
	aA = md
	goto cV
cW:
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < gU {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = gU + 1
c3:
	gV = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gV {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gV + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	gW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gW {
		goto aU
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gX
	if gX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aU:
	aB = cT
	bn = bZ
	gY = 2
	gZ = b + 64
	goto cX
cJ:
	mk = m.Env.PyObject_SetAttr(m, l1, hg, bo)
	a = m.M
	hi = mk
	goto cK
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
	hq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hq {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hq + 1
c5:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hr
	hs = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[115])))
	cU = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[135])))
	mo = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, mn, cU, mo)
	a = m.M
	if bp == hr {
		goto c6
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ht {
		v = bp
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ht + 1
	v = bp
aV:
	hw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hw {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = hw + 1
c7:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	aR = m.Env.PyObject_VectorcallMethod(m, mt, b+64, int32(-2147483647), b0)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hx {
		goto aW
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hy
	if hy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aW:
	cV = 2308
	if aR != 0 {
		goto c8
	}
	jH = v
	jI = b0
	jJ = cV
	jK = c
	jL = V
	goto cB
Y:
	g = 0
	h = dw
	i = c
	j = V
	goto a
aX:
	dw = 2308
	goto Y
c6:
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		goto c9
	}
	mp = m.G13
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = m.Env.PyErr_GivenExceptionMatches(m, hu, mq)
	a = m.M
	if mr == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	hv = Fn4947(m, cU)
	a = m.M
	if hv == 0 {
		goto aX
	}
	v = hv
	goto aV
c8:
	mu = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[137])))
	mv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(mv)+72))
	if hA == 0 {
		goto da
	}
	mw = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, l1, hz)
	a = m.M
	aS = mw
db:
	if aS != 0 {
		goto dc
	}
	b1 = 0
	r = aR
	s = b1
	t = v
	D = b0
	ab = cV
	E = c
	F = V
	G = b1
	H = b1
	I = b1
	goto b
da:
	mx = m.Env.PyObject_GetAttr(m, l1, hz)
	a = m.M
	aS = mx
	goto db
dc:
	my = *(*int32)(unsafe.Add(a, uint32(v)+4))
	mz = m.G27
	if my == mz {
		goto dd
	}
	hF = b + 68
	bq = v
	hG = 0
	hH = -2147483646
de:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hG
	br = Fn4931(m, bq, hF, hH)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b3 == 0 {
		goto Z
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hI {
		goto Z
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hJ
	if hJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	hK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hK {
		goto aY
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hL
	if hL != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aY:
	hM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hM {
		goto aZ
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hN
	if hN != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aZ:
	hO = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hO {
		goto a0
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hP
	if hP != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a0:
	if br == 0 {
		dw = cV
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	bs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[138])))
	hQ = 0
	e = m.Env.PyObject_VectorcallMethod(m, mB, b+64, int32(-2147483645), hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	if bs == hQ {
		goto aa
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hR {
		goto aa
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hS
	if hS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	hT = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hT {
		goto a1
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hU
	if hU != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a1:
	if e != 0 {
		goto df
	}
	dw = 2306
	goto Y
dd:
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b2
	cW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hB {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = hB + 1
dg:
	hC = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hC {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = hC + 1
dh:
	hD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hD {
		goto a2
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hE
	if hE != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a2:
	hF = b + 64
	bq = cW
	hG = b2
	hH = 3
	goto de
df:
	hV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hV {
		goto a3
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hW
	if hW != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a3:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b4
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[139])))
	W = Fn4925(m, mD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	C = 2311
	if W == b4 {
		g = b4
		h = C
		i = c
		j = e
		goto a
	}
	mE = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[113])))
	mF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(mF)+72))
	if hY == 0 {
		goto di
	}
	mG = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, l1, hX)
	a = m.M
	aT = mG
dj:
	if aT == 0 {
		g = b4
		h = C
		i = c
		j = e
		goto a
	}
	mI = *(*int32)(unsafe.Add(a, uint32(W)+4))
	mJ = m.G27
	if mI == mJ {
		goto dk
	}
	h3 = -2147483647
	bt = W
	h4 = b + 68
	cY = 0
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	l = Fn4931(m, bt, h4, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	Fn4894(m, cY)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < h5 {
		goto a4
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = h6
	if h6 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
a4:
	h7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < h7 {
		goto a5
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = h8
	if h8 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
a5:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bu
	if l == bu {
		g = bu
		h = C
		i = c
		j = e
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mK = m.G29
	if h9 == mK {
		goto dm
	}
	mL = m.G28
	if h9 != mL {
		goto dn
	}
	ia = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ia != 2 {
		bw = ia
		goto a6
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(ib)))
	ic = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ic {
		id = ib
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ic + 1
	mM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	id = mM
do:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv
	cZ = *(*int32)(unsafe.Add(a, uint32(id)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if ie <= 1073741823 {
		il = ie
		im = bv
		c2 = cZ
		goto a7
	}
	by = bv
	bz = cZ
a8:
	in = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < in {
		d = by
		f = bz
		goto l
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = io
	if io == 0 {
		iA = l
		iB = by
		iC = bz
		goto a9
	}
	d = by
	f = bz
l:
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iD
	k = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	if k != 0 {
		goto dp
	}
	iE = 0
	aY = iE
	aZ = d
	a0 = 2312
	a1 = c
	a2 = e
	a3 = iE
	a4 = f
	a5 = iD
	goto c
di:
	mH = m.Env.PyObject_GetAttr(m, l1, hX)
	a = m.M
	aT = mH
	goto dj
dk:
	b5 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(W)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < hZ {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = hZ + 1
dq:
	h0 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < h0 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = h0 + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b5
	h1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < h1 {
		goto ba
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = h2
	if h2 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ba:
	h3 = 2
	bt = b5
	h4 = b + 64
	cY = cX
	goto dl
ab:
	jG = 0
	r = jG
	s = dt
	t = jG
	D = d
	ab = du
	E = c
	F = e
	G = k
	H = f
	I = dv
	goto b
bb:
	aY = i4
	aZ = d
	a0 = 2318
	a1 = c
	a2 = e
	a3 = k
	a4 = f
	a5 = 0
	goto c
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cd = b
	ce = jC
	cf = d
	cg = c
	ch = e
	ci = k
	cj = f
	ck = w
	goto bB
bc:
	ds = 0
	if dp == ds {
		r = dn
		s = do
		t = ds
		D = d
		ab = dq
		E = c
		F = e
		G = k
		H = f
		I = dr
		goto b
	}
	ai = dn
	aj = do
	ak = ds
	al = dp
	am = d
	an = dq
	ao = c
	ap = e
	aq = k
	ar = f
	as = dr
	goto f
dt:
	i0 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < i0 {
		goto bd
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = i1
	if i1 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bd:
	nt = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[113])))
	nu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(nu)+72))
	if i3 == 0 {
		goto du
	}
	nv = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, l1, i2)
	a = m.M
	Y = nv
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	i4 = 0
	if Y == i4 {
		goto bb
	}
	nx = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[140])))
	ny = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if i6 == 0 {
		goto dw
	}
	nz = m.T0[i6].(func(*base.Module, int32, int32) int32)(m, Y, i5)
	a = m.M
	w = nz
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	if w == 0 {
		goto bb
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < i7 {
		goto be
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = i8
	if i8 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
be:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dk
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[141])))
	ah = Fn4925(m, nC)
	a = m.M
	if ah != 0 {
		goto dy
	}
	aY = dk
	aZ = d
	a0 = 2320
	a1 = c
	a2 = e
	a3 = k
	a4 = f
	a5 = w
	goto c
ac:
	iZ = 0
	r = iZ
	s = de
	t = df
	D = dg
	ab = dh
	E = c
	F = e
	G = di
	H = dj
	I = iZ
	goto b
a9:
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
	d = iB
	f = iC
	goto l
dn:
	p = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if p == 0 {
		g = bu
		h = C
		i = c
		j = e
		goto a
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ip {
		goto bf
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iq
	if iq != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bf:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c3
	mU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(mU)+112))
	aU = m.T0[c4].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	if aU == c3 {
		ir = c3
		goto dz
	}
	bA = m.T0[c4].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if bA != 0 {
		goto dA
	}
	ir = 1
dz:
	is = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < is {
		goto bg
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = it
	if it != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bg:
	c5 = 0
	mV = Fn5162(m)
	a = m.M
	if mV == c5 {
		goto dB
	}
	dA = 0
	dB = C
	dC = c
	dD = e
	dE = c5
	goto z
a7:
	*(*int32)(unsafe.Add(a, uint32(c2))) = il + 1
	by = im
	bz = c2
	goto a8
dC:
	bx = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	ij = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ij {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ij + 1
dD:
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ik = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741824 <= ik {
		by = bx
		bz = c1
		goto a8
	}
	il = ik
	im = bx
	c2 = c1
	goto a7
a6:
	if bw < 3 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	mN = m.G1
	mO = m.G17
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = m.Env.PyErr_Format(m, mP, mN+122329, b+16)
	a = m.M
	g = bu
	h = C
	i = c
	j = e
	goto a
dm:
	ig = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ig == 2 {
		goto dC
	}
	bw = ig
	goto a6
dE:
	c0 = 0
	if bw < c0 {
		g = c0
		h = C
		i = c
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bw
	ih = m.G1
	if bw == 1 {
		goto dF
	}
	ii = 27185
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ih + ii
	mR = m.G17
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = m.Env.PyErr_Format(m, mS, ih+52540, b+32)
	a = m.M
	g = c0
	h = C
	i = c
	j = e
	goto a
dF:
	ii = 122704
	goto dG
dH:
	iz = iw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iz
	if iz != 0 {
		d = aU
		f = bA
		goto l
	}
	iA = p
	iB = aU
	iC = bA
	goto a9
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ir
	ix = m.G1
	if aU != 0 {
		goto dI
	}
	iy = 27185
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ix + iy
	mY = m.G17
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_Format(m, mZ, ix+52540, b+48)
	a = m.M
	dA = 0
	dB = C
	dC = c
	dD = e
	dE = c5
	goto z
dA:
	iu = 0
	mW = m.T0[c4].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	mX = Fn5165(m, mW, 2)
	a = m.M
	if !(iu <= mX) {
		iv = 0
		de = p
		df = bA
		dg = iv
		dh = C
		di = iv
		dj = iu
		goto ac
	}
	iw = *(*int32)(unsafe.Add(a, uint32(p)))
	if iw <= 1073741823 {
		goto dH
	}
	d = aU
	f = bA
	goto l
dI:
	iy = 122704
	goto dJ
dp:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c6
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[142])))
	ag = Fn4925(m, m2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	c7 = 2313
	if ag == 0 {
		aY = 0
		aZ = d
		a0 = c7
		a1 = c
		a2 = e
		a3 = k
		a4 = f
		a5 = c6
		goto c
	}
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		aY = 0
		aZ = d
		a0 = 2315
		a1 = c
		a2 = e
		a3 = k
		a4 = f
		a5 = c6
		goto c
	}
	c8 = 0
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[143])))
	m5 = m.G22
	m6 = m.Env.PyDict_SetItem(m, o, m4, m5)
	a = m.M
	if !(c8 <= m6) {
		c9 = 0
		ai = c8
		aj = c9
		ak = c9
		al = o
		am = d
		an = 2315
		ao = c
		ap = e
		aq = k
		ar = f
		as = c9
		goto f
	}
	m7 = m.G22
	if d == m7 {
		goto bh
	}
	m8 = m.G21
	if d == m8 {
		goto bh
	}
	m9 = m.G5
	if d != m9 {
		goto dK
	}
bh:
	na = m.G22
	iH = base.B2i32(d == na)
dL:
	if iH == 0 {
		goto dM
	}
	iI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iI {
		X = d
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iI + 1
	X = d
bi:
	nb = m.G5
	if X != nb {
		goto dN
	}
	nc = m.G1
	nd = m.G10
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	m.Env.PyErr_SetString(m, ne, nc+61584)
	a = m.M
	nf = m.G5
	iK = 0
	ai = c8
	aj = o
	ak = iK
	al = nf
	am = d
	an = 2315
	ao = c
	ap = e
	aq = k
	ar = f
	as = iK
	goto f
dK:
	iF = 0
	iG = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if iF <= iG {
		iH = iG
		goto dL
	}
	dt = o
	du = 2315
	dv = iF
	goto ab
dM:
	iJ = m.Env.PyDict_New(m)
	a = m.M
	if iJ != 0 {
		X = iJ
		goto bi
	}
	dt = o
	du = 2315
	dv = 0
	goto ab
dN:
	ng = m.Env.PyDict_Update(m, o, X)
	a = m.M
	if -1 < ng {
		goto dO
	}
	iL = 0
	nh = m.G4
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.Env.PyErr_ExceptionMatches(m, ni)
	a = m.M
	if nj == iL {
		goto dP
	}
	nk = *(*int32)(unsafe.Add(a, uint32(X)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nl
	nm = m.G1
	nn = m.G10
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = m.Env.PyErr_Format(m, no, nm+54983, b)
	a = m.M
dP:
	dn = iL
	do = o
	dp = X
	dq = 2315
	dr = 0
	goto bc
dO:
	iM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iM {
		goto bj
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iN
	if iN != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bj:
	nq = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	nr = m.G27
	if nq == nr {
		goto dQ
	}
	b6 = b + 64 | 4
	aV = 0
	b7 = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	ns = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[144])))
	if aD == 0 {
		de = o
		df = aV
		dg = d
		dh = c7
		di = k
		dj = f
		goto ac
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iS {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = iS + 1
dR:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bC = m.Env.PyObject_Vectorcall(m, b8, b6, b7, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bC
	Fn4894(m, aV)
	a = m.M
	iT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iT {
		goto bk
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iU
	if iU != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bk:
	iV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iV {
		goto bl
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iW
	if iW != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bl:
	iX = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iX {
		goto bm
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = iY
	if iY != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bm:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dd
	if bC != 0 {
		goto dt
	}
	de = dd
	df = dd
	dg = d
	dh = c7
	di = k
	dj = f
	goto ac
dQ:
	da = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	iO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iO {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = iO + 1
dS:
	iP = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < iP {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = iP + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = da
	db = 2
	dc = b + 64
	iQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iQ {
		b6 = dc
		aV = bB
		b7 = db
		goto ad
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iR
	if iR != 0 {
		b6 = dc
		aV = bB
		b7 = db
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	b6 = dc
	aV = bB
	b7 = db
	goto ad
du:
	nw = m.Env.PyObject_GetAttr(m, l1, i2)
	a = m.M
	Y = nw
	goto dv
dw:
	nA = m.Env.PyObject_GetAttr(m, Y, i5)
	a = m.M
	w = nA
	goto dx
dy:
	nD = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[145])))
	nE = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(nE)+72))
	if ja == 0 {
		goto dU
	}
	nF = m.T0[ja].(func(*base.Module, int32, int32) int32)(m, ah, i9)
	a = m.M
	q = nF
dV:
	if q != 0 {
		goto dW
	}
	jP = ah
	jQ = d
	jR = 2320
	jS = c
	jT = e
	jU = k
	jV = f
	jW = w
	goto bA
dU:
	nG = m.Env.PyObject_GetAttr(m, ah, i9)
	a = m.M
	q = nG
	goto dV
dW:
	jb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jb {
		goto bn
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jc
	if jc != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bn:
	nH = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[137])))
	nI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	je = *(*int32)(unsafe.Add(a, uint32(nI)+72))
	if je == 0 {
		goto dX
	}
	nJ = m.T0[je].(func(*base.Module, int32, int32) int32)(m, l1, jd)
	a = m.M
	Z = nJ
dY:
	if Z != 0 {
		goto dZ
	}
	dt = q
	du = 2321
	dv = w
	goto ab
dX:
	nK = m.Env.PyObject_GetAttr(m, l1, jd)
	a = m.M
	Z = nK
	goto dY
dZ:
	nL = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[113])))
	nM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if jg == 0 {
		goto d0
	}
	nN = m.T0[jg].(func(*base.Module, int32, int32) int32)(m, l1, jf)
	a = m.M
	aa = nN
d1:
	jh = 2323
	if aa != 0 {
		goto d2
	}
	ai = 0
	aj = q
	ak = 0
	al = Z
	am = d
	an = jh
	ao = c
	ap = e
	aq = k
	ar = f
	as = w
	goto f
d0:
	nO = m.Env.PyObject_GetAttr(m, l1, jf)
	a = m.M
	aa = nO
	goto d1
d2:
	nP = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[146])))
	nQ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if jj == 0 {
		goto d3
	}
	nR = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, aa, ji)
	a = m.M
	aE = nR
d4:
	if aE != 0 {
		goto d5
	}
	ai = 0
	aj = q
	ak = aa
	al = Z
	am = d
	an = jh
	ao = c
	ap = e
	aq = k
	ar = f
	as = w
	goto f
d3:
	nS = m.Env.PyObject_GetAttr(m, aa, ji)
	a = m.M
	aE = nS
	goto d4
d5:
	jk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jk {
		goto bo
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jl
	if jl != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bo:
	nT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nU = m.G27
	if nT == nU {
		goto d6
	}
	jq = b + 64 | 4
	aW = q
	jr = 0
	js = -2147483647
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jr
	nV = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[147])))
	if aF == 0 {
		jD = aE
		jE = aW
		jF = Z
		goto d8
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jt {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = jt + 1
d9:
	nW = m.Env.PyObject_Vectorcall(m, aW, jq, js, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = nW
	nX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn4894(m, nX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ju = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ju {
		goto bp
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jv
	if jv != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bp:
	jw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jw {
		goto bq
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jx
	if jx != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bq:
	jy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jy {
		goto br
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jz
	if jz != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
br:
	jA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jA {
		goto bs
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jB
	if jB != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bs:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if jC != 0 {
		goto ds
	}
	dm = 0
	jD = dm
	jE = dm
	jF = dm
d8:
	dn = jD
	do = jE
	dp = jF
	dq = 2320
	dr = w
	goto bc
d6:
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	dl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	jm = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jm {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = jm + 1
ea:
	jn = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < jn {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = jn + 1
eb:
	jo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jo {
		goto bt
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jp
	if jp != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bt:
	jq = b + 64
	aW = dl
	jr = b9
	js = 2
	goto d7
}
func Fn8181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var m3, b, gk, dM, gl, m4, gm, gn, cy, m5, eA, m6, gp, gq, gr, gs int32
	var gt, f, gu, gv, m7, m8, gw, eB, gx, m9, eC, na, cK, gy, gz, nb int32
	var nc, nd, gA, J, gB, ne, nf, gC, ng, nh, ni, cz, eD, nj, nk, eE int32
	var eF, gD, gE, gF, gG, cL, gH, gI, cA, p, gJ, gK, gL, gM, gN, gO int32
	var gP, nl, gQ, eG, nm, gR, nn, no, dN, bb, k, A, gS, np, gT, eH int32
	var nq, gU, nr, ns, bP, gV, gW, gX, gY, nt, gZ, eI, nu, g0, nv, nw int32
	var K, g1, g2, g3, g4, nx, ny, nz, nA, ag, g5, g6, nB, g7, eJ, nC int32
	var g8, nD, nE, bQ, g9, ha, hb, hc, hd, he, hf, hg, cB, nF, hh, eK int32
	var nG, hi, nH, nI, L, hj, hk, hl, hm, nJ, nK, nL, nM, bc, hn, ho int32
	var hp, nN, nO, nP, cC, hq, hr, d, e, t, hs, dO, ht, nQ, nR, nS int32
	var hu, hv, nT, nU, nV, hw, hx, nW, nX, nY, eL, cM, nZ, n0, n1, n2 int32
	var eM, cN, ah, hy, hz, n3, n4, n5, hA, hB, n6, n7, n8, eN, cO, n9 int32
	var oa, ob, oc, g, cP, hC, od, eO, oe, cQ, hD, hE, of, og, oh, hF int32
	var ai, oi, hG, oj, hH, ok, ol, aj, ak, hI, hJ, om, on, eP, eQ, hK int32
	var hL, hM, hN, cR, cD, hO, hP, oo, o, hQ, hR, hS, hT, dP, hU, op int32
	var eR, oq, cS, hV, hW, or, os, ot, hX, B, hY, ou, eS, ov, cT, hZ int32
	var h0, ow, ox, oy, h1, al, oz, h2, oA, h3, oB, oC, bd, bR, h4, h5 int32
	var h6, h7, cU, h8, oD, oE, cV, h9, ia, ib, ic, oF, oG, eT, eU, id int32
	var ie, ig, ih, cE, ii, cW, ij, c, ik, il, im, in, io, ip, iq, ir int32
	var is, it, oH, iu, oI, u, iv, oJ, oK, oL, oM, iw, ix, cX, iy, iz int32
	var iA, C, iB, iC, iD, oN, oO, oP, iE, iF, oQ, oR, oS, iG, iH, oT int32
	var oU, oV, eV, cY, oW, oX, oY, oZ, N, iI, o0, o1, eW, eX, iJ, o2 int32
	var iK, o3, cZ, o4, o5, be, o6, iL, o7, iM, o8, o9, am, cF, iN, iO int32
	var pa, pb, eY, eZ, iP, iQ, iR, iS, c0, e0, iT, iU, pc, iV, iW, iX int32
	var iY, iZ, v, i, i0, i1, pd, i2, pe, w, i3, pf, pg, ph, pi, i4 int32
	var i5, dQ, i6, i7, i8, O, i9, ja, pj, pk, pl, jb, jc, pm, pn, po int32
	var jd, je, pp, pq, pr, e1, c1, ps, pt, pu, pv, P, jf, pw, px, e2 int32
	var jg, py, jh, pz, c2, pA, pB, bf, pC, ji, pD, jj, pE, pF, an, jk int32
	var jl, pG, pH, e3, e4, jm, jn, jo, jp, e5, c3, jq, jr, pI, js, jt int32
	var ju, jv, jw, c4, j, pJ, jx, pK, jy, pL, pM, bS, jz, pN, pO, D int32
	var dR, jA, jB, jC, pP, pQ, jD, jE, jF, dS, pR, jG, jH, jI, e6, pS int32
	var e7, dT, dU, dV, jJ, q, dW, c5, dX, jK, E, l, ao, ap, pT, pU int32
	var jL, pV, e8, jM, e9, jN, jO, fa, fb, jP, jQ, pW, pX, pY, jR, jS int32
	var jT, pZ, jU, p0, jV, p1, p2, bT, jW, p3, p4, F, jX, jY, jZ, p5 int32
	var p6, j0, j1, j2, dY, j3, p7, j4, j5, j6, p8, fc, dZ, d0, d1, j7 int32
	var d2, n, c6, r, G, aq, h, p9, qa, j8, qb, fd, j9, fe, ka, kb int32
	var ff, fg, kc, kd, qc, qd, qe, ke, kf, kg, qf, qg, c7, c8, kh, ki int32
	var fh, fi, kj, kk, bU, d3, c9, d4, Q, kl, km, qh, qi, bg, qj, kn int32
	var qk, ko, ql, qm, ar, kp, kq, kr, qn, qo, fj, fk, ks, kt, ku, kv int32
	var fl, da, kw, kx, R, ky, kz, qp, qq, qr, qs, kA, kB, kC, kD, qt int32
	var d5, kE, kF, bV, kG, d6, x, z, kH, qu, qv, qw, kI, qx, qy, qz int32
	var kJ, qA, qB, qC, kK, qD, qE, qF, db, fm, qG, qH, qI, qJ, s, qK int32
	var qL, fn, d7, d8, d9, ea, eb, ec, kL, kM, kN, qM, fo, kO, qN, kP int32
	var qO, dc, qP, qQ, bh, kQ, qR, kR, qS, kS, qT, qU, as, kT, kU, kV int32
	var qV, qW, fp, fq, kW, kX, kY, kZ, dd, fr, k0, k1, qX, ed, k2, k3 int32
	var k4, k5, k6, k7, k8, k9, la, lb, ee, H, I, lc, ld, qY, qZ, q0 int32
	var le, lf, q1, q2, q3, lg, lh, q4, q5, q6, li, lj, q7, q8, q9, fs int32
	var de, ra, rb, rc, rd, y, lk, re, rf, ft, ll, rg, fu, lm, rh, ln int32
	var ri, df, rj, rk, bi, rl, lo, rm, lp, rn, ro, at, lq, lr, rp, rq int32
	var fv, fw, ls, lt, lu, lv, fx, dg, lw, lx, rr, ef, ly, lz, lA, lB int32
	var lC, lD, lE, lF, lG, lH, lI, dh, lJ, lK, lL, lM, lN, lO, lP, lQ int32
	var eg, lR, lS, lT, lU, fy, lV, lW, fz, eh, ei, lX, lY, ej, lZ, fA int32
	var fB, fC, cG, fD, di, l2, cH, fE, au, bj, bk, bl, bm, bn, ek, fF int32
	var fG, fH, fI, fJ, fK, fL, fM, fN, fO, bW, fP, fQ, fR, fS, fT, fU int32
	var fV, fW, fX, fY, fZ, f0, l3, l4, l5, l6, l7, l8, l9, ma, mb, bX int32
	var f1, f2, f3, f4, mc, md, me, mf, mg, cI, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, mh, mi, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu int32
	var mv, mw, mx, my, mz, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, f5, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, mA, mB, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, mC int32
	var mD, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, mE int32
	var mF, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, dJ, dK int32
	var dL, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, mG int32
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, el, em, en int32
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, mH, mI, ey, ez, cJ, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, mJ, mK, mL, mM, mN, mO, mP, mQ int32
	var mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2 int32
	var gj int64
	_ = m5
	m3 = m.G0
	b = m3 - 16
	m.G0 = b
	gk = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[148])))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[149])))
	if gl < 1 {
		goto W
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(dM)+16))
	if m4 != 24 {
		goto W
	}
	gm = m.G1
	gn = gl + -1
	*(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[149]))) = gn
	cy = *(*int32)(unsafe.Add(a, uint32(gm+973380+gn<<2)+uint32(_consts[150])))
	gj = 0
	*(*int64)(unsafe.Add(a, uint32(cy)+16)) = gj
	*(*int64)(unsafe.Add(a, uint32(cy)+8)) = gj
	*(*int64)(unsafe.Add(a, uint32(cy))) = gj
	m5 = m.Env.PyObject_Init(m, cy, dM)
	a = m.M
	m.Env.PyObject_GC_Track(m, cy)
	a = m.M
	f = cy
bp:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l0
	gu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gu {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gu + 1
bq:
	gv = 0
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[151])))
	gw = m.Env.PySequence_Contains(m, l1, m8)
	a = m.M
	if gv <= gw {
		goto br
	}
	dJ = f
	dK = gv
	dL = 468
k:
	aX = 0
	aY = b
	aZ = dJ
	a0 = aX
	a1 = aX
	a2 = dK
	a3 = dL
	a4 = aX
	a5 = aX
	a6 = aX
	a7 = aX
	a8 = aX
	a9 = aX
	ba = aX
a:
	mG = m.G1
	Fn8000(m, mG+41541, a3, mG+3548)
	a = m.M
	f6 = 0
	f7 = aY
	f8 = aZ
	f9 = a0
	ga = a1
	gb = a2
	gc = a4
	gd = a5
	ge = a6
	gf = a7
	gg = a8
	gh = a9
	gi = ba
bs:
	if f9 == 0 {
		ey = f6
		ez = f7
		cJ = f8
		cp = ga
		cq = gb
		cr = gc
		cs = gd
		ct = ge
		cu = gf
		cv = gg
		cw = gh
		cx = gi
		goto q
	}
	el = f6
	em = f7
	en = f8
	eo = f9
	ep = ga
	eq = gb
	er = gc
	es = gd
	et = ge
	eu = gf
	ev = gg
	ew = gh
	ex = gi
bt:
	mH = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < mH {
		ey = el
		ez = em
		cJ = en
		cp = ep
		cq = eq
		cr = er
		cs = es
		ct = et
		cu = eu
		cv = ev
		cw = ew
		cx = ex
		goto q
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = mI
	if mI != 0 {
		ey = el
		ez = em
		cJ = en
		cp = ep
		cq = eq
		cr = er
		cs = es
		ct = et
		cu = eu
		cv = ev
		cw = ew
		cx = ex
		goto q
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
	ey = el
	ez = em
	cJ = en
	cp = ep
	cq = eq
	cr = er
	cs = es
	ct = et
	cu = eu
	cv = ev
	cw = ew
	cx = ex
q:
	if cp == 0 {
		goto r
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < mJ {
		goto r
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = mK
	if mK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
r:
	if cs == 0 {
		goto s
	}
	mL = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < mL {
		goto s
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = mM
	if mM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
s:
	if ct == 0 {
		goto t
	}
	mN = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < mN {
		goto t
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = mO
	if mO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
t:
	if cx == 0 {
		goto u
	}
	mP = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < mP {
		goto u
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = mQ
	if mQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
u:
	if cw == 0 {
		goto v
	}
	mR = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < mR {
		goto v
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = mS
	if mS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
v:
	if cv == 0 {
		goto w
	}
	mT = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < mT {
		goto w
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = mU
	if mU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
w:
	if cu == 0 {
		goto x
	}
	mV = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < mV {
		goto x
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = mW
	if mW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
x:
	if cr == 0 {
		goto y
	}
	mX = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mX {
		goto y
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = mY
	if mY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
y:
	if cq == 0 {
		goto z
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < mZ {
		goto z
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = m0
	if m0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
z:
	m1 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < m1 {
		goto X
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = m2
	if m2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
X:
	m.G0 = ez + 16
	return ey
W:
	eA = 0
	m6 = *(*int32)(unsafe.Add(a, uint32(dM)+152))
	gp = m.T0[m6].(func(*base.Module, int32, int32) int32)(m, dM, eA)
	a = m.M
	if gp != 0 {
		f = gp
		goto bp
	}
	gq = 452
	gr = m.G5
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < gs {
		dJ = gr
		dK = eA
		dL = gq
		goto k
	}
	gt = m.G5
	*(*int32)(unsafe.Add(a, uint32(gt))) = gs + 1
	dJ = gt
	dK = eA
	dL = gq
	goto k
br:
	eB = 0
	if gw != 1 {
		d = eB
		e = eB
		goto A
	}
	gx = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[152])))
	eC = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[153])))
	na = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	cK = m.Env.X_PyDict_GetItem_KnownHash(m, m9, eC, na)
	a = m.M
	if cK == 0 {
		goto bu
	}
	gy = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gy {
		J = cK
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = gy + 1
	J = cK
Y:
	gB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ne = m.G9
	nf = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[151])))
	if gB == ne {
		goto bv
	}
	ng = m.G33
	if gB != ng {
		goto bw
	}
bv:
	nh = Fn8158(m, l1, gC)
	a = m.M
	cz = nh
bx:
	if cz != 0 {
		goto by
	}
	eD = 0
	bj = J
	bk = eD
	bl = eD
	bm = 469
	bn = eD
d:
	ek = 0
	fF = bj
	fG = bk
	fH = bl
	fI = bm
	fJ = bn
	fK = ek
	fL = ek
	fM = ek
	fN = ek
Z:
	fO = 0
	fP = fF
	fQ = fG
	fR = fH
	fS = fI
	fT = fO
	fU = fJ
	fV = fO
	fW = fK
	fX = fO
	fY = fL
	fZ = fM
	f0 = fN
aa:
	dw = fP
	dx = fQ
	dy = fR
	dz = fS
	dA = fT
	dB = fU
	dC = fV
	dD = fW
	dE = fX
	dF = fY
	dG = fZ
	dH = 0
	dI = f0
ab:
	mj = *(*int32)(unsafe.Add(a, uint32(dw)))
	if mj <= 1073741823 {
		goto bz
	}
	bo = dx
	bp = dy
	bq = 0
	br = dz
	bs = dA
	bt = dB
	bu = dC
	bv = dD
	bw = dE
	bx = dF
	by = dG
	bz = dH
	bA = dI
e:
	f5 = 0
	if bu == f5 {
		bY = f5
		bZ = bo
		b0 = bp
		b1 = bq
		b2 = br
		b3 = bs
		b4 = bt
		b5 = bv
		b6 = bw
		b7 = bx
		b8 = by
		b9 = bz
		ca = bA
		goto g
	}
	bB = f5
	bC = bo
	bD = bp
	bE = bq
	bF = br
	bG = bs
	bH = bt
	bI = bu
	bJ = bv
	bK = bw
	bL = bx
	bM = by
	bN = bz
	bO = bA
h:
	mA = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < mA {
		bY = bB
		bZ = bC
		b0 = bD
		b1 = bE
		b2 = bF
		b3 = bG
		b4 = bH
		b5 = bJ
		b6 = bK
		b7 = bL
		b8 = bM
		b9 = bN
		ca = bO
		goto g
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = mB
	if mB != 0 {
		bY = bB
		bZ = bC
		b0 = bD
		b1 = bE
		b2 = bF
		b3 = bG
		b4 = bH
		b5 = bJ
		b6 = bK
		b7 = bL
		b8 = bM
		b9 = bN
		ca = bO
		goto g
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	bY = bB
	bZ = bC
	b0 = bD
	b1 = bE
	b2 = bF
	b3 = bG
	b4 = bH
	b5 = bJ
	b6 = bK
	b7 = bL
	b8 = bM
	b9 = bN
	ca = bO
g:
	if b9 == 0 {
		cb = bY
		cc = b
		cd = f
		ce = bZ
		cf = b0
		cg = b1
		ch = b2
		ci = b3
		cj = b4
		ck = b5
		cl = b6
		cm = b7
		cn = b8
		co = ca
		goto B
	}
	av = bY
	aw = b
	ax = f
	ay = bZ
	az = b0
	aA = b1
	aB = b2
	aC = b3
	aD = b4
	aE = b5
	aF = b6
	aG = b7
	aH = b8
	aI = b9
	aJ = ca
f:
	mC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < mC {
		cb = av
		cc = aw
		cd = ax
		ce = ay
		cf = az
		cg = aA
		ch = aB
		ci = aC
		cj = aD
		ck = aE
		cl = aF
		cm = aG
		cn = aH
		co = aJ
		goto B
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = mD
	if mD != 0 {
		cb = av
		cc = aw
		cd = ax
		ce = ay
		cf = az
		cg = aA
		ch = aB
		ci = aC
		cj = aD
		ck = aE
		cl = aF
		cm = aG
		cn = aH
		co = aJ
		goto B
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	cb = av
	cc = aw
	cd = ax
	ce = ay
	cf = az
	cg = aA
	ch = aB
	ci = aC
	cj = aD
	ck = aE
	cl = aF
	cm = aG
	cn = aH
	co = aJ
B:
	if cb == 0 {
		aK = cc
		aL = cd
		aM = ce
		aN = cf
		aO = cg
		aP = ch
		aQ = ci
		aR = cj
		aS = ck
		aT = cl
		aU = cm
		aV = cn
		aW = co
		goto b
	}
	mE = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < mE {
		aK = cc
		aL = cd
		aM = ce
		aN = cf
		aO = cg
		aP = ch
		aQ = ci
		aR = cj
		aS = ck
		aT = cl
		aU = cm
		aV = cn
		aW = co
		goto b
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = mF
	if mF != 0 {
		aK = cc
		aL = cd
		aM = ce
		aN = cf
		aO = cg
		aP = ch
		aQ = ci
		aR = cj
		aS = ck
		aT = cl
		aU = cm
		aV = cn
		aW = co
		goto b
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	aK = cc
	aL = cd
	aM = ce
	aN = cf
	aO = cg
	aP = ch
	aQ = ci
	aR = cj
	aS = ck
	aT = cl
	aU = cm
	aV = cn
	aW = co
b:
	aY = aK
	aZ = aL
	a0 = aM
	a1 = aN
	a2 = aO
	a3 = aP
	a4 = aQ
	a5 = aR
	a6 = aS
	a7 = aT
	a8 = aU
	a9 = aW
	ba = aV
	goto a
ac:
	dJ = f
	dK = 0
	dL = 469
	goto k
ad:
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
	bo = mn
	bp = mo
	bq = mp
	br = mq
	bs = mr
	bt = ms
	bu = mt
	bv = mu
	bw = mv
	bx = mw
	by = mx
	bz = my
	bA = mz
	goto e
bz:
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = mk
	ml = 0
	if mk != 0 {
		bo = dx
		bp = dy
		bq = ml
		br = dz
		bs = dA
		bt = dB
		bu = dC
		bv = dD
		bw = dE
		bx = dF
		by = dG
		bz = dH
		bA = dI
		goto e
	}
	mm = dw
	mn = dx
	mo = dy
	mp = ml
	mq = dz
	mr = dA
	ms = dB
	mt = dC
	mu = dD
	mv = dE
	mw = dF
	mx = dG
	my = dH
	mz = dI
	goto ad
bA:
	bo = dk
	bp = dl
	bq = 0
	br = dm
	bs = du
	bt = dn
	bu = do
	bv = dp
	bw = dv
	bx = dq
	by = ds
	bz = dt
	bA = dr
	goto e
l:
	if dj == 0 {
		goto bA
	}
	dw = dj
	dx = dk
	dy = dl
	dz = dm
	dA = du
	dB = dn
	dC = do
	dD = dp
	dE = dv
	dF = dq
	dG = ds
	dH = dt
	dI = dr
	goto ab
c:
	mh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mh {
		dj = S
		dk = T
		dl = U
		dm = V
		dn = W
		do = X
		dp = Y
		dq = aa
		dr = ab
		ds = ac
		dt = ad
		du = ae
		dv = af
		goto l
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mi
	if mi != 0 {
		dj = S
		dk = T
		dl = U
		dm = V
		dn = W
		do = X
		dp = Y
		dq = aa
		dr = ab
		ds = ac
		dt = ad
		du = ae
		dv = af
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	dj = S
	dk = T
	dl = U
	dm = V
	dn = W
	do = X
	dp = Y
	dq = aa
	dr = ab
	ds = ac
	dt = ad
	du = ae
	dv = af
	goto l
ae:
	cI = 0
	aY = b
	aZ = f
	a0 = mc
	a1 = md
	a2 = me
	a3 = mf
	a4 = mg
	a5 = cI
	a6 = cI
	a7 = cI
	a8 = cI
	a9 = cI
	ba = cI
	goto a
C:
	mc = f1
	md = f2
	me = f3
	mf = f4
	mg = 0
	goto ae
af:
	f1 = p
	f2 = k
	f3 = 0
	f4 = 471
	goto C
ag:
	bX = 0
	S = l7
	T = p
	U = k
	V = l8
	W = bX
	X = l9
	Y = bX
	Z = ma
	aa = bX
	ab = bX
	ac = bX
	ad = mb
	ae = bX
	af = bX
	goto c
ah:
	l7 = l3
	l8 = l4
	l9 = 0
	ma = l5
	mb = l6
	goto ag
D:
	bW = 0
	el = cB
	em = b
	en = f
	eo = p
	ep = k
	eq = bW
	er = bW
	es = 0
	et = bW
	eu = bW
	ev = bW
	ew = bW
	ex = bW
	goto bt
A:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t != 0 {
		goto bB
	}
	mc = d
	md = e
	me = 0
	mf = 474
	mg = eB
	goto ae
bu:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto bC
	}
	nb = m.G13
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_GivenExceptionMatches(m, gz, nc)
	a = m.M
	if nd == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	gA = Fn8003(m, eC)
	a = m.M
	if gA == 0 {
		goto ac
	}
	J = gA
	goto Y
bw:
	ni = m.Env.PyObject_GetItem(m, l1, gC)
	a = m.M
	cz = ni
	goto bx
by:
	nj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	nk = m.G27
	if nj == nk {
		goto bD
	}
	cL = J
	gH = b + 8
	gI = -2147483647
	cA = 0
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cA
	p = Fn7993(m, cL, gH, gI)
	a = m.M
	if cA == 0 {
		goto E
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < gJ {
		goto E
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = gK
	if gK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
E:
	gL = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < gL {
		goto ai
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = gM
	if gM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ai:
	gN = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gN {
		goto aj
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = gO
	if gO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aj:
	gP = 0
	if p != 0 {
		goto bF
	}
	dJ = f
	dK = gP
	dL = 469
	goto k
bD:
	eE = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gD = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < gD {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = gD + 1
bG:
	gE = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < gE {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = gE + 1
bH:
	gF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gF {
		goto ak
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gG
	if gG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ak:
	cL = eE
	gH = b + 4
	gI = 2
	cA = eF
	goto bE
bF:
	nl = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[154])))
	eG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	nm = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if gR == 0 {
		goto bI
	}
	nn = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, eG, gQ)
	a = m.M
	dN = nn
bJ:
	if dN != 0 {
		goto bK
	}
	bb = 0
	aY = b
	aZ = f
	a0 = p
	a1 = bb
	a2 = gP
	a3 = 470
	a4 = bb
	a5 = bb
	a6 = bb
	a7 = bb
	a8 = bb
	a9 = bb
	ba = bb
	goto a
bI:
	no = m.Env.PyObject_GetAttr(m, eG, gQ)
	a = m.M
	dN = no
	goto bJ
bK:
	k = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if k == 0 {
		A = 0
		S = A
		T = p
		U = A
		V = 470
		W = A
		X = A
		Y = A
		Z = dN
		aa = A
		ab = A
		ac = A
		ad = A
		ae = A
		af = A
		goto c
	}
	gS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gS {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = gS + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = dN
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = p
	np = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[155])))
	eH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	nq = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if gU == 0 {
		goto bM
	}
	nr = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, eH, gT)
	a = m.M
	bP = nr
bN:
	if bP == 0 {
		goto af
	}
	gV = 0
	gW = m.Env.PySequence_Contains(m, bP, k)
	a = m.M
	if gV <= gW {
		goto bO
	}
	bj = bP
	bk = p
	bl = k
	bm = 471
	bn = gV
	goto d
bM:
	ns = m.Env.PyObject_GetAttr(m, eH, gT)
	a = m.M
	bP = ns
	goto bN
bO:
	gX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gX {
		goto al
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gY
	if gY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
al:
	if gW != 1 {
		d = p
		e = k
		goto A
	}
	nt = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[155])))
	eI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	nu = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(nu)+72))
	if g0 == 0 {
		goto bP
	}
	nv = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, eI, gZ)
	a = m.M
	K = nv
bQ:
	if K == 0 {
		goto af
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+52))
	g3 = *(*int32)(unsafe.Add(a, uint32(g1)+56))
	if g3 == 0 {
		goto am
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	if g4 == 0 {
		goto am
	}
	nx = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, K, k)
	a = m.M
	ag = nx
an:
	if ag != 0 {
		goto bR
	}
	bj = K
	bk = p
	bl = k
	bm = 471
	bn = 0
	goto d
bP:
	nw = m.Env.PyObject_GetAttr(m, eI, gZ)
	a = m.M
	K = nw
	goto bQ
am:
	if g2 == 0 {
		goto bS
	}
	ny = *(*int32)(unsafe.Add(a, uint32(g2)+12))
	if ny != 0 {
		nz = Fn8004(m, K, k)
		a = m.M
		ag = nz
		goto an
	}
bS:
	nA = Fn8005(m, K, k)
	a = m.M
	ag = nA
	goto an
bR:
	g5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g5 {
		goto ao
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g6
	if g6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ao:
	nB = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[156])))
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	nC = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if g8 == 0 {
		goto bT
	}
	nD = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, eJ, g7)
	a = m.M
	bQ = nD
bU:
	g9 = 471
	ha = 0
	if bQ != 0 {
		goto bV
	}
	hb = 0
	l7 = hb
	l8 = g9
	l9 = hb
	ma = ag
	mb = ha
	goto ag
bT:
	nE = m.Env.PyObject_GetAttr(m, eJ, g7)
	a = m.M
	bQ = nE
	goto bU
bV:
	hc = m.Env.PySequence_Contains(m, bQ, ag)
	a = m.M
	if hc < 0 {
		l3 = bQ
		l4 = g9
		l5 = ag
		l6 = ha
		goto ah
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hd {
		goto ap
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = he
	if he != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ap:
	hf = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hf {
		goto aq
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hg
	if hg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aq:
	if hc != 1 {
		d = p
		e = k
		goto A
	}
	cB = m.Env.PyDict_New(m)
	a = m.M
	if cB == 0 {
		f1 = p
		f2 = k
		f3 = 0
		f4 = 472
		goto C
	}
	nF = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[157])))
	eK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	nG = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(nG)+72))
	if hi == 0 {
		goto bW
	}
	nH = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, eK, hh)
	a = m.M
	L = nH
bX:
	if L != 0 {
		goto bY
	}
	bj = cB
	bk = p
	bl = k
	bm = 472
	bn = 0
	goto d
bW:
	nI = m.Env.PyObject_GetAttr(m, eK, hh)
	a = m.M
	L = nI
	goto bX
bY:
	hj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+52))
	hl = *(*int32)(unsafe.Add(a, uint32(hj)+56))
	if hl == 0 {
		goto ar
	}
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+4))
	if hm == 0 {
		goto ar
	}
	nJ = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, L, k)
	a = m.M
	bc = nJ
as:
	if bc != 0 {
		goto bZ
	}
	l3 = cB
	l4 = 472
	l5 = L
	l6 = 0
	goto ah
ar:
	if hk == 0 {
		goto b0
	}
	nK = *(*int32)(unsafe.Add(a, uint32(hk)+12))
	if nK != 0 {
		nL = Fn8004(m, L, k)
		a = m.M
		bc = nL
		goto as
	}
b0:
	nM = Fn8005(m, L, k)
	a = m.M
	bc = nM
	goto as
bZ:
	hn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hn {
		goto at
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ho
	if ho != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
at:
	hp = 0
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[158])))
	nP = m.Env.PyDict_SetItem(m, cB, nO, bc)
	a = m.M
	if !(hp <= nP) {
		cC = 0
		fP = cB
		fQ = p
		fR = k
		fS = 472
		fT = cC
		fU = hp
		fV = bc
		fW = cC
		fX = cC
		fY = cC
		fZ = cC
		f0 = cC
		goto aa
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hq {
		goto D
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hr
	if hr != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto D
bB:
	hs = 0
	dO = 474
	ht = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[159])))
	nR = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[160])))
	nS = m.Env.PyDict_SetItem(m, t, nQ, nR)
	a = m.M
	if nS < hs {
		bj = t
		bk = d
		bl = e
		bm = dO
		bn = hs
		goto d
	}
	hu = 0
	hv = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[161])))
	nU = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[162])))
	nV = m.Env.PyDict_SetItem(m, t, nT, nU)
	a = m.M
	if nV < hu {
		bj = t
		bk = d
		bl = e
		bm = dO
		bn = hu
		goto d
	}
	hw = 0
	hx = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[163])))
	nX = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[162])))
	nY = m.Env.PyDict_SetItem(m, t, nW, nX)
	a = m.M
	if nY < hw {
		bj = t
		bk = d
		bl = e
		bm = dO
		bn = hw
		goto d
	}
	eL = 0
	cM = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[164])))
	n0 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[165])))
	n1 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[152])))
	n2 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[166])))
	eM = Fn7994(m, cM+853232, eL, nZ, f, n0, n1, n2)
	a = m.M
	if eM == eL {
		bj = t
		bk = d
		bl = e
		bm = dO
		bn = eL
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(eM)+76)) = t
	cN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cN {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cN + 1
	if cN == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cN
	if cN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eM
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		f1 = d
		f2 = e
		f3 = 0
		f4 = 488
		goto C
	}
	hy = 0
	hz = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[167])))
	n4 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[168])))
	n5 = m.Env.PyDict_SetItem(m, ah, n3, n4)
	a = m.M
	if n5 < hy {
		fE = hy
		goto G
	}
	hA = 0
	hB = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[163])))
	n7 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[162])))
	n8 = m.Env.PyDict_SetItem(m, ah, n6, n7)
	a = m.M
	if n8 < hA {
		fE = hA
		goto G
	}
	eN = 0
	cO = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[169])))
	oa = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[165])))
	ob = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[152])))
	oc = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[170])))
	g = Fn7994(m, cO+853248, eN, n9, f, oa, ob, oc)
	a = m.M
	if g == eN {
		fE = eN
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = ah
	cP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cP {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cP + 1
	if cP == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cP
	if cP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
H:
	hC = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[152])))
	eO = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[171])))
	oe = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	cQ = m.Env.X_PyDict_GetItem_KnownHash(m, od, eO, oe)
	a = m.M
	if cQ == 0 {
		goto b1
	}
	hD = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < hD {
		ai = cQ
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = hD + 1
	ai = cQ
au:
	oi = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[172])))
	oj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(oj)+72))
	if hH == 0 {
		goto b2
	}
	ok = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, ai, hG)
	a = m.M
	aj = ok
b3:
	if aj != 0 {
		goto b4
	}
	ak = 0
	S = ak
	T = d
	U = e
	V = 526
	W = g
	X = ak
	Y = ak
	Z = ai
	aa = ak
	ab = ak
	ac = ak
	ad = ak
	ae = ak
	af = ak
	goto c
G:
	au = 0
	bB = au
	bC = d
	bD = e
	bE = au
	bF = 488
	bG = au
	bH = au
	bI = ah
	bJ = au
	bK = au
	bL = au
	bM = au
	bN = fE
	bO = au
	goto h
av:
	cH = 0
	aY = b
	aZ = f
	a0 = d
	a1 = e
	a2 = l2
	a3 = 526
	a4 = cH
	a5 = g
	a6 = cH
	a7 = cH
	a8 = cH
	a9 = cH
	ba = cH
	goto a
aw:
	l2 = 0
	goto av
b1:
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE == 0 {
		goto b5
	}
	of = m.G13
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	oh = m.Env.PyErr_GivenExceptionMatches(m, hE, og)
	a = m.M
	if oh == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	hF = Fn8003(m, eO)
	a = m.M
	if hF == 0 {
		goto aw
	}
	ai = hF
	goto au
b2:
	ol = m.Env.PyObject_GetAttr(m, ai, hG)
	a = m.M
	aj = ol
	goto b3
b4:
	hI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hI {
		goto ax
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hJ
	if hJ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ax:
	om = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	on = m.G27
	if om == on {
		goto b6
	}
	cR = aj
	cD = 0
	hO = b + 8
	hP = -2147483646
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	oo = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = oo
	o = Fn7993(m, cR, hO, hP)
	a = m.M
	if cD == 0 {
		goto I
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < hQ {
		goto I
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = hR
	if hR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
I:
	hS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hS {
		goto ay
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = hT
	if hT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
ay:
	dP = 0
	if o == dP {
		l2 = dP
		goto av
	}
	hU = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[152])))
	eR = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[173])))
	oq = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	cS = m.Env.X_PyDict_GetItem_KnownHash(m, op, eR, oq)
	a = m.M
	if cS == 0 {
		goto b8
	}
	hV = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < hV {
		B = cS
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = hV + 1
	B = cS
az:
	hY = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[152])))
	eS = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[174])))
	ov = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	cT = m.Env.X_PyDict_GetItem_KnownHash(m, ou, eS, ov)
	a = m.M
	if cT == 0 {
		goto b9
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < hZ {
		al = cT
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = hZ + 1
	al = cT
aA:
	oz = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[175])))
	oA = *(*int32)(unsafe.Add(a, uint32(al)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(oA)+72))
	if h3 == 0 {
		goto ca
	}
	oB = m.T0[h3].(func(*base.Module, int32, int32) int32)(m, al, h2)
	a = m.M
	bd = oB
cb:
	if bd != 0 {
		goto cc
	}
	bR = 0
	S = bR
	T = d
	U = e
	V = 528
	W = g
	X = B
	Y = o
	Z = al
	aa = bR
	ab = bR
	ac = bR
	ad = bR
	ae = bR
	af = bR
	goto c
b6:
	eP = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < hK {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = hK + 1
cd:
	hL = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < hL {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = hL + 1
ce:
	hM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hM {
		goto aB
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hN
	if hN != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aB:
	cR = eP
	cD = eQ
	hO = b + 4
	hP = 3
	goto b7
J:
	di = 0
	aY = b
	aZ = f
	a0 = d
	a1 = e
	a2 = fD
	a3 = 528
	a4 = di
	a5 = g
	a6 = o
	a7 = di
	a8 = di
	a9 = di
	ba = di
	goto a
b8:
	hW = m.Env.PyErr_Occurred(m)
	a = m.M
	if hW == 0 {
		goto cf
	}
	or = m.G13
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = m.Env.PyErr_GivenExceptionMatches(m, hW, os)
	a = m.M
	if ot == 0 {
		fD = dP
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	hX = Fn8003(m, eR)
	a = m.M
	if hX == 0 {
		fD = dP
		goto J
	}
	B = hX
	goto az
K:
	cG = 0
	bB = fA
	bC = d
	bD = e
	bE = cG
	bF = fB
	bG = cG
	bH = g
	bI = B
	bJ = o
	bK = cG
	bL = cG
	bM = cG
	bN = fC
	bO = cG
	goto h
aC:
	lZ = 0
	fA = lZ
	fB = 528
	fC = lZ
	goto K
b9:
	h0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h0 == 0 {
		goto cg
	}
	ow = m.G13
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = m.Env.PyErr_GivenExceptionMatches(m, h0, ox)
	a = m.M
	if oy == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	h1 = Fn8003(m, eS)
	a = m.M
	if h1 == 0 {
		goto aC
	}
	al = h1
	goto aA
ca:
	oC = m.Env.PyObject_GetAttr(m, al, h2)
	a = m.M
	bd = oC
	goto cb
cc:
	h4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < h4 {
		goto aD
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = h5
	if h5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aD:
	h6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h6 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h6 + 1
ch:
	h7 = 528
	cU = m.Env.PyDict_New(m)
	a = m.M
	if cU == 0 {
		fA = l1
		fB = h7
		fC = bd
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cU
	h8 = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = oD
	oE = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	cV = m.Env.PyObject_VectorcallMethod(m, oE, b+4, int32(-2147483645), int32(0))
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h9 {
		goto aE
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ia
	if ia != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aE:
	ib = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ib {
		goto aF
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = ic
	if ic != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aF:
	if cV == 0 {
		fA = 0
		fB = h7
		fC = bd
		goto K
	}
	oF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	oG = m.G27
	if oF == oG {
		goto ci
	}
	cE = 0
	ii = b + 8
	cW = B
	ij = -2147483646
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cE
	c = Fn7993(m, cW, ii, ij)
	a = m.M
	if cE == 0 {
		goto L
	}
	ik = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ik {
		goto L
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = il
	if il != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
L:
	im = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < im {
		goto aG
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = in
	if in != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aG:
	io = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < io {
		goto aH
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = ip
	if ip != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aH:
	iq = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < iq {
		goto aI
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = ir
	if ir != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aI:
	if c != 0 {
		goto ck
	}
	fD = 0
	goto J
ci:
	eT = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	id = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < id {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = id + 1
cl:
	ie = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < ie {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = ie + 1
cm:
	ig = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ig {
		goto aJ
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ih
	if ih != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aJ:
	cE = eU
	ii = b + 4
	cW = eT
	ij = 3
	goto cj
ck:
	is = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < is {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = is + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	it = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = oH
	iu = 0
	oI = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[177])))
	u = m.Env.PyObject_VectorcallMethod(m, oI, b+4, int32(-2147483646), iu)
	a = m.M
	Fn7968(m, c)
	a = m.M
	if u != 0 {
		goto co
	}
	lX = iu
	lY = 532
cp:
	ej = 0
	aY = b
	aZ = f
	a0 = d
	a1 = e
	a2 = lX
	a3 = lY
	a4 = ej
	a5 = g
	a6 = o
	a7 = ej
	a8 = ej
	a9 = ej
	ba = c
	goto a
co:
	iv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iv {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = iv + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	oJ = m.G22
	if u == oJ {
		goto aK
	}
	oK = m.G21
	if u == oK {
		goto aK
	}
	oL = m.G5
	if u != oL {
		goto cr
	}
aK:
	oM = m.G22
	iy = base.B2i32(u == oM)
cs:
	iz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iz {
		goto aL
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iA
	if iA != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aL:
	if iy != 0 {
		goto ct
	}
	v = o
	i = 0
cu:
	i0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i0 + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	i1 = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = pd
	i2 = 0
	pe = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[177])))
	w = m.Env.PyObject_VectorcallMethod(m, pe, b+4, int32(-2147483646), i2)
	a = m.M
	Fn7968(m, c)
	a = m.M
	if w != 0 {
		goto cw
	}
	lV = i2
	lW = 543
cx:
	fz = 0
	aK = b
	aL = f
	aM = d
	aN = e
	aO = lV
	aP = lW
	aQ = fz
	aR = g
	aS = v
	aT = fz
	aU = fz
	aV = c
	aW = i
	goto b
cr:
	iw = 0
	ix = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if iw <= ix {
		iy = ix
		goto cs
	}
	cX = 0
	dj = u
	dk = d
	dl = e
	dm = 532
	dn = g
	do = cX
	dp = o
	dq = cX
	dr = cX
	ds = c
	dt = iw
	du = cX
	dv = cX
	goto l
m:
	fF = C
	fG = d
	fH = e
	fI = iC
	fJ = g
	fK = o
	fL = 0
	fM = c
	fN = ei
	goto Z
aM:
	eh = 0
	aY = b
	aZ = f
	a0 = d
	a1 = e
	a2 = eh
	a3 = 541
	a4 = eh
	a5 = g
	a6 = o
	a7 = eh
	a8 = eh
	a9 = N
	ba = c
	goto a
ct:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		lX = 0
		lY = 534
		goto cp
	}
	iB = 0
	iC = 534
	iD = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[167])))
	oO = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[168])))
	oP = m.Env.PyDict_SetItem(m, C, oN, oO)
	a = m.M
	if oP < iB {
		ei = iB
		goto m
	}
	iE = 0
	iF = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[180])))
	oR = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[181])))
	oS = m.Env.PyDict_SetItem(m, C, oQ, oR)
	a = m.M
	if oS < iE {
		ei = iE
		goto m
	}
	iG = 0
	iH = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[163])))
	oU = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[162])))
	oV = m.Env.PyDict_SetItem(m, C, oT, oU)
	a = m.M
	if oV < iG {
		ei = iG
		goto m
	}
	eV = 0
	cY = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[182])))
	oX = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[165])))
	oY = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[152])))
	oZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[183])))
	N = Fn7994(m, cY+853264, eV, oW, f, oX, oY, oZ)
	a = m.M
	if N == eV {
		ei = eV
		goto m
	}
	iI = 0
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[184])))
	eW = m.Env.PyObject_CallObject(m, o1, iI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = eW
	if eW == 0 {
		eX = 0
		fP = C
		fQ = d
		fR = e
		fS = iC
		fT = eX
		fU = g
		fV = N
		fW = o
		fX = eX
		fY = eX
		fZ = c
		f0 = iI
		goto aa
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iJ {
		iK = eW
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = iJ + 1
	o2 = *(*int32)(unsafe.Add(a, uint32(N)+56))
	iK = o2
cy:
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(iK)+8)) = o
	o3 = m.G2
	*(*int32)(unsafe.Add(a, uint32(N)+72)) = o3 + 4366
	cZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cZ {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cZ + 1
	if cZ == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cZ
	if cZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[171])))
	be = Fn7987(m, o5)
	a = m.M
	if be == 0 {
		goto aM
	}
	o6 = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[172])))
	o7 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(o7)+72))
	if iM == 0 {
		goto cz
	}
	o8 = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, be, iL)
	a = m.M
	am = o8
cA:
	if am != 0 {
		goto cB
	}
	cF = 0
	S = cF
	T = d
	U = e
	V = 541
	W = g
	X = cF
	Y = o
	Z = be
	aa = cF
	ab = N
	ac = c
	ad = cF
	ae = cF
	af = cF
	goto c
cz:
	o9 = m.Env.PyObject_GetAttr(m, be, iL)
	a = m.M
	am = o9
	goto cA
cB:
	iN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iN {
		goto aN
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iO
	if iO != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aN:
	pa = *(*int32)(unsafe.Add(a, uint32(am)+4))
	pb = m.G27
	if pa == pb {
		goto cC
	}
	c0 = am
	e0 = 0
	iT = b + 8
	iU = -2147483646
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	pc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = pc
	iV = Fn7993(m, c0, iT, iU)
	a = m.M
	Fn7968(m, e0)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < iW {
		goto aO
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = iX
	if iX != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
aO:
	if iV == 0 {
		goto aM
	}
	iY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iY {
		goto aP
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iZ
	if iZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aP:
	v = iV
	i = N
	goto cu
cC:
	eY = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(am)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < iP {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = iP + 1
cE:
	iQ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < iQ {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = iQ + 1
cF:
	iR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iR {
		goto aQ
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iS
	if iS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aQ:
	c0 = eY
	e0 = eZ
	iT = b + 4
	iU = 3
	goto cD
cw:
	i3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < i3 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = i3 + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	pf = m.G22
	if w == pf {
		goto aR
	}
	pg = m.G21
	if w == pg {
		goto aR
	}
	ph = m.G5
	if w != ph {
		goto cH
	}
aR:
	pi = m.G22
	i6 = base.B2i32(w == pi)
cI:
	i7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < i7 {
		goto aS
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = i8
	if i8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aS:
	if i6 != 0 {
		goto cJ
	}
	c4 = v
	j = 0
cK:
	pJ = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[177])))
	pK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(pK)+72))
	if jy == 0 {
		goto cL
	}
	pL = m.T0[jy].(func(*base.Module, int32, int32) int32)(m, c, jx)
	a = m.M
	bS = pL
cM:
	if bS != 0 {
		goto cN
	}
	lM = 0
	lN = 559
	lO = c4
	lP = j
cO:
	lQ = 0
	aK = b
	aL = f
	aM = d
	aN = e
	aO = lM
	aP = lN
	aQ = lQ
	aR = g
	aS = lO
	aT = lQ
	aU = lP
	aV = c
	aW = i
	goto b
cH:
	i4 = 0
	i5 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if i4 <= i5 {
		i6 = i5
		goto cI
	}
	dQ = 0
	bo = d
	bp = e
	bq = dQ
	br = 543
	bs = dQ
	bt = g
	bu = w
	bv = v
	bw = dQ
	bx = i4
	by = c
	bz = dQ
	bA = i
	goto e
aT:
	fy = 0
	bB = lS
	bC = d
	bD = e
	bE = lT
	bF = 545
	bG = fy
	bH = g
	bI = O
	bJ = v
	bK = fy
	bL = fy
	bM = c
	bN = lU
	bO = i
	goto h
n:
	lR = 0
	lS = lR
	lT = lR
	lU = eg
	goto aT
aU:
	lM = 0
	lN = 557
	lO = v
	lP = P
	goto cO
cJ:
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		lV = 0
		lW = 545
		goto cx
	}
	i9 = 0
	ja = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[167])))
	pk = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[168])))
	pl = m.Env.PyDict_SetItem(m, O, pj, pk)
	a = m.M
	if pl < i9 {
		eg = i9
		goto n
	}
	jb = 0
	jc = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[180])))
	pn = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[181])))
	po = m.Env.PyDict_SetItem(m, O, pm, pn)
	a = m.M
	if po < jb {
		eg = jb
		goto n
	}
	jd = 0
	je = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[163])))
	pq = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[162])))
	pr = m.Env.PyDict_SetItem(m, O, pp, pq)
	a = m.M
	if pr < jd {
		eg = jd
		goto n
	}
	e1 = 0
	c1 = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[185])))
	pt = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[165])))
	pu = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[152])))
	pv = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[186])))
	P = Fn7994(m, c1+853280, e1, ps, f, pt, pu, pv)
	a = m.M
	if P == e1 {
		eg = e1
		goto n
	}
	jf = 0
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[184])))
	e2 = m.Env.PyObject_CallObject(m, px, jf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = e2
	if e2 == 0 {
		lS = 0
		lT = jf
		lU = P
		goto aT
	}
	jg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jg {
		jh = e2
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = jg + 1
	py = *(*int32)(unsafe.Add(a, uint32(P)+56))
	jh = py
cP:
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(jh)+8)) = v
	pz = m.G2
	*(*int32)(unsafe.Add(a, uint32(P)+72)) = pz + 4367
	c2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c2 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = c2 + 1
	if c2 == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = c2
	if c2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
N:
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[171])))
	bf = Fn7987(m, pB)
	a = m.M
	if bf == 0 {
		goto aU
	}
	pC = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[172])))
	pD = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(pD)+72))
	if jj == 0 {
		goto cQ
	}
	pE = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, bf, ji)
	a = m.M
	an = pE
cR:
	if an != 0 {
		goto cS
	}
	fF = bf
	fG = d
	fH = e
	fI = 557
	fJ = g
	fK = v
	fL = P
	fM = c
	fN = i
	goto Z
cQ:
	pF = m.Env.PyObject_GetAttr(m, bf, ji)
	a = m.M
	an = pF
	goto cR
cS:
	jk = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jk {
		goto aV
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = jl
	if jl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aV:
	pG = *(*int32)(unsafe.Add(a, uint32(an)+4))
	pH = m.G27
	if pG == pH {
		goto cT
	}
	e5 = 0
	c3 = an
	jq = b + 8
	jr = -2147483646
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	pI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = pI
	js = Fn7993(m, c3, jq, jr)
	a = m.M
	Fn7968(m, e5)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < jt {
		goto aW
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = ju
	if ju != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
aW:
	if js == 0 {
		goto aU
	}
	jv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jv {
		goto aX
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jw
	if jw != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aX:
	c4 = js
	j = P
	goto cK
cT:
	e3 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	jm = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < jm {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = jm + 1
cV:
	jn = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < jn {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = jn + 1
cW:
	jo = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jo {
		goto aY
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jp
	if jp != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aY:
	e5 = e4
	c3 = e3
	jq = b + 4
	jr = 3
	goto cU
cL:
	pM = m.Env.PyObject_GetAttr(m, c, jx)
	a = m.M
	bS = pM
	goto cM
cN:
	jz = 559
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[187])))
	D = Fn8036(m, bS, pO)
	a = m.M
	if D == 0 {
		dR = 0
		av = dR
		aw = b
		ax = f
		ay = d
		az = e
		aA = dR
		aB = jz
		aC = dR
		aD = g
		aE = c4
		aF = dR
		aG = j
		aH = c
		aI = bS
		aJ = i
		goto f
	}
	jA = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jA {
		goto aZ
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = jB
	if jB != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aZ:
	jC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	pP = m.G28
	if jC == pP {
		goto cX
	}
	pQ = m.G29
	if jC != pQ {
		goto cY
	}
cX:
	jD = *(*int32)(unsafe.Add(a, uint32(D)))
	if jD <= 1073741823 {
		goto cZ
	}
	q = D
	dW = 0
	c5 = 0
O:
	dX = b + 8
	jK = 0
	E = jK
	l = c4
	ao = jK
	ap = dW
P:
	if c5 != 0 {
		goto c0
	}
	pT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	pU = m.G28
	jL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if pT != pU {
		goto c1
	}
	if jL <= ap {
		goto o
	}
	pV = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(pV+ap<<2)))
	jM = *(*int32)(unsafe.Add(a, uint32(e8)))
	if jM < 1073741824 {
		jO = jM
		fa = e8
		goto a0
	}
	fb = e8
a1:
	ee = ap + 1
	H = fb
c2:
	Fn7968(m, ao)
	a = m.M
	I = m.Env.PyDict_New(m)
	a = m.M
	if I != 0 {
		goto c3
	}
	lC = 0
	lD = 561
	lE = E
	lF = l
	lG = q
	lH = H
c4:
	av = 0
	aw = b
	ax = f
	ay = d
	az = e
	aA = lC
	aB = lD
	aC = lE
	aD = g
	aE = lF
	aF = lH
	aG = j
	aH = c
	aI = lG
	aJ = i
	goto f
a2:
	if 1073741823 < e7 {
		q = dT
		dW = dU
		c5 = dV
		goto O
	}
	jJ = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jJ
	if jJ != 0 {
		q = dT
		dW = dU
		c5 = dV
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	q = dT
	dW = dU
	c5 = dV
	goto O
cY:
	dS = m.Env.PyObject_GetIter(m, D)
	a = m.M
	if dS != 0 {
		goto c5
	}
	jH = 559
	jI = 0
c6:
	e6 = 0
	S = e6
	T = d
	U = e
	V = jH
	W = g
	X = 0
	Y = c4
	Z = D
	aa = j
	ab = i
	ac = c
	ad = jI
	ae = e6
	af = e6
	goto c
cZ:
	jE = jD + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = jE
	jF = 0
	e7 = jE
	dT = D
	dU = jF
	dV = jF
	goto a2
c7:
	pS = *(*int32)(unsafe.Add(a, uint32(D)))
	e7 = pS
	dT = dS
	dU = -1
	dV = jG
	goto a2
c5:
	pR = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(pR)+112))
	if jG != 0 {
		goto c7
	}
	jH = 559
	jI = dS
	goto c6
a3:
	S = lJ
	T = d
	U = e
	V = lK
	W = g
	X = lL
	Y = l
	Z = I
	aa = j
	ab = i
	ac = c
	ad = q
	ae = E
	af = H
	goto c
i:
	lJ = 0
	lK = 561
	lL = dh
	goto a3
a4:
	lI = 0
	av = lI
	aw = b
	ax = f
	ay = d
	az = e
	aA = lI
	aB = 575
	aC = y
	aD = g
	aE = l
	aF = H
	aG = j
	aH = c
	aI = q
	aJ = i
	goto f
o:
	jS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jS {
		goto a5
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jT
	if jT != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a5:
	pZ = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[177])))
	p0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(p0)+72))
	if jV == 0 {
		goto c8
	}
	p1 = m.T0[jV].(func(*base.Module, int32, int32) int32)(m, c, jU)
	a = m.M
	bT = p1
c9:
	if bT != 0 {
		goto da
	}
	aY = b
	aZ = f
	a0 = d
	a1 = e
	a2 = 0
	a3 = 577
	a4 = E
	a5 = g
	a6 = l
	a7 = ao
	a8 = j
	a9 = i
	ba = c
	goto a
c0:
	jP = m.T0[c5].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if jP != 0 {
		ee = ap
		H = jP
		goto c2
	}
	jQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jQ == 0 {
		goto o
	}
	pW = m.G18
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = Fn8024(m, jQ, pX)
	a = m.M
	if pY != 0 {
		goto db
	}
	jR = 0
	av = jR
	aw = b
	ax = f
	ay = d
	az = e
	aA = jR
	aB = jz
	aC = E
	aD = g
	aE = l
	aF = ao
	aG = j
	aH = c
	aI = q
	aJ = i
	goto f
a0:
	*(*int32)(unsafe.Add(a, uint32(fa))) = jO + 1
	fb = fa
	goto a1
c1:
	if jL <= ap {
		goto o
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(q+16+ap<<2)))
	jN = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < jN {
		fb = e9
		goto a1
	}
	jO = jN
	fa = e9
	goto a0
db:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
c8:
	p2 = m.Env.PyObject_GetAttr(m, c, jU)
	a = m.M
	bT = p2
	goto c9
da:
	jW = 0
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[188])))
	F = Fn8036(m, bT, p4)
	a = m.M
	if F != 0 {
		goto dc
	}
	k8 = E
	k9 = l
	la = ao
	lb = bT
dd:
	av = 0
	aw = b
	ax = f
	ay = d
	az = e
	aA = jW
	aB = 577
	aC = k8
	aD = g
	aE = k9
	aF = la
	aG = j
	aH = c
	aI = lb
	aJ = i
	goto f
dc:
	jX = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jX {
		goto a6
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jY
	if jY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
a6:
	jZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p5 = m.G28
	if jZ == p5 {
		goto de
	}
	p6 = m.G29
	if jZ != p6 {
		goto df
	}
de:
	j0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if j0 <= 1073741823 {
		goto dg
	}
	d2 = 0
	n = F
	c6 = 0
Q:
	r = E
	G = ao
	aq = d2
	h = l
R:
	if c6 != 0 {
		goto dh
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qa = m.G28
	j8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if p9 != qa {
		goto di
	}
	if j8 <= aq {
		goto p
	}
	qb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(qb+aq<<2)))
	j9 = *(*int32)(unsafe.Add(a, uint32(fd)))
	if j9 < 1073741824 {
		kb = j9
		ff = fd
		goto a7
	}
	fg = fd
a8:
	d6 = aq + 1
	x = fg
dj:
	Fn7968(m, G)
	a = m.M
	z = m.Env.PyDict_New(m)
	a = m.M
	if z != 0 {
		goto dk
	}
	lC = jW
	lD = 579
	lE = r
	lF = h
	lG = n
	lH = x
	goto c4
a9:
	if 1073741823 < fc {
		d2 = dZ
		n = d0
		c6 = d1
		goto Q
	}
	j7 = fc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = j7
	if j7 != 0 {
		d2 = dZ
		n = d0
		c6 = d1
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	d2 = dZ
	n = d0
	c6 = d1
	goto Q
df:
	dY = m.Env.PyObject_GetIter(m, F)
	a = m.M
	if dY != 0 {
		goto dl
	}
	j3 = 0
	j5 = j3
	j6 = j3
dm:
	bB = j5
	bC = d
	bD = e
	bE = 0
	bF = 577
	bG = E
	bH = g
	bI = F
	bJ = l
	bK = ao
	bL = j
	bM = c
	bN = j6
	bO = i
	goto h
dg:
	j1 = j0 + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = j1
	j2 = 0
	fc = j1
	dZ = j2
	d0 = F
	d1 = j2
	goto a9
dn:
	p8 = *(*int32)(unsafe.Add(a, uint32(F)))
	fc = p8
	dZ = -1
	d0 = dY
	d1 = j4
	goto a9
dl:
	p7 = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(p7)+112))
	if j4 != 0 {
		goto dn
	}
	j5 = 0
	j6 = dY
	goto dm
j:
	k7 = 0
	bB = k7
	bC = d
	bD = e
	bE = k7
	bF = 579
	bG = r
	bH = g
	bI = z
	bJ = h
	bK = x
	bL = j
	bM = c
	bN = n
	bO = i
	goto h
do:
	kN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kN {
		fo = fn
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = kN + 1
	qM = *(*int32)(unsafe.Add(a, uint32(s)+56))
	fo = qM
dp:
	*(*int32)(unsafe.Add(a, uint32(fo)+8)) = h
	kO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kO {
		kP = fo
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = kO + 1
	qN = *(*int32)(unsafe.Add(a, uint32(s)+56))
	kP = qN
dq:
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(kP)+12)) = x
	qO = m.G2
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = qO + 4368
	dc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dc {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dc + 1
	if dc == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dc
	if dc != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	Fn7968(m, r)
	a = m.M
	qP = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[171])))
	bh = Fn7987(m, qQ)
	a = m.M
	if bh != 0 {
		goto dr
	}
	kQ = 0
	av = kQ
	aw = b
	ax = f
	ay = d
	az = e
	aA = kQ
	aB = 586
	aC = s
	aD = g
	aE = h
	aF = x
	aG = j
	aH = c
	aI = n
	aJ = i
	goto f
ba:
	kL = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < kL {
		bo = d
		bp = e
		bq = d8
		br = d9
		bs = r
		bt = g
		bu = ea
		bv = h
		bw = eb
		bx = j
		by = c
		bz = ec
		bA = i
		goto e
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = kM
	if kM == 0 {
		mm = d7
		mn = d
		mo = e
		mp = d8
		mq = d9
		mr = r
		ms = g
		mt = ea
		mu = h
		mv = eb
		mw = j
		mx = c
		my = ec
		mz = i
		goto ad
	}
	bo = d
	bp = e
	bq = d8
	br = d9
	bs = r
	bt = g
	bu = ea
	bv = h
	bw = eb
	bx = j
	by = c
	bz = ec
	bA = i
	goto e
p:
	ke = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ke {
		goto bb
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kf
	if kf != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bb:
	kg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kg {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = kg + 1
ds:
	qf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	qg = m.G27
	if qf == qg {
		goto dt
	}
	bU = h
	d3 = -2147483647
	c9 = 0
	d4 = dX
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c9
	Q = Fn7993(m, bU, d4, d3)
	a = m.M
	Fn7968(m, c9)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kl {
		goto bc
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = km
	if km != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bc:
	if Q != 0 {
		goto du
	}
	aK = b
	aL = f
	aM = d
	aN = e
	aO = 0
	aP = 588
	aQ = r
	aR = g
	aS = h
	aT = G
	aU = j
	aV = c
	aW = i
	goto b
dh:
	kc = m.T0[c6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if kc != 0 {
		d6 = aq
		x = kc
		goto dj
	}
	kd = m.Env.PyErr_Occurred(m)
	a = m.M
	if kd == 0 {
		goto p
	}
	qc = m.G18
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	qe = Fn8024(m, kd, qd)
	a = m.M
	if qe == 0 {
		k8 = r
		k9 = h
		la = G
		lb = n
		goto dd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
a7:
	*(*int32)(unsafe.Add(a, uint32(ff))) = kb + 1
	fg = ff
	goto a8
di:
	if j8 <= aq {
		goto p
	}
	fe = *(*int32)(unsafe.Add(a, uint32(n+16+aq<<2)))
	ka = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < ka {
		fg = fe
		goto a8
	}
	kb = ka
	ff = fe
	goto a7
dt:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < kh {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = kh + 1
dv:
	ki = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ki {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = ki + 1
dw:
	fh = 2
	fi = b + 4
	kj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kj {
		bU = c7
		d3 = fh
		c9 = c8
		d4 = fi
		goto T
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = kk
	if kk != 0 {
		bU = c7
		d3 = fh
		c9 = c8
		d4 = fi
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bU = c7
	d3 = fh
	c9 = c8
	d4 = fi
	goto T
du:
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[189])))
	bg = Fn7987(m, qi)
	a = m.M
	if bg == 0 {
		goto bd
	}
	qj = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[190])))
	qk = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(qk)+72))
	if ko == 0 {
		goto dx
	}
	ql = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, bg, kn)
	a = m.M
	ar = ql
dy:
	if ar != 0 {
		goto dz
	}
	kp = 0
	d7 = bg
	d8 = Q
	d9 = 589
	ea = kp
	eb = G
	ec = kp
	goto ba
bd:
	aK = b
	aL = f
	aM = d
	aN = e
	aO = Q
	aP = 589
	aQ = r
	aR = g
	aS = h
	aT = G
	aU = j
	aV = c
	aW = i
	goto b
dx:
	qm = m.Env.PyObject_GetAttr(m, bg, kn)
	a = m.M
	ar = qm
	goto dy
dz:
	kq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kq {
		goto be
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = kr
	if kr != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
be:
	qn = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	qo = m.G27
	if qn == qo {
		goto dA
	}
	fl = 0
	da = ar
	kw = -2147483647
	kx = dX
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fl
	R = Fn7993(m, da, kx, kw)
	a = m.M
	Fn7968(m, fl)
	a = m.M
	ky = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < ky {
		goto bf
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = kz
	if kz != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bf:
	if R == 0 {
		goto bd
	}
	qp = m.G22
	if R == qp {
		goto bg
	}
	qq = m.G21
	if R == qq {
		goto bg
	}
	qr = m.G5
	if R != qr {
		goto dC
	}
bg:
	qs = m.G22
	kB = base.B2i32(R == qs)
dD:
	kC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kC {
		goto bh
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kD
	if kD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bh:
	if kB != 0 {
		goto dE
	}
	bV = Q
U:
	kG = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < kG {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = kG + 1
dF:
	f6 = bV
	f7 = b
	f8 = f
	f9 = d
	ga = e
	gb = bV
	gc = r
	gd = g
	ge = h
	gf = G
	gg = j
	gh = i
	gi = c
	goto bs
dA:
	fj = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	ks = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < ks {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = ks + 1
dG:
	kt = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < kt {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = kt + 1
dH:
	ku = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ku {
		goto bi
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kv
	if kv != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bi:
	fl = fk
	da = fj
	kw = 2
	kx = b + 4
	goto dB
dC:
	kA = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if 0 <= kA {
		kB = kA
		goto dD
	}
	bY = 0
	bZ = d
	b0 = e
	b1 = Q
	b2 = 589
	b3 = r
	b4 = g
	b5 = h
	b6 = G
	b7 = j
	b8 = c
	b9 = R
	ca = i
	goto g
dE:
	qt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d5 = Fn8184(m, qt, l1, Q)
	a = m.M
	if d5 == 0 {
		aK = b
		aL = f
		aM = d
		aN = e
		aO = Q
		aP = 590
		aQ = r
		aR = g
		aS = h
		aT = G
		aU = j
		aV = c
		aW = i
		goto b
	}
	kE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < kE {
		bV = d5
		goto U
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kF
	if kF != 0 {
		bV = d5
		goto U
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	bV = d5
	goto U
dk:
	kH = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[167])))
	qv = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[168])))
	qw = m.Env.PyDict_SetItem(m, z, qu, qv)
	a = m.M
	if qw < 0 {
		goto j
	}
	kI = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[180])))
	qy = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[181])))
	qz = m.Env.PyDict_SetItem(m, z, qx, qy)
	a = m.M
	if qz < 0 {
		goto j
	}
	kJ = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[191])))
	qB = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[192])))
	qC = m.Env.PyDict_SetItem(m, z, qA, qB)
	a = m.M
	if qC < 0 {
		goto j
	}
	kK = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[163])))
	qE = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[162])))
	qF = m.Env.PyDict_SetItem(m, z, qD, qE)
	a = m.M
	if qF < 0 {
		goto j
	}
	db = m.G1
	fm = 0
	qG = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[193])))
	qH = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[165])))
	qI = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[152])))
	qJ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[194])))
	s = Fn7994(m, db+853312, fm, qG, fm, qH, qI, qJ)
	a = m.M
	if s == fm {
		goto j
	}
	qK = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[195])))
	fn = m.Env.PyObject_CallObject(m, qL, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = fn
	if fn != 0 {
		goto do
	}
	d7 = s
	d8 = 0
	d9 = 579
	ea = z
	eb = x
	ec = n
	goto ba
dr:
	qR = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[172])))
	qS = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(qS)+72))
	if kS == 0 {
		goto dI
	}
	qT = m.T0[kS].(func(*base.Module, int32, int32) int32)(m, bh, kR)
	a = m.M
	as = qT
dJ:
	if as != 0 {
		goto dK
	}
	kT = 0
	S = kT
	T = d
	U = e
	V = 586
	W = g
	X = kT
	Y = h
	Z = bh
	aa = j
	ab = i
	ac = c
	ad = n
	ae = s
	af = x
	goto c
dI:
	qU = m.Env.PyObject_GetAttr(m, bh, kR)
	a = m.M
	as = qU
	goto dJ
dK:
	kU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kU {
		goto bj
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kV
	if kV != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bj:
	qV = *(*int32)(unsafe.Add(a, uint32(as)+4))
	qW = m.G27
	if qV == qW {
		goto dL
	}
	dd = as
	fr = 0
	k0 = -2147483646
	k1 = dX
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	qX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = qX
	ed = Fn7993(m, dd, k1, k0)
	a = m.M
	Fn7968(m, fr)
	a = m.M
	k2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < k2 {
		goto bk
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = k3
	if k3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bk:
	if ed != 0 {
		goto dN
	}
	k4 = 0
	bY = k4
	bZ = d
	b0 = e
	b1 = k4
	b2 = 586
	b3 = s
	b4 = g
	b5 = h
	b6 = x
	b7 = j
	b8 = c
	b9 = n
	ca = i
	goto g
dL:
	fp = *(*int32)(unsafe.Add(a, uint32(as)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(as)+12))
	kW = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < kW {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = kW + 1
dO:
	kX = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < kX {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = kX + 1
dP:
	kY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kY {
		goto bl
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kZ
	if kZ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bl:
	dd = fp
	fr = fq
	k0 = 3
	k1 = b + 4
	goto dM
dN:
	k5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < k5 {
		r = s
		G = x
		aq = d6
		h = ed
		goto R
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = k6
	if k6 != 0 {
		r = s
		G = x
		aq = d6
		h = ed
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = s
	G = x
	aq = d6
	h = ed
	goto R
c3:
	lc = 0
	ld = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[167])))
	qZ = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[168])))
	q0 = m.Env.PyDict_SetItem(m, I, qY, qZ)
	a = m.M
	if q0 < lc {
		dh = lc
		goto i
	}
	le = 0
	lf = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[180])))
	q2 = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[181])))
	q3 = m.Env.PyDict_SetItem(m, I, q1, q2)
	a = m.M
	if q3 < le {
		dh = le
		goto i
	}
	lg = 0
	lh = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[191])))
	q5 = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[192])))
	q6 = m.Env.PyDict_SetItem(m, I, q4, q5)
	a = m.M
	if q6 < lg {
		dh = lg
		goto i
	}
	li = 0
	lj = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[163])))
	q8 = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[162])))
	q9 = m.Env.PyDict_SetItem(m, I, q7, q8)
	a = m.M
	if q9 < li {
		dh = li
		goto i
	}
	fs = 0
	de = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[193])))
	rb = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[165])))
	rc = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[152])))
	rd = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[196])))
	y = Fn7994(m, de+853296, fs, ra, f, rb, rc, rd)
	a = m.M
	if y == fs {
		dh = fs
		goto i
	}
	lk = 0
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[195])))
	ft = m.Env.PyObject_CallObject(m, rf, lk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = ft
	if ft == 0 {
		lJ = lk
		lK = 561
		lL = y
		goto a3
	}
	ll = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ll {
		fu = ft
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ll + 1
	rg = *(*int32)(unsafe.Add(a, uint32(y)+56))
	fu = rg
dQ:
	*(*int32)(unsafe.Add(a, uint32(fu)+8)) = l
	lm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < lm {
		ln = fu
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = lm + 1
	rh = *(*int32)(unsafe.Add(a, uint32(y)+56))
	ln = rh
dR:
	*(*int32)(unsafe.Add(a, uint32(y)+76)) = I
	*(*int32)(unsafe.Add(a, uint32(ln)+12)) = H
	ri = m.G2
	*(*int32)(unsafe.Add(a, uint32(y)+72)) = ri + 4369
	df = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < df {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = df + 1
	if df == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = df
	if df != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	Fn7968(m, E)
	a = m.M
	rj = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[171])))
	bi = Fn7987(m, rk)
	a = m.M
	if bi == 0 {
		goto a4
	}
	rl = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[172])))
	rm = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(rm)+72))
	if lp == 0 {
		goto dS
	}
	rn = m.T0[lp].(func(*base.Module, int32, int32) int32)(m, bi, lo)
	a = m.M
	at = rn
dT:
	if at != 0 {
		goto dU
	}
	dw = bi
	dx = d
	dy = e
	dz = 575
	dA = y
	dB = g
	dC = 0
	dD = l
	dE = H
	dF = j
	dG = c
	dH = q
	dI = i
	goto ab
dS:
	ro = m.Env.PyObject_GetAttr(m, bi, lo)
	a = m.M
	at = ro
	goto dT
dU:
	lq = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < lq {
		goto bm
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = lr
	if lr != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bm:
	rp = *(*int32)(unsafe.Add(a, uint32(at)+4))
	rq = m.G27
	if rp == rq {
		goto dV
	}
	fx = 0
	dg = at
	lw = -2147483646
	lx = dX
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	rr = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = rr
	ef = Fn7993(m, dg, lx, lw)
	a = m.M
	Fn7968(m, fx)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < ly {
		goto bn
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = lz
	if lz != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bn:
	if ef == 0 {
		goto a4
	}
	lA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lA {
		E = y
		l = ef
		ao = H
		ap = ee
		goto P
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lB
	if lB != 0 {
		E = y
		l = ef
		ao = H
		ap = ee
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	E = y
	l = ef
	ao = H
	ap = ee
	goto P
dV:
	fv = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(at)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < ls {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = ls + 1
dX:
	lt = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < lt {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = lt + 1
dY:
	lu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lu {
		goto bo
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = lv
	if lv != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bo:
	fx = fw
	dg = fv
	lw = 3
	lx = b + 4
	goto dW
}
func Fn10231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eF, lT, b, eG, cm, eH, du, eI, dv, eJ, dw, eK, dx, lU, lV, dy int32
	var eL, dz, eM, dA, eN, cn, lW, lX, lY, dB, lZ, l4, eO, eP, dC, dD int32
	var l5, dE, dF, bn, bo, l6, l7, l8, l9, eQ, aa, bp, j, co, l, ma int32
	var mb, mc, md, eR, eS, eT, bq, cp, me, mf, k, dG, w, x, r, ab int32
	var mg, dH, aJ, mh, eU, dI, eV, dJ, eW, mi, y, aK, z, eX, eY, n int32
	var eZ, mj, mk, e0, e1, cq, e2, ml, e3, dK, e4, e5, bJ, mm, mn, mo int32
	var mp, e6, e7, mq, mr, ms, bK, e8, dL, e9, bL, fa, fb, E, fc, fd int32
	var mt, dM, aj, dN, mu, mv, fe, ff, A, fg, fh, fi, B, fj, fk, fl int32
	var fm, fn, fo, fp, fq, fr, mw, fs, mx, ft, my, mz, mA, mB, mC, mD int32
	var mE, I, fu, cr, fv, mF, mG, br, fw, dO, fx, fy, fz, fA, fB, mH int32
	var fC, mI, dP, fD, mJ, fE, mK, dQ, mL, q, fF, mM, mN, fG, fH, cs int32
	var fI, dR, mO, mP, fJ, mQ, fK, dS, fL, ac, J, K, mR, mS, fM, bs int32
	var mT, dT, fN, dU, fO, dV, fP, mU, ct, dW, dX, fQ, mV, mW, mX, fR int32
	var fS, fT, fU, fV, fW, fX, cu, bt, mY, fY, fZ, f0, f1, mZ, f2, m0 int32
	var f3, m1, m2, aL, m3, f4, m4, m5, f5, f6, f7, m6, f8, f9, ga, s int32
	var gb, m7, m8, gc, gd, cv, ge, m9, gf, dY, gg, gh, bM, na, nb, nc int32
	var nd, gi, dZ, gj, gk, ne, nf, ng, cw, gl, d0, gm, d1, gn, gp, d2 int32
	var d3, gq, gr, F, gs, gt, d4, nh, d5, ak, bN, gu, gv, gw, gx, ni int32
	var gy, gz, nj, nk, nl, nm, nn, gA, gB, ad, bO, gC, gD, gE, gF, no int32
	var d6, gG, np, nq, d7, nr, gH, bu, bv, d8, d9, ea, cx, cy, cz, cA int32
	var cB, gI, gJ, bw, aM, bx, by, gK, ns, gL, nt, gM, gN, aN, gO, gP int32
	var eb, cC, cD, cE, cF, ec, bP, bQ, bR, gQ, gR, gS, gT, nu, gU, gV int32
	var nv, nw, nx, gW, bS, bT, gX, gY, gZ, g0, g1, ed, g2, g3, bz, al int32
	var g4, cG, g5, g6, g7, g8, ny, aO, am, nz, g9, nA, nB, nC, nD, nE int32
	var ee, ha, ef, hb, nF, hc, eg, hd, nG, nH, eh, he, Z, hf, hg, nI int32
	var cH, G, hh, H, hi, hj, hk, hl, bU, hm, hn, ho, hp, ae, an, af int32
	var hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, cI, hA, hB, hC, hD, hE int32
	var hF, hG, hH, cJ, hI, hJ, hK, hL, cK, bV, hM, hN, hO, hP, hQ, hR int32
	var e, f, g, h, i, hS, hT, c, hU, d, hV, hW, aP, hX, nJ, hY int32
	var nK, hZ, nL, nM, ag, cL, h0, nN, h1, nO, h2, nP, nQ, t, h3, h4 int32
	var h5, nR, h6, nS, nT, nU, h7, nV, nW, h8, nX, nY, h9, ia, ei, aQ int32
	var ej, ib, nZ, n0, ek, el, ic, id, n1, ao, bA, ap, ie, ig, ih, cM int32
	var L, N, n2, n3, u, ii, ij, aR, ik, il, im, n4, in, n5, io, n6 int32
	var n7, aS, ip, iq, ir, is, n8, it, n9, iu, oa, ob, aT, iv, iw, ix int32
	var iy, iz, iA, oc, iB, od, iC, oe, of, aq, og, em, oh, oi, iD, iE int32
	var iF, iG, iH, iI, iJ, iK, iL, iM, oj, iN, o, ok, iO, ol, om, ah int32
	var iP, en, on, iQ, oo, iR, op, oq, aU, iS, iT, bB, iU, iV, or, iW int32
	var os, iX, ot, ou, ai, ov, iY, ow, iZ, ox, oy, aV, eo, ep, i0, ar int32
	var i1, oz, i2, i3, i4, oA, i5, i6, v, i7, i8, i9, ja, eq, oB, jb int32
	var oC, oD, oE, jc, oF, oG, jd, oH, oI, je, jf, er, aW, cN, jg, oJ int32
	var oK, es, et, jh, ji, oL, as, bC, bD, jj, cO, C, D, jk, oM, oN int32
	var p, jl, jm, jn, bE, jo, jp, cP, jq, jr, js, jt, ju, oO, jv, oP int32
	var jw, oQ, oR, aX, jx, eu, jy, jz, jA, jB, cQ, jC, oS, oT, jD, oU int32
	var jE, jF, jG, oV, oW, jH, oX, jI, oY, oZ, aY, jJ, jK, o0, jL, jM int32
	var o1, o2, o3, bF, jN, jO, o4, jP, jQ, o5, o6, o7, bG, jR, jS, o8 int32
	var jT, jU, jV, jW, ev, ew, jX, jY, cR, jZ, o9, pa, j0, pb, at, au int32
	var ex, cS, cT, cU, j1, ey, ez, eA, cV, cW, cX, j2, j3, bH, aZ, j4 int32
	var j5, j6, av, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj int32
	var kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz int32
	var kA, kB, kC, kD, kE, kF, bW, a0, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, kG, kH, kI, kJ, kK, kL, kM, kN, eB, a1, a2, a3, a4 int32
	var a5, a6, kO, cY, cZ, c0, c1, c2, c3, c4, c5, kP, O, P, Q, R int32
	var S, T, U, V, W, X, eC, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1 int32
	var k2, k3, k4, k5, b8, b9, bk, aw, ca, cb, cc, cd, ce, bI, c6, cf int32
	var cg, ch, bl, ci, bm, c7, k6, k7, c8, k8, k9, c9, la, lb, lc, ld int32
	var le, lf, lg, lh, li, pc, da, db, dc, dd, de, df, dg, dh, di, eD int32
	var dj, eE, dk, dl, dm, lj, ax, ay, az, Y, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw int32
	var lx, ly, lz, lA, lB, lC, lD, lE, lF, dn, lG, lH, do, lI, lJ, dp int32
	var lK, lL, cj, dq, pd, pe, pf, dr, lM, lN, ds, lO, lP, dt, lQ, lR int32
	var lS, ck, cl int32
	var pg, ph int64
	_, _, _, _, _, _, _, _, _, _, _ = lY, mp, ms, mD, nd, ng, nl, nx, nU, oE, pf
	eF = 0
	lT = m.G0
	b = lT - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
	eG = m.G1
	pg = *(*int64)(unsafe.Add(a, uint32(eG)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(eG)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ph
	if l3 == eF {
		goto aD
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cm < 0 {
		goto o
	}
	if cm == 0 {
		goto aD
	}
	eH = l1 + l2<<2
	switch l2 {
	case 0:
		goto bO
	case 1:
		goto aE
	case 2:
		goto aF
	case 3:
		goto bP
	default:
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 3
	cn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cn + 22672
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cn + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cn + 27185
	lW = m.G10
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_Format(m, lX, cn+122245, b+144)
	a = m.M
p:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if ds == 0 {
		goto B
	}
	lO = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < lO {
		goto B
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = lP
	if lP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
B:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dt == 0 {
		goto C
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < lQ {
		goto C
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = lR
	if lR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
C:
	lS = m.G1
	Fn10133(m, lS+22632, 136, lS+2413)
	a = m.M
	ck = 0
	cl = b
q:
	m.G0 = cl + 256
	return ck
o:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dr == 0 {
		goto p
	}
	lM = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < lM {
		goto p
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = lN
	if lN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 3
	dq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dq + 22672
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dq + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dq + 27185
	pd = m.G10
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = m.Env.PyErr_Format(m, pe, dq+122245, b+176)
	a = m.M
	goto o
bR:
	cj = bo + 2
	goto g
bS:
	cj = bo + 3
	goto g
bT:
	cj = l2 + dD
	goto g
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+232))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+228))
	j = *(*int32)(unsafe.Add(a, uint32(b)+224))
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto bU
	}
	kJ = co
	kK = 137
bV:
	kL = 0
	kM = kJ
	kN = kK
bW:
	eB = 0
	a1 = kL
	a2 = eB
	a3 = eB
	a4 = kM
	a5 = kN
	a6 = eB
c:
	kO = 0
	cY = a1
	cZ = a2
	c0 = a3
	c1 = a4
	c2 = a5
	c3 = kO
	c4 = a6
	c5 = kO
D:
	kP = 0
	O = kP
	P = cY
	Q = cZ
	R = c0
	S = c1
	T = c2
	U = c3
	V = kP
	W = c4
	X = c5
a:
	eC = 0
	a7 = O
	a8 = eC
	a9 = eC
	ba = P
	bb = Q
	bc = R
	bd = S
	be = T
	bf = U
	bg = V
	bh = W
	bi = X
	bj = eC
d:
	kQ = a7
	kR = a8
	kS = 0
	kT = b
	kU = a9
	kV = ba
	kW = bb
	kX = bc
	kY = bd
	kZ = l
	k0 = be
	k1 = bf
	k2 = bg
	k3 = bh
	k4 = bi
	k5 = bj
bX:
	b8 = kQ
	b9 = kR
	bk = kS
	aw = kT
	ca = kU
	cb = kV
	cc = kW
	cd = kX
	ce = kY
	bI = kZ
	c6 = k0
	cf = k1
	cg = k2
	ch = k3
	bl = 0
	ci = k4
	bm = k5
E:
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)+252))
	if c7 == 0 {
		goto F
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < k6 {
		goto F
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = k7
	if k7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
F:
	c8 = *(*int32)(unsafe.Add(a, uint32(aw)+248))
	if c8 == 0 {
		goto G
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < k8 {
		goto G
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = k9
	if k9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
G:
	c9 = *(*int32)(unsafe.Add(a, uint32(aw)+244))
	if c9 == 0 {
		goto H
	}
	la = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < la {
		goto H
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = lb
	if lb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
H:
	if bl == 0 {
		goto I
	}
	lc = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lc {
		goto I
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ld
	if ld != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
I:
	if bk == 0 {
		goto J
	}
	le = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < le {
		goto J
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lf
	if lf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
J:
	if bm == 0 {
		goto K
	}
	lg = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lg {
		goto K
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = lh
	if lh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
K:
	li = m.G1
	Fn10133(m, li+22632, c6, li+2413)
	a = m.M
	if bI != 0 {
		goto bY
	}
	ax = b8
	ay = b9
	az = 0
	Y = aw
	aA = ca
	aB = cb
	aC = cc
	aD = cd
	aE = ce
	aF = cf
	aG = cg
	aH = ch
	aI = ci
s:
	if aE == 0 {
		goto L
	}
	lk = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < lk {
		goto L
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ll
	if ll != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
L:
	if aB == 0 {
		goto M
	}
	lm = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lm {
		goto M
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ln
	if ln != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
M:
	if aC == 0 {
		goto N
	}
	lo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lo {
		goto N
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lp
	if lp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
N:
	if aD == 0 {
		goto O
	}
	lq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lq {
		goto O
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lr
	if lr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
O:
	if aH == 0 {
		goto P
	}
	ls = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ls {
		goto P
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lt
	if lt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
P:
	if aF == 0 {
		goto Q
	}
	lu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lu {
		goto Q
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lv
	if lv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Q:
	if aI == 0 {
		goto R
	}
	lw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lw {
		goto R
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lx
	if lx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
R:
	if ax == 0 {
		goto S
	}
	ly = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ly {
		goto S
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lz
	if lz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
S:
	if aG == 0 {
		goto T
	}
	lA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lA {
		goto T
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lB
	if lB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
T:
	if ay == 0 {
		goto U
	}
	lC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lC {
		goto U
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lD
	if lD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
U:
	if aA == 0 {
		goto V
	}
	lE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lE {
		goto V
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lF
	if lF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
V:
	dn = *(*int32)(unsafe.Add(a, uint32(Y)+224))
	if dn == 0 {
		goto W
	}
	lG = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < lG {
		goto W
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = lH
	if lH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
W:
	do = *(*int32)(unsafe.Add(a, uint32(Y)+228))
	if do == 0 {
		goto X
	}
	lI = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < lI {
		goto X
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = lJ
	if lJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
X:
	dp = *(*int32)(unsafe.Add(a, uint32(Y)+232))
	if dp == 0 {
		ck = az
		cl = Y
		goto q
	}
	lK = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < lK {
		ck = az
		cl = Y
		goto q
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = lL
	if lL != 0 {
		ck = az
		cl = Y
		goto q
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	ck = az
	cl = Y
	goto q
aG:
	eO = 3
	eP = l2 & eO
	if eP == eO {
		dF = l2
		goto bZ
	}
	dC = b + 224 + l2<<2
	dD = 0
b0:
	l5 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if l5 == 0 {
		goto bT
	}
	dE = dD + 1
	if eP^dE != 3 {
		dC = dC + 4
		dD = dE
		goto b0
	}
	dF = l2 + dE
bZ:
	if uint32(l2) < 3 {
		goto r
	}
	bn = b + 224 + dF<<2
	bo = dF
b1:
	l6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if l6 == 0 {
		cj = bo
		goto g
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	if l7 != 0 {
		goto b2
	}
	cj = bo + 1
	goto g
bO:
	dB = 0
	lZ = m.G1
	l4 = Fn10199(m, l3, eH, b+208, dB, b+224, l2, cm, lZ+22672, dB)
	a = m.M
	if l4 < dB {
		goto o
	}
	goto aG
aD:
	if l2 != 3 {
		goto bQ
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l1)))
	eL = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < eL {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = eL + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < eM {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = eM + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < eN {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = eN + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dA
	goto r
aE:
	dw = *(*int32)(unsafe.Add(a, uint32(l1)))
	eK = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < eK {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = eK + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dw
	dx = 0
	lU = m.G1
	lV = Fn10199(m, l3, eH, b+208, dx, b+224, l2, cm, lU+22672, dx)
	a = m.M
	if lV < dx {
		goto o
	}
	if 2 < uint32(l2) {
		goto r
	}
	goto aG
aF:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < eJ {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = eJ + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dv
	goto aE
bP:
	du = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < eI {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = eI + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = du
	goto aF
b2:
	l8 = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	if l8 == 0 {
		goto bR
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	if l9 == 0 {
		goto bS
	}
	eQ = bo + 4
	if eQ != 3 {
		bn = bn + 16
		bo = eQ
		goto b1
	}
	goto r
aH:
	if 1073741823 < eE {
		ax = da
		ay = db
		az = dc
		Y = dd
		aA = de
		aB = df
		aC = dg
		aD = dh
		aE = di
		aF = dj
		aG = dk
		aH = dl
		aI = dm
		goto s
	}
	lj = eE + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = lj
	if lj != 0 {
		ax = da
		ay = db
		az = dc
		Y = dd
		aA = de
		aB = df
		aC = dg
		aD = dh
		aE = di
		aF = dj
		aG = dk
		aH = dl
		aI = dm
		goto s
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
	ax = da
	ay = db
	az = dc
	Y = dd
	aA = de
	aB = df
	aC = dg
	aD = dh
	aE = di
	aF = dj
	aG = dk
	aH = dl
	aI = dm
	goto s
bU:
	ma = m.G22
	if bp == ma {
		goto aI
	}
	mb = m.G21
	if bp == mb {
		goto aI
	}
	mc = m.G5
	if bp != mc {
		goto b9
	}
aI:
	md = m.G22
	eT = base.B2i32(bp == md)
ca:
	bq = 0
	if eT == bq {
		e = bq
		f = bq
		g = bq
		h = bq
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bp
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cp
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[199])))
	k = Fn10130(m, mf, b+212, -2147483647, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cp
	if k != 0 {
		goto cb
	}
	kL = cp
	kM = 0
	kN = 139
	goto bW
b9:
	eR = 0
	eS = m.Env.PyObject_IsTrue(m, bp)
	a = m.M
	if eR <= eS {
		eT = eS
		goto ca
	}
	kJ = eR
	kK = 138
	goto bV
h:
	kG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kG {
		goto aJ
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kH
	if kH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aJ:
	kI = 0
	b8 = bW
	b9 = kI
	bk = bX
	aw = b
	ca = kI
	cb = bY
	cc = b4
	cd = bZ
	ce = b2
	bI = l
	c6 = b3
	cf = b1
	cg = 0
	ch = b5
	bl = b6
	ci = b0
	bm = b7
	goto E
aK:
	kF = 0
	bW = ku
	a0 = kv
	bX = kF
	bY = kw
	bZ = kx
	b0 = ky
	b1 = kz
	b2 = kA
	b3 = kB
	b4 = kC
	b5 = kD
	b6 = kF
	b7 = kE
	goto h
aL:
	ku = kk
	kv = kl
	kw = km
	kx = kn
	ky = ko
	kz = kp
	kA = kq
	kB = kr
	kC = ks
	kD = kt
	kE = 0
	goto aK
aM:
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
	bW = 0
	a0 = j7
	bX = j8
	bY = j9
	bZ = ka
	b0 = ki
	b1 = kd
	b2 = kb
	b3 = kc
	b4 = ke
	b5 = kg
	b6 = kh
	b7 = kj
	goto h
e:
	i = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = i
	if i != 0 {
		goto cc
	}
	hS = 0
	cY = e
	cZ = f
	c0 = g
	c1 = h
	c2 = 152
	c3 = bq
	c4 = hS
	c5 = hS
	goto D
cb:
	dG = 0
	w = dG
	x = dG
	r = dG
cd:
	ab = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	dH = mg
ce:
	aJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	if aJ == 0 {
		goto cf
	}
	mh = m.G5
	if aJ != mh {
		goto cg
	}
cf:
	eU = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if eU != 0 {
		dH = eU
		goto ce
	}
	dI = 0
	y = dI
	aK = dI
	z = dI
ch:
	eX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+112))
	if eY == 0 {
		goto ci
	}
	n = m.T0[eY].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if n != 0 {
		goto cj
	}
	Fn10232(m)
	a = m.M
	bz = ab + 92
i:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	al = bz
t:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = g4
	cG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cG == g4 {
		goto Y
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < g5 {
		goto Y
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = g6
	if g6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
Y:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	ny = m.G18
	if g8 == g7 {
		goto u
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	am = *(*int32)(unsafe.Add(a, uint32(ny)))
	if aO == am {
		goto Z
	}
	nz = *(*int32)(unsafe.Add(a, uint32(am)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(nz)+84))
	if g9&67108864 == 0 {
		goto ck
	}
	nA = Fn10233(m, aO, am)
	a = m.M
	eh = nA
aN:
	if eh == 0 {
		goto u
	}
Z:
	he = m.G1
	Fn10133(m, he+22632, 142, he+2413)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = hf
	if Z != 0 {
		goto cl
	}
	hg = *(*int32)(unsafe.Add(a, uint32(al)))
	nI = *(*int32)(unsafe.Add(a, uint32(hg)))
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(hg))) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cH
	ae = hf
	an = cH
	af = nI
j:
	if af == 0 {
		goto aa
	}
	hq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hq {
		goto aa
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hr
	if hr != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aa:
	hs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hs {
		goto aO
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ht
	if ht != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aO:
	hu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hu {
		goto aP
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hv
	if hv != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aP:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hw
	if ae == hw {
		goto ab
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hx {
		goto ab
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hy
	if hy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ab:
	hz = *(*int32)(unsafe.Add(a, uint32(al)))
	cI = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = aK
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hA
	if cI == hA {
		goto ac
	}
	hB = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < hB {
		goto ac
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = hC
	if hC != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ac:
	if y == 0 {
		goto ad
	}
	hD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hD {
		goto ad
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hE
	if hE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	if z == 0 {
		e = w
		f = x
		g = r
		h = k
		goto e
	}
	hF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hF {
		e = w
		f = x
		g = r
		h = k
		goto e
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hG
	if hG == 0 {
		hO = w
		hP = x
		hQ = r
		hR = z
		goto aQ
	}
	e = w
	f = x
	g = r
	h = k
	goto e
aQ:
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
	e = hO
	f = hP
	g = hQ
	h = k
	goto e
v:
	ed = ab + 92
	g2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g2 {
		bz = ed
		goto i
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = g3
	if g3 != 0 {
		bz = ed
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bz = ed
	goto i
aR:
	gX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gX {
		goto aS
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gY
	if gY != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aS:
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gZ
	if bS == gZ {
		al = bT
		goto t
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < g0 {
		al = bT
		goto t
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = g1
	if g1 != 0 {
		al = bT
		goto t
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	al = bT
	goto t
aT:
	gR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gR {
		goto aU
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gS
	if gS != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aU:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gT
	nu = Fn10218(m)
	a = m.M
	if nu != 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gQ
	gU = m.G1
	if aj != 0 {
		goto cn
	}
	gV = 27185
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gU + gV
	nv = m.G17
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = m.Env.PyErr_Format(m, nw, gU+52540, b+128)
	a = m.M
cm:
	gW = ab + 92
	if aj == 0 {
		bz = gW
		goto i
	}
	bS = gT
	bT = gW
	goto aR
k:
	a1 = A
	a2 = B
	a3 = bP
	a4 = k
	a5 = bQ
	a6 = bR
	goto c
cp:
	dP = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dP
	fD = 149
	mJ = m.G5
	if dP == 0 {
		bP = mJ
		bQ = fD
		bR = cr
		goto k
	}
	fE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fE {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fE + 1
cq:
	mK = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	*(*int32)(unsafe.Add(a, uint32(mK))) = B
	dQ = 0
	mL = m.G5
	q = m.Env.PyList_New(m, dQ)
	a = m.M
	if q == dQ {
		bP = mL
		bQ = fD
		bR = dQ
		goto k
	}
	fF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mM = m.G28
	if fF == mM {
		goto cr
	}
	mN = m.G29
	if fF != mN {
		goto cs
	}
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = k
	fG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fG {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fG + 1
ct:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fH
	fK = k
	dS = fH
cu:
	fL = 0
	ac = fK
	J = fL
	K = fL
cv:
	if dS != 0 {
		goto cw
	}
	mR = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mS = m.G28
	fM = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if mR != mS {
		goto cx
	}
	if fM <= bs {
		goto w
	}
	mT = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(mT+bs<<2)))
	fN = *(*int32)(unsafe.Add(a, uint32(dT)))
	if fN < 1073741824 {
		dV = dT
		fP = fN
		goto aV
	}
	ct = dT
	dW = bs
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dW + 1
	s = ct
cy:
	gb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m7 = m.G29
	if gb == m7 {
		goto cz
	}
	m8 = m.G28
	if gb != m8 {
		goto cA
	}
	gc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if gc != 2 {
		bM = gc
		goto aX
	}
	gd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ge {
		gf = gd
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = ge + 1
	m9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gf = m9
cB:
	dY = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(dY)))
	if gg <= 1073741823 {
		d1 = dY
		gn = gg
		gp = cv
		goto aY
	}
	d2 = dY
	d3 = cv
aZ:
	gq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gq {
		goto a0
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gr
	if gr != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	ad = d2
	bO = d3
ae:
	if J == 0 {
		goto af
	}
	gC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gC {
		goto af
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gD
	if gD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
af:
	if K == 0 {
		goto ag
	}
	gE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gE {
		goto ag
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gF
	if gF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	no = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if no <= d6 {
		goto cC
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gG {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gG + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d6 + 1
	np = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(np+d6<<2))) = ad
cE:
	nr = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ac = nr
	J = bO
	K = ad
	goto cv
cF:
	a1 = A
	a2 = B
	a3 = br
	a4 = k
	a5 = 147
	a6 = fC
	goto c
cg:
	eV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eV {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eV + 1
cG:
	dJ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < eW {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = eW + 1
cH:
	mi = m.Env.PyException_GetTraceback(m, aJ)
	a = m.M
	y = dJ
	aK = aJ
	z = mi
	goto ch
a1:
	fu = 145
	cr = 0
	if I == cr {
		bP = r
		bQ = fu
		bR = cr
		goto k
	}
	fv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fv {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = fv + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = A
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = I
	br = m.Env.PyObject_VectorcallMethod(m, mG, b+208, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = br
	fw = *(*int32)(unsafe.Add(a, uint32(I)))
	if fw < 1073741824 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
ah:
	if br == 0 {
		bP = r
		bQ = fu
		bR = cr
		goto k
	}
	if r == 0 {
		goto ai
	}
	fA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fA {
		goto ai
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fB
	if fB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	mH = m.G5
	if br == mH {
		goto cp
	}
	fC = 0
	mI = m.Env.PyDict_SetItem(m, l, br, B)
	a = m.M
	if fC <= mI {
		w = A
		x = B
		r = br
		goto cd
	}
	goto cF
cK:
	mE = m.Env.PyObject_GetAttr(m, j, fs)
	a = m.M
	I = mE
	goto a1
ci:
	mz = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mz
	mA = m.G1
	mB = m.G10
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = m.Env.PyErr_Format(m, mC, mA+35994, b+32)
	a = m.M
	bz = ab + 92
	goto i
cj:
	eZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	mj = m.G29
	if eZ == mj {
		goto cL
	}
	mk = m.G28
	if eZ != mk {
		goto cM
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if e0 != 2 {
		bJ = e0
		goto a2
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < e2 {
		e3 = e1
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = e2 + 1
	ml = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e3 = ml
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cq
	dK = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < e4 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = e4 + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dK
	bL = cq
a3:
	fa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fa {
		A = bL
		goto aj
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fb
	if fb != 0 {
		A = bL
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	A = bL
aj:
	if w == 0 {
		goto ak
	}
	fg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fg {
		goto ak
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fh
	if fh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fi
	B = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if x == fi {
		goto al
	}
	fj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fj {
		goto al
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fk
	if fk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
al:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fl
	if y == fl {
		goto am
	}
	fm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fm {
		goto am
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fn
	if fn != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	if aK == 0 {
		goto an
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fo {
		goto an
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fp
	if fp != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
an:
	if z == 0 {
		goto ao
	}
	fq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fq {
		goto ao
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fr
	if fr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	mw = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[201])))
	mx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if ft == 0 {
		goto cK
	}
	my = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, j, fs)
	a = m.M
	I = my
	goto a1
cP:
	bS = dN
	bT = ab + 92
	goto aR
cM:
	E = m.Env.PyObject_GetIter(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = E
	if E == 0 {
		goto v
	}
	fc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fc {
		goto a4
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fd
	if fd != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a4:
	mt = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(mt)+112))
	aj = m.T0[dM].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aj
	if aj != 0 {
		goto cQ
	}
	gQ = 0
	goto aT
cR:
	bK = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bK
	e8 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < e8 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = e8 + 1
cS:
	dL = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dL
	e9 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < e9 {
		bL = bK
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = e9 + 1
	bL = bK
	goto a3
a2:
	if bJ < 3 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	mm = m.G1
	mn = m.G17
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = m.Env.PyErr_Format(m, mo, mm+122329, b+96)
	a = m.M
	goto v
cL:
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if e5 == 2 {
		goto cR
	}
	bJ = e5
	goto a2
cT:
	if bJ < 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
	e6 = m.G1
	if bJ == 1 {
		goto cU
	}
	e7 = 27185
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e6 + e7
	mq = m.G17
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = m.Env.PyErr_Format(m, mr, e6+52540, b+112)
	a = m.M
	goto v
cU:
	e7 = 122704
	goto cV
cQ:
	dN = m.T0[dM].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dN
	if dN == 0 {
		gQ = 1
		goto aT
	}
	mu = m.T0[dM].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	mv = Fn10228(m, mu)
	a = m.M
	if mv < 0 {
		goto cP
	}
	fe = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fe {
		goto a5
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ff
	if ff != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	A = aj
	goto aj
cJ:
	dO = fw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dO
	if dO == 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	fy = dO
cX:
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fz
	if fz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto ah
cW:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fx {
		goto ah
	}
	fy = fx
	goto cX
x:
	ec = 0
	kk = ec
	kl = cC
	km = A
	kn = cD
	ko = ec
	kp = ec
	kq = k
	kr = cE
	ks = B
	kt = cF
	goto aL
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -1
	cs = m.Env.PyObject_GetIter(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cs
	fI = 149
	dR = 0
	mO = m.G5
	if cs == dR {
		cC = q
		cD = mO
		cE = fI
		cF = dR
		goto x
	}
	mP = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(mP)+112))
	mQ = m.G5
	if fJ == 0 {
		cC = q
		cD = mQ
		cE = fI
		cF = dR
		goto x
	}
	fK = cs
	dS = fJ
	goto cu
y:
	gK = 0
	ns = m.G5
	if aM == gK {
		gP = ns
		goto a6
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aM)))
	nt = m.G5
	if 1073741823 < gL {
		gP = nt
		goto a6
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gM
	gN = 149
	aN = 0
	gO = m.G5
	if gM != 0 {
		bW = aN
		a0 = q
		bX = bw
		bY = A
		bZ = gO
		b0 = aN
		b1 = aN
		b2 = k
		b3 = gN
		b4 = B
		b5 = aN
		b6 = bx
		b7 = by
		goto h
	}
	j7 = q
	j8 = bw
	j9 = A
	ka = gO
	kb = k
	kc = gN
	kd = aN
	ke = B
	kf = aM
	kg = aN
	kh = bx
	ki = aN
	kj = by
	goto aM
a7:
	gI = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < gI {
		bw = cx
		aM = cz
		bx = cA
		by = cB
		goto y
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = gJ
	if gJ != 0 {
		bw = cx
		aM = cz
		bx = cA
		by = cB
		goto y
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	bw = cx
	aM = cz
	bx = cA
	by = cB
	goto y
a8:
	if J == 0 {
		bw = d8
		aM = K
		bx = d9
		by = ea
		goto y
	}
	cx = d8
	cy = J
	cz = K
	cA = d9
	cB = ea
	goto a7
f:
	d8 = bu
	d9 = bv
	ea = 0
	goto a8
a9:
	gH = 0
	bu = gH
	bv = gH
	goto f
w:
	fR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fR {
		goto ba
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fS
	if fS != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ba:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fT
	if J == fT {
		goto ap
	}
	fU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fU {
		goto ap
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fV
	if fV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ap:
	if K == 0 {
		goto aq
	}
	fW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fW {
		goto aq
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fX
	if fX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aq:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+252))
	bt = m.Env.PyNumber_Add(m, cu, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bt
	mY = m.G5
	if bt != 0 {
		goto cY
	}
	cC = q
	cD = mY
	cE = 149
	cF = 0
	goto x
cw:
	dX = m.T0[dS].(func(*base.Module, int32) int32)(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dX
	if dX != 0 {
		s = dX
		goto cy
	}
	fQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fQ == 0 {
		goto w
	}
	mV = m.G18
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = Fn10225(m, fQ, mW)
	a = m.M
	if mX == 0 {
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
aV:
	*(*int32)(unsafe.Add(a, uint32(dV))) = fP + 1
	mU = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ct = dV
	dW = mU
	goto aW
cx:
	if fM <= bs {
		goto w
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ac+bs<<2+16)))
	fO = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < fO {
		ct = dU
		dW = bs
		goto aW
	}
	dV = dU
	fP = fO
	goto aV
cY:
	fY = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fY {
		goto bb
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = fZ
	if fZ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f0 {
		goto bc
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f1
	if f1 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bc:
	mZ = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[202])))
	m0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(m0)+72))
	if f3 == 0 {
		goto cZ
	}
	m1 = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, j, f2)
	a = m.M
	aL = m1
c0:
	m3 = m.G5
	if aL != 0 {
		goto c1
	}
	bP = m3
	bQ = 149
	bR = 0
	goto k
cZ:
	m2 = m.Env.PyObject_GetAttr(m, j, f2)
	a = m.M
	aL = m2
	goto c0
c1:
	f4 = 0
	m4 = m.Env.PyDict_SetItem(m, l, aL, bt)
	a = m.M
	m5 = m.G5
	if !(f4 <= m4) {
		cC = aL
		cD = m5
		cE = 149
		cF = f4
		goto x
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f5 {
		goto bd
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f6
	if f6 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bd:
	f7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	m6 = m.G5
	if 1073741823 < f7 {
		ga = m6
		goto c2
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = f8
	f9 = m.G5
	if f8 == 0 {
		hO = A
		hP = B
		hQ = f9
		hR = bt
		goto aQ
	}
	ga = f9
c2:
	e = A
	f = B
	g = ga
	h = k
	goto e
cA:
	F = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if F == 0 {
		goto a9
	}
	gs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gs {
		goto be
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gt
	if gt != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
be:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d4
	nh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(nh)+112))
	ak = m.T0[d5].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if ak == d4 {
		gu = d4
		goto c3
	}
	bN = m.T0[d5].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if bN != 0 {
		goto c4
	}
	gu = 1
c3:
	gv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gv {
		goto bf
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gw
	if gw != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bf:
	gx = 0
	ni = Fn10218(m)
	a = m.M
	if ni != 0 {
		bu = gx
		bv = ak
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gu
	gy = m.G1
	if ak != 0 {
		goto c5
	}
	gz = 27185
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gy + gz
	nj = m.G17
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = m.Env.PyErr_Format(m, nk, gy+52540, b+80)
	a = m.M
	bu = gx
	bv = ak
	goto f
aY:
	*(*int32)(unsafe.Add(a, uint32(d1))) = gn + 1
	d2 = d1
	d3 = gp
	goto aZ
c7:
	cw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	gl = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < gl {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = gl + 1
c8:
	d0 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	gm = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741824 <= gm {
		d2 = d0
		d3 = cw
		goto aZ
	}
	d1 = d0
	gn = gm
	gp = cw
	goto aY
aX:
	if bM < 3 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	na = m.G1
	nb = m.G17
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_Format(m, nc, na+122329, b+48)
	a = m.M
	gi = 0
	bu = gi
	bv = gi
	goto f
cz:
	gh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if gh == 2 {
		goto c7
	}
	bM = gh
	goto aX
c9:
	dZ = 0
	if !(dZ <= bM) {
		bu = 0
		bv = dZ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	gj = m.G1
	if bM == 1 {
		goto da
	}
	gk = 27185
db:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gj + gk
	ne = m.G17
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = m.Env.PyErr_Format(m, nf, gj+52540, b+64)
	a = m.M
	bu = 0
	bv = dZ
	goto f
da:
	gk = 122704
	goto db
c4:
	nm = m.T0[d5].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	nn = Fn10228(m, nm)
	a = m.M
	if nn < 0 {
		d8 = bN
		d9 = ak
		ea = F
		goto a8
	}
	gA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gA {
		ad = bN
		bO = ak
		goto ae
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gB
	if gB != 0 {
		ad = bN
		bO = ak
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	ad = bN
	bO = ak
	goto ae
c5:
	gz = 122704
	goto c6
cC:
	nq = m.Env.PyList_Append(m, q, ad)
	a = m.M
	if nq == 0 {
		goto cE
	}
	d7 = 0
	cx = d7
	cy = bO
	cz = ad
	cA = d7
	cB = d7
	goto a7
a6:
	eb = 0
	bW = eb
	a0 = q
	bX = bw
	bY = A
	bZ = gP
	b0 = eb
	b1 = eb
	b2 = k
	b3 = 149
	b4 = B
	b5 = gK
	b6 = bx
	b7 = by
	goto h
cn:
	gV = 122704
	goto co
u:
	hH = *(*int32)(unsafe.Add(a, uint32(al)))
	cJ = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = aK
	if cJ == 0 {
		goto ar
	}
	hI = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < hI {
		goto ar
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = hJ
	if hJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ar:
	if y == 0 {
		goto as
	}
	hK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hK {
		goto as
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hL
	if hL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	cK = 142
	bV = 0
	if z == bV {
		a1 = w
		a2 = x
		a3 = r
		a4 = k
		a5 = cK
		a6 = bV
		goto c
	}
	hM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hM {
		a1 = w
		a2 = x
		a3 = r
		a4 = k
		a5 = cK
		a6 = bV
		goto c
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hN
	if hN != 0 {
		a1 = w
		a2 = x
		a3 = r
		a4 = k
		a5 = cK
		a6 = bV
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	a1 = w
	a2 = x
	a3 = r
	a4 = k
	a5 = cK
	a6 = bV
	goto c
ck:
	nB = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+84))
	if -1 < nC {
		goto z
	}
	if -1 < g9 {
		goto z
	}
	nD = *(*int32)(unsafe.Add(a, uint32(aO)+84))
	if nD&1073741824 == 0 {
		goto z
	}
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if nE&64 == 0 {
		goto z
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aO)+172))
	if ee == 0 {
		goto dc
	}
	ha = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	if ha < 1 {
		goto u
	}
	ef = ee + 16
	hb = ha
dd:
	nF = *(*int32)(unsafe.Add(a, uint32(ef)))
	if nF == am {
		goto Z
	}
	hc = hb + -1
	if hc == 0 {
		goto u
	}
	ef = ef + 4
	hb = hc
	goto dd
z:
	nH = m.Env.PyErr_GivenExceptionMatches(m, aO, am)
	a = m.M
	eh = nH
	goto aN
dc:
	eg = aO
de:
	if eg == 0 {
		goto df
	}
	hd = *(*int32)(unsafe.Add(a, uint32(eg)+128))
	if hd != am {
		eg = hd
		goto de
	}
	goto Z
df:
	nG = m.G15
	eh = base.B2i32(am == nG)
	goto aN
cl:
	G = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hh {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = hh + 1
dg:
	H = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	if H == 0 {
		goto bg
	}
	hi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hi {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = hi + 1
bg:
	hj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hj {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = hj + 1
dh:
	hk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hk {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = hk + 1
di:
	hl = *(*int32)(unsafe.Add(a, uint32(al)))
	bU = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Z
	hm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hm {
		goto bh
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hn
	if hn != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	if H == 0 {
		ae = 0
		an = G
		af = bU
		goto j
	}
dj:
	ho = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ho {
		ae = H
		an = G
		af = bU
		goto j
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hp
	if hp != 0 {
		ae = H
		an = G
		af = bU
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ae = H
	an = G
	af = bU
	goto j
bh:
	if H != 0 {
		goto dj
	}
	ae = 0
	an = G
	af = bU
	goto j
cc:
	hT = 0
	c = m.Env.PyList_New(m, hT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c
	if c == 0 {
		cY = e
		cZ = f
		c0 = g
		c1 = h
		c2 = 153
		c3 = 0
		c4 = i
		c5 = hT
		goto D
	}
	hU = 0
	d = m.Env.PyList_New(m, hU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	if d == 0 {
		hV = 0
		O = hU
		P = e
		Q = f
		R = g
		S = h
		T = 154
		U = c
		V = hV
		W = i
		X = hV
		goto a
	}
	hW = 0
	aP = m.Env.PyList_New(m, hW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aP
	if aP == 0 {
		O = hW
		P = e
		Q = f
		R = g
		S = h
		T = 155
		U = c
		V = 0
		W = i
		X = d
		goto a
	}
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hX
	nJ = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[203])))
	nK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(nK)+72))
	if hZ == hX {
		goto dk
	}
	nL = m.T0[hZ].(func(*base.Module, int32, int32) int32)(m, j, hY)
	a = m.M
	ag = nL
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ag
	cL = 157
	h0 = 0
	if ag == h0 {
		goto bi
	}
	nN = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[204])))
	nO = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(nO)+72))
	if h2 == 0 {
		goto dm
	}
	nP = m.T0[h2].(func(*base.Module, int32, int32) int32)(m, ag, h1)
	a = m.M
	t = nP
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = t
	if t == 0 {
		goto bi
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < h3 {
		goto bj
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = h4
	if h4 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bj:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = h5
	nR = m.G5
	if t != nR {
		goto do
	}
	h6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h6 + 19817
	nS = m.G4
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = m.Env.PyErr_Format(m, nT, h6+122409, b)
	a = m.M
	O = h5
	P = e
	Q = f
	R = g
	S = h
	T = cL
	U = c
	V = 0
	W = i
	X = d
	goto a
dk:
	nM = m.Env.PyObject_GetAttr(m, j, hY)
	a = m.M
	ag = nM
	goto dl
bi:
	O = h0
	P = e
	Q = f
	R = g
	S = h
	T = cL
	U = c
	V = 0
	W = i
	X = d
	goto a
dm:
	nQ = m.Env.PyObject_GetAttr(m, ag, h1)
	a = m.M
	t = nQ
	goto dn
do:
	h7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	nV = m.G9
	nW = m.G1
	if h7 == nV {
		goto dp
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[205])))
	nX = m.G33
	if h7 != nX {
		goto dq
	}
dp:
	nY = m.Env.PyDict_Size(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = nY
	h9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h9 {
		ao = t
		bA = 1
		goto l
	}
	ia = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = h9 + ia
	ao = t
	bA = ia
l:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ao
	if ao != 0 {
		ap = ao
		ie = bA
		goto bk
	}
	cY = e
	cZ = f
	c0 = g
	c1 = h
	c2 = cL
	c3 = c
	c4 = i
	c5 = d
	goto D
bk:
	ig = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ig {
		goto bl
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ih
	if ih != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bl:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cM
	L = cM
	N = cM
bm:
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	n3 = Fn10216(m, ap, n2, b+240, b+252, b+244, ie)
	a = m.M
	switch n3 + 1 {
	case 0:
		ey = L
		ez = 157
		eA = N
		goto bn
	case 1:
		goto dr
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if N == 0 {
		goto at
	}
	ii = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ii {
		goto at
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ij
	if ij != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if L == 0 {
		goto au
	}
	ik = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ik {
		goto au
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = il
	if il != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	im = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < im {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = im + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = u
	n4 = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[202])))
	n5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	io = *(*int32)(unsafe.Add(a, uint32(n5)+72))
	if io == 0 {
		goto dt
	}
	n6 = m.T0[io].(func(*base.Module, int32, int32) int32)(m, j, in)
	a = m.M
	aS = n6
du:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aS
	if aS == 0 {
		goto A
	}
	ip = Fn10234(m, u, aS)
	a = m.M
	if ip < 0 {
		goto A
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iq {
		goto bo
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ir
	if ir != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bo:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = is
	if ip == is {
		goto dv
	}
	n8 = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[206])))
	n9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(n9)+72))
	if iu == 0 {
		goto dw
	}
	oa = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, j, it)
	a = m.M
	aT = oa
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aT
	if aT == 0 {
		goto A
	}
	iv = Fn10234(m, u, aT)
	a = m.M
	if iv < 0 {
		goto A
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iw {
		goto bp
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ix
	if ix != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	iy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iy {
		goto bq
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iz
	if iz != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bq:
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = iA
	if iv == iA {
		L = aR
		N = u
		goto bm
	}
	oc = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[207])))
	od = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(od)+72))
	if iC == 0 {
		goto dy
	}
	oe = m.T0[iC].(func(*base.Module, int32, int32) int32)(m, aR, iB)
	a = m.M
	aq = oe
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aq
	if aq != 0 {
		goto dA
	}
	j1 = 156
dB:
	cV = aR
	cW = j1
	cX = u
dC:
	j2 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < j2 {
		bH = cW
		aZ = cX
		goto av
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = j3
	if j3 != 0 {
		bH = cW
		aZ = cX
		goto av
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	bH = cW
	aZ = cX
av:
	j4 = 0
	if aZ == j4 {
		goto br
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < j5 {
		goto br
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = j6
	av = 0
	if j6 == av {
		j7 = ap
		j8 = av
		j9 = e
		ka = g
		kb = h
		kc = bH
		kd = c
		ke = f
		kf = aZ
		kg = i
		kh = av
		ki = d
		kj = av
		goto aM
	}
	bW = av
	a0 = ap
	bX = av
	bY = e
	bZ = g
	b0 = d
	b1 = c
	b2 = h
	b3 = bH
	b4 = f
	b5 = i
	b6 = av
	b7 = av
	goto h
bs:
	ap = aQ
	ie = 0
	goto bk
dq:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ei
	if h8 == ei {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = t
	aQ = m.Env.PyObject_VectorcallMethod(m, h8, b+208, int32(-2147483647), int32(0))
	a = m.M
	if aQ != 0 {
		goto dE
	}
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ej
	O = ej
	P = e
	Q = f
	R = g
	S = h
	T = cL
	U = c
	V = ej
	W = i
	X = d
	goto a
dD:
	n1 = m.Env.PyObject_GetIter(m, t)
	a = m.M
	ao = n1
	bA = ei
	goto l
dE:
	ib = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	nZ = m.G29
	if ib == nZ {
		goto bs
	}
	n0 = m.G28
	if ib == n0 {
		goto bs
	}
	ek = m.Env.PyObject_GetIter(m, aQ)
	a = m.M
	el = 0
	ic = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ic {
		ao = ek
		bA = el
		goto l
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = id
	if id != 0 {
		ao = ek
		bA = el
		goto l
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	ao = ek
	bA = el
	goto l
bn:
	if ey == 0 {
		bH = ez
		aZ = eA
		goto av
	}
	cV = ey
	cW = ez
	cX = eA
	goto dC
A:
	ey = aR
	ez = 158
	eA = u
	goto bn
dr:
	iH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iH {
		goto bt
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iI
	if iI != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bt:
	if L == 0 {
		goto aw
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iJ {
		goto aw
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iK
	if iK != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	if N == 0 {
		goto ax
	}
	iL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iL {
		goto ax
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iM
	if iM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ax:
	oj = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[203])))
	o = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ok = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(ok)+72))
	if iO == 0 {
		goto dF
	}
	ol = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, j, iN)
	a = m.M
	ah = ol
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ah
	iP = 160
	en = 0
	if ah == en {
		O = o
		P = e
		Q = f
		R = g
		S = h
		T = iP
		U = c
		V = en
		W = i
		X = d
		goto a
	}
	on = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[204])))
	oo = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(oo)+72))
	if iR == 0 {
		goto dH
	}
	op = m.T0[iR].(func(*base.Module, int32, int32) int32)(m, ah, iQ)
	a = m.M
	aU = op
dI:
	if aU == 0 {
		O = o
		P = e
		Q = f
		R = g
		S = h
		T = iP
		U = c
		V = en
		W = i
		X = d
		goto a
	}
	iS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iS {
		goto bu
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iT
	if iT != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bu:
	bB = m.Env.PySet_New(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bB
	if bB != 0 {
		goto dJ
	}
	cS = aU
	cT = 160
	cU = 0
ay:
	ku = o
	kv = cS
	kw = e
	kx = g
	ky = d
	kz = c
	kA = h
	kB = cT
	kC = f
	kD = i
	kE = cU
	goto aK
dt:
	n7 = m.Env.PyObject_GetAttr(m, j, in)
	a = m.M
	aS = n7
	goto du
m:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	L = aR
	N = u
	goto bm
dv:
	iF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iF {
		goto m
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iG
	if iG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto m
dw:
	ob = m.Env.PyObject_GetAttr(m, j, it)
	a = m.M
	aT = ob
	goto dx
dy:
	of = m.Env.PyObject_GetAttr(m, aR, iB)
	a = m.M
	aq = of
	goto dz
dA:
	og = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	em = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if !(og <= em) {
		*(*int32)(unsafe.Add(a, uint32(aP)+8)) = em + 1
		oh = *(*int32)(unsafe.Add(a, uint32(aP)+12))
		*(*int32)(unsafe.Add(a, uint32(oh+em<<2))) = aq
		goto m
	}
	oi = m.Env.PyList_Append(m, aP, aq)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iD {
		goto bv
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iE
	if iE != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bv:
	if oi == 0 {
		goto m
	}
	j1 = 155
	goto dB
dF:
	om = m.Env.PyObject_GetAttr(m, j, iN)
	a = m.M
	ah = om
	goto dG
dH:
	oq = m.Env.PyObject_GetAttr(m, ah, iQ)
	a = m.M
	aU = oq
	goto dI
dJ:
	iU = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iU {
		goto bw
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iV
	if iV != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bw:
	or = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[202])))
	os = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(os)+72))
	if iX == 0 {
		goto dK
	}
	ot = m.T0[iX].(func(*base.Module, int32, int32) int32)(m, j, iW)
	a = m.M
	ai = ot
dL:
	if ai != 0 {
		goto dM
	}
	O = o
	P = e
	Q = f
	R = g
	S = h
	T = 160
	U = c
	V = 0
	W = i
	X = d
	goto a
dK:
	ou = m.Env.PyObject_GetAttr(m, j, iW)
	a = m.M
	ai = ou
	goto dL
dM:
	ov = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[206])))
	ow = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(ow)+72))
	if iZ == 0 {
		goto dN
	}
	ox = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, j, iY)
	a = m.M
	aV = ox
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aV
	eo = 160
	ep = 0
	if aV == ep {
		cS = ai
		cT = eo
		cU = ep
		goto ay
	}
	i0 = 0
	ar = m.Env.PySet_New(m, i0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ar
	if ar == i0 {
		cS = ai
		cT = eo
		cU = ep
		goto ay
	}
	i1 = 0
	oz = m.Env.PySet_Add(m, ar, ai)
	a = m.M
	if oz < i1 {
		cS = ai
		cT = eo
		cU = i1
		goto ay
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i2 {
		goto bx
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = i3
	if i3 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bx:
	i4 = 0
	oA = m.Env.PySet_Add(m, ar, aV)
	a = m.M
	if oA < i4 {
		goto by
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < i5 {
		goto bz
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = i6
	if i6 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bz:
	v = m.Env.PyNumber_Subtract(m, bB, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = v
	if v == 0 {
		goto by
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < i7 {
		goto bA
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = i8
	if i8 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < i9 {
		goto bB
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ja
	if ja != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bB:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eq
	oB = m.G5
	if aa != oB {
		goto dP
	}
	jb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jb + 19817
	oC = m.G4
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = m.Env.PyErr_Format(m, oD, jb+122409, b+16)
	a = m.M
	O = o
	P = e
	Q = f
	R = g
	S = h
	T = 161
	U = c
	V = v
	W = i
	X = d
	goto a
dN:
	oy = m.Env.PyObject_GetAttr(m, j, iY)
	a = m.M
	aV = oy
	goto dO
by:
	ex = 0
	a7 = o
	a8 = i4
	a9 = ex
	ba = e
	bb = f
	bc = g
	bd = h
	be = 160
	bf = c
	bg = ex
	bh = i
	bi = d
	bj = ex
	goto d
dP:
	jc = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	oF = m.G9
	oG = m.G1
	if jc == oF {
		goto dQ
	}
	jd = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[205])))
	oH = m.G33
	if jc != oH {
		goto dR
	}
dQ:
	oI = m.Env.PyDict_Size(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = oI
	je = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < je {
		as = aa
		bC = 1
		goto n
	}
	jf = 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = je + jf
	as = aa
	bC = jf
n:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = as
	if as != 0 {
		bD = as
		jj = bC
		goto bC
	}
	O = o
	P = e
	Q = f
	R = g
	S = h
	T = 161
	U = c
	V = v
	W = i
	X = d
	goto a
bC:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bD
	C = cO
	D = cO
bD:
	jk = 0
	oM = *(*int32)(unsafe.Add(a, uint32(b)+240))
	oN = Fn10216(m, bD, oM, b+236, b+252, b+248, jj)
	a = m.M
	switch oN + 1 {
	case 0:
		b8 = o
		b9 = C
		bk = jk
		aw = b
		ca = D
		cb = e
		cc = f
		cd = g
		ce = h
		bI = l
		c6 = 161
		cf = c
		cg = v
		ch = i
		bl = jk
		ci = d
		bm = cO
		goto E
	case 1:
		goto dS
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if C == 0 {
		goto az
	}
	jl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jl {
		goto az
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jm
	if jm != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
az:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = jn
	bE = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if D == jn {
		goto aA
	}
	jo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jo {
		goto aA
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jp
	if jp != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aA:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cP
	jq = 162
	jr = m.Env.PySequence_Contains(m, v, p)
	a = m.M
	if jr < cP {
		at = cP
		au = jq
		goto b
	}
	if jr == 1 {
		goto bE
	}
	js = 0
	jt = m.Env.PySequence_Contains(m, o, p)
	a = m.M
	if js <= jt {
		goto dT
	}
	ju = 0
	b8 = o
	b9 = p
	bk = ju
	aw = b
	ca = bE
	cb = e
	cc = f
	cd = g
	ce = h
	bI = l
	c6 = jq
	cf = c
	cg = v
	ch = i
	bl = js
	ci = d
	bm = ju
	goto E
bF:
	bD = aW
	jj = 0
	goto bC
dR:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = er
	if jd == er {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aa
	aW = m.Env.PyObject_VectorcallMethod(m, jd, b+208, int32(-2147483647), int32(0))
	a = m.M
	if aW != 0 {
		goto dV
	}
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cN
	a7 = o
	a8 = cN
	a9 = cN
	ba = e
	bb = f
	bc = g
	bd = h
	be = 161
	bf = c
	bg = v
	bh = i
	bi = d
	bj = cN
	goto d
dU:
	oL = m.Env.PyObject_GetIter(m, aa)
	a = m.M
	as = oL
	bC = er
	goto n
dV:
	jg = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	oJ = m.G29
	if jg == oJ {
		goto bF
	}
	oK = m.G28
	if jg == oK {
		goto bF
	}
	es = m.Env.PyObject_GetIter(m, aW)
	a = m.M
	et = 0
	jh = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jh {
		as = es
		bC = et
		goto n
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ji
	if ji != 0 {
		as = es
		bC = et
		goto n
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	as = es
	bC = et
	goto n
b:
	kQ = o
	kR = p
	kS = at
	kT = b
	kU = bE
	kV = e
	kW = f
	kX = g
	kY = h
	kZ = l
	k0 = au
	k1 = c
	k2 = v
	k3 = i
	k4 = d
	k5 = 0
	goto bX
dW:
	at = j0
	au = 167
	goto b
aB:
	ew = 0
	jX = m.Env.PyDict_Contains(m, l, p)
	a = m.M
	if ew <= jX {
		goto dX
	}
	at = ew
	au = 165
	goto b
dS:
	jE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jE {
		goto bG
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jF
	if jF != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bG:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jG
	oV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if oV == jG {
		goto dY
	}
	oW = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[206])))
	oX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if jI == 0 {
		goto dZ
	}
	oY = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, j, jH)
	a = m.M
	aY = oY
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aY
	jJ = 172
	if aY == 0 {
		ev = jJ
		goto aC
	}
	jK = 0
	o0 = m.Env.PyDict_SetItem(m, l, aY, i)
	a = m.M
	if o0 < jK {
		a7 = o
		a8 = C
		a9 = D
		ba = e
		bb = f
		bc = g
		bd = h
		be = jJ
		bf = c
		bg = v
		bh = i
		bi = d
		bj = jK
		goto d
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jL {
		goto bH
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jM
	if jM != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
dY:
	o1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o1 == 0 {
		goto d1
	}
	o2 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[208])))
	bF = Fn10127(m, o3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bF
	jN = 174
	if bF == 0 {
		ev = jN
		goto aC
	}
	jO = 0
	o4 = m.Env.PyDict_SetItem(m, l, bF, c)
	a = m.M
	if o4 < jO {
		a7 = o
		a8 = C
		a9 = D
		ba = e
		bb = f
		bc = g
		bd = h
		be = jN
		bf = c
		bg = v
		bh = i
		bi = d
		bj = jO
		goto d
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jP {
		goto bI
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jQ
	if jQ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
d1:
	o5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o5 == 0 {
		goto d2
	}
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[209])))
	bG = Fn10127(m, o7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bG
	jR = 176
	if bG == 0 {
		ev = jR
		goto aC
	}
	jS = 0
	o8 = m.Env.PyDict_SetItem(m, l, bG, d)
	a = m.M
	if o8 < jS {
		a7 = o
		a8 = C
		a9 = D
		ba = e
		bb = f
		bc = g
		bd = h
		be = jR
		bf = c
		bg = v
		bh = i
		bi = d
		bj = jS
		goto d
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jT {
		goto bJ
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = jU
	if jU != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
d2:
	jV = *(*int32)(unsafe.Add(a, uint32(l)))
	if jV <= 1073741823 {
		goto d3
	}
	ax = o
	ay = C
	az = l
	Y = b
	aA = D
	aB = e
	aC = f
	aD = g
	aE = h
	aF = c
	aG = v
	aH = i
	aI = d
	goto s
d4:
	jD = 0
	oU = m.Env.PyDict_SetItem(m, i, p, bE)
	a = m.M
	if jD <= oU {
		C = p
		D = bE
		goto bD
	}
	at = jD
	au = 169
	goto b
bE:
	oO = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[210])))
	oP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(oP)+72))
	if jw == 0 {
		goto d5
	}
	oQ = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, j, jv)
	a = m.M
	aX = oQ
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aX
	jx = 163
	if aX == 0 {
		at = cP
		au = jx
		goto b
	}
	eu = 0
	jy = m.Env.PySequence_Contains(m, aX, p)
	a = m.M
	if jy < eu {
		at = eu
		au = jx
		goto b
	}
	jz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jz {
		goto bK
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jA
	if jA != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	if jy != 1 {
		goto aB
	}
	jB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jB <= cQ {
		goto bL
	}
	if cQ <= jB>>1 {
		goto bL
	}
	jC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jC {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = jC + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cQ + 1
	oS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(oS+cQ<<2))) = p
	goto aB
dT:
	if jt != 1 {
		goto d4
	}
	goto bE
d5:
	oR = m.Env.PyObject_GetAttr(m, j, jv)
	a = m.M
	aX = oR
	goto d6
bL:
	oT = m.Env.PyList_Append(m, c, p)
	a = m.M
	if oT != -1 {
		goto aB
	}
	at = eu
	au = 164
	goto b
aC:
	a7 = o
	a8 = C
	a9 = D
	ba = e
	bb = f
	bc = g
	bd = h
	be = ev
	bf = c
	bg = v
	bh = i
	bi = d
	bj = 0
	goto d
dZ:
	oZ = m.Env.PyObject_GetAttr(m, j, jH)
	a = m.M
	aY = oZ
	goto d0
d3:
	jW = jV + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = jW
	da = o
	db = C
	dc = l
	dd = b
	de = D
	df = e
	dg = f
	dh = g
	di = h
	eD = l
	dj = c
	eE = jW
	dk = v
	dl = i
	dm = d
	goto aH
dX:
	if jX != 1 {
		goto bM
	}
	jY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jY <= cR {
		goto bN
	}
	if cR <= jY>>1 {
		goto bN
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jZ {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = jZ + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cR + 1
	o9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(o9+cR<<2))) = p
bM:
	j0 = 0
	pb = m.Env.PyDict_SetItem(m, l, p, bE)
	a = m.M
	if j0 <= pb {
		C = p
		D = bE
		goto bD
	}
	goto dW
bN:
	pa = m.Env.PyList_Append(m, d, p)
	a = m.M
	if pa != -1 {
		goto bM
	}
	at = ew
	au = 166
	goto b
br:
	kk = j4
	kl = ap
	km = e
	kn = g
	ko = d
	kp = c
	kq = h
	kr = bH
	ks = f
	kt = i
	goto aL
bY:
	pc = *(*int32)(unsafe.Add(a, uint32(bI)))
	da = b8
	db = b9
	dc = 0
	dd = aw
	de = ca
	df = cb
	dg = cc
	dh = cd
	di = ce
	eD = bI
	dj = cf
	eE = pc
	dk = cg
	dl = ch
	dm = ci
	goto aH
}
func Fn10409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, jt, b, i, ju, ds, jv, dt, jw, jx, W, jy, du, jz, dv, jA int32
	var jB, A, dw, dx, jC, jD, jE, jF, dy, dz, dA, dB, dC, cE, dD, jG int32
	var cF, jH, bm, dE, dF, jI, jJ, jK, dG, cG, v, dH, dI, jL, cH, jM int32
	var bn, dJ, dK, jN, jO, jP, dL, cI, aI, jQ, dM, jR, dN, jS, jT, n int32
	var aJ, dO, dP, dQ, jU, dR, jV, jW, jX, dS, jY, jZ, dT, j0, j1, dU int32
	var dV, cJ, ad, dW, dX, dY, j2, j3, cK, cL, dZ, d0, j4, ae, a3, bQ int32
	var cM, d1, d2, bR, af, ag, j5, j6, ah, d3, d4, cN, d5, d6, d7, d8 int32
	var j7, j8, a4, d9, ea, eb, j9, ec, ed, cO, ee, ef, bS, bT, eg, eh int32
	var aK, bo, ei, ej, F, G, H, aL, aM, ka, ek, kb, el, kc, kd, bp int32
	var em, en, o, eo, ke, ep, kf, eq, kg, kh, X, er, es, ki, et, kj int32
	var eu, kk, kl, aN, ev, ew, ex, km, kn, e, ey, ez, eA, eB, eC, ko int32
	var kp, kq, kr, eD, eE, eF, ks, kt, ku, kv, kw, kx, ky, eG, eH, eI int32
	var eJ, eK, eL, kz, eM, bU, kA, kB, kC, kD, kE, kF, eN, kG, kH, kI int32
	var kJ, kK, kL, kM, kN, kO, eO, eP, j, eQ, kP, eR, kQ, eS, kR, kS int32
	var p, cP, cQ, kT, eT, kU, kV, kW, eU, kX, kY, eV, kZ, k0, eW, eX int32
	var cR, ai, cS, eY, eZ, k1, k2, cT, cU, e0, e1, k3, aj, a5, w, cV int32
	var e2, e3, ak, aO, aP, aQ, g, aR, aS, I, al, am, B, C, k4, k5 int32
	var c, e4, e5, k6, e6, k7, e7, e8, k8, e9, k9, fa, la, lb, Y, a6 int32
	var lc, ld, fb, le, fc, lf, lg, Z, lh, fd, fe, ff, li, lj, fg, lk int32
	var ll, lm, D, ln, fh, fi, fj, lo, lp, fk, fl, fm, fn, cW, lq, lr int32
	var fo, ls, lt, bV, cX, bW, fp, bX, bq, aa, aT, an, lu, lv, fq, lw int32
	var cY, fr, cZ, fs, c0, ft, bY, c1, fu, lx, ly, lz, lA, fv, lB, fw int32
	var fx, aU, fy, fz, fA, fB, lC, a7, lD, lE, fC, a8, fD, fE, lF, lG int32
	var fF, lH, fG, lI, lJ, c2, fH, fI, fJ, fK, fL, d, h, fM, lK, lL int32
	var l, fN, fO, fP, fQ, lM, lN, fR, fS, bZ, fT, lO, fU, c3, fV, fW int32
	var br, lP, lQ, lR, lS, fX, fY, lT, lU, lV, bs, fZ, c4, f0, bt, f1 int32
	var x, f2, f3, c5, lW, c6, a9, f4, f5, f6, f7, lX, f8, f9, lY, lZ int32
	var l2, l3, l4, ga, gb, gc, gd, ge, gf, gg, gh, bu, k, gi, gj, gk int32
	var gl, r, gm, gn, l5, l6, l7, l8, gp, gq, gr, gs, gt, gu, l9, gv int32
	var ma, mb, s, gw, gx, mc, gy, gz, md, me, mf, mg, gA, mh, bv, mi int32
	var c7, aV, mj, gB, c8, gC, c9, gD, mk, aW, t, y, ml, gE, mm, gF int32
	var mn, mo, q, gG, mp, gH, mq, gI, mr, ms, ba, mt, mu, bb, gJ, gK int32
	var gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, b0, gZ int32
	var g0, g1, g2, g3, b1, g4, g5, g6, b2, g7, g8, g9, ha, mv, b3, aX int32
	var ao, mw, hb, mx, my, mz, mA, mB, da, hc, db, hd, mC, he, dc, hf int32
	var mD, mE, dd, hg, z, hh, mF, mG, mH, mI, hi, hj, hk, mJ, hl, mK int32
	var hm, mL, mM, aY, hn, mN, ho, hp, hq, hr, bc, de, mO, mP, E, hs int32
	var mQ, mR, mS, ht, df, mT, hu, mU, mV, mW, mX, mY, mZ, m0, m1, m2 int32
	var m3, m4, b4, ab, hv, m5, m6, m7, hw, bw, hx, hy, m8, m9, dg, dh int32
	var hz, hA, hB, hC, bx, hD, di, hE, bd, hF, hG, hH, hI, dj, hJ, hK int32
	var hL, b5, b6, b7, b8, b9, ca, cb, ap, na, hM, hN, nb, nc, nd, ne int32
	var nf, ng, be, aq, ar, hO, cc, hP, hQ, hR, hS, hT, hU, cd, hV, hW int32
	var hX, hY, hZ, ce, h0, h1, h2, cf, h3, h4, h5, h6, h7, h8, h9, ia int32
	var ib, ic, f, nh, ni, id, ie, nj, dk, nk, by, ig, ih, nl, nm, nn int32
	var dl, no, ii, np, ij, nq, nr, cg, ik, ns, dm, il, im, in, as, io int32
	var nt, nu, bf, ip, iq, ch, nv, nw, ci, cj, ir, is, it, iu, iv, bz int32
	var bg, iw, bh, ix, iy, iz, iA, iB, iC, iD, nx, iE, ny, iF, nz, nA int32
	var aZ, nB, iG, iH, iI, iJ, iK, at, au, a0, a1, iL, iM, iN, iO, nC int32
	var nD, iP, nE, iQ, nF, nG, a2, iR, nH, nI, nJ, iS, nK, iT, iU, iV int32
	var ck, cl, cm, cn, bA, bB, bC, dn, do, bi, bj, bk, iW, iX, iY, bD int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, iZ, i0, i1, i2 int32
	var bE, bF, dp, av, aw, ax, ay, az, co, ac, bG, bl, cp, bH, bI, bJ int32
	var bK, bL, bM, bN, cq, i3, i4, cr, i5, i6, cs, i7, i8, ct, i9, ja int32
	var jb, nL, cu, cv, dq, cw, cx, dr, cy, cz, cA, cB, cC, cD, jc, bO int32
	var aA, aB, aC, bP, aD, aE, aF, aG, aH, jd, je, jf, jg, jh, ji, jj int32
	var jk, jl, jm, jn, jo, jp, jq, jr, js int32
	_, _, _, _, _, _, _ = jX, kO, kW, lS, lV, l2, mS
	u = 0
	jt = m.G0
	b = jt - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto bw
	}
	bE = u
	bF = 170
p:
	dp = 0
	av = bE
	aw = bF
	ax = dp
	ay = dp
	az = dp
d:
	co = 0
	ac = b
	bG = av
	bl = i
	cp = aw
	bH = co
	bI = ax
	bJ = ay
	bK = az
	bL = co
	bM = co
	bN = co
A:
	cq = *(*int32)(unsafe.Add(a, uint32(ac)+172))
	if cq == 0 {
		goto B
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < i3 {
		goto B
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = i4
	if i4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
B:
	cr = *(*int32)(unsafe.Add(a, uint32(ac)+160))
	if cr == 0 {
		goto C
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < i5 {
		goto C
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = i6
	if i6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
C:
	cs = *(*int32)(unsafe.Add(a, uint32(ac)+156))
	if cs == 0 {
		goto D
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < i7 {
		goto D
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = i8
	if i8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
D:
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+152))
	if ct == 0 {
		goto E
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < i9 {
		goto E
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ja
	if ja != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
E:
	jb = m.G1
	Fn10279(m, jb+101542, cp, jb+1946)
	a = m.M
	if bl != 0 {
		goto bx
	}
	bO = ac
	aA = bG
	aB = bH
	aC = bI
	bP = 0
	aD = bJ
	aE = bK
	aF = bL
	aG = bM
	aH = bN
q:
	if aA == 0 {
		goto F
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jd {
		goto F
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = je
	if je != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
F:
	if aD == 0 {
		goto G
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jf {
		goto G
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jg
	if jg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
G:
	if aC == 0 {
		goto H
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jh {
		goto H
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ji
	if ji != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
H:
	if aE == 0 {
		goto I
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jj {
		goto I
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jk
	if jk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
I:
	if aB == 0 {
		goto J
	}
	jl = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jl {
		goto J
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jm
	if jm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	if aF == 0 {
		goto K
	}
	jn = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jn {
		goto K
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jo
	if jo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
K:
	if aG == 0 {
		goto L
	}
	jp = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jp {
		goto L
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jq
	if jq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
L:
	if aH == 0 {
		goto M
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jr {
		goto M
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = js
	if js != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
M:
	m.G0 = bO + 176
	return bP
ak:
	if 1073741823 < dr {
		bO = cu
		aA = cv
		aB = cw
		aC = cx
		bP = cy
		aD = cz
		aE = cA
		aF = cB
		aG = cC
		aH = cD
		goto q
	}
	jc = dr + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = jc
	if jc != 0 {
		bO = cu
		aA = cv
		aB = cw
		aC = cx
		bP = cy
		aD = cz
		aE = cA
		aF = cB
		aG = cC
		aH = cD
		goto q
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	bO = cu
	aA = cv
	aB = cw
	aC = cx
	bP = cy
	aD = cz
	aE = cA
	aF = cB
	aG = cC
	aH = cD
	goto q
bw:
	ju = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[211])))
	jv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if dt == 0 {
		goto by
	}
	jw = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, l1, ds)
	a = m.M
	W = jw
bz:
	if W == 0 {
		i2 = u
		goto al
	}
	jy = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[212])))
	jz = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(jz)+72))
	if dv == 0 {
		goto bA
	}
	jA = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, W, du)
	a = m.M
	A = jA
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = A
	if A != 0 {
		goto bC
	}
	F = 0
	G = 172
	H = W
a:
	aL = 0
	J = b
	K = F
	L = i
	N = G
	O = aL
	P = aL
	Q = H
	R = aL
	S = aL
	T = aL
	U = aL
	V = aL
e:
	iZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iZ {
		ac = J
		bG = K
		bl = L
		cp = N
		bH = O
		bI = P
		bJ = R
		bK = S
		bL = T
		bM = U
		bN = V
		goto A
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = i0
	if i0 != 0 {
		ac = J
		bG = K
		bl = L
		cp = N
		bH = O
		bI = P
		bJ = R
		bK = S
		bL = T
		bM = U
		bN = V
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ac = J
	bG = K
	bl = L
	cp = N
	bH = O
	bI = P
	bJ = R
	bK = S
	bL = T
	bM = U
	bN = V
	goto A
by:
	jx = m.Env.PyObject_GetAttr(m, l1, ds)
	a = m.M
	W = jx
	goto bz
al:
	bE = i2
	bF = 172
	goto p
bA:
	jB = m.Env.PyObject_GetAttr(m, W, du)
	a = m.M
	A = jB
	goto bB
am:
	bE = 0
	bF = 173
	goto p
an:
	i1 = 0
	av = o
	aw = er
	ax = i1
	ay = es
	az = i1
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l0
	eo = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eo {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eo + 1
bD:
	ke = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[211])))
	kf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if eq == 0 {
		goto bE
	}
	kg = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, l1, ep)
	a = m.M
	X = kg
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	er = 177
	es = 0
	if X == es {
		goto an
	}
	ki = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[212])))
	kj = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if eu == 0 {
		goto bG
	}
	kk = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, X, et)
	a = m.M
	aN = kk
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aN
	if aN == 0 {
		goto an
	}
	ev = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ev {
		goto ao
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ew
	if ew != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ao:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	e = m.Env.PyObject_VectorcallMethod(m, kn, b+140, int32(-2147483646), ex)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ey {
		goto ap
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ez
	if ez != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eA {
		goto aq
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eB
	if eB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aq:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eC
	if e != 0 {
		goto bI
	}
	eJ = er
	eK = 0
bJ:
	av = o
	aw = eJ
	ax = 0
	ay = eK
	az = eC
	goto d
ar:
	ka = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[214])))
	kb = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	el = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if el == 0 {
		goto bK
	}
	kc = m.T0[el].(func(*base.Module, int32, int32) int32)(m, aM, ek)
	a = m.M
	bp = kc
bL:
	if bp == 0 {
		goto am
	}
	em = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < em {
		o = bp
		goto r
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = en
	if en != 0 {
		o = bp
		goto r
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	o = bp
	goto r
bC:
	dw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dw {
		goto as
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dx
	if dx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
as:
	jC = m.G22
	if A == jC {
		goto at
	}
	jD = m.G21
	if A == jD {
		goto at
	}
	jE = m.G5
	if A != jE {
		goto bM
	}
at:
	jF = m.G22
	dA = base.B2i32(A == jF)
bN:
	dB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dB {
		goto au
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dC
	if dC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
au:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cE
	if dA == cE {
		goto bO
	}
	dD = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[215])))
	cF = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[216])))
	jH = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, jG, cF, jH)
	a = m.M
	if bm == 0 {
		goto bP
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dE {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dE + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bm
	aM = bm
	goto ar
bM:
	dy = 0
	dz = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if dz < dy {
		i2 = dy
		goto al
	}
	dA = dz
	goto bN
bO:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v != 0 {
		goto bR
	}
	bE = cE
	bF = 175
	goto p
bP:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto av
	}
	jI = m.G13
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_GivenExceptionMatches(m, dF, jJ)
	a = m.M
	if jK != 0 {
		goto bS
	}
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dG
	bE = dG
	bF = 173
	goto p
av:
	cG = Fn10282(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cG
	if cG != 0 {
		aM = cG
		goto ar
	}
	goto am
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bR:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dH
	dI = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[215])))
	cH = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[216])))
	jM = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, jL, cH, jM)
	a = m.M
	if bn == dH {
		goto bT
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dJ {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dJ + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bn
	aI = bn
bV:
	jQ = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[214])))
	jR = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if dN == 0 {
		goto bW
	}
	jS = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, aI, dM)
	a = m.M
	n = jS
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = n
	aJ = 175
	if n == 0 {
		goto aw
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dO {
		goto ax
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dP
	if dP != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ax:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dQ
	jU = m.G5
	if n != jU {
		goto bY
	}
	dR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dR + 19817
	jV = m.G4
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = m.Env.PyErr_Format(m, jW, dR+122409, b)
	a = m.M
	F = dQ
	G = aJ
	H = v
	goto a
bT:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto ay
	}
	jN = m.G13
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_GivenExceptionMatches(m, dK, jO)
	a = m.M
	if jP != 0 {
		goto bZ
	}
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dL
	F = dL
	G = 175
	H = v
	goto a
ay:
	cI = Fn10282(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cI
	if cI != 0 {
		aI = cI
		goto bV
	}
	F = 0
	G = 175
	H = v
	goto a
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bW:
	jT = m.Env.PyObject_GetAttr(m, aI, dM)
	a = m.M
	n = jT
	goto bX
aw:
	F = 0
	G = aJ
	H = v
	goto a
bY:
	dS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jY = m.G9
	jZ = m.G1
	if dS == jY {
		goto b0
	}
	dT = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[217])))
	j0 = m.G33
	if dS != j0 {
		goto b1
	}
b0:
	j1 = m.Env.PyDict_Size(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j1
	dU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dU {
		ae = n
		a3 = 1
		goto i
	}
	dV = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dU + dV
	ae = n
	a3 = dV
i:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ae
	if ae == 0 {
		goto aw
	}
	bQ = ae
	cM = a3
az:
	d1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d1 {
		goto aA
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d2
	if d2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bQ
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bR
	af = bR
	ag = bR
b2:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	j6 = Fn10410(m, bQ, j5, b+168, b+160, b+156, cM)
	a = m.M
	switch j6 + 1 {
	case 0:
		goto b3
	case 1:
		goto b4
	default:
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ag == 0 {
		goto N
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d3 {
		goto N
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d4
	if d4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
N:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if af == 0 {
		goto O
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < d5 {
		goto O
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = d6
	if d6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
O:
	d7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d7 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = d7 + 1
b5:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d8
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	a4 = m.Env.PyObject_VectorcallMethod(m, j8, b+140, int32(-2147483647), d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a4
	d9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d9 {
		goto aB
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ea
	if ea != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aB:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eb
	if a4 == eb {
		goto aC
	}
	j9 = m.Env.PyDict_SetItem(m, v, a4, cN)
	a = m.M
	if j9 != 0 {
		goto aC
	}
	ec = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ec {
		goto aD
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ed
	if ed != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	af = cN
	ag = ah
	goto b2
b1:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cJ
	if dT == cJ {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	ad = m.Env.PyObject_VectorcallMethod(m, dT, b+140, int32(-2147483647), int32(0))
	a = m.M
	if ad != 0 {
		goto b7
	}
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dW
	F = dW
	G = aJ
	H = v
	goto a
b6:
	j4 = m.Env.PyObject_GetIter(m, n)
	a = m.M
	ae = j4
	a3 = cJ
	goto i
b7:
	dX = 0
	dY = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	j2 = m.G29
	if dY == j2 {
		bQ = ad
		cM = dX
		goto az
	}
	j3 = m.G28
	if dY == j3 {
		bQ = ad
		cM = dX
		goto az
	}
	cK = m.Env.PyObject_GetIter(m, ad)
	a = m.M
	cL = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dZ {
		ae = cK
		a3 = cL
		goto i
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d0
	if d0 != 0 {
		ae = cK
		a3 = cL
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ae = cK
	a3 = cL
	goto i
s:
	bo = 0
	if aK == bo {
		F = bo
		G = aJ
		H = v
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ei {
		F = bo
		G = aJ
		H = v
		goto a
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ej
	if ej != 0 {
		F = bo
		G = aJ
		H = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	F = bo
	G = aJ
	H = v
	goto a
aE:
	eg = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eg {
		aK = bS
		goto s
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = eh
	if eh != 0 {
		aK = bS
		goto s
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	aK = bS
	goto s
aC:
	bS = cN
	bT = ah
	goto aE
b3:
	if ag == 0 {
		aK = af
		goto s
	}
	bS = af
	bT = ag
	goto aE
b4:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ee = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ee {
		goto aF
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = ef
	if ef != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aF:
	Fn10253(m, ag)
	a = m.M
	Fn10253(m, af)
	a = m.M
	o = v
	goto r
bK:
	kd = m.Env.PyObject_GetAttr(m, aM, ek)
	a = m.M
	bp = kd
	goto bL
bE:
	kh = m.Env.PyObject_GetAttr(m, l1, ep)
	a = m.M
	X = kh
	goto bF
bG:
	kl = m.Env.PyObject_GetAttr(m, X, et)
	a = m.M
	aN = kl
	goto bH
aG:
	bD = 0
	J = b
	K = iW
	L = i
	N = iX
	O = bD
	P = iY
	Q = bU
	R = e
	S = bD
	T = bD
	U = bD
	V = bD
	goto e
aH:
	iW = o
	iX = 179
	iY = eN
	goto aG
aI:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eQ
	kP = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[219])))
	kQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if eS == eQ {
		goto b8
	}
	kR = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, l1, eR)
	a = m.M
	p = kR
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = p
	cP = 181
	cQ = 0
	if p == cQ {
		goto aJ
	}
	kT = m.G5
	if p != kT {
		goto ca
	}
	eT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eT + 22721
	kU = m.G4
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_Format(m, kV, eT+122409, b+16)
	a = m.M
	av = j
	aw = cP
	ax = cQ
	ay = e
	az = 0
	goto d
aK:
	kA = m.G5
	if o != kA {
		goto cb
	}
	kB = m.G1
	kC = m.G10
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	m.Env.PyErr_SetString(m, kD, kB+61584)
	a = m.M
	kE = m.G5
	iW = kE
	iX = 179
	iY = 0
	goto aG
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eL
	kz = m.G9
	eM = Fn10267(m, kz, b+144, -2147483647)
	a = m.M
	if eM != 0 {
		bU = eM
		goto aK
	}
	av = o
	aw = 179
	ax = eL
	ay = e
	az = 0
	goto d
bI:
	ko = m.G22
	if e == ko {
		goto aL
	}
	kp = m.G21
	if e == kp {
		goto aL
	}
	kq = m.G5
	if e != kq {
		goto cd
	}
aL:
	kr = m.G22
	eF = base.B2i32(e == kr)
ce:
	if eF != 0 {
		goto cf
	}
	j = o
	goto aI
cd:
	eD = 0
	eE = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if eD <= eE {
		eF = eE
		goto ce
	}
	av = o
	aw = 178
	ax = eD
	ay = e
	az = 0
	goto d
cf:
	ks = m.G5
	if e != ks {
		goto cg
	}
	kt = m.G1
	ku = m.G10
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	m.Env.PyErr_SetString(m, kv, kt+61584)
	a = m.M
	kw = m.G5
	eH = 179
	eI = kw
ch:
	eJ = eH
	eK = eI
	goto bJ
cg:
	kx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ky = m.G9
	if kx != ky {
		goto cc
	}
	eG = m.Env.PyDict_Copy(m, e)
	a = m.M
	if eG != 0 {
		bU = eG
		goto aK
	}
	eH = 179
	eI = e
	goto ch
cb:
	kF = m.Env.PyDict_Update(m, bU, o)
	a = m.M
	if -1 < kF {
		goto ci
	}
	eN = 0
	kG = m.G4
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = m.Env.PyErr_ExceptionMatches(m, kH)
	a = m.M
	if kI == eN {
		goto aH
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kK
	kL = m.G1
	kM = m.G10
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_Format(m, kN, kL+54983, b+96)
	a = m.M
	goto aH
ci:
	eO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eO {
		goto aM
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eP
	if eP != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aM:
	j = bU
	goto aI
b8:
	kS = m.Env.PyObject_GetAttr(m, l1, eR)
	a = m.M
	p = kS
	goto b9
aJ:
	av = j
	aw = cP
	ax = cQ
	ay = e
	az = 0
	goto d
ca:
	eU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	kX = m.G9
	kY = m.G1
	if eU == kX {
		goto cj
	}
	eV = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[220])))
	kZ = m.G33
	if eU != kZ {
		goto ck
	}
cj:
	k0 = m.Env.PyDict_Size(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k0
	eW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eW {
		aj = p
		a5 = 1
		goto j
	}
	eX = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = eW + eX
	aj = p
	a5 = eX
j:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aj
	if aj == 0 {
		goto aJ
	}
	w = aj
	cV = a5
aN:
	e2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e2 {
		goto aO
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e3
	if e3 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aO:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ak
	aO = ak
	aP = ak
	aQ = ak
	g = ak
	aR = ak
	aS = ak
h:
	I = aP
	al = aS
	am = aQ
	B = aO
	C = aR
cl:
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	k5 = Fn10410(m, w, k4, b+164, 0, b+172, cV)
	a = m.M
	switch k5 + 1 {
	case 0:
		J = b
		K = j
		L = i
		N = 181
		O = I
		P = al
		Q = w
		R = e
		S = am
		T = B
		U = C
		V = g
		goto e
	case 1:
		goto cm
	default:
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if al == 0 {
		goto P
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e4 {
		goto P
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e5
	if e5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	k6 = m.G5
	e6 = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < e6 {
		goto cn
	}
	k7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k7))) = e6 + 1
cn:
	if am == 0 {
		goto Q
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e7 {
		goto Q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e8
	if e8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	k8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[221])))
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(k9)+72))
	if fa == 0 {
		goto co
	}
	la = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, c, e9)
	a = m.M
	Y = la
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Y
	a6 = 183
	lc = m.G5
	if Y == 0 {
		bi = a6
		bj = I
		bk = lc
		goto k
	}
	ld = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[222])))
	le = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if fc == 0 {
		goto cq
	}
	lf = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, Y, fb)
	a = m.M
	Z = lf
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Z
	lh = m.G5
	if Z == 0 {
		bi = a6
		bj = I
		bk = lh
		goto k
	}
	fd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fd {
		goto aP
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fe
	if fe != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aP:
	ff = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	li = m.G9
	lj = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[223])))
	if ff == li {
		goto cs
	}
	lk = m.G33
	if ff != lk {
		goto ct
	}
cs:
	ll = Fn10411(m, Z, fg)
	a = m.M
	D = ll
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = D
	ln = m.G5
	if D == 0 {
		bi = a6
		bj = I
		bk = ln
		goto k
	}
	fh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fh {
		goto aQ
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fi
	if fi != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aQ:
	fj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lo = m.G28
	if fj == lo {
		goto cv
	}
	lp = m.G29
	if fj != lp {
		goto cw
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = D
	fk = 0
	fl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fl {
		bX = fk
		bq = fk
		goto R
	}
	fm = fl + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = fm
	fn = 0
	bV = fn
	cX = fm
	bW = fn
cx:
	if 1073741823 < cX {
		bX = bV
		bq = bW
		goto R
	}
	fp = cX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fp
	if fp != 0 {
		bX = bV
		bq = bW
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	bX = bV
	bq = bW
R:
	aa = I
	aT = bX
cy:
	an = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bq != 0 {
		goto cz
	}
	lu = *(*int32)(unsafe.Add(a, uint32(an)+4))
	lv = m.G28
	fq = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if lu != lv {
		goto cA
	}
	if fq <= aT {
		goto t
	}
	lw = *(*int32)(unsafe.Add(a, uint32(an)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(lw+aT<<2)))
	fr = *(*int32)(unsafe.Add(a, uint32(cY)))
	if fr < 1073741824 {
		c0 = cY
		ft = fr
		goto aR
	}
	bY = cY
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bY
	aU = bY
	fy = aT + 1
cB:
	if aa == 0 {
		goto S
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fz {
		goto S
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fA
	if fA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j
	fB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fB {
		a7 = j
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fB + 1
	lC = *(*int32)(unsafe.Add(a, uint32(b)+156))
	a7 = lC
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a7
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[224])))
	fC = 0
	a8 = m.Env.PyObject_VectorcallMethod(m, lE, b+140, int32(-2147483646), fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a8
	if a7 == fC {
		goto T
	}
	fD = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fD {
		goto T
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fE
	if fE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	lF = m.G5
	if a8 != 0 {
		goto cD
	}
	bi = 184
	bj = aU
	bk = lF
k:
	J = b
	K = j
	L = i
	N = bi
	O = bj
	P = c
	Q = w
	R = e
	S = bk
	T = B
	U = C
	V = g
	goto e
ck:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cR
	if eV == cR {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	ai = m.Env.PyObject_VectorcallMethod(m, eV, b+140, int32(-2147483647), int32(0))
	a = m.M
	if ai != 0 {
		goto cF
	}
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cS
	av = j
	aw = cP
	ax = cS
	ay = e
	az = cS
	goto d
cE:
	k3 = m.Env.PyObject_GetIter(m, p)
	a = m.M
	aj = k3
	a5 = cR
	goto j
cF:
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	k1 = m.G29
	if eZ == k1 {
		w = ai
		cV = eY
		goto aN
	}
	k2 = m.G28
	if eZ == k2 {
		w = ai
		cV = eY
		goto aN
	}
	cT = m.Env.PyObject_GetIter(m, ai)
	a = m.M
	cU = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e0 {
		aj = cT
		a5 = cU
		goto j
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e1
	if e1 != 0 {
		aj = cT
		a5 = cU
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aj = cT
	a5 = cU
	goto j
b:
	J = b
	K = j
	L = i
	N = 188
	O = d
	P = c
	Q = w
	R = e
	S = h
	T = B
	U = C
	V = g
	goto e
cG:
	J = b
	K = j
	L = i
	N = dn
	O = d
	P = c
	Q = w
	R = e
	S = do
	T = k
	U = r
	V = s
	goto e
U:
	goto cG
l:
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	aO = k
	aP = d
	aQ = bB
	g = bC
	aR = r
	aS = c
	goto h
u:
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	bA = cl
	bB = cm
	bC = cn
	goto l
aT:
	nC = m.G5
	if iO == 0 {
		aO = k
		aP = d
		aQ = nC
		g = s
		aR = r
		aS = c
		goto h
	}
	nD = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[225])))
	nE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(nE)+72))
	if iQ == 0 {
		goto cH
	}
	nF = m.T0[iQ].(func(*base.Module, int32, int32) int32)(m, c, iP)
	a = m.M
	a2 = nF
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a2
	iR = 194
	nH = m.G5
	if a2 == 0 {
		dn = iR
		do = nH
		goto U
	}
	nI = m.Env.PyDict_SetItem(m, i, a2, s)
	a = m.M
	nJ = m.G5
	if nI < 0 {
		dn = iR
		do = nJ
		goto U
	}
	iS = *(*int32)(unsafe.Add(a, uint32(a2)))
	nK = m.G5
	if iS <= 1073741823 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = 0
	aO = k
	aP = d
	aQ = nK
	g = s
	aR = r
	aS = c
	goto h
aU:
	J = b
	K = j
	L = i
	N = iL
	O = iM
	P = c
	Q = w
	R = e
	S = iN
	T = k
	U = r
	V = g
	goto e
f:
	iL = a0
	iM = a1
	iN = h
	goto aU
c:
	iL = at
	iM = d
	iN = au
	goto aU
g:
	nh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(nh)+87)))
	if ni&32 == 0 {
		goto cK
	}
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = id
	ie = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[215])))
	dk = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[226])))
	nk = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, nj, dk, nk)
	a = m.M
	if by == id {
		goto cL
	}
	ig = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ig {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ig + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = by
	as = by
cN:
	io = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < io {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = io + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	bf = m.Env.PyObject_VectorcallMethod(m, nu, b+140, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bf
	ip = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ip {
		goto aV
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iq
	if iq != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aV:
	ch = 204
	if bf == 0 {
		at = ch
		au = f
		goto c
	}
	nv = *(*int32)(unsafe.Add(a, uint32(as)+4))
	nw = m.G27
	if nv == nw {
		goto cP
	}
	iv = -2147483646
	bz = as
	bg = 0
	iw = b + 144
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	bh = Fn10267(m, bz, iw, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bh
	if bg == 0 {
		goto V
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ix {
		goto V
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iy
	if iy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	iz = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iz {
		goto aW
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iA
	if iA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	iB = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iB {
		goto aX
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = iC
	if iC != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aX:
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = iD
	if bh == iD {
		at = ch
		au = f
		goto c
	}
	nx = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[225])))
	ny = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if iF == 0 {
		goto cR
	}
	nz = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, c, iE)
	a = m.M
	aZ = nz
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aZ
	if aZ == 0 {
		at = ch
		au = f
		goto c
	}
	nB = m.Env.PyDict_SetItem(m, i, aZ, bh)
	a = m.M
	if nB < 0 {
		at = ch
		au = f
		goto c
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iG {
		goto aY
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iH
	if iH != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	iI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if iI <= 1073741823 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b+152))) = 0
	aO = k
	aP = d
	aQ = f
	aR = r
	aS = c
	goto h
aZ:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	f = ic
	goto g
cU:
	ib = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ib
	if ib != 0 {
		f = h
		goto g
	}
	ic = h
	goto aZ
cV:
	h9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h9 {
		a0 = aq
		a1 = ar
		goto f
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ia
	if ia != 0 {
		a0 = aq
		a1 = ar
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	a0 = aq
	a1 = ar
	goto f
cW:
	hT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hT {
		goto a0
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hU
	if hU != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a0:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cd == 0 {
		goto W
	}
	hV = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hV {
		goto W
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = hW
	if hW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hX {
		goto a1
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hY
	if hY != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a1:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hZ
	ce = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ce == hZ {
		goto X
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < h0 {
		goto X
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = h1
	if h1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
X:
	h2 = *(*int32)(unsafe.Add(a, uint32(bv)+92))
	cf = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = aW
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h3
	if cf == h3 {
		goto Y
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < h4 {
		goto Y
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = h5
	if h5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
Y:
	if t == 0 {
		goto Z
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h6 {
		goto Z
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h7
	if h7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	if y != 0 {
		goto cX
	}
	f = h
	goto g
m:
	hO = *(*int32)(unsafe.Add(a, uint32(bv)+92))
	cc = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = aW
	if cc == 0 {
		goto aa
	}
	hP = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hP {
		goto aa
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hQ
	if hQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aa:
	if t == 0 {
		goto ab
	}
	hR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hR {
		goto ab
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hS
	if hS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	if y != 0 {
		goto cV
	}
	a0 = aq
	a1 = ar
	goto f
v:
	cb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	Fn10253(m, b7)
	a = m.M
	Fn10253(m, ca)
	a = m.M
	Fn10253(m, ap)
	a = m.M
	na = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn10253(m, na)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ap
	Fn10415(m, cb, b+124, b+120, b+116)
	a = m.M
	Fn10401(m, cb, b+136, b+132, b+128)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hM {
		goto a2
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hN
	if hN != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a2:
	nb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	nc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	nd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10416(m, cb, nb, nc, nd)
	a = m.M
	ne = *(*int32)(unsafe.Add(a, uint32(b)+136))
	nf = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ng = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn10304(m, cb, ne, nf, ng)
	a = m.M
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	aq = b8
	ar = b9
	goto m
w:
	b7 = 0
	b8 = b5
	b9 = d
	ca = b6
	goto v
a3:
	if hr != 0 {
		goto cW
	}
	bc = 201
	de = 0
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[228])))
	E = Fn10268(m, mP)
	a = m.M
	if E == de {
		b5 = bc
		b6 = de
		goto w
	}
	if d != 0 {
		goto cY
	}
	hs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hs + 62892
	mQ = m.G41
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = m.Env.PyErr_Format(m, mR, hs+8717, b+32)
	a = m.M
	ht = 0
	b7 = E
	b8 = bc
	b9 = ht
	ca = ht
	goto v
cZ:
	mJ = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[225])))
	mK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(mK)+72))
	if hm == 0 {
		goto c0
	}
	mL = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, c, hl)
	a = m.M
	aY = mL
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aY
	hn = 209
	if aY == 0 {
		a0 = hn
		a1 = d
		goto f
	}
	mN = m.Env.PyDict_SetItem(m, i, aY, h)
	a = m.M
	if mN < 0 {
		a0 = hn
		a1 = d
		goto f
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aY)))
	if ho <= 1073741823 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b+152))) = 0
	aO = k
	aP = d
	aQ = h
	aR = r
	aS = c
	goto h
a4:
	if gu == 0 {
		goto c3
	}
	l9 = m.G5
	if h != l9 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l0
	gv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gv {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gv + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	s = m.Env.PyObject_VectorcallMethod(m, mb, b+140, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = s
	gw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gw {
		goto a5
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gx
	if gx != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	mc = m.G5
	if s != 0 {
		goto c6
	}
	at = 192
	au = mc
	goto c
cm:
	gq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gq {
		goto a6
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gr
	if gr != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a6:
	gs = *(*int32)(unsafe.Add(a, uint32(i)))
	if gs <= 1073741823 {
		goto c7
	}
	bO = b
	aA = j
	aB = I
	aC = al
	bP = i
	aD = e
	aE = am
	aF = B
	aG = C
	aH = g
	goto q
co:
	lb = m.Env.PyObject_GetAttr(m, c, e9)
	a = m.M
	Y = lb
	goto cp
cq:
	lg = m.Env.PyObject_GetAttr(m, Y, fb)
	a = m.M
	Z = lg
	goto cr
ct:
	lm = m.Env.PyObject_GetItem(m, Z, fg)
	a = m.M
	D = lm
	goto cu
cw:
	cW = m.Env.PyObject_GetIter(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cW
	lq = m.G5
	if cW == 0 {
		bi = a6
		bj = I
		bk = lq
		goto k
	}
	lr = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(lr)+112))
	ls = m.G5
	if fo == 0 {
		bi = a6
		bj = I
		bk = ls
		goto k
	}
	lt = *(*int32)(unsafe.Add(a, uint32(D)))
	bV = -1
	cX = lt
	bW = fo
	goto cx
n:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l0
	fM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fM {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fM + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	l = m.Env.PyObject_VectorcallMethod(m, lL, b+140, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l
	fN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fN {
		goto a7
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fO
	if fO != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a7:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fP
	if l == fP {
		goto b
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lM = m.G29
	if fQ == lM {
		goto c9
	}
	lN = m.G28
	if fQ != lN {
		goto da
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fR != 2 {
		br = fR
		goto a8
	}
	fS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fT {
		fU = fS
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fT + 1
	lO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fU = lO
db:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bZ
	c3 = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fV {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = fV + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c3
	bt = bZ
a9:
	f1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if f1 <= 1073741823 {
		goto dd
	}
	bu = b + 160
	k = bt
x:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(bu))) = gi
	if B == gi {
		goto ac
	}
	gj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gj {
		goto ac
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gk
	if gk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gl
	r = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if C == gl {
		goto ad
	}
	gm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gm {
		goto ad
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gn
	if gn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	l5 = m.G22
	if k == l5 {
		goto ba
	}
	l6 = m.G21
	if k == l6 {
		goto ba
	}
	l7 = m.G5
	if k != l7 {
		goto de
	}
ba:
	l8 = m.G22
	gu = base.B2i32(k == l8)
	goto a4
bb:
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
	d = fK
	h = fL
	goto n
df:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fH = *(*int32)(unsafe.Add(a, uint32(c2)))
	if fH <= 1073741823 {
		goto dg
	}
	d = aU
	h = a8
	goto n
t:
	fv = *(*int32)(unsafe.Add(a, uint32(an)))
	lB = m.G5
	if 1073741823 < fv {
		d = aa
		h = lB
		goto n
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fw
	fx = m.G5
	if fw == 0 {
		fJ = an
		fK = aa
		fL = fx
		goto bb
	}
	d = aa
	h = fx
	goto n
cz:
	c1 = m.T0[bq].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c1
	if c1 != 0 {
		aU = c1
		fy = aT
		goto cB
	}
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto t
	}
	lx = m.G18
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.G5
	lA = Fn10303(m, fu, ly)
	a = m.M
	if lA != 0 {
		goto dh
	}
	J = b
	K = j
	L = i
	N = a6
	O = aa
	P = c
	Q = w
	R = e
	S = lz
	T = B
	U = C
	V = g
	goto e
aR:
	*(*int32)(unsafe.Add(a, uint32(c0))) = ft + 1
	bY = c0
	goto aS
cA:
	if fq <= aT {
		goto t
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(an+aT<<2+16)))
	fs = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < fs {
		bY = cZ
		goto aS
	}
	c0 = cZ
	ft = fs
	goto aR
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
cD:
	lG = m.G5
	fF = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741823 < fF {
		goto bc
	}
	lH = m.G5
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(lH))) = fG
	if fG != 0 {
		goto bc
	}
	lI = m.G5
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	lJ = m.G5
	if a8 == lJ {
		aa = aU
		aT = fy
		goto cy
	}
	goto df
dg:
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = fI
	if fI != 0 {
		d = aU
		h = a8
		goto n
	}
	fJ = c2
	fK = aU
	fL = a8
	goto bb
bd:
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
	bu = gg
	k = gh
	goto x
dd:
	gd = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gd
	ge = b + 160
	if gd != 0 {
		bu = ge
		k = bt
		goto x
	}
	gf = l
	gg = ge
	gh = bt
	goto bd
da:
	x = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = x
	if x == 0 {
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f2 {
		goto be
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f3
	if f3 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
be:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c5
	lW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(lW)+112))
	a9 = m.T0[c6].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	if a9 == c5 {
		f5 = c5
		goto di
	}
	f4 = m.T0[c6].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f4
	if f4 != 0 {
		goto dj
	}
	f5 = 1
di:
	f6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f6 {
		goto bf
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f7
	if f7 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	lX = Fn10412(m)
	a = m.M
	if lX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f5
	f8 = m.G1
	if a9 != 0 {
		goto dk
	}
	f9 = 27185
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f8 + f9
	lY = m.G17
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l2 = m.Env.PyErr_Format(m, lZ, f8+52540, b+80)
	a = m.M
	goto b
dm:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bs
	fZ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fZ {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fZ + 1
dn:
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c4
	f0 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < f0 {
		bt = bs
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = f0 + 1
	bt = bs
	goto a9
a8:
	if br < 3 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	lP = m.G1
	lQ = m.G17
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = m.Env.PyErr_Format(m, lR, lP+122329, b+48)
	a = m.M
	goto b
c9:
	fW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fW == 2 {
		goto dm
	}
	br = fW
	goto a8
do:
	if br < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	fX = m.G1
	if br == 1 {
		goto dp
	}
	fY = 27185
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fX + fY
	lT = m.G17
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_Format(m, lU, fX+52540, b+64)
	a = m.M
	goto b
dp:
	fY = 122704
	goto dq
dj:
	l3 = m.T0[c6].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	l4 = Fn10413(m, l3)
	a = m.M
	if l4 < 0 {
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(x)))
	if ga <= 1073741823 {
		goto dr
	}
	bu = b + 152
	k = a9
	goto x
dk:
	f9 = 122704
	goto dl
dr:
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gb
	gc = b + 152
	if gb == 0 {
		gf = x
		gg = gc
		gh = a9
		goto bd
	}
	bu = gc
	k = a9
	goto x
de:
	gp = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= gp {
		gu = gp
		goto a4
	}
	a0 = 189
	a1 = d
	goto f
c7:
	gt = gs + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = gt
	cu = b
	cv = j
	dq = i
	cw = I
	cx = al
	dr = gt
	cy = i
	cz = e
	cA = am
	cB = B
	cC = C
	cD = g
	goto ak
c3:
	hk = m.G5
	if h == hk {
		I = d
		al = c
		am = hk
		B = k
		C = r
		goto cl
	}
	goto cZ
c4:
	bv = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mi = *(*int32)(unsafe.Add(a, uint32(bv)+92))
	c7 = mi
ds:
	aV = *(*int32)(unsafe.Add(a, uint32(c7)))
	if aV == 0 {
		goto dt
	}
	mj = m.G5
	if aV != mj {
		goto du
	}
dt:
	gB = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if gB != 0 {
		c7 = gB
		goto ds
	}
	c8 = 0
	aW = c8
	t = c8
	y = c8
dv:
	ml = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[211])))
	mm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mm)+72))
	if gF == 0 {
		goto dw
	}
	mn = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, l1, gE)
	a = m.M
	q = mn
dx:
	if q == 0 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	gG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gG {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gG + 1
dz:
	mp = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[230])))
	mq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if gI == 0 {
		goto dA
	}
	mr = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, c, gH)
	a = m.M
	ba = mr
dB:
	if ba == 0 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ba
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	bb = m.Env.PyObject_VectorcallMethod(m, mu, b+140, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bb
	gJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gJ {
		goto bg
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gK
	if gK != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gL {
		goto bh
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gM
	if gM != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gN {
		goto bi
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gO
	if gO != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bi:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gP
	if bb == gP {
		goto o
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gQ {
		goto bj
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gR
	if gR != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bj:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gS
	if t == gS {
		goto ae
	}
	gT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gT {
		goto ae
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gU
	if gU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	if aW == 0 {
		goto af
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gV {
		goto af
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gW
	if gW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
af:
	if y == 0 {
		f = bb
		goto g
	}
	gX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gX {
		f = bb
		goto g
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gY
	if gY == 0 {
		ic = bb
		goto aZ
	}
	f = bb
	goto g
c6:
	if g == 0 {
		goto ag
	}
	gy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gy {
		goto ag
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gz
	if gz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	md = m.G22
	if s == md {
		goto bk
	}
	me = m.G21
	if s == me {
		goto bk
	}
	mf = m.G5
	if s != mf {
		goto dD
	}
bk:
	mg = m.G22
	iO = base.B2i32(s == mg)
	goto aT
dD:
	gA = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	mh = m.G5
	if 0 <= gA {
		iO = gA
		goto aT
	}
	dn = 193
	do = mh
	goto U
du:
	gC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gC {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = gC + 1
dE:
	c9 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gD {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gD + 1
dF:
	mk = m.Env.PyException_GetTraceback(m, aV)
	a = m.M
	aW = aV
	t = c9
	y = mk
	goto dv
dw:
	mo = m.Env.PyObject_GetAttr(m, l1, gE)
	a = m.M
	q = mo
	goto dx
y:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g3
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if b1 == g3 {
		goto ah
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < g4 {
		goto ah
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = g5
	if g5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ah:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g6
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if b2 == g6 {
		goto ai
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < g7 {
		goto ai
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = g8
	if g8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ai:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(bv)+88))
	mv = m.G17
	b3 = 198
	if ha == g9 {
		aq = b3
		ar = d
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(mv)))
	if aX == ao {
		goto aj
	}
	mw = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(mw)+84))
	if hb&67108864 == 0 {
		goto dG
	}
	mx = Fn10414(m, aX, ao)
	a = m.M
	dd = mx
bl:
	if dd == 0 {
		aq = b3
		ar = d
		goto m
	}
aj:
	hg = m.G1
	Fn10279(m, hg+101542, 198, hg+1946)
	a = m.M
	Fn10401(m, bv, b+160, b+172, b+152)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hh {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hh + 1
dH:
	mF = m.G22
	if r == mF {
		goto bm
	}
	mG = m.G21
	if r == mG {
		goto bm
	}
	mH = m.G5
	if r != mH {
		goto dI
	}
bm:
	mI = m.G22
	hr = base.B2i32(r == mI)
	goto a3
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g1 {
		goto y
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g2
	if g2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto y
o:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	goto y
dy:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if b0 == 0 {
		goto o
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gZ {
		goto o
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = g0
	if g0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto o
dA:
	ms = m.Env.PyObject_GetAttr(m, c, gH)
	a = m.M
	ba = ms
	goto dB
dG:
	my = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	mz = *(*int32)(unsafe.Add(a, uint32(my)+84))
	if -1 < mz {
		goto z
	}
	if -1 < hb {
		goto z
	}
	mA = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	if mA&1073741824 == 0 {
		goto z
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+87)))
	if mB&64 == 0 {
		goto z
	}
	da = *(*int32)(unsafe.Add(a, uint32(aX)+172))
	if da == 0 {
		goto dJ
	}
	hc = *(*int32)(unsafe.Add(a, uint32(da)+8))
	if hc < 1 {
		aq = b3
		ar = d
		goto m
	}
	db = da + 16
	hd = hc
dK:
	mC = *(*int32)(unsafe.Add(a, uint32(db)))
	if mC == ao {
		goto aj
	}
	he = hd + -1
	if he == 0 {
		aq = b3
		ar = d
		goto m
	}
	db = db + 4
	hd = he
	goto dK
z:
	mE = m.Env.PyErr_GivenExceptionMatches(m, aX, ao)
	a = m.M
	dd = mE
	goto bl
dJ:
	dc = aX
dL:
	if dc == 0 {
		goto dM
	}
	hf = *(*int32)(unsafe.Add(a, uint32(dc)+128))
	if hf != ao {
		dc = hf
		goto dL
	}
	goto aj
dM:
	mD = m.G15
	dd = base.B2i32(ao == mD)
	goto bl
dI:
	hi = 0
	hj = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if hi <= hj {
		hr = hj
		goto a3
	}
	b5 = 200
	b6 = hi
	goto w
c0:
	mM = m.Env.PyObject_GetAttr(m, c, hl)
	a = m.M
	aY = mM
	goto c1
c2:
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hp
	hq = b + 152
	if hp != 0 {
		bA = hq
		bB = h
		bC = g
		goto l
	}
	ck = aY
	cl = hq
	cm = h
	cn = g
	goto u
cY:
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mT = m.G26
	if df != mT {
		goto dN
	}
	hu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hu {
		ab = d
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hu + 1
	ab = d
bn:
	hv = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = m6
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ab
	m7 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	bw = Fn10397(m, b+140, 3, m7+24, hw<<25>>31+int32(uint32(hw)>>2)&7)
	a = m.M
	if bw != 0 {
		goto dO
	}
	b7 = E
	b8 = bc
	b9 = d
	ca = ab
	goto v
dN:
	mU = m.G24
	if df != mU {
		goto dP
	}
	mV = m.G24
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+44))
	mX = m.T0[mW].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b4 = mX
bo:
	if b4 == 0 {
		b7 = E
		b8 = bc
		b9 = d
		ca = de
		goto v
	}
	ab = b4
	goto bn
dP:
	mY = m.G25
	if df == mY {
		mZ = m.G25
		m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+44))
		m1 = m.T0[m0].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		b4 = m1
		goto bo
	}
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[234])))
	m4 = m.Env.PyObject_Format(m, d, m3)
	a = m.M
	b4 = m4
	goto bo
dO:
	hx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hx {
		goto bp
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hy
	if hy != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bp:
	m8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m9 = m.G27
	if m8 == m9 {
		goto dQ
	}
	bx = E
	hD = -2147483647
	di = 0
	hE = b + 112
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bw
	bd = Fn10267(m, bx, hE, hD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bd
	Fn10253(m, di)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hF {
		goto bq
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hG
	if hG != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bq:
	hH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hH {
		goto br
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hI
	if hI != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
br:
	dj = 0
	if bd == dj {
		b5 = bc
		b6 = dj
		goto w
	}
	hJ = 0
	Fn10314(m, bd, hJ, hJ, z)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hK {
		goto bs
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hL
	if hL != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	b5 = bc
	b6 = dj
	goto w
dQ:
	dg = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(E)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < hz {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = hz + 1
dS:
	hA = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hA {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = hA + 1
dT:
	hB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hB {
		goto bt
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hC
	if hC != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bt:
	bx = dg
	hD = 2
	di = dh
	hE = b + 108
	goto dR
cX:
	h8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if h8 <= 1073741823 {
		goto cU
	}
	f = h
	goto g
cK:
	no = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[225])))
	np = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(np)+72))
	if ij == 0 {
		goto dU
	}
	nq = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, c, ii)
	a = m.M
	cg = nq
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cg
	ik = 206
	if cg == 0 {
		at = ik
		au = f
		goto c
	}
	ns = m.Env.PyDict_SetItem(m, i, cg, f)
	a = m.M
	if ns < 0 {
		at = ik
		au = f
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	il = *(*int32)(unsafe.Add(a, uint32(dm)))
	if il <= 1073741823 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b+152))) = 0
	aO = k
	aP = d
	aQ = f
	aR = r
	aS = c
	goto h
cL:
	ih = m.Env.PyErr_Occurred(m)
	a = m.M
	if ih == 0 {
		goto bu
	}
	nl = m.G13
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.Env.PyErr_GivenExceptionMatches(m, ih, nm)
	a = m.M
	if nn != 0 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
dY:
	at = 204
	au = f
	goto c
bu:
	dl = Fn10282(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dl
	if dl != 0 {
		as = dl
		goto cN
	}
	goto dY
dX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
dU:
	nr = m.Env.PyObject_GetAttr(m, c, ii)
	a = m.M
	cg = nr
	goto dV
dW:
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = im
	in = b + 152
	if im == 0 {
		ck = dm
		cl = in
		cm = f
		cn = g
		goto u
	}
	bA = in
	bB = f
	bC = g
	goto l
cP:
	ci = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ir {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ir + 1
dZ:
	is = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < is {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = is + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cj
	it = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < it {
		goto bv
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iu
	if iu != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bv:
	iv = 3
	bz = cj
	bg = ci
	iw = b + 140
	goto cQ
cR:
	nA = m.Env.PyObject_GetAttr(m, c, iE)
	a = m.M
	aZ = nA
	goto cS
cT:
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iJ
	iK = b + 152
	if iJ == 0 {
		ck = bh
		cl = iK
		cm = f
		cn = g
		goto u
	}
	bA = iK
	bB = f
	bC = g
	goto l
cH:
	nG = m.Env.PyObject_GetAttr(m, c, iP)
	a = m.M
	a2 = nG
	goto cI
cJ:
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = iT
	iU = b + 160
	iV = m.G5
	if iT != 0 {
		bA = iU
		bB = iV
		bC = s
		goto l
	}
	ck = a2
	cl = iU
	cm = iV
	cn = s
	goto u
bx:
	nL = *(*int32)(unsafe.Add(a, uint32(bl)))
	cu = ac
	cv = bG
	dq = bl
	cw = bH
	cx = bI
	dr = nL
	cy = 0
	cz = bJ
	cA = bK
	cB = bL
	cC = bM
	cD = bN
	goto ak
}
