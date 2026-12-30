//go:build !arm64 && !amd64

package p97

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p96"
	"unsafe"
)

func Fn467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b7, b, b8, Y, Z, an, b9, ca, l, D, cb, cc, cd, E, ao int32
	var aa, ap, aq, v, ce, ab, n, cf, ar, ac, F, cg, ch, ci, as, at int32
	var au, ad, av, cj, o, c, d, aw, ax, ck, ae, cl, w, ay, az, cm int32
	var cn, co, aA, h, cp, aB, cq, aC, cr, cs, e, aD, aE, ct, cu, G int32
	var H, aF, aG, aH, aI, x, s, aJ, aK, y, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, z, I, aY, aZ, f, a0, J, a1, a2 int32
	var a3, a4, a5, K, a6, a7, p, a8, cv, L, q, k, cw, a9, cx, cy int32
	var cz, cA, cB, af, ba, bb, ag, cC, bc, ah, bd, cD, cE, ai, N, cF int32
	var aj, cG, A, be, bf, cH, cI, cJ, bg, i, cK, bh, cL, bi, cM, cN int32
	var j, bj, bk, bl, cO, cP, ak, al, bm, bn, bo, bp, B, t, bq, br int32
	var cQ, cR, O, bs, bt, bu, bv, bw, bx, P, by, bz, Q, bA, bB, R int32
	var bC, bD, bE, S, bF, bG, bH, bI, bJ, bK, bL, bM, bN, g, r, bO int32
	var T, bP, bQ, bR, bS, bT, bU, U, bV, bW, V, bX, bY, W, bZ, b0 int32
	var b1, b2, b3, u, X, b4, b5, b6, C int32
	var cS int64
	_, _ = cd, ci
	am = 0
	b7 = m.G0
	b = b7 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	b8 = m.G1
	cS = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cS
	if l3 == am {
		goto C
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto c
	}
	if Y == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 54206
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 122704
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, F+122245, b)
	a = m.M
c:
	b6 = m.G1
	Fn412(m, b6+54056, 119, b6+3625)
	a = m.M
	C = 0
e:
	m.G0 = b + 80
	return C
E:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[1])))
	ae = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2])))
	cl = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ae, cl)
	a = m.M
	if w == aw {
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		h = w
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
	h = w
F:
	cp = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[3])))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aC == 0 {
		goto W
	}
	cr = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, h, aB)
	a = m.M
	e = cr
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	if e == 0 {
		f = h
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto G
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cu = m.G27
	if ct == cu {
		goto Y
	}
	x = e
	s = 0
	aJ = aq
	aK = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	y = Fn409(m, x, aJ, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	if s == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto H
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	if y == aP {
		goto aa
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto I
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	if c == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if o == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if d == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX == 0 {
		goto j
	}
d:
	bL = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < bM {
		u = bL
		goto J
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = bM + 1
	u = bN
J:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X == 0 {
		C = u
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b4 {
		C = u
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b5
	if b5 != 0 {
		C = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	C = u
	goto e
ab:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = au + 1
ac:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = av + 1
ad:
	cj = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	o = n
	c = ad
	d = cj
	goto E
ae:
	if l == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
k:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	aq = b + 60
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ab = ce
af:
	n = *(*int32)(unsafe.Add(a, uint32(ab)))
	if n == 0 {
		goto ag
	}
	cf = m.G5
	if n != cf {
		goto ab
	}
ag:
	ar = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if ar != 0 {
		ab = ar
		goto af
	}
	ac = 0
	o = ac
	c = ac
	d = ac
	goto E
C:
	if l2 != 1 {
		goto U
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ao {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ao + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aa = E
	goto k
D:
	b9 = m.G1
	ca = Fn458(m, l3, l1+l2<<2, b+56, b+52, l2, Y, b9+54206)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ca < 0 {
		goto ae
	}
	if l2 != 0 {
		aa = l
		goto k
	}
	if l != 0 {
		aa = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 54206
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 122704
	cb = m.G10
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, D+122245, b+32)
	a = m.M
	goto c
T:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < an {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = an + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	goto D
b:
	bO = *(*int32)(unsafe.Add(a, uint32(v)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = o
	if T == 0 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bP {
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bQ
	if bQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	if bS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d == 0 {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto n
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bV {
		goto o
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bW
	if bW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bX {
		goto p
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bY
	if bY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W == 0 {
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bZ {
		goto q
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b0
	if b0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto r
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	b3 = m.G1
	Fn412(m, b3+54056, r, b3+3625)
	a = m.M
	u = 0
	goto J
K:
	g = p
	r = 129
	goto b
j:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
a:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == a0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	if f == a3 {
		goto t
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto t
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		goto u
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		goto u
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	if a7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+88))
	cv = m.G13
	L = 127
	if a8 == p {
		g = p
		r = L
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cv)))
	if q == k {
		goto v
	}
	cw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cw)+84))
	if a9&67108864 == 0 {
		goto aj
	}
	cx = Fn453(m, q, k)
	a = m.M
	ai = cx
L:
	if ai == 0 {
		g = p
		r = L
		goto b
	}
v:
	N = m.G1
	Fn412(m, N+54056, 127, N+3625)
	a = m.M
	Fn454(m, v, b+76, b+68, b+72)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[1])))
	aj = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4])))
	cG = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cF, aj, cG)
	a = m.M
	if A == 0 {
		goto ak
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		i = A
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = be + 1
	i = A
M:
	cK = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[5])))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if bi == 0 {
		goto al
	}
	cM = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, i, bh)
	a = m.M
	j = cM
am:
	bj = 129
	if j != 0 {
		goto an
	}
	g = i
	r = bj
	goto b
V:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto N
	}
	cm = m.G13
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, az, cn)
	a = m.M
	if co != 0 {
		goto ao
	}
	f = 0
	goto a
N:
	aA = Fn414(m, ae)
	a = m.M
	if aA != 0 {
		h = aA
		goto F
	}
	f = 0
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
W:
	cs = m.Env.PyObject_GetAttr(m, h, aB)
	a = m.M
	e = cs
	goto X
Y:
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aF {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aF + 1
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aG {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aG + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto O
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	x = H
	s = G
	aJ = b + 56
	aK = 2
	goto Z
aa:
	z = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == z {
		f = z
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aY {
		f = z
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aZ
	if aZ != 0 {
		f = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	f = z
	goto a
aj:
	cy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+84))
	if -1 < cz {
		goto f
	}
	if -1 < a9 {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if cA&1073741824 == 0 {
		goto f
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cB&64 == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if af == 0 {
		goto ar
	}
	ba = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if ba < 1 {
		g = p
		r = L
		goto b
	}
	bb = ba
	ag = af + 16
as:
	cC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cC == k {
		goto v
	}
	bc = bb + -1
	if bc == 0 {
		g = p
		r = L
		goto b
	}
	bb = bc
	ag = ag + 4
	goto as
f:
	cE = m.Env.PyErr_GivenExceptionMatches(m, q, k)
	a = m.M
	ai = cE
	goto L
ar:
	ah = q
at:
	if ah == 0 {
		goto au
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ah)+128))
	if bd != k {
		ah = bd
		goto at
	}
	goto v
au:
	cD = m.G15
	ai = base.B2i32(k == cD)
	goto L
ak:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto av
	}
	cH = m.G13
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, bf, cI)
	a = m.M
	if cJ == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bg = Fn414(m, aj)
	a = m.M
	if bg == 0 {
		goto K
	}
	i = bg
	goto M
al:
	cN = m.Env.PyObject_GetAttr(m, i, bh)
	a = m.M
	j = cN
	goto am
an:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto P
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cP = m.G27
	if cO == cP {
		goto aw
	}
	B = j
	t = 0
	bq = -2147483647
	br = aq
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cR
	O = Fn409(m, B, br, bq)
	a = m.M
	if t == 0 {
		goto w
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto w
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto Q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	if O != 0 {
		goto ay
	}
	g = 0
	r = bj
	goto b
aw:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bm {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bm + 1
az:
	bn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bn {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bn + 1
aA:
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto R
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	B = ak
	t = al
	bq = 2
	br = b + 56
	goto ax
ay:
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		goto S
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bx
	if bx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bz
	if bz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
x:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q == 0 {
		goto y
	}
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bA {
		goto y
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bB
	if bB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto z
	}
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bC {
		goto z
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bD
	if bD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	bE = *(*int32)(unsafe.Add(a, uint32(v)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = o
	if S == 0 {
		goto A
	}
	bF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bF {
		goto A
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bG
	if bG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if c == 0 {
		goto B
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto B
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if d == 0 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	if bK != 0 {
		goto d
	}
	goto j
	goto j
}
func Fn994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cc
	c9 = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[8])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 8468
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27185
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, G+122245, b)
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
	Fn874(m, ca+8150, 372, ca+1234)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 8468
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 27185
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, T+122245, b+32)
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
	aE = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[9])))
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
	aG = 373
	if g == 0 {
		as = aG
		goto v
	}
	ct = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[10])))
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
	bE = 374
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
	Fn874(m, b1+8150, as, b1+1234)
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
	cj = Fn959(m, l3, au, b+64, b+56, l2, F, ci+8468)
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
	ce = Fn959(m, l3, au, b+64, b+56, l2, F, cd+8468)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[11])))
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
	bE = 375
	goto Y
aj:
	cA = m.Env.PyObject_GetAttr(m, c, aJ)
	a = m.M
	d = cA
	goto ak
al:
	cB = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[12])))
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
	bG = 376
	goto Z
am:
	cE = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	f = cE
	goto an
ao:
	cF = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[13])))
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
	O = 377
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
	cJ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[14])))
	ae = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[15])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[16])))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if aU == 0 {
		goto at
	}
	cQ = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	l = cQ
au:
	I = 378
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
	O = 378
	P = f
	Q = h
	goto h
as:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto aw
	}
	cL = m.G13
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aR, cM)
	a = m.M
	if cN == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aS = Fn877(m, ae)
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
	cT = m.G27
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
	o = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[17])))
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
		cX = m.G10
		cY = *(*int32)(unsafe.Add(a, uint32(cX)))
		m.Env.PyErr_SetString(m, cY, cW+61584)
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
	c1 = m.G9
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
	c5 = m.G27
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
	c3 = m.G9
	K = Fn864(m, c3, b+68, -2147483647, ai)
	a = m.M
	if K != 0 {
		goto aI
	}
	al = e
	am = d
	an = 373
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
func Fn996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cc
	c9 = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[8])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 8468
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27185
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, G+122245, b)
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
	Fn874(m, ca+8053, 411, ca+1234)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 8468
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 27185
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, T+122245, b+32)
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
	aE = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[18])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[10])))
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
	Fn874(m, b1+8053, as, b1+1234)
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
	cj = Fn959(m, l3, au, b+64, b+56, l2, F, ci+8468)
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
	ce = Fn959(m, l3, au, b+64, b+56, l2, F, cd+8468)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[11])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[12])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[13])))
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
	cJ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[14])))
	ae = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[15])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[16])))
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
	cL = m.G13
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aR, cM)
	a = m.M
	if cN == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aS = Fn877(m, ae)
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
	cT = m.G27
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
	o = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[17])))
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
		cX = m.G10
		cY = *(*int32)(unsafe.Add(a, uint32(cX)))
		m.Env.PyErr_SetString(m, cY, cW+61584)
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
	c1 = m.G9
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
	c5 = m.G27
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
	c3 = m.G9
	K = Fn864(m, c3, b+68, -2147483647, ai)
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
func Fn1003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cf, b, an, cg, I, ao, T, ap, U, aq, ch, ci, V, ar, W, as int32
	var J, cj, ck, cl, cm, cn, at, X, Y, au, co, av, aw, Z, p, q int32
	var cp, cq, cr, cs, ax, ct, ay, c, aa, cu, az, cv, cw, f, aA, cx int32
	var aB, cy, aC, cz, cA, i, C, cB, aD, cC, aE, cD, cE, e, cF, aF int32
	var cG, aG, cH, cI, g, aH, cJ, ab, cK, D, aI, aJ, cL, cM, cN, aK int32
	var h, cO, aL, cP, aM, cQ, cR, k, cS, aN, cT, aO, cU, cV, l, aP int32
	var cW, cX, ac, ad, aQ, aR, aS, aT, r, aU, n, aV, cY, o, aW, d int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, K, a7, a8, a9, ba, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, L, bb, bc, ae, c7, N, bd, be, bf int32
	var j, c8, c9, af, ag, bg, bh, bi, bj, E, s, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, ah, bz, bA, bB, bC, bD int32
	var bE, bF, ai, aj, ak, al, am, bG, bH, bI, bJ, bK, bL, bM, t, u int32
	var v, w, x, y, z, A, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, B, b5, F, O, b6, b7, P, b8 int32
	var b9, G, Q, da, db, dc, R, ca, cb, S, cc, cd, ce, H int32
	var dd int64
	_, _ = cl, dc
	cf = m.G0
	b = cf - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	an = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	dd = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dd
	if l3 == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto d
	}
	if I == 0 {
		goto t
	}
	ao = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto u
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 8468
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 27185
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, J+122245, b)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cc {
		goto h
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cd
	if cd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	ce = m.G1
	Fn874(m, ce+8241, 508, ce+1234)
	a = m.M
	H = 0
f:
	m.G0 = b + 80
	return H
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ca {
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cb
	if cb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 8468
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27185
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, Q+122245, b+32)
	a = m.M
	goto d
P:
	G = p + 2
	goto a
Q:
	G = p + 3
	goto a
g:
	ct = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[19])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cu = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	az = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if az == 0 {
		goto R
	}
	cv = m.T0[az].(func(*base.Module, int32, int32) int32)(m, aa, ay)
	a = m.M
	f = cv
S:
	aA = 509
	if f == 0 {
		B = aA
		goto b
	}
	cx = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[10])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aC == 0 {
		goto T
	}
	cz = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, aB)
	a = m.M
	i = cz
U:
	C = 0
	if i != 0 {
		goto V
	}
	bz = 510
W:
	bA = bz
	bB = 0
X:
	bC = C
	bD = bA
	bE = bB
	bF = 0
Y:
	ai = bC
	aj = bD
	ak = bE
	al = bF
	am = 0
v:
	bG = 0
	bH = ai
	bI = aj
	bJ = ak
	bK = al
	bL = am
Z:
	bM = 0
	t = bG
	u = bH
	v = bM
	w = bM
	x = bI
	y = bJ
	z = bK
	A = bL
w:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto x
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if i == 0 {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bP {
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	if bQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if y == 0 {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bR {
		goto j
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bS
	if bS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	if z == 0 {
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		goto k
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bU
	if bU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	if u == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bV {
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bW
	if bW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	if A == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	if t == 0 {
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bZ {
		goto n
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b0
	if b0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	if v == 0 {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b1 {
		goto o
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b2
	if b2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	if w == 0 {
		B = x
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		B = x
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b4
	if b4 != 0 {
		B = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	B = x
b:
	b5 = m.G1
	Fn874(m, b5+8241, B, b5+1234)
	a = m.M
	F = 0
aa:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		H = F
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b8 {
		H = F
		goto f
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b9
	if b9 != 0 {
		H = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	H = F
	goto f
y:
	at = (2 - l2) & 3
	if at == 0 {
		Z = l2
		goto ab
	}
	X = l2
	Y = b + 56 + l2<<2
	au = at
ac:
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if co == 0 {
		G = X
		goto a
	}
	av = X + 1
	aw = au + -1
	if aw != 0 {
		X = av
		Y = Y + 4
		au = aw
		goto ac
	}
	Z = av
ab:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = Z
	q = b + 56 + Z<<2
ad:
	cp = *(*int32)(unsafe.Add(a, uint32(q)))
	if cp == 0 {
		G = p
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cq != 0 {
		goto ae
	}
	G = p + 1
	goto a
M:
	cm = m.G1
	cn = Fn959(m, l3, ao, b+64, b+56, l2, I, cm+8468)
	a = m.M
	if cn < 0 {
		goto d
	}
	goto y
t:
	if l2 != 2 {
		goto O
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto g
u:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	ch = m.G1
	ci = Fn959(m, l3, ao, b+64, b+56, l2, I, ch+8468)
	a = m.M
	if ci < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto y
N:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto u
ae:
	cr = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cr == 0 {
		goto P
	}
	cs = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cs == 0 {
		goto Q
	}
	ax = p + 4
	if ax != 2 {
		p = ax
		q = q + 16
		goto ad
	}
	goto g
R:
	cw = m.Env.PyObject_GetAttr(m, aa, ay)
	a = m.M
	f = cw
	goto S
T:
	cA = m.Env.PyObject_GetAttr(m, c, aB)
	a = m.M
	i = cA
	goto U
V:
	cB = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[12])))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aE == 0 {
		goto aj
	}
	cD = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	e = cD
ak:
	if e != 0 {
		goto al
	}
	bz = 511
	goto W
aj:
	cE = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	e = cE
	goto ak
al:
	cF = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[13])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if aG == 0 {
		goto am
	}
	cH = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	g = cH
an:
	if g != 0 {
		goto ao
	}
	bA = 512
	bB = e
	goto X
am:
	cI = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	g = cI
	goto an
ao:
	aH = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[14])))
	ab = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[15])))
	cK = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ab, cK)
	a = m.M
	if D == 0 {
		goto ap
	}
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aI {
		h = D
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aI + 1
	h = D
z:
	cO = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[20])))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if aM == 0 {
		goto aq
	}
	cQ = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	k = cQ
ar:
	if k != 0 {
		goto as
	}
	bG = h
	bH = C
	bI = 514
	bJ = e
	bK = g
	bL = 0
	goto Z
q:
	bC = ah
	bD = 513
	bE = e
	bF = g
	goto Y
ap:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto at
	}
	cL = m.G13
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aJ, cM)
	a = m.M
	if cN == 0 {
		ah = C
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aK = Fn877(m, ab)
	a = m.M
	if aK == 0 {
		ah = C
		goto q
	}
	h = aK
	goto z
aq:
	cR = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	k = cR
	goto ar
as:
	cS = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[16])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if aO == 0 {
		goto au
	}
	cU = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	l = cU
av:
	if l != 0 {
		goto aw
	}
	aP = 0
	t = h
	u = C
	v = k
	w = aP
	x = 515
	y = e
	z = g
	A = aP
	goto w
au:
	cV = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	l = cV
	goto av
aw:
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = m.G27
	if cW == cX {
		goto ax
	}
	r = h
	aU = b + 68
	n = 0
	aV = -2147483648
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	cY = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[21])))
	if o == 0 {
		a7 = r
		a8 = k
		a9 = l
		ba = n
		goto az
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aW {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aW + 1
aA:
	d = m.Env.PyObject_Vectorcall(m, r, aU, aV, o)
	a = m.M
	if n == 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto A
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if d != 0 {
		goto aB
	}
	K = 0
	a7 = K
	a8 = K
	a9 = K
	ba = K
az:
	t = a7
	u = 0
	v = a8
	w = a9
	x = 513
	y = e
	z = g
	A = ba
	goto w
ax:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aQ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
aC:
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aR {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
aD:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	r = ac
	aU = b + 64
	n = ad
	aV = 1
	goto ay
aB:
	cZ = m.G5
	if d == cZ {
		c0 = m.G1
		c1 = m.G10
		c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
		m.Env.PyErr_SetString(m, c2, c0+61584)
		a = m.M
		c3 = m.G5
		ai = c3
		aj = 513
		ak = e
		al = g
		am = 0
		goto v
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c5 = m.G9
	if c4 != c5 {
		goto aE
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c6 != 1 {
		goto aF
	}
	j = d
c:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c9 = m.G27
	if c8 == c9 {
		goto aG
	}
	E = f
	s = 0
	bk = b + 64 | 4
	bl = -2147483645
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bm = m.Env.PyObject_VectorcallDict(m, E, bk, bl, j)
	a = m.M
	if s == 0 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto s
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto G
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto H
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		goto I
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		goto J
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	if by != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	if bm != 0 {
		F = bm
		goto aa
	}
	B = aA
	goto b
K:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = bf
	goto c
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	c7 = m.G9
	N = Fn864(m, c7, b+68, -2147483647, ae)
	a = m.M
	if N != 0 {
		goto aI
	}
	ai = d
	aj = 509
	ak = e
	al = g
	am = ae
	goto v
aF:
	L = m.Env.PyDict_Copy(m, d)
	a = m.M
	if L == 0 {
		ah = d
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		j = L
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc == 0 {
		bf = L
		goto K
	}
	j = L
	goto c
aI:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		j = N
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		j = N
		goto c
	}
	bf = N
	goto K
aG:
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bg {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bg + 1
aJ:
	bh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bh {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bh + 1
aK:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto L
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	E = af
	s = ag
	bk = b + 64
	bl = 4
	goto aH
}
func Fn1005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cc
	c9 = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[8])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 8468
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27185
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, G+122245, b)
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
	Fn874(m, ca+8403, 549, ca+1234)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 8468
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 27185
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, T+122245, b+32)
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
	aE = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[22])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[10])))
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
	Fn874(m, b1+8403, as, b1+1234)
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
	cj = Fn959(m, l3, au, b+64, b+56, l2, F, ci+8468)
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
	ce = Fn959(m, l3, au, b+64, b+56, l2, F, cd+8468)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[11])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[12])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[13])))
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
	cJ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[14])))
	ae = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[15])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[16])))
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
	cL = m.G13
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aR, cM)
	a = m.M
	if cN == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aS = Fn877(m, ae)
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
	cT = m.G27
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
	o = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[17])))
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
		cX = m.G10
		cY = *(*int32)(unsafe.Add(a, uint32(cX)))
		m.Env.PyErr_SetString(m, cY, cW+61584)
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
	c1 = m.G9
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
	c5 = m.G27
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
	c3 = m.G9
	K = Fn864(m, c3, b+68, -2147483647, ai)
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
func Fn1945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, b1, b, ai, aj, P, Q, ak, R, al, S, am, b2, b3, an, y int32
	var ao, T, ap, b4, aq, b5, ar, U, b6, z, b7, b8, b9, A, as, at int32
	var B, au, av, C, aw, V, W, X, ax, D, ay, Y, ca, az, cb, aA int32
	var l, d, cc, aB, i, cd, aC, ce, n, cf, aD, aE, aF, cg, ch, ci int32
	var E, aG, aH, F, aI, aJ, aK, cj, aL, aM, ck, aN, cl, aO, cm, cn int32
	var co, cp, aP, cq, cr, cs, ct, aQ, aR, cu, cv, cw, aS, cx, Z, cy int32
	var r, aT, aU, cz, cA, cB, aV, cC, aa, cD, s, aW, aX, cE, cF, cG int32
	var aY, e, cH, aZ, cI, a0, cJ, cK, o, G, a1, a2, a3, a4, cL, ab int32
	var cM, t, a5, a6, cN, cO, cP, a7, cQ, a8, cR, a9, cS, cT, ba, bb int32
	var bc, bd, be, bf, f, cU, bg, cV, bh, cW, cX, j, H, bi, cY, cZ int32
	var ac, ad, bj, bk, bl, bm, bn, bo, p, u, c0, c1, I, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, g, c2, bA, c3, bB, c4, c5, k int32
	var J, bC, c6, c7, ae, af, bD, bE, bF, bG, bH, bI, q, v, c8, c9 int32
	var K, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, ag, ah, c, bU int32
	var h, L, bV, bW, N, bX, bY, O, bZ, b0, w int32
	var da, db int64
	_, _, _ = b9, cf, ci
	x = 0
	b1 = m.G0
	b = b1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ai = m.G1
	da = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = da
	db = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = db
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == x {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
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
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 92332
	cf = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto O
	}
	aD = n + 6388
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	if l2 < 1 {
		goto Q
	}
	aE = 3
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	if l2 < 1 {
		goto S
	}
	aF = n + 27185
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, n+122245, b)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	aK = m.G1
	Fn1900(m, aK+86545, 32, aK+1324)
	a = m.M
	w = 0
d:
	m.G0 = b + 96
	return w
s:
	aM = 0
	if aM <= aL {
		goto U
	}
	c = 37
a:
	bU = m.G1
	Fn1900(m, bU+86545, c, bU+1324)
	a = m.M
	h = aM
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bV {
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bW
	if bW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		w = h
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bZ {
		w = h
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b0
	if b0 != 0 {
		w = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	w = h
	goto d
V:
	cj = m.Env.PyObject_SetAttr(m, i, aB, l)
	a = m.M
	aL = cj
	goto s
e:
	cc = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[25])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cd)+76))
	if aC == 0 {
		goto V
	}
	ce = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, i, aB, l)
	a = m.M
	aL = ce
	goto s
o:
	switch l2 + -1 {
	case 0:
		V = 0
		W = x
		goto t
	case 1:
		av = x
		goto u
	case 2:
		goto W
	default:
		goto N
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
p:
	b2 = m.G1
	b3 = Fn1946(m, l3, l1+l2<<2, b+64, b+80, l2, P, b2+92332)
	a = m.M
	if b3 < 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an != 0 {
		T = an
		goto X
	}
	y = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ao + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	T = y
X:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap != 0 {
		U = ap
		goto Z
	}
	b4 = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aq {
		goto aa
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = aq + 1
aa:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	U = ar
Z:
	if l2 != 0 {
		l = T
		d = U
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b6 != 0 {
		l = T
		d = U
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 122704
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, z+122245, b+32)
	a = m.M
	goto f
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	goto p
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	goto q
M:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	goto r
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	if V != 0 {
		Y = V
		goto af
	}
	D = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ay + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	Y = D
af:
	if W != 0 {
		l = Y
		d = W
		goto e
	}
	ca = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < az {
		goto ah
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = az + 1
ah:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	l = Y
	d = aA
	goto e
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	V = C
	W = av
	goto t
W:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < au {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = au + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	av = B
	goto u
O:
	aD = n + 6849
	goto P
Q:
	aE = 1
	goto R
S:
	aF = n + 122704
	goto T
U:
	ck = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[26])))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cl)+76))
	if aO == 0 {
		goto ak
	}
	cm = m.G5
	cn = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, i, aN, cm)
	a = m.M
	aP = cn
al:
	if 0 <= aP {
		goto am
	}
	c = 38
	goto a
ak:
	co = m.G5
	cp = m.Env.PyObject_SetAttr(m, i, aN, co)
	a = m.M
	aP = cp
	goto al
am:
	cq = m.G22
	if d == cq {
		goto v
	}
	cr = m.G21
	if d == cr {
		goto v
	}
	cs = m.G5
	if d != cs {
		goto an
	}
v:
	ct = m.G22
	aR = base.B2i32(d == ct)
ao:
	if aR == 0 {
		goto w
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+87)))
	cw = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[27])))
	if cv&16 != 0 {
		goto ap
	}
	cx = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[30])))
	cy = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, aS, Z, cy)
	a = m.M
	if r == 0 {
		goto aq
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		g = r
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aT + 1
	g = r
x:
	c2 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[31])))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bB == 0 {
		goto ar
	}
	c4 = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, g, bA)
	a = m.M
	k = c4
as:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 0 {
		goto at
	}
	if 1073741823 < J {
		goto y
	}
	bC = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c7 = m.G27
	if c6 == c7 {
		goto au
	}
	bH = -2147483647
	bI = b + 68
	q = 0
	v = k
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	K = Fn1893(m, v, bI, bH)
	a = m.M
	if q == 0 {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bJ {
		goto k
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bK
	if bK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bL {
		goto z
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if K != 0 {
		goto aw
	}
	c = 42
	goto a
an:
	aQ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aQ {
		aR = aQ
		goto ao
	}
	c = 40
	goto a
l:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	c = ah
	goto a
m:
	cU = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[31])))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if bh == 0 {
		goto ax
	}
	cW = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, f, bg)
	a = m.M
	j = cW
ay:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto az
	}
	if 1073741823 < H {
		goto A
	}
	bi = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	cY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cZ = m.G27
	if cY == cZ {
		goto aA
	}
	bn = -2147483647
	bo = b + 68
	p = 0
	u = j
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c1
	I = Fn1893(m, u, bo, bn)
	a = m.M
	if p == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < br {
		goto B
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bs
	if bs != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	if I != 0 {
		goto aC
	}
	c = 45
	goto a
aD:
	if G <= 1073741823 {
		goto aE
	}
	c = 44
	goto a
w:
	cQ = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[26])))
	cR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cR)+76))
	if a9 == 0 {
		goto aF
	}
	cS = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, i, a8, d)
	a = m.M
	ba = cS
aG:
	if 0 <= ba {
		goto aH
	}
	c = 48
	goto a
ap:
	cC = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[28])))
	cD = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aS, aa, cD)
	a = m.M
	if s == 0 {
		goto aI
	}
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		e = s
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aW + 1
	e = s
C:
	cH = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[29])))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if a0 == 0 {
		goto aJ
	}
	cJ = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, e, aZ)
	a = m.M
	o = cJ
aK:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto aD
	}
	if 1073741823 < G {
		goto D
	}
	a1 = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	if l == o {
		goto w
	}
	a4 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[27])))
	ab = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[30])))
	cM = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cL, ab, cM)
	a = m.M
	if t == 0 {
		goto aL
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a5 {
		f = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a5 + 1
	f = t
	goto m
aq:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto F
	}
	cz = m.G13
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aU, cA)
	a = m.M
	if cB != 0 {
		goto aM
	}
	c = 42
	goto a
F:
	aV = Fn1902(m, Z)
	a = m.M
	if aV != 0 {
		g = aV
		goto x
	}
	c = 42
	goto a
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aI:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto G
	}
	cE = m.G13
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aX, cF)
	a = m.M
	if cG != 0 {
		goto aN
	}
	c = 44
	goto a
G:
	aY = Fn1902(m, aa)
	a = m.M
	if aY != 0 {
		e = aY
		goto C
	}
	c = 44
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aJ:
	cK = m.Env.PyObject_GetAttr(m, e, aZ)
	a = m.M
	o = cK
	goto aK
aL:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto H
	}
	cN = m.G13
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, a6, cO)
	a = m.M
	if cP != 0 {
		goto aO
	}
	c = 45
	goto a
H:
	a7 = Fn1902(m, ab)
	a = m.M
	if a7 != 0 {
		f = a7
		goto m
	}
	c = 45
	goto a
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aF:
	cT = m.Env.PyObject_SetAttr(m, i, a8, d)
	a = m.M
	ba = cT
	goto aG
aH:
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		h = bb
		goto b
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	h = bd
	goto b
aE:
	be = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	bf = 44
	if be == 0 {
		ag = e
		ah = bf
		goto l
	}
	c = bf
	goto a
ax:
	cX = m.Env.PyObject_GetAttr(m, f, bg)
	a = m.M
	j = cX
	goto ay
az:
	if H <= 1073741823 {
		goto aP
	}
	c = 45
	goto a
aA:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bj {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bj + 1
aQ:
	bk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bk {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bk + 1
aR:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bn = 2
	bo = b + 64
	p = ad
	u = ac
	goto aB
aC:
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bt {
		goto J
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bu
	if bu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	bv = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < bw {
		h = bv
		goto b
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw + 1
	h = bx
	goto b
aP:
	by = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	bz = 45
	if by == 0 {
		ag = f
		ah = bz
		goto l
	}
	c = bz
	goto a
ar:
	c5 = m.Env.PyObject_GetAttr(m, g, bA)
	a = m.M
	k = c5
	goto as
at:
	if J <= 1073741823 {
		goto aS
	}
	c = 42
	goto a
au:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bD {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bD + 1
aT:
	bE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bE {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bE + 1
aU:
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto K
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bH = 2
	bI = b + 64
	q = af
	v = ae
	goto av
aw:
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bO
	if bO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
L:
	bP = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
		h = bP
		goto b
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	h = bR
	goto b
aS:
	bS = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	bT = 42
	if bS != 0 {
		c = bT
		goto a
	}
	ag = g
	ah = bT
	goto l
}
func Fn3317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, ck, b, cl, ab, ac, aq, ad, cm, cn, s, Q, co, cp, cq, R int32
	var ar, x, as, cr, ae, cs, C, at, S, ct, cu, cv, au, av, aw, cw int32
	var cx, cy, ax, f, ay, cz, af, cA, D, az, aA, cB, cC, cD, aB, l int32
	var cE, cF, ag, ah, aC, aD, aE, aF, y, E, aG, aH, aI, t, aJ, aK int32
	var aL, aM, T, cG, aN, cH, aO, cI, cJ, n, cK, aP, cL, aQ, cM, cN int32
	var z, aR, aS, cO, cP, ai, aj, aT, aU, aV, aW, A, aX, F, aY, aZ int32
	var e, a0, a1, a2, a3, a4, a5, a6, a7, a8, cQ, cR, a9, ba, U, bb int32
	var cS, bc, ak, bd, be, G, cT, cU, cV, cW, bf, bg, bh, cX, cY, cZ int32
	var V, bi, al, bj, am, bk, bl, H, I, bm, bn, g, bo, bp, bq, c0 int32
	var an, o, J, br, c1, c2, bs, bt, bu, bv, bw, d, c, c3, c4, c5 int32
	var c6, bx, by, c7, c8, bz, W, bA, c9, da, db, dc, X, bB, bC, bD int32
	var dd, de, k, df, dg, bE, bF, bG, K, L, N, O, bH, bI, dh, Y int32
	var ao, bJ, bK, bL, bM, di, bN, bO, dj, dk, dl, bP, bQ, bR, bS, bT int32
	var bU, bV, u, v, B, w, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, Z, b7, b8, b9, ca, cb, h, i, j, cc, p, q, r, cd, ce int32
	var cf, cg, aa, ch, ci, cj, P int32
	var dm int64
	_, _, _, _, _ = cq, cv, cW, cZ, dl
	ap = 0
	ck = m.G0
	b = ck - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	cl = m.G1
	dm = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dm
	if l3 == ap {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto b
	}
	if ab == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S + 14260
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S + 122704
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, S+122245, b+48)
	a = m.M
b:
	cj = m.G1
	Fn3186(m, cj+14232, 186, cj+2222)
	a = m.M
	P = 0
e:
	m.G0 = b + 128
	return P
c:
	if q == 0 {
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cd {
		goto g
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ce
	if ce != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	if p == 0 {
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		goto h
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cg
	if cg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa == 0 {
		P = r
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ch {
		P = r
		goto e
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ci
	if ci != 0 {
		P = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	P = r
	goto e
a:
	cc = m.G1
	Fn3186(m, cc+14232, j, cc+2222)
	a = m.M
	p = h
	q = i
	r = 0
	goto c
i:
	cb = 0
	h = cb
	i = cb
	j = 190
	goto a
j:
	ay = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[35])))
	af = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[37])))
	cA = *(*int32)(unsafe.Add(a, uint32(af)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cz, af, cA)
	a = m.M
	if D == 0 {
		goto T
	}
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < az {
		l = D
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = az + 1
	l = D
t:
	cE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cF = m.G27
	if cE == cF {
		goto U
	}
	y = 0
	E = l
	aG = b + 116
	aH = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	aI = 0
	t = Fn3185(m, E, aG, aH, aI)
	a = m.M
	if y == aI {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	T = 0
	if t == T {
		bQ = T
		bR = f
		goto v
	}
	cG = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[38])))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aO == 0 {
		goto W
	}
	cI = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, x, aN)
	a = m.M
	n = cI
X:
	if n != 0 {
		goto Y
	}
	u = T
	v = 0
	B = f
	w = t
l:
	bW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if w == 0 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bY {
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bZ
	if bZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if u == 0 {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b0 {
		goto n
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	if b1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	b2 = 190
	b3 = 0
	if v != 0 {
		goto Z
	}
	h = 0
	i = b3
	j = b2
	goto a
aa:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ab
	}
	cw = m.G13
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, aw, cx)
	a = m.M
	if cy == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	ax = Fn3193(m, ae)
	a = m.M
	if ax == 0 {
		goto i
	}
	f = ax
	goto j
ac:
	if s == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
o:
	as = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[35])))
	ae = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[36])))
	cs = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cr, ae, cs)
	a = m.M
	if C == 0 {
		goto aa
	}
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < at {
		f = C
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = at + 1
	f = C
	goto j
r:
	if l2 != 1 {
		goto S
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	x = R
	goto o
s:
	ad = 0
	cm = m.G1
	cn = Fn3269(m, l3, l1+l2<<2, b+112, ad, b+108, l2, ab, cm+14260, ad)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cn < ad {
		goto ac
	}
	if l2 != 0 {
		x = s
		goto o
	}
	if s != 0 {
		x = s
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q + 14260
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q + 122704
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, Q+122245, b+80)
	a = m.M
	goto b
R:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aq + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	goto s
x:
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	h = b7
	i = b9
	j = ca
	goto a
y:
	u = bT
	v = bU
	B = bV
	w = 0
	goto l
z:
	bS = 0
	bT = bS
	bU = bS
	bV = f
	goto y
T:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto af
	}
	cB = m.G13
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aA, cC)
	a = m.M
	if cD == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aB = Fn3193(m, af)
	a = m.M
	if aB == 0 {
		goto z
	}
	l = aB
	goto t
U:
	ag = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto A
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	y = ah
	E = ag
	aG = b + 112
	aH = 2
	goto V
v:
	bT = bQ
	bU = 0
	bV = bR
	goto y
W:
	cJ = m.Env.PyObject_GetAttr(m, x, aN)
	a = m.M
	n = cJ
	goto X
Y:
	cK = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[39])))
	cL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if aQ == 0 {
		goto ai
	}
	cM = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, n, aP)
	a = m.M
	z = cM
aj:
	if z == 0 {
		u = T
		v = n
		B = f
		w = t
		goto l
	}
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
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cP = m.G27
	if cO == cP {
		goto ak
	}
	A = 0
	aX = b + 116
	F = f
	aY = -2147483646
al:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	aZ = 0
	e = Fn3185(m, F, aX, aY, aZ)
	a = m.M
	if A == aZ {
		goto p
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto p
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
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
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	if e == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cQ = m.G29
	if a8 == cQ {
		goto am
	}
	cR = m.G28
	if a8 != cR {
		goto an
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a9 != 2 {
		G = a9
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bb {
		bc = ba
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bb + 1
	cS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = cS
ao:
	ak = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bd <= 1073741823 {
		am = ak
		bk = U
		bl = bd
		goto G
	}
	H = ak
	I = U
H:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		d = H
		c = I
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn == 0 {
		bu = H
		bv = e
		bw = I
		goto I
	}
	d = H
	c = I
f:
	c3 = m.G22
	if c == c3 {
		goto J
	}
	c4 = m.G21
	if c == c4 {
		goto J
	}
	c5 = m.G5
	if c != c5 {
		goto ap
	}
J:
	c6 = m.G22
	by = base.B2i32(c == c6)
aq:
	if by == 0 {
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = m.G28
	if c7 != c8 {
		goto ar
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bz <= W {
		goto K
	}
	if W <= bz>>1 {
		goto K
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
as:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W + 1
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c9+W<<2))) = c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[40])))
	k = Fn3185(m, de, b+116, -2147483647, bD)
	a = m.M
	if k != 0 {
		goto at
	}
	h = d
	i = c
	j = 193
	goto a
ai:
	cN = m.Env.PyObject_GetAttr(m, n, aP)
	a = m.M
	z = cN
	goto aj
ak:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aT {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT + 1
au:
	aU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aU {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aU + 1
av:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto L
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	A = aj
	aX = b + 112
	F = ai
	aY = 3
	goto al
M:
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	di = Fn3272(m)
	a = m.M
	if di != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK
	bN = m.G1
	if o != 0 {
		goto ax
	}
	bO = 27185
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bN + bO
	dj = m.G17
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, bN+52540, b+32)
	a = m.M
aw:
	bP = 0
	if o != 0 {
		bQ = bP
		bR = o
		goto v
	}
	h = bP
	i = 0
	j = 190
	goto a
O:
	if 1073741823 < ao {
		p = d
		q = c
		r = Y
		goto c
	}
	bJ = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		p = d
		q = c
		r = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = d
	q = c
	r = Y
	goto c
az:
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = bG
	ao = dh
	goto O
q:
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		h = K
		i = N
		j = O
		goto a
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI == 0 {
		b7 = K
		b8 = L
		b9 = N
		ca = O
		goto x
	}
	h = K
	i = N
	j = O
	goto a
I:
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	d = bu
	c = bw
	goto f
aA:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto P
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(c0)+112))
	o = m.T0[an].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if o != 0 {
		goto aB
	}
	bK = 0
	goto M
Q:
	bo = 0
	K = bo
	L = e
	N = bo
	O = 190
	goto q
an:
	g = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if g != 0 {
		goto aA
	}
	goto Q
G:
	*(*int32)(unsafe.Add(a, uint32(am))) = bl + 1
	H = am
	I = bk
	goto H
aC:
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bi {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bi + 1
aD:
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741824 <= bj {
		H = al
		I = V
		goto H
	}
	am = al
	bk = V
	bl = bj
	goto G
F:
	if G < 3 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cT = m.G1
	cU = m.G17
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, cT+122329, b)
	a = m.M
	goto Q
am:
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if be == 2 {
		goto aC
	}
	G = be
	goto F
aE:
	bf = 0
	if G < bf {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	bg = m.G1
	if G != 0 {
		goto aG
	}
	bh = 27185
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bg + bh
	cX = m.G17
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, bg+52540, b+16)
	a = m.M
aF:
	K = 0
	L = e
	N = bf
	O = 190
	goto q
aG:
	bh = 122704
	goto aH
aB:
	J = m.T0[an].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if J == 0 {
		bK = 1
		goto M
	}
	br = 0
	c1 = m.T0[an].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	c2 = Fn3270(m, c1)
	a = m.M
	if c2 < br {
		u = J
		v = br
		B = o
		w = g
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		d = J
		c = o
		goto f
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		d = J
		c = o
		goto f
	}
	bu = J
	bv = g
	bw = o
	goto I
ap:
	bx = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bx {
		by = bx
		goto aq
	}
	h = d
	i = c
	j = 191
	goto a
ar:
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	X = m.Env.PyObject_VectorcallMethod(m, dc, b+112, int32(-2147483646), int32(0))
	a = m.M
	if X != 0 {
		goto aI
	}
	h = d
	i = c
	j = 192
	goto a
K:
	da = m.Env.PyList_Append(m, d, c)
	a = m.M
	if 0 <= da {
		goto d
	}
	h = d
	i = c
	j = 192
	goto a
aI:
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bB {
		goto d
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bC
	if bC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto d
at:
	df = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dg = m.G29
	if df != dg {
		goto aJ
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	if bE <= 1073741823 {
		goto aK
	}
	p = d
	q = c
	r = k
	goto c
aJ:
	bG = m.Env.PySequence_Tuple(m, k)
	a = m.M
	if bG != 0 {
		goto az
	}
	K = d
	L = k
	N = c
	O = 193
	goto q
aK:
	bF = bE + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	Y = k
	ao = bF
	goto O
ax:
	bO = 122704
	goto ay
Z:
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b4 {
		h = 0
		i = b3
		j = b2
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b5
	b6 = 190
	Z = 0
	if b5 != 0 {
		h = Z
		i = Z
		j = b6
		goto a
	}
	b7 = Z
	b8 = v
	b9 = Z
	ca = b6
	goto x
}
func Fn3544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cd, b, aE, ce, Y, aF, aj, aG, ak, aH, cf, cg, al, aI, am, aJ int32
	var Z, ch, ci, cj, ck, cl, aK, an, ao, aL, cm, aM, aN, ap, l, n int32
	var cn, co, cp, cq, aO, cr, aP, aa, aq, cs, aQ, ct, cu, d, cv, cw int32
	var cx, cy, aR, aS, aT, aU, aV, cz, cA, aW, cB, aX, cC, ar, cD, D int32
	var aY, aZ, cE, cF, cG, a0, cH, as, cI, E, a1, a2, cJ, cK, cL, a3 int32
	var a4, cM, at, cN, F, a5, a6, cO, cP, cQ, a7, f, k, cR, a8, cS int32
	var cT, cU, cV, o, a9, ba, p, bb, bc, bd, be, cW, cX, ab, bf, bg int32
	var bh, g, bi, cY, au, cZ, G, bj, bk, c0, c1, c2, bl, h, c3, c4 int32
	var av, aw, bm, bn, bo, bp, bq, H, q, br, c5, c6, r, bs, bt, bu int32
	var bv, bw, ac, bx, by, bz, bA, i, bB, c7, ax, c8, I, bC, bD, c9 int32
	var da, db, bE, j, dc, dd, ay, az, bF, bG, bH, bI, bJ, J, s, bK int32
	var de, df, t, bL, bM, bN, bO, bP, bQ, ad, bR, bS, bT, bU, aA, aB int32
	var u, v, w, aC, bV, bW, K, L, N, aD, x, y, z, A, bX, bY int32
	var O, P, Q, R, S, T, bZ, b0, U, V, B, C, b1, b2, c, b3 int32
	var e, ae, b4, b5, af, b6, b7, W, ag, dg, dh, di, ah, b8, b9, ai int32
	var ca, cb, cc, X int32
	var dj int64
	_, _, _ = cj, cU, di
	cd = m.G0
	b = cd - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aE = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ce
	dj = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dj
	if l3 == 0 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto d
	}
	if Y == 0 {
		goto v
	}
	aF = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto w
	case 2:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z + 11551
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z + 27185
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, Z+122245, b+16)
	a = m.M
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ca {
		goto n
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cb
	if cb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	cc = m.G1
	Fn3370(m, cc+11423, 553, cc+3301)
	a = m.M
	X = 0
f:
	m.G0 = b + 96
	return X
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah == 0 {
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b8 {
		goto e
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b9
	if b9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag + 11551
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag + 27185
	dg = m.G10
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, ag+122245, b+48)
	a = m.M
	goto d
U:
	W = l + 2
	goto c
V:
	W = l + 3
	goto c
g:
	cr = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[44])))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cs = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aQ == 0 {
		goto W
	}
	ct = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, aq, aP)
	a = m.M
	d = ct
X:
	if d != 0 {
		goto Y
	}
	c = 554
a:
	b3 = m.G1
	Fn3370(m, b3+11423, c, b3+3301)
	a = m.M
	e = 0
b:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		X = e
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b6 {
		X = e
		goto f
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b7
	if b7 != 0 {
		X = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	X = e
	goto f
x:
	aK = (2 - l2) & 3
	if aK == 0 {
		ap = l2
		goto Z
	}
	an = l2
	ao = b + 72 + l2<<2
	aL = aK
aa:
	cm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cm == 0 {
		W = an
		goto c
	}
	aM = an + 1
	aN = aL + -1
	if aN != 0 {
		an = aM
		ao = ao + 4
		aL = aN
		goto aa
	}
	ap = aM
Z:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = ap
	n = b + 72 + ap<<2
ab:
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if cn == 0 {
		W = l
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if co != 0 {
		goto ac
	}
	W = l + 1
	goto c
R:
	ck = m.G1
	cl = Fn3462(m, l3, aF, b+80, b+72, l2, Y, ck+11551)
	a = m.M
	if cl < 0 {
		goto d
	}
	goto x
v:
	if l2 != 2 {
		goto T
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aI {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aI + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aJ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aJ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	goto g
w:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aH + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	cf = m.G1
	cg = Fn3462(m, l3, aF, b+80, b+72, l2, Y, cf+11551)
	a = m.M
	if cg < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto x
S:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aG {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	goto w
ac:
	cp = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if cp == 0 {
		goto U
	}
	cq = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if cq == 0 {
		goto V
	}
	aO = l + 4
	if aO != 2 {
		l = aO
		n = n + 16
		goto ab
	}
	goto g
W:
	cu = m.Env.PyObject_GetAttr(m, aq, aP)
	a = m.M
	d = cu
	goto X
Y:
	cv = m.G22
	if d == cv {
		goto y
	}
	cw = m.G21
	if d == cw {
		goto y
	}
	cx = m.G5
	if d != cx {
		goto ah
	}
y:
	cy = m.G22
	aT = base.B2i32(d == cy)
ai:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if aT == 0 {
		goto aj
	}
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[45])))
	aW = Fn3487(m, aa, cA)
	a = m.M
	if 0 <= aW {
		goto ak
	}
	c = 555
	goto a
h:
	b1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b1 {
		c = C
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b2
	if b2 != 0 {
		c = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = C
	goto a
i:
	if U == 0 {
		c = V
		goto a
	}
	B = U
	C = V
	goto h
p:
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bZ {
		U = S
		V = T
		goto i
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b0
	if b0 != 0 {
		U = S
		V = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	U = S
	V = T
	goto i
j:
	if O == 0 {
		U = P
		V = Q
		goto i
	}
	R = O
	S = P
	T = Q
	goto p
k:
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bX {
		O = y
		P = z
		Q = A
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bY
	if bY != 0 {
		O = y
		P = z
		Q = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	O = y
	P = z
	Q = A
	goto j
l:
	aD = 0
	if K == aD {
		O = L
		P = aD
		Q = N
		goto j
	}
	x = K
	y = L
	z = aD
	A = N
	goto k
m:
	aC = 0
	bV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bV {
		K = u
		L = aC
		N = w
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bW
	if bW != 0 {
		K = u
		L = aC
		N = w
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	K = u
	L = aC
	N = w
	goto l
ah:
	aR = 0
	aS = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aR <= aS {
		aT = aS
		goto ai
	}
	u = aR
	v = d
	w = 554
	goto m
A:
	u = 0
	v = i
	w = 556
	goto m
q:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	e = aB
	goto b
r:
	bB = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[46])))
	ax = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[47])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, c7, ax, c8)
	a = m.M
	if I == 0 {
		goto al
	}
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		j = I
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bC + 1
	j = I
B:
	dc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dd = m.G27
	if dc == dd {
		goto am
	}
	bJ = b + 84
	J = j
	s = 0
	bK = -2147483646
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = df
	t = Fn3379(m, J, bJ, bK)
	a = m.M
	if s == 0 {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto s
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		goto C
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bO
	if bO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	bP = 556
	if t != 0 {
		goto ao
	}
	u = 0
	v = i
	w = bP
	goto m
t:
	bi = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[46])))
	au = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[47])))
	cZ = *(*int32)(unsafe.Add(a, uint32(au)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cY, au, cZ)
	a = m.M
	if G == 0 {
		goto ap
	}
	bj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bj {
		h = G
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bj + 1
	h = G
D:
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c4 = m.G27
	if c3 == c4 {
		goto aq
	}
	bq = b + 84
	H = h
	q = 0
	br = -2147483646
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c6
	r = Fn3379(m, H, bq, br)
	a = m.M
	if q == 0 {
		goto u
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	if r != 0 {
		goto as
	}
	B = g
	C = 558
	goto h
aj:
	a4 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[46])))
	at = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[50])))
	cN = *(*int32)(unsafe.Add(a, uint32(at)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cM, at, cN)
	a = m.M
	if F == 0 {
		goto at
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		f = F
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a5 + 1
	f = F
F:
	k = m.Env.PyObject_Repr(m, aa)
	a = m.M
	if k != 0 {
		goto au
	}
	R = f
	S = 0
	T = 560
	goto p
ak:
	cB = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[46])))
	if aW == 0 {
		goto av
	}
	cC = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[51])))
	cD = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, aX, ar, cD)
	a = m.M
	if D == 0 {
		goto aw
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aY {
		i = D
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aY + 1
	i = D
	goto r
av:
	cH = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[52])))
	cI = *(*int32)(unsafe.Add(a, uint32(as)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, aX, as, cI)
	a = m.M
	if E == 0 {
		goto ax
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		g = E
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a1 + 1
	g = E
	goto t
aw:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto G
	}
	cE = m.G13
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aZ, cF)
	a = m.M
	if cG != 0 {
		goto ay
	}
	c = 556
	goto a
G:
	a0 = Fn3383(m, ar)
	a = m.M
	if a0 != 0 {
		i = a0
		goto r
	}
	c = 556
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ax:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto H
	}
	cJ = m.G13
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, a2, cK)
	a = m.M
	if cL != 0 {
		goto az
	}
	c = 558
	goto a
H:
	a3 = Fn3383(m, as)
	a = m.M
	if a3 != 0 {
		g = a3
		goto t
	}
	c = 558
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
at:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto I
	}
	cO = m.G13
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_GivenExceptionMatches(m, a6, cP)
	a = m.M
	if cQ != 0 {
		goto aA
	}
	c = 560
	goto a
I:
	a7 = Fn3383(m, at)
	a = m.M
	if a7 != 0 {
		f = a7
		goto F
	}
	c = 560
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
au:
	cR = m.G5
	if k == cR {
		a8 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = a8 + 65843
		cS = m.G4
		cT = *(*int32)(unsafe.Add(a, uint32(cS)))
		cU = m.Env.PyErr_Format(m, cT, a8+122409, b)
		a = m.M
		cV = m.G5
		x = cV
		y = f
		z = 0
		A = 560
		goto k
	}
	o = m.Env.PyUnicode_AsASCIIString(m, k)
	a = m.M
	if o == 0 {
		K = k
		L = f
		N = 560
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	p = m.Env.PyNumber_Add(m, f, o)
	a = m.M
	if p == 0 {
		R = f
		S = o
		T = 560
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto K
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bd {
		goto L
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	if be != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[53])))
	ab = m.Env.PyNumber_Add(m, p, cX)
	a = m.M
	if ab == 0 {
		bf = 0
		x = p
		y = bf
		z = bf
		A = 560
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		e = ab
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bh
	if bh != 0 {
		e = ab
		goto b
	}
	aA = p
	aB = ab
	goto q
ap:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto M
	}
	c0 = m.G13
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, bk, c1)
	a = m.M
	if c2 != 0 {
		goto aB
	}
	B = g
	C = 558
	goto h
M:
	bl = Fn3383(m, au)
	a = m.M
	if bl != 0 {
		h = bl
		goto D
	}
	B = g
	C = 558
	goto h
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aq:
	av = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bm {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bm + 1
aC:
	bn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bn {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bn + 1
aD:
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bo {
		goto N
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	if bp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	bq = b + 80
	H = av
	q = aw
	br = 3
	goto ar
as:
	bw = 0
	ac = Fn3481(m, g, r, bw)
	a = m.M
	if ac == 0 {
		x = r
		y = bw
		z = g
		A = 558
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		goto O
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	if by != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	bz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bz {
		e = ac
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bA
	if bA == 0 {
		aA = r
		aB = ac
		goto q
	}
	e = ac
	goto b
al:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto aE
	}
	c9 = m.G13
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, bD, da)
	a = m.M
	if db == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bE = Fn3383(m, ax)
	a = m.M
	if bE == 0 {
		goto A
	}
	j = bE
	goto B
am:
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bF {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bF + 1
aF:
	bG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bG {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bG + 1
aG:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto P
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	bJ = b + 80
	J = ay
	s = az
	bK = 3
	goto an
ao:
	bQ = 0
	ad = Fn3481(m, i, t, bQ)
	a = m.M
	if ad == bQ {
		u = t
		v = i
		w = bP
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bT {
		e = ad
		goto b
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bU
	if bU != 0 {
		e = ad
		goto b
	}
	aA = t
	aB = ad
	goto q
}
func Fn3615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b0, b, b1, aa, ab, ao, b2, b3, n, L, b4, b5, b6, N, ap int32
	var c, aq, ar, b7, b8, o, as, at, au, O, b9, ca, cb, av, aw, ax int32
	var ay, az, cc, cd, ce, cf, cg, ch, ci, d, aA, aB, aC, aD, aE, P int32
	var p, r, aF, aG, aH, aI, aJ, ac, s, cj, ck, aK, aL, aM, aN, aO int32
	var aP, cl, cm, cn, co, cp, cq, cr, h, aQ, aR, aS, aT, cs, ad, ct int32
	var y, aU, aV, cu, cv, cw, aW, aX, cx, ae, cy, z, aY, aZ, cz, cA int32
	var cB, a0, i, cC, cD, af, ag, a1, a2, a3, a4, t, A, a5, a6, cE int32
	var cF, B, a7, a8, a9, ba, Q, ah, bb, bc, j, cG, bd, cH, be, cI int32
	var cJ, k, bf, bg, bh, cK, cL, ai, aj, bi, bj, bk, bl, C, u, bm int32
	var bn, v, bo, bp, bq, br, bs, D, bt, bu, cM, cN, g, bv, bw, bx int32
	var by, cO, cP, bz, R, bA, cQ, bB, cR, cS, cT, ak, S, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, e, f, bL, E, w, F, G, bM, bN, T int32
	var H, U, V, bO, bP, q, x, W, X, bQ, bR, bS, bT, Y, al, bU int32
	var am, I, J, bV, bW, l, Z, bX, bY, bZ, K int32
	var cU int64
	_, _, _, _ = b6, cb, cg, cp
	an = 0
	b0 = m.G0
	b = b0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	b1 = m.G1
	cU = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cU
	if l3 == an {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 54856
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 122704
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, O+122245, b+32)
	a = m.M
b:
	bZ = m.G1
	Fn3370(m, bZ+54838, 1464, bZ+3301)
	a = m.M
	K = 0
d:
	m.G0 = b + 96
	return K
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Z == 0 {
		K = l
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bX {
		K = l
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bY
	if bY != 0 {
		K = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	K = l
	goto d
S:
	ax = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+56))
	if ay == 0 {
		goto T
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if az != 0 {
		goto U
	}
T:
	cc = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cc
	cd = m.G1
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, cd+64768, b)
	a = m.M
V:
	aA = 0
	E = aA
	w = o
	F = aA
	G = 1465
f:
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bM {
		goto p
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bN
	if bN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if F == 0 {
		Y = E
		al = G
		goto q
	}
	T = E
	H = F
	U = 0
	V = G
r:
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bO {
		goto s
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bP
	if bP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	if U == 0 {
		Y = T
		al = V
		goto q
	}
	q = 0
	x = U
	W = T
	X = V
g:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto t
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if q == 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	Y = W
	al = X
q:
	bU = m.G1
	Fn3370(m, bU+54838, al, bU+3301)
	a = m.M
	am = 0
	if Y == am {
		l = am
		goto c
	}
	I = Y
	J = am
u:
	bV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bV {
		l = J
		goto c
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bW
	if bW != 0 {
		l = J
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	l = J
	goto c
W:
	if n == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
i:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
X:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	o = m.Env.PyObject_VectorcallMethod(m, b8, b+88, int32(-2147483647), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if o != 0 {
		goto S
	}
	au = m.G1
	Fn3370(m, au+54838, 1465, au+3301)
	a = m.M
	l = 0
	goto c
n:
	if l2 != 1 {
		goto R
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ap + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	c = N
	goto i
o:
	b2 = m.G1
	b3 = Fn3462(m, l3, l1+l2<<2, b+88, b+84, l2, aa, b2+54856)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b3 < 0 {
		goto W
	}
	if l2 != 0 {
		c = n
		goto i
	}
	if n != 0 {
		c = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L + 54856
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L + 122704
	b4 = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, L+122245, b+64)
	a = m.M
	goto b
Q:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	goto o
aa:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	aD = 1467
	aE = m.Env.PyObject_Size(m, d)
	a = m.M
	if aE == -1 {
		e = d
		f = aD
		goto a
	}
	if aE < 2 {
		goto j
	}
	P = 0
	p = Fn3380(m, d, P, P)
	a = m.M
	if p == P {
		e = d
		f = aD
		goto a
	}
	r = Fn3380(m, d, -1, 1)
	a = m.M
	if r != 0 {
		goto ab
	}
	T = d
	H = p
	U = P
	V = 1467
	goto r
U:
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[56])))
	d = m.T0[az].(func(*base.Module, int32, int32) int32)(m, o, ci)
	a = m.M
	if d != 0 {
		goto aa
	}
	goto V
a:
	bL = m.G1
	Fn3370(m, bL+54838, f, bL+3301)
	a = m.M
	I = e
	J = 0
	goto u
x:
	e = d
	f = 1468
	goto a
k:
	cG = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[57])))
	cH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if be == 0 {
		goto ac
	}
	cI = m.T0[be].(func(*base.Module, int32, int32) int32)(m, j, bd)
	a = m.M
	k = cI
ad:
	bf = 1471
	if k == 0 {
		q = j
		x = c
		W = h
		X = bf
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto y
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cL = m.G27
	if cK == cL {
		goto ae
	}
	C = k
	u = 0
	bm = b + 92
	bn = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	v = Fn3379(m, C, bm, bn)
	a = m.M
	if u == 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	if v != 0 {
		goto ag
	}
	q = 0
	x = c
	W = h
	X = bf
	goto g
A:
	q = 0
	x = c
	W = h
	X = 1471
	goto g
j:
	aX = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[46])))
	ae = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[58])))
	cy = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cx, ae, cy)
	a = m.M
	if z == 0 {
		goto ah
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		i = z
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aY + 1
	i = z
B:
	cC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cD = m.G27
	if cC == cD {
		goto ai
	}
	t = 0
	A = i
	a5 = b + 92
	a6 = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cF
	B = Fn3379(m, A, a5, a6)
	a = m.M
	if t == 0 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	Q = 1470
	if B == 0 {
		e = d
		f = Q
		goto a
	}
	ah = 0
	Fn3418(m, B, ah, ah, ah)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		e = d
		f = Q
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		e = d
		f = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	e = d
	f = Q
	goto a
ab:
	aF = Fn3522(m, p, r)
	a = m.M
	if !(0 <= aF) {
		E = d
		w = r
		F = p
		G = 1467
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto D
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto E
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if aF == 0 {
		goto j
	}
	ac = 0
	s = Fn3380(m, d, ac, ac)
	a = m.M
	if s == 0 {
		e = d
		f = 1467
		goto a
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[60])))
	aK = m.Env.PySequence_Contains(m, ck, s)
	a = m.M
	if !(0 <= aK) {
		E = d
		w = s
		F = ac
		G = 1467
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto F
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	if aK != 1 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+56))
	if aO == 0 {
		goto ak
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if aP != 0 {
		goto al
	}
ak:
	cl = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cl
	cm = m.G1
	cn = m.G10
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, cm+64768, b+16)
	a = m.M
	goto x
al:
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[61])))
	h = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, d, cr)
	a = m.M
	if h == 0 {
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto G
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
am:
	aT = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[46])))
	ad = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[62])))
	ct = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cs, ad, ct)
	a = m.M
	if y == 0 {
		goto an
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		j = y
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aU + 1
	j = y
	goto k
an:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto ao
	}
	cu = m.G13
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, aV, cv)
	a = m.M
	if cw == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aW = Fn3383(m, ad)
	a = m.M
	if aW != 0 {
		j = aW
		goto k
	}
	goto A
ah:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto H
	}
	cz = m.G13
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aZ, cA)
	a = m.M
	if cB != 0 {
		goto ap
	}
	e = d
	f = 1470
	goto a
H:
	a0 = Fn3383(m, ae)
	a = m.M
	if a0 != 0 {
		i = a0
		goto B
	}
	e = d
	f = 1470
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
ai:
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a1 + 1
aq:
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a2 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a2 + 1
ar:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto I
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	t = ag
	A = af
	a5 = b + 88
	a6 = 2
	goto aj
ac:
	cJ = m.Env.PyObject_GetAttr(m, j, bd)
	a = m.M
	k = cJ
	goto ad
ae:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bi {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bi + 1
as:
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bj {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bj + 1
at:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto J
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	C = ai
	u = aj
	bm = b + 88
	bn = 2
	goto af
ag:
	bs = 0
	D = Fn3380(m, v, bs, bs)
	a = m.M
	if D == 0 {
		T = h
		H = v
		U = c
		V = 1471
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	g = m.Env.PyObject_VectorcallMethod(m, cN, b+88, int32(-2147483646), int32(0))
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto L
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	bx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bx {
		goto M
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = by
	if by != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	if g == 0 {
		e = h
		f = 1471
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = m.G28
	if cO != cP {
		goto au
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bz <= R {
		goto N
	}
	if R <= bz>>1 {
		goto N
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bA + 1
av:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cQ+R<<2))) = g
e:
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		goto O
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	bG = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < bH {
		bJ = bG
		goto aw
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = bH + 1
	bJ = bI
aw:
	I = h
	J = bJ
	goto u
P:
	E = h
	w = g
	F = bK
	G = 1471
	goto f
au:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	ak = 0
	S = m.Env.PyObject_VectorcallMethod(m, cT, b+88, int32(-2147483646), ak)
	a = m.M
	if S == ak {
		bK = ak
		goto P
	}
	bC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bC {
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bD
	if bD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
N:
	bB = 0
	cR = m.Env.PyList_Append(m, c, g)
	a = m.M
	if bB <= cR {
		goto e
	}
	bK = bB
	goto P
}
func Fn3617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, bY, b, bZ, V, W, an, b0, b1, q, L, b2, b3, b4, N, ao int32
	var c, ap, b5, X, b6, A, aq, O, b7, b8, b9, ar, as, at, ca, cb int32
	var cc, au, i, av, aw, cd, ce, ax, B, ay, az, cf, cg, Y, Z, aA int32
	var aB, aC, aD, C, aE, v, aF, ch, ci, d, aG, aH, aI, aJ, aK, aL int32
	var aM, cj, ck, aN, cl, aa, aO, aP, ab, cm, cn, co, cp, aQ, aR, aS int32
	var aT, cq, cr, cs, ac, aU, ad, aV, D, aW, aX, g, aY, aZ, ct, a0 int32
	var E, cu, cv, P, ae, a1, a2, a3, a4, a5, a6, a7, a8, cw, a9, cx int32
	var cy, cz, ba, bb, e, bc, cA, af, cB, F, bd, be, cC, cD, cE, bf int32
	var r, bg, bh, bi, G, cF, cG, f, Q, cH, cI, j, cJ, ag, cK, bj int32
	var cL, cM, cN, cO, w, R, bk, cP, cQ, ah, ai, bl, bm, bn, bo, H int32
	var bp, aj, bq, I, br, bs, bt, bu, ak, bv, bw, bx, cR, cS, h, by int32
	var bz, cT, cU, bA, S, bB, cV, cW, cX, cY, T, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, s, t, u, bK, bL, l, bM, n, o, p, bN, bO, bP int32
	var bQ, bR, x, J, bS, al, y, z, bT, bU, k, U, bV, bW, bX, K int32
	var cZ int64
	_, _, _, _, _ = b4, b9, cp, cs, cz
	am = 0
	bY = m.G0
	b = bY - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	bZ = m.G1
	cZ = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cZ
	if l3 == am {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto b
	}
	if V == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O + 22808
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O + 122704
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, O+122245, b+48)
	a = m.M
b:
	bX = m.G1
	Fn3370(m, bX+22790, 1483, bX+3301)
	a = m.M
	K = 0
i:
	m.G0 = b + 128
	return K
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U == 0 {
		K = k
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bV {
		K = k
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bW
	if bW != 0 {
		K = k
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	K = k
	goto i
j:
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bT {
		k = z
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bU
	if bU != 0 {
		k = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	k = z
	goto c
e:
	bS = m.G1
	Fn3370(m, bS+22790, J, bS+3301)
	a = m.M
	al = 0
	if x == al {
		k = al
		goto c
	}
	y = x
	z = al
	goto j
q:
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	x = bP
	J = bR
	goto e
d:
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bN {
		x = n
		J = p
		goto e
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bO
	if bO != 0 {
		x = n
		J = p
		goto e
	}
	bP = n
	bQ = o
	bR = p
	goto q
a:
	bM = m.G1
	Fn3370(m, bM+22790, l, bM+3301)
	a = m.M
	y = e
	z = 0
	goto j
f:
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bK {
		x = s
		J = u
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bL
	if bL != 0 {
		x = s
		J = u
		goto e
	}
	bP = s
	bQ = t
	bR = u
	goto q
g:
	bc = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[46])))
	af = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[68])))
	cB = *(*int32)(unsafe.Add(a, uint32(af)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cA, af, cB)
	a = m.M
	if F == 0 {
		goto R
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		r = F
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bd + 1
	r = F
r:
	bg = Fn3590(m, e, r)
	a = m.M
	if 0 <= bg {
		goto S
	}
	n = e
	o = r
	p = 1485
	goto d
T:
	bb = m.G1
	Fn3370(m, bb+22790, 1484, bb+3301)
	a = m.M
	k = 0
	goto c
h:
	ba = m.G1
	Fn3370(m, ba+22790, 1484, ba+3301)
	a = m.M
	k = 0
	goto c
l:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
U:
	aw = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	ax = 0
	B = m.Env.PyObject_VectorcallMethod(m, ce, b+112, int32(-2147483646), ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if B == 0 {
		P = i
		ae = ax
		goto t
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cg = m.G27
	if cf == cg {
		goto V
	}
	C = i
	aE = b + 116
	v = 0
	aF = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ci
	d = Fn3379(m, C, aE, aF)
	a = m.M
	if v == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if d == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cj = m.G29
	if aM == cj {
		goto X
	}
	ck = m.G28
	if aM != ck {
		goto Y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aN != 1 {
		ab = aN
		goto w
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(cl)))
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aO <= 1073741823 {
		ad = aa
		aV = aO
		goto x
	}
	D = aa
y:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		e = D
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX == 0 {
		a5 = D
		a6 = d
		goto z
	}
	e = D
	goto g
Z:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto aa
	}
	ca = m.G13
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, at, cb)
	a = m.M
	if cc == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	au = Fn3383(m, X)
	a = m.M
	if au == 0 {
		goto h
	}
	i = au
	goto l
ab:
	if q == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
n:
	ap = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[46])))
	X = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[65])))
	b6 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b5, X, b6)
	a = m.M
	if A == 0 {
		goto Z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		i = A
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aq + 1
	i = A
	goto l
o:
	if l2 != 1 {
		goto Q
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	c = N
	goto n
p:
	b0 = m.G1
	b1 = Fn3462(m, l3, l1+l2<<2, b+112, b+108, l2, V, b0+22808)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b1 < 0 {
		goto ab
	}
	if l2 != 0 {
		c = q
		goto n
	}
	if q != 0 {
		c = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L + 22808
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L + 122704
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, L+122245, b+80)
	a = m.M
	goto b
P:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	goto p
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto A
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	cw = Fn3511(m)
	a = m.M
	if cw != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9 + 27185
	cx = m.G17
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, a9+52540, b+32)
	a = m.M
	goto h
z:
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	e = a5
	goto g
af:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		e = E
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		e = E
		goto g
	}
	a5 = E
	a6 = g
	goto z
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
B:
	if ae == 0 {
		goto T
	}
	s = 0
	t = ae
	u = 1484
	goto f
V:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aB + 1
ah:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto C
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	C = Y
	aE = b + 112
	v = Z
	aF = 3
	goto W
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	ct = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ct)+112))
	E = m.T0[a0].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if E == 0 {
		goto ae
	}
	cu = m.T0[a0].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	cv = Fn3516(m, cu, 1)
	a = m.M
	if 0 <= cv {
		goto af
	}
	P = E
	ae = g
	goto t
E:
	n = 0
	o = d
	p = 1484
	goto d
Y:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto ai
	}
	goto E
x:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV + 1
	D = ad
	goto y
aj:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741824 <= aU {
		D = ac
		goto y
	}
	ad = ac
	aV = aU
	goto x
w:
	if ab < 2 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	cm = m.G1
	cn = m.G17
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, cm+122329, b)
	a = m.M
	goto E
X:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aP == 1 {
		goto aj
	}
	ab = aP
	goto w
ak:
	aQ = 0
	aR = 1484
	if ab < aQ {
		n = aQ
		o = d
		p = aR
		goto d
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT + 27185
	cq = m.G17
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, aT+52540, b+16)
	a = m.M
	n = aS
	o = d
	p = aR
	goto d
R:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto F
	}
	cC = m.G13
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, be, cD)
	a = m.M
	if cE != 0 {
		goto al
	}
	l = 1485
	goto a
F:
	bf = Fn3383(m, af)
	a = m.M
	if bf != 0 {
		r = bf
		goto r
	}
	l = 1485
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
S:
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	if bg == 0 {
		goto am
	}
	G = 1486
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[58])))
	f = Fn3367(m, cG)
	a = m.M
	if f == 0 {
		l = G
		goto a
	}
	Q = 1487
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[68])))
	j = Fn3367(m, cI)
	a = m.M
	if j == 0 {
		s = e
		t = f
		u = Q
		goto f
	}
	cJ = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[69])))
	cK = m.G5
	if ag == cK {
		goto an
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(bj)+84))
	cM = m.G26
	if bj == cM {
		goto H
	}
	if cL&268435456 == 0 {
		goto H
	}
an:
	cN = m.Env.PyNumber_Remainder(m, ag, j)
	a = m.M
	w = cN
ao:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if w == 0 {
		goto ap
	}
	if 1073741823 < R {
		goto I
	}
	bk = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	cP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cQ = m.G27
	if cP == cQ {
		goto aq
	}
	H = f
	bp = b + 116
	aj = 0
	bq = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	I = Fn3379(m, H, bp, bq)
	a = m.M
	Fn3355(m, aj)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	if I == 0 {
		l = G
		goto a
	}
	ak = 0
	Fn3418(m, I, ak, ak, ak)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		l = G
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		l = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	l = G
	goto a
ap:
	if 1073741823 < R {
		s = e
		t = f
		u = Q
		goto f
	}
	bJ = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bJ
	if bJ != 0 {
		s = e
		t = f
		u = Q
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = e
	t = f
	u = Q
	goto f
am:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bx + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	h = m.Env.PyObject_VectorcallMethod(m, cS, b+112, int32(-2147483646), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if h != 0 {
		goto at
	}
	l = 1488
	goto a
H:
	cO = m.Env.PyUnicode_Format(m, ag, j)
	a = m.M
	w = cO
	goto ao
aq:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bl {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bl + 1
au:
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bm {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bm + 1
av:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto M
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	H = ah
	bp = b + 112
	aj = ai
	bq = 2
	goto ar
at:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = m.G28
	if cT != cU {
		goto aw
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bA <= S {
		goto N
	}
	if S <= bA>>1 {
		goto N
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bB + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S + 1
	cV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cV+S<<2))) = h
k:
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		goto O
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bF
	if bF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	bG = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < bH {
		y = e
		z = bG
		goto j
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = bH + 1
	y = e
	z = bI
	goto j
aw:
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	T = m.Env.PyObject_VectorcallMethod(m, cY, b+112, int32(-2147483646), int32(0))
	a = m.M
	if T != 0 {
		goto ay
	}
	n = e
	o = h
	p = 1488
	goto d
N:
	cW = m.Env.PyList_Append(m, c, h)
	a = m.M
	if 0 <= cW {
		goto k
	}
	n = e
	o = h
	p = 1488
	goto d
ay:
	bC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto k
}
func Fn3621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, bY, b, bZ, V, W, an, b0, b1, q, L, b2, b3, b4, N, ao int32
	var c, ap, b5, X, b6, A, aq, O, b7, b8, b9, ar, as, at, ca, cb int32
	var cc, au, i, av, aw, cd, ce, ax, B, ay, az, cf, cg, Y, Z, aA int32
	var aB, aC, aD, C, aE, v, aF, ch, ci, d, aG, aH, aI, aJ, aK, aL int32
	var aM, cj, ck, aN, cl, aa, aO, aP, ab, cm, cn, co, cp, aQ, aR, aS int32
	var aT, cq, cr, cs, ac, aU, ad, aV, D, aW, aX, g, aY, aZ, ct, a0 int32
	var E, cu, cv, P, ae, a1, a2, a3, a4, a5, a6, a7, a8, cw, a9, cx int32
	var cy, cz, ba, bb, e, bc, cA, af, cB, F, bd, be, cC, cD, cE, bf int32
	var r, bg, bh, bi, G, cF, cG, f, Q, cH, cI, j, cJ, ag, cK, bj int32
	var cL, cM, cN, cO, w, R, bk, cP, cQ, ah, ai, bl, bm, bn, bo, H int32
	var bp, aj, bq, I, br, bs, bt, bu, ak, bv, bw, bx, cR, cS, h, by int32
	var bz, cT, cU, bA, S, bB, cV, cW, cX, cY, T, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, s, t, u, bK, bL, l, bM, n, o, p, bN, bO, bP int32
	var bQ, bR, x, J, bS, al, y, z, bT, bU, k, U, bV, bW, bX, K int32
	var cZ int64
	_, _, _, _, _ = b4, b9, cp, cs, cz
	am = 0
	bY = m.G0
	b = bY - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	bZ = m.G1
	cZ = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cZ
	if l3 == am {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto b
	}
	if V == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O + 108377
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O + 122704
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, O+122245, b+48)
	a = m.M
b:
	bX = m.G1
	Fn3370(m, bX+108359, 1511, bX+3301)
	a = m.M
	K = 0
i:
	m.G0 = b + 128
	return K
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U == 0 {
		K = k
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bV {
		K = k
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bW
	if bW != 0 {
		K = k
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	K = k
	goto i
j:
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bT {
		k = z
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bU
	if bU != 0 {
		k = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	k = z
	goto c
e:
	bS = m.G1
	Fn3370(m, bS+108359, J, bS+3301)
	a = m.M
	al = 0
	if x == al {
		k = al
		goto c
	}
	y = x
	z = al
	goto j
q:
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	x = bP
	J = bR
	goto e
d:
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bN {
		x = n
		J = p
		goto e
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bO
	if bO != 0 {
		x = n
		J = p
		goto e
	}
	bP = n
	bQ = o
	bR = p
	goto q
a:
	bM = m.G1
	Fn3370(m, bM+108359, l, bM+3301)
	a = m.M
	y = e
	z = 0
	goto j
f:
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bK {
		x = s
		J = u
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bL
	if bL != 0 {
		x = s
		J = u
		goto e
	}
	bP = s
	bQ = t
	bR = u
	goto q
g:
	bc = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[46])))
	af = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[68])))
	cB = *(*int32)(unsafe.Add(a, uint32(af)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cA, af, cB)
	a = m.M
	if F == 0 {
		goto R
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		r = F
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bd + 1
	r = F
r:
	bg = Fn3590(m, e, r)
	a = m.M
	if 0 <= bg {
		goto S
	}
	n = e
	o = r
	p = 1513
	goto d
T:
	bb = m.G1
	Fn3370(m, bb+108359, 1512, bb+3301)
	a = m.M
	k = 0
	goto c
h:
	ba = m.G1
	Fn3370(m, ba+108359, 1512, ba+3301)
	a = m.M
	k = 0
	goto c
l:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
U:
	aw = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	ax = 0
	B = m.Env.PyObject_VectorcallMethod(m, ce, b+112, int32(-2147483646), ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if B == 0 {
		P = i
		ae = ax
		goto t
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cg = m.G27
	if cf == cg {
		goto V
	}
	C = i
	aE = b + 116
	v = 0
	aF = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ci
	d = Fn3379(m, C, aE, aF)
	a = m.M
	if v == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if d == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cj = m.G29
	if aM == cj {
		goto X
	}
	ck = m.G28
	if aM != ck {
		goto Y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aN != 1 {
		ab = aN
		goto w
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(cl)))
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aO <= 1073741823 {
		ad = aa
		aV = aO
		goto x
	}
	D = aa
y:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		e = D
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX == 0 {
		a5 = D
		a6 = d
		goto z
	}
	e = D
	goto g
Z:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto aa
	}
	ca = m.G13
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, at, cb)
	a = m.M
	if cc == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	au = Fn3383(m, X)
	a = m.M
	if au == 0 {
		goto h
	}
	i = au
	goto l
ab:
	if q == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
n:
	ap = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[46])))
	X = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[65])))
	b6 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b5, X, b6)
	a = m.M
	if A == 0 {
		goto Z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		i = A
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aq + 1
	i = A
	goto l
o:
	if l2 != 1 {
		goto Q
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	c = N
	goto n
p:
	b0 = m.G1
	b1 = Fn3462(m, l3, l1+l2<<2, b+112, b+108, l2, V, b0+108377)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b1 < 0 {
		goto ab
	}
	if l2 != 0 {
		c = q
		goto n
	}
	if q != 0 {
		c = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L + 108377
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L + 122704
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, L+122245, b+80)
	a = m.M
	goto b
P:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	goto p
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto A
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	cw = Fn3511(m)
	a = m.M
	if cw != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9 + 27185
	cx = m.G17
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, a9+52540, b+32)
	a = m.M
	goto h
z:
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	e = a5
	goto g
af:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		e = E
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		e = E
		goto g
	}
	a5 = E
	a6 = g
	goto z
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
B:
	if ae == 0 {
		goto T
	}
	s = 0
	t = ae
	u = 1512
	goto f
V:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aB + 1
ah:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto C
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	C = Y
	aE = b + 112
	v = Z
	aF = 3
	goto W
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	ct = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ct)+112))
	E = m.T0[a0].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if E == 0 {
		goto ae
	}
	cu = m.T0[a0].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	cv = Fn3516(m, cu, 1)
	a = m.M
	if 0 <= cv {
		goto af
	}
	P = E
	ae = g
	goto t
E:
	n = 0
	o = d
	p = 1512
	goto d
Y:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto ai
	}
	goto E
x:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV + 1
	D = ad
	goto y
aj:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741824 <= aU {
		D = ac
		goto y
	}
	ad = ac
	aV = aU
	goto x
w:
	if ab < 2 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	cm = m.G1
	cn = m.G17
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, cm+122329, b)
	a = m.M
	goto E
X:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aP == 1 {
		goto aj
	}
	ab = aP
	goto w
ak:
	aQ = 0
	aR = 1512
	if ab < aQ {
		n = aQ
		o = d
		p = aR
		goto d
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT + 27185
	cq = m.G17
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, aT+52540, b+16)
	a = m.M
	n = aS
	o = d
	p = aR
	goto d
R:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto F
	}
	cC = m.G13
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, be, cD)
	a = m.M
	if cE != 0 {
		goto al
	}
	l = 1513
	goto a
F:
	bf = Fn3383(m, af)
	a = m.M
	if bf != 0 {
		r = bf
		goto r
	}
	l = 1513
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
S:
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	if bg == 0 {
		goto am
	}
	G = 1514
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[58])))
	f = Fn3367(m, cG)
	a = m.M
	if f == 0 {
		l = G
		goto a
	}
	Q = 1515
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[68])))
	j = Fn3367(m, cI)
	a = m.M
	if j == 0 {
		s = e
		t = f
		u = Q
		goto f
	}
	cJ = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[72])))
	cK = m.G5
	if ag == cK {
		goto an
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(bj)+84))
	cM = m.G26
	if bj == cM {
		goto H
	}
	if cL&268435456 == 0 {
		goto H
	}
an:
	cN = m.Env.PyNumber_Remainder(m, ag, j)
	a = m.M
	w = cN
ao:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if w == 0 {
		goto ap
	}
	if 1073741823 < R {
		goto I
	}
	bk = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	cP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cQ = m.G27
	if cP == cQ {
		goto aq
	}
	H = f
	bp = b + 116
	aj = 0
	bq = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	I = Fn3379(m, H, bp, bq)
	a = m.M
	Fn3355(m, aj)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	if I == 0 {
		l = G
		goto a
	}
	ak = 0
	Fn3418(m, I, ak, ak, ak)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		l = G
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		l = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	l = G
	goto a
ap:
	if 1073741823 < R {
		s = e
		t = f
		u = Q
		goto f
	}
	bJ = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bJ
	if bJ != 0 {
		s = e
		t = f
		u = Q
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = e
	t = f
	u = Q
	goto f
am:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bx + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	h = m.Env.PyObject_VectorcallMethod(m, cS, b+112, int32(-2147483646), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if h != 0 {
		goto at
	}
	l = 1516
	goto a
H:
	cO = m.Env.PyUnicode_Format(m, ag, j)
	a = m.M
	w = cO
	goto ao
aq:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bl {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bl + 1
au:
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bm {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bm + 1
av:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto M
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	H = ah
	bp = b + 112
	aj = ai
	bq = 2
	goto ar
at:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = m.G28
	if cT != cU {
		goto aw
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bA <= S {
		goto N
	}
	if S <= bA>>1 {
		goto N
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bB + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S + 1
	cV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cV+S<<2))) = h
k:
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		goto O
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bF
	if bF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	bG = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < bH {
		y = e
		z = bG
		goto j
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = bH + 1
	y = e
	z = bI
	goto j
aw:
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	T = m.Env.PyObject_VectorcallMethod(m, cY, b+112, int32(-2147483646), int32(0))
	a = m.M
	if T != 0 {
		goto ay
	}
	n = e
	o = h
	p = 1516
	goto d
N:
	cW = m.Env.PyList_Append(m, c, h)
	a = m.M
	if 0 <= cW {
		goto k
	}
	n = e
	o = h
	p = 1516
	goto d
ay:
	bC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto k
}
func Fn3677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b8, b, R, b9, S, T, ar, U, as, ca, cb, at, cc, au, cd, av int32
	var V, aw, ce, ax, cf, ay, W, az, cg, aA, ch, aB, X, ci, z, cj int32
	var ck, cl, A, aC, aD, B, aE, Y, Z, aF, cm, aG, cn, aH, aI, co int32
	var aJ, cp, cq, cr, aK, cs, aL, ct, aa, ab, ac, aM, cu, cv, ad, cw int32
	var r, aN, n, cx, aO, aP, aQ, cy, cz, cA, C, aR, aS, D, aT, aU int32
	var E, aV, aW, aX, aY, cB, cC, cD, aZ, e, cE, a0, cF, a1, cG, cH int32
	var f, a2, a3, a4, cI, cJ, ae, af, a5, a6, a7, a8, a9, o, ba, s int32
	var bb, c, bc, bd, be, bf, bg, cK, ag, cL, t, bh, bi, cM, cN, cO int32
	var bj, g, cP, cQ, ah, ai, bk, bl, bm, bn, j, h, bo, bp, cR, k int32
	var bq, d, br, bs, bt, bu, bv, bw, bx, cS, cT, by, F, bz, aj, bA int32
	var bB, bC, bD, bE, bF, ak, cU, cV, i, bG, bH, cW, cX, bI, cY, cZ int32
	var l, bJ, G, bK, c0, c1, al, bL, bM, bN, am, H, an, ao, bO, bP int32
	var I, J, K, bQ, bR, u, L, bS, ap, bT, v, w, bU, p, x, aq int32
	var bV, bW, bX, bY, q, N, bZ, b0, O, b1, b2, P, b3, b4, Q, b5 int32
	var b6, y int32
	var b7, c2, c3 int64
	_, _, _ = cl, cx, cA
	b8 = m.G0
	b = b8 - 112
	m.G0 = b
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	R = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b9
	c2 = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c3
	if l3 == 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto e
	}
	if S == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 18772
	cx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto P
	}
	aO = n + 6388
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 1 {
		goto R
	}
	aP = 2
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	if l2 < 1 {
		goto T
	}
	aQ = n + 27185
U:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, n+122245, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aX = m.G1
	Fn3370(m, aX+18765, 1896, aX+3301)
	a = m.M
	y = 0
c:
	m.G0 = b + 112
	return y
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bZ {
		goto j
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b0
	if b0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b1 {
		goto k
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b2
	if b2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b3 {
		goto l
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b4
	if b4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		y = q
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b5 {
		y = q
		goto c
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b6
	if b6 != 0 {
		y = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	y = q
	goto c
m:
	bV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bV {
		goto z
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bW
	if bW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	if p == 0 {
		goto n
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto n
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bY
	if bY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	q = aq
	goto i
a:
	bU = m.G1
	Fn3370(m, bU+18765, v, bU+3301)
	a = m.M
	p = w
	x = c
	aq = 0
	goto m
o:
	v = 1898
	w = 0
	goto a
p:
	bT = m.G1
	Fn3370(m, bT+18765, 1897, bT+3301)
	a = m.M
	q = 0
	goto i
q:
	cE = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[77])))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if a1 == 0 {
		goto V
	}
	cG = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, e, a0)
	a = m.M
	f = cG
W:
	if f != 0 {
		goto X
	}
	a2 = 0
	am = a2
	H = e
	an = a2
	ao = 1897
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bO {
		goto A
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bP
	if bP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	if am == 0 {
		u = an
		L = ao
		goto r
	}
	I = am
	J = an
	K = ao
Z:
	bQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bQ {
		u = J
		L = K
		goto r
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bR
	if bR != 0 {
		u = J
		L = K
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	u = J
	L = K
r:
	bS = m.G1
	Fn3370(m, bS+18765, L, bS+3301)
	a = m.M
	ap = 0
	if u != 0 {
		p = ap
		x = u
		aq = ap
		goto m
	}
	q = ap
	goto i
aa:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto ab
	}
	cB = m.G13
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aY, cC)
	a = m.M
	if cD == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aZ = Fn3383(m, ad)
	a = m.M
	if aZ == 0 {
		goto p
	}
	e = aZ
	goto q
s:
	aM = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cv = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[46])))
	ad = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[76])))
	cw = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cv, ad, cw)
	a = m.M
	if r == 0 {
		goto aa
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aN {
		e = r
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aN + 1
	e = r
	goto q
w:
	switch l2 + -1 {
	case 0:
		Y = 0
		goto B
	case 1:
		goto ac
	default:
		goto O
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
x:
	ca = m.G1
	cb = Fn3462(m, l3, l1+l2<<2, b+80, b+64, l2, S, ca+18772)
	a = m.M
	if cb < 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at != 0 {
		V = at
		goto ad
	}
	cc = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < au {
		goto ae
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = au + 1
ae:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	V = av
ad:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw != 0 {
		W = aw
		goto af
	}
	ce = m.G22
	ax = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ax {
		goto ag
	}
	cf = m.G22
	*(*int32)(unsafe.Add(a, uint32(cf))) = ax + 1
ag:
	ay = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	W = ay
af:
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az != 0 {
		X = az
		goto ah
	}
	cg = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aA {
		goto ai
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = aA + 1
ai:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	X = aB
ah:
	if l2 != 0 {
		aa = V
		ab = W
		ac = X
		goto s
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ci != 0 {
		aa = V
		ab = W
		ac = X
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 18772
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 122704
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, z+122245, b+32)
	a = m.M
	goto e
y:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	goto x
N:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	goto y
B:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aF {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	if Y != 0 {
		aI = Y
		goto am
	}
	cm = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aG {
		goto an
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = aG + 1
an:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	aI = aH
am:
	co = m.G22
	aJ = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aJ {
		goto ao
	}
	cp = m.G22
	*(*int32)(unsafe.Add(a, uint32(cp))) = aJ + 1
ao:
	cq = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cq
	cr = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aK {
		goto ap
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = aK + 1
ap:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	ct = m.G22
	aa = aI
	ab = ct
	ac = aL
	goto s
ac:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aE + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	Y = B
	goto B
P:
	aO = n + 6849
	goto Q
R:
	aP = 1
	goto S
T:
	aQ = n + 122704
	goto U
V:
	cH = m.Env.PyObject_GetAttr(m, e, a0)
	a = m.M
	f = cH
	goto W
X:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	cI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cJ = m.G27
	if cI == cJ {
		goto ar
	}
	a9 = -2147483648
	o = 0
	ba = b + 84
	s = f
as:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	c = Fn3379(m, s, ba, a9)
	a = m.M
	if o == bb {
		goto t
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto t
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	if c == 0 {
		goto p
	}
	bg = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[46])))
	ag = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[78])))
	cL = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cK, ag, cL)
	a = m.M
	if t == 0 {
		goto at
	}
	bh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bh {
		g = t
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bh + 1
	g = t
E:
	cP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cQ = m.G27
	if cP == cQ {
		goto au
	}
	j = g
	h = 0
	bo = b + 80 | 4
	bp = -2147483646
av:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	cR = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[79])))
	if k == 0 {
		goto aw
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bq + 1
ax:
	d = m.Env.PyObject_Vectorcall(m, j, bo, bp, k)
	a = m.M
	if h == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto u
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bt {
		goto F
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bu
	if bu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		goto G
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	if d == 0 {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bx + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cu
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	by = 0
	F = m.Env.PyObject_VectorcallMethod(m, cT, b+80, int32(-2147483646), by)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto v
	}
	aj = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		bB = aj
		goto az
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto v
	}
	bB = bA
az:
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if F != 0 {
		goto aA
	}
	v = 1899
	w = by
	goto a
ar:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a5 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a5 + 1
aB:
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a6 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a6 + 1
aC:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		goto H
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	a9 = 1
	o = af
	ba = b + 80
	s = ae
	goto as
at:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aD
	}
	cM = m.G13
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, bi, cN)
	a = m.M
	if cO == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bj = Fn3383(m, ag)
	a = m.M
	if bj == 0 {
		goto o
	}
	g = bj
	goto E
au:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bk {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bk + 1
aE:
	bl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bl {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bl + 1
aF:
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto I
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	j = ah
	h = ai
	bo = b + 80
	bp = 3
	goto av
aw:
	bN = 1898
	if h == 0 {
		I = j
		J = c
		K = bN
		goto Z
	}
	am = j
	H = h
	an = c
	ao = bN
	goto Y
aA:
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bF + 1
aG:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	i = m.Env.PyObject_VectorcallMethod(m, cV, b+80, int32(-2147483647), ak)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if i == 0 {
		v = 1900
		w = ak
		goto a
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[82])))
	if cX == 0 {
		goto L
	}
	bI = 1901
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[83])))
	l = Fn3367(m, cZ)
	a = m.M
	if l == 0 {
		goto d
	}
	bJ = m.Env.PyObject_IsInstance(m, i, l)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if bJ == -1 {
		goto aH
	}
	if 1073741823 < G {
		goto M
	}
	bK = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	if bJ != 0 {
		goto L
	}
	c0 = m.G55
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	al = 0
	Fn3418(m, c1, al, al, al)
	a = m.M
	v = bI
	w = i
	goto a
d:
	v = bI
	w = i
	goto a
aH:
	if 1073741823 < G {
		goto d
	}
	bM = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
L:
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bL {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bL + 1
aI:
	p = i
	x = c
	aq = i
	goto m
}
func Fn5214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, V, bc, w, W, G, X, H, Y, bd, be, I, Z, J, aa int32
	var x, bf, bg, bh, bi, bj, ab, K, L, ac, bk, ad, ae, N, q, r int32
	var bl, bm, bn, bo, af, bp, ag, bq, f, br, ah, bs, bt, c, ai, bu int32
	var O, bv, s, aj, ak, bw, bx, by, al, g, bz, am, bA, an, bB, bC int32
	var h, P, ao, ap, bD, aq, bE, ar, bF, bG, y, as, at, i, au, bH int32
	var bI, Q, d, av, aw, bJ, bK, ax, ay, az, bL, z, R, aA, o, e int32
	var aB, aC, aD, aE, bM, aF, bN, bO, S, aG, bP, bQ, bR, bS, aH, aI int32
	var A, aJ, aK, aL, aM, aN, T, U, aO, aP, aQ, aR, aS, j, k, l int32
	var n, aT, aU, aV, aW, aX, aY, aZ, a0, t, a1, p, B, a2, a3, C int32
	var a4, a5, u, D, bT, bU, bV, E, a6, a7, F, a8, a9, ba, v int32
	var bW int64
	_, _ = bh, bV
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	bW = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto o
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto p
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 111599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27185
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, x+122245, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	ba = m.G1
	Fn4944(m, ba+111548, 493, ba+3579)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a7
	if a7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 111599
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27185
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, D+122245, b+32)
	a = m.M
	goto c
H:
	u = q + 2
	goto a
I:
	u = q + 3
	goto a
f:
	bp = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[86])))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if ah == 0 {
		goto J
	}
	bs = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, f, ag)
	a = m.M
	c = bs
K:
	if c != 0 {
		goto L
	}
	t = 493
g:
	a1 = m.G1
	Fn4944(m, a1+111548, t, a1+3579)
	a = m.M
	p = 0
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		v = p
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		v = p
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		v = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	v = p
	goto e
q:
	ab = (2 - l2) & 3
	if ab == 0 {
		N = l2
		goto M
	}
	K = l2
	L = b + 72 + l2<<2
	ac = ab
N:
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if bk == 0 {
		u = K
		goto a
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		K = ad
		L = L + 4
		ac = ae
		goto N
	}
	N = ad
M:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = N
	r = b + 72 + N<<2
O:
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	if bl == 0 {
		u = q
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bm != 0 {
		goto P
	}
	u = q + 1
	goto a
E:
	bi = m.G1
	bj = Fn5146(m, l3, W, b+56, b+72, l2, w, bi+111599)
	a = m.M
	if bj < 0 {
		goto c
	}
	goto q
o:
	if l2 != 2 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto f
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	bd = m.G1
	be = Fn5146(m, l3, W, b+56, b+72, l2, w, bd+111599)
	a = m.M
	if be < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto p
P:
	bn = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bn == 0 {
		goto H
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bo == 0 {
		goto I
	}
	af = q + 4
	if af != 2 {
		q = af
		r = r + 16
		goto O
	}
	goto f
J:
	bt = m.Env.PyObject_GetAttr(m, f, ag)
	a = m.M
	c = bt
	goto K
L:
	ai = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[87])))
	O = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[88])))
	bv = *(*int32)(unsafe.Add(a, uint32(O)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bu, O, bv)
	a = m.M
	if s == 0 {
		goto U
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		g = s
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
	g = s
r:
	bz = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[89])))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if an == 0 {
		goto V
	}
	bB = m.T0[an].(func(*base.Module, int32, int32) int32)(m, g, am)
	a = m.M
	h = bB
W:
	P = 494
	if h == 0 {
		aO = g
		aP = P
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bD = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[90])))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ar == 0 {
		goto X
	}
	bF = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, h, aq)
	a = m.M
	y = bF
Y:
	if y != 0 {
		goto Z
	}
	aQ = h
	aR = 0
	aS = P
aa:
	j = aQ
	k = aR
	l = 0
	n = aS
b:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if k == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if l == 0 {
		t = n
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		t = n
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		t = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = n
	goto g
s:
	aQ = 0
	aR = aO
	aS = aP
	goto aa
v:
	aO = 0
	aP = 494
	goto s
U:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto ab
	}
	bw = m.G13
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ak, bx)
	a = m.M
	if by == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	al = Fn4947(m, O)
	a = m.M
	if al == 0 {
		goto v
	}
	g = al
	goto r
V:
	bC = m.Env.PyObject_GetAttr(m, g, am)
	a = m.M
	h = bC
	goto W
X:
	bG = m.Env.PyObject_GetAttr(m, h, aq)
	a = m.M
	y = bG
	goto Y
Z:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		aN = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	Q = 0
	d = m.Env.PyObject_VectorcallMethod(m, bI, b+56, int32(-2147483646), Q)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if d != 0 {
		goto ad
	}
	j = i
	k = 0
	l = Q
	n = P
	goto b
m:
	j = T
	k = U
	l = 0
	n = 493
	goto b
x:
	T = 0
	U = aN
	goto m
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = m.G29
	if bJ != bK {
		goto ae
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax <= 1073741823 {
		goto af
	}
	o = d
n:
	e = m.Env.PyNumber_Add(m, i, o)
	a = m.M
	if e != 0 {
		goto ag
	}
	j = i
	k = 0
	l = o
	n = 493
	goto b
z:
	if 1073741823 < R {
		o = z
		goto n
	}
	aA = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		o = z
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = z
	goto n
ae:
	az = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if az != 0 {
		goto ah
	}
	j = i
	k = d
	l = Q
	n = 493
	goto b
af:
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	z = d
	R = ay
	goto z
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	z = az
	R = bL
	goto z
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bM)+64))
	if aF == 0 {
		goto ai
	}
	bN = m.G1
	bO = m.Env.Py_EnterRecursiveCall(m, bN+12537)
	a = m.M
	if bO != 0 {
		aN = e
		goto x
	}
	S = 0
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, c, e, S)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aG != 0 {
		A = aG
		goto C
	}
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP != 0 {
		T = S
		U = e
		goto m
	}
	bQ = m.G1
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetString(m, bS, bQ+50997)
	a = m.M
	T = S
	U = e
	goto m
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto D
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		p = A
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		p = A
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = A
	goto i
ai:
	aH = 0
	aI = m.Env.PyObject_Call(m, c, e, aH)
	a = m.M
	if aI != 0 {
		A = aI
		goto C
	}
	j = 0
	k = e
	l = aH
	n = 493
	goto b
}
func Fn5738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cq, b, aH, cr, T, aI, am, aJ, an, aK, cs, ct, ao, aL, ap, aM int32
	var U, cu, cv, cw, cx, cy, aN, aq, ar, aO, cz, aP, aQ, as, w, x int32
	var cA, cB, cC, cD, aR, aS, k, c, cE, at, cF, z, aT, aU, cG, cH int32
	var cI, aV, i, cJ, aW, cK, aX, cL, cM, n, V, aY, aZ, a0, a1, a2 int32
	var W, a3, cN, cO, A, a4, a5, a6, au, cP, a7, cQ, a8, cR, cS, f int32
	var cT, cU, cV, cW, a9, ba, av, bb, bc, bd, be, bf, bg, bh, aw, cX int32
	var cY, o, bi, bj, bk, cZ, c0, c1, bl, c2, c3, ax, g, c4, bm, c5 int32
	var bn, c6, c7, j, c8, c9, da, bo, db, dc, B, bp, bq, br, bs, bt int32
	var dd, ay, de, C, bu, bv, df, dg, dh, bw, h, di, bx, dj, by, dk int32
	var dl, l, bz, bA, dm, bB, dn, bC, do, dp, p, dq, dr, az, aA, bD int32
	var bE, bF, bG, bH, q, y, bI, ds, r, bJ, D, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, X, bU, bV, bW, bX, aB, aC, aD, aE, aF, aG int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, Y, Z, aa, ab, ac, ad, b6, b7 int32
	var E, F, G, H, I, J, K, L, N, O, b8, b9, s, t, u, v int32
	var ca, cb, cc, cd, ae, af, ag, d, e, ce, P, Q, cf, cg, ah, ch int32
	var ci, ai, cj, ck, R, aj, dt, du, dv, ak, cl, cm, al, cn, co, cp int32
	var S int32
	var dw int64
	_, _ = cw, dv
	cq = m.G0
	b = cq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aH = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cr
	dw = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dw
	if l3 == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto c
	}
	if T == 0 {
		goto p
	}
	aI = l1 + l2<<2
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
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 95727
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 27185
	cu = m.G10
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, U+122245, b)
	a = m.M
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al == 0 {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cn {
		goto g
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = co
	if co != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
g:
	cp = m.G1
	Fn5641(m, cp+95617, 96, cp+2561)
	a = m.M
	S = 0
e:
	m.G0 = b + 80
	return S
c:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak == 0 {
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cl {
		goto d
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cm
	if cm != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 95727
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 27185
	dt = m.G10
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, aj+122245, b+32)
	a = m.M
	goto c
P:
	R = w + 2
	goto b
Q:
	R = w + 3
	goto b
f:
	aS = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cE = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[94])))
	at = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[95])))
	cF = *(*int32)(unsafe.Add(a, uint32(at)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cE, at, cF)
	a = m.M
	if z == 0 {
		goto R
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		i = z
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aT + 1
	i = z
r:
	cJ = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[96])))
	cK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if aX == 0 {
		goto S
	}
	cL = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, i, aW)
	a = m.M
	n = cL
T:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if n == 0 {
		goto U
	}
	if 1073741823 < V {
		goto s
	}
	aY = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	aZ = 0
	a0 = m.Env.PySequence_Contains(m, n, k)
	a = m.M
	if aZ <= a0 {
		goto V
	}
	b1 = 0
	b2 = aZ
	b3 = n
	b4 = 100
W:
	b5 = 0
	Y = b1
	Z = b2
	aa = b3
	ab = b5
	ac = b5
	ad = b4
X:
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b6 {
		E = Y
		F = Z
		G = ab
		H = ac
		I = ad
		goto h
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b7
	if b7 != 0 {
		E = Y
		F = Z
		G = ab
		H = ac
		I = ad
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	E = Y
	F = Z
	G = ab
	H = ac
	I = ad
h:
	if G == 0 {
		s = E
		t = F
		u = H
		v = I
		goto i
	}
	J = E
	K = F
	L = G
	N = H
	O = I
t:
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b8 {
		s = J
		t = K
		u = N
		v = O
		goto i
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b9
	if b9 != 0 {
		s = J
		t = K
		u = N
		v = O
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	s = J
	t = K
	u = N
	v = O
i:
	if u == 0 {
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ca {
		goto j
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cb
	if cb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	if s == 0 {
		d = t
		e = v
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cc {
		d = t
		e = v
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cd
	if cd != 0 {
		d = t
		e = v
		goto a
	}
	ae = s
	af = t
	ag = v
k:
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	d = af
	e = ag
a:
	ce = m.G1
	Fn5641(m, ce+95617, e, ce+2561)
	a = m.M
	P = d
	Q = 0
Y:
	if P == 0 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cf {
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cg
	if cg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ah == 0 {
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ch {
		goto m
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ci
	if ci != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ai == 0 {
		S = Q
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cj {
		S = Q
		goto e
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ck
	if ck != 0 {
		S = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	S = Q
	goto e
u:
	aN = (2 - l2) & 3
	if aN == 0 {
		as = l2
		goto Z
	}
	aq = l2
	ar = b + 56 + l2<<2
	aO = aN
aa:
	cz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cz == 0 {
		R = aq
		goto b
	}
	aP = aq + 1
	aQ = aO + -1
	if aQ != 0 {
		aq = aP
		ar = ar + 4
		aO = aQ
		goto aa
	}
	as = aP
Z:
	if uint32(l2+1) < 3 {
		goto f
	}
	w = as
	x = b + 56 + as<<2
ab:
	cA = *(*int32)(unsafe.Add(a, uint32(x)))
	if cA == 0 {
		R = w
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cB != 0 {
		goto ac
	}
	R = w + 1
	goto b
M:
	cx = m.G1
	cy = Fn5725(m, l3, aI, b+64, b+56, l2, T, cx+95727)
	a = m.M
	if cy < 0 {
		goto c
	}
	goto u
p:
	if l2 != 2 {
		goto O
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aL {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aL + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aM {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aM + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	goto f
q:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aK {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aK + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	cs = m.G1
	ct = Fn5725(m, l3, aI, b+64, b+56, l2, T, cs+95727)
	a = m.M
	if ct < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
N:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aJ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	goto q
ac:
	cC = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if cC == 0 {
		goto P
	}
	cD = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cD == 0 {
		goto Q
	}
	aR = w + 4
	if aR != 2 {
		w = aR
		x = x + 16
		goto ab
	}
	goto f
n:
	d = 0
	e = 100
	goto a
R:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto ah
	}
	cG = m.G13
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, aU, cH)
	a = m.M
	if cI == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aV = Fn5644(m, at)
	a = m.M
	if aV == 0 {
		goto n
	}
	i = aV
	goto r
S:
	cM = m.Env.PyObject_GetAttr(m, i, aW)
	a = m.M
	n = cM
	goto T
ai:
	Fn5735(m, D)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(D)))
	if bY <= 1073741823 {
		goto aj
	}
	d = g
	e = 109
	goto a
v:
	if aD == 0 {
		E = aB
		F = aC
		G = aE
		H = aF
		I = aG
		goto h
	}
	Y = aB
	Z = aC
	aa = aD
	ab = aE
	ac = aF
	ad = aG
	goto X
w:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto x
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if be != 0 {
		goto ak
	}
	g = 0
al:
	c4 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[97])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bn == 0 {
		goto am
	}
	c6 = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, bm)
	a = m.M
	j = c6
an:
	if j != 0 {
		goto ao
	}
	d = g
	e = 108
	goto a
U:
	if 1073741823 < V {
		goto n
	}
	bb = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	bc = 100
	bd = 0
	if bb != 0 {
		d = bd
		e = bc
		goto a
	}
	ae = i
	af = bd
	ag = bc
	goto k
V:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto y
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if a0 != 1 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	a3 = 101
	cN = m.G4
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	A = Fn5634(m, cO, b+68, -2147483647)
	a = m.M
	if A == W {
		d = W
		e = a3
		goto a
	}
	Fn5735(m, A)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		d = W
		e = a3
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	a6 = 101
	au = 0
	if a5 == au {
		ae = A
		af = au
		ag = a6
		goto k
	}
	d = au
	e = a6
	goto a
ap:
	cP = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[98])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if a8 == 0 {
		goto aq
	}
	cR = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, a7)
	a = m.M
	f = cR
ar:
	if f != 0 {
		goto as
	}
	d = 0
	e = 102
	goto a
aq:
	cS = m.Env.PyObject_GetAttr(m, c, a7)
	a = m.M
	f = cS
	goto ar
as:
	cT = m.G22
	if f == cT {
		goto z
	}
	cU = m.G21
	if f == cU {
		goto z
	}
	cV = m.G5
	if f != cV {
		goto at
	}
z:
	cW = m.G22
	be = base.B2i32(f == cW)
	goto w
at:
	a9 = 0
	ba = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if a9 <= ba {
		be = ba
		goto w
	}
	av = 0
	aB = av
	aC = av
	aD = f
	aE = a9
	aF = av
	aG = 102
	goto v
ak:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
au:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	o = m.Env.PyObject_VectorcallMethod(m, cY, b+64, int32(-2147483647), aw)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto A
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if o == 0 {
		d = aw
		e = 103
		goto a
	}
	bk = m.G5
	if o == bk {
		g = bk
		goto al
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+87)))
	if c0&16 == 0 {
		goto B
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if bl == 0 {
		goto B
	}
	c2 = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, o, k)
	a = m.M
	ax = c2
av:
	if ax == 0 {
		goto aw
	}
	P = o
	Q = ax
	goto Y
B:
	c3 = m.Env.PyObject_GetAttr(m, o, k)
	a = m.M
	ax = c3
	goto av
aw:
	d = o
	e = 105
	goto a
am:
	c7 = m.Env.PyObject_GetAttr(m, c, bm)
	a = m.M
	j = c7
	goto an
ao:
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+87)))
	if c9&16 == 0 {
		goto C
	}
	da = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bo == 0 {
		goto C
	}
	db = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, j, k)
	a = m.M
	B = db
ax:
	if B != 0 {
		goto ay
	}
	b1 = 0
	b2 = g
	b3 = j
	b4 = 108
	goto W
C:
	dc = m.Env.PyObject_GetAttr(m, j, k)
	a = m.M
	B = dc
	goto ax
ay:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	br = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < br {
		goto E
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bs
	if bs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	bt = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[94])))
	ay = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[99])))
	de = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dd, ay, de)
	a = m.M
	if C == 0 {
		goto az
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		h = C
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bu + 1
	h = C
F:
	di = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[100])))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if by == 0 {
		goto aA
	}
	dk = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	l = dk
aB:
	bz = 0
	bA = 109
	if l != 0 {
		goto aC
	}
	J = bz
	K = g
	L = h
	N = 0
	O = bA
	goto t
az:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto G
	}
	df = m.G13
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, bv, dg)
	a = m.M
	if dh != 0 {
		goto aD
	}
	d = g
	e = 109
	goto a
G:
	bw = Fn5644(m, ay)
	a = m.M
	if bw != 0 {
		h = bw
		goto F
	}
	d = g
	e = 109
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aA:
	dl = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	l = dl
	goto aB
aC:
	dm = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[101])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bC == 0 {
		goto aE
	}
	do = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, c, bB)
	a = m.M
	p = do
aF:
	if p == 0 {
		J = bz
		K = g
		L = h
		N = l
		O = bA
		goto t
	}
	dq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dr = m.G27
	if dq == dr {
		goto aG
	}
	bH = b + 68
	q = 0
	y = h
	bI = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	ds = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[102])))
	if r != 0 {
		goto aI
	}
	bU = p
	bV = q
	bW = y
	bX = l
aJ:
	aB = bU
	aC = g
	aD = bV
	aE = bW
	aF = bX
	aG = 109
	goto v
aE:
	dp = m.Env.PyObject_GetAttr(m, c, bB)
	a = m.M
	p = dp
	goto aF
aG:
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bD {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bD + 1
aK:
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bE {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bE + 1
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto H
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	bH = b + 64
	q = aA
	y = az
	bI = 2
	goto aH
aI:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ + 1
aM:
	D = m.Env.PyObject_Vectorcall(m, y, bH, bI, r)
	a = m.M
	if q == 0 {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bK {
		goto o
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bL
	if bL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto I
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bQ {
		goto K
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bR
	if bR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto L
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	if D != 0 {
		goto ai
	}
	X = 0
	bU = X
	bV = X
	bW = X
	bX = X
	goto aJ
aj:
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bZ
	b0 = 109
	if bZ == 0 {
		ae = D
		af = g
		ag = b0
		goto k
	}
	d = g
	e = b0
	goto a
}
func Fn6841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, ct, b, cu, ag, ah, aG, cv, cw, t, L, cx, cy, cz, N, aH int32
	var ai, aI, p, cA, aj, u, cB, aJ, ak, O, cC, cD, cE, aK, aL, aM int32
	var al, aN, cF, am, j, k, aO, aP, cG, an, cH, C, aQ, aR, cI, cJ int32
	var cK, aS, l, cL, aT, cM, aU, cN, cO, h, aV, aW, cP, cQ, P, Q int32
	var aX, aY, aZ, a0, D, v, a1, a2, w, a3, a4, a5, a6, a7, a8, R int32
	var a9, ba, bb, bc, bd, be, E, S, bf, bg, i, bh, T, bi, bj, bk int32
	var bl, bm, U, bn, bo, q, ao, bp, x, bq, y, br, n, c, bs, cR int32
	var ap, cS, F, bt, bu, cT, cU, cV, bv, o, cW, bw, cX, bx, cY, cZ int32
	var d, by, bz, c0, c1, c2, c3, bA, c4, bB, aq, bC, ar, as, bD, bE int32
	var at, bF, c5, G, bG, au, av, bH, c6, bI, aw, z, c7, c8, c9, V int32
	var ax, bJ, ay, bK, da, bL, az, bM, db, bN, H, aA, dc, W, bO, bP int32
	var dd, de, X, bQ, bR, bS, bT, bU, bV, A, Y, df, aB, dg, I, bW int32
	var bX, dh, di, dj, bY, e, dk, bZ, dl, b0, aC, dm, dn, aD, b1, do int32
	var dp, dq, dr, b2, b3, J, b4, b5, B, aE, b6, b7, Z, aa, f, g int32
	var r, b8, ab, b9, ca, cb, cc, cd, ce, ac, cf, cg, ad, ch, ci, cj int32
	var ck, ae, cl, cm, cn, co, cp, s, af, cq, cr, cs, K int32
	var ds int64
	_, _, _ = cz, cE, de
	aF = 0
	ct = m.G0
	b = ct - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	cu = m.G1
	ds = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ds
	if l3 == aF {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto c
	}
	if ag == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 46705
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 122704
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, O+122245, b)
	a = m.M
c:
	cs = m.G1
	Fn6726(m, cs+46674, 174, cs+1482)
	a = m.M
	K = 0
g:
	m.G0 = b + 80
	return K
G:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[104])))
	an = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[105])))
	cH = *(*int32)(unsafe.Add(a, uint32(an)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cG, an, cH)
	a = m.M
	if C == aO {
		goto Z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		l = C
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ + 1
	l = C
H:
	cL = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[106])))
	cM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if aU == 0 {
		goto aa
	}
	cN = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l, aT)
	a = m.M
	h = cN
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	if h == 0 {
		i = l
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto I
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	cP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cQ = m.G27
	if cP == cQ {
		goto ac
	}
	D = h
	v = 0
	a1 = b + 60
	a2 = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = Fn6723(m, D, a1, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	if v == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	if w == a7 {
		goto ae
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	R = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = am
	if R == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if k == 0 {
		s = w
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		s = w
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		s = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	s = w
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af == 0 {
		K = s
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cq {
		K = s
		goto g
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cr
	if cr != 0 {
		K = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	K = s
	goto g
af:
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aM + 1
ag:
	al = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aN + 1
ah:
	cF = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	am = u
	j = al
	k = cF
	goto G
ai:
	if t == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
m:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(p)+92))
	aj = cA
aj:
	u = *(*int32)(unsafe.Add(a, uint32(aj)))
	if u == 0 {
		goto ak
	}
	cB = m.G5
	if u != cB {
		goto af
	}
ak:
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if aJ != 0 {
		aj = aJ
		goto aj
	}
	ak = 0
	am = ak
	j = ak
	k = ak
	goto G
E:
	if l2 != 1 {
		goto Y
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aH + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	ai = N
	goto m
F:
	cv = m.G1
	cw = Fn6817(m, l3, l1+l2<<2, b+56, b+52, l2, ag, cv+46705)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cw < 0 {
		goto ai
	}
	if l2 != 0 {
		ai = t
		goto m
	}
	if t != 0 {
		ai = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 46705
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 122704
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, L+122245, b+32)
	a = m.M
	goto c
X:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	goto F
a:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == bh {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bj
	if bj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	if i == bk {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto o
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bo
	if bo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)+88))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	if q != 0 {
		goto an
	}
	bp = 0
	n = bp
	c = bp
q:
	bs = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[104])))
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[105])))
	cS = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cR, ap, cS)
	a = m.M
	if F == 0 {
		goto ao
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		o = F
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bt + 1
	o = F
K:
	cW = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[107])))
	cX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bx == 0 {
		goto ap
	}
	cY = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, o, bw)
	a = m.M
	d = cY
aq:
	if d != 0 {
		goto ar
	}
	f = 0
	g = o
	r = 177
b:
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = am
	if ab == 0 {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto r
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ca
	if ca != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cb {
		goto s
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cc
	if cc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if k == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cd {
		goto t
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ce
	if ce != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto u
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cf {
		goto u
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cg
	if cg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad == 0 {
		goto v
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ch {
		goto v
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ci
	if ci != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	if g == 0 {
		goto w
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto w
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		goto x
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cl {
		goto x
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cm
	if cm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		goto y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	cp = m.G1
	Fn6726(m, cp+46674, r, cp+1482)
	a = m.M
	s = 0
	goto h
Z:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto L
	}
	cI = m.G13
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, aR, cJ)
	a = m.M
	if cK != 0 {
		goto as
	}
	i = 0
	goto a
L:
	aS = Fn6733(m, an)
	a = m.M
	if aS != 0 {
		l = aS
		goto H
	}
	i = 0
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aa:
	cO = m.Env.PyObject_GetAttr(m, l, aT)
	a = m.M
	h = cO
	goto ab
ac:
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aX + 1
at:
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aY + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto M
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	D = Q
	v = P
	a1 = b + 56
	a2 = 2
	goto ad
ae:
	E = 0
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == E {
		i = E
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bf {
		i = E
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bg
	if bg != 0 {
		i = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	i = E
	goto a
an:
	x = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bq + 1
av:
	y = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	if y == 0 {
		n = 0
		c = x
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		n = y
		c = x
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = br + 1
	n = y
	c = x
	goto q
i:
	f = Z
	g = 0
	r = aa
	goto b
N:
	Z = 0
	aa = 177
	goto i
ao:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto aw
	}
	cT = m.G13
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, bu, cU)
	a = m.M
	if cV == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	bv = Fn6733(m, ap)
	a = m.M
	if bv == 0 {
		goto N
	}
	o = bv
	goto K
ap:
	cZ = m.Env.PyObject_GetAttr(m, o, bw)
	a = m.M
	d = cZ
	goto aq
ar:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto O
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	if c == d {
		W = 1
		goto z
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+84))
	if -1 < c1 {
		goto A
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if c2&64 == 0 {
		goto A
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(c3)+84))
	if -1 < bA {
		goto P
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if c4&64 == 0 {
		goto P
	}
	bB = 1
	if c == d {
		G = bB
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aq == 0 {
		goto ax
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if 1 <= bC {
		goto ay
	}
	bG = 0
az:
	W = bG
z:
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		goto Q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	if bP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if q == 0 {
		goto R
	}
	dd = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if dd == n {
		goto R
	}
	de = m.Env.PyException_SetTraceback(m, q, n)
	a = m.M
R:
	X = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = q
	if X == 0 {
		goto B
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bQ {
		goto B
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bR
	if bR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	if c == 0 {
		goto C
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto C
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	if bT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if n == 0 {
		goto D
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bU {
		goto D
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bV
	if bV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if W != 0 {
		goto aA
	}
	f = 0
	g = A
	r = 176
	goto b
A:
	dc = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	W = dc
	goto z
P:
	if bA&67108864 == 0 {
		goto A
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= au {
		goto aB
	}
	aA = 0
S:
	W = aA
	goto z
d:
	bG = G
	goto az
ax:
	at = c
aC:
	if at == 0 {
		goto aD
	}
	bF = *(*int32)(unsafe.Add(a, uint32(at)+128))
	if bF != d {
		at = bF
		goto aC
	}
	G = bB
	goto d
ay:
	ar = aq + 16
	as = bC + -1
aE:
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	bE = base.B2i32(bD == d)
	if bD == d {
		G = bE
		goto d
	}
	if as != 0 {
		ar = ar + 4
		as = as + -1
		goto aE
	}
	G = bE
	goto d
aD:
	c5 = m.G15
	G = base.B2i32(d == c5)
	goto d
aB:
	av = d + 16
	bH = au
aF:
	c6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if c == c6 {
		goto aG
	}
	bI = bH + -1
	if bI != 0 {
		av = av + 4
		bH = bI
		goto aF
	}
	aw = 0
aH:
	z = *(*int32)(unsafe.Add(a, uint32(d+16+aw<<2)))
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+84))
	if -1 < c8 {
		goto e
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if c9&64 == 0 {
		goto e
	}
	V = 1
	if c == z {
		H = V
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ax == 0 {
		goto aI
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if bJ < 1 {
		goto e
	}
	ay = ax + 16
	bK = bJ
aJ:
	da = *(*int32)(unsafe.Add(a, uint32(ay)))
	if da == z {
		H = V
		goto f
	}
	bL = bK + -1
	if bL == 0 {
		goto e
	}
	ay = ay + 4
	bK = bL
	goto aJ
aG:
	aA = 1
	goto S
f:
	aA = H
	goto S
aK:
	H = 0
	goto f
e:
	bN = aw + 1
	if bN != au {
		aw = bN
		goto aH
	}
	goto aK
aI:
	az = c
aL:
	if az == 0 {
		goto aM
	}
	bM = *(*int32)(unsafe.Add(a, uint32(az)+128))
	if bM != z {
		az = bM
		goto aL
	}
	H = V
	goto f
aM:
	db = m.G15
	if z == db {
		H = V
		goto f
	}
	goto e
aA:
	Y = m.G1
	Fn6726(m, Y+46674, 176, Y+1482)
	a = m.M
	Fn6824(m, p, b+72, b+68, b+76)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[104])))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[108])))
	dg = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, df, aB, dg)
	a = m.M
	if I == 0 {
		goto aN
	}
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		e = I
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bW + 1
	e = I
T:
	dk = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[109])))
	dl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dl)+64))
	if b0 == 0 {
		goto aO
	}
	aC = 178
	dm = m.G1
	dn = m.Env.Py_EnterRecursiveCall(m, dm+12537)
	a = m.M
	if dn != 0 {
		f = e
		g = A
		r = aC
		goto b
	}
	aD = 0
	b1 = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, e, bZ, aD)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b1 != 0 {
		J = b1
		goto U
	}
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do != 0 {
		f = e
		g = aD
		r = aC
		goto b
	}
	dp = m.G1
	dq = m.G16
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	m.Env.PyErr_SetString(m, dr, dp+50997)
	a = m.M
	f = e
	g = aD
	r = aC
	goto b
V:
	f = 0
	g = A
	r = 178
	goto b
aN:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aP
	}
	dh = m.G13
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bX, di)
	a = m.M
	if dj == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bY = Fn6733(m, aB)
	a = m.M
	if bY == 0 {
		goto V
	}
	e = bY
	goto T
U:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto W
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	B = 0
	Fn6759(m, J, B, B, B)
	a = m.M
	aE = 178
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		Z = B
		aa = aE
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		Z = B
		aa = aE
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	Z = B
	aa = aE
	goto i
aO:
	b2 = 0
	b3 = m.Env.PyObject_Call(m, e, bZ, b2)
	a = m.M
	if b3 != 0 {
		J = b3
		goto U
	}
	f = e
	g = b2
	r = 178
	goto b
}
func Fn9070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, cg, b, aB, I, aC, ae, aD, af, aE, ag, aF, ch, ci, ah, aG int32
	var ai, aH, aj, aI, J, cj, ck, cl, cm, cn, aJ, aK, ak, al, co, am int32
	var an, u, v, cp, cq, cr, cs, aL, aM, d, ct, ao, cu, y, aN, aO int32
	var cv, cw, cx, aP, g, cy, aQ, cz, aR, cA, cB, c, aS, aT, cC, aU int32
	var cD, aV, cE, cF, e, z, aW, cG, ap, cH, A, aX, aY, cI, cJ, cK int32
	var aZ, h, cL, a0, cM, a1, cN, cO, f, aq, a2, a3, cP, a4, cQ, a5 int32
	var cR, cS, i, a6, cT, a7, cU, a8, cV, cW, j, cX, a9, cY, ba, cZ int32
	var c0, k, ar, as, c1, c2, at, au, bb, bc, bd, be, w, l, bf, bg int32
	var c3, n, bh, B, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var c4, c5, av, aw, bu, bv, bw, bx, by, x, bz, C, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, ax, ay, bJ, bK, bL, bM, bN, az, D, K, L int32
	var N, O, P, Q, bO, bP, R, S, T, U, V, W, bQ, bR, o, p int32
	var q, r, s, t, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, E, b2 int32
	var F, X, b3, b4, Y, b5, b6, Z, b7, b8, G, aa, c6, c7, c8, ab int32
	var b9, ca, ac, cb, cc, ad, cd, ce, cf, H int32
	var c9, da int64
	_, _ = cl, c8
	aA = 0
	cg = m.G0
	b = cg - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aB = m.G1
	c9 = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = da
	if l3 == aA {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto b
	}
	if I == 0 {
		goto s
	}
	aC = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 27185
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, J+122245, b)
	a = m.M
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ac == 0 {
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cb {
		goto g
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cc
	if cc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
g:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad == 0 {
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cd {
		goto h
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ce
	if ce != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
h:
	cf = m.G1
	Fn8890(m, cf+106282, 1983, cf+2197)
	a = m.M
	H = 0
d:
	m.G0 = b + 96
	return H
b:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ab == 0 {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto c
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ca
	if ca != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 27185
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, aa+122245, b+32)
	a = m.M
	goto b
S:
	G = v + 2
	goto a
T:
	G = v + 3
	goto a
U:
	G = l2 + al
	goto a
e:
	aM = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ct = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[112])))
	ao = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[113])))
	cu = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ct, ao, cu)
	a = m.M
	if y == 0 {
		goto V
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		g = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aN + 1
	g = y
v:
	cy = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[114])))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aR == 0 {
		goto W
	}
	cA = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, g, aQ)
	a = m.M
	c = cA
X:
	if c != 0 {
		goto Y
	}
	ax = g
	ay = 1985
w:
	bJ = 0
	bK = ax
	bL = bJ
	bM = bJ
	bN = ay
Z:
	az = 0
	D = bK
	K = bL
	L = az
	N = bM
	O = az
	P = bN
	Q = az
x:
	bO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bO {
		goto y
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bP
	if bP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	if c == 0 {
		o = K
		p = L
		q = N
		r = O
		s = P
		t = Q
		goto i
	}
	R = K
	S = L
	T = N
	U = O
	V = P
	W = Q
aa:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		o = R
		p = S
		q = T
		r = U
		s = V
		t = W
		goto i
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		o = R
		p = S
		q = T
		r = U
		s = V
		t = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = R
	p = S
	q = T
	r = U
	s = V
	t = W
i:
	if q == 0 {
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto j
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	bU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bU {
		goto k
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bV
	if bV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bW {
		goto l
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bX
	if bX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bY {
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bZ
	if bZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if t == 0 {
		E = s
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		E = s
		goto f
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b1
	if b1 != 0 {
		E = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	E = s
f:
	b2 = m.G1
	Fn8890(m, b2+106282, E, b2+2197)
	a = m.M
	F = 0
ab:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y == 0 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z == 0 {
		H = F
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b7 {
		H = F
		goto d
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b8
	if b8 != 0 {
		H = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	H = F
	goto d
z:
	aJ = 3
	aK = l2 & aJ
	if aK == aJ {
		an = l2
		goto ac
	}
	ak = b + 64 + l2<<2
	al = 0
ad:
	co = *(*int32)(unsafe.Add(a, uint32(ak)))
	if co == 0 {
		goto U
	}
	am = al + 1
	if aK^am != 3 {
		ak = ak + 4
		al = am
		goto ad
	}
	an = l2 + am
ac:
	if uint32(l2) < 3 {
		goto e
	}
	u = b + 64 + an<<2
	v = an
ae:
	cp = *(*int32)(unsafe.Add(a, uint32(u)))
	if cp == 0 {
		G = v
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cq != 0 {
		goto af
	}
	G = v + 1
	goto a
P:
	cm = m.G1
	cn = Fn8994(m, l3, aC, b+80, b+64, l2, I, cm+107534)
	a = m.M
	if cn < 0 {
		goto b
	}
	goto z
s:
	if l2 != 3 {
		goto R
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	goto e
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ch = m.G1
	ci = Fn8994(m, l3, aC, b+80, b+64, l2, I, ch+107534)
	a = m.M
	if ci < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto z
u:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	goto t
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aD {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aD + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	goto u
af:
	cr = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cr == 0 {
		goto S
	}
	cs = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cs == 0 {
		goto T
	}
	aL = v + 4
	if aL != 3 {
		u = u + 16
		v = aL
		goto ae
	}
	goto e
A:
	ax = e
	ay = 1987
	goto w
p:
	E = 1985
	goto f
V:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto am
	}
	cv = m.G13
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aO, cw)
	a = m.M
	if cx == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aP = Fn8893(m, ao)
	a = m.M
	if aP == 0 {
		goto p
	}
	g = aP
	goto v
W:
	cB = m.Env.PyObject_GetAttr(m, g, aQ)
	a = m.M
	c = cB
	goto X
Y:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cC = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[115])))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aV == 0 {
		goto an
	}
	cE = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, d, aU)
	a = m.M
	e = cE
ao:
	if e != 0 {
		goto ap
	}
	z = 0
	R = z
	S = z
	T = z
	U = z
	V = 1986
	W = z
	goto aa
an:
	cF = m.Env.PyObject_GetAttr(m, d, aU)
	a = m.M
	e = cF
	goto ao
ap:
	aW = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[112])))
	ap = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[113])))
	cH = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cG, ap, cH)
	a = m.M
	if A == 0 {
		goto aq
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		h = A
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aX + 1
	h = A
C:
	cL = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[116])))
	cM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if a1 == 0 {
		goto ar
	}
	cN = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, h, a0)
	a = m.M
	f = cN
as:
	aq = 1987
	if f != 0 {
		goto at
	}
	bK = e
	bL = h
	bM = 0
	bN = aq
	goto Z
aq:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto au
	}
	cI = m.G13
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, aY, cJ)
	a = m.M
	if cK == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aZ = Fn8893(m, ap)
	a = m.M
	if aZ == 0 {
		goto A
	}
	h = aZ
	goto C
ar:
	cO = m.Env.PyObject_GetAttr(m, h, a0)
	a = m.M
	f = cO
	goto as
at:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	cP = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[117])))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if a5 == 0 {
		goto av
	}
	cR = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, d, a4)
	a = m.M
	i = cR
aw:
	if i != 0 {
		goto ax
	}
	a6 = 0
	ar = a6
	as = a6
E:
	D = e
	K = ar
	L = f
	N = 0
	O = as
	P = 1988
	Q = 0
	goto x
av:
	cS = m.Env.PyObject_GetAttr(m, d, a4)
	a = m.M
	i = cS
	goto aw
ay:
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c2 = m.G27
	if c1 == c2 {
		goto az
	}
	w = f
	l = 0
	bf = b + 80 | 4
	bg = -2147483648
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	c3 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[118])))
	if n == 0 {
		D = e
		K = i
		L = w
		N = l
		O = j
		P = aq
		Q = k
		goto x
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bh + 1
aB:
	B = m.Env.PyObject_Vectorcall(m, w, bf, bg, n)
	a = m.M
	if l == 0 {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto F
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bs {
		goto J
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bt
	if bt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	if B == 0 {
		ax = e
		ay = aq
		goto w
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = m.G27
	if c4 == c5 {
		goto aC
	}
	by = b + 84
	x = 0
	bz = -2147483646
	C = c
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	bA = Fn8876(m, C, by, bz)
	a = m.M
	if x == 0 {
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bB {
		goto r
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bC
	if bC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto K
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	if bA != 0 {
		F = bA
		goto ab
	}
	goto p
ax:
	cT = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[119])))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if a8 == 0 {
		goto aE
	}
	cV = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, d, a7)
	a = m.M
	j = cV
aF:
	if j != 0 {
		goto aG
	}
	ar = i
	as = 0
	goto E
aE:
	cW = m.Env.PyObject_GetAttr(m, d, a7)
	a = m.M
	j = cW
	goto aF
aG:
	cX = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[120])))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if ba == 0 {
		goto aH
	}
	cZ = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	k = cZ
aI:
	if k != 0 {
		goto ay
	}
	ar = i
	as = j
	goto E
aH:
	c0 = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	k = c0
	goto aI
az:
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bb {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bb + 1
aJ:
	bc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bc {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bc + 1
aK:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto N
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	w = at
	l = au
	bf = b + 80
	bg = 1
	goto aA
aC:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bu {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bu + 1
aL:
	bv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bv {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bv + 1
aM:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto O
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	by = b + 80
	x = aw
	bz = 3
	C = av
	goto aD
}
func Fn9116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b2, b, aq, C, ar, V, as, W, at, X, au, b3, b4, Y, av int32
	var Z, aw, aa, ax, D, b5, b6, b7, b8, b9, ay, az, ab, ac, ca, ad int32
	var ae, l, n, cb, cc, cd, ce, aA, E, aB, aC, cf, af, cg, s, aD int32
	var aE, ch, ci, cj, aF, e, ck, aG, cl, aH, cm, cn, f, F, aI, co int32
	var cp, G, t, aJ, aK, aL, aM, aN, cq, aO, ag, aP, cr, aQ, u, i int32
	var v, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, g, a1, cs, ct, ah int32
	var ai, a2, a3, a4, a5, w, o, a6, a7, c, a8, a9, ba, bb, bc, cu int32
	var aj, cv, x, bd, be, cw, cx, cy, bf, bg, bh, d, bi, cz, cA, bj int32
	var cB, cC, cD, j, cE, bk, cF, bl, cG, cH, p, cI, cJ, ak, al, bm int32
	var bn, bo, bp, y, q, bq, br, cK, cL, H, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, cM, cN, cO, bD, bE, I, J, K, L, bF, bG int32
	var k, r, z, bH, bI, bJ, bK, bL, am, cP, N, an, ao, bM, bN, bO int32
	var h, O, bP, bQ, P, bR, bS, Q, bT, bU, A, R, cQ, cR, cS, S int32
	var bV, bW, T, bX, bY, U, bZ, b0, b1, B int32
	var cT, cU int64
	_, _ = b7, cS
	ap = 0
	b2 = m.G0
	b = b2 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aq = m.G1
	cT = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cU
	if l3 == ap {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto s
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 27185
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, D+122245, b)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bX {
		goto h
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bY
	if bY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bZ {
		goto i
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b0
	if b0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	b1 = m.G1
	Fn8890(m, b1+107211, 2363, b1+2197)
	a = m.M
	B = 0
f:
	m.G0 = b + 96
	return B
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 27185
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, R+122245, b+32)
	a = m.M
	goto d
S:
	A = n + 2
	goto a
T:
	A = n + 3
	goto a
U:
	A = l2 + ac
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E != aB {
		goto V
	}
	aC = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[112])))
	af = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[113])))
	cg = *(*int32)(unsafe.Add(a, uint32(af)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cf, af, cg)
	a = m.M
	if s == 0 {
		goto W
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		e = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aD + 1
	e = s
v:
	ck = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[121])))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aH == 0 {
		goto X
	}
	cm = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, aG)
	a = m.M
	f = cm
Y:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto Z
	}
	if 1073741823 < F {
		goto w
	}
	aI = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	co = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cp = m.G27
	if co != cp {
		goto aa
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ + 1
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aK + 1
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	aN = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cq
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[123])))
	if aO == 0 {
		goto ad
	}
	u = t
	i = aO
	v = G
	aR = b + 80
	aS = 1
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aT + 1
af:
	aU = m.Env.PyObject_Vectorcall(m, v, aR, aS, i)
	a = m.M
	if u == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if aU == 0 {
		goto k
	}
	h = aU
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bP {
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bQ
	if bQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		B = h
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bT {
		B = h
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU
	if bU != 0 {
		B = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	B = h
	goto f
A:
	ay = 3
	az = l2 & ay
	if az == ay {
		ae = l2
		goto ag
	}
	ab = b + 64 + l2<<2
	ac = 0
ah:
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ca == 0 {
		goto U
	}
	ad = ac + 1
	if az^ad != 3 {
		ab = ab + 4
		ac = ad
		goto ah
	}
	ae = l2 + ad
ag:
	if uint32(l2) < 3 {
		goto g
	}
	l = b + 64 + ae<<2
	n = ae
ai:
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if cb == 0 {
		A = n
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if cc != 0 {
		goto aj
	}
	A = n + 1
	goto a
P:
	b8 = m.G1
	b9 = Fn8994(m, l3, ar, b+80, b+64, l2, C, b8+107534)
	a = m.M
	if b9 < 0 {
		goto d
	}
	goto A
s:
	if l2 != 3 {
		goto R
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	goto g
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	b3 = m.G1
	b4 = Fn8994(m, l3, ar, b+80, b+64, l2, C, b3+107534)
	a = m.M
	if b4 < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto A
u:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto t
Q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < as {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	goto u
aj:
	cd = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if cd == 0 {
		goto S
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if ce == 0 {
		goto T
	}
	aA = n + 4
	if aA != 3 {
		l = l + 16
		n = aA
		goto ai
	}
	goto g
n:
	h = 0
	goto b
B:
	bO = m.G1
	Fn8890(m, bO+107211, bN, bO+2197)
	a = m.M
	goto n
k:
	bN = 2369
	goto B
C:
	if 1073741823 < an {
		h = N
		goto b
	}
	bM = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bM
	if bM != 0 {
		h = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	h = N
	goto b
D:
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	N = 0
	an = cP
	ao = am
	goto C
E:
	bL = m.G1
	Fn8890(m, bL+107211, bK, bL+2197)
	a = m.M
	am = c
	goto D
o:
	bK = 2372
	goto E
c:
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto F
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	bJ = m.G1
	Fn8890(m, bJ+107211, z, bJ+2197)
	a = m.M
	if r != 0 {
		am = r
		goto D
	}
	goto n
G:
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		k = I
		r = K
		z = L
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bG
	if bG != 0 {
		k = I
		r = K
		z = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	k = I
	r = K
	z = L
	goto c
p:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = m.G9
	cA = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[124])))
	if bi == cz {
		goto aq
	}
	cB = m.G33
	if bi != cB {
		goto ar
	}
aq:
	cC = Fn9022(m, c, bj)
	a = m.M
	j = cC
as:
	if j != 0 {
		goto at
	}
	k = d
	r = c
	z = 2372
	goto c
au:
	k = f
	r = 0
	z = 2369
	goto c
Z:
	if 1073741823 < F {
		goto H
	}
	bg = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	bh = m.G1
	Fn8890(m, bh+107211, 2369, bh+2197)
	a = m.M
	goto n
ad:
	I = G
	J = t
	K = 0
	L = 2369
	goto G
V:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
av:
	cs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ct = m.G27
	if cs == ct {
		goto aw
	}
	w = g
	o = 0
	a6 = b + 84
	a7 = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	c = Fn8876(m, w, a6, a7)
	a = m.M
	if o == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto I
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if c != 0 {
		goto ay
	}
	bN = 2371
	goto B
W:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto az
	}
	ch = m.G13
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, aE, ci)
	a = m.M
	if cj == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	aF = Fn8893(m, af)
	a = m.M
	if aF == 0 {
		goto k
	}
	e = aF
	goto v
X:
	cn = m.Env.PyObject_GetAttr(m, e, aG)
	a = m.M
	f = cn
	goto Y
aa:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	aP = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cr
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[123])))
	if aQ == ag {
		goto au
	}
	u = ag
	i = aQ
	v = f
	aR = b + 84
	aS = -2147483648
	goto ae
aw:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a2 + 1
aA:
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a3 + 1
aB:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto J
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	w = ah
	o = ai
	a6 = b + 80
	a7 = 2
	goto ax
ay:
	bc = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[112])))
	aj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[125])))
	cv = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cu, aj, cv)
	a = m.M
	if x == 0 {
		goto aC
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bd {
		d = x
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bd + 1
	d = x
	goto p
aC:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto aD
	}
	cw = m.G13
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, be, cx)
	a = m.M
	if cy == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bf = Fn8893(m, aj)
	a = m.M
	if bf != 0 {
		d = bf
		goto p
	}
	goto o
ar:
	cD = m.Env.PyObject_GetItem(m, c, bj)
	a = m.M
	j = cD
	goto as
at:
	cE = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[126])))
	cF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if bl == 0 {
		goto aE
	}
	cG = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, E, bk)
	a = m.M
	p = cG
aF:
	if p != 0 {
		goto aG
	}
	I = d
	J = j
	K = c
	L = 2372
	goto G
aE:
	cH = m.Env.PyObject_GetAttr(m, E, bk)
	a = m.M
	p = cH
	goto aF
aG:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = m.G27
	if cI == cJ {
		goto aH
	}
	y = d
	q = 0
	bq = b + 80 | 4
	br = -2147483645
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cL
	H = Fn8876(m, y, bq, br)
	a = m.M
	if q == 0 {
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto r
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	if H == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	bC = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[128])))
	cN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[122])))
	cO = m.Env.PyObject_SetItem(m, c, cM, cN)
	a = m.M
	if 0 <= cO {
		goto aJ
	}
	bK = 2373
	goto E
aH:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bm {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bm + 1
aK:
	bn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bn {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bn + 1
aL:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto O
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	y = ak
	q = al
	bq = b + 80
	br = 4
	goto aI
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bD <= 1073741823) {
		h = c
		goto b
	}
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	N = c
	an = bE
	ao = c
	goto C
}
func Fn9118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b2, b, aq, C, ar, V, as, W, at, X, au, b3, b4, Y, av int32
	var Z, aw, aa, ax, D, b5, b6, b7, b8, b9, ay, az, ab, ac, ca, ad int32
	var ae, l, n, cb, cc, cd, ce, aA, E, aB, aC, cf, af, cg, s, aD int32
	var aE, ch, ci, cj, aF, e, ck, aG, cl, aH, cm, cn, f, F, aI, co int32
	var cp, G, t, aJ, aK, aL, aM, aN, cq, aO, ag, aP, cr, aQ, u, i int32
	var v, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, g, a1, cs, ct, ah int32
	var ai, a2, a3, a4, a5, w, o, a6, a7, c, a8, a9, ba, bb, bc, cu int32
	var aj, cv, x, bd, be, cw, cx, cy, bf, bg, bh, d, bi, cz, cA, bj int32
	var cB, cC, cD, j, cE, bk, cF, bl, cG, cH, p, cI, cJ, ak, al, bm int32
	var bn, bo, bp, y, q, bq, br, cK, cL, H, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, cM, cN, cO, bD, bE, I, J, K, L, bF, bG int32
	var k, r, z, bH, bI, bJ, bK, bL, am, cP, N, an, ao, bM, bN, bO int32
	var h, O, bP, bQ, P, bR, bS, Q, bT, bU, A, R, cQ, cR, cS, S int32
	var bV, bW, T, bX, bY, U, bZ, b0, b1, B int32
	var cT, cU int64
	_, _ = b7, cS
	ap = 0
	b2 = m.G0
	b = b2 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aq = m.G1
	cT = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cU
	if l3 == ap {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto s
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 27185
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, D+122245, b)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bX {
		goto h
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bY
	if bY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bZ {
		goto i
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b0
	if b0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	b1 = m.G1
	Fn8890(m, b1+107326, 2382, b1+2197)
	a = m.M
	B = 0
f:
	m.G0 = b + 96
	return B
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 27185
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, R+122245, b+32)
	a = m.M
	goto d
S:
	A = n + 2
	goto a
T:
	A = n + 3
	goto a
U:
	A = l2 + ac
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E != aB {
		goto V
	}
	aC = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[112])))
	af = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[113])))
	cg = *(*int32)(unsafe.Add(a, uint32(af)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cf, af, cg)
	a = m.M
	if s == 0 {
		goto W
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		e = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aD + 1
	e = s
v:
	ck = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[121])))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aH == 0 {
		goto X
	}
	cm = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, aG)
	a = m.M
	f = cm
Y:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto Z
	}
	if 1073741823 < F {
		goto w
	}
	aI = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	co = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cp = m.G27
	if co != cp {
		goto aa
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ + 1
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aK + 1
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	aN = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cq
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[123])))
	if aO == 0 {
		goto ad
	}
	u = t
	i = aO
	v = G
	aR = b + 80
	aS = 1
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aT + 1
af:
	aU = m.Env.PyObject_Vectorcall(m, v, aR, aS, i)
	a = m.M
	if u == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if aU == 0 {
		goto k
	}
	h = aU
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bP {
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bQ
	if bQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		B = h
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bT {
		B = h
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU
	if bU != 0 {
		B = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	B = h
	goto f
A:
	ay = 3
	az = l2 & ay
	if az == ay {
		ae = l2
		goto ag
	}
	ab = b + 64 + l2<<2
	ac = 0
ah:
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ca == 0 {
		goto U
	}
	ad = ac + 1
	if az^ad != 3 {
		ab = ab + 4
		ac = ad
		goto ah
	}
	ae = l2 + ad
ag:
	if uint32(l2) < 3 {
		goto g
	}
	l = b + 64 + ae<<2
	n = ae
ai:
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if cb == 0 {
		A = n
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if cc != 0 {
		goto aj
	}
	A = n + 1
	goto a
P:
	b8 = m.G1
	b9 = Fn8994(m, l3, ar, b+80, b+64, l2, C, b8+107534)
	a = m.M
	if b9 < 0 {
		goto d
	}
	goto A
s:
	if l2 != 3 {
		goto R
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	goto g
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	b3 = m.G1
	b4 = Fn8994(m, l3, ar, b+80, b+64, l2, C, b3+107534)
	a = m.M
	if b4 < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto A
u:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto t
Q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < as {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	goto u
aj:
	cd = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if cd == 0 {
		goto S
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if ce == 0 {
		goto T
	}
	aA = n + 4
	if aA != 3 {
		l = l + 16
		n = aA
		goto ai
	}
	goto g
n:
	h = 0
	goto b
B:
	bO = m.G1
	Fn8890(m, bO+107326, bN, bO+2197)
	a = m.M
	goto n
k:
	bN = 2388
	goto B
C:
	if 1073741823 < an {
		h = N
		goto b
	}
	bM = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bM
	if bM != 0 {
		h = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	h = N
	goto b
D:
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	N = 0
	an = cP
	ao = am
	goto C
E:
	bL = m.G1
	Fn8890(m, bL+107326, bK, bL+2197)
	a = m.M
	am = c
	goto D
o:
	bK = 2391
	goto E
c:
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto F
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	bJ = m.G1
	Fn8890(m, bJ+107326, z, bJ+2197)
	a = m.M
	if r != 0 {
		am = r
		goto D
	}
	goto n
G:
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		k = I
		r = K
		z = L
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bG
	if bG != 0 {
		k = I
		r = K
		z = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	k = I
	r = K
	z = L
	goto c
p:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = m.G9
	cA = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[124])))
	if bi == cz {
		goto aq
	}
	cB = m.G33
	if bi != cB {
		goto ar
	}
aq:
	cC = Fn9022(m, c, bj)
	a = m.M
	j = cC
as:
	if j != 0 {
		goto at
	}
	k = d
	r = c
	z = 2391
	goto c
au:
	k = f
	r = 0
	z = 2388
	goto c
Z:
	if 1073741823 < F {
		goto H
	}
	bg = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	bh = m.G1
	Fn8890(m, bh+107326, 2388, bh+2197)
	a = m.M
	goto n
ad:
	I = G
	J = t
	K = 0
	L = 2388
	goto G
V:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
av:
	cs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ct = m.G27
	if cs == ct {
		goto aw
	}
	w = g
	o = 0
	a6 = b + 84
	a7 = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	c = Fn8876(m, w, a6, a7)
	a = m.M
	if o == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto I
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if c != 0 {
		goto ay
	}
	bN = 2390
	goto B
W:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto az
	}
	ch = m.G13
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, aE, ci)
	a = m.M
	if cj == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	aF = Fn8893(m, af)
	a = m.M
	if aF == 0 {
		goto k
	}
	e = aF
	goto v
X:
	cn = m.Env.PyObject_GetAttr(m, e, aG)
	a = m.M
	f = cn
	goto Y
aa:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	aP = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cr
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[123])))
	if aQ == ag {
		goto au
	}
	u = ag
	i = aQ
	v = f
	aR = b + 84
	aS = -2147483648
	goto ae
aw:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a2 + 1
aA:
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a3 + 1
aB:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto J
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	w = ah
	o = ai
	a6 = b + 80
	a7 = 2
	goto ax
ay:
	bc = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[112])))
	aj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[125])))
	cv = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cu, aj, cv)
	a = m.M
	if x == 0 {
		goto aC
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bd {
		d = x
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bd + 1
	d = x
	goto p
aC:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto aD
	}
	cw = m.G13
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, be, cx)
	a = m.M
	if cy == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bf = Fn8893(m, aj)
	a = m.M
	if bf != 0 {
		d = bf
		goto p
	}
	goto o
ar:
	cD = m.Env.PyObject_GetItem(m, c, bj)
	a = m.M
	j = cD
	goto as
at:
	cE = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[126])))
	cF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if bl == 0 {
		goto aE
	}
	cG = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, E, bk)
	a = m.M
	p = cG
aF:
	if p != 0 {
		goto aG
	}
	I = d
	J = j
	K = c
	L = 2391
	goto G
aE:
	cH = m.Env.PyObject_GetAttr(m, E, bk)
	a = m.M
	p = cH
	goto aF
aG:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = m.G27
	if cI == cJ {
		goto aH
	}
	y = d
	q = 0
	bq = b + 80 | 4
	br = -2147483645
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cL
	H = Fn8876(m, y, bq, br)
	a = m.M
	if q == 0 {
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto r
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	if H == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	bC = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[128])))
	cN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[129])))
	cO = m.Env.PyObject_SetItem(m, c, cM, cN)
	a = m.M
	if 0 <= cO {
		goto aJ
	}
	bK = 2392
	goto E
aH:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bm {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bm + 1
aK:
	bn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bn {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bn + 1
aL:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto O
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	y = ak
	q = al
	bq = b + 80
	br = 4
	goto aI
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bD <= 1073741823) {
		h = c
		goto b
	}
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	N = c
	an = bE
	ao = c
	goto C
}
func Fn10383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, cc, b, g, V, aq, W, X, ar, Y, as, Z, at, aa, au, ab int32
	var av, cd, ce, aw, u, ax, ac, ay, cf, az, cg, aA, ad, aB, ch, aC int32
	var ci, aD, ae, aE, cj, aF, ck, aG, af, cl, v, cm, cn, co, w, aH int32
	var aI, f, x, aJ, aK, y, aL, aM, aN, z, aO, aP, aQ, aR, A, aS int32
	var ag, ah, ai, aj, ak, aT, B, aU, al, cp, aV, cq, aW, am, cr, aX int32
	var cs, aY, an, ct, aZ, cu, a0, C, D, E, F, l, cv, cw, cx, q int32
	var cy, a1, a2, a3, cz, cA, cB, i, a4, a5, a6, G, ao, cC, cD, cE int32
	var a7, a8, cF, cG, h, a9, ba, cH, bb, cI, bc, cJ, cK, e, bd, be int32
	var bf, cL, n, bg, cM, cN, c, bh, bi, bj, bk, bl, cO, cP, cQ, cR int32
	var cS, cT, cU, H, bm, bn, cV, I, bo, bp, bq, d, cW, br, cX, bs int32
	var cY, cZ, bt, c0, c1, c2, c3, bu, J, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, o, bE, bF, bG, K, ap, bH, bI, j, k, bJ, bK, bL, bM int32
	var p, bN, r, L, bO, bP, N, bQ, bR, O, bS, bT, P, bU, bV, Q int32
	var bW, bX, bY, bZ, R, b0, b1, S, b2, b3, T, b4, b5, U, b6, b7 int32
	var b8, b9, ca, s int32
	var cb, c4, c5, c6 int64
	_, _, _ = co, cy, cB
	t = 0
	cc = m.G0
	b = cc - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == t {
		s = t
		goto d
	}
	V = m.G1
	c4 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c6
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto h
	}
	if W == 0 {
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
		goto w
	case 4:
		goto x
	case 5:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 92332
	cy = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto T
	}
	a1 = q + 6388
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	if l2 < 1 {
		goto V
	}
	a2 = 5
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	if l2 < 1 {
		goto X
	}
	a3 = q + 27185
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, q+122245, b)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b0 {
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b1
	if b1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b2 {
		goto j
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b3
	if b3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b4 {
		goto k
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b5
	if b5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if U == 0 {
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b6 {
		goto l
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b7
	if b7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= b8 {
		goto y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b9
	if b9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	ca = m.G1
	Fn10279(m, ca+86890, 31, ca+1946)
	a = m.M
	s = t
d:
	m.G0 = b + 128
	return s
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bO {
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bQ {
		goto o
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bR
	if bR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bS {
		goto p
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bT
	if bT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		goto q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bU {
		goto q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bV
	if bV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Q == 0 {
		goto r
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bW {
		goto r
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bX
	if bX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= bY {
		s = r
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		s = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = r
	goto d
a:
	bN = m.G1
	Fn10279(m, bN+86890, p, bN+1946)
	a = m.M
	r = 0
	goto m
Z:
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a4 + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	a5 = b + 100
	a6 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[133])))
	ao = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[134])))
	if ao != cC {
		goto ab
	}
	a7 = 24
ac:
	a8 = *(*int32)(unsafe.Add(a, uint32(G+a7)))
	if a8 == 0 {
		goto z
	}
	cF = m.T0[a8].(func(*base.Module, int32, int32, int32, int32) int32)(m, G, a5, -2147483646, 0)
	a = m.M
	h = cF
ad:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	if h != 0 {
		goto ae
	}
	p = 40
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto Z
	}
	cv = m.G1
	cw = m.G6
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	m.Env.PyErr_SetString(m, cx, cv+50908)
	a = m.M
	p = 40
	goto a
s:
	f = 0
	switch l2 + -1 {
	case 0:
		ag = f
		ah = f
		ai = f
		aj = f
		goto B
	case 1:
		aP = f
		aQ = f
		aR = f
		goto C
	case 2:
		aM = f
		aN = f
		goto D
	case 3:
		aK = f
		goto E
	case 4:
		goto af
	default:
		goto S
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if w == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto e
t:
	cd = m.G1
	ce = Fn10384(m, l3, l1+l2<<2, b+96, g, b+64, l2, W, cd+92332, 1)
	a = m.M
	if ce < 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aw != 0 {
		ac = aw
		goto ag
	}
	u = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	ac = u
ag:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay != 0 {
		ad = ay
		goto ai
	}
	cf = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < az {
		goto aj
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = az + 1
aj:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	ad = aA
ai:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB != 0 {
		ae = aB
		goto ak
	}
	ch = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aC {
		goto al
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = aC + 1
al:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	ae = aD
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aE != 0 {
		af = aE
		goto am
	}
	cj = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < aF {
		goto an
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = aF + 1
an:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	af = aG
am:
	if l2 != 0 {
		C = ad
		D = ac
		E = ae
		F = af
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cl != 0 {
		C = ad
		D = ac
		E = ae
		F = af
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 122704
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, v+122245, b+32)
	a = m.M
	goto h
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	goto t
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	goto u
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	goto v
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	goto w
R:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	goto x
B:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aT {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	if ah != 0 {
		al = ah
		goto au
	}
	B = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aU + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	al = B
au:
	if ag != 0 {
		am = ag
		goto aw
	}
	cp = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aV {
		goto ax
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aV + 1
ax:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	am = aW
aw:
	if ai != 0 {
		an = ai
		goto ay
	}
	cr = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aX {
		goto az
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = aX + 1
az:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	an = aY
ay:
	if aj != 0 {
		C = am
		D = al
		E = an
		F = aj
		goto f
	}
	ct = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aZ {
		goto aA
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aZ + 1
aA:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	C = am
	D = al
	E = an
	F = a0
	goto f
C:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	ag = aR
	ah = A
	ai = aQ
	aj = aP
	goto B
D:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aO + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aP = aM
	aQ = aN
	aR = z
	goto C
E:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	aM = aK
	aN = y
	goto D
af:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	aK = x
	goto E
T:
	a1 = q + 6849
	goto U
V:
	a2 = 1
	goto W
X:
	a3 = q + 122704
	goto Y
z:
	cG = m.Env.PyObject_VectorcallDict(m, G, a5, int32(-2147483646), int32(0))
	a = m.M
	h = cG
	goto ad
ab:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+85)))
	if cD&8 == 0 {
		goto z
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	a7 = cE
	goto ac
ae:
	cH = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[135])))
	cI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if bc == 0 {
		goto aF
	}
	cJ = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, h, bb)
	a = m.M
	e = cJ
aG:
	if e == 0 {
		o = h
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bf + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	cL = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[136])))
	if n == 0 {
		bl = i
		goto aI
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bg + 1
aJ:
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[137])))
	c = m.Env.PyObject_VectorcallMethod(m, cN, b+96, int32(-2147483646), n)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	if c != 0 {
		goto aK
	}
	bl = 0
aI:
	j = 41
	k = bl
g:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto I
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	if k == 0 {
		p = j
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		p = j
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		p = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = j
	goto a
aF:
	cK = m.Env.PyObject_GetAttr(m, h, bb)
	a = m.M
	e = cK
	goto aG
J:
	ap = 0
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		j = K
		k = ap
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		j = K
		k = ap
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = K
	k = ap
	goto g
K:
	K = 41
	goto J
b:
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bE {
		goto L
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bF
	if bF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	bG = 40
	if e != 0 {
		j = bG
		k = 0
		goto g
	}
	p = bG
	goto a
aK:
	cO = m.G5
	if c == cO {
		cP = m.G1
		cQ = m.G10
		cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
		m.Env.PyErr_SetString(m, cR, cP+61584)
		a = m.M
		goto K
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = m.G9
	if cS != cT {
		goto aL
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if cU != 1 {
		goto aM
	}
	d = c
c:
	cW = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[138])))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(cX)+64))
	if bs == 0 {
		goto aN
	}
	cY = m.G1
	cZ = m.Env.Py_EnterRecursiveCall(m, cY+12537)
	a = m.M
	if cZ != 0 {
		o = d
		goto b
	}
	bt = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, e, br, d)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bt != 0 {
		J = bt
		goto M
	}
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 != 0 {
		o = d
		goto b
	}
	c1 = m.G1
	c2 = m.G16
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	m.Env.PyErr_SetString(m, c3, c1+50997)
	a = m.M
	o = d
	goto b
N:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = bq
	goto c
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	cV = m.G9
	I = Fn10267(m, cV, b+100, -2147483647)
	a = m.M
	if I != 0 {
		goto aO
	}
	K = 40
	goto J
aM:
	H = m.Env.PyDict_Copy(m, c)
	a = m.M
	if H == 0 {
		goto K
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		d = H
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn == 0 {
		bq = H
		goto N
	}
	d = H
	goto c
aO:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		d = I
		goto c
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		d = I
		goto c
	}
	bq = I
	goto N
M:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto O
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto P
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bz {
		goto Q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bA
	if bA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		r = bB
		goto m
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	r = bD
	goto m
aN:
	bu = m.Env.PyObject_Call(m, e, br, d)
	a = m.M
	if bu == 0 {
		o = d
		goto b
	}
	J = bu
	goto M
}
