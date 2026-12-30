//go:build !arm64 && !amd64

package p101

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p100"
	"unsafe"
)

func Fn2226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, bN, b, c, bO, bP, ag, bQ, bR, bS, h, ah, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, f, ai, b3, b4, N, aj, ak, al, am, O int32
	var an, b5, P, b6, x, ao, ap, b7, b8, b9, Q, q, d, r, s, C int32
	var aq, R, S, T, y, e, ar, as, at, au, ca, cb, cc, cd, av, aw int32
	var ax, ay, az, aA, ce, aB, cf, aC, cg, ch, U, aD, aE, ci, V, cj int32
	var ck, aF, cl, cm, cn, co, t, aG, aH, aI, aJ, aK, aL, aM, g, cp int32
	var cq, D, E, aN, aO, aP, aQ, z, aR, u, aS, cr, cs, ct, cu, cv int32
	var i, aT, aU, aV, aW, aX, aY, aZ, a0, a1, cw, j, a2, a3, k, cx int32
	var a4, a5, a6, v, cy, a7, a8, l, a9, ba, bb, F, cz, bc, n, cA int32
	var G, W, bd, be, bf, bg, w, A, bh, bi, bj, X, bk, bl, bm, bn int32
	var bo, bp, bq, cB, Y, o, cC, br, Z, bs, aa, bt, cD, bu, bv, bw int32
	var ab, bx, by, ac, bz, cE, bA, H, bB, bC, cF, cG, ad, bD, bE, cH int32
	var cI, p, I, bF, bG, J, bH, bI, K, bJ, bK, ae, cJ, bL, L, af int32
	var bM int64
	B = 0
	bN = m.G0
	b = bN - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bO {
	case 0:
		goto J
	case 1:
		goto K
	default:
		af = B
	}
q:
	m.G0 = b + 64
	return af
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2106(m, l0)
	a = m.M
	af = L
	goto q
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bG
	if bG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J == 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bK
	if bK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	ae = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cJ == ae {
		L = ae
		goto d
	}
	bL = m.G1
	Fn2223(m)
	a = m.M
	Fn2093(m, bL+50390, p, bL+4405)
	a = m.M
	L = ae
	goto d
a:
	p = 530
	goto b
r:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cq = m.G12
	if cp == cq {
		goto L
	}
	z = g
	aR = b | 4
	u = 0
	aS = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	cr = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cu
	cv = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[0])))
	if i == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aT + 1
N:
	aU = m.Env.PyObject_Vectorcall(m, z, aR, aS, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	if u == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto t
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a1
	if aU == a1 {
		goto a
	}
	cw = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[1])))
	k = m.Env.X_PyType_Lookup(m, a2, a3)
	a = m.M
	if k == 0 {
		goto O
	}
	cx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cx)+136))
	if a4 != 0 {
		goto P
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		v = k
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a5 + 1
	v = k
u:
	cy = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[2])))
	l = m.Env.X_PyType_Lookup(m, a7, a8)
	a = m.M
	if l == 0 {
		goto Q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+136))
	if ba != 0 {
		goto R
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bb + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	bc = a9
	n = l
T:
	cA = m.G12
	if bc == cA {
		goto U
	}
	w = 0
	A = n
	bh = b + 4
	bi = -2147483648
V:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	X = Fn2079(m, A, bh, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	if w == bj {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bm {
		goto v
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bn
	if bn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo
	if X == bo {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto w
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = cB
W:
	o = *(*int32)(unsafe.Add(a, uint32(Y)))
	if o == 0 {
		goto X
	}
	cC = m.G5
	if o != cC {
		goto Y
	}
X:
	br = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if br != 0 {
		Y = br
		goto W
	}
	Z = 0
	bu = Z
	bv = Z
	bw = Z
Z:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = X
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bx {
		goto x
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = by
	if by != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
x:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bz {
		bA = ac
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bz + 1
	cE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bA = cE
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bv
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = v
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bB {
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bC
	if bC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	af = bA
	goto q
K:
	q = *(*int32)(unsafe.Add(a, uint32(c)+64))
	d = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bM
	r = *(*int32)(unsafe.Add(a, uint32(c)+72))
	s = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = bM
	if l2 != 0 {
		goto ab
	}
	C = 0
	Fn2064(m, C)
	a = m.M
	Fn2064(m, C)
	a = m.M
	Fn2064(m, C)
	a = m.M
	aq = m.G1
	Fn2093(m, aq+50310, 536, aq+4405)
	a = m.M
	Fn2221(m, l1, b+52, b+60, b+56)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if y == C {
		goto l
	}
	e = Fn2128(m, d, y, 0)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto z
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = au
	if au != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if e == 0 {
		goto l
	}
	ca = m.G18
	if e == ca {
		goto A
	}
	cb = m.G17
	if e == cb {
		goto A
	}
	cc = m.G5
	if e != cc {
		goto ac
	}
A:
	cd = m.G18
	U = base.B2i32(e == cd)
ad:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if U < 0 {
		goto l
	}
	if U != 0 {
		goto ae
	}
	ci = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2118(m, ci, R, S, T)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
l:
	Fn2222(m, l1, q, s, r)
	a = m.M
	goto a
J:
	bP = m.G5
	if l2 == bP {
		goto af
	}
	ag = 503
	if l2 == 0 {
		p = ag
		goto b
	}
	bQ = m.G1
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetString(m, bS, bQ+36591)
	a = m.M
	p = ag
	goto b
af:
	h = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + 1
ag:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bU
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b1
	b2 = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	if f == 0 {
		goto ah
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
ai:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[4])))
	N = m.Env.PyObject_VectorcallMethod(m, b4, b, int32(-2147483647), f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto C
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto D
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if N != 0 {
		goto aj
	}
ah:
	p = 519
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = N
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	an = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[5])))
	P = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[6])))
	b6 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b5, P, b6)
	a = m.M
	if x == O {
		goto ak
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	g = x
	goto r
ak:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto E
	}
	b7 = m.G22
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, ap, b8)
	a = m.M
	if b9 != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto a
E:
	Q = Fn2096(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	if Q != 0 {
		g = Q
		goto r
	}
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
c:
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		L = aK
		goto d
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	L = aM
	goto d
ae:
	Fn2064(m, R)
	a = m.M
	Fn2064(m, S)
	a = m.M
	Fn2064(m, T)
	a = m.M
	Fn2222(m, l1, q, s, r)
	a = m.M
	goto c
m:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto F
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if t == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
an:
	cj = m.G1
	ck = m.Env.Py_EnterRecursiveCall(m, cj+12782)
	a = m.M
	if ck != 0 {
		goto G
	}
	aF = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, d, aB, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aF != 0 {
		t = aF
		goto m
	}
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl != 0 {
		goto G
	}
	cm = m.G1
	cn = m.G20
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+51519)
	a = m.M
G:
	t = 0
	goto m
ac:
	ch = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	U = ch
	goto ad
ab:
	if q == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if s == 0 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if d == 0 {
		goto c
	}
	ce = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[7])))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cf)+64))
	if aC != 0 {
		goto an
	}
	cg = m.Env.PyObject_Call(m, d, aB, int32(0))
	a = m.M
	t = cg
	goto m
L:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aN + 1
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aO + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto H
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	z = E
	aR = b
	u = D
	aS = 2
	goto M
O:
	cH = m.G4
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	m.Env.PyErr_SetObject(m, cI, a3)
	a = m.M
	goto a
P:
	a6 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, k, j, a2)
	a = m.M
	if a6 == 0 {
		goto a
	}
	v = a6
	goto u
j:
	ad = 530
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		p = ad
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		p = ad
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = ad
	goto b
Q:
	cF = m.G4
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	m.Env.PyErr_SetObject(m, cG, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto j
R:
	F = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, l, j, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	if F == 0 {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bc = cz
	n = F
	goto T
U:
	G = *(*int32)(unsafe.Add(a, uint32(n)+8))
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bd {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bd + 1
aq:
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = be + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	w = W
	A = G
	bh = b
	bi = 1
	goto V
Y:
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bs + 1
as:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bt {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bt + 1
at:
	cD = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	bu = cD
	bv = o
	bw = aa
	goto Z
}
func Fn3037(m *base.Module, l0 int32) int32 {
	a := m.M
	var bL, c, bM, af, bN, bO, bP, ag, ah, E, L, ai, aj, ak, al, am int32
	var an, N, bQ, bR, bS, bT, O, ao, P, ap, bU, aq, Q, bV, ar, bW int32
	var as, at, au, av, R, aw, ax, S, F, T, U, ay, az, aA, G, bX int32
	var H, bY, aB, aC, aD, aE, aF, V, I, bZ, aG, W, b0, b1, b2, aH int32
	var b3, aI, w, aJ, aK, aL, aM, b4, b5, aN, b6, b7, b8, b9, X, ca int32
	var cb, cc, cd, Y, ce, cf, aO, cg, ch, j, Z, ci, aP, cj, ck, aQ int32
	var cl, p, cm, q, aR, cn, aS, t, aT, co, cp, cq, aU, aV, aW, aX int32
	var aY, cr, cs, r, aZ, ct, a0, u, a1, cu, cv, cw, a2, a3, a4, a5 int32
	var aa, cx, cy, cz, b, J, l, ab, a6, cA, cB, cC, x, cD, cE, cF int32
	var cG, n, cH, y, cI, cJ, cK, a7, cL, cM, a8, a9, ba, bb, z, k int32
	var bc, bd, cN, cO, cP, ac, be, cQ, cR, cS, A, cT, cU, cV, cW, o int32
	var cX, B, cY, cZ, c0, bf, c1, c2, bg, bh, bi, bj, bk, bl, c3, c4 int32
	var s, c5, bm, bn, c6, c7, c8, bo, bp, bq, br, v, bs, bt, c9, da int32
	var db, bu, bv, C, D, bw, bx, by, f, g, i, h, bz, bA, bB, bC int32
	var bD, bE, bF, d, e, dc, bG, dd, de, ad, bH, K, df, bI, bJ, dg int32
	var dh, di, dj, dk, dl, bK, ae int32
	var dm int64
	_, _, _, _ = bU, cH, cX, c5
	bL = m.G0
	c = bL - 256
	m.G0 = c
	bM = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[8])))
	if af == 0 {
		goto v
	}
	if af != l0 {
		goto w
	}
	ae = 0
i:
	m.G0 = c + 256
	return ae
v:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ag {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag + 1
x:
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[8]))) = l0
	E = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[9]))) = E
	L = 0
	if E != 0 {
		goto y
	}
	d = L
	e = 1
a:
	dc = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[8])))
	if bG == 0 {
		goto z
	}
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[9])))
	if d^1|base.B2i32(de == 0) != 0 {
		K = bG
		goto A
	}
	ad = m.G1
	Fn3046(m, ad+67637, e, ad+3557)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[8])))
	if bH == 0 {
		goto c
	}
	K = bH
A:
	df = m.G1
	*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[8]))) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bI {
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bJ
	if bJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
c:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[8])))
	if dl != 0 {
		goto B
	}
	bK = -1
C:
	ae = bK
	goto i
w:
	bN = m.G1
	bO = m.G6
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	m.Env.PyErr_SetString(m, bP, bN+123880)
	a = m.M
	ae = -1
	goto i
y:
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ai {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ai + 1
D:
	aj = m.G1
	ak = m.Env.PyImport_AddModuleRef(m, aj+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[10]))) = ak
	if ak == 0 {
		d = L
		e = 1
		goto a
	}
	al = m.G1
	am = m.Env.PyImport_AddModuleRef(m, al+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[11]))) = am
	if am == 0 {
		d = L
		e = 1
		goto a
	}
	an = 0
	N = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[8])))
	bR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[10])))
	bS = m.Env.PyObject_SetAttrString(m, bQ, N+95811, bR)
	a = m.M
	if !(an <= bS) {
		d = an
		e = 1
		goto a
	}
	bT = m.G7
	O = *(*int32)(unsafe.Add(a, uint32(bT)))
	if O&-65536 == 51314688 {
		goto E
	}
	ao = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(O) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(O)>>(uint(ao)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P + 67642
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P + 54375
	ap = c + 48
	bU = m.Env.PyOS_snprintf(m, ap, int32(200), P+72655, c+ao)
	a = m.M
	aq = 1
	Q = 0
	bV = m.Env.PyErr_WarnEx(m, Q, ap, aq)
	a = m.M
	if bV < Q {
		d = Q
		e = aq
		goto a
	}
E:
	ar = 0
	bW = m.G1
	as = m.Env.PyTuple_New(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[12]))) = as
	if as == 0 {
		d = ar
		e = 1
		goto a
	}
	at = 0
	au = m.G1
	av = m.Env.PyBytes_FromStringAndSize(m, au+125320, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[13]))) = av
	if av == 0 {
		d = at
		e = 1
		goto a
	}
	R = 0
	aw = m.G1
	ax = m.Env.PyUnicode_FromStringAndSize(m, aw+125320, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[14]))) = ax
	if ax == R {
		d = R
		e = 1
		goto a
	}
	S = 0
	F = S
	T = S
	U = S
F:
	ay = m.G1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+269184+F))))
	aA = 0
	G = m.Env.PyUnicode_DecodeUTF8(m, ay+269360+T, az, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = G
	if G == aA {
		H = G
		goto j
	}
	if uint32(U) < 5 {
		H = G
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	H = bX
j:
	if H != 0 {
		goto G
	}
	d = 0
	e = 1
	goto a
H:
	aD = m.G1
	aE = aD + 269360 + aB
	aF = m.Env.PyBytes_FromStringAndSize(m, aE, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[15]))) = aF
	V = 1
	I = 0
	if aF == I {
		d = I
		e = V
		goto a
	}
	bZ = m.G1
	aG = m.Env.PyBytes_FromStringAndSize(m, aE+21, int32(58))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[16]))) = aG
	if aG == 0 {
		d = I
		e = V
		goto a
	}
	W = 96
I:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+974724+W)))
	b2 = m.Env.PyObject_Hash(m, b1)
	a = m.M
	if b2 == -1 {
		d = I
		e = V
		goto a
	}
	aH = W + 4
	if aH != 272 {
		W = aH
		goto I
	}
	b3 = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	aI = 1
	w = m.Env.PyTuple_Pack(m, aI, c)
	a = m.M
	if w == 0 {
		goto J
	}
	aJ = m.G1
	aK = Fn3038(m, 0, aJ+812800, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[17]))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		aN = aK
		goto K
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[17])))
	aN = b5
K:
	if aN != 0 {
		goto k
	}
J:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto k
	}
	d = aI
	e = 1
	goto a
G:
	bY = m.G1
	*(*int32)(unsafe.Add(a, uint32(bY+974724+F+96))) = H
	aB = T + az
	aC = U + 1
	if aC != 42 {
		F = F + 4
		T = aB
		U = aC
		goto F
	}
	goto H
k:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 != 0 {
		goto d
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[18])))
	if b9 == 0 {
		goto M
	}
	X = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[8])))
	cb = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[19])))
	cc = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[20])))
	cd = m.Env.PyObject_SetAttr(m, ca, cb, cc)
	a = m.M
	if cd < 0 {
		goto d
	}
M:
	Y = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if Y == 0 {
		goto d
	}
	ce = m.G1
	cf = m.Env.PyDict_GetItemString(m, Y, ce+67642)
	a = m.M
	if cf != 0 {
		goto N
	}
	aO = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[8])))
	ch = m.Env.PyDict_SetItemString(m, Y, aO+67642, cg)
	a = m.M
	if ch < 0 {
		goto d
	}
N:
	j = m.G1
	Z = m.G16
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21]))) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22]))) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24]))) = j + 974984
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25]))) = j + 974964
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26]))) = j + 974956
	ci = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ci
	dm = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dm
	aP = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29]))) = aP
	if aP == 0 {
		goto d
	}
	cj = Fn3039(m)
	a = m.M
	if cj < 0 {
		goto d
	}
	ck = Fn3040(m)
	a = m.M
	if ck < 0 {
		goto d
	}
	aQ = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cl
	p = 1
	cm = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[31])))
	q = Fn3041(m, cm, c+48)
	a = m.M
	if q != 0 {
		goto O
	}
	d = p
	e = 4
	goto a
d:
	bF = 1
	d = bF
	e = bF
	goto a
O:
	aR = 4
	cn = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[30])))
	t = Fn3042(m, q, aS)
	a = m.M
	if t == 0 {
		C = aR
		D = q
		goto e
	}
	aT = 0
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[9])))
	cq = m.Env.PyDict_SetItem(m, cp, aS, t)
	a = m.M
	if cq < aT {
		f = t
		g = aR
		i = q
		h = aT
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	aY = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[33])))
	r = Fn3041(m, cs, c+48)
	a = m.M
	if r != 0 {
		goto P
	}
	d = p
	e = 5
	goto a
b:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto n
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if f == 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto f
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if h == 0 {
		d = p
		e = g
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		d = p
		e = g
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		d = p
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = p
	e = g
	goto a
o:
	f = bw
	g = bx
	i = by
	h = 0
	goto b
e:
	bw = 0
	bx = C
	by = D
	goto o
P:
	aZ = 5
	ct = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[32])))
	u = Fn3042(m, r, a0)
	a = m.M
	if u == 0 {
		C = aZ
		D = r
		goto e
	}
	a1 = 0
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[9])))
	cw = m.Env.PyDict_SetItem(m, cv, a0, u)
	a = m.M
	if cw < a1 {
		f = u
		g = aZ
		i = r
		h = a1
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		goto q
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	aa = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[34])))
	cy = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[35])))
	cz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[36])))
	b = Fn3043(m, cx, cy, cz)
	a = m.M
	if b == 0 {
		d = p
		e = 8
		goto a
	}
	J = 14
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		C = J
		D = b
		goto e
	}
	ab = 0
	a6 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[37])))
	cB = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[38])))
	cC = m.Env.PyDict_SetItem(m, l, cA, cB)
	a = m.M
	if cC < ab {
		f = l
		g = J
		i = b
		h = ab
		goto b
	}
	x = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[39])))
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[35])))
	cF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	cG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[40])))
	n = Fn3044(m, x+812768, cD, cE, cF, cG)
	a = m.M
	if n == 0 {
		f = l
		g = J
		i = b
		h = ab
		goto b
	}
	cH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = l
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
	if y == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cJ = m.G16
	cK = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[41])))
	if cI != cJ {
		goto Q
	}
	cL = m.Env.PyDict_SetItem(m, b, a7, n)
	a = m.M
	a8 = cL
R:
	a9 = 0
	if a9 <= a8 {
		goto S
	}
	f = a9
	g = J
	i = b
	h = n
	goto b
Q:
	cM = m.Env.PyObject_SetItem(m, b, a7, n)
	a = m.M
	a8 = cM
	goto R
S:
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto r
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	z = 18
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		C = z
		D = b
		goto e
	}
	bc = 0
	bd = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[42])))
	cO = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[43])))
	cP = m.Env.PyDict_SetItem(m, k, cN, cO)
	a = m.M
	if cP < bc {
		f = bc
		g = z
		i = b
		h = k
		goto b
	}
	ac = 0
	be = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[37])))
	cR = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[44])))
	cS = m.Env.PyDict_SetItem(m, k, cQ, cR)
	a = m.M
	if cS < ac {
		f = ac
		g = z
		i = b
		h = k
		goto b
	}
	A = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[45])))
	cU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[35])))
	cV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	cW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[46])))
	o = Fn3044(m, A+812784, cT, cU, cV, cW)
	a = m.M
	if o == 0 {
		f = ac
		g = z
		i = b
		h = k
		goto b
	}
	cX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = k
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 1
	if B == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	if B != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cZ = m.G16
	c0 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[47])))
	if cY != cZ {
		goto T
	}
	c1 = m.Env.PyDict_SetItem(m, b, bf, o)
	a = m.M
	bg = c1
U:
	bh = 0
	if bh <= bg {
		goto V
	}
	f = o
	g = z
	i = b
	h = bh
	goto b
T:
	c2 = m.Env.PyObject_SetItem(m, b, bf, o)
	a = m.M
	bg = c2
	goto U
V:
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bi {
		goto s
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bj
	if bj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	bk = 8
	bl = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[34])))
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[12])))
	s = Fn3045(m, c3, c4, b)
	a = m.M
	if s == 0 {
		C = bk
		D = b
		goto e
	}
	c5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	bm = 0
	bn = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[9])))
	c7 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[34])))
	c8 = m.Env.PyDict_SetItem(m, c6, c7, s)
	a = m.M
	if c8 < bm {
		f = s
		g = bk
		i = b
		h = bm
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bq {
		goto u
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	if br != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		goto d
	}
	bs = 0
	bt = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[9])))
	da = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[48])))
	db = m.Env.PyDict_SetItem(m, c9, da, v)
	a = m.M
	if !(bs <= db) {
		bw = bs
		bx = 1
		by = v
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
z:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg != 0 {
		goto c
	}
	dh = m.G1
	di = m.G3
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	m.Env.PyErr_SetString(m, dj, dh+67637)
	a = m.M
	goto c
B:
	bK = 0
	goto C
}
func Fn3416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, bV, b, bW, aj, ak, aw, al, bX, bY, p, W, bZ, b0, b1, X int32
	var ax, d, b2, ay, b3, az, b4, Y, b5, b6, b7, aA, aB, b8, q, aC int32
	var G, am, aD, aE, c, b9, aF, ca, aG, cb, A, aH, cc, cd, ce, cf int32
	var cg, ch, aI, ci, aJ, cj, ck, B, aK, aL, Z, an, cl, cm, cn, aM int32
	var aN, co, cp, r, aO, aP, aQ, aR, aa, cq, aS, aT, cr, aU, cs, aV int32
	var ct, cu, f, aW, ab, aX, cv, aY, aZ, j, cw, cx, a0, a1, a2, a3 int32
	var a4, a5, a6, s, a7, cy, H, cz, cA, cB, cC, cD, C, a8, a9, ba int32
	var bb, cE, I, ac, bc, bd, be, bf, bg, cF, bh, cG, bi, cH, cI, g int32
	var cJ, bj, cK, bk, cL, cM, k, bl, bm, cN, ao, ad, cO, cP, cQ, bn int32
	var e, bo, bp, cR, bq, cS, br, cT, cU, h, cV, bs, cW, bt, cX, cY int32
	var t, bu, bv, cZ, ae, c0, c1, c2, bw, i, bx, by, c3, c4, l, ap int32
	var c5, c6, c7, bz, bA, c8, c9, da, aq, ar, as, at, bB, af, bC, bD int32
	var bE, bF, bG, bH, J, K, L, bI, u, n, v, w, x, bJ, bK, N int32
	var O, P, Q, bL, bM, R, S, T, D, E, F, bN, bO, U, ag, bP int32
	var au, y, z, bQ, bR, o, ah, bS, bT, bU, V int32
	var db, ai int64
	_, _, _, _, _ = b1, b7, cb, cg, cw
	av = 0
	bV = m.G0
	b = bV - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	bW = m.G1
	db = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = db
	if l3 == av {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto a
	}
	if aj == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y + 125320
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, Y+124861, b+16)
	a = m.M
a:
	bU = m.G1
	Fn3199(m, bU+98492, 329, bU+2677)
	a = m.M
	V = 0
f:
	m.G0 = b + 112
	return V
p:
	if q != 0 {
		goto K
	}
	aC = m.G1
	Fn3199(m, aC+98492, 330, aC+2677)
	a = m.M
L:
	o = 0
g:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah == 0 {
		V = o
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bS {
		V = o
		goto f
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bT
	if bT != 0 {
		V = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	V = o
	goto f
M:
	b8 = m.Env.PyObject_GetAttr(m, d, ay)
	a = m.M
	q = b8
	goto p
N:
	if p == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
k:
	b2 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[50])))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if az == 0 {
		goto M
	}
	b4 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, d, ay)
	a = m.M
	q = b4
	goto p
n:
	if l2 != 1 {
		goto J
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	d = X
	goto k
o:
	al = 0
	bX = m.G1
	bY = Fn3314(m, l3, l1+l2<<2, b+80, al, b+76, l2, aj, bX+99445, al)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bY < al {
		goto N
	}
	if l2 != 0 {
		d = p
		goto k
	}
	if p != 0 {
		d = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W + 125320
	bZ = m.G15
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, W+124861, b+48)
	a = m.M
	goto a
I:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aw {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aw + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	goto o
c:
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bQ {
		o = y
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bR
	if bR != 0 {
		o = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	o = y
	goto g
h:
	bP = m.G1
	Fn3199(m, bP+98492, ag, bP+2677)
	a = m.M
	au = 0
	if U == au {
		o = au
		goto g
	}
	y = au
	z = U
	goto c
i:
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bN {
		U = E
		ag = F
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		U = E
		ag = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	U = E
	ag = F
	goto h
j:
	if R == 0 {
		U = S
		ag = T
		goto h
	}
	D = R
	E = S
	F = T
	goto i
l:
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		R = N
		S = O
		T = Q
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bM
	if bM != 0 {
		R = N
		S = O
		T = Q
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	R = N
	S = O
	T = Q
	goto j
b:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if w == 0 {
		R = u
		S = v
		T = x
		goto j
	}
	N = u
	O = v
	P = w
	Q = x
	goto l
d:
	bI = m.G1
	Fn3199(m, bI+98492, L, bI+2677)
	a = m.M
	y = 0
	z = c
	goto c
e:
	u = 0
	n = J
	v = c
	w = aa
	x = K
	goto b
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bf {
		goto r
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	if bg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	cF = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[56])))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bi == 0 {
		goto R
	}
	cH = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, d, bh)
	a = m.M
	g = cH
S:
	if g != 0 {
		goto T
	}
	L = 333
	goto d
m:
	ac = 332
	bc = m.G1
	Fn3199(m, bc+35725, ac, bc+2677)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		J = f
		K = ac
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		J = f
		K = ac
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	J = f
	K = ac
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = f
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a7 + 1
U:
	cy = m.G2
	H = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[57])))
	cA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[58])))
	cB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[59])))
	cC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[60])))
	cD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[61])))
	C = Fn3399(m, cz, cy+1658, cA, s, cB, cC, cD)
	a = m.M
	if C == 0 {
		I = s
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	cE = m.Env.PyList_Extend(m, c, C)
	a = m.M
	if cE != -1 {
		goto Q
	}
	D = C
	E = c
	F = 332
	goto i
K:
	G = m.Env.PyObject_Repr(m, q)
	a = m.M
	if G == 0 {
		am = 0
		u = am
		n = q
		v = am
		w = am
		x = 330
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto V
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b9))) = G
	aF = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[51])))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[52])))
	cb = m.Env.PyObject_GetOptionalAttr(m, ca, aG, b+80)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A != 0 {
		goto W
	}
	aH = 331
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc != 0 {
		L = aH
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	cd = m.G1
	ce = m.G11
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, cd+71504, b)
	a = m.M
	L = aH
	goto d
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		goto w
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	a6 = m.G1
	Fn3199(m, a6+98492, 330, a6+2677)
	a = m.M
	goto L
W:
	ch = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[53])))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aJ == 0 {
		goto X
	}
	cj = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, d, aI)
	a = m.M
	B = cj
Y:
	if B != 0 {
		goto Z
	}
	N = 0
	O = c
	P = A
	Q = 331
	goto l
X:
	ck = m.Env.PyObject_GetAttr(m, d, aI)
	a = m.M
	B = ck
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aK = b + 84
	aL = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[54])))
	an = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[55])))
	if an != cl {
		goto aa
	}
	aM = 24
ab:
	aN = *(*int32)(unsafe.Add(a, uint32(Z+aM)))
	if aN == 0 {
		goto x
	}
	co = m.T0[aN].(func(*base.Module, int32, int32, int32, int32) int32)(m, Z, aK, -2147483646, 0)
	a = m.M
	r = co
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if r != 0 {
		goto ad
	}
	L = 331
	goto d
x:
	cp = m.Env.PyObject_VectorcallDict(m, Z, aK, int32(-2147483646), int32(0))
	a = m.M
	r = cp
	goto ac
aa:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(an)+85)))
	if cm&8 == 0 {
		goto x
	}
	cn = *(*int32)(unsafe.Add(a, uint32(an)+28))
	aM = cn
	goto ab
ad:
	aa = 0
	cq = m.Env.PyList_Extend(m, c, r)
	a = m.M
	if cq == -1 {
		u = 0
		n = r
		v = c
		w = aa
		x = 331
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	cr = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[62])))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aV == 0 {
		goto ae
	}
	ct = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, d, aU)
	a = m.M
	f = ct
af:
	if f != 0 {
		goto ag
	}
	L = 332
	goto d
ae:
	cu = m.Env.PyObject_GetAttr(m, d, aU)
	a = m.M
	f = cu
	goto af
ag:
	aW = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[63])))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[64])))
	if aX < 1 {
		goto ah
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if cv == 36 {
		aY = m.G1
		aZ = aX + -1
		*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[64]))) = aZ
		j = *(*int32)(unsafe.Add(a, uint32(aY+975540+aZ<<2)+1676))
		*(*int32)(unsafe.Add(a, uint32(j)+32)) = 0
		ai = 0
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = ai
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = ai
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = ai
		*(*int64)(unsafe.Add(a, uint32(j))) = ai
		cw = m.Env.PyObject_Init(m, j, ab)
		a = m.M
		m.Env.PyObject_GC_Track(m, j)
		a = m.M
		s = j
		goto s
	}
ah:
	cx = *(*int32)(unsafe.Add(a, uint32(ab)+152))
	a0 = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, ab, 0)
	a = m.M
	if a0 != 0 {
		s = a0
		goto s
	}
	a1 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		I = a1
		goto m
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	I = a3
	goto m
R:
	cI = m.Env.PyObject_GetAttr(m, d, bh)
	a = m.M
	g = cI
	goto S
T:
	cJ = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[65])))
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bk == 0 {
		goto ai
	}
	cL = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, g, bj)
	a = m.M
	k = cL
aj:
	if k != 0 {
		goto ak
	}
	D = g
	E = c
	F = 333
	goto i
ai:
	cM = m.Env.PyObject_GetAttr(m, g, bj)
	a = m.M
	k = cM
	goto aj
ak:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cN = m.G1
	ao = 333
	ad = m.Env.PyObject_Str(m, k)
	a = m.M
	if ad == 0 {
		J = k
		K = ao
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[66])))
	cP = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cQ = m.G27
	if cP == cQ {
		e = ad
		goto al
	}
	bn = Fn3404(m, ad, cO)
	a = m.M
	if bn == 0 {
		J = k
		K = ao
		goto e
	}
	e = bn
al:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto C
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	cR = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[56])))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if br == 0 {
		goto am
	}
	cT = m.T0[br].(func(*base.Module, int32, int32) int32)(m, d, bq)
	a = m.M
	h = cT
an:
	if h != 0 {
		goto ao
	}
	D = e
	E = c
	F = 334
	goto i
am:
	cU = m.Env.PyObject_GetAttr(m, d, bq)
	a = m.M
	h = cU
	goto an
ao:
	cV = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[67])))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if bt == 0 {
		goto ap
	}
	cX = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, h, bs)
	a = m.M
	t = cX
aq:
	if t != 0 {
		goto ar
	}
	u = e
	n = h
	v = c
	w = aa
	x = 334
	goto b
ap:
	cY = m.Env.PyObject_GetAttr(m, h, bs)
	a = m.M
	t = cY
	goto aq
ar:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto D
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	cZ = m.G1
	ae = m.Env.PyObject_Str(m, t)
	a = m.M
	if ae == 0 {
		goto E
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[66])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	c2 = m.G27
	if c1 == c2 {
		i = ae
		goto as
	}
	bw = Fn3404(m, ae, c0)
	a = m.M
	if bw == 0 {
		goto E
	}
	i = bw
as:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto F
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[68])))
	l = m.Env.PyUnicode_Join(m, c4, c)
	a = m.M
	if l != 0 {
		goto at
	}
	u = e
	n = i
	v = c
	w = aa
	x = 335
	goto b
E:
	N = e
	O = c
	P = t
	Q = 334
	goto l
at:
	ap = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	bA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	da = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aq = 25
	ar = 31
	as = 2
	at = 7
	bB = *(*int32)(unsafe.Add(a, uint32(l)+16))
	af = Fn3405(m, b+80, 6, c8+c9+da+3, bA<<(uint(aq)%32)>>(uint(ar)%32)+int32(uint32(bA)>>(uint(as)%32))&at|(bz<<(uint(aq)%32)>>(uint(ar)%32)+int32(uint32(bz)>>(uint(as)%32))&at)|(bB<<(uint(aq)%32)>>(uint(ar)%32)+int32(uint32(bB)>>(uint(as)%32))&at))
	a = m.M
	if af == 0 {
		u = e
		n = i
		v = c
		w = l
		x = ao
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto H
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		y = af
		z = c
		goto c
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		y = af
		z = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	y = af
	z = c
	goto c
}
func Fn3689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cc, b, an, cd, P, Q, ao, R, ce, cf, ap, cg, aq, ch, ar, S int32
	var ci, C, cj, ck, cl, D, as, at, T, au, cm, av, cn, aw, f, co int32
	var ax, c, cp, ay, cq, E, cr, cs, ct, F, az, aA, aB, cu, k, cv int32
	var cw, cx, cy, aC, aD, aE, aF, cz, cA, cB, cC, aG, aH, aI, aJ, aK int32
	var cD, cE, cF, cG, aL, aM, cH, G, cI, aN, cJ, cK, o, aO, cL, U int32
	var cM, w, aP, aQ, cN, cO, cP, aR, cQ, aS, cR, cS, n, aT, aU, cT int32
	var V, cU, x, aV, aW, cV, cW, cX, aX, t, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, u, a8, a9, ba, bb, bc, bd, be, v, cY, W, p int32
	var cZ, bf, X, bg, Y, bh, c0, q, g, h, Z, bi, aa, c1, r, bj int32
	var c2, c3, H, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, c4, e, c5, s, c6, l, c7, c8, c9, y, ab, ac int32
	var bB, bC, ad, ae, bD, af, da, ag, bE, db, bF, ah, bG, ai, aj, bH int32
	var bI, ak, bJ, dc, j, I, dd, de, bK, J, bL, bM, bN, df, bO, dg int32
	var bP, K, bQ, bR, bS, bT, dh, bU, di, bV, dj, dk, bW, L, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, z, A, b5, b6, al, am, i, b7, d, N int32
	var b8, b9, O, ca, cb, B int32
	var dl int64
	_, _ = cl, ct
	cc = m.G0
	b = cc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	an = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	dl = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	if l3 == 0 {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto g
	}
	if P == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 14345
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 125320
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, E+124861, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	aB = m.G1
	Fn3457(m, aB+14311, 655, aB+4472)
	a = m.M
	B = 0
e:
	m.G0 = b + 80
	return B
z:
	if k != 0 {
		goto T
	}
	i = 657
a:
	b7 = m.G1
	Fn3457(m, b7+14311, i, b7+4472)
	a = m.M
	d = 0
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		goto i
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		B = d
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ca {
		B = d
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cb
	if cb != 0 {
		B = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	B = d
	goto e
U:
	cu = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	k = cu
	goto z
j:
	co = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[74])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if ay == 0 {
		goto U
	}
	cq = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	k = cq
	goto z
x:
	if l2 != 1 {
		goto S
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	cm = m.G18
	av = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < av {
		goto W
	}
	cn = m.G18
	*(*int32)(unsafe.Add(a, uint32(cn))) = av + 1
W:
	aw = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	f = aw
	goto j
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
y:
	R = 0
	ce = m.G1
	cf = Fn3584(m, l3, l1+l2<<2, b+56, R, b+72, l2, P, ce+14345, R)
	a = m.M
	if cf < R {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap != 0 {
		S = ap
		goto X
	}
	cg = m.G18
	aq = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aq {
		goto Y
	}
	ch = m.G18
	*(*int32)(unsafe.Add(a, uint32(ch))) = aq + 1
Y:
	ar = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	S = ar
X:
	if l2 != 0 {
		f = S
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ci != 0 {
		f = S
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 14345
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 125320
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, C+124861, b+32)
	a = m.M
	goto g
R:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	goto y
T:
	cv = m.G18
	if k == cv {
		goto A
	}
	cw = m.G17
	if k == cw {
		goto A
	}
	cx = m.G5
	if k != cx {
		goto aa
	}
A:
	cy = m.G18
	aD = base.B2i32(k == cy)
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto B
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if aD == 0 {
		goto C
	}
	cz = m.G18
	if f == cz {
		goto D
	}
	cA = m.G17
	if f == cA {
		goto D
	}
	cB = m.G5
	if f != cB {
		goto ac
	}
D:
	cC = m.G18
	aH = base.B2i32(f == cC)
ad:
	if aH != 0 {
		goto C
	}
	aI = m.G18
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		d = aI
		goto b
	}
	aK = m.G18
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	d = aK
	goto b
k:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	i = am
	goto a
l:
	b5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b5 {
		i = A
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b6
	if b6 != 0 {
		i = A
		goto a
	}
	al = z
	am = A
	goto k
aa:
	aC = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= aC {
		aD = aC
		goto ab
	}
	z = k
	A = 657
	goto l
C:
	cD = m.G18
	if f == cD {
		goto E
	}
	cE = m.G17
	if f == cE {
		goto E
	}
	cF = m.G5
	if f != cF {
		goto ae
	}
E:
	cG = m.G18
	aM = base.B2i32(f == cG)
af:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aM == 0 {
		goto ag
	}
	cI = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[75])))
	if G == 0 {
		goto ah
	}
	cJ = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	o = cJ
ai:
	if o != 0 {
		goto aj
	}
	i = 661
	goto a
ac:
	aG = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aG {
		aH = aG
		goto ad
	}
	i = 658
	goto a
ae:
	aL = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aL {
		aM = aL
		goto af
	}
	i = 660
	goto a
F:
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(v)+92))
	W = cY
ak:
	p = *(*int32)(unsafe.Add(a, uint32(W)))
	if p == 0 {
		goto al
	}
	cZ = m.G5
	if p != cZ {
		goto am
	}
al:
	bf = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if bf != 0 {
		W = bf
		goto ak
	}
	X = 0
	q = X
	g = X
	h = X
an:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		aa = Z
		goto ao
	}
	bi = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	aa = bi
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	c1 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[76])))
	if r == 0 {
		goto ap
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bj + 1
aq:
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[77])))
	H = m.Env.PyObject_VectorcallMethod(m, c3, b+56, int32(-2147483647), r)
	a = m.M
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
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if H == 0 {
		goto f
	}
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
	if h == 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto m
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if g == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	bw = m.G18
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		d = bw
		goto b
	}
	by = m.G18
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	d = by
	goto b
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto K
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if o != u {
		goto F
	}
	bc = m.G17
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		d = bc
		goto b
	}
	be = m.G17
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	d = be
	goto b
ag:
	cQ = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[78])))
	if G == 0 {
		goto ar
	}
	cR = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	n = cR
as:
	aT = 664
	if n == 0 {
		i = aT
		goto a
	}
	aU = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[79])))
	V = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[80])))
	cU = *(*int32)(unsafe.Add(a, uint32(V)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cT, V, cU)
	a = m.M
	if x == 0 {
		goto at
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		t = x
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aV + 1
	t = x
L:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto M
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto N
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	if n != t {
		goto F
	}
	a2 = m.G17
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		d = a2
		goto b
	}
	a4 = m.G17
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	d = a4
	goto b
ah:
	cK = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	o = cK
	goto ai
aj:
	aO = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[79])))
	U = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[80])))
	cM = *(*int32)(unsafe.Add(a, uint32(U)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cL, U, cM)
	a = m.M
	if w == 0 {
		goto au
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		u = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aP + 1
	u = w
	goto p
au:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto O
	}
	cN = m.G22
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, aQ, cO)
	a = m.M
	if cP != 0 {
		goto av
	}
	z = o
	A = 661
	goto l
O:
	aR = Fn3476(m, U)
	a = m.M
	if aR != 0 {
		u = aR
		goto p
	}
	z = o
	A = 661
	goto l
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
ar:
	cS = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	n = cS
	goto as
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		i = aT
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	a7 = 664
	if a6 != 0 {
		i = a7
		goto a
	}
	al = n
	am = a7
	goto k
at:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto aw
	}
	cV = m.G22
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, aW, cW)
	a = m.M
	if cX == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aX = Fn3476(m, V)
	a = m.M
	if aX == 0 {
		goto P
	}
	t = aX
	goto L
am:
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bg + 1
ax:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bh {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bh + 1
ay:
	c0 = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	q = p
	g = c0
	h = Y
	goto an
f:
	bA = *(*int32)(unsafe.Add(a, uint32(v)+88))
	if bA != 0 {
		goto az
	}
	e = 0
aA:
	c5 = m.G42
	s = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = m.G9
	if e == s {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(c6)))
	if e == l {
		goto q
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+84))
	if -1 < c8 {
		goto Q
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if c9&64 == 0 {
		goto Q
	}
	if s == 0 {
		goto aB
	}
	y = 1
	if e == s {
		j = y
		goto c
	}
	if e == l {
		j = y
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if ab != 0 {
		goto aC
	}
	ac = e
aD:
	if ac == 0 {
		goto aE
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	if bB != s {
		ac = bB
		goto aD
	}
	j = y
c:
	I = j
r:
	bK = I
aF:
	if bK == 0 {
		goto aG
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(v)+88))
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = bL
	if J == bL {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bM {
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bN
	if bN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	df = m.G17
	bO = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < bO {
		goto aH
	}
	dg = m.G17
	*(*int32)(unsafe.Add(a, uint32(dg))) = bO + 1
aH:
	bP = *(*int32)(unsafe.Add(a, uint32(v)+92))
	K = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = q
	if K == 0 {
		goto t
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bQ {
		goto t
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bR
	if bR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		goto u
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	dh = m.G17
	if g == 0 {
		d = dh
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	di = m.G17
	if 1073741823 < bU {
		d = di
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	dj = m.G17
	if bV != 0 {
		d = dj
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	dk = m.G17
	d = dk
	goto b
ap:
	if 1073741823 < aa {
		goto f
	}
	bz = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
az:
	c4 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	e = c4
	goto aA
aG:
	bW = *(*int32)(unsafe.Add(a, uint32(v)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = q
	if L == 0 {
		goto v
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		goto v
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	if h == 0 {
		goto w
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bZ {
		goto w
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b0
	if b0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	b1 = 667
	if g == 0 {
		i = b1
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		i = b1
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	b4 = 667
	if b3 == 0 {
		al = g
		am = b4
		goto k
	}
	i = b4
	goto a
Q:
	dd = m.Env.PyErr_GivenExceptionMatches(m, e, s)
	a = m.M
	if dd != 0 {
		goto q
	}
	de = m.Env.PyErr_GivenExceptionMatches(m, e, l)
	a = m.M
	bK = de
	goto aF
aB:
	bF = 1
	if e == l {
		j = bF
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if ah == 0 {
		goto aI
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if 1 <= bG {
		goto aJ
	}
	I = 0
	goto r
aE:
	da = m.G24
	if s == da {
		j = y
		goto c
	}
	ag = e
aK:
	if ag == 0 {
		goto aL
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	if bE != l {
		ag = bE
		goto aK
	}
	j = y
	goto c
aC:
	bC = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if !(1 <= bC) {
		I = 0
		goto r
	}
	ad = ab + 16
	ae = bC + -1
aM:
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = base.B2i32(bD == s) | base.B2i32(bD == l)
	if af != 0 {
		j = af
		goto c
	}
	if ae != 0 {
		ad = ad + 4
		ae = ae + -1
		goto aM
	}
	j = af
	goto c
aL:
	db = m.G24
	I = base.B2i32(l == db)
	goto r
aI:
	ak = e
aN:
	if ak == 0 {
		goto aO
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)+128))
	if bJ != l {
		ak = bJ
		goto aN
	}
	j = bF
	goto c
aJ:
	ai = ah + 16
	aj = bG + -1
aP:
	bH = *(*int32)(unsafe.Add(a, uint32(ai)))
	bI = base.B2i32(bH == l)
	if bH == l {
		j = bI
		goto c
	}
	if aj != 0 {
		ai = ai + 4
		aj = aj + -1
		goto aP
	}
	j = bI
	goto c
aO:
	dc = m.G24
	j = base.B2i32(l == dc)
	goto c
}
func Fn3712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, b, aA, cl, aa, ab, aB, ac, cm, cn, aC, co, aD, cp, aE, l int32
	var cq, I, cr, cs, ct, J, aF, aG, ad, aH, cu, aI, cv, aJ, cw, K int32
	var cx, cy, cz, L, aK, aL, aM, aN, N, O, ae, cA, cB, aO, d, y int32
	var z, A, aP, cC, af, cD, B, aQ, aR, cE, cF, cG, aS, s, cH, ag int32
	var t, cI, aT, ah, aU, ai, aV, cJ, P, e, f, aW, cK, aj, cL, C int32
	var aX, aY, cM, cN, cO, aZ, h, ak, a0, al, cP, u, a1, cQ, cR, p int32
	var a2, a3, a4, a5, cS, a6, cT, a7, cU, cV, x, a8, a9, cW, cX, D int32
	var E, ba, bb, am, an, bc, bd, Q, q, R, v, be, F, bf, bg, bh int32
	var bi, bj, bk, bl, S, bm, bn, bo, bp, bq, br, ao, bs, r, bt, bu int32
	var bv, bw, bx, cY, c, cZ, w, c0, j, c1, c2, c3, G, ap, aq, by int32
	var bz, ar, as, bA, at, c4, au, bB, c5, bC, av, bD, aw, ax, bE, bF int32
	var ay, bG, c6, i, T, c7, c8, bH, U, bI, bJ, bK, c9, bL, da, bM int32
	var V, bN, bO, bP, bQ, db, bR, dc, bS, dd, de, bT, W, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, n, df, b2, dg, b3, dh, di, k, X, b4, b5 int32
	var dj, dk, b6, b7, az, b8, b9, ca, cb, cc, cd, ce, o, cf, g, Y int32
	var cg, ch, Z, ci, cj, H int32
	var dl int64
	_, _ = ct, cz
	ck = m.G0
	b = ck - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aA = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cl
	dl = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	if l3 == 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto i
	}
	if aa == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 39613
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 125320
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, K+124861, b)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	aM = m.G1
	Fn3457(m, aM+39600, 873, aM+4472)
	a = m.M
	H = 0
g:
	m.G0 = b + 80
	return H
b:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cg {
		goto k
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ch
	if ch != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		H = g
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ci {
		H = g
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cj
	if cj != 0 {
		H = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	H = g
	goto g
c:
	cf = m.G1
	Fn3457(m, cf+39600, o, cf+4472)
	a = m.M
	g = 0
	goto b
e:
	if y == 0 {
		goto O
	}
	aP = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[79])))
	af = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[81])))
	cD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cC, af, cD)
	a = m.M
	if B == 0 {
		goto P
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		n = B
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ + 1
	n = B
z:
	df = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[82])))
	dg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if b3 == 0 {
		goto Q
	}
	dh = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, n, b2)
	a = m.M
	k = dh
R:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if k == 0 {
		goto S
	}
	if 1073741823 < X {
		goto A
	}
	b4 = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b5 + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	b6 = m.Env.PyObject_VectorcallMethod(m, dk, b+56, int32(-2147483646), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto l
	}
	az = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		b9 = az
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto l
	}
	b9 = b8
U:
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ca
	if ca != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if b6 != 0 {
		g = b6
		goto b
	}
	o = 878
	goto c
B:
	aN = m.G18
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = b + 60
	ae = base.B2i32(l == aN)
	if l == aN {
		d = N
		y = ae
		z = l
		A = O
		goto e
	}
	cA = m.G17
	if l == cA {
		d = N
		y = ae
		z = l
		A = O
		goto e
	}
	cB = m.G5
	if l == cB {
		d = N
		y = ae
		z = l
		A = O
		goto e
	}
	aO = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= aO {
		d = N
		y = aO
		z = l
		A = O
		goto e
	}
	o = 877
	goto c
x:
	if l2 != 1 {
		goto N
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aH {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	cu = m.G18
	aI = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aI {
		goto W
	}
	cv = m.G18
	*(*int32)(unsafe.Add(a, uint32(cv))) = aI + 1
W:
	aJ = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	cw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = cw
	y = 1
	z = aJ
	A = b + 60
	goto e
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto f
y:
	ac = 0
	cm = m.G1
	cn = Fn3584(m, l3, l1+l2<<2, b+56, ac, b+72, l2, aa, cm+39613, ac)
	a = m.M
	if cn < ac {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC != 0 {
		l = aC
		goto X
	}
	co = m.G18
	aD = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aD {
		goto Y
	}
	cp = m.G18
	*(*int32)(unsafe.Add(a, uint32(cp))) = aD + 1
Y:
	aE = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	l = aE
X:
	if l2 != 0 {
		goto B
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cq != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 39613
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 125320
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, I+124861, b+32)
	a = m.M
	goto i
M:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	goto y
C:
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	o = cd
	goto c
O:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ag = cH
aa:
	t = *(*int32)(unsafe.Add(a, uint32(ag)))
	if t == 0 {
		goto ab
	}
	cI = m.G5
	if t != cI {
		goto ac
	}
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if aT != 0 {
		ag = aT
		goto aa
	}
	ah = 0
	P = ah
	e = ah
	f = ah
ad:
	aW = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[79])))
	aj = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[84])))
	cL = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cK, aj, cL)
	a = m.M
	if C == 0 {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		h = C
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aX + 1
	h = C
D:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		al = ak
		goto af
	}
	a0 = ak + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	al = a0
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	cP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[76])))
	if u == 0 {
		goto ag
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a1 + 1
ah:
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[85])))
	p = m.Env.PyObject_VectorcallMethod(m, cR, b+56, int32(-2147483647), u)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if p != 0 {
		goto ai
	}
	r = 0
h:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto G
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if r == 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bw
	if bw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bx = *(*int32)(unsafe.Add(a, uint32(s)+88))
	if bx != 0 {
		goto aj
	}
	c = 0
ak:
	cZ = m.G42
	w = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = m.G9
	if c == w {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(c0)))
	if c == j {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+84))
	if -1 < c2 {
		goto H
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if c3&64 == 0 {
		goto H
	}
	if w == 0 {
		goto al
	}
	G = 1
	if c == w {
		i = G
		goto a
	}
	if c == j {
		i = G
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ap != 0 {
		goto am
	}
	aq = c
an:
	if aq == 0 {
		goto ao
	}
	by = *(*int32)(unsafe.Add(a, uint32(aq)+128))
	if by != w {
		aq = by
		goto an
	}
	i = G
a:
	T = i
n:
	bH = T
ap:
	if bH == 0 {
		goto aq
	}
m:
	U = *(*int32)(unsafe.Add(a, uint32(s)+88))
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = bI
	if U == bI {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bJ {
		goto o
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bK
	if bK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	c9 = m.G17
	bL = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < bL {
		goto ar
	}
	da = m.G17
	*(*int32)(unsafe.Add(a, uint32(da))) = bL + 1
ar:
	bM = *(*int32)(unsafe.Add(a, uint32(s)+92))
	V = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = P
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
	if f == 0 {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	db = m.G17
	if e == 0 {
		g = db
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	dc = m.G17
	if 1073741823 < bR {
		g = dc
		goto b
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	dd = m.G17
	if bS != 0 {
		g = dd
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	de = m.G17
	g = de
	goto b
P:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto I
	}
	cE = m.G22
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aR, cF)
	a = m.M
	if cG != 0 {
		goto as
	}
	o = 878
	goto c
I:
	aS = Fn3476(m, af)
	a = m.M
	if aS != 0 {
		n = aS
		goto z
	}
	o = 878
	goto c
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ac:
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aU + 1
at:
	ai = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aV + 1
au:
	cJ = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	P = t
	e = cJ
	f = ai
	goto ad
ae:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto av
	}
	cM = m.G22
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, aY, cN)
	a = m.M
	if cO == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aZ = Fn3476(m, aj)
	a = m.M
	if aZ == 0 {
		goto d
	}
	h = aZ
	goto D
ag:
	ao = 0
	if 1073741823 < al {
		r = ao
		goto h
	}
	bs = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		r = ao
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = ao
	goto h
ai:
	cS = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[86])))
	cT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if a7 == 0 {
		goto aw
	}
	cU = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, p, a6)
	a = m.M
	x = cU
ax:
	if x == 0 {
		r = p
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = m.G12
	if cW == cX {
		goto ay
	}
	Q = -2147483647
	q = 0
	R = A
	v = h
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	be = 0
	F = Fn3468(m, v, R, Q, be)
	a = m.M
	if q == be {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto L
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	if bk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	if F == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = P
	if S == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bm {
		goto t
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bn
	if bn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if e == 0 {
		g = F
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		g = F
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		g = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = F
	goto b
aw:
	cV = m.Env.PyObject_GetAttr(m, p, a6)
	a = m.M
	x = cV
	goto ax
ay:
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ba + 1
az:
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bb + 1
aA:
	am = 2
	an = b + 56
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		Q = am
		q = E
		R = an
		v = D
		goto r
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		Q = am
		q = E
		R = an
		v = D
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	Q = am
	q = E
	R = an
	v = D
	goto r
aj:
	cY = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	c = cY
	goto ak
aq:
	bT = *(*int32)(unsafe.Add(a, uint32(s)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = P
	if W == 0 {
		goto v
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto v
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	bY = 880
	if e == 0 {
		o = bY
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		o = bY
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	b1 = 880
	if b0 == 0 {
		cd = b1
		ce = e
		goto C
	}
	o = b1
	goto c
H:
	c7 = m.Env.PyErr_GivenExceptionMatches(m, c, w)
	a = m.M
	if c7 != 0 {
		goto m
	}
	c8 = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	bH = c8
	goto ap
al:
	bC = 1
	if c == j {
		i = bC
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if av == 0 {
		goto aB
	}
	bD = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if 1 <= bD {
		goto aC
	}
	T = 0
	goto n
ao:
	c4 = m.G24
	if w == c4 {
		i = G
		goto a
	}
	au = c
aD:
	if au == 0 {
		goto aE
	}
	bB = *(*int32)(unsafe.Add(a, uint32(au)+128))
	if bB != j {
		au = bB
		goto aD
	}
	i = G
	goto a
am:
	bz = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if !(1 <= bz) {
		T = 0
		goto n
	}
	ar = ap + 16
	as = bz + -1
aF:
	bA = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = base.B2i32(bA == w) | base.B2i32(bA == j)
	if at != 0 {
		i = at
		goto a
	}
	if as != 0 {
		ar = ar + 4
		as = as + -1
		goto aF
	}
	i = at
	goto a
aE:
	c5 = m.G24
	T = base.B2i32(j == c5)
	goto n
aB:
	ay = c
aG:
	if ay == 0 {
		goto aH
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bG != j {
		ay = bG
		goto aG
	}
	i = bC
	goto a
aC:
	aw = av + 16
	ax = bD + -1
aI:
	bE = *(*int32)(unsafe.Add(a, uint32(aw)))
	bF = base.B2i32(bE == j)
	if bE == j {
		i = bF
		goto a
	}
	if ax != 0 {
		aw = aw + 4
		ax = ax + -1
		goto aI
	}
	i = bF
	goto a
aH:
	c6 = m.G24
	i = base.B2i32(j == c6)
	goto a
Q:
	di = m.Env.PyObject_GetAttr(m, n, b2)
	a = m.M
	k = di
	goto R
S:
	if !(X <= 1073741823) {
		o = 878
		goto c
	}
	cb = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	cc = 878
	if cb != 0 {
		o = cc
		goto c
	}
	cd = cc
	ce = n
	goto C
}
func Fn3713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, b, aA, cl, aa, ab, aB, ac, cm, cn, aC, co, aD, cp, aE, l int32
	var cq, I, cr, cs, ct, J, aF, aG, ad, aH, cu, aI, cv, aJ, cw, K int32
	var cx, cy, cz, L, aK, aL, aM, aN, N, O, ae, cA, cB, aO, d, y int32
	var z, A, aP, cC, af, cD, B, aQ, aR, cE, cF, cG, aS, s, cH, ag int32
	var t, cI, aT, ah, aU, ai, aV, cJ, P, e, f, aW, cK, aj, cL, C int32
	var aX, aY, cM, cN, cO, aZ, h, ak, a0, al, cP, u, a1, cQ, cR, p int32
	var a2, a3, a4, a5, cS, a6, cT, a7, cU, cV, x, a8, a9, cW, cX, D int32
	var E, ba, bb, am, an, bc, bd, Q, q, R, v, be, F, bf, bg, bh int32
	var bi, bj, bk, bl, S, bm, bn, bo, bp, bq, br, ao, bs, r, bt, bu int32
	var bv, bw, bx, cY, c, cZ, w, c0, j, c1, c2, c3, G, ap, aq, by int32
	var bz, ar, as, bA, at, c4, au, bB, c5, bC, av, bD, aw, ax, bE, bF int32
	var ay, bG, c6, i, T, c7, c8, bH, U, bI, bJ, bK, c9, bL, da, bM int32
	var V, bN, bO, bP, bQ, db, bR, dc, bS, dd, de, bT, W, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, n, df, b2, dg, b3, dh, di, k, X, b4, b5 int32
	var dj, dk, b6, b7, az, b8, b9, ca, cb, cc, cd, ce, o, cf, g, Y int32
	var cg, ch, Z, ci, cj, H int32
	var dl int64
	_, _ = ct, cz
	ck = m.G0
	b = ck - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aA = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cl
	dl = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	if l3 == 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto i
	}
	if aa == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 65512
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 125320
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, K+124861, b)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	aM = m.G1
	Fn3457(m, aM+65499, 884, aM+4472)
	a = m.M
	H = 0
g:
	m.G0 = b + 80
	return H
b:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cg {
		goto k
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ch
	if ch != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		H = g
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ci {
		H = g
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cj
	if cj != 0 {
		H = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	H = g
	goto g
c:
	cf = m.G1
	Fn3457(m, cf+65499, o, cf+4472)
	a = m.M
	g = 0
	goto b
e:
	if y == 0 {
		goto O
	}
	aP = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[79])))
	af = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[81])))
	cD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cC, af, cD)
	a = m.M
	if B == 0 {
		goto P
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		n = B
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ + 1
	n = B
z:
	df = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[82])))
	dg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if b3 == 0 {
		goto Q
	}
	dh = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, n, b2)
	a = m.M
	k = dh
R:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if k == 0 {
		goto S
	}
	if 1073741823 < X {
		goto A
	}
	b4 = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b5 + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	b6 = m.Env.PyObject_VectorcallMethod(m, dk, b+56, int32(-2147483646), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto l
	}
	az = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		b9 = az
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto l
	}
	b9 = b8
U:
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ca
	if ca != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if b6 != 0 {
		g = b6
		goto b
	}
	o = 890
	goto c
B:
	aN = m.G18
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = b + 60
	ae = base.B2i32(l == aN)
	if l == aN {
		d = N
		y = ae
		z = l
		A = O
		goto e
	}
	cA = m.G17
	if l == cA {
		d = N
		y = ae
		z = l
		A = O
		goto e
	}
	cB = m.G5
	if l == cB {
		d = N
		y = ae
		z = l
		A = O
		goto e
	}
	aO = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= aO {
		d = N
		y = aO
		z = l
		A = O
		goto e
	}
	o = 889
	goto c
x:
	if l2 != 1 {
		goto N
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aH {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	cu = m.G18
	aI = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aI {
		goto W
	}
	cv = m.G18
	*(*int32)(unsafe.Add(a, uint32(cv))) = aI + 1
W:
	aJ = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	cw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = cw
	y = 1
	z = aJ
	A = b + 60
	goto e
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto f
y:
	ac = 0
	cm = m.G1
	cn = Fn3584(m, l3, l1+l2<<2, b+56, ac, b+72, l2, aa, cm+65512, ac)
	a = m.M
	if cn < ac {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC != 0 {
		l = aC
		goto X
	}
	co = m.G18
	aD = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aD {
		goto Y
	}
	cp = m.G18
	*(*int32)(unsafe.Add(a, uint32(cp))) = aD + 1
Y:
	aE = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	l = aE
X:
	if l2 != 0 {
		goto B
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cq != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 65512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 125320
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, I+124861, b+32)
	a = m.M
	goto i
M:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	goto y
C:
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	o = cd
	goto c
O:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ag = cH
aa:
	t = *(*int32)(unsafe.Add(a, uint32(ag)))
	if t == 0 {
		goto ab
	}
	cI = m.G5
	if t != cI {
		goto ac
	}
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if aT != 0 {
		ag = aT
		goto aa
	}
	ah = 0
	P = ah
	e = ah
	f = ah
ad:
	aW = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[79])))
	aj = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[88])))
	cL = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cK, aj, cL)
	a = m.M
	if C == 0 {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		h = C
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aX + 1
	h = C
D:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		al = ak
		goto af
	}
	a0 = ak + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	al = a0
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	cP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[76])))
	if u == 0 {
		goto ag
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a1 + 1
ah:
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[85])))
	p = m.Env.PyObject_VectorcallMethod(m, cR, b+56, int32(-2147483647), u)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if p != 0 {
		goto ai
	}
	r = 0
h:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto G
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if r == 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bw
	if bw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bx = *(*int32)(unsafe.Add(a, uint32(s)+88))
	if bx != 0 {
		goto aj
	}
	c = 0
ak:
	cZ = m.G42
	w = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = m.G9
	if c == w {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(c0)))
	if c == j {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+84))
	if -1 < c2 {
		goto H
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if c3&64 == 0 {
		goto H
	}
	if w == 0 {
		goto al
	}
	G = 1
	if c == w {
		i = G
		goto a
	}
	if c == j {
		i = G
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ap != 0 {
		goto am
	}
	aq = c
an:
	if aq == 0 {
		goto ao
	}
	by = *(*int32)(unsafe.Add(a, uint32(aq)+128))
	if by != w {
		aq = by
		goto an
	}
	i = G
a:
	T = i
n:
	bH = T
ap:
	if bH == 0 {
		goto aq
	}
m:
	U = *(*int32)(unsafe.Add(a, uint32(s)+88))
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = bI
	if U == bI {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bJ {
		goto o
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bK
	if bK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	c9 = m.G17
	bL = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < bL {
		goto ar
	}
	da = m.G17
	*(*int32)(unsafe.Add(a, uint32(da))) = bL + 1
ar:
	bM = *(*int32)(unsafe.Add(a, uint32(s)+92))
	V = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = P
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
	if f == 0 {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	db = m.G17
	if e == 0 {
		g = db
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	dc = m.G17
	if 1073741823 < bR {
		g = dc
		goto b
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	dd = m.G17
	if bS != 0 {
		g = dd
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	de = m.G17
	g = de
	goto b
P:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto I
	}
	cE = m.G22
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aR, cF)
	a = m.M
	if cG != 0 {
		goto as
	}
	o = 890
	goto c
I:
	aS = Fn3476(m, af)
	a = m.M
	if aS != 0 {
		n = aS
		goto z
	}
	o = 890
	goto c
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ac:
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aU + 1
at:
	ai = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aV + 1
au:
	cJ = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	P = t
	e = cJ
	f = ai
	goto ad
ae:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto av
	}
	cM = m.G22
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, aY, cN)
	a = m.M
	if cO == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aZ = Fn3476(m, aj)
	a = m.M
	if aZ == 0 {
		goto d
	}
	h = aZ
	goto D
ag:
	ao = 0
	if 1073741823 < al {
		r = ao
		goto h
	}
	bs = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		r = ao
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = ao
	goto h
ai:
	cS = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[86])))
	cT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if a7 == 0 {
		goto aw
	}
	cU = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, p, a6)
	a = m.M
	x = cU
ax:
	if x == 0 {
		r = p
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = m.G12
	if cW == cX {
		goto ay
	}
	Q = -2147483647
	q = 0
	R = A
	v = h
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	be = 0
	F = Fn3468(m, v, R, Q, be)
	a = m.M
	if q == be {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto L
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	if bk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	if F == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = P
	if S == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bm {
		goto t
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bn
	if bn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if e == 0 {
		g = F
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		g = F
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		g = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = F
	goto b
aw:
	cV = m.Env.PyObject_GetAttr(m, p, a6)
	a = m.M
	x = cV
	goto ax
ay:
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ba + 1
az:
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bb + 1
aA:
	am = 2
	an = b + 56
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		Q = am
		q = E
		R = an
		v = D
		goto r
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		Q = am
		q = E
		R = an
		v = D
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	Q = am
	q = E
	R = an
	v = D
	goto r
aj:
	cY = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	c = cY
	goto ak
aq:
	bT = *(*int32)(unsafe.Add(a, uint32(s)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = P
	if W == 0 {
		goto v
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto v
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	bY = 892
	if e == 0 {
		o = bY
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		o = bY
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	b1 = 892
	if b0 == 0 {
		cd = b1
		ce = e
		goto C
	}
	o = b1
	goto c
H:
	c7 = m.Env.PyErr_GivenExceptionMatches(m, c, w)
	a = m.M
	if c7 != 0 {
		goto m
	}
	c8 = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	bH = c8
	goto ap
al:
	bC = 1
	if c == j {
		i = bC
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if av == 0 {
		goto aB
	}
	bD = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if 1 <= bD {
		goto aC
	}
	T = 0
	goto n
ao:
	c4 = m.G24
	if w == c4 {
		i = G
		goto a
	}
	au = c
aD:
	if au == 0 {
		goto aE
	}
	bB = *(*int32)(unsafe.Add(a, uint32(au)+128))
	if bB != j {
		au = bB
		goto aD
	}
	i = G
	goto a
am:
	bz = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if !(1 <= bz) {
		T = 0
		goto n
	}
	ar = ap + 16
	as = bz + -1
aF:
	bA = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = base.B2i32(bA == w) | base.B2i32(bA == j)
	if at != 0 {
		i = at
		goto a
	}
	if as != 0 {
		ar = ar + 4
		as = as + -1
		goto aF
	}
	i = at
	goto a
aE:
	c5 = m.G24
	T = base.B2i32(j == c5)
	goto n
aB:
	ay = c
aG:
	if ay == 0 {
		goto aH
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bG != j {
		ay = bG
		goto aG
	}
	i = bC
	goto a
aC:
	aw = av + 16
	ax = bD + -1
aI:
	bE = *(*int32)(unsafe.Add(a, uint32(aw)))
	bF = base.B2i32(bE == j)
	if bE == j {
		i = bF
		goto a
	}
	if ax != 0 {
		aw = aw + 4
		ax = ax + -1
		goto aI
	}
	i = bF
	goto a
aH:
	c6 = m.G24
	i = base.B2i32(j == c6)
	goto a
Q:
	di = m.Env.PyObject_GetAttr(m, n, b2)
	a = m.M
	k = di
	goto R
S:
	if !(X <= 1073741823) {
		o = 890
		goto c
	}
	cb = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	cc = 890
	if cb != 0 {
		o = cc
		goto c
	}
	cd = cc
	ce = n
	goto C
}
func Fn3751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b1, b, am, b2, U, V, an, W, ao, X, b3, b4, ap, b5, aq, b6 int32
	var ar, Y, b7, z, b8, b9, ca, A, as, at, B, au, Z, aa, av, cb int32
	var aw, cc, ax, h, cd, ay, u, ce, ab, k, cf, az, ac, p, cg, aA int32
	var aB, aC, ch, ci, cj, C, aD, aE, aF, aG, ad, aH, ck, l, c, d int32
	var aI, aJ, cl, ae, cm, v, aK, aL, cn, co, cp, aM, g, cq, aN, cr int32
	var aO, cs, ct, e, aP, aQ, cu, cv, q, r, aR, aS, af, ag, aT, aU int32
	var i, n, D, E, aV, w, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, x, F, a9, ba, f, bb, G, bc, bd, be, bf, bg, H int32
	var bh, bi, bj, bk, cw, I, o, j, cx, bl, cy, cz, cA, cB, cC, ah int32
	var bm, bn, ai, cD, bo, aj, bp, cE, cF, ak, bq, cG, cH, cI, cJ, br int32
	var bs, cK, cL, cM, cN, al, s, bt, J, bu, bv, bw, bx, by, bz, K int32
	var bA, bB, L, bC, bD, N, bE, bF, bG, O, bH, bI, P, bJ, bK, Q int32
	var bL, bM, bN, R, bO, bP, bQ, bR, bS, bT, bU, bV, bW, t, S, bX int32
	var bY, T, bZ, b0, y int32
	var cO int64
	_, _, _ = ca, cg, cj
	b1 = m.G0
	b = b1 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	am = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	cO = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cO
	if l3 == 0 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto h
	}
	if U == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 52591
	cg = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto T
	}
	aA = p + 6745
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 1 {
		goto V
	}
	aB = 2
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	if l2 < 1 {
		goto X
	}
	aC = p + 27635
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, p+124861, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	aF = m.G1
	Fn3457(m, aF+52578, 1239, aF+4472)
	a = m.M
	y = 0
e:
	m.G0 = b + 96
	return y
G:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[79])))
	ae = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[81])))
	cm = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cl, ae, cm)
	a = m.M
	if v == aI {
		goto Z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		g = v
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
	g = v
H:
	cq = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[91])))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aO == 0 {
		goto aa
	}
	cs = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, g, aN)
	a = m.M
	e = cs
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	if e == 0 {
		f = g
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto I
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cv = m.G12
	if cu == cv {
		goto ac
	}
	i = 0
	n = e
	D = b + 60
	E = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	aV = 0
	w = Fn3468(m, n, D, E, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	if i == aV {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto J
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	if w == a0 {
		goto ad
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto K
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	if c == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 == 0 {
		goto L
	}
b:
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		t = bU
		goto M
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	t = bW
M:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto n
	}
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		goto n
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bY
	if bY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		y = t
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bZ {
		y = t
		goto e
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b0
	if b0 != 0 {
		y = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	y = t
	goto e
ae:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aG + 1
af:
	ad = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH + 1
ag:
	ck = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	l = k
	c = ad
	d = ck
	goto G
f:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(u)+92))
	ab = ce
ah:
	k = *(*int32)(unsafe.Add(a, uint32(ab)))
	if k == 0 {
		goto ai
	}
	cf = m.G5
	if k != cf {
		goto ae
	}
ai:
	az = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if az != 0 {
		ab = az
		goto ah
	}
	ac = 0
	l = ac
	c = ac
	d = ac
	goto G
D:
	switch l2 + -1 {
	case 0:
		Z = 0
		goto N
	case 1:
		goto aj
	default:
		goto S
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
E:
	X = 0
	b3 = m.G1
	b4 = Fn3584(m, l3, l1+l2<<2, b+56, X, b+72, l2, U, b3+52591, X)
	a = m.M
	if b4 < X {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap != 0 {
		Y = ap
		goto ak
	}
	b5 = m.G17
	aq = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aq {
		goto al
	}
	b6 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b6))) = aq + 1
al:
	ar = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	Y = ar
ak:
	if l2 != 0 {
		h = Y
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b7 != 0 {
		h = Y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 52591
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 125320
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, z+124861, b+32)
	a = m.M
	goto h
F:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	goto E
R:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	goto F
N:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	if Z != 0 {
		h = Z
		goto f
	}
	cb = m.G17
	aw = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aw {
		goto ap
	}
	cc = m.G17
	*(*int32)(unsafe.Add(a, uint32(cc))) = aw + 1
ap:
	ax = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	h = ax
	goto f
aj:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < au {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = au + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	Z = B
	goto N
T:
	aA = p + 7219
	goto U
V:
	aB = 1
	goto W
X:
	aC = p + 125320
	goto Y
L:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
a:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == bb {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	if f == be {
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(u)+88))
	cw = m.G54
	I = 1245
	if bk == bj {
		s = I
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	j = *(*int32)(unsafe.Add(a, uint32(cw)))
	if o == j {
		goto r
	}
	cx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cx)+84))
	if bl&67108864 == 0 {
		goto ar
	}
	cy = Fn3474(m, o, j)
	a = m.M
	ak = cy
O:
	if ak == 0 {
		s = I
		goto c
	}
r:
	bq = m.G1
	Fn3457(m, bq+52578, 1245, bq+4472)
	a = m.M
	Fn3458(m, u, b+92, b+84, b+88)
	a = m.M
	cG = m.G18
	if h == cG {
		goto P
	}
	cH = m.G17
	if h == cH {
		goto P
	}
	cI = m.G5
	if h != cI {
		goto as
	}
P:
	cJ = m.G18
	bs = base.B2i32(h == cJ)
at:
	if bs != 0 {
		goto au
	}
	cK = m.Env.PyThreadState_Get(m)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn3496(m, cK, cL, cM, cN)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	s = 1248
c:
	bt = *(*int32)(unsafe.Add(a, uint32(u)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = l
	if J == 0 {
		goto s
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto s
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	if bv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	if c == 0 {
		goto t
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if d == 0 {
		goto u
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto u
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K == 0 {
		goto v
	}
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		goto v
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bB
	if bB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == 0 {
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		goto w
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bD
	if bD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto x
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	bG = m.G1
	Fn3457(m, bG+52578, s, bG+4472)
	a = m.M
	t = 0
	goto M
Z:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto Q
	}
	cn = m.G22
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aL, co)
	a = m.M
	if cp != 0 {
		goto av
	}
	f = 0
	goto a
Q:
	aM = Fn3476(m, ae)
	a = m.M
	if aM != 0 {
		g = aM
		goto H
	}
	f = 0
	goto a
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aa:
	ct = m.Env.PyObject_GetAttr(m, g, aN)
	a = m.M
	e = ct
	goto ab
ac:
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aR + 1
aw:
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aS + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	af = 2
	ag = b + 56
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		i = q
		n = r
		D = ag
		E = af
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		i = q
		n = r
		D = ag
		E = af
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = q
	n = r
	D = ag
	E = af
	goto j
ad:
	x = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if F == x {
		f = x
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		f = x
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		f = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	f = x
	goto a
au:
	O = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if O == 0 {
		goto y
	}
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bH {
		goto y
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bI
	if bI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto z
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		goto z
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bK
	if bK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q == 0 {
		goto A
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bL {
		goto A
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bM
	if bM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	bN = *(*int32)(unsafe.Add(a, uint32(u)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = l
	if R == 0 {
		goto B
	}
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bO {
		goto B
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bP
	if bP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	if c == 0 {
		goto C
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto C
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if d == 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto b
	}
	goto L
ar:
	cz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+84))
	if -1 < cA {
		goto g
	}
	if -1 < bl {
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if cB&1073741824 == 0 {
		goto g
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if cC&64 == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if ah == 0 {
		goto ay
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if bm < 1 {
		s = I
		goto c
	}
	bn = bm
	ai = ah + 16
az:
	cD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cD == j {
		goto r
	}
	bo = bn + -1
	if bo == 0 {
		s = I
		goto c
	}
	bn = bo
	ai = ai + 4
	goto az
g:
	cF = m.Env.PyErr_GivenExceptionMatches(m, o, j)
	a = m.M
	ak = cF
	goto O
ay:
	aj = o
aA:
	if aj == 0 {
		goto aB
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aj)+128))
	if bp != j {
		aj = bp
		goto aA
	}
	goto r
aB:
	cE = m.G24
	ak = base.B2i32(j == cE)
	goto O
as:
	br = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= br {
		bs = br
		goto at
	}
	s = 1247
	goto c
}
func Fn4309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, b, aj, bS, C, ak, Q, al, R, am, bT, bU, S, an, T, ao int32
	var D, bV, bW, bX, bY, bZ, ap, U, V, aq, b0, ar, as, W, q, r int32
	var b1, b2, b3, b4, at, b5, au, e, c, b6, av, b7, b8, h, aw, b9 int32
	var ca, ax, E, ay, cb, cc, cd, ce, az, aA, cf, cg, F, aB, aC, aD int32
	var aE, aF, ch, ci, G, aG, aH, aI, aJ, aK, aL, aM, aN, aO, H, cj int32
	var aP, ck, j, aQ, cl, cm, I, aR, aS, aT, aU, aV, aW, aX, cn, X int32
	var co, u, aY, aZ, cp, cq, cr, a0, f, cs, a1, ct, a2, cu, cv, g int32
	var a3, a4, a5, cw, a6, cx, cy, Y, cz, cA, a7, cB, a8, cC, cD, cE int32
	var cF, J, i, cG, Z, a9, cH, cI, ba, cJ, k, bb, cK, cL, K, bc int32
	var bd, be, bf, bg, bh, bi, bj, aa, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, v, ab, ac, ad, bv, bw, ae, af, ag, ah, bx, w, x int32
	var y, z, by, bz, l, n, o, bA, bB, bC, bD, bE, bF, d, bG, ai int32
	var bH, s, t, bI, bJ, p, L, bK, bL, A, N, cM, cN, cO, O, bM int32
	var bN, P, bO, bP, bQ, B int32
	var cP int64
	_, _ = bX, cO
	bR = m.G0
	b = bR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	cP = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	if l3 == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto o
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto p
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 23124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 27635
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, D+124861, b)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto i
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bP
	if bP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	bQ = m.G1
	Fn4121(m, bQ+23108, 874, bQ+3506)
	a = m.M
	B = 0
f:
	m.G0 = b + 80
	return B
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bN
	if bN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 23124
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 27635
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, N+124861, b+32)
	a = m.M
	goto d
P:
	A = q + 2
	goto b
Q:
	A = q + 3
	goto b
g:
	b5 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[94])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if av == 0 {
		goto R
	}
	b7 = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	h = b7
S:
	aw = 875
	if h == 0 {
		d = aw
		goto a
	}
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[95])))
	ax = Fn4239(m, h, ca)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if ax < 0 {
		goto T
	}
	if 1073741823 < E {
		goto q
	}
	ay = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if ax == 0 {
		goto U
	}
	cb = m.G18
	if e == cb {
		goto r
	}
	cc = m.G17
	if e == cc {
		goto r
	}
	cd = m.G5
	if e != cd {
		goto V
	}
r:
	ce = m.G18
	aO = base.B2i32(e == ce)
W:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if aO != 0 {
		goto X
	}
	if 1073741823 < H {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
Y:
	cj = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	aP = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ck
	j = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[97])))
	if j == 0 {
		goto Z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ + 1
aa:
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[98])))
	I = m.Env.PyObject_VectorcallMethod(m, cm, b+64, int32(-2147483645), j)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto s
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto t
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if I != 0 {
		goto ab
	}
	d = 877
a:
	bG = m.G1
	Fn4121(m, bG+23108, d, bG+3506)
	a = m.M
	ai = 0
	bH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bH == ai {
		p = ai
		goto j
	}
	s = ai
	t = bH
k:
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bI {
		p = s
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bJ
	if bJ != 0 {
		p = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = s
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		B = p
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bK {
		B = p
		goto f
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bL
	if bL != 0 {
		B = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = p
	goto f
u:
	ap = (2 - l2) & 3
	if ap == 0 {
		W = l2
		goto ac
	}
	U = l2
	V = b + 56 + l2<<2
	aq = ap
ad:
	b0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if b0 == 0 {
		A = U
		goto b
	}
	ar = U + 1
	as = aq + -1
	if as != 0 {
		U = ar
		V = V + 4
		aq = as
		goto ad
	}
	W = ar
ac:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = W
	r = b + 56 + W<<2
ae:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b1 == 0 {
		A = q
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b2 != 0 {
		goto af
	}
	A = q + 1
	goto b
M:
	bY = m.G1
	bZ = Fn4214(m, l3, ak, b+64, b+56, l2, C, bY+23124)
	a = m.M
	if bZ < 0 {
		goto d
	}
	goto u
o:
	if l2 != 2 {
		goto O
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto g
p:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	bT = m.G1
	bU = Fn4214(m, l3, ak, b+64, b+56, l2, C, bT+23124)
	a = m.M
	if bU < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
N:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto p
af:
	b3 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b3 == 0 {
		goto P
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b4 == 0 {
		goto Q
	}
	at = q + 4
	if at != 2 {
		q = at
		r = r + 16
		goto ae
	}
	goto g
R:
	b8 = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	h = b8
	goto S
v:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	d = bF
	goto a
h:
	if n == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if l == 0 {
		d = o
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		d = o
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		d = o
		goto a
	}
	bE = l
	bF = o
	goto v
m:
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		l = w
		n = y
		o = z
		goto h
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		l = w
		n = y
		o = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	l = w
	n = y
	o = z
	goto h
w:
	bx = 0
	w = bx
	x = c
	y = bx
	z = 879
	goto m
x:
	if af == 0 {
		l = ae
		n = ag
		o = ah
		goto h
	}
	w = ae
	x = af
	y = ag
	z = ah
	goto m
n:
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	ae = 0
	af = ab
	ag = ac
	ah = ad
	goto x
Z:
	bu = 0
	v = c
	ab = bu
	ac = bu
	ad = 877
	goto n
z:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	s = bt
	t = c
	goto k
T:
	if 1073741823 < E {
		d = aw
		goto a
	}
	aM = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	aN = 875
	if aM == 0 {
		bE = h
		bF = aN
		goto v
	}
	d = aN
	goto a
U:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, cg, b+64, int32(-2147483646), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if F != 0 {
		goto al
	}
	d = 882
	goto a
V:
	az = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= az {
		aO = az
		goto W
	}
	d = 876
	goto a
al:
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	G = m.Env.PyObject_VectorcallMethod(m, ci, b+64, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto C
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if G == 0 {
		d = 883
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aI {
		goto D
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ
	if aJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL < 1073741824 {
		bs = aL
		goto z
	}
	s = aK
	t = c
	goto k
c:
	bq = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741824 <= br {
		s = bq
		t = c
		goto k
	}
	bs = br
	goto z
E:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto c
X:
	if 1073741823 < H {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
an:
	aX = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[101])))
	X = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[102])))
	co = *(*int32)(unsafe.Add(a, uint32(X)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cn, X, co)
	a = m.M
	if u == 0 {
		goto ao
	}
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		f = u
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aY + 1
	f = u
F:
	cs = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[103])))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if a2 == 0 {
		goto ap
	}
	cu = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, f, a1)
	a = m.M
	g = cu
aq:
	if g != 0 {
		goto ar
	}
	v = f
	ab = c
	ac = 0
	ad = 879
	goto n
ab:
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aW
	if aW == 0 {
		bp = I
		goto E
	}
	goto c
ao:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto as
	}
	cp = m.G22
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_GivenExceptionMatches(m, aZ, cq)
	a = m.M
	if cr == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	a0 = Fn4134(m, X)
	a = m.M
	if a0 == 0 {
		goto w
	}
	f = a0
	goto F
ap:
	cv = m.Env.PyObject_GetAttr(m, f, a1)
	a = m.M
	g = cv
	goto aq
ar:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto G
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	a5 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cw
	a6 = b + 68
	cx = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[105])))
	cy = m.G27
	Y = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cx != Y {
		goto at
	}
	a7 = 24
au:
	cB = m.G27
	a8 = *(*int32)(unsafe.Add(a, uint32(cB+a7)))
	if a8 == 0 {
		goto H
	}
	cC = m.G27
	cD = m.T0[a8].(func(*base.Module, int32, int32, int32, int32) int32)(m, cC, a6, -2147483646, 0)
	a = m.M
	J = cD
av:
	if J != 0 {
		goto aw
	}
	w = 0
	x = c
	y = g
	z = 880
	goto m
H:
	cE = m.G27
	cF = m.Env.PyObject_VectorcallDict(m, cE, a6, int32(-2147483646), int32(0))
	a = m.M
	J = cF
	goto av
at:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+85)))
	if cz&8 == 0 {
		goto H
	}
	cA = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	a7 = cA
	goto au
aw:
	i = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if i == 0 {
		v = J
		ab = c
		ac = g
		ad = 880
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = J
	cG = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[104])))
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a9 {
		ba = Z
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a9 + 1
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[104])))
	ba = cI
ax:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cJ = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[97])))
	if k == 0 {
		bk = i
		bl = c
		bm = g
		goto ay
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bb + 1
az:
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[98])))
	K = m.Env.PyObject_VectorcallMethod(m, cL, b+64, int32(-2147483645), k)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto I
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto K
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto L
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	if K != 0 {
		goto aA
	}
	aa = 0
	bk = aa
	bl = aa
	bm = aa
ay:
	ae = bk
	af = bl
	ag = bm
	ah = 879
	goto x
aA:
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bo
	if bo != 0 {
		goto c
	}
	bp = K
	goto E
}
func Fn5138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aH, b, aI, A, B, L, aJ, aK, h, s, aL, aM, aN, t, N int32
	var e, O, aO, C, aP, p, P, u, aQ, aR, aS, Q, R, S, aT, aU int32
	var aV, T, U, f, aW, aX, D, E, V, W, X, Y, Z, q, n, aa int32
	var c, ab, ac, ad, ae, v, aY, aZ, a0, a1, af, ag, ah, ai, a2, aj int32
	var a3, ak, a4, a5, F, i, a6, G, j, a7, al, H, am, I, an, a8 int32
	var w, k, l, a9, ao, ba, ap, bb, bc, o, bd, be, bf, x, aq, ar int32
	var as, bg, J, at, bh, bi, au, av, y, aw, ax, ay, az, aA, aB, aC int32
	var aD, g, aE, d, z, aF, aG, r int32
	var bj int64
	_, _ = aN, aS
	K = 0
	aH = m.G0
	b = aH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	aI = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	if l3 == K {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 24382
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 125320
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, u+124861, b)
	a = m.M
c:
	U = m.G1
	Fn5020(m, U+24351, 291, U+1555)
	a = m.M
	r = 0
d:
	m.G0 = b + 64
	return r
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		r = d
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		r = d
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		r = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = d
	goto d
a:
	aE = m.G1
	Fn5020(m, aE+24351, g, aE+1555)
	a = m.M
	d = 0
	goto b
e:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = m.G12
	if aW == aX {
		goto t
	}
	Z = b + 60
	q = f
	n = 0
	aa = -2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	c = Fn5014(m, q, Z, aa)
	a = m.M
	if n == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	v = 300
	if c == 0 {
		g = v
		goto a
	}
	aY = m.G18
	if c == aY {
		goto n
	}
	aZ = m.G17
	if c == aZ {
		goto n
	}
	a0 = m.G5
	if c != a0 {
		goto v
	}
n:
	a1 = m.G18
	ag = base.B2i32(c == a1)
w:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if ag == 0 {
		goto x
	}
	a2 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[107])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if ak == 0 {
		goto y
	}
	a4 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	F = a4
z:
	if F != 0 {
		d = F
		goto b
	}
	g = 301
	goto a
A:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto p
	}
	aT = m.G22
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, S, aU)
	a = m.M
	if aV != 0 {
		goto B
	}
	g = 300
	goto a
C:
	if h == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
g:
	O = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[108])))
	C = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[109])))
	aP = *(*int32)(unsafe.Add(a, uint32(C)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aO, C, aP)
	a = m.M
	if p == 0 {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < P {
		f = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = P + 1
	f = p
	goto e
k:
	if l2 != 1 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	e = t
	goto g
l:
	aJ = m.G1
	aK = Fn5123(m, l3, l1+l2<<2, b+56, b+52, l2, A, aJ+24382)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aK < 0 {
		goto C
	}
	if l2 != 0 {
		e = h
		goto g
	}
	if h != 0 {
		e = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 24382
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 125320
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+124861, b+32)
	a = m.M
	goto c
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto l
p:
	T = Fn5023(m, C)
	a = m.M
	if T != 0 {
		f = T
		goto e
	}
	g = 300
	goto a
B:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
t:
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
F:
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
G:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto q
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	Z = b + 56
	q = D
	n = E
	aa = 2
	goto u
H:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		g = v
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		g = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = v
	goto a
v:
	af = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if af < 0 {
		goto H
	}
	ag = af
	goto w
x:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	G = a6
I:
	j = *(*int32)(unsafe.Add(a, uint32(G)))
	if j == 0 {
		goto J
	}
	a7 = m.G5
	if j != a7 {
		goto K
	}
J:
	al = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if al != 0 {
		G = al
		goto I
	}
	H = 0
	w = H
	k = H
	l = H
L:
	a9 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[110])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ap == 0 {
		goto M
	}
	bb = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, e, ao)
	a = m.M
	o = bb
N:
	if o != 0 {
		goto O
	}
	bd = m.G4
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = Fn5132(m, i, be)
	a = m.M
	if bf == 0 {
		goto P
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aq
	if x == aq {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	bg = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[111])))
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < at {
		au = J
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = at + 1
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[111])))
	au = bi
Q:
	Fn5133(m, i, k, w, l)
	a = m.M
	d = au
	goto b
y:
	a5 = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	F = a5
	goto z
K:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = am + 1
R:
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = an + 1
S:
	a8 = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	w = j
	k = I
	l = a8
	goto L
M:
	bc = m.Env.PyObject_GetAttr(m, e, ao)
	a = m.M
	o = bc
	goto N
P:
	Fn5133(m, i, k, w, l)
	a = m.M
	g = 303
	goto a
O:
	av = *(*int32)(unsafe.Add(a, uint32(i)+92))
	y = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = w
	if y == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	if k == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if l == 0 {
		d = o
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		d = o
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		d = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = o
	goto b
}
func Fn6003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, b, ap, bZ, H, aq, X, ar, Y, as, b0, b1, Z, at, aa, au int32
	var I, b2, b3, b4, b5, b6, av, ab, ac, aw, b7, ax, ay, ad, o, p int32
	var b8, b9, ca, cb, az, f, c, aA, aB, cc, ae, cd, w, aC, aD, ce int32
	var cf, cg, aE, g, ch, aF, ci, aG, cj, ck, d, q, aH, aI, cl, aJ int32
	var cm, cn, co, aK, cp, aL, cq, cr, cs, aM, ct, aN, cu, cv, cw, aO int32
	var cx, aP, cy, cz, cA, aQ, cB, cC, af, ag, aR, aS, aT, aU, aV, r int32
	var k, aW, cD, cE, cF, cG, cH, l, aX, x, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, cI, cJ, y, z, a7, a8, ah, ai, a9, ba, i, n, J int32
	var K, h, bb, bc, bd, be, bf, bg, bh, bi, cK, cL, e, bj, bk, bl int32
	var bm, bn, cM, cN, cO, aj, cP, cQ, L, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, s, t, u, v, bA, ak, A, B, N, C, al int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, am, cR, O, an, P int32
	var ao, bM, D, E, Q, R, bN, bO, j, S, bP, bQ, T, bR, bS, F int32
	var U, cS, cT, cU, V, bT, bU, W, bV, bW, bX, G int32
	var cV int64
	_, _, _, _, _, _, _ = b4, co, cs, cw, cA, cO, cU
	bY = m.G0
	b = bY - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	ap = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bZ
	cV = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cV
	if l3 == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto c
	}
	if H == 0 {
		goto q
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto r
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I + 24326
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I + 27635
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, I+124861, b+80)
	a = m.M
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if W == 0 {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
h:
	bX = m.G1
	Fn5700(m, bX+24262, 621, bX+3818)
	a = m.M
	G = 0
e:
	m.G0 = b + 176
	return G
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if V == 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto d
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U + 24326
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U + 27635
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, U+124861, b+112)
	a = m.M
	goto c
K:
	F = o + 2
	goto a
L:
	F = o + 3
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
M:
	aB = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[114])))
	ae = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[115])))
	cd = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cc, ae, cd)
	a = m.M
	if w == 0 {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		g = w
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aC + 1
	g = w
s:
	ch = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[116])))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aG == 0 {
		goto O
	}
	cj = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, g, aF)
	a = m.M
	d = cj
P:
	q = 622
	if d != 0 {
		goto Q
	}
	bx = g
	by = 0
	bz = q
R:
	s = bx
	t = 0
	u = by
	v = bz
b:
	bA = 0
	ak = bA
	A = s
	B = t
	N = c
	C = u
	al = bA
	bB = v
S:
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto t
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	if C == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	if A == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	if B == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	bK = m.G1
	Fn5700(m, bK+24262, bB, bK+3818)
	a = m.M
	if al != 0 {
		bL = ak
		am = al
		goto u
	}
	D = ak
	E = 0
l:
	if D == 0 {
		j = E
		goto g
	}
	Q = D
	R = E
T:
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bN {
		j = R
		goto g
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bO
	if bO != 0 {
		j = R
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	j = R
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if S == 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bP {
		goto m
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bQ
	if bQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if T == 0 {
		G = j
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bR {
		G = j
		goto e
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bS
	if bS != 0 {
		G = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	G = j
	goto e
v:
	av = (2 - l2) & 3
	if av == 0 {
		ad = l2
		goto U
	}
	ab = l2
	ac = b + 136 + l2<<2
	aw = av
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b7 == 0 {
		F = ab
		goto a
	}
	ax = ab + 1
	ay = aw + -1
	if ay != 0 {
		ab = ax
		ac = ac + 4
		aw = ay
		goto V
	}
	ad = ax
U:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = ad
	p = b + 136 + ad<<2
W:
	b8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b8 == 0 {
		F = o
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if b9 != 0 {
		goto X
	}
	F = o + 1
	goto a
H:
	b5 = m.G1
	b6 = Fn5903(m, l3, aq, b+144, b+136, l2, H, b5+24326)
	a = m.M
	if b6 < 0 {
		goto c
	}
	goto v
q:
	if l2 != 2 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aa
	goto f
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	b0 = m.G1
	b1 = Fn5903(m, l3, aq, b+144, b+136, l2, H, b0+24326)
	a = m.M
	if b1 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
I:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = X
	goto r
X:
	ca = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if ca == 0 {
		goto K
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cb == 0 {
		goto L
	}
	az = o + 4
	if az != 2 {
		o = az
		p = p + 16
		goto W
	}
	goto f
w:
	if 1073741823 < an {
		D = O
		E = P
		goto l
	}
	bM = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bM
	if bM != 0 {
		D = O
		E = P
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	D = O
	E = P
	goto l
u:
	cR = *(*int32)(unsafe.Add(a, uint32(am)))
	O = bL
	an = cR
	P = 0
	ao = am
	goto w
x:
	bw = 0
	bx = bw
	by = bw
	bz = 622
	goto R
N:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto ac
	}
	ce = m.G22
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aD, cf)
	a = m.M
	if cg == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aE = Fn5703(m, ae)
	a = m.M
	if aE == 0 {
		goto x
	}
	g = aE
	goto s
O:
	ck = m.Env.PyObject_GetAttr(m, g, aF)
	a = m.M
	d = ck
	goto P
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	cl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if cl == 0 {
		aJ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 61702
		cm = m.G11
		cn = *(*int32)(unsafe.Add(a, uint32(cm)))
		co = m.Env.PyErr_Format(m, cn, aJ+62705, b)
		a = m.M
		aK = 0
		s = aK
		t = d
		u = aK
		v = q
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cp == 0 {
		aL = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL + 24345
		cq = m.G11
		cr = *(*int32)(unsafe.Add(a, uint32(cq)))
		cs = m.Env.PyErr_Format(m, cr, aL+62705, b+16)
		a = m.M
		aM = 0
		s = aM
		t = d
		u = aM
		v = q
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ct == 0 {
		aN = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 62325
		cu = m.G11
		cv = *(*int32)(unsafe.Add(a, uint32(cu)))
		cw = m.Env.PyErr_Format(m, cv, aN+62705, b+32)
		a = m.M
		aO = 0
		s = aO
		t = d
		u = aO
		v = q
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cx == 0 {
		aP = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP + 57364
		cy = m.G11
		cz = *(*int32)(unsafe.Add(a, uint32(cy)))
		cA = m.Env.PyErr_Format(m, cz, aP+62705, b+48)
		a = m.M
		aQ = 0
		s = aQ
		t = d
		u = aQ
		v = q
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cC = m.G12
	if cB == cC {
		goto ad
	}
	aV = b + 144 | 4
	r = d
	k = 0
	aW = -2147483646
ae:
	cD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k
	cF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cD
	cG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cG
	cH = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[117])))
	if l == 0 {
		a5 = r
		a6 = k
		goto af
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aX + 1
ag:
	x = m.Env.PyObject_Vectorcall(m, r, aV, aW, l)
	a = m.M
	if k == 0 {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto n
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	if x != 0 {
		goto ah
	}
	a4 = 0
	a5 = a4
	a6 = a4
af:
	s = 0
	t = a5
	u = a6
	v = q
	goto b
ad:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aR + 1
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aS {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aS + 1
aj:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aV = b + 144
	r = af
	k = ag
	aW = 3
	goto ae
ah:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = m.G12
	if cI == cJ {
		goto ak
	}
	i = 0
	n = c
	J = b + 148
	K = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	h = Fn5687(m, n, J, K)
	a = m.M
	if i == 0 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto p
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto D
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if h != 0 {
		goto al
	}
	bh = m.G1
	Fn5700(m, bh+24262, 622, bh+3818)
	a = m.M
	j = 0
	goto g
ak:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a7 + 1
am:
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a8 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a8 + 1
an:
	ah = 2
	ai = b + 144
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		i = z
		n = y
		J = ai
		K = ah
		goto o
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		i = z
		n = y
		J = ai
		K = ah
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = z
	n = y
	J = ai
	K = ah
	goto o
al:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	e = m.Env.PyObject_VectorcallMethod(m, cL, b+144, int32(-2147483646), int32(0))
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if e != 0 {
		goto ap
	}
	bu = 623
aq:
	bv = m.G1
	Fn5700(m, bv+24262, bu, bv+3818)
	a = m.M
	bL = e
	am = h
	goto u
ap:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bl + 1
ar:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bm == 0 {
		bn = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = bn + 23950
		cM = m.G11
		cN = *(*int32)(unsafe.Add(a, uint32(cM)))
		cO = m.Env.PyErr_Format(m, cN, bn+62705, b+64)
		a = m.M
		aj = 0
		ak = e
		A = aj
		B = aj
		N = e
		C = aj
		al = h
		bB = 624
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bm
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	L = m.Env.PyObject_VectorcallMethod(m, cQ, b+144, int32(-2147483646), int32(0))
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if L == 0 {
		bu = 624
		goto aq
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		goto G
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(bs <= 1073741823) {
		Q = e
		R = h
		goto T
	}
	bt = bs + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	O = e
	an = bt
	P = h
	ao = h
	goto w
}
func Fn6082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cp, b, aN, cq, ac, aO, at, aP, au, aQ, cr, cs, av, aR, aw, aS int32
	var ad, ct, cu, cv, cw, cx, aT, ax, ay, aU, cy, aV, aW, az, A, B int32
	var cz, cA, cB, cC, aX, cD, f, aY, cE, cF, l, aZ, cG, cH, c, a0 int32
	var a1, a2, a3, a4, D, a5, cI, aA, cJ, E, a6, a7, cK, cL, cM, a8 int32
	var i, cN, a9, cO, ba, cP, cQ, d, ae, bb, bc, bd, e, be, bf, cR int32
	var cS, bg, bh, bi, bj, bk, af, bl, cT, bm, aB, g, ag, k, h, cU int32
	var cV, bn, cW, aC, bo, aD, bp, aE, bq, aF, br, bs, cX, cY, cZ, bt int32
	var bu, bv, bw, c0, c1, aG, aH, aI, bx, by, bz, bA, bB, C, F, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, aJ, j, bK, bL, bM, c2, bN, bO, bP int32
	var bQ, c3, c4, c5, c6, c7, c8, c9, n, da, db, o, bR, bS, bT, bU int32
	var aK, dc, aL, dd, de, bV, bW, bX, bY, G, H, I, aM, bZ, b0, J int32
	var K, L, N, O, P, Q, p, q, r, s, t, u, v, b1, b2, R int32
	var S, T, U, V, W, ah, ai, aj, ak, al, am, b3, b4, an, w, x int32
	var X, y, b5, b6, b7, b8, b9, ca, cb, cc, cd, Y, Z, ce, cf, z int32
	var ao, cg, ch, ap, ci, cj, aa, aq, df, dg, dh, ar, ck, cl, as, cm int32
	var cn, co, ab int32
	var di int64
	_, _ = cv, dh
	cp = m.G0
	b = cp - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aN = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cq
	di = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = di
	if l3 == 0 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto b
	}
	if ac == 0 {
		goto v
	}
	aO = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 77123
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 27635
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, ad+124861, b)
	a = m.M
c:
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as == 0 {
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cm {
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cn
	if cn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
h:
	co = m.G1
	Fn5700(m, co+77072, 1854, co+3818)
	a = m.M
	ab = 0
d:
	m.G0 = b + 80
	return ab
b:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar == 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ck {
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cl
	if cl != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 77123
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 27635
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, aq+124861, b+32)
	a = m.M
	goto b
V:
	aa = A + 2
	goto a
W:
	aa = A + 3
	goto a
e:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aY + 1
X:
	cE = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	cF = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[122])))
	if l != 0 {
		goto Y
	}
	a4 = f
Z:
	D = 0
	J = a4
	K = 1856
	L = D
	N = D
	O = D
	P = D
	Q = D
i:
	if J == 0 {
		R = K
		S = L
		T = N
		U = O
		V = P
		W = Q
		goto j
	}
	p = J
	q = K
	r = L
	s = N
	t = O
	u = P
	v = Q
f:
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b1 {
		R = q
		S = r
		T = s
		U = t
		V = u
		W = v
		goto j
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b2
	if b2 != 0 {
		R = q
		S = r
		T = s
		U = t
		V = u
		W = v
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	R = q
	S = r
	T = s
	U = t
	V = u
	W = v
j:
	if V == 0 {
		an = R
		w = S
		x = T
		X = U
		y = W
		goto k
	}
	ah = R
	ai = S
	aj = T
	ak = U
	al = V
	am = W
aa:
	b3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b3 {
		an = ah
		w = ai
		x = aj
		X = ak
		y = am
		goto k
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b4
	if b4 != 0 {
		an = ah
		w = ai
		x = aj
		X = ak
		y = am
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	an = ah
	w = ai
	x = aj
	X = ak
	y = am
k:
	if w == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b5 {
		goto l
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b6
	if b6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	if x == 0 {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b7 {
		goto m
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b8
	if b8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	if y == 0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b9 {
		goto n
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ca
	if ca != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	cb = m.G1
	Fn5700(m, cb+77072, an, cb+3818)
	a = m.M
	cc = 0
	if X != 0 {
		Y = cc
		Z = X
		goto o
	}
	z = cc
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ao == 0 {
		goto q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cg {
		goto q
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ch
	if ch != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap == 0 {
		ab = z
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ci {
		ab = z
		goto d
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cj
	if cj != 0 {
		ab = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ab = z
	goto d
x:
	aT = (2 - l2) & 3
	if aT == 0 {
		az = l2
		goto ab
	}
	ax = l2
	ay = b + 56 + l2<<2
	aU = aT
ac:
	cy = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cy == 0 {
		aa = ax
		goto a
	}
	aV = ax + 1
	aW = aU + -1
	if aW != 0 {
		ax = aV
		ay = ay + 4
		aU = aW
		goto ac
	}
	az = aV
ab:
	if uint32(l2+1) < 3 {
		goto e
	}
	A = az
	B = b + 56 + az<<2
ad:
	cz = *(*int32)(unsafe.Add(a, uint32(B)))
	if cz == 0 {
		aa = A
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if cA != 0 {
		goto ae
	}
	aa = A + 1
	goto a
S:
	cw = m.G1
	cx = Fn5903(m, l3, aO, b+64, b+56, l2, ac, cw+77123)
	a = m.M
	if cx < 0 {
		goto b
	}
	goto x
v:
	if l2 != 2 {
		goto U
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aR {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aR + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aS {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aS + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	goto e
w:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aQ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aQ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	cr = m.G1
	cs = Fn5903(m, l3, aO, b+64, b+56, l2, ac, cr+77123)
	a = m.M
	if cs < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto x
T:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aP {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aP + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	goto w
ae:
	cB = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if cB == 0 {
		goto V
	}
	cC = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if cC == 0 {
		goto W
	}
	aX = A + 4
	if aX != 2 {
		A = aX
		B = B + 16
		goto ad
	}
	goto e
o:
	ce = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ce {
		z = Y
		goto p
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cf
	if cf != 0 {
		z = Y
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	z = Y
	goto p
r:
	cd = m.G1
	Fn5700(m, cd+77072, 1857, cd+3818)
	a = m.M
	Y = 0
	Z = c
	goto o
aj:
	a5 = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[114])))
	aA = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[115])))
	cJ = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cI, aA, cJ)
	a = m.M
	if E == 0 {
		goto ak
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		i = E
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a6 + 1
	i = E
y:
	cN = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[123])))
	cO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if ba == 0 {
		goto al
	}
	cP = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, i, a9)
	a = m.M
	d = cP
am:
	if d != 0 {
		goto an
	}
	ae = 0
	p = i
	q = 1857
	r = ae
	s = ae
	t = c
	u = ae
	v = ae
	goto f
Y:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ + 1
ao:
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[124])))
	c = m.Env.PyObject_VectorcallMethod(m, cH, b+64, int32(-2147483646), l)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	if c != 0 {
		goto aj
	}
	a4 = 0
	goto Z
ak:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto ap
	}
	cK = m.G22
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, a7, cL)
	a = m.M
	if cM == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	a8 = Fn5703(m, aA)
	a = m.M
	if a8 == 0 {
		goto r
	}
	i = a8
	goto y
al:
	cQ = m.Env.PyObject_GetAttr(m, i, a9)
	a = m.M
	d = cQ
	goto am
an:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto B
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	bd = 0
	e = m.Env.PyList_New(m, bd)
	a = m.M
	if e == 0 {
		be = 0
		ah = 1857
		ai = bd
		aj = be
		ak = c
		al = d
		am = be
		goto aa
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = m.G14
	if bf == cR {
		goto aq
	}
	cS = m.G13
	if bf != cS {
		goto ar
	}
aq:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		aB = bg
		g = c
		ag = bg
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
	bi = 0
	aB = bi
	g = c
	ag = bi
C:
	k = aB
	h = 0
D:
	if ag != 0 {
		goto as
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cV = m.G14
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cU != cV {
		goto at
	}
	if bn <= k {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(cW+k<<2)))
	bo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bo < 1073741824 {
		aE = aC
		bq = bo
		goto E
	}
	aF = aC
F:
	aJ = k + 1
	j = aF
au:
	if h == 0 {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		goto s
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bM + 1
av:
	c2 = m.G8
	bN = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+52))
	bP = *(*int32)(unsafe.Add(a, uint32(bN)+56))
	if bP == 0 {
		goto G
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if bQ == 0 {
		goto G
	}
	c3 = m.G8
	c4 = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, c3, j)
	a = m.M
	n = c4
H:
	if n != 0 {
		goto aw
	}
	G = j
	H = 0
	I = f
I:
	aM = 1857
	bZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bZ {
		J = e
		K = aM
		L = g
		N = H
		O = c
		P = d
		Q = I
		goto i
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b0
	if b0 != 0 {
		J = e
		K = aM
		L = g
		N = H
		O = c
		P = d
		Q = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	J = e
	K = aM
	L = g
	N = H
	O = c
	P = d
	Q = I
	goto i
ar:
	bj = 0
	bk = 1857
	af = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if af == 0 {
		bl = 0
		p = e
		q = bk
		r = bl
		s = bl
		t = c
		u = d
		v = bj
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cT)+112))
	if bm != 0 {
		aB = -1
		g = af
		ag = bm
		goto C
	}
	p = e
	q = bk
	r = af
	s = 0
	t = c
	u = d
	v = bj
	goto f
J:
	G = bX
	H = 0
	I = bY
	goto I
ax:
	p = e
	q = 1857
	r = g
	s = 0
	t = c
	u = d
	v = aG
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	bD = Fn5687(m, F, bC, bB)
	a = m.M
	if C == 0 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bE {
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bF
	if bF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	if bD != 0 {
		Y = bD
		Z = c
		goto o
	}
	goto r
ay:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bx {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bx + 1
az:
	by = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < by {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = by + 1
aA:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto N
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	bB = 2
	C = aI
	F = aH
	bC = b + 64
	goto K
aB:
	aG = 0
	if h == aG {
		goto ax
	}
	bX = h
	bY = aG
	goto J
g:
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto O
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if h == 0 {
		goto u
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto u
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c1 = m.G12
	if c0 == c1 {
		goto ay
	}
	bB = -2147483647
	C = 0
	F = d
	bC = b + 68
	goto K
as:
	br = m.T0[ag].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if br != 0 {
		aJ = k
		j = br
		goto au
	}
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto g
	}
	cX = m.G25
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = Fn5724(m, bs, cY)
	a = m.M
	if cZ == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bq + 1
	aF = aE
	goto F
at:
	if bn <= k {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+16+k<<2)))
	bp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bp {
		aF = aD
		goto F
	}
	aE = aD
	bq = bp
	goto E
G:
	if bO == 0 {
		goto aC
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	if c5 != 0 {
		c6 = m.G8
		c7 = Fn5704(m, c6, j)
		a = m.M
		n = c7
		goto H
	}
aC:
	c8 = m.G8
	c9 = Fn5705(m, c8, j)
	a = m.M
	n = c9
	goto H
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	o = m.Env.PyObject_VectorcallMethod(m, db, b+64, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	aK = 0
	if o == aK {
		bX = j
		bY = aK
		goto J
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if !(dc <= aL) {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = aL + 1
		dd = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(dd+aL<<2))) = o
		k = aJ
		h = j
		goto D
	}
	de = m.Env.PyList_Append(m, e, o)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto R
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	if de == 0 {
		k = aJ
		h = j
		goto D
	}
	G = j
	H = o
	I = aK
	goto I
}
func Fn6727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, cM, b, cN, aJ, aK, a5, aL, cO, cP, x, af, cQ, cR, cS, ag int32
	var a6, i, aM, cT, a7, a8, a9, ah, cU, cV, cW, ba, bb, ai, bc, bd int32
	var cX, cY, be, cZ, bf, bg, bh, bi, y, bj, bk, c0, c1, aN, aO, bl int32
	var bm, c2, aj, ak, Q, aP, aQ, bn, bo, bp, bq, br, al, j, c, d int32
	var o, g, c3, c4, c5, p, c6, z, bs, bt, e, bu, bv, A, c7, aR int32
	var B, c8, bw, aS, bx, aT, by, c9, C, f, h, bz, bA, da, aU, db int32
	var R, bB, bC, dc, dd, de, bD, l, df, dg, am, aV, bE, bF, bG, bH int32
	var S, bI, bJ, bK, bL, dh, an, bM, bN, bO, bP, T, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, ao, bZ, b0, aW, U, di, D, q, dj, b1, dk int32
	var dl, dm, dn, do, aX, b2, aY, b3, dp, b4, aZ, b5, dq, dr, a0, ds int32
	var ap, b6, aq, b7, b8, b9, ca, cb, cc, ar, cd, ce, cf, cg, ch, ci int32
	var cj, as, ck, cl, cm, cn, at, co, cp, cq, cr, cs, ct, cu, a1, E int32
	var dt, V, W, X, Y, Z, aa, ab, au, av, aw, ax, ay, az, aA, cv int32
	var cw, F, G, r, H, I, J, aB, cx, cy, N, O, K, P, ac, L int32
	var aC, cz, cA, cB, du, aD, aE, aF, aG, aH, a2, a3, cC, s, t, u int32
	var v, w, cD, cE, cF, cG, cH, cI, n, k, aI, cJ, cK, cL, ad, ae int32
	var dv int64
	_, _ = cS, cW
	a4 = 0
	cM = m.G0
	b = cM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	cN = m.G1
	dv = *(*int64)(unsafe.Add(a, uint32(cN)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dv
	if l3 == a4 {
		goto C
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto a
	}
	if aJ == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 12130
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 125320
	cU = m.G15
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, ah+124861, b)
	a = m.M
a:
	cL = m.G1
	Fn6546(m, cL+12091, 780, cL+2985)
	a = m.M
	ad = 0
	ae = b
d:
	m.G0 = ae + 80
	return ad
b:
	aI = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if aI == 0 {
		ad = n
		ae = k
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cJ {
		ad = n
		ae = k
		goto d
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cK
	if cK != 0 {
		ad = n
		ae = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	ad = n
	ae = k
	goto d
R:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai != 0 {
		goto S
	}
	bc = 0
	F = bc
	G = aM
	r = b
	H = bc
	I = 790
	J = ai
l:
	aB = *(*int32)(unsafe.Add(a, uint32(r)+72))
	if aB == 0 {
		N = F
		O = G
		K = r
		P = H
		ac = I
		L = J
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cx {
		N = F
		O = G
		K = r
		P = H
		ac = I
		L = J
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cy
	if cy != 0 {
		N = F
		O = G
		K = r
		P = H
		ac = I
		L = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	N = F
	O = G
	K = r
	P = H
	ac = I
	L = J
e:
	aC = *(*int32)(unsafe.Add(a, uint32(K)+68))
	if aC == 0 {
		goto m
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cz {
		goto m
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cA
	if cA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	cB = m.G1
	Fn6546(m, cB+12091, ac, cB+2985)
	a = m.M
	if L != 0 {
		goto T
	}
	s = 0
	t = N
	u = O
	v = K
	w = P
f:
	if u == 0 {
		goto n
	}
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cD {
		goto n
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cE
	if cE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		goto o
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if w == 0 {
		n = s
		k = v
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cH {
		n = s
		k = v
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cI
	if cI != 0 {
		n = s
		k = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	n = s
	k = v
	goto b
U:
	if x == 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bb
	if bb != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
p:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	cT = m.G5
	if i != cT {
		goto R
	}
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		n = a7
		k = b
		goto b
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	n = a9
	k = b
	goto b
C:
	if l2 != 1 {
		goto Q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a6 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6 + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	i = ag
	goto p
D:
	aL = 0
	cO = m.G1
	cP = Fn6648(m, l3, l1+l2<<2, b+56, aL, b+52, l2, aJ, cO+12130, aL)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cP < aL {
		goto U
	}
	if l2 != 0 {
		i = x
		goto p
	}
	if x != 0 {
		i = x
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 12130
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 125320
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, af+124861, b+32)
	a = m.M
	goto a
P:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < a5 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = a5 + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	goto D
E:
	if 1073741823 < a2 {
		s = aD
		t = aE
		u = aF
		v = aG
		w = aH
		goto f
	}
	cC = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cC
	if cC != 0 {
		s = aD
		t = aE
		u = aF
		v = aG
		w = aH
		goto f
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	s = aD
	t = aE
	u = aF
	v = aG
	w = aH
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cX = m.G16
	cY = m.G1
	if bd == cX {
		goto X
	}
	be = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[127])))
	cZ = m.G35
	if bd != cZ {
		goto Y
	}
X:
	bf = m.Env.PyDict_Size(m, i)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		Q = i
		aP = bf
		aQ = 1
		goto F
	}
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg + bh
	Q = i
	aP = bf
	aQ = bh
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	if Q != 0 {
		bp = Q
		bq = aP
		br = aQ
		goto G
	}
	bn = 0
Z:
	bo = 0
	N = bo
	O = bo
	K = b
	P = bn
	ac = 791
	L = ai
	goto e
G:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	j = bp
	c = b
	d = al
	o = al
	g = ai
	c3 = bq
	c4 = br
	c5 = b + 60
	p = al
aa:
	c6 = Fn6665(m, j, c3, c+76, c+72, c+68, c4)
	a = m.M
	switch c6 + 1 {
	case 0:
		au = j
		av = o
		aw = p
		ax = c
		ay = d
		az = 791
		aA = g
		goto ab
	case 1:
		goto ac
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+72))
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
	e = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if o == 0 {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto r
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aR = c7
ad:
	B = *(*int32)(unsafe.Add(a, uint32(aR)))
	if B == 0 {
		goto ae
	}
	c8 = m.G5
	if B != c8 {
		goto af
	}
ae:
	bw = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if bw != 0 {
		aR = bw
		goto ad
	}
	aS = 0
	C = aS
	f = aS
	h = aS
ag:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bz
	bA = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[128])))
	aU = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[129])))
	db = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, da, aU, db)
	a = m.M
	if R == bz {
		goto ah
	}
	bB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bB {
		l = R
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bB + 1
	l = R
H:
	df = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dg = m.G12
	if df == dg {
		goto ai
	}
	S = l
	bI = 0
	bJ = -2147483647
	bK = c5
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bI
	bL = 0
	dh = Fn6537(m, S, bK, bJ, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dh
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if an == bL {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bM {
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bN
	if bN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bO {
		goto I
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bP
	if bP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	T = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if T == 0 {
		goto ak
	}
	if d == 0 {
		goto t
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto t
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bS
	if f == bS {
		goto u
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto u
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bU
	if bU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if C == 0 {
		goto v
	}
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bV {
		goto v
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bW
	if bW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if h == 0 {
		a1 = T
		goto J
	}
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		a1 = T
		goto J
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	if bY != 0 {
		E = T
		goto g
	}
	cu = T
al:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	a1 = cu
J:
	E = a1
g:
	dt = m.Env.PyDict_SetItem(m, g, z, E)
	a = m.M
	if 0 <= dt {
		d = E
		o = e
		p = z
		goto aa
	}
	V = j
	W = c
	X = E
	Y = 796
	Z = e
	aa = g
	ab = z
h:
	au = V
	av = Z
	aw = ab
	ax = W
	ay = X
	az = Y
	aA = aa
ab:
	cv = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cv {
		F = av
		G = aw
		r = ax
		H = ay
		I = az
		J = aA
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cw
	if cw != 0 {
		F = av
		G = aw
		r = ax
		H = ay
		I = az
		J = aA
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	F = av
	G = aw
	r = ax
	H = ay
	I = az
	J = aA
	goto l
K:
	bp = y
	bq = 0
	br = bi
	goto G
Y:
	if be == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	bi = 0
	y = m.Env.PyObject_VectorcallMethod(m, be, b+56, int32(-2147483647), bi)
	a = m.M
	if y != 0 {
		goto an
	}
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	bn = bj
	goto Z
i:
	Q = aj
	aP = ak
	aQ = 0
	goto F
am:
	c2 = m.Env.PyObject_GetIter(m, i)
	a = m.M
	aj = c2
	ak = 0
	goto i
an:
	bk = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c0 = m.G13
	if bk == c0 {
		goto K
	}
	c1 = m.G14
	if bk == c1 {
		goto K
	}
	aN = m.Env.PyObject_GetIter(m, y)
	a = m.M
	aO = 0
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bl {
		aj = aN
		ak = aO
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bm
	if bm != 0 {
		aj = aN
		ak = aO
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	aj = aN
	ak = aO
	goto i
ac:
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto L
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if cs <= 1073741823 {
		goto ao
	}
	s = g
	t = o
	u = p
	v = c
	w = d
	goto f
af:
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bx {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bx + 1
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < by {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = by + 1
aq:
	c9 = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	f = aT
	h = c9
	goto ag
c:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aW
	U = *(*int32)(unsafe.Add(a, uint32(A)+88))
	di = m.G15
	if U == aW {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(U)+4))
	q = *(*int32)(unsafe.Add(a, uint32(di)))
	if D != q {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = 0
	aq = U
as:
	b7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
w:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b9 + 1
at:
	if d == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	if cb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	cc = *(*int32)(unsafe.Add(a, uint32(A)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = C
	if ar == 0 {
		goto y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cd {
		goto y
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ce
	if ce != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
y:
	if f == 0 {
		goto z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto z
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cg
	if cg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if h == 0 {
		E = e
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ch {
		E = e
		goto g
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	if ci == 0 {
		cu = e
		goto al
	}
	E = e
	goto g
ah:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto au
	}
	dc = m.G22
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, bC, dd)
	a = m.M
	if de == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	bD = Fn6549(m, aU)
	a = m.M
	if bD == 0 {
		goto c
	}
	l = bD
	goto H
ai:
	am = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = am
	aV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bE {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bE + 1
av:
	bF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bF {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bF + 1
aw:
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
	S = aV
	bI = am
	bJ = 2
	bK = c + 56
	goto aj
ak:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ao == 0 {
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bZ {
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b0
	if b0 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto c
j:
	cj = *(*int32)(unsafe.Add(a, uint32(A)+92))
	as = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = C
	if as == 0 {
		goto A
	}
	ck = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ck {
		goto A
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cl
	if cl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto B
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	at = 793
	if h == 0 {
		V = j
		W = c
		X = d
		Y = at
		Z = e
		aa = g
		ab = z
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < co {
		V = j
		W = c
		X = d
		Y = at
		Z = e
		aa = g
		ab = z
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cp
	if cp != 0 {
		V = j
		W = c
		X = d
		Y = at
		Z = e
		aa = g
		ab = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	V = j
	W = c
	X = d
	Y = at
	Z = e
	aa = g
	ab = z
	goto h
ar:
	dj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(dj)+84))
	if b1&67108864 == 0 {
		goto ax
	}
	dk = Fn6714(m, D, q)
	a = m.M
	a0 = dk
N:
	if a0 == 0 {
		goto j
	}
	ds = *(*int32)(unsafe.Add(a, uint32(A)+88))
	ap = ds
O:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = b6
	if ap == b6 {
		goto w
	}
	aq = ap
	goto as
ax:
	dl = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+84))
	if -1 < dm {
		goto k
	}
	if -1 < b1 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(D)+84))
	if dn&1073741824 == 0 {
		goto k
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if do&64 == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)+172))
	if aX == 0 {
		goto ay
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if b2 < 1 {
		goto j
	}
	aY = aX + 16
	b3 = b2
az:
	dp = *(*int32)(unsafe.Add(a, uint32(aY)))
	if dp == q {
		ap = U
		goto O
	}
	b4 = b3 + -1
	if b4 == 0 {
		goto j
	}
	aY = aY + 4
	b3 = b4
	goto az
k:
	dr = m.Env.PyErr_GivenExceptionMatches(m, D, q)
	a = m.M
	a0 = dr
	goto N
ay:
	aZ = D
aA:
	if aZ == 0 {
		goto aB
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aZ)+128))
	if b5 != q {
		aZ = b5
		goto aA
	}
	ap = U
	goto O
aB:
	dq = m.G24
	a0 = base.B2i32(q == dq)
	goto N
ao:
	ct = cs + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	aD = g
	aE = o
	aF = p
	aG = c
	aH = d
	a2 = ct
	a3 = g
	goto E
T:
	du = *(*int32)(unsafe.Add(a, uint32(L)))
	aD = 0
	aE = N
	aF = O
	aG = K
	aH = P
	a2 = du
	a3 = L
	goto E
}
func Fn7226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bN, b, aj, B, ak, O, al, P, am, Q, an, bO, bP, R, ao int32
	var S, ap, T, aq, C, bQ, bR, bS, bT, bU, ar, as, U, V, bV, W int32
	var X, j, k, bW, bX, bY, bZ, at, b0, c, D, s, b1, b2, b3, au int32
	var av, b4, aw, b5, ax, b6, b7, l, t, b8, b9, ay, az, aA, ca, Y int32
	var cb, u, aB, aC, cc, cd, ce, aD, e, cf, aE, cg, aF, ch, ci, n int32
	var cj, ck, Z, aa, aG, aH, aI, aJ, v, aK, o, aL, g, aM, aN, aO int32
	var aP, aQ, aR, cl, cm, cn, co, aS, aT, aU, aV, aW, aX, aY, cp, aZ int32
	var cq, a0, cr, cs, ab, ct, a1, cu, a2, cv, cw, p, w, cx, cy, a3 int32
	var a4, a5, cz, ac, cA, x, a6, a7, cB, cC, cD, a8, f, cE, a9, cF int32
	var ba, cG, cH, q, cI, cJ, ad, ae, bb, bc, bd, be, y, bf, r, bg int32
	var h, bh, bi, bj, bk, bl, bm, cK, cL, cM, cN, bn, bo, bp, bq, br int32
	var bs, bt, cO, bu, cP, bv, cQ, cR, af, E, F, bw, bx, ag, ah, d int32
	var by, bz, i, G, bA, bB, H, bC, bD, I, bE, bF, z, J, cS, cT int32
	var cU, K, bG, bH, L, bI, bJ, N, bK, bL, bM, A int32
	var cV, cW int64
	_, _ = bS, cU
	ai = 0
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aj = m.G1
	cV = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cW
	if l3 == ai {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto p
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 61196
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 27635
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, C+124861, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	bM = m.G1
	Fn7181(m, bM+61166, 27, bM+3466)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 61196
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 27635
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, J+124861, b+32)
	a = m.M
	goto c
N:
	z = k + 2
	goto b
O:
	z = k + 3
	goto b
P:
	z = l2 + V
	goto b
f:
	b0 = m.G18
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b0 == s {
		goto s
	}
	b1 = m.G17
	if s == b1 {
		goto s
	}
	b2 = m.G5
	if s != b2 {
		goto Q
	}
s:
	b3 = m.G18
	av = base.B2i32(s == b3)
R:
	if av == 0 {
		goto j
	}
	b4 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[132])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if ax == 0 {
		goto S
	}
	b6 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	l = b6
T:
	t = 42
	if l == 0 {
		d = t
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+84))
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if b9&268435456 == 0 {
		goto u
	}
	aA = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[133])))
	Y = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[134])))
	cb = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ca, Y, cb)
	a = m.M
	if u == 0 {
		goto U
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		e = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aB + 1
	e = u
v:
	cf = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[132])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aF == 0 {
		goto V
	}
	ch = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	n = ch
W:
	if n == 0 {
		goto X
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = m.G12
	if cj == ck {
		goto Y
	}
	v = e
	aK = b + 68
	o = 0
	aL = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	g = Fn7180(m, v, aK, aL)
	a = m.M
	if o == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	if g == 0 {
		d = t
		goto a
	}
	cl = m.G18
	if g == cl {
		goto y
	}
	cm = m.G17
	if g == cm {
		goto y
	}
	cn = m.G5
	if g != cn {
		goto aa
	}
y:
	co = m.G18
	aW = base.B2i32(g == co)
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto z
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if aW == 0 {
		goto u
	}
	cp = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[132])))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if a0 == 0 {
		goto ac
	}
	cr = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	ab = cr
ad:
	if ab != 0 {
		i = ab
		goto g
	}
	d = 43
a:
	by = m.G1
	Fn7181(m, by+61166, d, by+3466)
	a = m.M
	i = 0
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		A = i
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		A = i
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		A = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	A = i
	goto e
A:
	ar = 3
	as = l2 & ar
	if as == ar {
		X = l2
		goto ae
	}
	U = b + 80 + l2<<2
	V = 0
af:
	bV = *(*int32)(unsafe.Add(a, uint32(U)))
	if bV == 0 {
		goto P
	}
	W = V + 1
	if as^W != 3 {
		U = U + 4
		V = W
		goto af
	}
	X = l2 + W
ae:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + X<<2
	k = X
ag:
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if bW == 0 {
		z = k
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bX != 0 {
		goto ah
	}
	z = k + 1
	goto b
K:
	bT = m.G1
	bU = Fn7221(m, l3, ak, b+64, b+80, l2, B, bT+61196)
	a = m.M
	if bU < 0 {
		goto c
	}
	goto A
p:
	if l2 != 3 {
		goto M
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	goto f
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	bO = m.G1
	bP = Fn7221(m, l3, ak, b+64, b+80, l2, B, bO+61196)
	a = m.M
	if bP < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto A
r:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	goto q
L:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto r
ah:
	bY = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bY == 0 {
		goto N
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bZ == 0 {
		goto O
	}
	at = k + 4
	if at != 3 {
		j = j + 16
		k = at
		goto ag
	}
	goto f
j:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		i = D
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bz + 1
	i = D
	goto g
Q:
	au = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= au {
		av = au
		goto R
	}
	d = 41
	goto a
S:
	b7 = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	l = b7
	goto T
n:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	d = ah
	goto a
B:
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		d = F
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	if bx != 0 {
		d = F
		goto a
	}
	ag = E
	ah = F
	goto n
u:
	ct = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[135])))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if a2 == 0 {
		goto ao
	}
	cv = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	p = cv
ap:
	w = 44
	if p == 0 {
		d = w
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+84))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	if cy&268435456 == 0 {
		goto j
	}
	a5 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[133])))
	ac = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[134])))
	cA = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cz, ac, cA)
	a = m.M
	if x == 0 {
		goto aq
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		f = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a6 + 1
	f = x
D:
	cE = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[135])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if ba == 0 {
		goto ar
	}
	cG = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	q = cG
as:
	if q == 0 {
		goto at
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cJ = m.G12
	if cI == cJ {
		goto au
	}
	y = f
	bf = b + 68
	r = 0
	bg = -2147483647
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	h = Fn7180(m, y, bf, bg)
	a = m.M
	if r == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	if h == 0 {
		d = w
		goto a
	}
	cK = m.G18
	if h == cK {
		goto G
	}
	cL = m.G17
	if h == cL {
		goto G
	}
	cM = m.G5
	if h != cM {
		goto aw
	}
G:
	cN = m.G18
	br = base.B2i32(h == cN)
ax:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto H
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if br == 0 {
		goto j
	}
	cO = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[135])))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if bv == 0 {
		goto ay
	}
	cQ = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	af = cQ
az:
	if af != 0 {
		i = af
		goto g
	}
	d = 45
	goto a
U:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto aA
	}
	cc = m.G22
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, aC, cd)
	a = m.M
	if ce == 0 {
		d = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	aD = Fn7183(m, Y)
	a = m.M
	if aD == 0 {
		d = t
		goto a
	}
	e = aD
	goto v
V:
	ci = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	n = ci
	goto W
X:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		d = t
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	aV = 42
	if aU == 0 {
		ag = e
		ah = aV
		goto n
	}
	d = aV
	goto a
Y:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aG {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG + 1
aB:
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aH {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aH + 1
aC:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto I
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	v = Z
	aK = b + 64
	o = aa
	aL = 2
	goto Z
aa:
	aS = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aS {
		aW = aS
		goto ab
	}
	E = g
	F = 42
	goto B
ac:
	cs = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	ab = cs
	goto ad
ao:
	cw = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	p = cw
	goto ap
aq:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aD
	}
	cB = m.G22
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, a7, cC)
	a = m.M
	if cD == 0 {
		d = w
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	a8 = Fn7183(m, ac)
	a = m.M
	if a8 == 0 {
		d = w
		goto a
	}
	f = a8
	goto D
ar:
	cH = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	q = cH
	goto as
at:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		d = w
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	bq = 44
	if bp != 0 {
		d = bq
		goto a
	}
	ag = f
	ah = bq
	goto n
au:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bb {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bb + 1
aE:
	bc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bc {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bc + 1
aF:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	y = ad
	bf = b + 64
	r = ae
	bg = 2
	goto av
aw:
	bn = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bn {
		br = bn
		goto ax
	}
	E = h
	F = 44
	goto B
ay:
	cR = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	af = cR
	goto az
}
func Fn7634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cb, b, aJ, cc, O, aK, ag, aL, ah, aM, cd, ce, ai, aN, aj, aO int32
	var P, cf, cg, ch, ci, cj, aP, ak, al, aQ, ck, aR, aS, am, o, p int32
	var cl, cm, cn, co, aT, h, c, an, v, cp, ao, j, cq, aU, ap, aV int32
	var aq, aW, cr, ar, q, r, as, aX, aY, e, cs, aZ, a0, ct, w, at int32
	var a1, au, a2, a3, a4, a5, x, a6, av, aw, ax, cu, cv, ay, a7, cw int32
	var cx, cy, cz, az, a8, cA, cB, y, a9, Q, z, ba, bb, aA, cC, cD int32
	var f, d, bc, bd, be, cE, cF, cG, R, cH, cI, cJ, bf, s, bg, cK int32
	var cL, cM, bh, bi, cN, cO, S, aB, bj, bk, bl, bm, bn, A, aC, bo int32
	var cP, cQ, t, bp, bq, br, bs, bt, bu, T, bv, bw, aD, bx, by, U int32
	var bz, bA, bB, bC, bD, bE, B, C, aE, aF, D, E, F, G, aG, bF int32
	var bG, bH, bI, V, cR, cS, cT, bJ, aH, cU, bK, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, W, k, H, c6, c7, I, bL, bM, bN, c8 int32
	var c9, J, bO, bP, u, bQ, bR, l, g, X, bS, bT, Y, bU, bV, Z int32
	var bW, bX, bY, bZ, b0, aI, b1, aa, ab, b2, b3, i, n, ac, b4, b5 int32
	var K, ad, da, db, dc, ae, b6, b7, af, b8, b9, ca, L, N int32
	var dd int64
	_, _ = ch, dc
	cb = m.G0
	b = cb - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aJ = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cc
	dd = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dd
	if l3 == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto c
	}
	if O == 0 {
		goto u
	}
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto v
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 38259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 27635
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, P+124861, b)
	a = m.M
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if af == 0 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b8 {
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b9
	if b9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	ca = m.G1
	Fn7487(m, ca+38228, 312, ca+1676)
	a = m.M
	L = b
	N = 0
e:
	m.G0 = L + 96
	return N
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ae == 0 {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b6 {
		goto d
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b7
	if b7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 38259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 27635
	da = m.G15
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, ad+124861, b+32)
	a = m.M
	goto c
N:
	K = o + 2
	goto b
O:
	K = o + 3
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ao = cp
P:
	j = *(*int32)(unsafe.Add(a, uint32(ao)))
	if j == 0 {
		goto Q
	}
	cq = m.G5
	if j != cq {
		goto R
	}
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if aU != 0 {
		ao = aU
		goto P
	}
	ap = 0
	ar = ap
	q = ap
	r = ap
S:
	as = 314
	aX = 0
	aY = m.Env.PyObject_Size(m, c)
	a = m.M
	if aY == -1 {
		aE = as
		goto l
	}
	e = m.Env.PyLong_FromSsize_t(m, aY)
	a = m.M
	if e == 0 {
		aE = as
		goto l
	}
	cs = m.G5
	if e == cs {
		goto w
	}
	aZ = 1
	if e == h {
		z = aZ
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ct = m.G26
	if a0 != ct {
		goto T
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if w != at {
		goto U
	}
	x = int32(uint32(w) >> 3)
V:
	if x == 0 {
		z = aZ
		goto g
	}
	if x == 1 {
		goto W
	}
	a6 = x<<2 + 8
	av = h + a6
	aw = x
	ax = e + a6
X:
	cu = *(*int32)(unsafe.Add(a, uint32(ax)))
	cv = *(*int32)(unsafe.Add(a, uint32(av)))
	ay = cu - cv
	if uint32(aw) < 2 {
		y = ay
		goto x
	}
	a7 = -4
	if ay == 0 {
		av = av + a7
		aw = aw + -1
		ax = ax + a7
		goto X
	}
	y = ay
x:
	if y != 0 {
		goto Y
	}
	z = 1
g:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto y
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if z != 0 {
		goto Z
	}
	aA = 315
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[138])))
	f = Fn7483(m, cD)
	a = m.M
	if f == 0 {
		aE = aA
		goto l
	}
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto aa
	}
	bc = 0
	B = bc
	C = bc
h:
	D = 316
	E = B
	F = f
	G = C
i:
	aG = D
	bF = E
	bG = 0
	bH = F
	bI = G
ab:
	Fn7470(m, bF)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	Fn7470(m, bG)
	a = m.M
	Fn7470(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	Fn7470(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	cR = m.G15
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = Fn7588(m, v, cS)
	a = m.M
	if cT == V {
		l = aG
		g = aX
		goto a
	}
	bJ = m.G1
	Fn7487(m, bJ+38228, aG, bJ+1676)
	a = m.M
	Fn7586(m, v, b+92, b+88, b+84)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = m.G27
	if aH != cU {
		goto ac
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		k = c
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bK + 1
	k = c
z:
	H = 320
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[139])))
	I = m.Env.PyUnicode_Concat(m, c7, k)
	a = m.M
	if I != 0 {
		goto ad
	}
	l = H
	g = k
a:
	Fn7590(m, v, q, ar, r)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if X == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y == 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bU {
		goto n
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bV
	if bV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Z == 0 {
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bW {
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bX
	if bX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	b0 = m.G1
	Fn7487(m, b0+38228, l, b0+1676)
	a = m.M
	aI = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b1 == aI {
		i = b
		n = aI
		goto q
	}
	aa = b1
	ab = aI
ae:
	b2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b2 {
		i = b
		n = ab
		goto q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b3
	if b3 != 0 {
		i = b
		n = ab
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	i = b
	n = ab
q:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if ac == 0 {
		L = i
		N = n
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b4 {
		L = i
		N = n
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b5
	if b5 != 0 {
		L = i
		N = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	L = i
	N = n
	goto e
A:
	aP = (2 - l2) & 3
	if aP == 0 {
		am = l2
		goto af
	}
	ak = l2
	al = b + 64 + l2<<2
	aQ = aP
ag:
	ck = *(*int32)(unsafe.Add(a, uint32(al)))
	if ck == 0 {
		K = ak
		goto b
	}
	aR = ak + 1
	aS = aQ + -1
	if aS != 0 {
		ak = aR
		al = al + 4
		aQ = aS
		goto ag
	}
	am = aR
af:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = am
	p = b + 64 + am<<2
ah:
	cl = *(*int32)(unsafe.Add(a, uint32(p)))
	if cl == 0 {
		K = o
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cm != 0 {
		goto ai
	}
	K = o + 1
	goto b
K:
	ci = m.G1
	cj = Fn7579(m, l3, aK, b+72, b+64, l2, O, ci+38259)
	a = m.M
	if cj < 0 {
		goto c
	}
	goto A
u:
	if l2 != 2 {
		goto M
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aN {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aN + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aO + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	goto f
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aM {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aM + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	cd = m.G1
	ce = Fn7579(m, l3, aK, b+72, b+64, l2, O, cd+38259)
	a = m.M
	if ce < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto A
L:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aL {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aL + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	goto v
ai:
	cn = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cn == 0 {
		goto N
	}
	co = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if co == 0 {
		goto O
	}
	aT = o + 4
	if aT != 2 {
		o = aT
		p = p + 16
		goto ah
	}
	goto f
R:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aV + 1
an:
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aW {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aW + 1
ao:
	cr = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	ar = j
	q = aq
	r = cr
	goto S
l:
	aF = 0
	D = aE
	E = aF
	F = aF
	G = aF
	goto i
j:
	z = int32(uint32(Q^-1) >> 31)
	goto g
W:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	y = cA - cB
	goto x
B:
	a8 = 0
	if a8 <= az {
		z = az
		goto g
	}
	D = as
	E = 0
	F = a8
	G = e
	goto i
w:
	cy = m.Env.PyObject_RichCompare(m, e, h, int32(5))
	a = m.M
	cz = Fn7485(m, cy)
	a = m.M
	az = cz
	goto B
T:
	cw = m.G10
	if a0 != cw {
		goto w
	}
	cx = Fn7621(m, e, h)
	a = m.M
	az = cx
	goto B
U:
	a1 = 3
	au = w & a1
	a2 = at & a1
	if !(uint32(au) <= uint32(a2)) {
		Q = -1
		goto j
	}
	if !(uint32(a2) <= uint32(au)) {
		Q = 1
		goto j
	}
	a3 = 3
	a4 = int32(uint32(w) >> (uint(a3) % 32))
	a5 = (a4 - int32(uint32(at)>>(uint(a3)%32))) * (1 - au)
	if a5 != 0 {
		Q = a5
		goto j
	}
	x = a4
	goto V
Y:
	if w&2 != 0 {
		goto ap
	}
	a9 = y
aq:
	Q = a9
	goto j
ap:
	a9 = 0 - y
	goto aq
Z:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bx + 1
ar:
	by = *(*int32)(unsafe.Add(a, uint32(v)+92))
	U = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = ar
	if U == 0 {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	if q == 0 {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if r == 0 {
		goto t
	}
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bD {
		goto t
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bE
	if bE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	aa = c
	ab = c
	goto ae
aa:
	bd = 0
	be = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[140])))
	cF = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[141])))
	cG = m.Env.PyDict_SetItem(m, d, cE, cF)
	a = m.M
	if cG < bd {
		B = d
		C = bd
		goto h
	}
	R = 0
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[142])))
	cJ = m.Env.PyDict_SetItem(m, d, cI, h)
	a = m.M
	if cJ < R {
		B = d
		C = R
		goto h
	}
	bf = m.Env.PyObject_Size(m, c)
	a = m.M
	if bf == -1 {
		B = d
		C = R
		goto h
	}
	s = m.Env.PyLong_FromSsize_t(m, bf)
	a = m.M
	if s == 0 {
		B = d
		C = R
		goto h
	}
	bg = 0
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[143])))
	cM = m.Env.PyDict_SetItem(m, d, cL, s)
	a = m.M
	if !(bg <= cM) {
		aG = 316
		bF = d
		bG = s
		bH = f
		bI = bg
		goto ab
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bh {
		goto C
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	cN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cO = m.G12
	if cN == cO {
		goto as
	}
	bn = -2147483646
	A = f
	aC = 0
	bo = b + 76
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	t = Fn7484(m, A, bo, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	Fn7470(m, aC)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if t != 0 {
		goto au
	}
	bu = 0
	D = aA
	E = bu
	F = bu
	G = br
	goto i
as:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bj {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bj + 1
av:
	bk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bk {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bk + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	bn = 3
	A = S
	aC = aB
	bo = b + 72
	goto at
au:
	T = 0
	Fn7520(m, t, T, T, T)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bv {
		goto G
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	if bw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD
	D = aA
	E = aD
	F = T
	G = aD
	goto i
ac:
	cV = m.G26
	if aH != cV {
		goto ax
	}
	cW = m.G26
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+44))
	cY = m.T0[cX].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	W = cY
H:
	if W == 0 {
		l = 320
		g = aX
		goto a
	}
	k = W
	goto z
ax:
	cZ = m.G10
	if aH == cZ {
		c0 = m.G10
		c1 = *(*int32)(unsafe.Add(a, uint32(c0)+44))
		c2 = m.T0[c1].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		W = c2
		goto H
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[145])))
	c5 = m.Env.PyObject_Format(m, c, c4)
	a = m.M
	W = c5
	goto H
ad:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto I
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	J = Fn7484(m, c9, b+76, -2147483647)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bO {
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bP
	if bP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	if J == 0 {
		l = H
		g = bN
		goto a
	}
	u = 0
	Fn7520(m, J, u, u, u)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bQ {
		l = H
		g = u
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bR
	if bR != 0 {
		l = H
		g = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	l = H
	g = u
	goto a
}
func Fn7658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, cZ, b, a2, c0, aq, c1, K, a3, a4, c2, c3, c4, ar, as, a5 int32
	var L, a6, a7, a8, a9, ba, bb, bc, h, c5, at, t, c6, bd, au, be int32
	var av, bf, c7, aw, i, j, bg, bh, c8, ax, c9, N, bi, bj, da, db int32
	var dc, ay, o, dd, de, Z, aa, bk, bl, bm, bn, O, bo, z, bp, A int32
	var bq, br, bs, bt, bu, ab, bv, bw, bx, by, bz, bA, ac, bB, bC, ad int32
	var bD, bE, k, az, bF, B, bG, C, bH, c, g, bI, df, aA, dg, P int32
	var bJ, bK, dh, di, dj, bL, d, dk, dl, dm, dn, bM, do, bN, aB, bO int32
	var aC, aD, bP, bQ, aE, bR, dp, Q, bS, aF, aG, bT, dq, bU, aH, D int32
	var dr, ds, dt, ae, aI, bV, aJ, bW, du, bX, aK, bY, dv, bZ, R, aL int32
	var dw, aM, dx, e, dy, dz, dA, dB, b0, dC, b1, aN, b2, aO, aP, b3 int32
	var b4, aQ, b5, dD, S, b6, aR, aS, b7, dE, b8, aT, E, dF, dG, dH int32
	var af, aU, b9, aV, ca, dI, cb, aW, cc, dJ, cd, T, aX, dK, aY, dL int32
	var dM, dN, dO, dP, dQ, ce, cf, ag, cg, ch, dR, dS, ah, ci, cj, ck int32
	var cl, cm, cn, ai, co, dT, aZ, dU, U, cp, cq, dV, dW, dX, cr, f int32
	var F, u, cs, dY, dZ, d0, d1, d2, V, W, ct, cu, a0, cv, cw, v int32
	var p, aj, ak, cx, d3, d4, X, cy, cz, cA, cB, cC, cD, Y, a1, cE int32
	var cF, w, x, G, H, I, cG, al, cH, cI, cJ, cK, cL, cM, q, r int32
	var s, am, cN, cO, l, J, n, an, cP, cQ, ao, cR, cS, cT, cU, cV int32
	var cW, cX, cY, y int32
	_ = dS
	ap = 0
	cZ = m.G0
	b = cZ - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	a2 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[146])))
	aq = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[147])))
	c1 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, c0, aq, c1)
	a = m.M
	if K == ap {
		goto Y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a3 + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	L = K
aa:
	a6 = m.Env.PyObject_IsInstance(m, l1, L)
	a = m.M
	if a6 != -1 {
		goto ab
	}
	a7 = 0
	q = a7
	r = 501
	s = a7
m:
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if am == 0 {
		l = q
		J = r
		n = s
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cN {
		l = q
		J = r
		n = s
		goto d
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cO
	if cO != 0 {
		l = q
		J = r
		n = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	l = q
	J = r
	n = s
d:
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if an == 0 {
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cP {
		goto n
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cQ
	if cQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ao == 0 {
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cR {
		goto o
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cS
	if cS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	if l == 0 {
		goto p
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cT {
		goto p
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cU
	if cU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if n == 0 {
		goto q
	}
	cV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cV {
		goto q
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cW
	if cW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	cX = m.G1
	cY = 0
	Fn7487(m, cX+cY, J, cX+1676)
	a = m.M
	y = cY
a:
	m.G0 = b + 32
	return y
Y:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto E
	}
	c2 = m.G22
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, a4, c3)
	a = m.M
	if c4 != 0 {
		goto ac
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	l = ar
	J = 501
	n = ar
	goto d
E:
	as = Fn7494(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	if as != 0 {
		L = as
		goto aa
	}
	a5 = 0
	l = a5
	J = 501
	n = a5
	goto d
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ab:
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ba
	if a6 == ba {
		goto ad
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bb {
		y = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bb + 1
	y = l1
	goto a
ad:
	bc = 4
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	at = c5
ae:
	t = *(*int32)(unsafe.Add(a, uint32(at)))
	if t == 0 {
		goto af
	}
	c6 = m.G5
	if t != c6 {
		goto ag
	}
af:
	bd = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bd != 0 {
		at = bd
		goto ae
	}
	au = 0
	aw = au
	i = au
	j = au
ah:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[146])))
	ax = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[147])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, c8, ax, c9)
	a = m.M
	if N == bg {
		goto ai
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bi + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	o = N
ak:
	dd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	de = m.G12
	if dd == de {
		goto al
	}
	O = o
	bo = -2147483647
	z = 0
	bp = b + bc
am:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = Fn7484(m, O, bp, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	if z == 0 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bq {
		goto r
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = br
	if br != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bs {
		goto G
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bt
	if bt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	if A == 0 {
		goto an
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aw
	if ab == 0 {
		goto s
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bv {
		goto s
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bw
	if bw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	if i == 0 {
		goto t
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto t
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if j != 0 {
		goto ao
	}
	y = A
	goto a
ag:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = be + 1
ap:
	av = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bf + 1
aq:
	c7 = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	aw = t
	i = av
	j = c7
	goto ah
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ad == 0 {
		goto u
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bD {
		goto u
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bE
	if bE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	k = *(*int32)(unsafe.Add(a, uint32(h)+88))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k != 0 {
		goto ar
	}
	bF = 0
	c = bF
	g = bF
v:
	bI = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[146])))
	aA = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[148])))
	dg = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, df, aA, dg)
	a = m.M
	if P == 0 {
		goto as
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		d = P
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bJ + 1
	d = P
H:
	if c == d {
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+84))
	if -1 < dl {
		goto w
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if dm&64 == 0 {
		goto w
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dn)+84))
	if -1 < bM {
		goto I
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if do&64 == 0 {
		goto I
	}
	bN = 1
	if c == d {
		Q = bN
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aB == 0 {
		goto at
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if 1 <= bO {
		goto au
	}
	bS = 0
av:
	aM = bS
J:
	if aM != 0 {
		goto e
	}
	dx = m.G9
	e = *(*int32)(unsafe.Add(a, uint32(dx)))
	if c == e {
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+84))
	if -1 < dz {
		goto x
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if dA&64 == 0 {
		goto x
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dB)+84))
	if -1 < b0 {
		goto K
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if dC&64 == 0 {
		goto K
	}
	b1 = 1
	if c == e {
		S = b1
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aN == 0 {
		goto aw
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if 1 <= b2 {
		goto ax
	}
	b6 = 0
ay:
	aY = b6
L:
	if aY != 0 {
		goto e
	}
	dL = m.G15
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = Fn7509(m, c, dM)
	a = m.M
	if dN != 0 {
		goto e
	}
	dO = m.G42
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = Fn7509(m, c, dP)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		goto M
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	Fn7510(m, h, c, k, g)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	if dQ != 0 {
		goto h
	}
	w = 504
	x = ag
c:
	G = 0
	H = w
	I = x
N:
	cG = *(*int32)(unsafe.Add(a, uint32(h)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aw
	if al == 0 {
		goto y
	}
	cH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cH {
		goto y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cI
	if cI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
y:
	if i == 0 {
		goto z
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cJ {
		goto z
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cK
	if cK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if j == 0 {
		q = G
		r = H
		s = I
		goto m
	}
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cL {
		q = G
		r = H
		s = I
		goto m
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	if cM != 0 {
		q = G
		r = H
		s = I
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = G
	r = H
	s = I
	goto m
ai:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto az
	}
	da = m.G22
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bj, db)
	a = m.M
	if dc == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	ay = Fn7494(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	if ay == 0 {
		goto b
	}
	o = ay
	goto ak
al:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bk {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bk + 1
aA:
	bl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bl {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bl + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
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
	O = aa
	bo = 2
	z = Z
	bp = b
	goto am
an:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ac == 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bB {
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bC
	if bC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto b
ao:
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if !(bz <= 1073741823) {
		y = A
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA != 0 {
		y = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	y = A
	goto a
ar:
	B = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bG {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bG + 1
aC:
	C = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	if C == 0 {
		c = B
		g = 0
		goto v
	}
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bH {
		c = B
		g = C
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bH + 1
	c = B
	g = C
	goto v
P:
	w = 505
	x = 0
	goto c
as:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aD
	}
	dh = m.G22
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bK, di)
	a = m.M
	if dj == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bL = Fn7494(m, aA)
	a = m.M
	if bL == 0 {
		goto P
	}
	d = bL
	goto H
h:
	ai = m.G1
	co = 0
	Fn7487(m, ai+co, 504, ai+1676)
	a = m.M
	Fn7586(m, h, b+24, b+20, b+28)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[146])))
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[149])))
	dU = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dT, aZ, dU)
	a = m.M
	if U == co {
		goto aE
	}
	cp = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cp {
		f = U
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cp + 1
	f = U
Q:
	F = 506
	u = m.Env.PyDict_New(m)
	a = m.M
	if u != 0 {
		goto aF
	}
	G = f
	H = F
	I = 0
	goto N
e:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto R
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if k == 0 {
		goto S
	}
	dR = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if dR == g {
		goto S
	}
	dS = m.Env.PyException_SetTraceback(m, k, g)
	a = m.M
S:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = k
	if ah == 0 {
		goto A
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ci {
		goto A
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cj
	if cj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
A:
	if c == 0 {
		goto B
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto B
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if g == 0 {
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cn
	if cn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto h
w:
	dw = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	aM = dw
	goto J
I:
	if bM&67108864 == 0 {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= aF {
		goto aG
	}
	aL = 0
T:
	aM = aL
	goto J
f:
	bS = Q
	goto av
at:
	aE = c
aH:
	if aE == 0 {
		goto aI
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aE)+128))
	if bR != d {
		aE = bR
		goto aH
	}
	Q = bN
	goto f
au:
	aC = aB + 16
	aD = bO + -1
aJ:
	bP = *(*int32)(unsafe.Add(a, uint32(aC)))
	bQ = base.B2i32(bP == d)
	if bP == d {
		Q = bQ
		goto f
	}
	if aD != 0 {
		aC = aC + 4
		aD = aD + -1
		goto aJ
	}
	Q = bQ
	goto f
aI:
	dp = m.G24
	Q = base.B2i32(d == dp)
	goto f
aG:
	aG = d + 16
	bT = aF
aK:
	dq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if c == dq {
		goto aL
	}
	bU = bT + -1
	if bU != 0 {
		aG = aG + 4
		bT = bU
		goto aK
	}
	aH = 0
aM:
	D = *(*int32)(unsafe.Add(a, uint32(d+16+aH<<2)))
	dr = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+84))
	if -1 < ds {
		goto i
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if dt&64 == 0 {
		goto i
	}
	ae = 1
	if c == D {
		R = ae
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aI == 0 {
		goto aN
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if bV < 1 {
		goto i
	}
	aJ = aI + 16
	bW = bV
aO:
	du = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if du == D {
		R = ae
		goto j
	}
	bX = bW + -1
	if bX == 0 {
		goto i
	}
	aJ = aJ + 4
	bW = bX
	goto aO
aL:
	aL = 1
	goto T
j:
	aL = R
	goto T
aP:
	R = 0
	goto j
i:
	bZ = aH + 1
	if bZ != aF {
		aH = bZ
		goto aM
	}
	goto aP
aN:
	aK = c
aQ:
	if aK == 0 {
		goto aR
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aK)+128))
	if bY != D {
		aK = bY
		goto aQ
	}
	R = ae
	goto j
aR:
	dv = m.G24
	if D == dv {
		R = ae
		goto j
	}
	goto i
x:
	dK = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	aY = dK
	goto L
K:
	if b0&67108864 == 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= aR {
		goto aS
	}
	aX = 0
U:
	aY = aX
	goto L
g:
	b6 = S
	goto ay
aw:
	aQ = c
aT:
	if aQ == 0 {
		goto aU
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aQ)+128))
	if b5 != e {
		aQ = b5
		goto aT
	}
	S = b1
	goto g
ax:
	aO = aN + 16
	aP = b2 + -1
aV:
	b3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	b4 = base.B2i32(b3 == e)
	if b3 == e {
		S = b4
		goto g
	}
	if aP != 0 {
		aO = aO + 4
		aP = aP + -1
		goto aV
	}
	S = b4
	goto g
aU:
	dD = m.G24
	S = base.B2i32(e == dD)
	goto g
aS:
	aS = e + 16
	b7 = aR
aW:
	dE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if c == dE {
		goto aX
	}
	b8 = b7 + -1
	if b8 != 0 {
		aS = aS + 4
		b7 = b8
		goto aW
	}
	aT = 0
aY:
	E = *(*int32)(unsafe.Add(a, uint32(e+16+aT<<2)))
	dF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+84))
	if -1 < dG {
		goto k
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if dH&64 == 0 {
		goto k
	}
	af = 1
	if c == E {
		T = af
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aU == 0 {
		goto aZ
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if b9 < 1 {
		goto k
	}
	aV = aU + 16
	ca = b9
a0:
	dI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if dI == E {
		T = af
		goto l
	}
	cb = ca + -1
	if cb == 0 {
		goto k
	}
	aV = aV + 4
	ca = cb
	goto a0
aX:
	aX = 1
	goto U
l:
	aX = T
	goto U
a1:
	T = 0
	goto l
k:
	cd = aT + 1
	if cd != aR {
		aT = cd
		goto aY
	}
	goto a1
aZ:
	aW = c
a2:
	if aW == 0 {
		goto a3
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aW)+128))
	if cc != E {
		aW = cc
		goto a2
	}
	T = af
	goto l
a3:
	dJ = m.G24
	if E == dJ {
		T = af
		goto l
	}
	goto k
V:
	w = 506
	x = 0
	goto c
aE:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto a4
	}
	dV = m.G22
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, cq, dW)
	a = m.M
	if dX == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	cr = Fn7494(m, aZ)
	a = m.M
	if cr == 0 {
		goto V
	}
	f = cr
	goto Q
aF:
	cs = 0
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[150])))
	d0 = m.Env.PyDict_SetItem(m, u, dZ, l1)
	a = m.M
	if d0 < cs {
		G = f
		H = F
		I = u
		goto N
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d2 = m.G12
	if d1 == d2 {
		goto a5
	}
	v = f
	p = cs
	aj = b | bc
	ak = -2147483645
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	cx = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d4
	X = Fn7484(m, v, aj, ak)
	a = m.M
	if p == 0 {
		goto D
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		goto D
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cz
	if cz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	cA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cA {
		goto W
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cB
	if cB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	cC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cC {
		goto X
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cD
	if cD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	Y = 0
	if X == Y {
		w = F
		x = Y
		goto c
	}
	a1 = 0
	Fn7520(m, X, a1, a1, a1)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cE {
		w = F
		x = Y
		goto c
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cF
	if cF != 0 {
		w = F
		x = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	w = F
	x = Y
	goto c
a5:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ct {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ct + 1
a6:
	cu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cu {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cu + 1
a7:
	a0 = 4
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cv {
		v = V
		p = W
		aj = b
		ak = a0
		goto C
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	if cw != 0 {
		v = V
		p = W
		aj = b
		ak = a0
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	v = V
	p = W
	aj = b
	ak = a0
	goto C
}
func Fn7811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, b, U, bT, B, av, V, aw, W, ax, X, ay, Y, az, bU, bV int32
	var Z, aA, aa, aB, ab, aC, ac, aD, C, bW, bX, bY, bZ, b0, aE, aF int32
	var ad, aG, ae, b1, aH, aI, af, q, r, b2, b3, b4, b5, aJ, aK, b6 int32
	var b7, j, c, ag, aL, b8, b9, ca, cb, aM, cc, cd, d, ce, aN, aO int32
	var cf, cg, t, u, aP, aQ, ah, ai, aR, aS, D, l, n, E, e, aT int32
	var aU, aV, aW, ch, ci, aX, cj, aY, ck, aZ, cl, aj, cm, a0, a1, cn int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, s, ak, cy, cz, al, am int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, F, o, a2, a3, g int32
	var h, an, cL, a4, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, G int32
	var a5, a6, k, H, cX, cY, cZ, c0, a7, c1, c2, c3, a8, ao, ap, aq int32
	var ar, a9, v, ba, bb, bc, bd, be, bf, c4, c5, w, bg, bh, bi, bj int32
	var bk, bl, x, I, y, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, f int32
	var i, bw, c6, as, at, au, bx, J, by, bz, p, K, bA, bB, L, bC int32
	var bD, N, bE, bF, O, bG, bH, z, P, c7, c8, c9, Q, bI, bJ, R int32
	var bK, bL, S, bM, bN, T, bO, bP, bQ, A int32
	var bR, da, db int64
	_, _ = bY, c9
	bS = m.G0
	b = bS - 128
	m.G0 = b
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	U = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT
	da = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = da
	db = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = db
	if l3 == 0 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto t
	}
	av = l1 + l2<<2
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
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 27387
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 27635
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, C+124861, b)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bK {
		goto h
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bL
	if bL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	bQ = m.G1
	Fn7750(m, bQ+27355, 104, bQ+2309)
	a = m.M
	A = 0
e:
	m.G0 = b + 128
	return A
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bI {
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bJ
	if bJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 27387
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 27635
	c7 = m.G15
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, P+124861, b+32)
	a = m.M
	goto c
R:
	z = r + 2
	goto b
S:
	z = r + 3
	goto b
f:
	b6 = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aL = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aL {
		goto T
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = aL + 1
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+87)))
	if ca&16 == 0 {
		goto x
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aM == 0 {
		goto x
	}
	cc = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, ag, c)
	a = m.M
	d = cc
U:
	ce = m.G5
	if d != 0 {
		goto V
	}
	f = ce
	i = 116
a:
	bw = m.G1
	Fn7750(m, bw+27355, i, bw+2309)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	as = c6
	at = f
	au = 0
W:
	if 1073741823 < as {
		goto y
	}
	bx = as + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bx
	if bx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
y:
	if d == 0 {
		p = au
		goto k
	}
	J = au
X:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		p = J
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		p = J
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = J
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		goto n
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bF
	if bF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		A = p
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bG {
		A = p
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bH
	if bH != 0 {
		A = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	A = p
	goto e
z:
	aE = 0
	aF = (aE - l2) & 3
	if aF == aE {
		af = l2
		goto Y
	}
	ad = b + 64 + l2<<2
	aG = aF
	ae = l2
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b1 == 0 {
		z = ae
		goto b
	}
	aH = ae + 1
	aI = aG + -1
	if aI != 0 {
		ad = ad + 4
		aG = aI
		ae = aH
		goto Z
	}
	af = aH
Y:
	if uint32(l2+-1) < 3 {
		goto f
	}
	q = b + 64 + af<<2
	r = af
aa:
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b2 == 0 {
		z = r
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if b3 != 0 {
		goto ab
	}
	z = r + 1
	goto b
O:
	bZ = m.G1
	b0 = Fn7790(m, l3, av, b+96, b+64, l2, B, bZ+27387)
	a = m.M
	if b0 < 0 {
		goto c
	}
	goto z
t:
	if l2 != 4 {
		goto Q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	goto f
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	bU = m.G1
	bV = Fn7790(m, l3, av, b+96, b+64, l2, B, bU+27387)
	a = m.M
	if bV < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto z
v:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ay {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ay + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	goto u
w:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ax {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ax + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	goto v
P:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	goto w
ab:
	b4 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if b4 == 0 {
		goto R
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if b5 == 0 {
		goto S
	}
	aJ = 4
	aK = r + aJ
	if aK != aJ {
		q = q + 16
		r = aK
		goto aa
	}
	goto f
x:
	cd = m.Env.PyObject_GetAttr(m, ag, c)
	a = m.M
	d = cd
	goto U
V:
	aN = m.G5
	if d == aN {
		o = aN
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
ak:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cg = m.G12
	if cf == cg {
		goto al
	}
	D = b + 100
	l = 0
	n = d
	E = -2147483647
p:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	e = Fn7749(m, n, D, E)
	a = m.M
	if l == 0 {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto q
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	ch = m.G5
	if e != 0 {
		goto am
	}
	f = ch
	i = 119
	goto a
B:
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	f = e
	i = bu
	goto a
C:
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		goto D
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	if x == 0 {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	bq = 122
	if y == 0 {
		f = e
		i = bq
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		f = e
		i = bq
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	bt = 122
	if bs != 0 {
		f = e
		i = bt
		goto a
	}
	bu = bt
	bv = y
	goto B
s:
	H = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ao = 25
	ap = 31
	aq = 2
	ar = 7
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	v = Fn7812(m, b+96, c1+c2+c3+52, a8<<(uint(ao)%32)>>(uint(ap)%32)+int32(uint32(a8)>>(uint(aq)%32))&ar|(a7<<(uint(ao)%32)>>(uint(ap)%32)+int32(uint32(a7)>>(uint(aq)%32))&ar)|(a9<<(uint(ao)%32)>>(uint(ap)%32)+int32(uint32(a9)>>(uint(aq)%32))&ar))
	a = m.M
	if v == 0 {
		x = g
		I = h
		y = k
		goto C
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto E
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	c4 = m.G15
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	w = Fn7749(m, c5, b+92, -2147483647)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	bi = 121
	if w == 0 {
		f = e
		i = bi
		goto a
	}
	Fn7813(m, w)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		f = e
		i = bi
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	bl = 121
	if bk != 0 {
		f = e
		i = bl
		goto a
	}
	bu = bl
	bv = w
	goto B
I:
	x = a5
	I = a6
	y = 0
	goto C
g:
	an = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cL = m.G27
	if an != cL {
		goto an
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		k = j
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a4 + 1
	k = j
	goto s
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		J = o
		goto X
	}
	a3 = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	as = a3
	at = o
	au = o
	goto W
al:
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aP + 1
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ + 1
ap:
	ah = 2
	ai = b + 96
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		D = ai
		l = u
		n = t
		E = ah
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		D = ai
		l = u
		n = t
		E = ah
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	D = ai
	l = u
	n = t
	E = ah
	goto p
am:
	ci = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aX {
		goto J
	}
	cj = m.G5
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = aY
	if aY != 0 {
		goto J
	}
	ck = m.G5
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
J:
	aZ = m.G5
	if e == aZ {
		o = aZ
		goto o
	}
	cl = m.Env.PyObject_IsInstance(m, e, j)
	a = m.M
	switch cl + 1 {
	case 0:
		f = e
		i = 120
		goto a
	case 1:
	default:
		o = e
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = m.G27
	if aj != cm {
		goto aq
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0 <= 1073741823 {
		goto ar
	}
	g = c
	h = c
	goto g
as:
	cA = m.G26
	if ak != cA {
		goto at
	}
	cB = m.G26
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+44))
	cD = m.T0[cC].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = cD
K:
	if F != 0 {
		g = F
		h = s
		goto g
	}
	a5 = 0
	a6 = s
	goto I
L:
	if 1073741823 < am {
		g = c
		h = al
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am + 1
	g = c
	h = al
	goto g
aq:
	cn = m.G26
	if aj != cn {
		goto au
	}
	co = m.G26
	cp = *(*int32)(unsafe.Add(a, uint32(co)+44))
	cq = m.T0[cp].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = cq
M:
	if s != 0 {
		goto av
	}
	f = e
	i = 122
	goto a
ar:
	a1 = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	al = c
	am = a1
	goto L
au:
	cr = m.G10
	if aj == cr {
		cs = m.G10
		ct = *(*int32)(unsafe.Add(a, uint32(cs)+44))
		cu = m.T0[ct].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		s = cu
		goto M
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[160])))
	cx = m.Env.PyObject_Format(m, c, cw)
	a = m.M
	s = cx
	goto M
av:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = m.G27
	if ak != cy {
		goto as
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	al = s
	am = cz
	goto L
at:
	cE = m.G10
	if ak == cE {
		cF = m.G10
		cG = *(*int32)(unsafe.Add(a, uint32(cF)+44))
		cH = m.T0[cG].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		F = cH
		goto K
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[160])))
	cK = m.Env.PyObject_Format(m, c, cJ)
	a = m.M
	F = cK
	goto K
an:
	cM = m.G26
	if an != cM {
		goto aw
	}
	cN = m.G26
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+44))
	cP = m.T0[cO].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	G = cP
N:
	if G != 0 {
		k = G
		goto s
	}
	a5 = g
	a6 = h
	goto I
aw:
	cQ = m.G10
	if an == cQ {
		cR = m.G10
		cS = *(*int32)(unsafe.Add(a, uint32(cR)+44))
		cT = m.T0[cS].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		G = cT
		goto N
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[160])))
	cW = m.Env.PyObject_Format(m, j, cV)
	a = m.M
	G = cW
	goto N
}
func Fn8056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, b, af, bN, G, ag, O, ah, P, ai, bO, bP, Q, aj, R, ak int32
	var H, bQ, bR, bS, bT, bU, al, S, T, am, bV, an, ao, U, q, r int32
	var bW, bX, bY, bZ, ap, c, aq, f, b0, ar, as, b1, V, b2, w, at int32
	var au, b3, b4, b5, av, b6, aw, b7, W, b8, x, ax, ay, b9, ca, cb int32
	var az, cc, X, cd, y, aA, aB, ce, cf, cg, aC, k, aD, aE, aF, ch int32
	var aG, ci, aH, cj, ck, j, cl, aI, cm, aJ, cn, co, aK, aL, aM, cp int32
	var aN, cq, aO, cr, cs, z, aP, ct, cu, s, cv, cw, A, aQ, aR, Y int32
	var aS, aT, aU, aV, h, cx, cy, Z, aa, aW, aX, aY, aZ, a0, B, t int32
	var a1, l, a2, a3, a4, a5, cz, a6, cA, a7, cB, cC, a8, a9, ba, i int32
	var cD, cE, ab, ac, bb, bc, bd, be, bf, C, u, bg, n, bh, bi, bj int32
	var bk, cF, bl, cG, bm, cH, cI, bn, o, p, bo, bp, bq, br, bs, bt int32
	var ad, ae, g, cJ, bu, cK, bv, cL, cM, bw, bx, by, bz, d, e, bA int32
	var v, D, bB, bC, I, bD, bE, J, bF, bG, E, K, cN, cO, cP, L int32
	var bH, bI, N, bJ, bK, bL, F int32
	var cQ int64
	_, _ = bS, cP
	bM = m.G0
	b = bM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	af = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	cQ = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
	if l3 == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto e
	}
	if G == 0 {
		goto n
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto o
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 27635
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, H+124861, b)
	a = m.M
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		goto i
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bK
	if bK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	bL = m.G1
	Fn7921(m, bL+90452, 83, bL+2740)
	a = m.M
	F = 0
g:
	m.G0 = b + 80
	return F
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 27635
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, K+124861, b+32)
	a = m.M
	goto e
J:
	E = q + 2
	goto c
K:
	E = q + 3
	goto c
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
L:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	if ar&100663296 == 0 {
		goto M
	}
	as = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[163])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[164])))
	b2 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, b1, V, b2)
	a = m.M
	if w == 0 {
		goto N
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		i = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = at + 1
	i = w
p:
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cE = m.G12
	if cD == cE {
		goto O
	}
	bf = b + 60
	C = i
	u = 0
	bg = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	n = Fn7914(m, C, bf, bg)
	a = m.M
	if u == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		goto q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	if n != 0 {
		goto Q
	}
	d = c
	e = 87
a:
	bA = m.G1
	Fn7921(m, bA+90452, e, bA+2740)
	a = m.M
	v = 0
	D = d
r:
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		F = v
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		F = v
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bG
	if bG != 0 {
		F = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	F = v
	goto g
t:
	al = (2 - l2) & 3
	if al == 0 {
		U = l2
		goto R
	}
	S = l2
	T = b + 72 + l2<<2
	am = al
S:
	bV = *(*int32)(unsafe.Add(a, uint32(T)))
	if bV == 0 {
		E = S
		goto c
	}
	an = S + 1
	ao = am + -1
	if ao != 0 {
		S = an
		T = T + 4
		am = ao
		goto S
	}
	U = an
R:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = U
	r = b + 72 + U<<2
T:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if bW == 0 {
		E = q
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bX != 0 {
		goto U
	}
	E = q + 1
	goto c
G:
	bT = m.G1
	bU = Fn8050(m, l3, ag, b+56, b+72, l2, G, bT+94045)
	a = m.M
	if bU < 0 {
		goto e
	}
	goto t
n:
	if l2 != 2 {
		goto I
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto h
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	bO = m.G1
	bP = Fn8050(m, l3, ag, b+56, b+72, l2, G, bO+94045)
	a = m.M
	if bP < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto t
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto o
U:
	bY = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bY == 0 {
		goto J
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bZ == 0 {
		goto K
	}
	ap = q + 4
	if ap != 2 {
		q = ap
		r = r + 16
		goto T
	}
	goto h
b:
	cJ = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[165])))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cK)+76))
	if bv == 0 {
		goto Z
	}
	cL = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, f, bu, g)
	a = m.M
	bw = cL
aa:
	if 0 <= bw {
		goto ab
	}
	d = g
	e = 99
	goto a
l:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	g = ae
	goto b
u:
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	d = c
	e = bt
	goto a
ac:
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		g = c
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br == 0 {
		ad = n
		ae = c
		goto l
	}
	g = c
	goto b
d:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		d = c
		e = p
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	if bp == 0 {
		bs = o
		bt = p
		goto u
	}
	d = c
	e = p
	goto a
M:
	b6 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[163])))
	if ar&268435456 == 0 {
		goto ad
	}
	b7 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[166])))
	b8 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, aw, W, b8)
	a = m.M
	if x == 0 {
		goto ae
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		h = x
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
	h = x
v:
	cx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cy = m.G12
	if cx == cy {
		goto af
	}
	a0 = b + 60
	B = h
	t = 0
	a1 = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	l = Fn7914(m, B, a0, a1)
	a = m.M
	if t == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto w
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if l != 0 {
		goto ah
	}
	d = c
	e = 89
	goto a
N:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto x
	}
	b3 = m.G22
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, au, b4)
	a = m.M
	if b5 != 0 {
		goto ai
	}
	d = c
	e = 87
	goto a
x:
	av = Fn7926(m, V)
	a = m.M
	if av != 0 {
		i = av
		goto p
	}
	d = c
	e = 87
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
ad:
	cc = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[167])))
	cd = *(*int32)(unsafe.Add(a, uint32(X)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, aw, X, cd)
	a = m.M
	if y == 0 {
		goto aj
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		k = y
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aA + 1
	k = y
y:
	aD = m.Env.PyObject_IsInstance(m, c, k)
	a = m.M
	if aD != -1 {
		goto ak
	}
	o = k
	p = 90
	goto d
ae:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto z
	}
	b9 = m.G22
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, ay, ca)
	a = m.M
	if cb != 0 {
		goto al
	}
	d = c
	e = 89
	goto a
z:
	az = Fn7926(m, W)
	a = m.M
	if az != 0 {
		h = az
		goto v
	}
	d = c
	e = 89
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
aj:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto A
	}
	ce = m.G22
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aB, cf)
	a = m.M
	if cg != 0 {
		goto am
	}
	d = c
	e = 90
	goto a
A:
	aC = Fn7926(m, X)
	a = m.M
	if aC != 0 {
		k = aC
		goto y
	}
	d = c
	e = 90
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto B
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if aD == 0 {
		goto an
	}
	ch = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[168])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aH == 0 {
		goto ao
	}
	cj = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	j = cj
ap:
	if j != 0 {
		goto aq
	}
	d = c
	e = 91
	goto a
ar:
	aV = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		g = z
		goto b
	}
	ad = c
	ae = z
	goto l
an:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[169])))
	s = Fn7908(m, cu)
	a = m.M
	if s != 0 {
		goto as
	}
	d = c
	e = 94
	goto a
ao:
	ck = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	j = ck
	goto ap
aq:
	cl = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[168])))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cm)+76))
	if aJ == 0 {
		goto at
	}
	cn = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, f, aI, j)
	a = m.M
	aK = cn
au:
	if 0 <= aK {
		goto av
	}
	o = j
	p = 91
	goto d
at:
	co = m.Env.PyObject_SetAttr(m, f, aI, j)
	a = m.M
	aK = co
	goto au
av:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto C
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	cp = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[165])))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aO == 0 {
		goto aw
	}
	cr = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	z = cr
ax:
	if z != 0 {
		goto ay
	}
	d = c
	e = 92
	goto a
aw:
	cs = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	z = cs
	goto ax
ay:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP <= 1073741823 {
		goto ar
	}
	g = z
	goto b
as:
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[170])))
	A = Fn7960(m, s, cw)
	a = m.M
	if A == 0 {
		o = s
		p = 94
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto D
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	Y = 0
	Fn7959(m, A, Y, Y, Y)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if !(aS <= 1073741823) {
		d = c
		e = 94
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	aU = 94
	if aT != 0 {
		d = c
		e = aU
		goto a
	}
	bs = A
	bt = aU
	goto u
af:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aW {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aW + 1
az:
	aX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aX {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aX + 1
aA:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	a0 = b + 56
	B = Z
	t = aa
	a1 = 2
	goto ag
ah:
	cz = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[168])))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cA)+76))
	if a7 == 0 {
		goto aB
	}
	cB = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, f, a6, l)
	a = m.M
	a8 = cB
aC:
	if 0 <= a8 {
		goto aD
	}
	o = l
	p = 89
	goto d
aB:
	cC = m.Env.PyObject_SetAttr(m, f, a6, l)
	a = m.M
	a8 = cC
	goto aC
aD:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		g = c
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba == 0 {
		ad = l
		ae = c
		goto l
	}
	g = c
	goto b
O:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bb {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bb + 1
aE:
	bc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bc {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bc + 1
aF:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	bf = b + 56
	C = ab
	u = ac
	bg = 2
	goto P
Q:
	cF = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[168])))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cG)+76))
	if bm == 0 {
		goto aG
	}
	cH = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, f, bl, n)
	a = m.M
	bn = cH
aH:
	if 0 <= bn {
		goto ac
	}
	o = n
	p = 87
	goto d
aG:
	cI = m.Env.PyObject_SetAttr(m, f, bl, n)
	a = m.M
	bn = cI
	goto aH
Z:
	cM = m.Env.PyObject_SetAttr(m, f, bu, g)
	a = m.M
	bw = cM
	goto aa
ab:
	bx = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < by {
		v = bx
		D = g
		goto r
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = by + 1
	v = bz
	D = g
	goto r
}
func Fn8277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bR, b, am, D, an, T, ao, U, ap, V, aq, bS, bT, W, ar int32
	var X, as, Y, at, E, bU, bV, bW, bX, bY, au, av, Z, aa, bZ, ab int32
	var ac, t, u, b0, b1, b2, b3, aw, n, b4, b5, b6, w, ax, b7, ad int32
	var ay, az, F, ae, b8, b9, ca, aA, aB, cb, cc, c, aC, aD, aE, aF int32
	var aG, cd, af, ce, x, aH, aI, cf, cg, ch, aJ, i, ci, aK, cj, aL int32
	var ck, cl, o, j, aM, aN, aO, p, aP, aQ, cm, ag, G, cn, co, cp int32
	var aR, d, aS, aT, cq, aU, cr, aV, cs, ct, e, ah, aW, aX, aY, aZ int32
	var cu, cv, cw, cx, k, a0, a1, cy, H, cz, cA, cB, a2, l, a3, a4 int32
	var ai, cC, cD, cE, a5, cF, cG, a6, a7, a8, a9, ba, v, bb, bc, bd int32
	var be, cH, cI, q, bf, cJ, cK, I, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, cL, bq, cM, cN, br, y, z, A, f, g, h, r, bs, aj int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, J, bC, ak, bD, K, L, bE int32
	var bF, s, N, bG, bH, O, bI, bJ, B, P, cO, cP, cQ, Q, bK, bL int32
	var R, bM, bN, S, bO, bP, bQ, C int32
	var cR, cS int64
	_, _ = bW, cQ
	al = 0
	bR = m.G0
	b = bR - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	am = m.G1
	cR = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cS
	if l3 == al {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto q
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27635
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, E+124861, b)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		goto h
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bO {
		goto i
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bP
	if bP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	bQ = m.G1
	Fn8221(m, bQ+91412, 175, bQ+1717)
	a = m.M
	C = 0
e:
	m.G0 = b + 112
	return C
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Q == 0 {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bK {
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	if bL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 27635
	cO = m.G15
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, P+124861, b+32)
	a = m.M
	goto c
P:
	B = u + 2
	goto b
Q:
	B = u + 3
	goto b
R:
	B = l2 + aa
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto S
	}
	b4 = m.G1
	b5 = m.G6
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+51400)
	a = m.M
	J = 176
j:
	bC = m.G1
	Fn8221(m, bC+91412, J, bC+1717)
	a = m.M
	ak = 0
	bD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bD == ak {
		s = ak
		goto k
	}
	K = ak
	L = bD
T:
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bE {
		s = K
		goto k
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	if bF != 0 {
		s = K
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	s = K
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bG {
		goto l
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bH
	if bH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		C = s
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bI {
		C = s
		goto e
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ
	if bJ != 0 {
		C = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	C = s
	goto e
t:
	au = 3
	av = l2 & au
	if av == au {
		ac = l2
		goto U
	}
	Z = b + 56 + l2<<2
	aa = 0
V:
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bZ == 0 {
		goto R
	}
	ab = aa + 1
	if av^ab != 3 {
		Z = Z + 4
		aa = ab
		goto V
	}
	ac = l2 + ab
U:
	if uint32(l2) < 3 {
		goto f
	}
	t = b + 56 + ac<<2
	u = ac
W:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if b0 == 0 {
		B = u
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if b1 != 0 {
		goto X
	}
	B = u + 1
	goto b
M:
	bX = m.G1
	bY = Fn8266(m, l3, an, b+80, b+56, l2, D, bX+94045)
	a = m.M
	if bY < 0 {
		goto c
	}
	goto t
q:
	if l2 != 3 {
		goto O
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ar + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	goto f
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aq + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	bS = m.G1
	bT = Fn8266(m, l3, an, b+80, b+56, l2, D, bS+94045)
	a = m.M
	if bT < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto t
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto r
N:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	goto s
X:
	b2 = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if b2 == 0 {
		goto P
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if b3 == 0 {
		goto Q
	}
	aw = u + 4
	if aw != 3 {
		t = t + 16
		u = aw
		goto W
	}
	goto f
S:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ax + 1
ae:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ay = b + 72
	az = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[173])))
	ae = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[174])))
	if ae != b8 {
		goto af
	}
	aA = 24
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(F+aA)))
	if aB == 0 {
		goto u
	}
	cb = m.T0[aB].(func(*base.Module, int32, int32, int32, int32) int32)(m, F, ay, -2147483646, 0)
	a = m.M
	c = cb
ah:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	aE = 176
	if c == 0 {
		J = aE
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
ai:
	aG = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[175])))
	af = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[176])))
	ce = *(*int32)(unsafe.Add(a, uint32(af)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cd, af, ce)
	a = m.M
	if x == 0 {
		goto aj
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		i = x
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aH + 1
	i = x
w:
	ci = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[177])))
	cj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aL == 0 {
		goto ak
	}
	ck = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, i, aK)
	a = m.M
	o = ck
al:
	j = 178
	if o != 0 {
		goto am
	}
	y = 0
	z = i
	A = j
g:
	f = 0
	g = y
	h = z
	r = A
a:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto m
	}
	aj = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		bu = aj
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto m
	}
	bu = bt
an:
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto n
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto o
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto p
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	J = r
	goto j
u:
	cc = m.Env.PyObject_VectorcallDict(m, F, ay, int32(-2147483646), int32(0))
	a = m.M
	c = cc
	goto ah
af:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+85)))
	if b9&8 == 0 {
		goto u
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	aA = ca
	goto ag
x:
	br = 0
	y = br
	z = br
	A = 178
	goto g
aj:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto ao
	}
	cf = m.G22
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aI, cg)
	a = m.M
	if ch == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aJ = Fn8223(m, af)
	a = m.M
	if aJ == 0 {
		goto x
	}
	i = aJ
	goto w
ak:
	cl = m.Env.PyObject_GetAttr(m, i, aK)
	a = m.M
	o = cl
	goto al
am:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	p = Fn8211(m, o, b+72, -2147483647)
	a = m.M
	if p == 0 {
		f = o
		g = aO
		h = 0
		r = j
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	cm = m.G1
	ag = 0
	G = m.Env.PyObject_Repr(m, p)
	a = m.M
	if G == ag {
		y = ag
		z = p
		A = j
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[178])))
	co = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cp = m.G27
	if co == cp {
		d = G
		goto ap
	}
	aR = Fn8278(m, G, cn)
	a = m.M
	if aR == 0 {
		y = ag
		z = p
		A = j
		goto g
	}
	d = aR
ap:
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	cq = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[179])))
	cr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aV == 0 {
		goto aq
	}
	cs = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, w, aU)
	a = m.M
	e = cs
ar:
	ah = 0
	if e != 0 {
		goto as
	}
	f = d
	g = 0
	h = ah
	r = j
	goto a
aq:
	ct = m.Env.PyObject_GetAttr(m, w, aU)
	a = m.M
	e = ct
	goto ar
as:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+52))
	aY = *(*int32)(unsafe.Add(a, uint32(aW)+56))
	if aY == 0 {
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if aZ == 0 {
		goto B
	}
	cu = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	k = cu
C:
	if k != 0 {
		goto at
	}
	f = d
	g = 0
	h = e
	r = j
	goto a
B:
	if aX == 0 {
		goto au
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	if cv != 0 {
		cw = Fn8224(m, e, ad)
		a = m.M
		k = cw
		goto C
	}
au:
	cx = Fn8225(m, e, ad)
	a = m.M
	k = cx
	goto C
at:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto D
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	cy = m.G1
	H = m.Env.PyObject_Repr(m, k)
	a = m.M
	if H == 0 {
		f = d
		g = k
		h = ah
		r = j
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[178])))
	cA = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cB = m.G27
	if cA == cB {
		l = H
		goto av
	}
	a2 = Fn8278(m, H, cz)
	a = m.M
	if a2 == 0 {
		f = d
		g = k
		h = ah
		r = j
		goto a
	}
	l = a2
av:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	ai = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a7 = 25
	a8 = 31
	a9 = 2
	ba = 7
	v = Fn8212(m, b+80, 5, cF+cG+92, a6<<(uint(a7)%32)>>(uint(a8)%32)+int32(uint32(a6)>>(uint(a9)%32))&ba|(a5<<(uint(a7)%32)>>(uint(a8)%32)+int32(uint32(a5)>>(uint(a9)%32))&ba))
	a = m.M
	if v == 0 {
		f = d
		g = 0
		h = l
		r = j
		goto a
	}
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
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bd {
		goto G
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = be
	if be != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	cI = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[183])))
	if q == 0 {
		goto aw
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bf + 1
ax:
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[184])))
	I = m.Env.PyObject_VectorcallMethod(m, cK, b+68, int32(-2147483647), q)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bk {
		goto J
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bl
	if bl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if I == 0 {
		J = aE
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		goto L
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	cL = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < bq {
		goto ay
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = bq + 1
ay:
	cN = m.G5
	K = cN
	L = w
	goto T
aw:
	y = v
	z = 0
	A = 176
	goto g
}
func Fn8389(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, J, K, b2, L, N, c, O, P, b3, Q, R, d, S, T, b4 int32
	var U, V, e, W, X, b5, Y, Z, f, aa, ab, b6, ac, ad, g, ae int32
	var af, b7, ag, ah, h, ai, aj, b8, ak, al, i, am, an, b9, ao, ap int32
	var j, aq, ar, ca, as, at, k, au, av, cb, aw, ax, l, ay, az, cc int32
	var aA, aB, n, aC, aD, cd, aE, aF, o, aG, aH, ce, aI, aJ, p, aK int32
	var aL, cf, aM, aN, q, aO, aP, cg, aQ, aR, r, aS, aT, ch, aU, aV int32
	var s, aW, aX, ci, aY, aZ, t, a0, a1, cj, a2, a3, u, a4, a5, ck int32
	var a6, a7, v, a8, a9, cl, ba, bb, w, bc, bd, cm, be, bf, x, bg int32
	var bh, cn, bi, bj, y, bk, bl, co, bm, bn, z, bo, bp, cp, bq, br int32
	var A, bs, bt, cq, bu, bv, B, bw, bx, cr, by, bz, C, bA, bB, cs int32
	var bC, bD, D, bE, bF, ct, bG, bH, E, bI, bJ, cu, bK, bL, F, bM int32
	var bN, cv, bO, bP, G, bQ, bR, cw, bS, bT, H, bU, bV, cx, bW, bX int32
	var I, bY, bZ, cy, b0, b1 int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
	} else {
		b2 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b2))) = K + 1
	}
	if b == 0 {
	} else {
		L = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < L {
		} else {
			N = L + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = N
			if N != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
	} else {
		b3 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b3))) = P + 1
	}
	if c == 0 {
	} else {
		Q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < Q {
		} else {
			R = Q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = R
			if R != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
	} else {
		b4 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b4))) = T + 1
	}
	if d == 0 {
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < U {
		} else {
			V = U + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = V
			if V != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = W
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
	} else {
		b5 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b5))) = X + 1
	}
	if e == 0 {
	} else {
		Y = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < Y {
		} else {
			Z = Y + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = Z
			if Z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
	} else {
		b6 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b6))) = ab + 1
	}
	if f == 0 {
	} else {
		ac = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < ac {
		} else {
			ad = ac + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = ad
			if ad != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
	} else {
		b7 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b7))) = af + 1
	}
	if g == 0 {
	} else {
		ag = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < ag {
		} else {
			ah = ag + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = ah
			if ah != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
	} else {
		b8 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b8))) = aj + 1
	}
	if h == 0 {
	} else {
		ak = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < ak {
		} else {
			al = ak + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = al
			if al != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = am
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
	} else {
		b9 = m.G5
		*(*int32)(unsafe.Add(a, uint32(b9))) = an + 1
	}
	if i == 0 {
	} else {
		ao = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < ao {
		} else {
			ap = ao + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = ap
			if ap != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
	} else {
		ca = m.G5
		*(*int32)(unsafe.Add(a, uint32(ca))) = ar + 1
	}
	if j == 0 {
	} else {
		as = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < as {
		} else {
			at = as + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = at
			if at != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = au
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
	} else {
		cb = m.G5
		*(*int32)(unsafe.Add(a, uint32(cb))) = av + 1
	}
	if k == 0 {
	} else {
		aw = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < aw {
		} else {
			ax = aw + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = ax
			if ax != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
	} else {
		cc = m.G5
		*(*int32)(unsafe.Add(a, uint32(cc))) = az + 1
	}
	if l == 0 {
	} else {
		aA = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < aA {
		} else {
			aB = aA + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = aB
			if aB != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
	} else {
		cd = m.G5
		*(*int32)(unsafe.Add(a, uint32(cd))) = aD + 1
	}
	if n == 0 {
	} else {
		aE = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < aE {
		} else {
			aF = aE + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = aF
			if aF != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
	} else {
		ce = m.G5
		*(*int32)(unsafe.Add(a, uint32(ce))) = aH + 1
	}
	if o == 0 {
	} else {
		aI = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < aI {
		} else {
			aJ = aI + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = aJ
			if aJ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
	} else {
		cf = m.G5
		*(*int32)(unsafe.Add(a, uint32(cf))) = aL + 1
	}
	if p == 0 {
	} else {
		aM = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < aM {
		} else {
			aN = aM + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aN
			if aN != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
	} else {
		cg = m.G5
		*(*int32)(unsafe.Add(a, uint32(cg))) = aP + 1
	}
	if q == 0 {
	} else {
		aQ = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < aQ {
		} else {
			aR = aQ + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = aR
			if aR != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, q)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
	} else {
		ch = m.G5
		*(*int32)(unsafe.Add(a, uint32(ch))) = aT + 1
	}
	if r == 0 {
	} else {
		aU = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aU {
		} else {
			aV = aU + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aV
			if aV != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, r)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
	} else {
		ci = m.G5
		*(*int32)(unsafe.Add(a, uint32(ci))) = aX + 1
	}
	if s == 0 {
	} else {
		aY = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < aY {
		} else {
			aZ = aY + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = aZ
			if aZ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, s)
				a = m.M
			}
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
	} else {
		cj = m.G5
		*(*int32)(unsafe.Add(a, uint32(cj))) = a1 + 1
	}
	if t == 0 {
	} else {
		a2 = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < a2 {
		} else {
			a3 = a2 + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = a3
			if a3 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, t)
				a = m.M
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
	} else {
		ck = m.G5
		*(*int32)(unsafe.Add(a, uint32(ck))) = a5 + 1
	}
	if u == 0 {
	} else {
		a6 = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < a6 {
		} else {
			a7 = a6 + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = a7
			if a7 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, u)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
	} else {
		cl = m.G5
		*(*int32)(unsafe.Add(a, uint32(cl))) = a9 + 1
	}
	if v == 0 {
	} else {
		ba = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < ba {
		} else {
			bb = ba + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = bb
			if bb != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, v)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
	} else {
		cm = m.G5
		*(*int32)(unsafe.Add(a, uint32(cm))) = bd + 1
	}
	if w == 0 {
	} else {
		be = *(*int32)(unsafe.Add(a, uint32(w)))
		if 1073741823 < be {
		} else {
			bf = be + -1
			*(*int32)(unsafe.Add(a, uint32(w))) = bf
			if bf != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, w)
				a = m.M
			}
		}
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
	} else {
		cn = m.G5
		*(*int32)(unsafe.Add(a, uint32(cn))) = bh + 1
	}
	if x == 0 {
	} else {
		bi = *(*int32)(unsafe.Add(a, uint32(x)))
		if 1073741823 < bi {
		} else {
			bj = bi + -1
			*(*int32)(unsafe.Add(a, uint32(x))) = bj
			if bj != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, x)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bl {
	} else {
		co = m.G5
		*(*int32)(unsafe.Add(a, uint32(co))) = bl + 1
	}
	if y == 0 {
	} else {
		bm = *(*int32)(unsafe.Add(a, uint32(y)))
		if 1073741823 < bm {
		} else {
			bn = bm + -1
			*(*int32)(unsafe.Add(a, uint32(y))) = bn
			if bn != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, y)
				a = m.M
			}
		}
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
	} else {
		cp = m.G5
		*(*int32)(unsafe.Add(a, uint32(cp))) = bp + 1
	}
	if z == 0 {
	} else {
		bq = *(*int32)(unsafe.Add(a, uint32(z)))
		if 1073741823 < bq {
		} else {
			br = bq + -1
			*(*int32)(unsafe.Add(a, uint32(z))) = br
			if br != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, z)
				a = m.M
			}
		}
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
	} else {
		cq = m.G5
		*(*int32)(unsafe.Add(a, uint32(cq))) = bt + 1
	}
	if A == 0 {
	} else {
		bu = *(*int32)(unsafe.Add(a, uint32(A)))
		if 1073741823 < bu {
		} else {
			bv = bu + -1
			*(*int32)(unsafe.Add(a, uint32(A))) = bv
			if bv != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, A)
				a = m.M
			}
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
	} else {
		cr = m.G5
		*(*int32)(unsafe.Add(a, uint32(cr))) = bx + 1
	}
	if B == 0 {
	} else {
		by = *(*int32)(unsafe.Add(a, uint32(B)))
		if 1073741823 < by {
		} else {
			bz = by + -1
			*(*int32)(unsafe.Add(a, uint32(B))) = bz
			if bz != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, B)
				a = m.M
			}
		}
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < bB {
	} else {
		cs = m.G5
		*(*int32)(unsafe.Add(a, uint32(cs))) = bB + 1
	}
	if C == 0 {
	} else {
		bC = *(*int32)(unsafe.Add(a, uint32(C)))
		if 1073741823 < bC {
		} else {
			bD = bC + -1
			*(*int32)(unsafe.Add(a, uint32(C))) = bD
			if bD != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, C)
				a = m.M
			}
		}
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
	} else {
		ct = m.G5
		*(*int32)(unsafe.Add(a, uint32(ct))) = bF + 1
	}
	if D == 0 {
	} else {
		bG = *(*int32)(unsafe.Add(a, uint32(D)))
		if 1073741823 < bG {
		} else {
			bH = bG + -1
			*(*int32)(unsafe.Add(a, uint32(D))) = bH
			if bH != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, D)
				a = m.M
			}
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
	} else {
		cu = m.G5
		*(*int32)(unsafe.Add(a, uint32(cu))) = bJ + 1
	}
	if E == 0 {
	} else {
		bK = *(*int32)(unsafe.Add(a, uint32(E)))
		if 1073741823 < bK {
		} else {
			bL = bK + -1
			*(*int32)(unsafe.Add(a, uint32(E))) = bL
			if bL != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, E)
				a = m.M
			}
		}
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < bN {
	} else {
		cv = m.G5
		*(*int32)(unsafe.Add(a, uint32(cv))) = bN + 1
	}
	if F == 0 {
	} else {
		bO = *(*int32)(unsafe.Add(a, uint32(F)))
		if 1073741823 < bO {
		} else {
			bP = bO + -1
			*(*int32)(unsafe.Add(a, uint32(F))) = bP
			if bP != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, F)
				a = m.M
			}
		}
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < bR {
	} else {
		cw = m.G5
		*(*int32)(unsafe.Add(a, uint32(cw))) = bR + 1
	}
	if G == 0 {
	} else {
		bS = *(*int32)(unsafe.Add(a, uint32(G)))
		if 1073741823 < bS {
		} else {
			bT = bS + -1
			*(*int32)(unsafe.Add(a, uint32(G))) = bT
			if bT != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, G)
				a = m.M
			}
		}
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
	} else {
		cx = m.G5
		*(*int32)(unsafe.Add(a, uint32(cx))) = bV + 1
	}
	if H == 0 {
	} else {
		bW = *(*int32)(unsafe.Add(a, uint32(H)))
		if 1073741823 < bW {
		} else {
			bX = bW + -1
			*(*int32)(unsafe.Add(a, uint32(H))) = bX
			if bX != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, H)
				a = m.M
			}
		}
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < bZ {
	} else {
		cy = m.G5
		*(*int32)(unsafe.Add(a, uint32(cy))) = bZ + 1
	}
	if I == 0 {
	} else {
		b0 = *(*int32)(unsafe.Add(a, uint32(I)))
		if 1073741823 < b0 {
		} else {
			b1 = b0 + -1
			*(*int32)(unsafe.Add(a, uint32(I))) = b1
			if b1 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, I)
				a = m.M
			}
		}
	}
	return 0
}
func Fn9124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, cb, b, cc, aq, ar, aT, cd, ce, q, Q, cf, cg, ch, R, aU int32
	var C, S, i, T, ci, cj, ck, aV, aW, c, aX, cl, aY, as, at, y int32
	var au, r, s, cm, aZ, cn, co, cp, cq, f, a0, a1, av, a2, cr, cs int32
	var a3, ct, cu, a4, t, a5, cv, cw, aw, a6, a7, cx, z, cy, a8, a9 int32
	var o, ba, bb, g, h, cz, d, bc, bd, be, e, bf, bg, cA, D, cB int32
	var cC, ax, cD, cE, cF, cG, bh, bi, bj, j, cH, cI, cJ, cK, cL, ay int32
	var bk, bl, bm, cM, cN, cO, E, cP, cQ, az, cR, cS, cT, cU, bn, k int32
	var cV, cW, cX, cY, cZ, aA, bo, bp, bq, c0, c1, c2, br, bs, bt, c3 int32
	var aB, c4, F, bu, aC, bv, U, bw, c5, bx, c6, c7, c8, by, l, c9 int32
	var da, V, aD, bz, bA, bB, bC, G, bD, bE, bF, db, W, bG, bH, bI int32
	var bJ, bK, H, dc, bL, bM, dd, de, A, B, bN, aE, aF, aG, bO, bP int32
	var n, X, Y, Z, bQ, bR, aa, ab, ac, bS, bT, aH, aI, aJ, aK, aL int32
	var aM, ad, bU, bV, aN, aO, aP, aQ, bW, ae, bX, bY, bZ, df, af, ag int32
	var ah, aR, ai, aj, b0, I, J, K, L, N, ak, al, am, an, ao, b1 int32
	var b2, u, v, p, w, x, b3, b4, b5, b6, b7, b8, ap, b9, ca, O int32
	var P int32
	var dg int64
	_, _ = ch, ck
	aS = 0
	cb = m.G0
	b = cb - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	cc = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(cc)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dg
	if l3 == aS {
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto b
	}
	if aq == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 22201
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 125320
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, T+124861, b)
	a = m.M
b:
	bS = m.G1
	Fn8765(m, bS+22180, 3145, bS+3787)
	a = m.M
	O = 0
	P = b
e:
	m.G0 = P + 80
	return O
f:
	if v == 0 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b3 {
		goto l
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b4
	if b4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if w == 0 {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b5 {
		goto m
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b6
	if b6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if x == 0 {
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b7 {
		goto n
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b8
	if b8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	ap = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if ap == 0 {
		O = u
		P = p
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b9 {
		O = u
		P = p
		goto e
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ca
	if ca != 0 {
		O = u
		P = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	O = u
	P = p
	goto e
A:
	b1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b1 {
		u = ak
		v = am
		p = b
		w = an
		x = ao
		goto f
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b2
	if b2 != 0 {
		u = ak
		v = am
		p = b
		w = an
		x = ao
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	u = ak
	v = am
	p = b
	w = an
	x = ao
	goto f
g:
	if J == 0 {
		u = I
		v = K
		p = b
		w = L
		x = N
		goto f
	}
	ak = I
	al = J
	am = K
	an = L
	ao = N
	goto A
B:
	if 1073741823 < aR {
		I = af
		J = ag
		K = ah
		L = ai
		N = aj
		goto g
	}
	b0 = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		I = af
		J = ag
		K = ah
		L = ai
		N = aj
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	I = af
	J = ag
	K = ah
	L = ai
	N = aj
	goto g
C:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bX {
		goto o
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bY
	if bY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	bZ = m.G1
	Fn8765(m, bZ+22180, bW, bZ+3787)
	a = m.M
	if i != 0 {
		goto X
	}
	I = 0
	J = aN
	K = aO
	L = aP
	N = aQ
	goto g
p:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad == 0 {
		goto q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bU {
		goto q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bV
	if bV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	aN = aJ
	aO = aI
	aP = aK
	aQ = aL
	bW = aM
	goto C
D:
	aH = 0
	aI = aH
	aJ = S
	aK = aH
	aL = aH
	aM = bT
	goto p
Y:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto Z
	}
	bT = 3148
	goto D
aa:
	if q == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
r:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	i = m.Env.PySet_New(m, S)
	a = m.M
	if i != 0 {
		goto Y
	}
	bT = 3147
	goto D
y:
	if l2 != 1 {
		goto W
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aU {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aU + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	C = R
	goto r
z:
	cd = m.G1
	ce = Fn8903(m, l3, l1+l2<<2, b+56, b+52, l2, aq, cd+22201)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ce < 0 {
		goto aa
	}
	if l2 != 0 {
		C = q
		goto r
	}
	if q != 0 {
		C = q
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 22201
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 125320
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, Q+124861, b+32)
	a = m.M
	goto b
V:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aT {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aT + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	goto z
Z:
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aX + 1
ad:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cl))) = C
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aY != 0 {
		goto ae
	}
	as = 0
	aE = as
	aF = as
	aG = as
af:
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if bO <= 1073741823 {
		goto ag
	}
	ak = i
	al = c
	am = aE
	an = aF
	ao = aG
	goto A
E:
	aN = c
	aO = f
	aP = r
	aQ = s
	bW = 3153
	goto C
h:
	aI = f
	aJ = c
	aK = aa
	aL = ab
	aM = ac
	goto p
F:
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		aa = X
		ab = Y
		ac = Z
		goto h
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		aa = X
		ab = Y
		ac = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	aa = X
	ab = Y
	ac = Z
	goto h
a:
	X = d
	Y = e
	Z = n
	goto F
G:
	n = 3162
	goto a
ae:
	at = 0
	y = at
	au = aY
	r = at
	s = at
ah:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if au <= cm>>1 {
		goto ai
	}
	aZ = au + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	co = *(*int32)(unsafe.Add(a, uint32(cn+aZ<<2)))
	f = co
aj:
	if f != 0 {
		goto ak
	}
	aI = y
	aJ = c
	aK = r
	aL = s
	aM = 3151
	goto p
al:
	aE = f
	aF = A
	aG = B
	goto af
ai:
	cp = m.G1
	cq = Fn9026(m, cp+1033308, c)
	a = m.M
	f = cq
	goto aj
ak:
	if y == 0 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto s
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if a2&536870912 == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cr = m.G16
	cs = m.G1
	if av == cr {
		goto an
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[186])))
	ct = m.G35
	if av != ct {
		goto ao
	}
an:
	cu = m.Env.PyDict_Size(m, f)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a4 + 1
ap:
	o = f
	ba = cu
	bb = 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	g = r
	h = s
c:
	cz = Fn8923(m, o, ba, b+76, b+72, b+68, bb)
	a = m.M
	switch cz + 1 {
	case 0:
		X = g
		Y = h
		Z = 3153
		goto F
	case 1:
		goto ar
	default:
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if g == 0 {
		goto t
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto t
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if h == be {
		goto u
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto u
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cA = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[187])))
	cB = m.G5
	if D != cB {
		goto as
	}
	cC = m.G5
	if d != cC {
		goto i
	}
v:
	cM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+87)))
	if cN&2 != 0 {
		g = d
		h = e
		goto c
	}
at:
	cO = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[188])))
	cP = m.G5
	if E != cP {
		goto au
	}
	cQ = m.G5
	if d != cQ {
		goto j
	}
w:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = *(*int32)(unsafe.Add(a, uint32(c2)+84))
	if br&268435456 == 0 {
		aC = br
		goto H
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[189])))
	aB = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[190])))
	c4 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c3, aB, c4)
	a = m.M
	if F == bs {
		goto av
	}
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bu {
		l = F
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bu + 1
	l = F
I:
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	da = m.G12
	if c9 == da {
		goto aw
	}
	G = l
	bD = 0
	bE = -2147483647
	bF = b + 60
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	db = Fn8758(m, G, bF, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = db
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto x
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bH
	if bH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bI {
		goto J
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ
	if bJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	bK = 3162
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == 0 {
		n = bK
		goto a
	}
	dc = m.Env.PySet_Add(m, i, H)
	a = m.M
	if dc == -1 {
		n = bK
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bL {
		goto K
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bM
	if bM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
ay:
	g = d
	h = e
	goto c
d:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bN != 0 {
		y = f
		au = bN
		r = A
		s = B
		goto ah
	}
	goto al
L:
	o = a8
	ba = 0
	bb = a9
	goto aq
M:
	a8 = t
	a9 = 0
	goto L
am:
	if a2&33554432 == 0 {
		A = r
		B = s
		goto d
	}
	cy = m.Env.PyList_Extend(m, c, f)
	a = m.M
	if cy != -1 {
		A = r
		B = s
		goto d
	}
	aa = r
	ab = s
	ac = 3168
	goto h
ao:
	if a3 == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	t = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483647), int32(0))
	a = m.M
	if t != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto E
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if z == 0 {
		goto E
	}
	a8 = z
	a9 = 0
	goto L
az:
	cx = m.Env.PyObject_GetIter(m, f)
	a = m.M
	z = cx
	goto k
aA:
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cv = m.G13
	if a5 == cv {
		goto M
	}
	cw = m.G14
	if a5 == cw {
		goto M
	}
	aw = m.Env.PyObject_GetIter(m, t)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		z = aw
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	if a7 != 0 {
		z = aw
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	z = aw
	goto k
aB:
	n = 3166
	goto a
N:
	if bm == 0 {
		goto at
	}
	goto v
i:
	bj = 3154
	j = m.Env.PyObject_RichCompare(m, d, D, int32(2))
	a = m.M
	if j == 0 {
		n = bj
		goto a
	}
	cH = m.G18
	if j == cH {
		goto O
	}
	cI = m.G17
	if j == cI {
		goto O
	}
	cJ = m.G5
	if j != cJ {
		goto aC
	}
O:
	cK = m.G18
	ay = base.B2i32(j == cK)
aD:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto P
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	if ay < 0 {
		n = bj
		goto a
	}
	bm = ay
	goto N
ar:
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bh {
		A = g
		B = h
		goto d
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bi
	if bi != 0 {
		A = g
		B = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	A = g
	B = h
	goto d
as:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = m.G10
	if ax == cD {
		goto i
	}
	cE = m.G26
	if ax != cE {
		goto aE
	}
	if d == D {
		goto v
	}
	goto i
aE:
	cF = m.G27
	if ax != cF {
		goto i
	}
	if d == D {
		goto v
	}
	cG = m.Env.PyUnicode_Equal(m, d, D)
	a = m.M
	bm = base.B2i32(cG != 0)
	goto N
aC:
	cL = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	ay = cL
	goto aD
aF:
	if aC&33554432 == 0 {
		g = d
		h = e
		goto c
	}
	de = m.Env.PyList_Extend(m, c, e)
	a = m.M
	if de != -1 {
		g = d
		h = e
		goto c
	}
	goto aB
Q:
	dd = m.Env.PyList_Append(m, c, e)
	a = m.M
	if dd != -1 {
		g = d
		h = e
		goto c
	}
	n = 3164
	goto a
av:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto aG
	}
	c6 = m.G22
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bx, c7)
	a = m.M
	if c8 == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	by = Fn8768(m, aB)
	a = m.M
	if by == 0 {
		goto G
	}
	l = by
	goto I
H:
	if aC&536870912 == 0 {
		goto aF
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bv <= U {
		goto Q
	}
	if U <= bv>>1 {
		goto Q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bw + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c5+U<<2))) = e
	goto ay
R:
	if bq != 0 {
		goto w
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+84))
	aC = c1
	goto H
j:
	bn = 3161
	k = m.Env.PyObject_RichCompare(m, d, E, int32(2))
	a = m.M
	if k == 0 {
		n = bn
		goto a
	}
	cV = m.G18
	if k == cV {
		goto S
	}
	cW = m.G17
	if k == cW {
		goto S
	}
	cX = m.G5
	if k != cX {
		goto aI
	}
S:
	cY = m.G18
	aA = base.B2i32(k == cY)
aJ:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto T
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	if aA < 0 {
		n = bn
		goto a
	}
	bq = aA
	goto R
au:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cR = m.G10
	if az == cR {
		goto j
	}
	cS = m.G26
	if az != cS {
		goto aK
	}
	if d == E {
		goto w
	}
	goto j
aK:
	cT = m.G27
	if az != cT {
		goto j
	}
	if d == E {
		goto w
	}
	cU = m.Env.PyUnicode_Equal(m, d, E)
	a = m.M
	bq = base.B2i32(cU != 0)
	goto R
aI:
	cZ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aA = cZ
	goto aJ
aw:
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	aD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bz {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bz + 1
aL:
	bA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bA {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bA + 1
aM:
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bB {
		goto U
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bC
	if bC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	G = aD
	bD = V
	bE = 2
	bF = b + 56
	goto ax
ag:
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	af = i
	ag = c
	ah = aE
	aR = bP
	ai = aF
	aj = aG
	goto B
X:
	df = *(*int32)(unsafe.Add(a, uint32(i)))
	af = 0
	ag = aN
	ah = aO
	aR = df
	ai = aP
	aj = aQ
	goto B
}
