//go:build !arm64 && !amd64

package p92

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p91"
	"unsafe"
)

func Fn567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, ct, b, aq, ab, ac, ar, ad, as, ae, at, cu, cv, au, cw, av int32
	var cx, aw, H, cy, af, cz, I, ax, ag, ah, ay, ai, az, cA, aA, cB int32
	var aB, D, cC, aC, aD, cD, cE, cF, E, l, cG, u, aj, k, cH, cI int32
	var aE, cJ, cK, h, aF, aG, aH, cL, aI, aJ, n, cM, aK, aL, cN, cO int32
	var aM, c, cP, aN, aO, o, aP, aQ, aR, J, cQ, p, aS, cR, K, ak int32
	var aT, aU, aV, aW, F, v, aX, aY, aZ, g, a0, a1, a2, a3, a4, a5 int32
	var a6, L, cS, al, q, cT, a7, am, a8, an, a9, cU, r, d, e, ba int32
	var cV, cW, N, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, cX int32
	var bn, cY, bo, cZ, bp, i, w, x, y, c0, bq, c1, c2, c3, br, c4 int32
	var c5, c6, c7, f, bs, bt, bu, bv, c8, c9, da, db, dc, ao, bw, bx int32
	var dd, O, s, by, P, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, Q, bO, bP, bQ, bR, bS, bT, bU, de, df, bV, dg int32
	var dh, di, dj, z, bW, bX, bY, bZ, b0, dk, dl, ap, b1, b2, t, A int32
	var j, R, b3, b4, S, b5, b6, b7, b8, b9, ca, cb, cc, B, C, cd int32
	var ce, T, cf, cg, U, ch, ci, V, cj, ck, cl, W, dm, dn, do, X int32
	var cm, cn, Y, co, cp, Z, cq, cr, cs, G int32
	var dp, dq int64
	_, _, _ = cC, cF, do
	aa = 0
	ct = m.G0
	b = ct - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aq = m.G1
	dp = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dq
	if l3 == aa {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto g
	}
	if ab == 0 {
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
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 72650
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 27635
	cC = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ac
	}
	aC = D + 6745
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 2 {
		goto ae
	}
	aD = 3
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	cD = m.G15
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, D+124861, b)
	a = m.M
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y == 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < co {
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp
	if cp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z == 0 {
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto i
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	cs = m.G1
	Fn435(m, cs+72608, 247, cs+2336)
	a = m.M
	G = 0
f:
	m.G0 = b + 112
	return G
g:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		goto e
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	if cn != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 72650
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 27635
	dm = m.G15
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, W+124861, b+32)
	a = m.M
	goto g
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	aj = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	cH = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cI
	if k == u {
		t = u
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aE + 1
ag:
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[5])))
	h = m.Env.PyObject_Vectorcall(m, cK, b+80|4, int32(-2147483647), k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto H
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	if h == aH {
		t = u
		goto a
	}
	cL = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[6])))
	n = m.Env.X_PyType_Lookup(m, aI, aJ)
	a = m.M
	if n == 0 {
		goto ah
	}
	cM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cM)+136))
	if aK != 0 {
		goto ai
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		c = n
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aL + 1
	c = n
I:
	cP = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[7])))
	o = m.Env.X_PyType_Lookup(m, aN, aO)
	a = m.M
	if o == 0 {
		goto aj
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+136))
	if aQ != 0 {
		goto ak
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aR + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	p = o
	aS = aP
am:
	cR = m.G12
	if aS == cR {
		goto an
	}
	F = p
	v = 0
	aX = b + 84
	aY = -2147483648
ao:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	g = Fn445(m, F, aX, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	if v == aZ {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		goto J
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a3
	if a3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	if g == a4 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(L)+92))
	al = cS
ap:
	q = *(*int32)(unsafe.Add(a, uint32(al)))
	if q == 0 {
		goto aq
	}
	cT = m.G5
	if q != cT {
		goto ar
	}
aq:
	a7 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if a7 != 0 {
		al = a7
		goto ap
	}
	am = 0
	r = am
	d = am
	e = am
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ba + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	N = m.Env.PyObject_VectorcallMethod(m, cW, b+80, int32(-2147483645), int32(0))
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	if N == bd {
		goto au
	}
	be = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < be {
		goto M
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bf
	if bf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
M:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	if e == bg {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto m
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if d == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	cX = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[9])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cY)+64))
	if bo != 0 {
		goto av
	}
	cZ = m.Env.PyObject_Call(m, c, bn, int32(0))
	a = m.M
	z = cZ
N:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto O
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	if z != 0 {
		goto aw
	}
	A = g
	j = 0
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R == 0 {
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b3 {
		goto o
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b4
	if b4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S == 0 {
		goto p
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b5 {
		goto p
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b6
	if b6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b7 {
		goto q
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b8
	if b8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	b9 = m.G1
	Fn435(m, b9+72608, 255, b9+2336)
	a = m.M
	B = 0
	C = A
P:
	if C == 0 {
		goto r
	}
	cd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cd {
		goto r
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ce
	if ce != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 0 {
		goto s
	}
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		goto s
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cg
	if cg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U == 0 {
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		goto t
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ci
	if ci != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		G = B
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cj {
		G = B
		goto f
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ck
	if ck != 0 {
		G = B
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	G = B
	goto f
C:
	switch l2 + -2 {
	case 0:
		ag = aa
		goto Q
	case 1:
		goto ax
	default:
		goto ab
	}
D:
	cu = m.G1
	cv = Fn540(m, l3, l1+l2<<2, b+80, b+64, l2, ab, cu+72650)
	a = m.M
	if cv < 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au != 0 {
		H = au
		goto ay
	}
	cw = m.G18
	av = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < av {
		goto az
	}
	cx = m.G18
	*(*int32)(unsafe.Add(a, uint32(cx))) = av + 1
az:
	aw = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	H = aw
ay:
	if 1 < uint32(l2) {
		E = H
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cy == 0 {
		cl = l2
		goto G
	}
	af = l2 + 1
	if af == 2 {
		E = H
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b+64+af<<2)))
	if cz == 0 {
		cl = af
		goto G
	}
	E = H
	goto c
E:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < at {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = at + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	goto D
F:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < as {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = as + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	goto E
aa:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ar {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ar + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	goto F
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ay {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ay + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < az {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = az + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	if ag != 0 {
		E = ag
		goto c
	}
	cA = m.G18
	aA = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aA {
		goto aF
	}
	cB = m.G18
	*(*int32)(unsafe.Add(a, uint32(cB))) = aA + 1
aF:
	aB = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	E = aB
	goto c
ax:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ax {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ax + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	ag = I
	goto Q
ac:
	aC = D + 7219
	goto ad
ae:
	aD = 2
	goto af
b:
	ca = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < cb {
		B = ca
		C = g
		goto P
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = cb + 1
	B = cc
	C = g
	goto P
a:
	A = 0
	j = t
	goto d
ai:
	aM = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, n, h, aI)
	a = m.M
	if aM != 0 {
		c = aM
		goto I
	}
	t = 0
	goto a
ah:
	cN = m.G4
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	m.Env.PyErr_SetObject(m, cO, aJ)
	a = m.M
	t = 0
	goto a
k:
	ap = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		t = ap
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		t = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = ap
	goto a
aj:
	dk = m.G4
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	m.Env.PyErr_SetObject(m, dl, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto k
ak:
	J = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, o, h, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	if J == 0 {
		goto k
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	p = J
	aS = cQ
	goto am
an:
	K = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aT {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT + 1
aH:
	aU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aU {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aU + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto R
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	F = K
	v = ak
	aX = b + 80
	aY = 1
	goto ao
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a8 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a8 + 1
aJ:
	an = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a9 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a9 + 1
aK:
	cU = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	r = q
	d = cU
	e = an
	goto as
S:
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto b
av:
	de = m.G1
	df = m.Env.Py_EnterRecursiveCall(m, de+12782)
	a = m.M
	if df != 0 {
		goto T
	}
	bV = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, c, bn, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bV != 0 {
		z = bV
		goto N
	}
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg != 0 {
		goto T
	}
	dh = m.G1
	di = m.G20
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	m.Env.PyErr_SetString(m, dj, dh+51519)
	a = m.M
T:
	z = 0
	goto N
au:
	bp = m.G1
	Fn435(m, bp+72608, 256, bp+2336)
	a = m.M
	Fn436(m, L, b+100, b+108, b+104)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	y = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if y == 0 {
		s = i
		goto u
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(c0)+64))
	if bq != 0 {
		goto aL
	}
	c1 = m.Env.PyObject_Call(m, c, y, int32(0))
	a = m.M
	f = c1
U:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto V
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		goto W
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	if f == 0 {
		s = i
		goto u
	}
	c8 = m.G18
	if f == c8 {
		goto X
	}
	c9 = m.G17
	if f == c9 {
		goto X
	}
	da = m.G5
	if f != da {
		goto aM
	}
X:
	db = m.G18
	ao = base.B2i32(f == db)
aN:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto Y
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	if ao < 0 {
		s = i
		goto u
	}
	if ao != 0 {
		goto aO
	}
	dd = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn474(m, dd, i, w, x)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	s = O
u:
	by = *(*int32)(unsafe.Add(a, uint32(L)+92))
	P = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = r
	if P == 0 {
		goto v
	}
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bz {
		goto v
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bA
	if bA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bB {
		goto w
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	if bC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if d == 0 {
		A = g
		j = s
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		A = g
		j = s
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		A = g
		j = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	A = g
	j = s
	goto d
aO:
	if i == 0 {
		goto x
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto x
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	if bG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	if w == bH {
		goto y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bI {
		goto y
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bJ
	if bJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	if x == bK {
		goto z
	}
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto z
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bM
	if bM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	bN = *(*int32)(unsafe.Add(a, uint32(L)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = r
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	if Q == bO {
		goto A
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto A
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	if e == 0 {
		goto B
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto B
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if d == 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto b
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU == 0 {
		b0 = d
		goto S
	}
	goto b
aL:
	c2 = m.G1
	c3 = m.Env.Py_EnterRecursiveCall(m, c2+12782)
	a = m.M
	if c3 != 0 {
		goto Z
	}
	br = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, c, y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if br != 0 {
		f = br
		goto U
	}
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 != 0 {
		goto Z
	}
	c5 = m.G1
	c6 = m.G20
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	m.Env.PyErr_SetString(m, c7, c5+51519)
	a = m.M
Z:
	f = 0
	goto U
aM:
	dc = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	ao = dc
	goto aN
aw:
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bY {
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bZ
	if bZ != 0 {
		goto b
	}
	b0 = z
	goto S
}
func Fn887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, cD, b, aE, N, aF, af, aG, ag, aH, ah, aI, cE, cF, ai, aJ int32
	var aj, aK, ak, aL, O, cG, cH, cI, cJ, cK, aM, aN, al, am, cL, an int32
	var ao, v, w, cM, cN, cO, cP, aO, cQ, aP, cR, ap, c, cS, aQ, cT int32
	var cU, o, P, aR, aS, aT, cV, Q, cW, aU, cX, cY, p, aV, cZ, aW int32
	var aX, c0, aY, c1, c2, x, aZ, a0, a1, c3, c4, a2, c5, a3, c6, c7 int32
	var q, a4, a5, a6, f, c8, a7, c9, a8, da, db, g, a9, dc, ba, bb int32
	var dd, B, aq, bc, ar, bd, be, bf, bg, C, bh, as, at, au, de, df int32
	var av, bi, dg, dh, di, dj, aw, dk, dl, D, bj, R, E, bk, bl, bm int32
	var bn, dm, bo, dn, bp, do, dp, h, dq, dr, ds, dt, bq, br, bs, bt int32
	var du, bu, dv, bv, dw, dx, dy, dz, bw, bx, dA, ax, dB, F, by, bz int32
	var dC, dD, dE, bA, j, dF, bB, dG, bC, dH, dI, k, S, bD, dJ, dK int32
	var ay, az, bE, bF, bG, bH, G, y, bI, bJ, dL, dM, T, bK, bL, bM int32
	var bN, bO, bP, dN, bQ, dO, bR, dP, dQ, e, bS, dR, dS, z, aA, bT int32
	var bU, bV, dT, dU, dV, dW, dX, dY, dZ, d0, bW, bX, bY, bZ, d1, A int32
	var l, b0, b1, d2, b2, d3, b3, d4, d5, b4, b5, b6, b7, b8, b9, d6 int32
	var ca, d7, cb, d8, d9, r, ea, cc, cd, ce, cf, cg, U, V, ch, ci int32
	var s, t, u, cj, ck, H, I, W, X, cl, cm, aB, aC, d, cn, n int32
	var i, Y, co, cp, Z, cq, cr, aa, cs, ct, J, ab, eb, ec, ed, ac int32
	var cu, cv, ad, cw, cx, ae, cy, cz, cA, K, L int32
	var ee, ef, eg, eh, cB, cC int64
	var ei float64
	_, _ = cI, ed
	aD = 0
	cD = m.G0
	b = cD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aE = m.G1
	ee = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ef
	if l3 == aD {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto u
	}
	aF = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 71898
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 27635
	cG = m.G15
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, O+124861, b)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cw {
		goto n
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cx
	if cx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cy {
		goto o
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cz
	if cz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	cA = m.G1
	Fn764(m, cA+71855, 206, cA+3943)
	a = m.M
	K = 0
	L = b
g:
	m.G0 = L + 96
	return K
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cu {
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cv
	if cv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 71898
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 27635
	eb = m.G15
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, ab+124861, b+32)
	a = m.M
	goto e
V:
	J = w + 2
	goto b
W:
	J = w + 3
	goto b
X:
	J = l2 + am
	goto b
h:
	cQ = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[12])))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if aQ == 0 {
		goto Y
	}
	cT = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	o = cT
Z:
	if o != 0 {
		goto aa
	}
	d = 207
a:
	cn = m.G1
	Fn764(m, cn+71855, d, cn+3943)
	a = m.M
	n = 0
	i = b
i:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+80))
	if Y == 0 {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < co {
		goto p
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp
	if cp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if Z == 0 {
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto q
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if aa == 0 {
		K = n
		L = i
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cs {
		K = n
		L = i
		goto g
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ct
	if ct != 0 {
		K = n
		L = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	K = n
	L = i
	goto g
x:
	aM = 3
	aN = l2 & aM
	if aN == aM {
		ao = l2
		goto ab
	}
	al = b + 80 + l2<<2
	am = 0
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(al)))
	if cL == 0 {
		goto X
	}
	an = am + 1
	if aN^an != 3 {
		al = al + 4
		am = an
		goto ac
	}
	ao = l2 + an
ab:
	if uint32(l2) < 3 {
		goto h
	}
	v = b + 80 + ao<<2
	w = ao
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if cM == 0 {
		J = w
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cN != 0 {
		goto ae
	}
	J = w + 1
	goto b
S:
	cJ = m.G1
	cK = Fn852(m, l3, aF, b+64, b+80, l2, N, cJ+71898)
	a = m.M
	if cK < 0 {
		goto e
	}
	goto x
u:
	if l2 != 3 {
		goto U
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aK {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aK + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aL {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aL + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	goto h
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	cE = m.G1
	cF = Fn852(m, l3, aF, b+64, b+80, l2, N, cE+71898)
	a = m.M
	if cF < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto x
w:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	goto v
T:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	goto w
ae:
	cO = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cO == 0 {
		goto V
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cP == 0 {
		goto W
	}
	aO = w + 4
	if aO != 3 {
		v = v + 16
		w = aO
		goto ad
	}
	goto h
Y:
	cU = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	o = cU
	goto Z
aa:
	P = 0
	aR = m.Env.PySequence_Contains(m, o, ap)
	a = m.M
	if P <= aR {
		goto al
	}
	s = o
	t = P
	u = 207
j:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		H = t
		I = u
		goto r
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	if ck != 0 {
		H = t
		I = u
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	H = t
	I = u
r:
	if H == 0 {
		d = I
		goto a
	}
	W = H
	X = I
am:
	cl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cl {
		d = X
		goto a
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cm
	if cm != 0 {
		d = X
		goto a
	}
	aB = W
	aC = X
y:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	d = aC
	goto a
al:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aR != 1 {
		goto an
	}
	cW = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[12])))
	if Q == 0 {
		goto ao
	}
	cX = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	p = cX
ap:
	if p != 0 {
		goto aq
	}
	d = 208
	goto a
A:
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		d = V
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ci
	if ci == 0 {
		aB = U
		aC = V
		goto y
	}
	d = V
	goto a
c:
	d6 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[12])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if cb == 0 {
		goto ar
	}
	d8 = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	r = d8
as:
	if r != 0 {
		goto at
	}
	d = 218
	goto a
an:
	c0 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[13])))
	if Q == 0 {
		goto au
	}
	c1 = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	x = c1
av:
	aZ = 209
	if x == 0 {
		d = aZ
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	c3 = m.G5
	if x == c3 {
		goto c
	}
	c4 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[12])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a3 == 0 {
		goto aw
	}
	c6 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, a2)
	a = m.M
	q = c6
ax:
	if q == 0 {
		d = aZ
		goto a
	}
	a4 = m.Env.PyObject_Size(m, q)
	a = m.M
	if a4 != -1 {
		goto ay
	}
	s = q
	t = P
	u = 209
	goto j
ao:
	cY = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	p = cY
	goto ap
aq:
	aV = 0
	cZ = m.Env.PyObject_DelItem(m, p, ap)
	a = m.M
	if !(aV <= cZ) {
		s = p
		t = aV
		u = 208
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
au:
	c2 = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	x = c2
	goto av
aw:
	c7 = m.Env.PyObject_GetAttr(m, c, a2)
	a = m.M
	q = c7
	goto ax
ay:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	f = m.Env.PyLong_FromSsize_t(m, a4)
	a = m.M
	if f == 0 {
		d = 209
		goto a
	}
	c8 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[13])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if a8 == 0 {
		goto az
	}
	da = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, a7)
	a = m.M
	g = da
aA:
	a9 = 209
	if g == 0 {
		s = f
		t = P
		u = a9
		goto j
	}
	dc = m.G5
	if f == dc {
		goto D
	}
	ba = 1
	if f == g {
		E = ba
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dd = m.G26
	if bb != dd {
		goto aB
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if B != aq {
		goto aC
	}
	C = int32(uint32(B) >> 3)
aD:
	if C == 0 {
		E = ba
		goto k
	}
	if C == 1 {
		goto aE
	}
	bh = C<<2 + 8
	as = C
	at = f + bh
	au = g + bh
aF:
	de = *(*int32)(unsafe.Add(a, uint32(at)))
	df = *(*int32)(unsafe.Add(a, uint32(au)))
	av = de - df
	if uint32(as) < 2 {
		D = av
		goto E
	}
	bi = -4
	if av == 0 {
		as = as + -1
		at = at + bi
		au = au + bi
		goto aF
	}
	D = av
E:
	if D != 0 {
		goto aG
	}
	E = 1
k:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto F
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	if E == 0 {
		goto c
	}
	dm = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[14])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bp == 0 {
		goto aH
	}
	do = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, c, bo)
	a = m.M
	h = do
aI:
	if h != 0 {
		goto aJ
	}
	d = 210
	goto a
az:
	db = m.Env.PyObject_GetAttr(m, c, a7)
	a = m.M
	g = db
	goto aA
l:
	E = int32(uint32(R^-1) >> 31)
	goto k
aE:
	dk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	D = dk - dl
	goto E
H:
	if 0 <= aw {
		E = aw
		goto k
	}
	s = f
	t = g
	u = a9
	goto j
D:
	di = m.Env.PyObject_RichCompare(m, f, g, int32(5))
	a = m.M
	dj = Fn866(m, di)
	a = m.M
	aw = dj
	goto H
aB:
	dg = m.G10
	if bb != dg {
		goto D
	}
	dh = Fn888(m, f, g)
	a = m.M
	aw = dh
	goto H
aC:
	bc = 3
	ar = B & bc
	bd = aq & bc
	if !(uint32(ar) <= uint32(bd)) {
		R = -1
		goto l
	}
	if !(uint32(bd) <= uint32(ar)) {
		R = 1
		goto l
	}
	be = 3
	bf = int32(uint32(B) >> (uint(be) % 32))
	bg = (bf - int32(uint32(aq)>>(uint(be)%32))) * (1 - ar)
	if bg != 0 {
		R = bg
		goto l
	}
	C = bf
	goto aD
aG:
	if B&2 != 0 {
		goto aK
	}
	bj = D
aL:
	R = bj
	goto l
aK:
	bj = 0 - D
	goto aL
aH:
	dp = m.Env.PyObject_GetAttr(m, c, bo)
	a = m.M
	h = dp
	goto aI
aJ:
	dq = m.G18
	if h == dq {
		goto I
	}
	dr = m.G17
	if h == dr {
		goto I
	}
	ds = m.G5
	if h != ds {
		goto aM
	}
I:
	dt = m.G18
	br = base.B2i32(h == dt)
aN:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto J
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if br != 0 {
		goto m
	}
	du = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[14])))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dv)+76))
	if bv == 0 {
		goto aO
	}
	dw = m.G18
	dx = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, dw)
	a = m.M
	bw = dx
aP:
	if 0 <= bw {
		goto aQ
	}
	d = 211
	goto a
aM:
	bq = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bq {
		br = bq
		goto aN
	}
	H = h
	I = 210
	goto r
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto K
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	d2 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[15])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(d3)+76))
	if b3 == 0 {
		goto aR
	}
	d4 = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, c, b2, l)
	a = m.M
	b4 = d4
aS:
	if 0 <= b4 {
		goto aT
	}
	U = l
	V = 215
	goto A
d:
	if A != 0 {
		l = A
		goto s
	}
	W = e
	X = 215
	goto am
aU:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bU != 0 {
		goto aV
	}
	bZ = bY
aW:
	d1 = m.Env.PyLong_FromLong(m, bZ+1)
	a = m.M
	A = d1
	goto d
aX:
	if S <= 1073741823 {
		goto aY
	}
	d = 212
	goto a
m:
	dN = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[15])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bR == 0 {
		goto aZ
	}
	dP = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	e = dP
a0:
	if e != 0 {
		goto a1
	}
	d = 215
	goto a
aO:
	dy = m.G18
	dz = m.Env.PyObject_SetAttr(m, c, bu, dy)
	a = m.M
	bw = dz
	goto aP
aQ:
	bx = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[16])))
	ax = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[17])))
	dB = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dA, ax, dB)
	a = m.M
	if F == 0 {
		goto a2
	}
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		j = F
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = by + 1
	j = F
L:
	dF = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[18])))
	dG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bC == 0 {
		goto a3
	}
	dH = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, j, bB)
	a = m.M
	k = dH
a4:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto aX
	}
	if 1073741823 < S {
		goto M
	}
	bD = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	dJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dK = m.G12
	if dJ == dK {
		goto a5
	}
	G = k
	y = 0
	bI = b + 68
	bJ = -2147483647
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dM
	T = Fn757(m, G, bI, bJ)
	a = m.M
	if y == 0 {
		goto t
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bK {
		goto t
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bL
	if bL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bM {
		goto N
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bN
	if bN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	if T != 0 {
		goto a7
	}
	d = 212
	goto a
a2:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto O
	}
	dC = m.G22
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bz, dD)
	a = m.M
	if dE != 0 {
		goto a8
	}
	d = 212
	goto a
O:
	bA = Fn767(m, ax)
	a = m.M
	if bA != 0 {
		j = bA
		goto L
	}
	d = 212
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
a3:
	dI = m.Env.PyObject_GetAttr(m, j, bB)
	a = m.M
	k = dI
	goto a4
a5:
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bE {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bE + 1
a9:
	bF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bF {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bF + 1
ba:
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto P
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	G = ay
	y = az
	bI = b + 64
	bJ = 2
	goto a6
a7:
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto m
aZ:
	dQ = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	e = dQ
	goto a0
a1:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dR = m.G26
	dS = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[20])))
	if bS != dR {
		goto bb
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aA&1 == 0 {
		goto bc
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		l = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bT + 1
	l = z
	goto s
bb:
	dY = m.G10
	if bS != dY {
		goto bd
	}
	ei = *(*float64)(unsafe.Add(a, uint32(e)+8))
	dZ = m.Env.PyFloat_FromDouble(m, base.F64_add(ei, float64(1)))
	a = m.M
	A = dZ
	goto d
bc:
	bU = aA & 2
	bV = int32(uint32(aA) >> 3)
	if bV == 1 {
		goto aU
	}
	if bV != 2 {
		goto be
	}
	eg = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	eh = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	cB = eg<<30 | eh
	if bU != 0 {
		goto bf
	}
	cC = cB
bg:
	dT = m.Env.PyLong_FromLongLong(m, cC+1)
	a = m.M
	A = dT
	goto d
be:
	dU = m.G26
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+48))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, e, z)
	a = m.M
	A = dX
	goto d
bf:
	cC = 0 - cB
	goto bg
bd:
	d0 = m.Env.PyNumber_InPlaceAdd(m, e, z)
	a = m.M
	A = d0
	goto d
aY:
	bW = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	bX = 212
	if bW != 0 {
		d = bX
		goto a
	}
	aB = j
	aC = bX
	goto y
aV:
	bZ = 0 - bY
	goto aW
aR:
	d5 = m.Env.PyObject_SetAttr(m, c, b2, l)
	a = m.M
	b4 = d5
	goto aS
aT:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto Q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	b7 = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < b8 {
		n = b7
		i = b
		goto i
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8 + 1
	n = b9
	i = b
	goto i
ar:
	d9 = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	r = d9
	goto as
at:
	ea = m.Env.PyObject_SetItem(m, r, ap, cR)
	a = m.M
	if !(0 <= ea) {
		U = r
		V = 218
		goto A
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		goto R
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	ce = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < cf {
		n = ce
		i = b
		goto i
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = cf + 1
	n = cg
	i = b
	goto i
}
func Fn968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, u, Q, B, R, C, S, aT, aU, D, T, E, U int32
	var v, aV, aW, aX, aY, aZ, V, F, G, W, a0, X, Y, H, i, j int32
	var a1, a2, a3, a4, Z, aa, a5, a6, a7, I, a8, n, ab, ac, a9, ba int32
	var bb, ad, e, bc, bd, J, K, ae, af, ag, ah, o, ai, k, aj, c int32
	var ak, al, am, an, be, bf, bg, bh, ao, ap, h, aq, ar, bi, L, bj int32
	var p, as, at, bk, bl, bm, au, av, aw, f, bn, bo, N, O, ax, ay int32
	var az, aA, q, aB, aC, l, g, aD, aE, aF, aG, r, aH, d, w, aI int32
	var aJ, x, aK, aL, s, y, bp, bq, br, z, aM, aN, A, aO, aP, aQ int32
	var t int32
	var bs int64
	_, _ = aX, br
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	bs = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	if l3 == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto l
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto m
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 39682
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27635
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, v+124861, b)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aQ = m.G1
	Fn911(m, aQ+39660, 116, aQ+4364)
	a = m.M
	t = 0
f:
	m.G0 = b + 80
	return t
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 39682
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27635
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, y+124861, b+32)
	a = m.M
	goto d
z:
	s = i + 2
	goto c
A:
	s = i + 3
	goto c
g:
	aa = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[23])))
	I = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[24])))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a7, I, a8)
	a = m.M
	if n == 0 {
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		e = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
	e = n
n:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bd = m.G12
	if bc == bd {
		goto C
	}
	o = e
	ai = b + 60
	k = 0
	aj = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	c = Fn906(m, o, ai, aj)
	a = m.M
	if k == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if c == 0 {
		goto a
	}
	be = m.G18
	if c == be {
		goto p
	}
	bf = m.G17
	if c == bf {
		goto p
	}
	bg = m.G5
	if c != bg {
		goto E
	}
p:
	bh = m.G18
	ap = base.B2i32(c == bh)
F:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap == 0 {
		goto G
	}
	if 1073741823 < h {
		goto q
	}
	aq = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ar = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[23])))
	L = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[25])))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bi, L, bj)
	a = m.M
	if p == 0 {
		goto H
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		f = p
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = as + 1
	f = p
r:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = m.G12
	if bn == bo {
		goto I
	}
	q = f
	aB = -2147483647
	aC = b + 60
	l = 0
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	g = Fn906(m, q, aC, aB)
	a = m.M
	if l == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if g == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	if r == 1073741823 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		d = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = g
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		t = d
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		t = d
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		t = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	t = d
	goto f
t:
	V = (2 - l2) & 3
	if V == 0 {
		H = l2
		goto K
	}
	F = l2
	G = b + 72 + l2<<2
	W = V
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a0 == 0 {
		s = F
		goto c
	}
	X = F + 1
	Y = W + -1
	if Y != 0 {
		F = X
		G = G + 4
		W = Y
		goto L
	}
	H = X
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = H
	j = b + 72 + H<<2
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		s = i
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto N
	}
	s = i + 1
	goto c
w:
	aY = m.G1
	aZ = Fn950(m, l3, Q, b+56, b+72, l2, u, aY+39682)
	a = m.M
	if aZ < 0 {
		goto d
	}
	goto t
l:
	if l2 != 2 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto g
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	aT = m.G1
	aU = Fn950(m, l3, Q, b+56, b+72, l2, u, aT+39682)
	a = m.M
	if aU < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
N:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto A
	}
	Z = i + 4
	if Z != 2 {
		i = Z
		j = j + 16
		goto M
	}
	goto g
a:
	aH = m.G1
	Fn911(m, aH+39660, 117, aH+4364)
	a = m.M
	d = 0
	goto b
B:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto S
	}
	a9 = m.G22
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ac, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ad = Fn908(m, I)
	a = m.M
	if ad == 0 {
		goto a
	}
	e = ad
	goto n
C:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
T:
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
U:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	o = J
	ai = b + 56
	k = K
	aj = 2
	goto D
V:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
E:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ao < 0 {
		goto V
	}
	ap = ao
	goto F
G:
	if 1073741823 < h {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = c
	goto b
H:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto W
	}
	bk = m.G22
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, at, bl)
	a = m.M
	if bm == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	au = Fn908(m, L)
	a = m.M
	if au != 0 {
		f = au
		goto r
	}
	goto a
I:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ax + 1
X:
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
Y:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	q = N
	aB = 2
	aC = b + 56
	l = O
	goto J
}
func Fn3097(m *base.Module, l0 int32) int32 {
	a := m.M
	var cc, b, cd, ao, ce, cf, cg, ap, aq, O, W, ar, as, at, au, av int32
	var aw, X, ch, ci, cj, ck, Y, ax, Z, ay, cl, az, aa, cm, aA, cn int32
	var aB, aC, aD, aE, ab, aF, aG, ac, P, ad, ae, aH, co, aI, aJ, Q int32
	var cp, R, cq, aK, aL, aM, aN, aO, af, ag, cr, cs, ct, aP, cu, aQ int32
	var J, aR, aS, aT, aU, cv, cw, aV, cx, cy, cz, cA, ah, cB, cC, cD int32
	var cE, ai, cF, cG, aW, cH, cI, k, aj, cJ, cK, cL, aX, cM, v, cN int32
	var p, aY, cO, aZ, w, cP, cQ, cR, a0, a1, a2, a3, a4, cS, cT, q int32
	var a5, cU, a6, x, cV, cW, cX, a7, a8, a9, ba, S, cY, cZ, c0, c1 int32
	var e, ak, bb, bc, y, bd, z, c2, c3, c4, be, bf, A, c5, c6, c7 int32
	var bg, bh, B, c8, c9, da, bi, bj, bk, bl, db, dc, j, dd, de, df int32
	var dg, bm, bn, bo, bp, bq, br, dh, di, r, bs, dj, bt, C, dk, dl int32
	var dm, bu, bv, bw, bx, by, dn, do, s, bz, dp, bA, D, dq, dr, ds int32
	var bB, bC, bD, bE, dt, du, E, dv, dw, F, bF, bG, bH, dx, dy, dz int32
	var bI, bJ, dA, dB, G, dC, dD, K, H, bK, bL, bM, bN, bO, dE, dF int32
	var dG, bP, bQ, f, T, bR, dH, dI, dJ, bS, dK, dL, dM, bT, dN, dO int32
	var dP, U, dQ, dR, dS, dT, o, dU, L, bU, dV, dW, dX, bV, bW, I int32
	var bX, dY, dZ, d0, bY, bZ, N, al, b0, b1, t, u, g, h, i, b2 int32
	var b3, l, n, b4, b5, b6, c, d, d1, b7, d2, d3, am, b8, V, d4 int32
	var b9, ca, d5, d6, d7, d8, d9, ea, cb, an int32
	_, _ = cl, dU
	cc = m.G0
	b = cc - 256
	m.G0 = b
	cd = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[26])))
	if ao == 0 {
		goto I
	}
	if ao != l0 {
		goto J
	}
	an = 0
i:
	m.G0 = b + 256
	return an
I:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ap {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap + 1
K:
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[26]))) = l0
	O = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[27]))) = O
	W = 0
	if O != 0 {
		goto L
	}
	c = W
	d = 1
a:
	d1 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[26])))
	if b7 == 0 {
		goto M
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[27])))
	if c^1|base.B2i32(d3 == 0) != 0 {
		V = b7
		goto N
	}
	am = m.G1
	Fn3108(m, am+18635, d, am+1847)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[26])))
	if b8 == 0 {
		goto c
	}
	V = b8
N:
	d4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[26]))) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b9 {
		goto c
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ca
	if ca != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
c:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[26])))
	if ea != 0 {
		goto O
	}
	cb = -1
P:
	an = cb
	goto i
J:
	ce = m.G1
	cf = m.G6
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	m.Env.PyErr_SetString(m, cg, ce+119424)
	a = m.M
	an = -1
	goto i
L:
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
Q:
	as = m.G1
	at = m.Env.PyImport_AddModuleRef(m, as+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[28]))) = at
	if at == 0 {
		c = W
		d = 1
		goto a
	}
	au = m.G1
	av = m.Env.PyImport_AddModuleRef(m, au+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[29]))) = av
	if av == 0 {
		c = W
		d = 1
		goto a
	}
	aw = 0
	X = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[26])))
	ci = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[28])))
	cj = m.Env.PyObject_SetAttrString(m, ch, X+95811, ci)
	a = m.M
	if !(aw <= cj) {
		c = aw
		d = 1
		goto a
	}
	ck = m.G7
	Y = *(*int32)(unsafe.Add(a, uint32(ck)))
	if Y&-65536 == 51314688 {
		goto R
	}
	ax = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(Y) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(Y)>>(uint(ax)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z + 18640
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z + 54375
	ay = b + 48
	cl = m.Env.PyOS_snprintf(m, ay, int32(200), Z+72655, b+ax)
	a = m.M
	az = 1
	aa = 0
	cm = m.Env.PyErr_WarnEx(m, aa, ay, az)
	a = m.M
	if cm < aa {
		c = aa
		d = az
		goto a
	}
R:
	aA = 0
	cn = m.G1
	aB = m.Env.PyTuple_New(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[30]))) = aB
	if aB == 0 {
		c = aA
		d = 1
		goto a
	}
	aC = 0
	aD = m.G1
	aE = m.Env.PyBytes_FromStringAndSize(m, aD+125320, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[31]))) = aE
	if aE == 0 {
		c = aC
		d = 1
		goto a
	}
	ab = 0
	aF = m.G1
	aG = m.Env.PyUnicode_FromStringAndSize(m, aF+125320, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[32]))) = aG
	if aG == ab {
		c = ab
		d = 1
		goto a
	}
	ac = 0
	P = ac
	ad = ac
	ae = ac
S:
	aH = m.G1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aH+270224+P))))
	aI = co & 63
	aJ = 0
	Q = m.Env.PyUnicode_DecodeUTF8(m, aH+270432+ad, aI, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	if Q == aJ {
		R = Q
		goto j
	}
	if uint32(ae) < 4 {
		R = Q
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	R = cp
j:
	if R != 0 {
		goto T
	}
	c = 0
	d = 1
	goto a
U:
	aM = m.G1
	aN = m.Env.PyBytes_FromStringAndSize(m, aM+270432+aK, int32(117))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[33]))) = aN
	aO = 1
	af = 0
	if aN == af {
		c = af
		d = aO
		goto a
	}
	ag = 96
V:
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr+975044+ag)))
	ct = m.Env.PyObject_Hash(m, cs)
	a = m.M
	if ct == -1 {
		c = af
		d = aO
		goto a
	}
	aP = ag + 4
	if aP != 300 {
		ag = aP
		goto V
	}
	cu = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = cu
	aQ = 1
	J = m.Env.PyTuple_Pack(m, aQ, b)
	a = m.M
	if J == 0 {
		goto W
	}
	aR = m.G1
	aS = Fn3098(m, 0, aR+813648, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[34]))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aT {
		aV = aS
		goto X
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aU
	if aU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[34])))
	aV = cw
X:
	if aV != 0 {
		goto k
	}
W:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto k
	}
	c = aQ
	d = 1
	goto a
T:
	cq = m.G1
	*(*int32)(unsafe.Add(a, uint32(cq+975044+P+96))) = R
	aK = ad + aI
	aL = ae + 1
	if aL != 50 {
		P = P + 4
		ad = aK
		ae = aL
		goto S
	}
	goto U
k:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy != 0 {
		goto d
	}
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[35])))
	if cA == 0 {
		goto Z
	}
	ah = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[26])))
	cC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[36])))
	cD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[37])))
	cE = m.Env.PyObject_SetAttr(m, cB, cC, cD)
	a = m.M
	if cE < 0 {
		goto d
	}
Z:
	ai = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ai == 0 {
		goto d
	}
	cF = m.G1
	cG = m.Env.PyDict_GetItemString(m, ai, cF+18640)
	a = m.M
	if cG != 0 {
		goto aa
	}
	aW = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[26])))
	cI = m.Env.PyDict_SetItemString(m, ai, aW+18640, cH)
	a = m.M
	if cI < 0 {
		goto d
	}
aa:
	k = m.G1
	aj = m.G16
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38]))) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39]))) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40]))) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41]))) = k + 975336
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42]))) = k + 975304
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43]))) = k + 975256
	cJ = Fn3099(m)
	a = m.M
	if cJ < 0 {
		goto d
	}
	cK = Fn3100(m)
	a = m.M
	if cK < 0 {
		goto d
	}
	cL = Fn3101(m)
	a = m.M
	if cL < 0 {
		goto d
	}
	aX = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cM
	v = 1
	cN = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[45])))
	p = Fn3102(m, cN, b+48, v)
	a = m.M
	if p != 0 {
		goto ab
	}
	c = v
	d = 4
	goto a
d:
	b6 = 1
	c = b6
	d = b6
	goto a
ab:
	aY = 4
	cO = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[44])))
	w = Fn3103(m, p, aZ)
	a = m.M
	if w == 0 {
		t = p
		u = aY
		goto e
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[27])))
	cR = m.Env.PyDict_SetItem(m, cQ, aZ, w)
	a = m.M
	if cR < 0 {
		g = p
		h = aY
		i = w
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	a4 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[47])))
	q = Fn3102(m, cT, b+48, 1)
	a = m.M
	if q != 0 {
		goto ac
	}
	c = 1
	d = 5
	goto a
f:
	b4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b4 {
		c = v
		d = l
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		c = v
		d = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = v
	d = l
	goto a
b:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		goto n
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if i == 0 {
		c = v
		d = h
		goto a
	}
	l = h
	n = i
	goto f
e:
	g = t
	h = u
	i = 0
	goto b
ac:
	a5 = 5
	cU = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[46])))
	x = Fn3103(m, q, a6)
	a = m.M
	if x == 0 {
		t = q
		u = a5
		goto e
	}
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[27])))
	cX = m.Env.PyDict_SetItem(m, cW, a6, x)
	a = m.M
	if cX < 0 {
		g = q
		h = a5
		i = x
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a9 {
		goto p
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ba
	if ba != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	S = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[51])))
	e = Fn3102(m, c1, b+48, 3)
	a = m.M
	if e == 0 {
		c = 1
		d = 6
		goto a
	}
	ak = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[50])))
	bc = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[49])))
	y = 6
	bd = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[48])))
	z = Fn3103(m, e, bd)
	a = m.M
	if z == 0 {
		t = e
		u = y
		goto e
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[27])))
	c4 = m.Env.PyDict_SetItem(m, c3, bd, z)
	a = m.M
	if c4 < 0 {
		g = e
		h = y
		i = z
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		goto q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bf
	if bf != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = Fn3103(m, e, bc)
	a = m.M
	if A == 0 {
		t = e
		u = y
		goto e
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[27])))
	c7 = m.Env.PyDict_SetItem(m, c6, bc, A)
	a = m.M
	if c7 < 0 {
		g = e
		h = y
		i = A
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	B = Fn3103(m, e, bb)
	a = m.M
	if B == 0 {
		t = e
		u = y
		goto e
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[27])))
	da = m.Env.PyDict_SetItem(m, c9, bb, B)
	a = m.M
	if da < 0 {
		g = e
		h = y
		i = B
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		goto s
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bj
	if bj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto t
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[48])))
	j = Fn3104(m, dc)
	a = m.M
	if j == 0 {
		c = 1
		d = 8
		goto a
	}
	dd = m.G18
	if j == dd {
		goto u
	}
	de = m.G17
	if j == de {
		goto u
	}
	df = m.G5
	if j != df {
		goto ad
	}
u:
	dg = m.G18
	bo = base.B2i32(j == dg)
ae:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto v
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if bo == 0 {
		goto g
	}
	br = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[53])))
	r = Fn3102(m, di, b+48, 1)
	a = m.M
	if r != 0 {
		goto af
	}
	c = 1
	d = 9
	goto a
ad:
	bm = 0
	bn = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bm <= bn {
		bo = bn
		goto ae
	}
	g = j
	h = 8
	i = bm
	goto b
g:
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[49])))
	E = Fn3104(m, du)
	a = m.M
	if E != 0 {
		goto ag
	}
	c = 1
	d = 12
	goto a
af:
	bs = 9
	dj = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[52])))
	C = Fn3103(m, r, bt)
	a = m.M
	if C == 0 {
		t = r
		u = bs
		goto e
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[27])))
	dm = m.Env.PyDict_SetItem(m, dl, bt, C)
	a = m.M
	if dm < 0 {
		g = r
		h = bs
		i = C
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto w
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bw {
		goto x
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bx
	if bx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	by = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[55])))
	s = Fn3102(m, do, b+48, 1)
	a = m.M
	if s == 0 {
		c = 1
		d = 10
		goto a
	}
	bz = 10
	dp = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[54])))
	D = Fn3103(m, s, bA)
	a = m.M
	if D == 0 {
		t = s
		u = bz
		goto e
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[27])))
	ds = m.Env.PyDict_SetItem(m, dr, bA, D)
	a = m.M
	if ds < 0 {
		g = s
		h = bz
		i = D
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		goto y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	if bC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto g
ag:
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[56])))
	F = Fn3105(m, E, dw)
	a = m.M
	if F == 0 {
		g = E
		h = 12
		i = 0
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bF {
		goto z
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bG
	if bG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	bH = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[27])))
	dy = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[57])))
	dz = m.Env.PyDict_SetItem(m, dx, dy, F)
	a = m.M
	if !(0 <= dz) {
		l = 12
		n = F
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto A
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[44])))
	G = Fn3104(m, dB)
	a = m.M
	if G == 0 {
		goto B
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[36])))
	K = Fn3104(m, dD)
	a = m.M
	if K != 0 {
		goto ah
	}
	N = G
	al = 14
C:
	b0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b0 {
		goto D
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b1
	if b1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	c = 1
	d = al
	goto a
B:
	c = 1
	d = 14
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	H = Fn3106(m, G, b+52, -2147483647)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bK {
		goto E
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bL
	if bL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bM {
		goto F
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bN
	if bN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if H == 0 {
		goto B
	}
	bO = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[27])))
	dF = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[58])))
	dG = m.Env.PyDict_SetItem(m, dE, dF, H)
	a = m.M
	if !(0 <= dG) {
		l = 14
		n = H
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bP {
		goto G
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ
	if bQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		c = 1
		d = 17
		goto a
	}
	T = 17
	bR = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[59])))
	dI = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[60])))
	dJ = m.Env.PyDict_SetItem(m, f, dH, dI)
	a = m.M
	if dJ < 0 {
		l = T
		n = f
		goto f
	}
	bS = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[61])))
	dL = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[60])))
	dM = m.Env.PyDict_SetItem(m, f, dK, dL)
	a = m.M
	if dM < 0 {
		l = T
		n = f
		goto f
	}
	bT = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[62])))
	dO = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[57])))
	dP = m.Env.PyDict_SetItem(m, f, dN, dO)
	a = m.M
	if dP < 0 {
		l = T
		n = f
		goto f
	}
	U = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[63])))
	dR = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[64])))
	dS = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[27])))
	dT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[65])))
	o = Fn3107(m, dQ, dR, dS, dT)
	a = m.M
	if o == 0 {
		l = T
		n = f
		goto f
	}
	dU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = f
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = L + 1
	if L == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	bU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[27])))
	dW = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[63])))
	dX = m.Env.PyDict_SetItem(m, dV, dW, o)
	a = m.M
	if !(0 <= dX) {
		N = o
		al = 17
		goto C
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto H
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		goto d
	}
	bX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[27])))
	dZ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[66])))
	d0 = m.Env.PyDict_SetItem(m, dY, dZ, I)
	a = m.M
	if !(0 <= d0) {
		N = I
		al = 1
		goto C
	}
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bY {
		goto c
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bZ
	if bZ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
M:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 != 0 {
		goto c
	}
	d6 = m.G1
	d7 = m.G3
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	m.Env.PyErr_SetString(m, d8, d6+18635)
	a = m.M
	goto c
O:
	cb = 0
	goto P
}
func Fn3725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cv, b, aw, cw, K, ax, ad, ay, ae, az, af, cx, cy, ag, aA, ah int32
	var aB, L, cz, cA, cB, ai, cC, cD, aC, aj, ak, aD, cE, aE, aF, al int32
	var v, w, cF, cG, cH, cI, aG, o, cJ, am, p, aH, aI, cK, n, aJ int32
	var cL, cM, h, aK, aL, aM, aN, an, cN, aO, aP, q, cO, aQ, aR, cP int32
	var cQ, aS, d, cR, aT, aU, r, aV, aW, aX, N, cS, s, aY, cT, O int32
	var ao, aZ, a0, a1, a2, D, x, a3, a4, ap, c, a5, a6, a7, a8, a9 int32
	var ba, bb, E, cU, aq, t, cV, bc, ar, bd, as, be, cW, P, e, f int32
	var bf, cX, cY, Q, bg, bh, bi, bj, R, bk, bl, bm, bn, bo, bp, bq int32
	var cZ, br, c0, bs, c1, bt, y, z, A, B, c2, bu, c3, c4, c5, bv int32
	var c6, c7, c8, c9, g, bw, bx, by, bz, da, db, dc, dd, de, at, bA int32
	var bB, df, au, bC, S, bD, bE, bF, bG, F, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, T, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var dg, dh, b2, di, dj, dk, dl, C, b3, b4, b5, b6, dm, dn, av, b7 int32
	var b8, u, i, j, U, b9, ca, V, cb, cc, G, H, W, cd, ce, X int32
	var cf, cg, ch, k, l, ci, cj, ck, cl, Y, cm, cn, Z, co, cp, I int32
	var aa, do, dp, dq, ab, cq, cr, ac, cs, ct, cu, J int32
	var dr int64
	_, _ = cB, dq
	cv = m.G0
	b = cv - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aw = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cw
	dr = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dr
	if l3 == 0 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto E
	}
	ax = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto F
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 23188
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 27635
	cz = m.G15
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, L+124861, b)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ac == 0 {
		goto j
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cs {
		goto j
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ct
	if ct != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	cu = m.G1
	Fn3457(m, cu+23175, 989, cu+4472)
	a = m.M
	J = 0
g:
	m.G0 = b + 96
	return J
e:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ab == 0 {
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cq {
		goto f
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cr
	if cr != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 23188
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 27635
	do = m.G15
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, aa+124861, b+32)
	a = m.M
	goto e
aa:
	I = v + 2
	goto b
ab:
	I = v + 3
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	p = m.Env.PyMemoryView_FromObject(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	if p != 0 {
		goto ac
	}
	G = 994
	H = am
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cd {
		goto k
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ce
	if ce != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if X == 0 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cf {
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cg
	if cg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	ch = m.G1
	Fn3457(m, ch+23175, G, ch+4472)
	a = m.M
	k = 0
	l = H
c:
	if p == 0 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto m
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ck {
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cl
	if cl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Y == 0 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		goto o
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cn
	if cn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Z == 0 {
		J = k
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		J = k
		goto g
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cp
	if cp != 0 {
		J = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	J = k
	goto g
G:
	aC = (2 - l2) & 3
	if aC == 0 {
		al = l2
		goto ad
	}
	aj = l2
	ak = b + 64 + l2<<2
	aD = aC
ae:
	cE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cE == 0 {
		I = aj
		goto b
	}
	aE = aj + 1
	aF = aD + -1
	if aF != 0 {
		aj = aE
		ak = ak + 4
		aD = aF
		goto ae
	}
	al = aE
ad:
	if uint32(l2+1) < 3 {
		goto h
	}
	v = al
	w = b + 64 + al<<2
af:
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	if cF == 0 {
		I = v
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cG != 0 {
		goto ag
	}
	I = v + 1
	goto b
X:
	ai = 0
	cC = m.G1
	cD = Fn3584(m, l3, ax, b+72, ai, b+64, l2, K, cC+23188, ai)
	a = m.M
	if cD < ai {
		goto e
	}
	goto G
E:
	if l2 != 2 {
		goto Z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aA + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aB + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	goto h
F:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < az {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = az + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	af = 0
	cx = m.G1
	cy = Fn3584(m, l3, ax, b+72, af, b+64, l2, K, cx+23188, af)
	a = m.M
	if cy < af {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto G
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ay {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ay + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	goto F
ag:
	cH = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cH == 0 {
		goto aa
	}
	cI = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cI == 0 {
		goto ab
	}
	aG = v + 4
	if aG != 2 {
		v = aG
		w = w + 16
		goto af
	}
	goto h
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aH + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	aI = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cK
	n = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	if n == 0 {
		u = o
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ + 1
am:
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[71])))
	h = m.Env.PyObject_VectorcallMethod(m, cM, b+72, int32(-2147483647), n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto H
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto I
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	if h == an {
		u = an
		goto a
	}
	cN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[72])))
	q = m.Env.X_PyType_Lookup(m, aO, aP)
	a = m.M
	if q == 0 {
		goto an
	}
	cO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cO)+136))
	if aQ != 0 {
		goto ao
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		d = q
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aR + 1
	d = q
J:
	cR = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[73])))
	r = m.Env.X_PyType_Lookup(m, aT, aU)
	a = m.M
	if r == 0 {
		goto ap
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+136))
	if aW != 0 {
		goto aq
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aX + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	s = r
	aY = aV
as:
	cT = m.G12
	if aY == cT {
		goto at
	}
	D = s
	x = 0
	a3 = b + 76
	a4 = -2147483648
au:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	c = Fn3468(m, D, a3, a4, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	if x == ap {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto p
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto K
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	if c == a9 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto L
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aq = cU
av:
	t = *(*int32)(unsafe.Add(a, uint32(aq)))
	if t == 0 {
		goto aw
	}
	cV = m.G5
	if t != cV {
		goto ax
	}
aw:
	bc = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bc != 0 {
		aq = bc
		goto av
	}
	ar = 0
	P = ar
	e = ar
	f = ar
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, cY, b+72, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto M
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	if Q == bi {
		goto aA
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = P
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	if R == bk {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bl {
		goto r
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bm
	if bm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	if e == 0 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto s
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if f == 0 {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	cZ = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[75])))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(c0)+64))
	if bs != 0 {
		goto aB
	}
	c1 = m.Env.PyObject_Call(m, d, br, int32(0))
	a = m.M
	C = c1
N:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto O
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if C != 0 {
		goto aC
	}
	i = 0
	j = c
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if U == 0 {
		goto u
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		goto u
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ca
	if ca != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	V = 995
	if i == 0 {
		G = V
		H = j
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		G = V
		H = j
		goto i
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		G = V
		H = j
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	G = V
	H = j
	goto i
a:
	i = u
	j = 0
	goto d
ao:
	aS = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, q, h, aO)
	a = m.M
	if aS != 0 {
		d = aS
		goto J
	}
	u = 0
	goto a
an:
	cP = m.G4
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	m.Env.PyErr_SetObject(m, cQ, aP)
	a = m.M
	u = 0
	goto a
q:
	av = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		u = av
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		u = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	u = av
	goto a
ap:
	dm = m.G4
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	m.Env.PyErr_SetObject(m, dn, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto q
aq:
	N = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, r, h, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	if N == 0 {
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	s = N
	aY = cS
	goto as
at:
	O = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aZ + 1
aD:
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a0 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto P
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	D = O
	x = ao
	a3 = b + 72
	a4 = 1
	goto au
ax:
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bd + 1
aF:
	as = *(*int32)(unsafe.Add(a, uint32(t)+4))
	be = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < be {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = be + 1
aG:
	cW = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	P = t
	e = as
	f = cW
	goto ay
aB:
	dg = m.G1
	dh = m.Env.Py_EnterRecursiveCall(m, dg+12782)
	a = m.M
	if dh != 0 {
		goto Q
	}
	b2 = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, d, br, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b2 != 0 {
		C = b2
		goto N
	}
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di != 0 {
		goto Q
	}
	dj = m.G1
	dk = m.G20
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	m.Env.PyErr_SetString(m, dl, dj+51519)
	a = m.M
Q:
	C = 0
	goto N
aA:
	bt = m.G1
	Fn3457(m, bt+23175, 996, bt+4472)
	a = m.M
	Fn3458(m, E, b+84, b+92, b+88)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if B == 0 {
		goto v
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(c2)+64))
	if bu != 0 {
		goto aH
	}
	c3 = m.Env.PyObject_Call(m, d, B, int32(0))
	a = m.M
	g = c3
R:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto S
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	by = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < by {
		goto T
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bz
	if bz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	if g == 0 {
		goto v
	}
	da = m.G18
	if g == da {
		goto U
	}
	db = m.G17
	if g == db {
		goto U
	}
	dc = m.G5
	if g != dc {
		goto aI
	}
U:
	dd = m.G18
	at = base.B2i32(g == dd)
aJ:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto V
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	if at < 0 {
		goto v
	}
	if at != 0 {
		goto aK
	}
	df = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3496(m, df, y, z, A)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
v:
	bC = *(*int32)(unsafe.Add(a, uint32(E)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = P
	if S == 0 {
		goto w
	}
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bD {
		goto w
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bE
	if bE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto x
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	F = 0
	if f == F {
		i = F
		j = c
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		i = F
		j = c
		goto d
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		i = F
		j = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = F
	j = c
	goto d
aK:
	if y == 0 {
		goto y
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bJ {
		goto y
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bK
	if bK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	if z == bL {
		goto z
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		goto z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	if A == bO {
		goto A
	}
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		goto A
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ
	if bQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	bR = *(*int32)(unsafe.Add(a, uint32(E)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = P
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bS
	if T == bS {
		goto B
	}
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bT {
		goto B
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bU
	if bU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		goto C
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	if bW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bX {
		goto D
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bY
	if bY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	bZ = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < b0 {
		k = bZ
		l = c
		goto c
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = b0 + 1
	k = b1
	l = c
	goto c
aH:
	c4 = m.G1
	c5 = m.Env.Py_EnterRecursiveCall(m, c4+12782)
	a = m.M
	if c5 != 0 {
		goto W
	}
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, d, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bv != 0 {
		g = bv
		goto R
	}
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 != 0 {
		goto W
	}
	c7 = m.G1
	c8 = m.G20
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	m.Env.PyErr_SetString(m, c9, c7+51519)
	a = m.M
W:
	g = 0
	goto R
aI:
	de = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	at = de
	goto aJ
aC:
	b5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b5 {
		k = Q
		l = c
		goto c
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b6
	if b6 != 0 {
		k = Q
		l = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	k = Q
	l = c
	goto c
}
func Fn4058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, dM, b, dN, a6, a7, bz, a8, dO, dP, s, ar, dQ, dR, dS, as int32
	var bA, n, dT, bB, dU, bC, dV, at, dW, dX, dY, bD, bE, dZ, k, bF int32
	var d0, bG, d1, bH, d2, d3, c, L, bI, bJ, bK, d4, bL, d5, bM, d6 int32
	var d7, I, au, d8, d9, N, O, bN, bO, a9, ba, bP, bQ, t, av, o int32
	var aw, bR, e, bS, bT, bU, bV, bW, bX, bb, bY, ea, eb, bZ, b0, ax int32
	var b1, ec, b2, bc, b3, b4, P, ed, ee, ef, eg, bd, b5, b6, b7, eh int32
	var ei, ej, ay, b8, be, b9, ca, cb, bf, Q, R, cc, cd, h, ce, cf int32
	var ek, bg, u, S, cg, el, em, ch, ci, cj, ck, cl, cm, J, K, cn int32
	var f, co, cp, i, d, en, eo, ep, eq, cq, cr, cs, az, ct, er, es int32
	var et, bh, cu, cv, cw, cx, eu, ev, ew, ex, aA, cy, ey, ez, T, U int32
	var cz, cA, bi, bj, cB, cC, aB, v, p, aC, cD, g, cE, cF, cG, cH int32
	var cI, eA, eB, cJ, cK, aD, cL, eC, cM, bk, cN, cO, V, eD, eE, eF int32
	var eG, cP, cQ, cR, eH, eI, eJ, aE, cS, bl, cT, cU, bm, cV, W, X int32
	var cW, cX, j, cY, cZ, eK, bn, q, Y, eL, eM, c0, c1, c2, c3, c4 int32
	var w, x, c5, c6, c7, c8, c9, da, db, dc, dd, eN, de, df, eO, eP int32
	var eQ, aF, aG, dg, dh, di, eR, dj, dk, eS, eT, eU, bo, bp, bq, dl int32
	var aH, aI, aJ, aK, aL, dm, dn, Z, aa, ab, ac, do, aM, aN, aO, aP int32
	var ad, aQ, aR, dp, dq, aS, aT, aU, aV, aW, aX, br, bs, bt, bu, bv int32
	var bw, aY, aZ, a0, a1, a2, a3, dr, ds, y, z, A, B, C, dt, du int32
	var dv, dw, dx, dy, dz, ae, af, ag, ah, ai, a4, dA, bx, aj, ak, al int32
	var am, an, ao, dB, dC, D, E, F, G, H, dD, dE, dF, dG, dH, dI int32
	var l, r, a5, dJ, dK, dL, ap, aq int32
	var eV int64
	_, _, _, _, _, _, _, _ = dS, dY, eg, ej, eG, eJ, eQ, eU
	by = 0
	dM = m.G0
	b = dM - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = by
	dN = m.G1
	eV = *(*int64)(unsafe.Add(a, uint32(dN)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eV
	if l3 == by {
		goto u
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 < 0 {
		goto a
	}
	if a6 == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at + 22627
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at + 125320
	dW = m.G15
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, at+124861, b+96)
	a = m.M
a:
	dL = m.G1
	Fn3936(m, dL+22599, 132, dL+2454)
	a = m.M
	ap = b
	aq = 0
b:
	m.G0 = ap + 160
	return aq
w:
	if k != 0 {
		goto ac
	}
	bF = m.G1
	Fn3936(m, bF+22599, 139, bF+2454)
	a = m.M
	l = b
	r = 0
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+148))
	if a5 == 0 {
		ap = l
		aq = r
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dJ {
		ap = l
		aq = r
		goto b
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dK
	if dK != 0 {
		ap = l
		aq = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	ap = l
	aq = r
	goto b
ad:
	dZ = m.Env.PyObject_GetAttr(m, n, bB)
	a = m.M
	k = dZ
	goto w
ae:
	if s == 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
h:
	dT = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[77])))
	dU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bC == 0 {
		goto ad
	}
	dV = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, n, bB)
	a = m.M
	k = dV
	goto w
u:
	if l2 != 1 {
		goto ab
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bA + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as
	n = as
	goto h
v:
	a8 = 0
	dO = m.G1
	dP = Fn4020(m, l3, l1+l2<<2, b+152, a8, b+148, l2, a6, dO+22627, a8)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dP < a8 {
		goto ae
	}
	if l2 != 0 {
		n = s
		goto h
	}
	if s != 0 {
		n = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar + 22627
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar + 125320
	dQ = m.G15
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, ar+124861, b+128)
	a = m.M
	goto a
aa:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bz {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bz + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a7
	goto v
ac:
	d0 = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[78])))
	d1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bH == 0 {
		goto ah
	}
	d2 = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, k, bG)
	a = m.M
	c = d2
ai:
	if c != 0 {
		goto aj
	}
	L = 0
	aM = L
	aN = L
	aO = L
	aP = L
	ad = k
	aQ = 139
	aR = L
x:
	dp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dp {
		goto y
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dq
	if dq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	aS = aM
	aT = aP
	aU = aN
	aV = aO
	aW = aQ
	aX = aR
i:
	br = aT
	bs = aU
	bt = aV
	bu = aS
	bv = aX
	bw = aW
ak:
	if bs == 0 {
		y = br
		z = bt
		A = bu
		B = bv
		C = bw
		goto j
	}
	aY = br
	aZ = bs
	a0 = bt
	a1 = bu
	a2 = bv
	a3 = bw
al:
	dr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dr {
		y = aY
		z = a0
		A = a1
		B = a2
		C = a3
		goto j
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ds
	if ds != 0 {
		y = aY
		z = a0
		A = a1
		B = a2
		C = a3
		goto j
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	y = aY
	z = a0
	A = a1
	B = a2
	C = a3
j:
	if y == 0 {
		ae = c
		af = b
		ag = z
		ah = A
		ai = B
		a4 = C
		goto k
	}
	dt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dt {
		ae = c
		af = b
		ag = z
		ah = A
		ai = B
		a4 = C
		goto k
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = du
	if du != 0 {
		ae = c
		af = b
		ag = z
		ah = A
		ai = B
		a4 = C
		goto k
	}
	dv = y
	dw = z
	dx = A
	dy = B
	dz = C
am:
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	ae = c
	af = b
	ag = dw
	ah = dx
	ai = dy
	a4 = dz
k:
	dA = m.G1
	Fn3936(m, dA+22599, a4, dA+2454)
	a = m.M
	bx = 0
	if ae == bx {
		D = af
		E = ag
		F = ah
		G = ai
		H = bx
		goto l
	}
	aj = ae
	ak = af
	al = ag
	am = ah
	an = ai
	ao = bx
z:
	dB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dB {
		D = ak
		E = al
		F = am
		G = an
		H = ao
		goto l
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dC
	if dC != 0 {
		D = ak
		E = al
		F = am
		G = an
		H = ao
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	D = ak
	E = al
	F = am
	G = an
	H = ao
l:
	if E == 0 {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dD {
		goto m
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dE
	if dE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	if F == 0 {
		goto n
	}
	dF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dF {
		goto n
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dG
	if dG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	if G == 0 {
		l = D
		r = H
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dH {
		l = D
		r = H
		goto c
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dI
	if dI != 0 {
		l = D
		r = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	l = D
	r = H
	goto c
ah:
	d3 = m.Env.PyObject_GetAttr(m, k, bG)
	a = m.M
	c = d3
	goto ai
aj:
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		goto A
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bK + 1
an:
	d4 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[79])))
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bM == 0 {
		goto ao
	}
	d6 = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, n, bL)
	a = m.M
	I = d6
ap:
	if I != 0 {
		goto aq
	}
	au = 0
	aY = au
	aZ = c
	a0 = au
	a1 = au
	a2 = au
	a3 = 140
	goto al
ao:
	d7 = m.Env.PyObject_GetAttr(m, n, bL)
	a = m.M
	I = d7
	goto ap
aq:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = m.G12
	if d8 == d9 {
		goto ar
	}
	t = c
	av = b + 156
	o = 0
	aw = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o
	bR = 0
	e = Fn3935(m, t, av, aw, bR)
	a = m.M
	if o == bR {
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bS {
		goto p
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	bU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bU {
		goto B
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bV
	if bV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto C
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	if e != 0 {
		goto as
	}
	bb = 0
	Z = bb
	aa = bb
	ab = bb
	ac = 140
d:
	do = m.G1
	Fn3936(m, do+22599, ac, do+2454)
	a = m.M
	aj = c
	ak = b
	al = Z
	am = aa
	an = ab
	ao = 0
	goto z
ar:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bN + 1
at:
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bO + 1
au:
	a9 = 2
	ba = b + 152
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		t = N
		av = ba
		o = O
		aw = a9
		goto o
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		t = N
		av = ba
		o = O
		aw = a9
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = N
	av = ba
	o = O
	aw = a9
	goto o
as:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ea = m.G13
	if bY == ea {
		goto av
	}
	eb = m.G14
	if bY != eb {
		goto aw
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bZ != 2 {
		P = bZ
		goto D
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b1 {
		b2 = b0
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b1 + 1
	ec = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b2 = ec
ax:
	bc = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if b3 <= 1073741823 {
		ca = b3
		cb = ax
		bf = bc
		goto E
	}
	Q = ax
	R = bc
F:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		J = Q
		K = R
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd == 0 {
		ck = e
		cl = Q
		cm = R
		goto G
	}
	J = Q
	K = R
e:
	cn = 0
	f = m.Env.PyList_New(m, cn)
	a = m.M
	if f != 0 {
		goto ay
	}
	Z = J
	aa = K
	ab = cn
	ac = 141
	goto d
H:
	dm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dm {
		Z = aI
		aa = aJ
		ab = aK
		ac = aL
		goto d
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dn
	if dn == 0 {
		dv = aH
		dw = aI
		dx = aJ
		dy = aK
		dz = aL
		goto am
	}
	Z = aI
	aa = aJ
	ab = aK
	ac = aL
	goto d
q:
	dl = 0
	aH = e
	aI = dl
	aJ = dl
	aK = bp
	aL = bq
	goto H
I:
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		goto J
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	if di != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	eR = Fn4023(m)
	a = m.M
	if eR != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dg
	dj = m.G1
	if u != 0 {
		goto aA
	}
	dk = 27635
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dj + dk
	eS = m.G9
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_Format(m, eT, dj+53039, b+80)
	a = m.M
az:
	bo = 0
	br = 0
	bs = u
	bt = bo
	bu = bo
	bv = bo
	bw = 140
	goto ak
G:
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	J = cl
	K = cm
	goto e
aC:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto K
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	ek = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(ek)+112))
	u = m.T0[bg].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if u != 0 {
		goto aD
	}
	dg = 0
	goto I
L:
	bp = 0
	bq = 140
	goto q
aw:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto aC
	}
	goto L
E:
	*(*int32)(unsafe.Add(a, uint32(bf))) = ca + 1
	Q = cb
	R = bf
	goto F
aE:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b8 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = b8 + 1
aF:
	be = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741824 <= b9 {
		Q = ay
		R = be
		goto F
	}
	ca = b9
	cb = ay
	bf = be
	goto E
D:
	if P < 3 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ed = m.G1
	ee = m.G9
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, ed+124945, b+48)
	a = m.M
	goto L
av:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b4 == 2 {
		goto aE
	}
	P = b4
	goto D
aG:
	bd = 0
	b5 = 140
	if P < bd {
		bp = bd
		bq = b5
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	b6 = m.G1
	if P != 0 {
		goto aH
	}
	b7 = 27635
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6 + b7
	eh = m.G9
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, b6+53039, b+64)
	a = m.M
	bp = bd
	bq = b5
	goto q
aH:
	b7 = 125320
	goto aI
aD:
	S = m.T0[bg].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if S == 0 {
		dg = 1
		goto I
	}
	cg = 0
	el = m.T0[bg].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	em = Fn4021(m, el)
	a = m.M
	if !(cg <= em) {
		ch = 0
		aM = ch
		aN = u
		aO = cg
		aP = S
		ad = h
		aQ = 140
		aR = ch
		goto x
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ci {
		J = u
		K = S
		goto e
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	if cj != 0 {
		J = u
		K = S
		goto e
	}
	ck = h
	cl = u
	cm = S
	goto G
ay:
	co = J
	cp = K
aJ:
	i = co
	d = cp
M:
	en = m.G18
	if d == en {
		goto N
	}
	eo = m.G17
	if d == eo {
		goto N
	}
	ep = m.G5
	if d != ep {
		goto aK
	}
N:
	eq = m.G18
	cr = base.B2i32(d == eq)
aL:
	if cr == 0 {
		goto aM
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cs <= az {
		goto O
	}
	if az <= cs>>1 {
		goto O
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ct + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = az + 1
	er = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(er+az<<2))) = d
aO:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cy + 1
aP:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = m.G12
	if ey == ez {
		goto aQ
	}
	aB = -2147483647
	v = c
	p = 0
	aC = b + 156
r:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = p
	cD = 0
	g = Fn3935(m, v, aC, aB, cD)
	a = m.M
	if p == cD {
		goto s
	}
	cE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cE {
		goto s
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cF
	if cF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	cG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cG {
		goto P
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cH
	if cH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	if g != 0 {
		goto aR
	}
	aG = 144
t:
	Z = i
	aa = d
	ab = f
	ac = aG
	goto d
f:
	aH = g
	aI = i
	aJ = d
	aK = f
	aL = aF
	goto H
aS:
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto Q
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	dc = 0
	dd = 144
	eN = Fn4023(m)
	a = m.M
	if eN != 0 {
		aS = d
		aT = dc
		aU = q
		aV = i
		aW = dd
		aX = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c9
	de = m.G1
	if q != 0 {
		goto aT
	}
	df = 27635
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = de + df
	eO = m.G9
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, de+53039, b+32)
	a = m.M
	aS = d
	aT = dc
	aU = q
	aV = i
	aW = dd
	aX = f
	goto i
R:
	goto aS
aV:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	co = w
	cp = x
	goto aJ
aK:
	cq = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cq {
		cr = cq
		goto aL
	}
	aG = 142
	goto t
aM:
	et = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[80])))
	cu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+52))
	cw = *(*int32)(unsafe.Add(a, uint32(cu)+56))
	if cw == 0 {
		goto S
	}
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if cx == 0 {
		goto S
	}
	eu = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, f, bh)
	a = m.M
	aA = eu
T:
	if aA == 0 {
		goto aW
	}
	aj = c
	ak = b
	al = i
	am = d
	an = f
	ao = aA
	goto z
O:
	es = m.Env.PyList_Append(m, f, d)
	a = m.M
	if es != -1 {
		goto aO
	}
	aG = 143
	goto t
S:
	if cv == 0 {
		goto aX
	}
	ev = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	if ev != 0 {
		ew = Fn4059(m, f, bh)
		a = m.M
		aA = ew
		goto T
	}
aX:
	ex = Fn4060(m, f, bh)
	a = m.M
	aA = ex
	goto T
aW:
	aG = 145
	goto t
aQ:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cz {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cz + 1
aY:
	cA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cA {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cA + 1
aZ:
	bi = 2
	bj = b + 152
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		aB = bi
		v = T
		p = U
		aC = bj
		goto r
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	if cC != 0 {
		aB = bi
		v = T
		p = U
		aC = bj
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aB = bi
	v = T
	p = U
	aC = bj
	goto r
aR:
	cI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eA = m.G13
	if cI == eA {
		goto a0
	}
	eB = m.G14
	if cI != eB {
		goto a1
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cJ != 2 {
		V = cJ
		goto U
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cL {
		cM = cK
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cL + 1
	eC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cM = eC
a2:
	bk = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if cN <= 1073741823 {
		cU = aD
		bm = bk
		cV = cN
		goto V
	}
	W = aD
	X = bk
W:
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		w = W
		x = X
		goto g
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX == 0 {
		c2 = g
		c3 = W
		c4 = X
		goto X
	}
	w = W
	x = X
g:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c5 {
		goto Y
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c6
	if c6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c7 {
		i = w
		d = x
		goto M
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c8
	if c8 != 0 {
		i = w
		d = x
		goto M
	}
	goto aV
X:
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
	w = c3
	x = c4
	goto g
a1:
	j = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if j != 0 {
		goto a3
	}
	aF = 144
	goto f
V:
	*(*int32)(unsafe.Add(a, uint32(bm))) = cV + 1
	W = cU
	X = bm
	goto W
a4:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cS {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cS + 1
a5:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741824 <= cT {
		W = aE
		X = bl
		goto W
	}
	cU = aE
	bm = bl
	cV = cT
	goto V
U:
	if V < 3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eD = m.G1
	eE = m.G9
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, eD+124945, b)
	a = m.M
	aF = 144
	goto f
a0:
	cO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cO == 2 {
		goto a4
	}
	V = cO
	goto U
a6:
	cP = 144
	if V < 0 {
		aF = cP
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	cQ = m.G1
	if V != 0 {
		goto a7
	}
	cR = 27635
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cQ + cR
	eH = m.G9
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, cQ+53039, b+16)
	a = m.M
	aF = cP
	goto f
a7:
	cR = 125320
	goto a8
a3:
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cY {
		goto Z
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ
	if cZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	eK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(eK)+112))
	q = m.T0[bn].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if q == 0 {
		c9 = 0
		goto R
	}
	Y = m.T0[bn].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Y == 0 {
		c9 = 1
		goto R
	}
	eL = m.T0[bn].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	eM = Fn4021(m, eL)
	a = m.M
	if !(0 <= eM) {
		aM = d
		aN = q
		aO = i
		aP = Y
		ad = j
		aQ = 144
		aR = f
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c0 {
		w = q
		x = Y
		goto g
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c1
	if c1 != 0 {
		w = q
		x = Y
		goto g
	}
	c2 = j
	c3 = q
	c4 = Y
	goto X
aT:
	df = 125320
	goto aU
aA:
	dk = 125320
	goto aB
y:
	aS = aM
	aT = aP
	aU = aN
	aV = aO
	aW = aQ
	aX = aR
	goto i
}
func Fn5579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, c0, b, c1, an, ao, aO, c2, c3, v, W, c4, c5, c6, X, aP int32
	var ap, aQ, D, c7, aq, w, c8, aR, ar, Y, c9, da, db, aS, aT, aU int32
	var as, aV, dc, x, f, g, aW, dd, at, de, L, aX, aY, df, dg, dh int32
	var aZ, n, di, a0, dj, a1, dk, dl, r, Z, a2, dm, dn, au, av, a3 int32
	var a4, a5, a6, N, E, a7, a8, y, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, do, bj, dp, bk, dq, bl, bm, dr, d, ds, z, dt, k, du int32
	var dv, dw, O, aw, ax, bn, bo, ay, az, bp, aA, dx, aB, bq, dy, br int32
	var aC, bs, aD, aE, bt, bu, aF, bv, dz, h, aa, dA, dB, bw, ab, bx int32
	var by, bz, dC, bA, dD, bB, ac, bC, bD, bE, bF, dE, bG, dF, bH, dG int32
	var dH, bI, ad, bJ, bK, bL, bM, bN, bO, bP, dI, l, bQ, bR, aG, dJ int32
	var dK, i, bS, aH, bT, bU, bV, dL, dM, dN, bW, bX, bY, dO, ae, aI int32
	var bZ, c, P, dP, b0, b1, b2, b3, dQ, aJ, dR, Q, b4, b5, dS, dT int32
	var dU, b6, o, dV, dW, af, b7, b8, F, dX, dY, aK, aL, b9, ca, cb int32
	var cc, R, cd, ce, G, e, cf, cg, ch, ci, cj, ck, dZ, d0, d1, d2 int32
	var cl, cm, cn, A, co, d3, d4, ag, cp, cq, cr, s, d5, cs, d6, ct int32
	var d7, d8, t, cu, cv, cw, cx, d9, aM, ea, S, cy, cz, eb, ec, ed int32
	var cA, u, ee, cB, ef, cC, eg, eh, H, cD, cE, cF, cG, cH, cI, ei int32
	var ej, T, cJ, cK, cL, cM, ah, ai, U, aj, cN, cO, I, J, K, cP int32
	var cQ, ak, al, cR, B, C, cS, p, q, cT, cU, cV, cW, j, am, cX int32
	var cY, cZ, V int32
	var ek int64
	_, _ = c6, db
	aN = 0
	c0 = m.G0
	b = c0 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	c1 = m.G1
	ek = *(*int64)(unsafe.Add(a, uint32(c1)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ek
	if l3 == aN {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto c
	}
	if an == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 8888
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 125320
	c9 = m.G15
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, Y+124861, b)
	a = m.M
c:
	cZ = m.G1
	Fn5410(m, cZ+8861, 871, cZ+2478)
	a = m.M
	V = 0
g:
	m.G0 = b + 64
	return V
D:
	aW = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[82])))
	at = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[83])))
	de = *(*int32)(unsafe.Add(a, uint32(at)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dd, at, de)
	a = m.M
	if L == 0 {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aX {
		n = L
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aX + 1
	n = L
E:
	di = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[84])))
	dj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if a1 == 0 {
		goto af
	}
	dk = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, n, a0)
	a = m.M
	r = dk
ag:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if r == 0 {
		goto ah
	}
	if 1073741823 < Z {
		goto F
	}
	a2 = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	dm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dn = m.G12
	if dm == dn {
		goto ai
	}
	N = r
	E = 0
	a7 = aQ
	a8 = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	y = Fn5407(m, N, a7, a8)
	a = m.M
	if E == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
G:
	if y == 0 {
		goto d
	}
	if f == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if x == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	if g == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	do = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[85])))
	dp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bk == 0 {
		goto ak
	}
	dq = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, y, bj)
	a = m.M
	l = dq
al:
	bQ = 882
	if l != 0 {
		goto am
	}
	B = 0
	C = bQ
e:
	cS = m.G1
	Fn5410(m, cS+8861, C, cS+2478)
	a = m.M
	p = B
	q = 0
f:
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto H
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cU
	if cU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	if p == 0 {
		j = q
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cV {
		j = q
		goto b
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cW
	if cW != 0 {
		j = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am == 0 {
		V = j
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		V = j
		goto g
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cY
	if cY != 0 {
		V = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	V = j
	goto g
an:
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aU + 1
ao:
	as = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aV {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aV + 1
ap:
	dc = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = w
	f = as
	g = dc
	goto D
aq:
	if v == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
n:
	aQ = b + 60
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aq = c7
ar:
	w = *(*int32)(unsafe.Add(a, uint32(aq)))
	if w == 0 {
		goto as
	}
	c8 = m.G5
	if w != c8 {
		goto an
	}
as:
	aR = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if aR != 0 {
		aq = aR
		goto ar
	}
	ar = 0
	x = ar
	f = ar
	g = ar
	goto D
B:
	if l2 != 1 {
		goto ad
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aP {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aP + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	ap = X
	goto n
C:
	c2 = m.G1
	c3 = Fn5520(m, l3, l1+l2<<2, b+56, b+52, l2, an, c2+8888)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if c3 < 0 {
		goto aq
	}
	if l2 != 0 {
		ap = v
		goto n
	}
	if v != 0 {
		ap = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 8888
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 125320
	c4 = m.G15
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, W+124861, b+32)
	a = m.M
	goto c
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aO + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	goto C
ak:
	dI = m.Env.PyObject_GetAttr(m, y, bj)
	a = m.M
	l = dI
	goto al
d:
	bm = *(*int32)(unsafe.Add(a, uint32(D)+88))
	if bm != 0 {
		goto av
	}
	d = 0
aw:
	ds = m.G9
	z = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = m.G15
	if d == z {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(dt)))
	if d == k {
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+84))
	if -1 < dv {
		goto I
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if dw&64 == 0 {
		goto I
	}
	if z == 0 {
		goto ax
	}
	O = 1
	if d == z {
		h = O
		goto a
	}
	if d == k {
		h = O
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aw != 0 {
		goto ay
	}
	ax = d
az:
	if ax == 0 {
		goto aA
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ax)+128))
	if bn != z {
		ax = bn
		goto az
	}
	h = O
a:
	aa = h
p:
	bw = aa
aB:
	if bw == 0 {
		goto aC
	}
o:
	ab = *(*int32)(unsafe.Add(a, uint32(D)+88))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = bx
	if ab == bx {
		goto q
	}
	by = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < by {
		goto q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bz
	if bz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
q:
	dC = m.G17
	bA = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < bA {
		goto aD
	}
	dD = m.G17
	*(*int32)(unsafe.Add(a, uint32(dD))) = bA + 1
aD:
	bB = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = x
	if ac == 0 {
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bC {
		goto r
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bD
	if bD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto s
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	dE = m.G17
	if g == 0 {
		j = dE
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	dF = m.G17
	if 1073741823 < bG {
		j = dF
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	dG = m.G17
	if bH != 0 {
		j = dG
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	dH = m.G17
	j = dH
	goto b
ae:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto aE
	}
	df = m.G22
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, aY, dg)
	a = m.M
	if dh == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	aZ = Fn5413(m, at)
	a = m.M
	if aZ == 0 {
		goto d
	}
	n = aZ
	goto E
af:
	dl = m.Env.PyObject_GetAttr(m, n, a0)
	a = m.M
	r = dl
	goto ag
ah:
	if 1073741823 < Z {
		goto d
	}
	bl = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
ai:
	au = *(*int32)(unsafe.Add(a, uint32(r)+8))
	av = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a3 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a3 + 1
aF:
	a4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a4 + 1
aG:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	N = au
	E = av
	a7 = b + 56
	a8 = 2
	goto aj
av:
	dr = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	d = dr
	goto aw
aC:
	bI = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = x
	if ad == 0 {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if g == 0 {
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto v
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	bP = m.G1
	Fn5410(m, bP+8861, 876, bP+2478)
	a = m.M
	j = 0
	goto b
I:
	dA = m.Env.PyErr_GivenExceptionMatches(m, d, z)
	a = m.M
	if dA != 0 {
		goto o
	}
	dB = m.Env.PyErr_GivenExceptionMatches(m, d, k)
	a = m.M
	bw = dB
	goto aB
ax:
	br = 1
	if d == k {
		h = br
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aC == 0 {
		goto aH
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if 1 <= bs {
		goto aI
	}
	aa = 0
	goto p
aA:
	dx = m.G24
	if z == dx {
		h = O
		goto a
	}
	aB = d
aJ:
	if aB == 0 {
		goto aK
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	if bq != k {
		aB = bq
		goto aJ
	}
	h = O
	goto a
ay:
	bo = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if !(1 <= bo) {
		aa = 0
		goto p
	}
	ay = aw + 16
	az = bo + -1
aL:
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = base.B2i32(bp == z) | base.B2i32(bp == k)
	if aA != 0 {
		h = aA
		goto a
	}
	if az != 0 {
		ay = ay + 4
		az = az + -1
		goto aL
	}
	h = aA
	goto a
aK:
	dy = m.G24
	aa = base.B2i32(k == dy)
	goto p
aH:
	aF = d
aM:
	if aF == 0 {
		goto aN
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aF)+128))
	if bv != k {
		aF = bv
		goto aM
	}
	h = br
	goto a
aI:
	aD = aC + 16
	aE = bs + -1
aO:
	bt = *(*int32)(unsafe.Add(a, uint32(aD)))
	bu = base.B2i32(bt == k)
	if bt == k {
		h = bu
		goto a
	}
	if aE != 0 {
		aD = aD + 4
		aE = aE + -1
		goto aO
	}
	h = bu
	goto a
aN:
	dz = m.G24
	h = base.B2i32(k == dz)
	goto a
am:
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bR + 1
aP:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	i = m.Env.PyObject_VectorcallMethod(m, dK, b+56, int32(-2147483647), aG)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto w
	}
	aH = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		bU = aH
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT
aQ:
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	if bV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if i == 0 {
		B = aG
		C = bQ
		goto e
	}
	dL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dM = m.G14
	if dL != dM {
		goto K
	}
	dN = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, i)
	a = m.M
	if dN == 0 {
		goto K
	}
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if bW <= 1073741823 {
		goto aR
	}
	c = i
x:
	P = 884
	dP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch dP + 1 {
	case 0:
		B = c
		C = P
		goto e
	default:
	case 2:
		goto aS
	}
	b0 = m.G17
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		p = c
		q = b0
		goto f
	}
	b2 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 + 1
	p = c
	q = b2
	goto f
h:
	cR = m.G1
	Fn5410(m, cR+8861, al, cR+2478)
	a = m.M
	p = ak
	q = 0
	goto f
i:
	cP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cP {
		ak = I
		al = K
		goto h
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cQ
	if cQ != 0 {
		ak = I
		al = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	ak = I
	al = K
	goto h
y:
	cN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cN {
		goto L
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cO
	if cO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
L:
	if ai == 0 {
		ak = ah
		al = aj
		goto h
	}
	I = ah
	J = ai
	K = aj
	goto i
M:
	ah = cK
	ai = 0
	U = cL
	aj = cM
	goto y
N:
	if 1073741823 < aI {
		c = ae
		goto x
	}
	bZ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	if bZ != 0 {
		c = ae
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = ae
	goto x
K:
	bY = m.Env.PySequence_List(m, i)
	a = m.M
	if bY != 0 {
		goto aT
	}
	cK = 0
	cL = i
	cM = 882
	goto M
aR:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	ae = i
	aI = bX
	goto N
aT:
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = bY
	aI = dO
	goto N
aS:
	b3 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[82])))
	aJ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[87])))
	dR = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aJ, dR)
	a = m.M
	if Q == 0 {
		goto aU
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b4 {
		o = Q
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4 + 1
	o = Q
O:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dV == 0 {
		goto aV
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(dW)))
	b7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b7 {
		F = af
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b7 + 1
	F = af
P:
	dX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dY = m.G12
	if dX == dY {
		goto aW
	}
	R = o
	cd = -2147483647
	ce = aQ
	G = 0
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	e = Fn5407(m, R, ce, cd)
	a = m.M
	if G == 0 {
		goto z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cf {
		goto z
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cg
	if cg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ch {
		goto Q
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ci
	if ci != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cj {
		goto R
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ck
	if ck != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	if e == 0 {
		B = c
		C = P
		goto e
	}
	dZ = m.G18
	if e == dZ {
		goto S
	}
	d0 = m.G17
	if e == d0 {
		goto S
	}
	d1 = m.G5
	if e != d1 {
		goto aY
	}
S:
	d2 = m.G18
	cn = base.B2i32(e == d2)
aZ:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if cn == 0 {
		goto a0
	}
	if 1073741823 < A {
		goto T
	}
	co = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d3 == 0 {
		goto a1
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d4)))
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cp {
		s = ag
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cp + 1
	s = ag
U:
	d5 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[88])))
	d6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if ct == 0 {
		goto a2
	}
	d7 = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, s, cs)
	a = m.M
	t = d7
a3:
	cu = 884
	if t == 0 {
		cK = c
		cL = s
		cM = cu
		goto M
	}
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto V
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	cx = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[82])))
	aM = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[89])))
	ea = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aM, ea)
	a = m.M
	if S == 0 {
		goto a4
	}
	cy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cy {
		u = S
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cy + 1
	u = S
W:
	ee = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[90])))
	ef = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if cC == 0 {
		goto a5
	}
	eg = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, u, cB)
	a = m.M
	H = eg
a6:
	if H == 0 {
		ah = c
		ai = t
		U = u
		aj = cu
		goto y
	}
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cD {
		goto X
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cE
	if cE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		goto Y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	cH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	ei = m.G17
	ej = m.G18
	if t == H {
		goto a7
	}
	T = ei
a8:
	cJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cJ {
		p = c
		q = T
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cJ + 1
	p = c
	q = T
	goto f
aU:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto a9
	}
	dS = m.G22
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, b5, dT)
	a = m.M
	if dU == 0 {
		B = c
		C = P
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	b6 = Fn5413(m, aJ)
	a = m.M
	if b6 == 0 {
		B = c
		C = P
		goto e
	}
	o = b6
	goto O
aV:
	b8 = Fn5543(m, c, 0)
	a = m.M
	if b8 != 0 {
		F = b8
		goto P
	}
	I = c
	J = o
	K = 884
	goto i
aW:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b9 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b9 + 1
ba:
	ca = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ca {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ca + 1
bb:
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cb {
		goto aa
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cc
	if cc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	R = aK
	cd = 2
	ce = b + 56
	G = aL
	goto aX
aY:
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cl <= cm {
		cn = cm
		goto aZ
	}
	ah = c
	ai = cl
	U = e
	aj = 884
	goto y
a1:
	cq = 0
	cr = Fn5543(m, c, cq)
	a = m.M
	if cr == cq {
		B = c
		C = P
		goto e
	}
	s = cr
	goto U
a0:
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	if A == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	p = c
	q = e
	goto f
a2:
	d8 = m.Env.PyObject_GetAttr(m, s, cs)
	a = m.M
	t = d8
	goto a3
a4:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto ab
	}
	eb = m.G22
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, cz, ec)
	a = m.M
	if ed != 0 {
		goto bc
	}
	I = c
	J = t
	K = 884
	goto i
ab:
	cA = Fn5413(m, aM)
	a = m.M
	if cA != 0 {
		u = cA
		goto W
	}
	I = c
	J = t
	K = 884
	goto i
bc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
a5:
	eh = m.Env.PyObject_GetAttr(m, u, cB)
	a = m.M
	H = eh
	goto a6
a7:
	T = ej
	goto a8
}
func Fn6044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, cF, b, aD, ak, al, aE, am, aF, an, aG, cG, cH, aH, cI, aI int32
	var cJ, aJ, P, cK, ao, cL, Q, aK, ap, aq, aL, ar, aM, cM, aN, cN int32
	var aO, x, cO, aP, aQ, cP, cQ, cR, i, aR, R, j, as, aS, cS, aT int32
	var aU, y, cT, cU, aV, aW, aX, aY, aZ, f, a0, a1, cV, at, cW, z int32
	var a2, a3, cX, cY, cZ, a4, k, c0, c1, au, av, a5, a6, a7, a8, a9 int32
	var A, v, ba, c, bb, bc, bd, be, c2, c3, c4, c5, bf, bg, bh, c6 int32
	var aw, c7, B, bi, bj, c8, c9, da, bk, db, dc, dd, de, bl, bm, ax int32
	var df, bn, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, S, l, bo int32
	var dr, ds, dt, bp, C, T, bq, du, dv, D, br, bs, bt, ay, bu, bv int32
	var bw, bx, by, q, bz, bA, bB, bC, U, bD, dw, bE, bF, r, dx, dy int32
	var bG, bH, bI, bJ, s, bK, dz, E, dA, dB, dC, dD, dE, bL, bM, bN int32
	var bO, bP, g, bQ, V, bR, dF, bS, bT, t, dG, F, bU, bV, bW, bX int32
	var bY, dH, bZ, b0, b1, b2, n, b3, b4, dI, G, dJ, dK, dL, dM, dN int32
	var h, H, b5, b6, b7, b8, b9, ca, cb, dO, dP, cc, cd, ce, dQ, W int32
	var az, cf, w, cg, ch, o, ci, cj, X, Y, Z, ck, cl, I, J, K int32
	var d, e, cm, dR, aA, aB, aa, cn, L, N, co, u, p, cp, cq, ab int32
	var cr, cs, ac, ct, cu, ad, cv, cw, cx, ae, dS, dT, dU, af, cy, cz int32
	var ag, cA, cB, ah, cC, cD, cE, O int32
	var dV, dW, aC, ai int64
	_, _, _, _, _, _ = cO, cR, cT, dx, dG, dU
	aj = 0
	cF = m.G0
	b = cF - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aD = m.G1
	dV = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dW
	if l3 == aj {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto i
	}
	if ak == 0 {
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
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 22471
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27635
	cO = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto T
	}
	aP = x + 6745
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	if l2 < 2 {
		goto V
	}
	aQ = 3
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	cP = m.G15
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, x+124861, b)
	a = m.M
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ag == 0 {
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cA {
		goto j
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cB
	if cB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ah == 0 {
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cC {
		goto k
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cD
	if cD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	cE = m.G1
	Fn5700(m, cE+22420, 1115, cE+3818)
	a = m.M
	O = 0
d:
	m.G0 = b + 112
	return O
i:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cy {
		goto c
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cz
	if cz != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 22471
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 27635
	dS = m.G15
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, ae+124861, b+32)
	a = m.M
	goto i
b:
	aR = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[93])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+92))
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[94])))
	if aS < 1 {
		goto v
	}
	cS = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if cS != 12 {
		goto v
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[94]))) = aU
	y = *(*int32)(unsafe.Add(a, uint32(aT+1000052+aU<<2)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	cT = m.Env.PyObject_Init(m, y, R)
	a = m.M
	m.Env.PyObject_GC_Track(m, y)
	a = m.M
	f = y
X:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = as
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + 1
Y:
	a1 = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[95])))
	at = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[96])))
	cW = *(*int32)(unsafe.Add(a, uint32(at)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cV, at, cW)
	a = m.M
	if z == 0 {
		goto Z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		k = z
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a2 + 1
	k = z
w:
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c1 = m.G12
	if c0 == c1 {
		goto aa
	}
	a9 = b + 68
	A = k
	v = 0
	ba = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	c = Fn5687(m, A, a9, ba)
	a = m.M
	if v == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto x
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if c != 0 {
		goto ac
	}
	L = f
	N = 1116
e:
	co = m.G1
	Fn5700(m, co+22420, N, co+3818)
	a = m.M
	u = L
	p = 0
f:
	cp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cp {
		goto y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cq
	if cq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ab == 0 {
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		goto m
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ac == 0 {
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ct {
		goto n
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cu
	if cu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ad == 0 {
		O = p
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cv {
		O = p
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cw
	if cw != 0 {
		O = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	O = p
	goto d
q:
	switch l2 + -2 {
	case 0:
		ap = aj
		goto z
	case 1:
		goto ad
	default:
		goto S
	}
r:
	cG = m.G1
	cH = Fn5903(m, l3, l1+l2<<2, b+64, b+88, l2, ak, cG+22471)
	a = m.M
	if cH < 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aH != 0 {
		P = aH
		goto ae
	}
	cI = m.G17
	aI = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < aI {
		goto af
	}
	cJ = m.G17
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aI + 1
af:
	aJ = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	P = aJ
ae:
	if 1 < uint32(l2) {
		i = P
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if cK == 0 {
		cx = l2
		goto u
	}
	ao = l2 + 1
	if ao == 2 {
		i = P
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+88+ao<<2)))
	if cL == 0 {
		cx = ao
		goto u
	}
	i = P
	goto b
s:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aG {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aG + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	goto r
t:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aF {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aF + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	goto s
R:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aE {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aE + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	goto t
z:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aM + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	if ap != 0 {
		i = ap
		goto b
	}
	cM = m.G17
	aN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aN {
		goto al
	}
	cN = m.G17
	*(*int32)(unsafe.Add(a, uint32(cN))) = aN + 1
al:
	aO = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	i = aO
	goto b
ad:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	ap = Q
	goto z
T:
	aP = x + 7219
	goto U
V:
	aQ = 2
	goto W
v:
	cU = *(*int32)(unsafe.Add(a, uint32(R)+152))
	aV = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, R, 0)
	a = m.M
	if aV != 0 {
		f = aV
		goto X
	}
	aW = 1115
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		L = aX
		N = aW
		goto e
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	L = aZ
	N = aW
	goto e
Z:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto A
	}
	cX = m.G22
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, a3, cY)
	a = m.M
	if cZ != 0 {
		goto an
	}
	L = f
	N = 1116
	goto e
A:
	a4 = Fn5703(m, at)
	a = m.M
	if a4 != 0 {
		k = a4
		goto w
	}
	L = f
	N = 1116
	goto e
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
aa:
	au = *(*int32)(unsafe.Add(a, uint32(k)+8))
	av = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a5 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a5 + 1
ao:
	a6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a6 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a6 + 1
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	a9 = b + 64
	A = au
	v = av
	ba = 2
	goto ab
ac:
	c2 = m.G18
	if c == c2 {
		goto C
	}
	c3 = m.G17
	if c == c3 {
		goto C
	}
	c4 = m.G5
	if c != c4 {
		goto aq
	}
C:
	c5 = m.G18
	bg = base.B2i32(c == c5)
ar:
	if bg == 0 {
		goto as
	}
	bh = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[95])))
	aw = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[101])))
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, c6, aw, c7)
	a = m.M
	if B == 0 {
		goto at
	}
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		q = B
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bi + 1
	q = B
D:
	bz = m.Env.PyObject_IsInstance(m, j, q)
	a = m.M
	if bz != -1 {
		goto au
	}
	X = c
	Y = q
	Z = 1118
av:
	ck = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ck {
		d = X
		e = Z
		goto a
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cl
	if cl != 0 {
		d = X
		e = Z
		goto a
	}
	I = X
	J = Y
	K = Z
g:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = I
	e = K
a:
	cm = m.G1
	Fn5700(m, cm+22420, e, cm+3818)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = d
	aB = dR
	aa = 0
aw:
	if 1073741823 < aB {
		u = f
		p = aa
		goto f
	}
	cn = aB + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cn
	if cn != 0 {
		u = f
		p = aa
		goto f
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	u = f
	p = aa
	goto f
aq:
	bf = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bf {
		bg = bf
		goto ar
	}
	d = c
	e = 1117
	goto a
h:
	ci = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ci {
		u = f
		p = o
		goto f
	}
	cj = ci + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = cj
	aA = o
	aB = cj
	aa = o
	goto aw
as:
	db = m.G18
	if i == db {
		goto E
	}
	dc = m.G17
	if i == dc {
		goto E
	}
	dd = m.G5
	if i != dd {
		goto ax
	}
E:
	de = m.G18
	bm = base.B2i32(i == de)
ay:
	if bm != 0 {
		goto az
	}
	o = c
	goto h
at:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto F
	}
	c8 = m.G22
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, bj, c9)
	a = m.M
	if da != 0 {
		goto aA
	}
	d = c
	e = 1118
	goto a
F:
	bk = Fn5703(m, aw)
	a = m.M
	if bk != 0 {
		q = bk
		goto D
	}
	d = c
	e = 1118
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ax:
	bl = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bl {
		bm = bl
		goto ay
	}
	d = c
	e = 1125
	goto a
az:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+4))
	df = m.G27
	if ax != df {
		goto aB
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bn + 1
aC:
	l = j
aD:
	bo = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	dt = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+16))
	C = Fn5912(m, b+64, 3, dt+52, bp<<25>>31+int32(uint32(bp)>>2)&7)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if C == 0 {
		goto aE
	}
	if 1073741823 < T {
		goto G
	}
	bq = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	du = m.G15
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	D = Fn5687(m, dv, b+108, -2147483647)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	bt = 1126
	if D == 0 {
		d = c
		e = bt
		goto a
	}
	ay = 0
	Fn5735(m, D, ay, ay, ay)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		d = c
		e = bt
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	bw = 1126
	if bv == 0 {
		I = c
		J = D
		K = bw
		goto g
	}
	d = c
	e = bw
	goto a
aB:
	dg = m.G26
	if ax != dg {
		goto aF
	}
	dh = m.G26
	di = *(*int32)(unsafe.Add(a, uint32(dh)+44))
	dj = m.T0[di].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	S = dj
I:
	if S != 0 {
		l = S
		goto aD
	}
	d = c
	e = 1126
	goto a
aF:
	dk = m.G10
	if ax == dk {
		dl = m.G10
		dm = *(*int32)(unsafe.Add(a, uint32(dl)+44))
		dn = m.T0[dm].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		S = dn
		goto I
	}
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[97])))
	dq = m.Env.PyObject_Format(m, j, dp)
	a = m.M
	S = dq
	goto I
aE:
	if !(T <= 1073741823) {
		d = c
		e = 1126
		goto a
	}
	bx = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	by = 1126
	if bx != 0 {
		d = c
		e = by
		goto a
	}
	I = c
	J = l
	K = by
	goto g
au:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		goto J
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if bz == 0 {
		g = c
		goto aG
	}
	bC = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[102])))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[103])))
	if bD < 1 {
		goto K
	}
	dw = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if dw != 28 {
		goto K
	}
	bE = m.G1
	bF = bD + -1
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[103]))) = bF
	r = *(*int32)(unsafe.Add(a, uint32(bE+1000052+bF<<2)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 0
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(r))) = aC
	dx = m.Env.PyObject_Init(m, r, U)
	a = m.M
	m.Env.PyObject_GC_Track(m, r)
	a = m.M
	s = r
aH:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bK + 1
aI:
	dz = m.G2
	E = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[105])))
	dB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[106])))
	dC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[107])))
	dD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[108])))
	dE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[109])))
	bL = Fn6046(m, dA, dz+3037, dB, s, dC, dD, dE)
	a = m.M
	if bL == 0 {
		F = s
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto M
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	g = bL
aG:
	bQ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[110])))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[111])))
	if bR < 1 {
		goto N
	}
	dF = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if dF != 32 {
		goto N
	}
	bS = m.G1
	bT = bR + -1
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[111]))) = bT
	t = *(*int32)(unsafe.Add(a, uint32(bS+1000052+bT<<2)+uint32(_consts[112])))
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(t))) = ai
	dG = m.Env.PyObject_Init(m, t, V)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	n = t
aJ:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b3 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b4 + 1
aL:
	dI = m.G2
	G = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[105])))
	dK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[113])))
	dL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[107])))
	dM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[108])))
	dN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[109])))
	h = Fn6046(m, dJ, dI+3038, dK, n, dL, dM, dN)
	a = m.M
	if h != 0 {
		goto aM
	}
	H = n
O:
	b5 = 1124
	b6 = m.G1
	Fn5700(m, b6+33267, b5, b6+3818)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b7 {
		d = g
		e = b5
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b8
	b9 = 1124
	if b8 == 0 {
		I = g
		J = H
		K = b9
		goto g
	}
	d = g
	e = b9
	goto a
aM:
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ca {
		goto P
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	if cb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	dO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dP = m.G13
	if dO != dP {
		goto aN
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if cc <= 1073741823 {
		goto aO
	}
	w = h
p:
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		o = w
		goto h
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		o = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = w
	goto h
N:
	dH = *(*int32)(unsafe.Add(a, uint32(V)+152))
	bZ = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, V, 0)
	a = m.M
	if bZ != 0 {
		n = bZ
		goto aJ
	}
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		H = b0
		goto O
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 + 1
	H = b2
	goto O
o:
	bU = 1123
	bV = m.G1
	Fn5700(m, bV+33267, bU, bV+3818)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		d = c
		e = bU
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bX
	bY = 1123
	if bX == 0 {
		I = c
		J = F
		K = bY
		goto g
	}
	d = c
	e = bY
	goto a
K:
	dy = *(*int32)(unsafe.Add(a, uint32(U)+152))
	bG = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, U, 0)
	a = m.M
	if bG != 0 {
		s = bG
		goto aH
	}
	bH = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < bI {
		F = bH
		goto o
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI + 1
	F = bJ
	goto o
Q:
	if 1073741823 < az {
		w = W
		goto p
	}
	cf = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	if cf != 0 {
		w = W
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	w = W
	goto p
aN:
	ce = m.Env.PySequence_Tuple(m, h)
	a = m.M
	if ce != 0 {
		goto aP
	}
	X = g
	Y = h
	Z = 1124
	goto av
aO:
	cd = cc + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cd
	W = h
	az = cd
	goto Q
aP:
	dQ = *(*int32)(unsafe.Add(a, uint32(h)))
	W = ce
	az = dQ
	goto Q
}
func Fn6647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, cu, b, aD, N, aE, ae, aF, af, aG, ag, aH, ah, cv, cw, ai int32
	var aI, aj, aJ, ak, aK, O, cx, cy, cz, al, cA, cB, aL, aM, am, an int32
	var cC, ao, ap, w, x, cD, cE, cF, cG, aN, i, p, aO, aP, cH, cI int32
	var cJ, d, aQ, aR, cK, cL, cM, cN, aS, aT, aU, aV, cO, aq, cP, B int32
	var aW, aX, cQ, cR, cS, aY, o, aZ, P, a0, a1, cT, ar, cU, C, a2 int32
	var a3, cV, cW, cX, a4, as, a5, l, cY, a6, cZ, a7, c0, c1, f, at int32
	var a8, a9, au, c2, ba, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var Q, bb, g, de, bc, df, bd, dg, dh, n, R, di, be, dj, bf, dk int32
	var dl, e, bg, bh, av, dm, bi, bj, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, S, dy, T, aw, bk, j, ax, dz, dA, dB, bl, dC, dD int32
	var bm, bn, bo, bp, bq, y, br, bs, bt, bu, dE, dF, ay, az, bv, bw int32
	var bx, by, bz, bA, k, z, bB, dG, q, bC, U, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, r, dH, dI, dJ, bN, bO, bP, V, aA, dK, dL int32
	var dM, bQ, bR, dN, dO, h, bS, bT, bU, bV, dP, dQ, bW, bX, aB, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, A, D, E, F, b6, b7, G, H, I int32
	var J, b8, b9, s, t, u, ca, cb, cc, cd, c, ce, W, cf, cg, v int32
	var X, ch, ci, Y, cj, ck, Z, cl, cm, K, aa, dR, dS, dT, ab, cn int32
	var co, ac, cp, cq, ad, cr, cs, ct, L int32
	var dU, dV int64
	_, _ = cz, dT
	aC = 0
	cu = m.G0
	b = cu - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aD = m.G1
	dU = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dV
	if l3 == aC {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto d
	}
	if N == 0 {
		goto t
	}
	aE = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 101609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 27635
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, O+124861, b)
	a = m.M
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto h
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
h:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cr {
		goto i
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cs
	if cs != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	ct = m.G1
	Fn6546(m, ct+101495, 62, ct+2985)
	a = m.M
	L = 0
f:
	m.G0 = b + 112
	return L
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab == 0 {
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cn {
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = co
	if co != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 101609
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 27635
	dR = m.G15
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, aa+124861, b+32)
	a = m.M
	goto d
X:
	K = x + 2
	goto c
Y:
	K = x + 3
	goto c
Z:
	K = l2 + an
	goto c
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aO + 1
aa:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	d = m.Env.PyObject_VectorcallMethod(m, cJ, b+80, int32(-2147483645), int32(0))
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if d == 0 {
		goto ab
	}
	cK = m.G18
	if d == cK {
		goto x
	}
	cL = m.G17
	if d == cL {
		goto x
	}
	cM = m.G5
	if d != cM {
		goto ac
	}
x:
	cN = m.G18
	aU = base.B2i32(d == cN)
ad:
	if aU == 0 {
		goto b
	}
	if aP == d {
		goto b
	}
	aV = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[117])))
	aq = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[118])))
	cP = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cO, aq, cP)
	a = m.M
	if B == 0 {
		goto ae
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		o = B
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aW + 1
	o = B
y:
	aZ = m.Env.PyObject_IsInstance(m, d, o)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if aZ == -1 {
		goto af
	}
	if 1073741823 < P {
		goto z
	}
	a0 = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if aZ == 0 {
		goto b
	}
	a1 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[117])))
	ar = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[119])))
	cU = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cT, ar, cU)
	a = m.M
	if C == 0 {
		goto ag
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		l = C
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a2 + 1
	l = C
A:
	cY = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[120])))
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if a7 == 0 {
		goto ah
	}
	c0 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, l, a6)
	a = m.M
	f = c0
ai:
	at = 0
	if f != 0 {
		goto aj
	}
	b4 = l
	b5 = 65
ak:
	A = b4
	D = 0
	E = b5
	F = at
j:
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b6 {
		goto B
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b7
	if b7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	if f == 0 {
		s = D
		t = E
		u = F
		goto k
	}
	G = D
	H = E
	I = f
	J = F
C:
	b8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b8 {
		s = G
		t = H
		u = J
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b9
	if b9 != 0 {
		s = G
		t = H
		u = J
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	s = G
	t = H
	u = J
k:
	if s == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	if u == 0 {
		c = t
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		c = t
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = t
a:
	ce = m.G1
	Fn6546(m, ce+101495, c, ce+2985)
	a = m.M
	W = 0
al:
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		v = W
		goto m
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cg
	if cg != 0 {
		v = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = W
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto n
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cj {
		goto o
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ck
	if ck != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		L = v
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		L = v
		goto f
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cm
	if cm != 0 {
		L = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	L = v
	goto f
D:
	aL = 3
	aM = l2 & aL
	if aM == aL {
		ap = l2
		goto am
	}
	am = b + 56 + l2<<2
	an = 0
an:
	cC = *(*int32)(unsafe.Add(a, uint32(am)))
	if cC == 0 {
		goto Z
	}
	ao = an + 1
	if aM^ao != 3 {
		am = am + 4
		an = ao
		goto an
	}
	ap = l2 + ao
am:
	if uint32(l2) < 3 {
		goto g
	}
	w = b + 56 + ap<<2
	x = ap
ao:
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if cD == 0 {
		K = x
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cE != 0 {
		goto ap
	}
	K = x + 1
	goto c
U:
	al = 0
	cA = m.G1
	cB = Fn6648(m, l3, aE, b+80, al, b+56, l2, N, cA+101609, al)
	a = m.M
	if cB < al {
		goto d
	}
	goto D
t:
	if l2 != 3 {
		goto W
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aI {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aI + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aJ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aJ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	goto g
u:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = 0
	cv = m.G1
	cw = Fn6648(m, l3, aE, b+80, ah, b+56, l2, N, cv+101609, ah)
	a = m.M
	if cw < ah {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto D
v:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aG {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto u
V:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	goto v
ap:
	cF = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cF == 0 {
		goto X
	}
	cG = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cG == 0 {
		goto Y
	}
	aN = x + 4
	if aN != 3 {
		w = w + 16
		x = aN
		goto ao
	}
	goto g
ab:
	aT = m.G1
	Fn6546(m, aT+101495, 63, aT+2985)
	a = m.M
	v = 0
	goto m
ac:
	aS = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aS {
		aU = aS
		goto ad
	}
	c = 64
	goto a
aw:
	b1 = 0
	if k == b1 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b2 {
		goto p
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b3
	if b3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	G = b1
	H = 65
	I = z
	J = y
	goto C
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto ax
	}
	dH = m.G1
	dI = m.G6
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	m.Env.PyErr_SetString(m, dJ, dH+51400)
	a = m.M
	c = 70
	goto a
ae:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto E
	}
	cQ = m.G22
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, aX, cR)
	a = m.M
	if cS != 0 {
		goto ay
	}
	c = 64
	goto a
E:
	aY = Fn6549(m, aq)
	a = m.M
	if aY != 0 {
		o = aY
		goto y
	}
	c = 64
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
af:
	as = 64
	if 1073741823 < P {
		c = as
		goto a
	}
	a5 = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a5
	if a5 != 0 {
		c = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = as
	goto a
ag:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto F
	}
	cV = m.G22
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, a3, cW)
	a = m.M
	if cX != 0 {
		goto az
	}
	c = 65
	goto a
F:
	a4 = Fn6549(m, ar)
	a = m.M
	if a4 != 0 {
		l = a4
		goto A
	}
	c = 65
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ah:
	c1 = m.Env.PyObject_GetAttr(m, l, a6)
	a = m.M
	f = c1
	goto ai
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	au = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c2 = m.G27
	if au != c2 {
		goto aA
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		g = i
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ba + 1
	g = i
H:
	de = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[121])))
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bd == 0 {
		goto aB
	}
	dg = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, d, bc)
	a = m.M
	n = dg
aC:
	R = 66
	if n == 0 {
		b4 = g
		b5 = R
		goto ak
	}
	di = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[122])))
	dj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bf == 0 {
		goto aD
	}
	dk = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, n, be)
	a = m.M
	e = dk
aE:
	if e == 0 {
		A = g
		D = n
		E = R
		F = at
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dm = m.G27
	if av != dm {
		goto aF
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if bi <= 1073741823 {
		goto aG
	}
	j = e
q:
	ax = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	bl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	dC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bn = 25
	bo = 31
	bp = 2
	bq = 7
	y = Fn6649(m, b+80, 5, dC+dD+46, bm<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bm)>>(uint(bp)%32))&bq|(bl<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bl)>>(uint(bp)%32))&bq))
	a = m.M
	if y == 0 {
		A = g
		D = j
		E = R
		F = at
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	dE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dF = m.G12
	if dE == dF {
		goto aH
	}
	bz = b + 72
	bA = -2147483647
	k = 0
	z = f
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bB = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dG
	q = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[127])))
	if q == 0 {
		goto aw
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bC + 1
aJ:
	U = m.Env.PyObject_Vectorcall(m, z, bz, bA, q)
	a = m.M
	if k == 0 {
		goto r
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bD {
		goto r
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bE
	if bE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	if U != 0 {
		goto aK
	}
	c = 65
	goto a
aA:
	c3 = m.G26
	if au != c3 {
		goto aL
	}
	c4 = m.G26
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+44))
	c6 = m.T0[c5].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	Q = c6
O:
	if Q != 0 {
		g = Q
		goto H
	}
	bb = 0
	G = bb
	H = 66
	I = f
	J = bb
	goto C
aL:
	c7 = m.G10
	if au == c7 {
		c8 = m.G10
		c9 = *(*int32)(unsafe.Add(a, uint32(c8)+44))
		da = m.T0[c9].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		Q = da
		goto O
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[128])))
	dd = m.Env.PyObject_Format(m, i, dc)
	a = m.M
	Q = dd
	goto O
aB:
	dh = m.Env.PyObject_GetAttr(m, d, bc)
	a = m.M
	n = dh
	goto aC
aD:
	dl = m.Env.PyObject_GetAttr(m, n, be)
	a = m.M
	e = dl
	goto aE
P:
	if 1073741823 < aw {
		j = T
		goto q
	}
	bk = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		j = T
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = T
	goto q
aF:
	dn = m.G26
	if av != dn {
		goto aM
	}
	do = m.G26
	dp = *(*int32)(unsafe.Add(a, uint32(do)+44))
	dq = m.T0[dp].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	S = dq
Q:
	if S != 0 {
		goto aN
	}
	A = g
	D = 0
	E = R
	F = e
	goto j
aG:
	bj = bi + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	T = e
	aw = bj
	goto P
aM:
	dr = m.G10
	if av == dr {
		ds = m.G10
		dt = *(*int32)(unsafe.Add(a, uint32(ds)+44))
		du = m.T0[dt].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		S = du
		goto Q
	}
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[128])))
	dx = m.Env.PyObject_Format(m, e, dw)
	a = m.M
	S = dx
	goto Q
aN:
	dy = *(*int32)(unsafe.Add(a, uint32(e)))
	T = S
	aw = dy
	goto P
aH:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bv + 1
aO:
	bw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bw {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bw + 1
aP:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto R
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	bz = b + 68
	bA = 2
	k = az
	z = ay
	goto aI
aK:
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		goto b
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bM
	if bM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto b
ax:
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bN {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bN + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	bO = b + 72
	bP = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[129])))
	aA = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[130])))
	if aA != dK {
		goto aR
	}
	bQ = 24
aS:
	bR = *(*int32)(unsafe.Add(a, uint32(V+bQ)))
	if bR == 0 {
		goto S
	}
	dN = m.T0[bR].(func(*base.Module, int32, int32, int32, int32) int32)(m, V, bO, -2147483646, 0)
	a = m.M
	h = dN
aT:
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bS {
		goto T
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bT
	if bT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	bU = 70
	if h == 0 {
		c = bU
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bV + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bW = m.Env.PyObject_VectorcallMethod(m, dQ, b+68, int32(-2147483645), int32(0))
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		goto s
	}
	aB = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		bZ = aB
		goto aV
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		goto s
	}
	bZ = bY
aV:
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b0
	if b0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if bW == 0 {
		c = bU
		goto a
	}
	W = bW
	goto al
S:
	dO = m.Env.PyObject_VectorcallDict(m, V, bO, int32(-2147483646), int32(0))
	a = m.M
	h = dO
	goto aT
aR:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+85)))
	if dL&8 == 0 {
		goto S
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	bQ = dM
	goto aS
}
func Fn6843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, cN, b, cO, am, an, aR, cP, cQ, E, U, cR, cS, cT, V, aS int32
	var J, y, W, cU, cV, cW, aT, aU, cX, aV, cY, aW, cZ, c0, h, ao int32
	var ap, aX, c1, c2, aY, aZ, a0, X, a1, c3, a2, c4, aq, Y, Z, aa int32
	var a3, f, ab, K, ar, i, j, z, k, c5, c6, a4, c7, as, a5, at int32
	var a6, a7, au, av, a8, a9, c8, c9, da, aw, ba, bb, bc, bd, be, bf int32
	var bg, bh, ac, c, bi, bj, bk, bl, db, ax, dc, L, bm, bn, dd, de int32
	var df, bo, F, bp, bq, br, bs, ad, bt, dg, dh, bu, bv, bw, d, di int32
	var bx, dj, dk, dl, by, dm, bz, dn, do, bA, dp, bB, bC, bD, bE, G int32
	var bF, dq, dr, ay, az, bG, bH, ds, ae, af, ag, aA, aB, g, bI, bJ int32
	var bK, bL, A, B, dt, du, aC, bM, dv, aD, aE, bN, dw, bO, dx, aF int32
	var dy, aG, bP, dz, aH, dA, dB, aI, bQ, bR, aJ, bS, aK, bT, bU, dC int32
	var dD, dE, ah, bV, bW, bX, bY, bZ, dF, dG, dH, e, dI, dJ, N, O int32
	var b0, P, b1, b2, b3, Q, dK, dL, dM, dN, dO, b4, b5, b6, dP, C int32
	var b7, b8, b9, dQ, aL, H, R, ca, dR, cb, cc, dS, dT, dU, ai, cd int32
	var ce, dV, dW, dX, dY, aM, cf, cg, dZ, d0, d1, aj, ch, ci, cj, ck int32
	var cl, l, n, cm, cn, co, cp, d2, cq, d3, d4, aN, aO, aP, I, cr int32
	var cs, o, p, q, r, s, t, ct, cu, cv, cw, cx, cy, u, v, w int32
	var x, cz, cA, cB, cC, cD, cE, cF, cG, ak, cH, cI, S, cJ, D, al int32
	var cK, cL, cM, T int32
	var d5 int64
	_, _, _, _, _, _, _ = cT, cW, dl, dP, dU, dY, d4
	aQ = 0
	cN = m.G0
	b = cN - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	cO = m.G1
	d5 = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d5
	if l3 == aQ {
		goto C
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto d
	}
	if am == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W + 75296
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W + 125320
	cU = m.G15
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, W+124861, b+80)
	a = m.M
d:
	cM = m.G1
	Fn6750(m, cM+75241, 91, cM+2011)
	a = m.M
	T = 0
j:
	m.G0 = b + 160
	return T
g:
	al = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if al == 0 {
		T = D
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cK {
		T = D
		goto j
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cL
	if cL != 0 {
		T = D
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	T = D
	goto j
h:
	cJ = m.G1
	Fn6750(m, cJ+75241, S, cJ+2011)
	a = m.M
	D = 0
	goto g
Y:
	cX = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[133])))
	cY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aW == 0 {
		goto Z
	}
	cZ = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, J, aV)
	a = m.M
	h = cZ
aa:
	ao = 0
	if h != 0 {
		goto ab
	}
	ap = 0
	u = ap
	v = ap
	w = ao
	x = ap
e:
	cz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cz {
		goto E
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cA
	if cA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	if v == 0 {
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cB {
		goto n
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cC
	if cC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	if x == 0 {
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto o
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	if cE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if w == 0 {
		goto p
	}
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cF {
		goto p
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cG
	if cG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	ak = 97
	if u == 0 {
		S = ak
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cH {
		S = ak
		goto h
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cI
	if cI != 0 {
		S = ak
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	S = ak
	goto h
ac:
	if E == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
q:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y != 0 {
		goto Y
	}
	S = 96
	goto h
C:
	if l2 != 1 {
		goto X
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aS {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aS + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	J = V
	goto q
D:
	cP = m.G1
	cQ = Fn6833(m, l3, l1+l2<<2, b+144, b+140, l2, am, cP+75296)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cQ < 0 {
		goto ac
	}
	if l2 != 0 {
		J = E
		goto q
	}
	if E != 0 {
		J = E
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U + 75296
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U + 125320
	cR = m.G15
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, U+124861, b+112)
	a = m.M
	goto d
W:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aR {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aR + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = an
	goto D
Z:
	c0 = m.Env.PyObject_GetAttr(m, J, aV)
	a = m.M
	h = c0
	goto aa
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c1 = m.G14
	if aX == c1 {
		goto af
	}
	c2 = m.G13
	if aX != c2 {
		goto ag
	}
af:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if aY <= 1073741823 {
		goto ah
	}
	f = h
	ab = 0
	K = 0
r:
	ar = 0
	i = ar
	j = ar
	z = ab
	k = ar
s:
	if K != 0 {
		goto ai
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c6 = m.G14
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c5 != c6 {
		goto aj
	}
	if a4 <= z {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c7+z<<2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if a5 < 1073741824 {
		a7 = a5
		au = as
		goto F
	}
	av = as
G:
	ac = z + 1
	c = av
ak:
	if k == 0 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto t
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bk
	bl = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[134])))
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[135])))
	dc = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, db, ax, dc)
	a = m.M
	if L == bk {
		goto al
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bm {
		F = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bm + 1
	F = L
H:
	bp = m.Env.PyObject_IsInstance(m, c, F)
	a = m.M
	if bp != -1 {
		goto am
	}
	bq = 0
	o = i
	p = j
	q = F
	r = bq
	s = bq
	t = c
f:
	if o == 0 {
		goto u
	}
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		goto u
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if t == 0 {
		goto v
	}
	cv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cv {
		goto v
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cw
	if cw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	if p == 0 {
		u = q
		v = r
		w = s
		x = f
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cx {
		u = q
		v = r
		w = s
		x = f
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cy
	if cy != 0 {
		u = q
		v = r
		w = s
		x = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	u = q
	v = r
	w = s
	x = f
	goto e
I:
	if 1073741823 < aq {
		f = Y
		ab = Z
		K = aa
		goto r
	}
	a3 = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		f = Y
		ab = Z
		K = aa
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = Y
	ab = Z
	K = aa
	goto r
ag:
	X = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if X != 0 {
		goto an
	}
	a1 = 0
	u = a1
	v = h
	w = ao
	x = a1
	goto e
ah:
	aZ = aY + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	a0 = 0
	aq = aZ
	Y = h
	Z = a0
	aa = a0
	goto I
an:
	c3 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(c3)+112))
	if a2 == 0 {
		u = 0
		v = h
		w = ao
		x = X
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = c4
	Y = X
	Z = -1
	aa = a2
	goto I
J:
	cs = 0
	o = i
	p = j
	q = cs
	r = cs
	s = cr
	t = c
	goto f
w:
	cr = 0
	goto J
b:
	o = A
	p = B
	q = 0
	r = g
	s = I
	t = c
	goto f
x:
	Fn6732(m, C)
	a = m.M
	Fn6732(m, aN)
	a = m.M
	Fn6732(m, aO)
	a = m.M
	Fn6732(m, aP)
	a = m.M
	I = 0
	goto b
K:
	aN = H
	aO = R
	aP = 0
	goto x
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	d3 = m.G1
	d4 = m.Env.PyErr_Format(m, b4, d3+124945, b+64)
	a = m.M
	I = Q
	goto b
ap:
	cq = 0
	o = l
	p = n
	q = cq
	r = g
	s = cq
	t = c
	goto f
k:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto L
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	if i == 0 {
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if k == 0 {
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto z
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if j == 0 {
		D = y
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		D = y
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		D = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	D = y
	goto g
ai:
	a8 = m.T0[K].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if a8 != 0 {
		ac = z
		c = a8
		goto ak
	}
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto k
	}
	c8 = m.G25
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = Fn6773(m, a9, c9)
	a = m.M
	if da != 0 {
		goto aq
	}
	aw = 0
	o = i
	p = j
	q = aw
	r = aw
	s = aw
	t = k
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(au))) = a7 + 1
	av = au
	goto G
aj:
	if a4 <= z {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+16+z<<2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a6 {
		av = at
		goto G
	}
	a7 = a6
	au = at
	goto F
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
al:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto ar
	}
	dd = m.G22
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bn, de)
	a = m.M
	if df == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	bo = Fn6752(m, ax)
	a = m.M
	if bo == 0 {
		goto w
	}
	F = bo
	goto H
am:
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if bp == 0 {
		goto as
	}
	if 1073741823 < ad {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
at:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	bu = m.Env.PyObject_VectorcallMethod(m, dh, b+144, int32(-2147483647), bt)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto N
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if bu == 0 {
		goto w
	}
	d = bu
O:
	di = m.G5
	if d != di {
		goto au
	}
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bx + 20102
	dj = m.G4
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, bx+125025, b)
	a = m.M
	by = 0
	dm = m.G5
	o = i
	p = j
	q = by
	r = by
	s = dm
	t = c
	goto f
as:
	if 1073741823 < ad {
		d = c
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
	d = c
	goto O
au:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dn = m.G16
	do = m.G1
	if bz == dn {
		goto av
	}
	bA = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[137])))
	dp = m.G35
	if bz != dp {
		goto aw
	}
av:
	bB = m.Env.PyDict_Size(m, d)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if bC <= 1073741823 {
		goto ax
	}
	ag = d
	aA = bB
	aB = 1
P:
	if ag != 0 {
		g = ag
		bI = aA
		bJ = aB
		goto Q
	}
	cr = d
	goto J
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		goto R
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	A = i
	B = j
ay:
	if bJ == 0 {
		goto az
	}
	dt = m.Env.PyDict_Size(m, g)
	a = m.M
	if bI != dt {
		goto aA
	}
	du = m.Env.PyDict_Next(m, g, b+152, b+144, b+156)
	a = m.M
	if du == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bM = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bM {
		aD = aC
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bM + 1
	dv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aD = dv
aB:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bN {
		l = aD
		n = aE
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bN + 1
	dw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	l = aD
	n = dw
c:
	if A == 0 {
		goto A
	}
	cm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cm {
		goto A
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cn
	if cn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	if B == 0 {
		goto B
	}
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < co {
		goto B
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cp
	if cp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	d2 = m.Env.PyDict_SetItem(m, y, l, n)
	a = m.M
	if d2 == 0 {
		A = l
		B = n
		goto ay
	}
	goto ap
S:
	g = G
	bI = 0
	bJ = 0
	goto Q
aw:
	if bA == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	bE = 0
	G = m.Env.PyObject_VectorcallMethod(m, bA, b+144, int32(-2147483647), bE)
	a = m.M
	if G != 0 {
		goto aD
	}
	o = i
	p = j
	q = bE
	r = 0
	s = d
	t = c
	goto f
ax:
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + bD
	ag = d
	aA = bB
	aB = bD
	goto P
l:
	ag = ae
	aA = af
	aB = 0
	goto P
aC:
	ds = m.Env.PyObject_GetIter(m, d)
	a = m.M
	ae = ds
	af = 0
	goto l
aD:
	bF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dq = m.G13
	if bF == dq {
		goto S
	}
	dr = m.G14
	if bF == dr {
		goto S
	}
	ay = m.Env.PyObject_GetIter(m, G)
	a = m.M
	az = 0
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		ae = ay
		af = az
		goto l
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		ae = ay
		af = az
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	ae = ay
	af = az
	goto l
m:
	dI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+87)))
	if dJ&4 == 0 {
		goto aE
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if N != 2 {
		goto aF
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b0 + 1
aG:
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b1 + 1
aH:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		l = O
		n = P
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		l = O
		n = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = O
	n = P
	goto c
aA:
	dF = m.G1
	dG = m.G6
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	m.Env.PyErr_SetString(m, dH, dF+48711)
	a = m.M
	I = 0
	goto b
a:
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		i = A
		j = B
		z = ac
		k = c
		goto s
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		i = A
		j = B
		z = ac
		k = c
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = A
	j = B
	z = ac
	k = c
	goto s
az:
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dx = m.G13
	if bO != dx {
		goto aI
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dy <= aF {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF + 1
	aG = *(*int32)(unsafe.Add(a, uint32(g+16+aF<<2)))
	bP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bP < 1073741824 {
		bR = bP
		aJ = aG
		goto T
	}
	e = aG
	goto m
aJ:
	bS = m.Env.PyIter_Next(m, g)
	a = m.M
	if bS != 0 {
		e = bS
		goto m
	}
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	if bT == 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if bU == 0 {
		goto a
	}
	dC = m.G25
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = Fn6773(m, bU, dD)
	a = m.M
	if dE != 0 {
		goto aK
	}
	I = 0
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bR + 1
	e = aJ
	goto m
aI:
	dz = m.G14
	if bO != dz {
		goto aJ
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dA <= aH {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aH + 1
	dB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(dB+aH<<2)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741824 <= bQ {
		e = aI
		goto m
	}
	bR = bQ
	aJ = aI
	goto T
aK:
	ah = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(aK)+88)) = bV
	if ah == bV {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bW {
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bX
	if bX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto a
aE:
	C = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if C != 0 {
		goto aL
	}
	b7 = 0
	aN = b7
	aO = b7
	aP = e
	goto x
aF:
	Q = 0
	if N < Q {
		I = Q
		goto b
	}
	dK = m.G5
	if e == dK {
		dL = m.G1
		dM = m.G15
		dN = *(*int32)(unsafe.Add(a, uint32(dM)))
		m.Env.PyErr_SetString(m, dN, dL+65775)
		a = m.M
		I = Q
		goto b
	}
	dO = m.G9
	b4 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1 < uint32(N) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	b5 = m.G1
	if N == 1 {
		goto aM
	}
	b6 = 27635
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b5 + b6
	dP = m.Env.PyErr_Format(m, b4, b5+53039, b+48)
	a = m.M
	I = Q
	goto b
aM:
	b6 = 125320
	goto aN
aL:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	dQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(dQ)+112))
	H = m.T0[aL].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if H != 0 {
		goto aO
	}
	ca = 0
aP:
	dR = Fn6844(m)
	a = m.M
	if dR != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ca
	cb = m.G1
	if H != 0 {
		goto aR
	}
	cc = 27635
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb + cc
	dS = m.G9
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, cb+53039, b+16)
	a = m.M
aQ:
	aN = H
	aO = 0
	aP = 0
	goto x
aT:
	ai = m.T0[aL].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if ai == 0 {
		goto aU
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cd {
		goto V
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ce
	if ce != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dV = m.G1
	dW = m.G9
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, dV+124945, b+32)
	a = m.M
	goto K
aO:
	R = m.T0[aL].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if R != 0 {
		goto aT
	}
	ca = 1
	goto aP
aR:
	cc = 125320
	goto aS
aU:
	aM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	if cf == 0 {
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if cg == 0 {
		goto i
	}
	dZ = m.G25
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = Fn6773(m, cg, d0)
	a = m.M
	if d1 == 0 {
		goto K
	}
	aj = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+88)) = ch
	if aj == ch {
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ci {
		goto i
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cj
	if cj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i:
	ck = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ck {
		l = H
		n = R
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cl
	if cl != 0 {
		l = H
		n = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	l = H
	n = R
	goto c
}
func Fn7324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cI, b, aW, cJ, Y, aX, ax, aY, ay, aZ, cK, cL, az, a0, aA, a1 int32
	var Z, cM, cN, cO, cP, cQ, a2, aB, aC, a3, cR, a4, a5, aD, B, C int32
	var cS, cT, cU, cV, a6, cW, aa, ab, a7, a8, a9, aE, i, ba, cX, aF int32
	var cY, K, bb, bc, cZ, c0, c1, bd, j, be, bf, c2, c3, D, aG, c4 int32
	var bg, c5, bh, c6, c7, E, bi, c8, c9, aH, aI, bj, bk, bl, bm, bn int32
	var L, F, bo, aJ, bp, bq, br, bs, bt, bu, bv, bw, da, db, aK, bx int32
	var dc, dd, ac, de, by, df, bz, dg, c, aL, dh, bA, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, ad, k, dt, bB, du, bC, dv, dw, f int32
	var aM, dx, bD, bE, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, ae int32
	var bF, bG, dJ, aN, af, bH, d, dK, dL, o, g, bI, aO, dM, bJ, bK int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, ag, dY, ah, aP, bL int32
	var e, bM, dZ, aQ, d0, N, bN, bO, d1, d2, d3, bP, l, bQ, d4, aR int32
	var d5, O, bR, bS, d6, d7, d8, bT, p, aS, G, bU, bV, h, bW, bX int32
	var bY, bZ, aT, d9, b0, b1, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, ai, b2, el, aU, aj, b3, n, b4, em, en, b5, eo, ep, eq, er int32
	var P, b6, ak, al, am, b7, b8, an, aV, q, r, s, t, ao, ap, H int32
	var aq, ar, b9, ca, cb, cc, cd, Q, R, S, T, U, V, ce, cf, u int32
	var v, w, x, y, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, I, J, cu, z, A, cv, cw, cx, cy, as, cz, cA, at, cB int32
	var cC, W, au, es, et, eu, av, cD, cE, aw, cF, cG, cH, X int32
	var ev int64
	_, _ = cO, eu
	cI = m.G0
	b = cI - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aW = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cJ
	ev = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ev
	if l3 == 0 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto d
	}
	if Y == 0 {
		goto w
	}
	aX = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto x
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 57622
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 27635
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, Z+124861, b)
	a = m.M
e:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw == 0 {
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cF {
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cG
	if cG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
i:
	cH = m.G1
	Fn7263(m, cH+57592, 57, cH+2193)
	a = m.M
	X = 0
f:
	m.G0 = b + 96
	return X
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if av == 0 {
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cD {
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cE
	if cE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 57622
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 27635
	es = m.G15
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, au+124861, b+32)
	a = m.M
	goto d
ad:
	W = B + 2
	goto b
ae:
	W = B + 3
	goto b
g:
	cW = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cW == ab {
		goto af
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if a7 < 1073741824 {
		a9 = a7
		aE = ab
		goto y
	}
	i = ab
z:
	ba = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[140])))
	aF = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[141])))
	cY = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, cX, aF, cY)
	a = m.M
	if K == 0 {
		goto ag
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		j = K
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bb + 1
	j = K
A:
	be = 62
	bf = 0
	c2 = m.G5
	c3 = m.G27
	D = m.Env.PyNumber_Or(m, c3, c2)
	a = m.M
	if D != 0 {
		goto ah
	}
	aG = 0
	Q = bf
	R = aG
	S = j
	T = aG
	U = be
	V = aG
B:
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		u = Q
		v = R
		w = T
		x = U
		y = V
		goto j
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		u = Q
		v = R
		w = T
		x = U
		y = V
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	u = Q
	v = R
	w = T
	x = U
	y = V
j:
	if v == 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cg {
		goto k
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ch
	if ch != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ci {
		goto l
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cj
	if cj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if w == 0 {
		I = u
		J = x
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ck {
		I = u
		J = x
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	if cl != 0 {
		I = u
		J = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	I = u
	J = x
c:
	cu = m.G1
	Fn7263(m, cu+57592, J, cu+2193)
	a = m.M
	z = I
	A = 0
m:
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cv {
		goto C
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	if cw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if z == 0 {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cx {
		goto n
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cy
	if cy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if as == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cz {
		goto o
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cA
	if cA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
o:
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if at == 0 {
		X = A
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cB {
		X = A
		goto f
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cC
	if cC != 0 {
		X = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	X = A
	goto f
D:
	a2 = (2 - l2) & 3
	if a2 == 0 {
		aD = l2
		goto ai
	}
	aB = l2
	aC = b + 56 + l2<<2
	a3 = a2
aj:
	cR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if cR == 0 {
		W = aB
		goto b
	}
	a4 = aB + 1
	a5 = a3 + -1
	if a5 != 0 {
		aB = a4
		aC = aC + 4
		a3 = a5
		goto aj
	}
	aD = a4
ai:
	if uint32(l2+1) < 3 {
		goto g
	}
	B = aD
	C = b + 56 + aD<<2
ak:
	cS = *(*int32)(unsafe.Add(a, uint32(C)))
	if cS == 0 {
		W = B
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if cT != 0 {
		goto al
	}
	W = B + 1
	goto b
aa:
	cP = m.G1
	cQ = Fn7309(m, l3, aX, b+64, b+56, l2, Y, cP+57622)
	a = m.M
	if cQ < 0 {
		goto d
	}
	goto D
w:
	if l2 != 2 {
		goto ac
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a0 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a1 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a1 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	goto g
x:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aZ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aZ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	cK = m.G1
	cL = Fn7309(m, l3, aX, b+64, b+56, l2, Y, cK+57622)
	a = m.M
	if cL < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto D
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aY {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aY + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	goto x
al:
	cU = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if cU == 0 {
		goto ad
	}
	cV = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if cV == 0 {
		goto ae
	}
	a6 = B + 4
	if a6 != 2 {
		B = a6
		C = C + 16
		goto ak
	}
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(aE))) = a9 + 1
	i = aE
	goto z
af:
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a8 {
		i = aa
		goto z
	}
	a9 = a8
	aE = aa
	goto y
p:
	I = 0
	J = 62
	goto c
ag:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aq
	}
	cZ = m.G22
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, bc, c0)
	a = m.M
	if c1 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	bd = Fn7265(m, aF)
	a = m.M
	if bd == 0 {
		goto p
	}
	j = bd
	goto A
ar:
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto E
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto F
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto G
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cr
	if cr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	cs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cs {
		z = c
		A = an
		goto m
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ct
	if ct != 0 {
		z = c
		A = an
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	z = c
	A = an
	goto m
ah:
	c4 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[142])))
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bh == 0 {
		goto as
	}
	c6 = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, i, bg)
	a = m.M
	E = c6
at:
	if E != 0 {
		goto au
	}
	bi = 0
	Q = bf
	R = D
	S = j
	T = bi
	U = be
	V = bi
	goto B
as:
	c7 = m.Env.PyObject_GetAttr(m, i, bg)
	a = m.M
	E = c7
	goto at
au:
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c9 = m.G12
	if c8 == c9 {
		goto av
	}
	bn = b + 68
	L = j
	F = 0
	bo = -2147483646
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	aJ = Fn7260(m, L, bn, bo)
	a = m.M
	if F == 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	if aJ == 0 {
		goto p
	}
	da = m.G5
	if aJ != da {
		c = aJ
		goto r
	}
	db = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[143])))
	bx = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bx {
		ac = aK
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bx + 1
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[143])))
	ac = dd
ax:
	de = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < by {
		c = ac
		goto r
	}
	df = m.G5
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = bz
	if bz != 0 {
		c = ac
		goto r
	}
	dg = m.G5
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	c = ac
r:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = m.G27
	if aL != dh {
		goto ay
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		k = c
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
	k = c
K:
	dt = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[144])))
	du = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bC == 0 {
		goto az
	}
	dv = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, i, bB)
	a = m.M
	f = dv
aA:
	if f != 0 {
		goto aB
	}
	bF = 0
aC:
	bG = 0
	q = 0
	r = bF
	s = bG
	t = bG
a:
	ao = q
	ap = r
	H = 0
	aq = s
	ar = t
L:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b9 {
		goto M
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ca
	if ca != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	if H == 0 {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cb {
		goto s
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cc
	if cc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	cd = 66
	if ap == 0 {
		u = c
		v = ao
		w = aq
		x = cd
		y = ar
		goto j
	}
	Q = c
	R = ao
	S = ap
	T = aq
	U = cd
	V = ar
	goto B
av:
	aH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bj {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bj + 1
aD:
	bk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bk {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bk + 1
aE:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	bn = b + 64
	L = aH
	F = aI
	bo = 3
	goto aw
ay:
	di = m.G26
	if aL != di {
		goto aF
	}
	dj = m.G26
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+44))
	dl = m.T0[dk].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ad = dl
O:
	if ad != 0 {
		k = ad
		goto K
	}
	I = c
	J = 66
	goto c
aF:
	dm = m.G10
	if aL == dm {
		dn = m.G10
		do = *(*int32)(unsafe.Add(a, uint32(dn)+44))
		dp = m.T0[do].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ad = dp
		goto O
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[145])))
	ds = m.Env.PyObject_Format(m, c, dr)
	a = m.M
	ad = ds
	goto O
az:
	dw = m.Env.PyObject_GetAttr(m, i, bB)
	a = m.M
	f = dw
	goto aA
h:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	g = Fn7260(m, dL, b+68, -2147483647)
	a = m.M
	if g != 0 {
		goto aG
	}
	bI = 0
	q = bI
	r = bI
	s = o
	t = d
	goto a
P:
	if 1073741823 < aN {
		d = af
		goto h
	}
	bH = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		d = af
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = af
	goto h
aH:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = dJ
	af = ae
	goto P
aB:
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dx = m.G27
	if aM != dx {
		goto aI
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if bD <= 1073741823 {
		goto aJ
	}
	d = f
	goto h
aI:
	dy = m.G26
	if aM != dy {
		goto aK
	}
	dz = m.G26
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+44))
	dB = m.T0[dA].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ae = dB
Q:
	if ae != 0 {
		goto aH
	}
	bF = f
	goto aC
aJ:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	aN = bE
	af = f
	goto P
aK:
	dC = m.G10
	if aM == dC {
		dD = m.G10
		dE = *(*int32)(unsafe.Add(a, uint32(dD)+44))
		dF = m.T0[dE].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ae = dF
		goto Q
	}
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[145])))
	dI = m.Env.PyObject_Format(m, f, dH)
	a = m.M
	ae = dI
	goto Q
aG:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dM = m.G27
	if aO != dM {
		goto aL
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if bJ <= 1073741823 {
		goto aM
	}
	e = g
t:
	bM = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[140])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[147])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aQ, d0)
	a = m.M
	if N == 0 {
		goto aN
	}
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bN {
		l = N
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bN + 1
	l = N
R:
	bQ = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[140])))
	aR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[148])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aR, d5)
	a = m.M
	if O == 0 {
		goto aO
	}
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bR {
		p = O
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bR + 1
	p = O
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	G = Fn7260(m, p, b+68, -2147483647)
	a = m.M
	if G == aS {
		ao = e
		ap = l
		H = p
		aq = aS
		ar = d
		goto L
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		goto T
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	if bV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	h = Fn7260(m, l, b+68, -2147483647)
	a = m.M
	if h != 0 {
		goto aP
	}
	q = e
	r = l
	s = G
	t = d
	goto a
U:
	if 1073741823 < aP {
		e = ah
		goto t
	}
	bL = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		e = ah
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = ah
	goto t
aL:
	dN = m.G26
	if aO != dN {
		goto aQ
	}
	dO = m.G26
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+44))
	dQ = m.T0[dP].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ag = dQ
V:
	if ag != 0 {
		goto aR
	}
	q = 0
	r = g
	s = o
	t = d
	goto a
aM:
	bK = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	ah = g
	aP = bK
	goto U
aQ:
	dR = m.G10
	if aO == dR {
		dS = m.G10
		dT = *(*int32)(unsafe.Add(a, uint32(dS)+44))
		dU = m.T0[dT].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ag = dU
		goto V
	}
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[145])))
	dX = m.Env.PyObject_Format(m, g, dW)
	a = m.M
	ag = dX
	goto V
aR:
	dY = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = ag
	aP = dY
	goto U
u:
	q = e
	r = 0
	s = aV
	t = d
	goto a
aN:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aS
	}
	d1 = m.G22
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bO, d2)
	a = m.M
	if d3 == 0 {
		aV = o
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bP = Fn7265(m, aQ)
	a = m.M
	if bP == 0 {
		aV = o
		goto u
	}
	l = bP
	goto R
aO:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto aT
	}
	d6 = m.G22
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, bS, d7)
	a = m.M
	if d8 == 0 {
		q = e
		r = l
		s = o
		t = d
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bT = Fn7265(m, aR)
	a = m.M
	if bT == 0 {
		q = e
		r = l
		s = o
		t = d
		goto a
	}
	p = bT
	goto S
aP:
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		goto W
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bX
	if bX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	bY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bY {
		goto X
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bZ
	if bZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
X:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d9 = m.G27
	if aT != d9 {
		goto aU
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b0 <= 1073741823 {
		goto aV
	}
	n = h
v:
	b4 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = em
	en = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	eo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	er = *(*int32)(unsafe.Add(a, uint32(n)+8))
	P = 2
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = 25
	al = 31
	am = 7
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	an = Fn7311(m, b+64, 6, eo+ep+eq+er+P, b6<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(b6)>>(uint(P)%32))&am|(b5<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(b5)>>(uint(P)%32))&am)|(b7<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(b7)>>(uint(P)%32))&am)|(b8<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(b8)>>(uint(P)%32))&am))
	a = m.M
	if an != 0 {
		goto ar
	}
	aV = n
	goto u
Y:
	if 1073741823 < aU {
		n = aj
		goto v
	}
	b3 = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b3
	if b3 != 0 {
		n = aj
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = aj
	goto v
aU:
	ea = m.G26
	if aT != ea {
		goto aW
	}
	eb = m.G26
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+44))
	ed = m.T0[ec].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ai = ed
Z:
	if ai != 0 {
		goto aX
	}
	b2 = 0
	ao = e
	ap = b2
	H = h
	aq = b2
	ar = d
	goto L
aV:
	b1 = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	aU = b1
	aj = h
	goto Y
aW:
	ee = m.G10
	if aT == ee {
		ef = m.G10
		eg = *(*int32)(unsafe.Add(a, uint32(ef)+44))
		eh = m.T0[eg].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		ai = eh
		goto Z
	}
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[145])))
	ek = m.Env.PyObject_Format(m, h, ej)
	a = m.M
	ai = ek
	goto Z
aX:
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = el
	aj = ai
	goto Y
}
func Fn8072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c3, b, aU, c4, av, aw, aV, c5, c6, aW, c7, aX, c8, aY, ax, c9 int32
	var ah, da, db, dc, ai, aZ, a0, ay, a1, dd, a2, de, a3, n, df, a4 int32
	var f, dg, a5, dh, aj, di, dj, dk, ak, a6, a7, a8, dl, i, a9, ba int32
	var bb, bc, dm, dn, do, dp, dq, az, bd, dr, ds, k, be, bf, bg, al int32
	var bh, dt, bi, bj, o, du, dv, bk, bl, bm, bn, p, bo, dw, I, dx int32
	var dy, dz, dA, dB, c, bp, bq, br, bs, bt, dC, dD, bu, bv, am, bw int32
	var dE, aA, an, bx, dF, by, aB, bz, J, bA, bB, bC, bD, K, dG, dH int32
	var dI, dJ, aC, bE, bF, dK, dL, dM, ao, bG, ap, bH, aD, bI, aE, bJ int32
	var bK, bL, L, N, O, bM, bN, h, bO, bP, dN, dO, aq, q, bQ, dP int32
	var z, dQ, P, dR, dS, bR, bS, bT, bU, bV, bW, g, d, e, dT, dU int32
	var bX, dV, bY, dW, dX, j, dY, bZ, dZ, b0, d0, d1, A, b1, b2, b3 int32
	var b4, d2, Q, b5, b6, b7, b8, b9, d3, d4, aF, ca, cb, R, cc, cd int32
	var ce, d5, d6, d7, cf, cg, ch, ci, d8, d9, aG, cj, ck, S, cl, cm int32
	var cn, T, co, cp, cq, r, B, cr, aH, ar, aI, cs, ct, ea, eb, ec int32
	var ed, ee, U, aJ, aK, aL, cu, cv, V, aM, aN, aO, cw, cx, aP, W int32
	var aQ, cy, cz, s, cA, cB, cC, cD, as, cE, cF, cG, cH, X, Y, Z int32
	var aa, ab, cI, cJ, aR, cK, C, D, E, F, G, cL, cM, cN, cO, cP int32
	var cQ, cR, t, u, v, H, cS, aS, ac, ad, ae, af, cT, cU, w, x int32
	var y, cV, cW, cX, cY, l, at, cZ, c0, au, c1, c2, ag int32
	var ef, aT int64
	_, _, _, _, _, _, _ = dc, dk, dq, du, dJ, dM, ee
	c3 = m.G0
	b = c3 - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	aU = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c4
	ef = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ef
	if l3 == 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto h
	}
	if av == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj + 65279
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj + 125320
	di = m.G15
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, aj+124861, b+64)
	a = m.M
d:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ak == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
i:
	a8 = m.G1
	Fn7921(m, a8+65221, 167, a8+2740)
	a = m.M
	ag = 0
e:
	m.G0 = b + 144
	return ag
w:
	if i != 0 {
		goto U
	}
	a9 = m.G1
	Fn7921(m, a9+65221, 181, a9+2740)
	a = m.M
	l = 0
f:
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if at == 0 {
		goto j
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cZ {
		goto j
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c0
	if c0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if au == 0 {
		ag = l
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c1 {
		ag = l
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c2
	if c2 != 0 {
		ag = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ag = l
	goto e
V:
	dl = m.Env.PyObject_GetAttr(m, f, a4)
	a = m.M
	i = dl
	goto w
k:
	df = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[153])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if a5 == 0 {
		goto V
	}
	dh = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, f, a4)
	a = m.M
	i = dh
	goto w
u:
	if l2 != 1 {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a1 + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ay
	dd = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < a2 {
		goto X
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(de))) = a2 + 1
X:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a3
	n = a3
	goto k
h:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ai == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto d
v:
	c5 = m.G1
	c6 = Fn8050(m, l3, l1+l2<<2, b+120, b+136, l2, av, c5+65279)
	a = m.M
	if c6 < 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aW != 0 {
		ax = aW
		goto Y
	}
	c7 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < aX {
		goto Z
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = aX + 1
Z:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	ax = aY
Y:
	if l2 != 0 {
		n = ax
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c9 != 0 {
		n = ax
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah + 65279
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah + 125320
	da = m.G15
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, ah+124861, b+96)
	a = m.M
	goto h
S:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aV {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aV + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	goto v
U:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	if bb == 0 {
		goto ab
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if bc != 0 {
		goto ac
	}
ab:
	dm = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dm
	dn = m.G1
	do = m.G15
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, dn+65850, b)
	a = m.M
	aJ = 0
	aK = i
	aL = 181
x:
	cu = 0
	C = cu
	D = aJ
	E = aK
	F = cu
	G = aL
l:
	cL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cL {
		t = C
		u = D
		v = F
		H = G
		goto b
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cM
	if cM != 0 {
		t = C
		u = D
		v = F
		H = G
		goto b
	}
	cN = C
	cO = D
	cP = E
	cQ = F
	cR = G
ad:
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	t = cN
	u = cO
	v = cQ
	H = cR
b:
	cS = m.G1
	Fn7921(m, cS+65221, H, cS+2740)
	a = m.M
	aS = 0
	if u == aS {
		w = t
		x = v
		y = aS
		goto m
	}
	ac = t
	ad = u
	ae = v
	af = aS
y:
	cT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cT {
		w = ac
		x = ae
		y = af
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cU
	if cU != 0 {
		w = ac
		x = ae
		y = af
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	w = ac
	x = ae
	y = af
m:
	if x == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cV {
		goto n
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cW
	if cW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if w == 0 {
		l = y
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cX {
		l = y
		goto f
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cY
	if cY != 0 {
		l = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = y
	goto f
o:
	cK = 0
	C = cK
	D = cK
	E = aR
	F = bd
	G = az
	goto l
z:
	if Z == 0 {
		t = X
		u = Y
		v = aa
		H = ab
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cI {
		t = X
		u = Y
		v = aa
		H = ab
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cJ
	if cJ != 0 {
		t = X
		u = Y
		v = aa
		H = ab
		goto b
	}
	cN = X
	cO = Y
	cP = Z
	cQ = aa
	cR = ab
	goto ad
A:
	cG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cG {
		goto B
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cH
	if cH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
B:
	X = cB
	Y = cF
	Z = cC
	aa = cD
	ab = cE
	goto z
C:
	if W == 0 {
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto p
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	s = 0
	cA = 181
	if aQ == s {
		X = s
		Y = s
		Z = aP
		aa = s
		ab = cA
		goto z
	}
	cB = s
	cC = aP
	cD = s
	as = aQ
	cE = cA
	cF = s
	goto A
q:
	cw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cw {
		goto D
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cx
	if cx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	aP = aO
	W = aM
	aQ = aN
	goto C
r:
	cv = 0
	V = k
	aM = 0
	aN = cv
	aO = cv
	goto q
ac:
	az = 181
	bd = 0
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[154])))
	k = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, i, ds)
	a = m.M
	if k == bd {
		aR = i
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bg = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[155])))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[156])))
	if bh < 1 {
		goto F
	}
	dt = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if dt != 28 {
		goto F
	}
	bi = m.G1
	bj = bh + -1
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[156]))) = bj
	o = *(*int32)(unsafe.Add(a, uint32(bi+1023236+bj<<2)+3268))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 0
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(o))) = aT
	du = m.Env.PyObject_Init(m, o, al)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	p = o
ae:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bo + 1
af:
	dw = m.G2
	I = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[157])))
	dy = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[158])))
	dz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[159])))
	dA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[160])))
	dB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[161])))
	c = Fn8067(m, dx, dw+4290, dy, p, dz, dA, dB)
	a = m.M
	if c == 0 {
		J = p
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = m.G13
	if bt == dC {
		goto ag
	}
	dD = m.G14
	if bt != dD {
		goto ah
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bu != 3 {
		K = bu
		goto I
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		aA = bv
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
	dE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = dE
ai:
	an = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bx {
		by = aA
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bx + 1
	dF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = dF
aj:
	aB = *(*int32)(unsafe.Add(a, uint32(by)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bz <= 1073741823 {
		aE = aB
		bJ = am
		bK = an
		bL = bz
		goto J
	}
	L = aB
	N = am
	O = an
K:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		g = L
		d = N
		e = O
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN == 0 {
		bT = L
		bU = N
		bV = c
		bW = O
		goto L
	}
	g = L
	d = N
	e = O
g:
	dT = m.G5
	if n != dT {
		goto ak
	}
	dU = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[153])))
	dV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bY == 0 {
		goto al
	}
	dW = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, f, bX)
	a = m.M
	j = dW
am:
	if j != 0 {
		goto an
	}
	B = 183
c:
	cr = m.G1
	Fn7921(m, cr+65221, B, cr+2740)
	a = m.M
	ac = g
	ad = d
	ae = e
	af = 0
	goto y
t:
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cs {
		goto M
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ct
	if ct != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	ea = Fn7931(m)
	a = m.M
	if ea != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH
	eb = m.G1
	ec = m.G9
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, eb+53039, b+48)
	a = m.M
ao:
	U = 0
	if q == U {
		aP = U
		W = ar
		aQ = U
		goto C
	}
	V = q
	aM = ar
	aN = U
	aO = U
	goto q
L:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	g = bT
	d = bU
	e = bW
	goto g
ah:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h == 0 {
		aR = c
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto N
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(dO)+112))
	q = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if q != 0 {
		goto ap
	}
	bQ = 0
	aH = dN + 27635
	ar = bQ
	aI = bQ
	goto t
J:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bL + 1
	L = aE
	N = bJ
	O = bK
	goto K
aq:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bG {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bG + 1
ar:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bH + 1
as:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741824 <= bI {
		L = aD
		N = ao
		O = ap
		goto K
	}
	aE = aD
	bJ = ao
	bK = ap
	bL = bI
	goto J
I:
	if K < 4 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	dG = m.G1
	dH = m.G9
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, dG+124945, b+16)
	a = m.M
	aR = c
	goto o
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bD == 3 {
		goto aq
	}
	K = bD
	goto I
s:
	bA = m.G1
	Fn7921(m, bA+34359, 181, bA+2740)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto r
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto r
F:
	dv = *(*int32)(unsafe.Add(a, uint32(al)+152))
	bk = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, al, 0)
	a = m.M
	if bk != 0 {
		p = bk
		goto ae
	}
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		J = bl
		goto s
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	J = bn
	goto s
at:
	aC = 0
	if K < aC {
		aJ = aC
		aK = c
		aL = az
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	bE = m.G1
	if K == 1 {
		goto au
	}
	bF = 27635
av:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bE + bF
	dK = m.G9
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, bE+53039, b+32)
	a = m.M
	aJ = aC
	aK = c
	aL = az
	goto x
au:
	bF = 125320
	goto av
ap:
	dP = m.G1
	z = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if z == 0 {
		aH = dP + 125320
		ar = 0
		aI = 1
		goto t
	}
	dQ = m.G1
	P = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if P == 0 {
		aH = dQ + 27635
		ar = z
		aI = 2
		goto t
	}
	dR = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dS = Fn8074(m, dR, 3)
	a = m.M
	if !(0 <= dS) {
		V = q
		aM = z
		aN = P
		aO = h
		goto q
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		g = P
		d = q
		e = z
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		g = P
		d = q
		e = z
		goto g
	}
	bT = P
	bU = q
	bV = h
	bW = z
	goto L
a:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = g
	ac = g
	ad = d
	ae = e
	af = r
	goto y
ak:
	d5 = m.G18
	if n == d5 {
		goto aw
	}
	d6 = m.G17
	if n != d6 {
		goto ax
	}
aw:
	d7 = m.G18
	cg = base.B2i32(n == d7)
ay:
	if cg == 0 {
		goto az
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ch + 1
aA:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ci
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	aG = m.Env.PyObject_VectorcallMethod(m, d9, b+120, int32(-2147483647), ci)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto O
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	if aG != 0 {
		goto aB
	}
	B = 188
	goto c
al:
	dX = m.Env.PyObject_GetAttr(m, f, bX)
	a = m.M
	j = dX
	goto am
an:
	dY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[163])))
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if b0 == 0 {
		goto aC
	}
	d0 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, j, bZ)
	a = m.M
	A = d0
aD:
	if A != 0 {
		goto aE
	}
	C = g
	D = d
	E = j
	F = e
	G = 183
	goto l
aC:
	d1 = m.Env.PyObject_GetAttr(m, j, bZ)
	a = m.M
	A = d1
	goto aD
aE:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto P
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	d2 = m.G5
	if A != d2 {
		goto aF
	}
	Q = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Q != 0 {
		goto aG
	}
	B = 184
	goto c
aF:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b8 + 1
aH:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b9
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	aF = m.Env.PyObject_VectorcallMethod(m, d4, b+120, int32(-2147483647), b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if aF != 0 {
		goto aI
	}
	B = 186
	goto c
aG:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = d
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b6 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b6 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = e
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		r = Q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b7 + 1
	r = Q
	goto a
aI:
	R = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if R == 0 {
		cB = g
		cC = 0
		cD = e
		as = aF
		cE = 186
		cF = d
		goto A
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = d
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cd + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = e
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ce {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ce + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = aF
	r = R
	goto a
ax:
	cf = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= cf {
		cg = cf
		goto ay
	}
	B = 187
	goto c
az:
	T = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if T != 0 {
		goto aO
	}
	B = 191
	goto c
aB:
	S = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if S == 0 {
		C = g
		D = d
		E = aG
		F = e
		G = 188
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cl + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = d
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = e
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cn + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = aG
	r = S
	goto a
aO:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = co + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = d
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cp + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = e
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cq {
		r = T
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cq + 1
	r = T
	goto a
}
func Fn9076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cD, b, aC, cE, J, aD, ai, aE, aj, aF, cF, cG, ak, aG, al, aH int32
	var K, cH, cI, cJ, cK, cL, aI, am, an, aJ, cM, aK, aL, ao, x, y int32
	var cN, cO, cP, cQ, aM, l, g, ap, z, cR, aq, q, cS, aN, ar, aO int32
	var as, aP, cT, L, d, e, cU, aQ, cV, aR, cW, cX, h, aS, aT, aU int32
	var aV, cY, cZ, c0, c1, c, N, aW, c2, aX, c3, aY, c4, c5, n, aZ int32
	var a0, a1, c6, O, c7, a2, c8, c9, o, F, a3, a4, P, a5, da, a6 int32
	var db, dc, f, a7, a8, dd, de, df, G, a9, at, ba, bb, bc, bd, be int32
	var Q, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, au, bp, bq, br, bs int32
	var bt, A, B, R, S, bu, bv, bw, r, i, C, T, bx, by, bz, bA int32
	var dg, s, p, dh, bB, di, dj, dk, dl, dm, av, bC, aw, bD, dn, bE int32
	var ax, bF, do, dp, ay, bG, bH, bI, dq, dr, j, bJ, bK, bL, ds, dt int32
	var du, dv, bM, bN, bO, bP, dw, bQ, dx, az, bR, bS, aA, bT, bU, aB int32
	var bV, bW, bX, U, bY, bZ, b0, b1, b2, dy, b3, dz, b4, dA, dB, b5 int32
	var D, V, W, dC, dD, X, b6, b7, b8, b9, ca, cb, Y, t, k, cc int32
	var Z, cd, ce, cf, cg, ch, ci, aa, cj, ck, ab, cl, cm, ac, cn, co int32
	var cp, cq, cr, E, u, v, cs, ct, w, ad, cu, cv, ae, cw, cx, H int32
	var af, dE, dF, dG, ag, cy, cz, ah, cA, cB, cC, I int32
	var dH int64
	_, _, _ = cJ, dD, dG
	cD = m.G0
	b = cD - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aC = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cE
	dH = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dH
	if l3 == 0 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto e
	}
	if J == 0 {
		goto F
	}
	aD = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto G
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 19135
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27635
	cH = m.G15
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, K+124861, b)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == 0 {
		goto l
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cA {
		goto l
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cB
	if cB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	cC = m.G1
	Fn8765(m, cC+19095, 2529, cC+3787)
	a = m.M
	I = 0
g:
	m.G0 = b + 96
	return I
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag == 0 {
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cy {
		goto f
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cz
	if cz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 19135
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 27635
	dE = m.G15
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, af+124861, b+32)
	a = m.M
	goto e
ac:
	H = x + 2
	goto b
ad:
	H = x + 3
	goto b
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aq = cR
ae:
	q = *(*int32)(unsafe.Add(a, uint32(aq)))
	if q == 0 {
		goto af
	}
	cS = m.G5
	if q != cS {
		goto ag
	}
af:
	aN = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if aN != 0 {
		aq = aN
		goto ae
	}
	ar = 0
	L = ar
	d = ar
	e = ar
ah:
	cU = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[166])))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aR == 0 {
		goto ai
	}
	cW = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, g, aQ)
	a = m.M
	h = cW
aj:
	if h != 0 {
		goto ak
	}
	A = 0
	B = 2531
c:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	r = A
	i = B
d:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if T == C {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bx {
		goto m
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = by
	if by != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(z)+88))
	dg = m.G36
	if bA == bz {
		t = i
		k = C
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	p = *(*int32)(unsafe.Add(a, uint32(dg)))
	if s == p {
		goto n
	}
	dh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dh)+84))
	if bB&67108864 == 0 {
		goto al
	}
	di = Fn8942(m, s, p)
	a = m.M
	ay = di
H:
	if ay == 0 {
		t = i
		k = C
		goto a
	}
n:
	bG = m.G1
	Fn8765(m, bG+19095, i, bG+3787)
	a = m.M
	Fn8918(m, z, b+92, b+84, b+88)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bH + 1
am:
	bI = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	j = m.Env.PyObject_VectorcallMethod(m, dr, b+72, int32(-2147483646), int32(0))
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		goto I
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	bL = 2536
	if j != 0 {
		goto an
	}
	t = bL
	k = 0
a:
	cc = *(*int32)(unsafe.Add(a, uint32(z)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = L
	if Z == 0 {
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cd {
		goto o
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ce
	if ce != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	if d == 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		goto p
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cg
	if cg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if e == 0 {
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto q
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	if ci != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto r
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		goto r
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ab == 0 {
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cm
	if cm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac == 0 {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cn {
		goto t
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = co
	if co != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
t:
	if k == 0 {
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cp {
		goto u
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cq
	if cq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	cr = m.G1
	Fn8765(m, cr+19095, t, cr+3787)
	a = m.M
	E = 0
i:
	if r == 0 {
		w = E
		goto v
	}
	u = r
	v = E
j:
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		w = v
		goto v
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		w = v
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	w = v
v:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto w
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cu {
		goto w
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cv
	if cv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		I = w
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cw {
		I = w
		goto g
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cx
	if cx != 0 {
		I = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	I = w
	goto g
J:
	aI = (2 - l2) & 3
	if aI == 0 {
		ao = l2
		goto ao
	}
	am = l2
	an = b + 64 + l2<<2
	aJ = aI
ap:
	cM = *(*int32)(unsafe.Add(a, uint32(an)))
	if cM == 0 {
		H = am
		goto b
	}
	aK = am + 1
	aL = aJ + -1
	if aL != 0 {
		am = aK
		an = an + 4
		aJ = aL
		goto ap
	}
	ao = aK
ao:
	if uint32(l2+1) < 3 {
		goto h
	}
	x = ao
	y = b + 64 + ao<<2
aq:
	cN = *(*int32)(unsafe.Add(a, uint32(y)))
	if cN == 0 {
		H = x
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if cO != 0 {
		goto ar
	}
	H = x + 1
	goto b
Z:
	cK = m.G1
	cL = Fn8903(m, l3, aD, b+72, b+64, l2, J, cK+19135)
	a = m.M
	if cL < 0 {
		goto e
	}
	goto J
F:
	if l2 != 2 {
		goto ab
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aG {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aG + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aH {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aH + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	goto h
G:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	cF = m.G1
	cG = Fn8903(m, l3, aD, b+72, b+64, l2, J, cF+19135)
	a = m.M
	if cG < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto J
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aE {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aE + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	goto G
ar:
	cP = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if cP == 0 {
		goto ac
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if cQ == 0 {
		goto ad
	}
	aM = x + 4
	if aM != 2 {
		x = aM
		y = y + 16
		goto aq
	}
	goto h
ag:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aO + 1
aw:
	as = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aP {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aP + 1
ax:
	cT = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	L = q
	d = as
	e = cT
	goto ah
ai:
	cX = m.Env.PyObject_GetAttr(m, g, aQ)
	a = m.M
	h = cX
	goto aj
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	r = c
	i = bw
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bu {
		r = c
		i = S
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bv
	if bv != 0 {
		r = c
		i = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	r = c
	i = S
	goto d
ak:
	aS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+52))
	aU = *(*int32)(unsafe.Add(a, uint32(aS)+56))
	if aU == 0 {
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if aV == 0 {
		goto M
	}
	cY = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, h, l)
	a = m.M
	c = cY
N:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
		goto ay
	}
	if 1073741823 < N {
		goto O
	}
	aW = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	c2 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[169])))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if aY == 0 {
		goto az
	}
	c4 = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, g, aX)
	a = m.M
	n = c4
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	if n != 0 {
		goto aB
	}
	bw = 2532
	goto K
M:
	if aT == 0 {
		goto aC
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if cZ != 0 {
		c0 = Fn8769(m, h, l)
		a = m.M
		c = c0
		goto N
	}
aC:
	c1 = Fn8770(m, h, l)
	a = m.M
	c = c1
	goto N
P:
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	A = br
	B = bt
	goto c
aD:
	bp = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	bq = 2533
	if bp != 0 {
		A = c
		B = bq
		goto c
	}
	br = c
	bs = F
	bt = bq
	goto P
aE:
	bn = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	bo = 2531
	au = 0
	if bn == au {
		br = au
		bs = h
		bt = bo
		goto P
	}
	A = au
	B = bo
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	r = c
	i = bm
	goto d
ay:
	if N <= 1073741823 {
		goto aE
	}
	bm = 2531
	goto Q
az:
	c5 = m.Env.PyObject_GetAttr(m, g, aX)
	a = m.M
	n = c5
	goto aA
aB:
	aZ = m.Env.PySequence_Contains(m, n, c)
	a = m.M
	if !(0 <= aZ) {
		R = n
		S = 2532
		goto L
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto R
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if aZ != 1 {
		goto aF
	}
	c7 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[169])))
	if O == 0 {
		goto aG
	}
	c8 = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, a2)
	a = m.M
	o = c8
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	if o != 0 {
		goto aI
	}
	bw = 2533
	goto K
aF:
	da = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[170])))
	if O == 0 {
		goto aJ
	}
	db = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, a6)
	a = m.M
	f = db
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	a7 = 2534
	if f == 0 {
		A = c
		B = a7
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a8 + 1
aL:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	G = m.Env.PyObject_VectorcallMethod(m, df, b+72, int32(-2147483645), int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a9 < 1073741824 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
x:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	if G == bd {
		A = c
		B = a7
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(z)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = L
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	if Q == bf {
		goto y
	}
	bg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bg {
		goto y
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh
	if bh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	if d == 0 {
		goto z
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto z
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if e == 0 {
		u = c
		v = G
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		u = c
		v = G
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		u = c
		v = G
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = c
	v = G
	goto j
aG:
	c9 = m.Env.PyObject_GetAttr(m, g, a2)
	a = m.M
	o = c9
	goto aH
aI:
	F = Fn8753(m, o, c)
	a = m.M
	if F == 0 {
		R = o
		S = 2533
		goto L
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto S
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	Fn8800(m, F, P, P, P)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a5 <= 1073741823 {
		goto aD
	}
	bm = 2533
	goto Q
aJ:
	dc = m.Env.PyObject_GetAttr(m, g, a6)
	a = m.M
	f = dc
	goto aK
aM:
	at = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bb = at
aO:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto x
aN:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto x
	}
	bb = ba
	goto aO
al:
	dj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+84))
	if -1 < dk {
		goto k
	}
	if -1 < bB {
		goto k
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if dl&1073741824 == 0 {
		goto k
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dm&64 == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if av == 0 {
		goto aP
	}
	bC = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if bC < 1 {
		t = i
		k = C
		goto a
	}
	aw = av + 16
	bD = bC
aQ:
	dn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dn == p {
		goto n
	}
	bE = bD + -1
	if bE == 0 {
		t = i
		k = C
		goto a
	}
	aw = aw + 4
	bD = bE
	goto aQ
k:
	dp = m.Env.PyErr_GivenExceptionMatches(m, s, p)
	a = m.M
	ay = dp
	goto H
aP:
	ax = s
aR:
	if ax == 0 {
		goto aS
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ax)+128))
	if bF != p {
		ax = bF
		goto aR
	}
	goto n
aS:
	do = m.G24
	ay = base.B2i32(p == do)
	goto H
an:
	ds = m.G18
	if j == ds {
		goto T
	}
	dt = m.G17
	if j == dt {
		goto T
	}
	du = m.G5
	if j != du {
		goto aT
	}
T:
	dv = m.G18
	bN = base.B2i32(j == dv)
aU:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto U
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	if bN == 0 {
		goto aV
	}
	dw = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < bQ {
		goto aW
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = bQ + 1
aW:
	az = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bR {
		goto V
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bS
	if bS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bT {
		goto W
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = bU
	if bU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bV {
		goto X
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bW
	if bW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
X:
	bX = *(*int32)(unsafe.Add(a, uint32(z)+92))
	U = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = L
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bY
	if U == bY {
		goto A
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bZ {
		goto A
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b0
	if b0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	if d == 0 {
		goto B
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto B
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	dy = m.G5
	if e == 0 {
		E = dy
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	dz = m.G5
	if 1073741823 < b3 {
		E = dz
		goto i
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	dA = m.G5
	if b4 != 0 {
		E = dA
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	dB = m.G5
	E = dB
	goto i
aT:
	bM = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bM < 0 {
		t = bL
		k = j
		goto a
	}
	bN = bM
	goto aU
aV:
	b5 = m.Env.PyThreadState_Get(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if W == 0 {
		goto Y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if dC == D {
		goto Y
	}
	dD = m.Env.PyException_SetTraceback(m, W, D)
	a = m.M
Y:
	X = *(*int32)(unsafe.Add(a, uint32(b5)+88))
	*(*int32)(unsafe.Add(a, uint32(b5)+88)) = W
	if X == 0 {
		goto C
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b6 {
		goto C
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b7
	if b7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
C:
	if V == 0 {
		goto D
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto D
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	if D == 0 {
		goto E
	}
	ca = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ca {
		goto E
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cb
	if cb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	t = 2538
	k = Y
	goto a
}
func Fn9825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, c4, b, a0, al, a1, ax, a2, ay, a3, az, a4, c5, c6, aA, a5 int32
	var aB, a6, aC, a7, am, c7, c8, c9, da, db, a8, a9, aD, aE, dc, aF int32
	var aG, H, I, dd, de, df, dg, ba, bb, an, aH, aI, bc, dh, bd, be int32
	var L, di, dj, bf, bg, bh, bi, bj, h, bk, bl, f, aJ, aK, bm, bn int32
	var dk, dl, dm, bo, dn, do, dp, bp, dq, dr, ds, N, bq, dt, du, dv int32
	var dw, w, O, j, br, bs, dx, dy, dz, bt, bu, dA, dB, dC, bv, P int32
	var dD, dE, dF, dG, c, Q, bw, dH, aL, dI, R, bx, by, dJ, dK, dL int32
	var bz, k, dM, bA, dN, bB, dO, dP, d, ao, bC, bD, i, aM, dQ, dR int32
	var dS, dT, dU, bE, dV, bF, dW, dX, bG, aN, bH, dY, bI, e, bJ, bK int32
	var g, bL, bM, bN, aO, dZ, d0, d1, d2, d3, bO, d4, bP, d5, d6, bQ int32
	var bR, d7, bS, bT, bU, d8, d9, ea, bV, l, bW, bX, n, bY, z, bZ int32
	var eb, ec, ed, ee, b0, b1, ef, eg, aP, aQ, b2, b3, b4, b5, x, A int32
	var b6, b7, eh, B, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, S, T, U, cs, ct, cu, cv, cw int32
	var aR, aS, aT, ap, aU, aV, aW, aX, cx, cy, aY, o, p, q, r, s int32
	var t, u, cz, cA, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var cB, cC, C, D, E, F, G, cD, cE, cF, cG, cH, cI, J, K, cJ int32
	var ah, ai, cK, cL, cM, cN, y, v, cO, cP, aq, cQ, cR, ar, cS, cT int32
	var as, cU, cV, aj, at, ei, ej, ek, au, cW, cX, av, cY, cZ, aw, c0 int32
	var c1, c2, ak int32
	var el, em, c3 int64
	_, _, _ = c9, di, ek
	aZ = 0
	c4 = m.G0
	b = c4 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a0 = m.G1
	el = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = el
	em = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = em
	if l3 == aZ {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto f
	}
	if al == 0 {
		goto y
	}
	a1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 27635
	c7 = m.G15
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, am+124861, b)
	a = m.M
g:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto m
	}
	cY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cY {
		goto m
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cZ
	if cZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		goto n
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c0 {
		goto n
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c1
	if c1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	c2 = m.G1
	Fn9657(m, c2+109805, 1768, c2+2429)
	a = m.M
	ak = 0
h:
	m.G0 = b + 96
	return ak
f:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cW {
		goto g
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cX
	if cX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 27635
	ei = m.G15
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, at+124861, b+32)
	a = m.M
	goto f
ad:
	aj = I + 2
	goto b
ae:
	aj = I + 3
	goto b
af:
	aj = l2 + aE
	goto b
i:
	bb = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[174])))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[175])))
	if bc < 1 {
		goto B
	}
	dh = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if dh != 16 {
		goto B
	}
	bd = m.G1
	be = bc + -1
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[175]))) = be
	L = *(*int32)(unsafe.Add(a, uint32(bd+1043908+be<<2)+uint32(_consts[176])))
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = c3
	*(*int64)(unsafe.Add(a, uint32(L))) = c3
	di = m.Env.PyObject_Init(m, L, an)
	a = m.M
	m.Env.PyObject_GC_Track(m, L)
	a = m.M
	h = L
ag:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aI
	bk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bk {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bk + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aH
	bl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bl {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bl + 1
ai:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto aj
	}
	aJ = h
	aK = 1770
C:
	bm = m.G1
	Fn9657(m, bm+109805, aK, bm+2429)
	a = m.M
	y = aJ
	v = 0
c:
	cO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cO {
		goto D
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cP
	if cP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq == 0 {
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cQ {
		goto o
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cR
	if cR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
o:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ar == 0 {
		goto p
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cS {
		goto p
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cT
	if cT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
p:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		ak = v
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cU {
		ak = v
		goto h
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cV
	if cV != 0 {
		ak = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	ak = v
	goto h
E:
	a8 = 3
	a9 = l2 & a8
	if a9 == a8 {
		aG = l2
		goto ak
	}
	aD = b + 64 + l2<<2
	aE = 0
al:
	dc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dc == 0 {
		goto af
	}
	aF = aE + 1
	if a9^aF != 3 {
		aD = aD + 4
		aE = aF
		goto al
	}
	aG = l2 + aF
ak:
	if uint32(l2) < 3 {
		goto i
	}
	H = b + 64 + aG<<2
	I = aG
am:
	dd = *(*int32)(unsafe.Add(a, uint32(H)))
	if dd == 0 {
		aj = I
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if de != 0 {
		goto an
	}
	aj = I + 1
	goto b
aa:
	da = m.G1
	db = Fn9762(m, l3, a1, b+80, b+64, l2, al, da+109833)
	a = m.M
	if db < 0 {
		goto f
	}
	goto E
y:
	if l2 != 3 {
		goto ac
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a5 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a5 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a6 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a6 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a7 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a7 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	goto i
z:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a4 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a4 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	c5 = m.G1
	c6 = Fn9762(m, l3, a1, b+80, b+64, l2, al, c5+109833)
	a = m.M
	if c6 < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto E
A:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a3 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a3 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	goto z
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a2 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a2 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	goto A
an:
	df = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if df == 0 {
		goto ad
	}
	dg = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if dg == 0 {
		goto ae
	}
	ba = I + 4
	if ba != 3 {
		H = H + 16
		I = ba
		goto am
	}
	goto i
aj:
	bn = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[177])))
	dl = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[178])))
	dm = m.Env.PyDict_SetItem(m, f, dk, dl)
	a = m.M
	if dm < 0 {
		goto j
	}
	bo = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[179])))
	do = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[180])))
	dp = m.Env.PyDict_SetItem(m, f, dn, do)
	a = m.M
	if dp < 0 {
		goto j
	}
	bp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[181])))
	dr = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[182])))
	ds = m.Env.PyDict_SetItem(m, f, dq, dr)
	a = m.M
	if ds < 0 {
		goto j
	}
	N = m.G1
	bq = 0
	dt = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[183])))
	du = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[184])))
	dv = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[185])))
	dw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[186])))
	w = Fn9647(m, N+915068, bq, dt, h, du, dv, dw)
	a = m.M
	if w == bq {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = f
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = O + 1
	if O == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto au
	}
	J = 0
	K = 1780
d:
	cJ = m.G1
	Fn9657(m, cJ+109805, K, cJ+2429)
	a = m.M
	ah = 0
	ai = J
av:
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cK {
		goto F
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cL
	if cL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	if ai == 0 {
		y = h
		v = ah
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		y = h
		v = ah
		goto c
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		y = h
		v = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	y = h
	v = ah
	goto c
B:
	dj = *(*int32)(unsafe.Add(a, uint32(an)+152))
	bf = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, an, 0)
	a = m.M
	if bf != 0 {
		h = bf
		goto ag
	}
	bg = 1768
	bh = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bi {
		aJ = bh
		aK = bg
		goto C
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = bi + 1
	aJ = bj
	aK = bg
	goto C
k:
	if G == 0 {
		goto r
	}
	cD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cD {
		goto r
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cE
	if cE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	if E == 0 {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cF {
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cG
	if cG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	if D == 0 {
		J = C
		K = F
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cH {
		J = C
		K = F
		goto d
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cI
	if cI != 0 {
		J = C
		K = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	J = C
	K = F
	goto d
t:
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		C = ab
		D = ac
		E = ad
		F = ae
		G = ag
		goto k
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	if cC != 0 {
		C = ab
		D = ac
		E = ad
		F = ae
		G = ag
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	C = ab
	D = ac
	E = ad
	F = ae
	G = ag
	goto k
l:
	if Z == 0 {
		C = V
		D = W
		E = X
		F = Y
		G = aa
		goto k
	}
	ab = V
	ac = W
	ad = X
	ae = Y
	af = Z
	ag = aa
	goto t
a:
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cz {
		V = p
		W = q
		X = r
		Y = s
		Z = t
		aa = u
		goto l
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cA
	if cA != 0 {
		V = p
		W = q
		X = r
		Y = s
		Z = t
		aa = u
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	V = p
	W = q
	X = r
	Y = s
	Z = t
	aa = u
	goto l
G:
	cx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cx {
		goto H
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cy
	if cy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
H:
	aY = 0
	if aS == aY {
		V = aT
		W = aY
		X = aU
		Y = aV
		Z = aW
		aa = aX
		goto l
	}
	o = aS
	p = aT
	q = aY
	r = aU
	s = aV
	t = aW
	u = aX
	goto a
I:
	aR = 0
	aS = aR
	aT = cv
	ap = j
	aU = cw
	aV = 1780
	aW = aR
	aX = aR
	goto G
J:
	cv = cu
	cw = 0
	goto I
u:
	ct = 0
	o = i
	p = c
	q = aM
	r = ct
	s = 1803
	t = d
	u = ct
	goto a
e:
	cs = 0
	o = S
	p = c
	q = cs
	r = cs
	s = T
	t = d
	u = U
	goto a
v:
	J = c
	K = 1802
	goto d
K:
	o = n
	p = c
	q = 0
	r = l
	s = cq
	t = cr
	u = e
	goto a
aw:
	cp = 1802
	if x != 0 {
		aS = n
		aT = c
		ap = x
		aU = l
		aV = cp
		aW = A
		aX = e
		goto G
	}
	cq = cp
	cr = A
	goto K
j:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto L
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	co = m.G1
	Fn9657(m, co+109805, 1770, co+2429)
	a = m.M
	y = h
	v = 0
	goto c
au:
	br = 0
	bs = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[187])))
	dy = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[188])))
	dz = m.Env.PyDict_SetItem(m, j, dx, dy)
	a = m.M
	if dz < br {
		cu = br
		goto J
	}
	bt = 0
	bu = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[181])))
	dB = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[189])))
	dC = m.Env.PyDict_SetItem(m, j, dA, dB)
	a = m.M
	if dC < bt {
		cu = bt
		goto J
	}
	bv = 0
	P = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[190])))
	dE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[184])))
	dF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[185])))
	dG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[191])))
	c = Fn9647(m, P+915084, bv, dD, h, dE, dF, dG)
	a = m.M
	if c == 0 {
		cv = 0
		cw = bv
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = j
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
	if Q == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	bw = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[185])))
	aL = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[192])))
	dI = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dH, aL, dI)
	a = m.M
	if R == 0 {
		goto ax
	}
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		k = R
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bx + 1
	k = R
M:
	dM = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[193])))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bB == 0 {
		goto ay
	}
	dO = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, k, bA)
	a = m.M
	d = dO
az:
	if d != 0 {
		goto aA
	}
	ao = 0
	o = k
	p = c
	q = ao
	r = ao
	s = 1802
	t = ao
	u = ao
	goto a
ax:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aB
	}
	dJ = m.G22
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, by, dK)
	a = m.M
	if dL == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bz = Fn9660(m, aL)
	a = m.M
	if bz == 0 {
		goto v
	}
	k = bz
	goto M
ay:
	dP = m.Env.PyObject_GetAttr(m, k, bA)
	a = m.M
	d = dP
	goto az
aA:
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto aC
	}
	bL = 1803
	bM = 0
aD:
	bN = 0
	ab = c
	ac = bN
	ad = bN
	ae = bL
	af = d
	ag = bM
	goto t
O:
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto aE
	}
	ab = c
	ac = 0
	ad = l
	ae = 1805
	af = d
	ag = e
	goto t
aF:
	bV = m.Env.PyObject_Call(m, c, bO, g)
	a = m.M
	if bV == 0 {
		S = g
		T = aO
		U = e
		goto e
	}
	l = bV
	goto O
Q:
	d8 = m.G1
	d9 = m.G20
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	m.Env.PyErr_SetString(m, ea, d8+51519)
	a = m.M
	o = bS
	p = c
	q = aM
	r = 0
	s = bT
	t = d
	u = bU
	goto a
aG:
	aO = 1804
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[187])))
	d1 = m.G18
	d2 = m.Env.PyDict_SetItem(m, g, d0, d1)
	a = m.M
	if d2 < 0 {
		S = g
		T = aO
		U = e
		goto e
	}
	d3 = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[194])))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(d4)+64))
	if bP == 0 {
		goto aF
	}
	d5 = m.G1
	d6 = m.Env.Py_EnterRecursiveCall(m, d5+12782)
	a = m.M
	if d6 != 0 {
		S = g
		T = aO
		U = e
		goto e
	}
	bQ = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, c, bO, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bQ != 0 {
		l = bQ
		goto O
	}
	bR = 1804
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 != 0 {
		S = g
		T = bR
		U = e
		goto e
	}
	bS = g
	bT = bR
	bU = e
	goto Q
aC:
	aM = 0
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[187])))
	dS = m.G17
	dT = m.Env.PyDict_SetItem(m, i, dR, dS)
	a = m.M
	if dT < aM {
		goto u
	}
	dU = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[194])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dV)+64))
	if bF == 0 {
		goto aH
	}
	dW = m.G1
	dX = m.Env.Py_EnterRecursiveCall(m, dW+12782)
	a = m.M
	if dX != 0 {
		goto u
	}
	bG = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, c, bE, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bG != 0 {
		e = bG
		goto R
	}
	aN = 0
	bH = 1803
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == aN {
		bS = i
		bT = bH
		bU = aN
		goto Q
	}
	S = i
	T = bH
	U = aN
	goto e
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto S
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto aG
	}
	bL = 1804
	bM = e
	goto aD
aH:
	bI = m.Env.PyObject_Call(m, c, bE, i)
	a = m.M
	if bI == 0 {
		goto u
	}
	e = bI
	goto R
aE:
	bY = 1805
	z = m.Env.PyList_New(m, int32(1))
	a = m.M
	if z == 0 {
		cq = bY
		cr = d
		goto K
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bZ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bZ + 1
aI:
	eb = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(eb))) = w
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[195])))
	ee = m.Env.PyDict_SetItem(m, n, ed, z)
	a = m.M
	if ee < 0 {
		o = n
		p = c
		q = z
		r = l
		s = bY
		t = d
		u = e
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eg = m.G12
	if ef == eg {
		goto aJ
	}
	x = 0
	A = d
	b6 = b + 80 | 4
	b7 = -2147483648
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	eh = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[196])))
	if B == 0 {
		goto aw
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b8 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b8 + 1
aL:
	b9 = m.Env.PyObject_Vectorcall(m, A, b6, b7, B)
	a = m.M
	if x == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cb
	if cb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		goto U
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto V
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cg {
		goto W
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ch
	if ch != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	ci = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ci {
		goto X
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cj
	if cj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ck {
		goto Y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cl
	if cl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	if b9 == 0 {
		goto v
	}
	ah = b9
	ai = c
	goto av
aJ:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b2 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b2 + 1
aM:
	b3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b3 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b3 + 1
aN:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto Z
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	x = aQ
	A = aP
	b6 = b + 80
	b7 = 1
	goto aK
}
func Fn10438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c3, b, aU, c4, av, aw, aV, c5, c6, aW, c7, aX, c8, aY, ax, c9 int32
	var ah, da, db, dc, ai, aZ, a0, ay, a1, dd, a2, de, a3, n, df, a4 int32
	var f, dg, a5, dh, aj, di, dj, dk, ak, a6, a7, a8, dl, i, a9, ba int32
	var bb, bc, dm, dn, do, dp, dq, az, bd, dr, ds, k, be, bf, bg, al int32
	var bh, dt, bi, bj, o, du, dv, bk, bl, bm, bn, p, bo, dw, I, dx int32
	var dy, dz, dA, dB, c, bp, bq, br, bs, bt, dC, dD, bu, bv, am, bw int32
	var dE, aA, an, bx, dF, by, aB, bz, J, bA, bB, bC, bD, K, dG, dH int32
	var dI, dJ, aC, bE, bF, dK, dL, dM, ao, bG, ap, bH, aD, bI, aE, bJ int32
	var bK, bL, L, N, O, bM, bN, h, bO, bP, dN, dO, aq, q, bQ, dP int32
	var z, dQ, P, dR, dS, bR, bS, bT, bU, bV, bW, g, d, e, dT, dU int32
	var bX, dV, bY, dW, dX, j, dY, bZ, dZ, b0, d0, d1, A, b1, b2, b3 int32
	var b4, d2, Q, b5, b6, b7, b8, b9, d3, d4, aF, ca, cb, R, cc, cd int32
	var ce, d5, d6, d7, cf, cg, ch, ci, d8, d9, aG, cj, ck, S, cl, cm int32
	var cn, T, co, cp, cq, r, B, cr, aH, ar, aI, cs, ct, ea, eb, ec int32
	var ed, ee, U, aJ, aK, aL, cu, cv, V, aM, aN, aO, cw, cx, aP, W int32
	var aQ, cy, cz, s, cA, cB, cC, cD, as, cE, cF, cG, cH, X, Y, Z int32
	var aa, ab, cI, cJ, aR, cK, C, D, E, F, G, cL, cM, cN, cO, cP int32
	var cQ, cR, t, u, v, H, cS, aS, ac, ad, ae, af, cT, cU, w, x int32
	var y, cV, cW, cX, cY, l, at, cZ, c0, au, c1, c2, ag int32
	var ef, aT int64
	_, _, _, _, _, _, _ = dc, dk, dq, du, dJ, dM, ee
	c3 = m.G0
	b = c3 - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	aU = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c4
	ef = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ef
	if l3 == 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto h
	}
	if av == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj + 65279
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj + 125320
	di = m.G15
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, aj+124861, b+64)
	a = m.M
d:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ak == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
i:
	a8 = m.G1
	Fn10282(m, a8+65255, 131, a8+2765)
	a = m.M
	ag = 0
e:
	m.G0 = b + 144
	return ag
w:
	if i != 0 {
		goto U
	}
	a9 = m.G1
	Fn10282(m, a9+65255, 141, a9+2765)
	a = m.M
	l = 0
f:
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if at == 0 {
		goto j
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cZ {
		goto j
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c0
	if c0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if au == 0 {
		ag = l
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c1 {
		ag = l
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c2
	if c2 != 0 {
		ag = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ag = l
	goto e
V:
	dl = m.Env.PyObject_GetAttr(m, f, a4)
	a = m.M
	i = dl
	goto w
k:
	df = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[199])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if a5 == 0 {
		goto V
	}
	dh = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, f, a4)
	a = m.M
	i = dh
	goto w
u:
	if l2 != 1 {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a1 + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ay
	dd = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < a2 {
		goto X
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(de))) = a2 + 1
X:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a3
	n = a3
	goto k
h:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ai == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto d
v:
	c5 = m.G1
	c6 = Fn10416(m, l3, l1+l2<<2, b+120, b+136, l2, av, c5+65279)
	a = m.M
	if c6 < 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aW != 0 {
		ax = aW
		goto Y
	}
	c7 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < aX {
		goto Z
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = aX + 1
Z:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	ax = aY
Y:
	if l2 != 0 {
		n = ax
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c9 != 0 {
		n = ax
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah + 65279
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah + 125320
	da = m.G15
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, ah+124861, b+96)
	a = m.M
	goto h
S:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aV {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aV + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	goto v
U:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	if bb == 0 {
		goto ab
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if bc != 0 {
		goto ac
	}
ab:
	dm = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dm
	dn = m.G1
	do = m.G15
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, dn+65850, b)
	a = m.M
	aJ = 0
	aK = i
	aL = 141
x:
	cu = 0
	C = cu
	D = aJ
	E = aK
	F = cu
	G = aL
l:
	cL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cL {
		t = C
		u = D
		v = F
		H = G
		goto b
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cM
	if cM != 0 {
		t = C
		u = D
		v = F
		H = G
		goto b
	}
	cN = C
	cO = D
	cP = E
	cQ = F
	cR = G
ad:
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	t = cN
	u = cO
	v = cQ
	H = cR
b:
	cS = m.G1
	Fn10282(m, cS+65255, H, cS+2765)
	a = m.M
	aS = 0
	if u == aS {
		w = t
		x = v
		y = aS
		goto m
	}
	ac = t
	ad = u
	ae = v
	af = aS
y:
	cT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cT {
		w = ac
		x = ae
		y = af
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cU
	if cU != 0 {
		w = ac
		x = ae
		y = af
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	w = ac
	x = ae
	y = af
m:
	if x == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cV {
		goto n
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cW
	if cW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if w == 0 {
		l = y
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cX {
		l = y
		goto f
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cY
	if cY != 0 {
		l = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = y
	goto f
o:
	cK = 0
	C = cK
	D = cK
	E = aR
	F = bd
	G = az
	goto l
z:
	if Z == 0 {
		t = X
		u = Y
		v = aa
		H = ab
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cI {
		t = X
		u = Y
		v = aa
		H = ab
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cJ
	if cJ != 0 {
		t = X
		u = Y
		v = aa
		H = ab
		goto b
	}
	cN = X
	cO = Y
	cP = Z
	cQ = aa
	cR = ab
	goto ad
A:
	cG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cG {
		goto B
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cH
	if cH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
B:
	X = cB
	Y = cF
	Z = cC
	aa = cD
	ab = cE
	goto z
C:
	if W == 0 {
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto p
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	s = 0
	cA = 141
	if aQ == s {
		X = s
		Y = s
		Z = aP
		aa = s
		ab = cA
		goto z
	}
	cB = s
	cC = aP
	cD = s
	as = aQ
	cE = cA
	cF = s
	goto A
q:
	cw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cw {
		goto D
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cx
	if cx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	aP = aO
	W = aM
	aQ = aN
	goto C
r:
	cv = 0
	V = k
	aM = 0
	aN = cv
	aO = cv
	goto q
ac:
	az = 141
	bd = 0
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[200])))
	k = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, i, ds)
	a = m.M
	if k == bd {
		aR = i
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bg = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[201])))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[202])))
	if bh < 1 {
		goto F
	}
	dt = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if dt != 28 {
		goto F
	}
	bi = m.G1
	bj = bh + -1
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[202]))) = bj
	o = *(*int32)(unsafe.Add(a, uint32(bi+1051076+bj<<2)+3136))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 0
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(o))) = aT
	du = m.Env.PyObject_Init(m, o, al)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	p = o
ae:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bo + 1
af:
	dw = m.G2
	I = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[203])))
	dy = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[204])))
	dz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[205])))
	dA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[206])))
	dB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[207])))
	c = Fn10433(m, dx, dw+5700, dy, p, dz, dA, dB)
	a = m.M
	if c == 0 {
		J = p
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = m.G13
	if bt == dC {
		goto ag
	}
	dD = m.G14
	if bt != dD {
		goto ah
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bu != 3 {
		K = bu
		goto I
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		aA = bv
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
	dE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = dE
ai:
	an = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bx {
		by = aA
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bx + 1
	dF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = dF
aj:
	aB = *(*int32)(unsafe.Add(a, uint32(by)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bz <= 1073741823 {
		aE = aB
		bJ = am
		bK = an
		bL = bz
		goto J
	}
	L = aB
	N = am
	O = an
K:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		g = L
		d = N
		e = O
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN == 0 {
		bT = L
		bU = N
		bV = c
		bW = O
		goto L
	}
	g = L
	d = N
	e = O
g:
	dT = m.G5
	if n != dT {
		goto ak
	}
	dU = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[199])))
	dV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bY == 0 {
		goto al
	}
	dW = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, f, bX)
	a = m.M
	j = dW
am:
	if j != 0 {
		goto an
	}
	B = 143
c:
	cr = m.G1
	Fn10282(m, cr+65255, B, cr+2765)
	a = m.M
	ac = g
	ad = d
	ae = e
	af = 0
	goto y
t:
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cs {
		goto M
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ct
	if ct != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	ea = Fn10292(m)
	a = m.M
	if ea != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH
	eb = m.G1
	ec = m.G9
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, eb+53039, b+48)
	a = m.M
ao:
	U = 0
	if q == U {
		aP = U
		W = ar
		aQ = U
		goto C
	}
	V = q
	aM = ar
	aN = U
	aO = U
	goto q
L:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	g = bT
	d = bU
	e = bW
	goto g
ah:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h == 0 {
		aR = c
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto N
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(dO)+112))
	q = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if q != 0 {
		goto ap
	}
	bQ = 0
	aH = dN + 27635
	ar = bQ
	aI = bQ
	goto t
J:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bL + 1
	L = aE
	N = bJ
	O = bK
	goto K
aq:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bG {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bG + 1
ar:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bH + 1
as:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741824 <= bI {
		L = aD
		N = ao
		O = ap
		goto K
	}
	aE = aD
	bJ = ao
	bK = ap
	bL = bI
	goto J
I:
	if K < 4 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	dG = m.G1
	dH = m.G9
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, dG+124945, b+16)
	a = m.M
	aR = c
	goto o
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bD == 3 {
		goto aq
	}
	K = bD
	goto I
s:
	bA = m.G1
	Fn10282(m, bA+34401, 141, bA+2765)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto r
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto r
F:
	dv = *(*int32)(unsafe.Add(a, uint32(al)+152))
	bk = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, al, 0)
	a = m.M
	if bk != 0 {
		p = bk
		goto ae
	}
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		J = bl
		goto s
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	J = bn
	goto s
at:
	aC = 0
	if K < aC {
		aJ = aC
		aK = c
		aL = az
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	bE = m.G1
	if K == 1 {
		goto au
	}
	bF = 27635
av:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bE + bF
	dK = m.G9
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, bE+53039, b+32)
	a = m.M
	aJ = aC
	aK = c
	aL = az
	goto x
au:
	bF = 125320
	goto av
ap:
	dP = m.G1
	z = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if z == 0 {
		aH = dP + 125320
		ar = 0
		aI = 1
		goto t
	}
	dQ = m.G1
	P = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if P == 0 {
		aH = dQ + 27635
		ar = z
		aI = 2
		goto t
	}
	dR = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dS = Fn10440(m, dR, 3)
	a = m.M
	if !(0 <= dS) {
		V = q
		aM = z
		aN = P
		aO = h
		goto q
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		g = P
		d = q
		e = z
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		g = P
		d = q
		e = z
		goto g
	}
	bT = P
	bU = q
	bV = h
	bW = z
	goto L
a:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = g
	ac = g
	ad = d
	ae = e
	af = r
	goto y
ak:
	d5 = m.G18
	if n == d5 {
		goto aw
	}
	d6 = m.G17
	if n != d6 {
		goto ax
	}
aw:
	d7 = m.G18
	cg = base.B2i32(n == d7)
ay:
	if cg == 0 {
		goto az
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ch + 1
aA:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ci
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	aG = m.Env.PyObject_VectorcallMethod(m, d9, b+120, int32(-2147483647), ci)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto O
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	if aG != 0 {
		goto aB
	}
	B = 148
	goto c
al:
	dX = m.Env.PyObject_GetAttr(m, f, bX)
	a = m.M
	j = dX
	goto am
an:
	dY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[209])))
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if b0 == 0 {
		goto aC
	}
	d0 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, j, bZ)
	a = m.M
	A = d0
aD:
	if A != 0 {
		goto aE
	}
	C = g
	D = d
	E = j
	F = e
	G = 143
	goto l
aC:
	d1 = m.Env.PyObject_GetAttr(m, j, bZ)
	a = m.M
	A = d1
	goto aD
aE:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto P
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	d2 = m.G5
	if A != d2 {
		goto aF
	}
	Q = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Q != 0 {
		goto aG
	}
	B = 144
	goto c
aF:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b8 + 1
aH:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b9
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	aF = m.Env.PyObject_VectorcallMethod(m, d4, b+120, int32(-2147483647), b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if aF != 0 {
		goto aI
	}
	B = 146
	goto c
aG:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = d
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b6 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b6 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = e
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		r = Q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b7 + 1
	r = Q
	goto a
aI:
	R = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if R == 0 {
		cB = g
		cC = 0
		cD = e
		as = aF
		cE = 146
		cF = d
		goto A
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = d
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cd + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = e
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ce {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ce + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = aF
	r = R
	goto a
ax:
	cf = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= cf {
		cg = cf
		goto ay
	}
	B = 147
	goto c
az:
	T = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if T != 0 {
		goto aO
	}
	B = 151
	goto c
aB:
	S = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if S == 0 {
		C = g
		D = d
		E = aG
		F = e
		G = 148
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cl + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = d
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = e
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cn + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = aG
	r = S
	goto a
aO:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = co + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = d
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cp + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = e
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cq {
		r = T
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cq + 1
	r = T
	goto a
}
func Fn11369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, cu, b, aK, Y, aL, al, aM, am, aN, an, aO, cv, cw, ao, aP int32
	var ap, aQ, aq, aR, Z, cx, cy, cz, cA, cB, aS, aT, ar, as, cC, at int32
	var au, z, A, cD, cE, cF, cG, aU, aV, cH, av, g, cI, aw, cJ, E int32
	var aW, aX, cK, cL, cM, aY, j, cN, aZ, cO, a0, cP, cQ, B, ax, cR int32
	var cS, ay, az, a1, a2, a3, a4, F, C, a5, a6, a7, n, a8, a9, ba int32
	var bb, bc, bd, cT, be, cU, bf, cV, cW, h, bg, aa, bh, cX, cY, G int32
	var e, bi, aA, bj, bk, bl, cZ, c0, c1, c2, bm, bn, bo, bp, v, bq int32
	var c3, c4, c5, c6, aB, c7, br, bs, c8, aC, c9, w, D, aD, c, da int32
	var bt, db, bu, dc, dd, d, de, df, dg, dh, bv, bw, bx, di, by, dj int32
	var bz, dk, dl, i, dm, dn, do, dp, dq, bA, ab, dr, bB, k, ds, bC int32
	var dt, bD, du, dv, bE, dw, dx, dy, bF, ac, bG, bH, bI, bJ, dz, dA int32
	var bK, bL, bM, bN, bO, dB, o, aE, bP, bQ, H, I, J, K, bR, aF int32
	var l, f, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, bS int32
	var bT, bU, bV, bW, bX, dP, dQ, dR, bY, bZ, b0, b1, p, q, r, s int32
	var t, b2, aG, ad, aH, aI, b3, b4, b5, b6, x, L, N, y, O, P int32
	var Q, b7, b8, R, S, T, U, V, b9, ca, cb, cc, cd, ce, cf, cg int32
	var u, ae, ch, ci, af, cj, ck, ag, cl, cm, W, ah, dS, dT, dU, ai int32
	var cn, co, aj, cp, cq, ak, cr, cs, ct, X int32
	var dV, dW int64
	_, _ = cz, dU
	aJ = 0
	cu = m.G0
	b = cu - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aK = m.G1
	dV = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dW
	if l3 == aJ {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto f
	}
	if Y == 0 {
		goto x
	}
	aL = l1 + l2<<2
	switch l2 {
	case 0:
		goto V
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 12289
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 27635
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, Z+124861, b)
	a = m.M
g:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aj == 0 {
		goto m
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cp {
		goto m
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cq
	if cq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cr {
		goto n
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cs
	if cs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	ct = m.G1
	Fn11235(m, ct+12262, 119, ct+1772)
	a = m.M
	X = 0
h:
	m.G0 = b + 96
	return X
f:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ai == 0 {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cn {
		goto g
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = co
	if co != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 12289
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 27635
	dS = m.G15
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, ah+124861, b+32)
	a = m.M
	goto f
Y:
	W = A + 2
	goto d
Z:
	W = A + 3
	goto d
aa:
	W = l2 + as
	goto d
i:
	aV = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	av = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cI = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[212])))
	aw = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[213])))
	cJ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cI, aw, cJ)
	a = m.M
	if E == 0 {
		goto ab
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		j = E
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aW + 1
	j = E
A:
	cN = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[214])))
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if a0 == 0 {
		goto ac
	}
	cP = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, g, aZ)
	a = m.M
	B = cP
ad:
	if B != 0 {
		goto ae
	}
	ax = 0
	aG = ax
	ad = j
	aH = ax
	aI = ax
	b3 = 120
af:
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b4 {
		goto B
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b5
	if b5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	b6 = m.G1
	Fn11235(m, b6+12262, b3, b6+1772)
	a = m.M
	x = 0
	if aI == x {
		R = aG
		S = x
		T = x
		U = aH
		V = x
		goto ag
	}
	L = aG
	N = aH
	y = aI
	O = x
	P = x
	Q = x
j:
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		goto C
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b8
	if b8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	R = L
	S = P
	T = Q
	U = N
	V = O
ag:
	if R == 0 {
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b9 {
		goto o
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ca
	if ca != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	if U == 0 {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		goto p
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cc
	if cc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	if S == 0 {
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cd {
		goto q
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ce
	if ce != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	if T == 0 {
		u = V
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		u = V
		goto k
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cg
	if cg != 0 {
		u = V
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	u = V
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae == 0 {
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ch {
		goto r
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ci
	if ci != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af == 0 {
		goto s
	}
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cj {
		goto s
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ck
	if ck != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
s:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		X = u
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cl {
		X = u
		goto h
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cm
	if cm != 0 {
		X = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	X = u
	goto h
D:
	aS = 3
	aT = l2 & aS
	if aT == aS {
		au = l2
		goto ah
	}
	ar = b + 80 + l2<<2
	as = 0
ai:
	cC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cC == 0 {
		goto aa
	}
	at = as + 1
	if aT^at != 3 {
		ar = ar + 4
		as = at
		goto ai
	}
	au = l2 + at
ah:
	if uint32(l2) < 3 {
		goto i
	}
	z = b + 80 + au<<2
	A = au
aj:
	cD = *(*int32)(unsafe.Add(a, uint32(z)))
	if cD == 0 {
		W = A
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if cE != 0 {
		goto ak
	}
	W = A + 1
	goto d
V:
	cA = m.G1
	cB = Fn11337(m, l3, aL, b+64, b+80, l2, Y, cA+12289)
	a = m.M
	if cB < 0 {
		goto f
	}
	goto D
x:
	if l2 != 3 {
		goto X
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aP {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aP + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aQ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aR + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	goto i
y:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aO {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aO + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	cv = m.G1
	cw = Fn11337(m, l3, aL, b+64, b+80, l2, Y, cv+12289)
	a = m.M
	if cw < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto D
z:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aN + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	goto y
W:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aM {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aM + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	goto z
ak:
	cF = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if cF == 0 {
		goto Y
	}
	cG = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if cG == 0 {
		goto Z
	}
	aU = A + 4
	if aU != 3 {
		z = z + 16
		A = aU
		goto aj
	}
	goto i
a:
	b2 = m.G1
	Fn11235(m, b2+12262, t, b2+1772)
	a = m.M
	L = p
	N = q
	y = n
	O = 0
	P = r
	Q = s
	goto j
E:
	b1 = 0
	p = bZ
	q = b1
	r = b1
	s = G
	t = b0
	goto a
F:
	bZ = 0
	b0 = bg
	goto E
e:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto ar
	}
	p = c
	q = d
	r = l
	s = G
	t = 128
	goto a
l:
	if I != 0 {
		aG = H
		ad = I
		aH = J
		aI = n
		b3 = K
		goto af
	}
	bR = m.G1
	Fn11235(m, bR+12262, K, bR+1772)
	a = m.M
	aF = 0
	L = H
	N = J
	y = n
	O = aF
	P = aF
	Q = aF
	goto j
G:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if bp != 0 {
		goto as
	}
	if 1073741823 < v {
		goto H
	}
	bq = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[215])))
	c5 = m.Env.PyObject_GetOptionalAttr(m, g, c4, b+64)
	a = m.M
	if c5 != 0 {
		goto at
	}
	c6 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < aB {
		bs = aB
		goto au
	}
	c7 = m.G5
	br = aB + 1
	*(*int32)(unsafe.Add(a, uint32(c7))) = br
	bs = br
au:
	c8 = m.G5
	w = c8
	D = bs
av:
	if 1073741823 < D {
		c = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
	if D == 1073741823 {
		c = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D
	if D == 0 {
		aD = w
		goto I
	}
	c = w
b:
	da = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[216])))
	db = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if bu == 0 {
		goto aw
	}
	dc = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, g, bt)
	a = m.M
	d = dc
ax:
	if d != 0 {
		goto ay
	}
	bZ = c
	b0 = 122
	goto E
t:
	bo = m.G1
	Fn11235(m, bo+12262, 120, bo+1772)
	a = m.M
	u = 0
	goto k
ab:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto az
	}
	cK = m.G22
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, aX, cL)
	a = m.M
	if cM == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	aY = Fn11238(m, aw)
	a = m.M
	if aY == 0 {
		goto t
	}
	j = aY
	goto A
ac:
	cQ = m.Env.PyObject_GetAttr(m, g, aZ)
	a = m.M
	B = cQ
	goto ad
ae:
	cR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cS = m.G12
	if cR == cS {
		goto aA
	}
	F = j
	C = 0
	a5 = b + 68
	a6 = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	a7 = 0
	n = Fn11241(m, F, a5, a6, a7)
	a = m.M
	if C == a7 {
		goto u
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto u
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto J
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto K
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	if n == 0 {
		goto t
	}
	cT = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[217])))
	cU = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if bf == 0 {
		goto aC
	}
	cV = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, av, be)
	a = m.M
	h = cV
aD:
	bg = 121
	if h != 0 {
		goto aE
	}
	aa = 0
	p = aa
	q = aa
	r = aa
	s = aa
	t = bg
	goto a
aA:
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a1 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a1 + 1
aF:
	a2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a2 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a2 + 1
aG:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto L
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	F = ay
	C = az
	a5 = b + 64
	a6 = 2
	goto aB
aC:
	cW = m.Env.PyObject_GetAttr(m, av, be)
	a = m.M
	h = cW
	goto aD
aE:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bh + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	G = 0
	e = m.Env.PyObject_VectorcallMethod(m, cY, b+64, int32(-2147483646), G)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto v
	}
	aA = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		bk = aA
		goto aI
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto v
	}
	bk = bj
aI:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if e == 0 {
		goto F
	}
	cZ = m.G18
	if e == cZ {
		goto M
	}
	c0 = m.G17
	if e == c0 {
		goto M
	}
	c1 = m.G5
	if e != c1 {
		goto aJ
	}
M:
	c2 = m.G18
	bp = base.B2i32(e == c2)
	goto G
aJ:
	bm = 0
	bn = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bm <= bn {
		bp = bn
		goto G
	}
	H = 0
	I = e
	J = bm
	K = 121
	goto l
I:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	c = aD
	goto b
as:
	if 1073741823 < v {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	if v == 1073741823 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		c = e
		goto b
	}
	aD = e
	goto I
at:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aC == 0 {
		goto F
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	w = aC
	D = c9
	goto av
aw:
	dd = m.Env.PyObject_GetAttr(m, g, bt)
	a = m.M
	d = dd
	goto ax
ay:
	de = m.G18
	if c == de {
		goto N
	}
	df = m.G17
	if c == df {
		goto N
	}
	dg = m.G5
	if c != dg {
		goto aK
	}
N:
	dh = m.G18
	bx = base.B2i32(c == dh)
aL:
	if bx == 0 {
		goto aM
	}
	di = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[219])))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bz == 0 {
		goto aN
	}
	dk = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	i = dk
aO:
	if i != 0 {
		goto aP
	}
	p = c
	q = d
	r = 0
	s = G
	t = 124
	goto a
aK:
	bv = 0
	bw = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bv <= bw {
		bx = bw
		goto aL
	}
	p = c
	q = d
	r = bv
	s = 0
	t = 123
	goto a
c:
	aE = 124
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bP {
		H = c
		I = o
		J = d
		K = aE
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	if bQ != 0 {
		H = c
		I = o
		J = d
		K = aE
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	H = c
	I = o
	J = d
	K = aE
	goto l
O:
	dB = *(*int32)(unsafe.Add(a, uint32(bO)))
	m.Env.PyErr_SetString(m, dB, bN)
	a = m.M
	o = bM
	goto c
aQ:
	bM = k
	bN = dw + 51519
	bO = dx
	goto O
aM:
	dz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dA = m.G27
	if dz != dA {
		goto aR
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bK + 1
aS:
	l = g
	goto e
aN:
	dl = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	i = dl
	goto aO
aP:
	dm = m.G1
	dn = m.G5
	do = m.G15
	if d == dn {
		bM = 0
		bN = dm + 62604
		bO = do
		goto O
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dq = m.G16
	if dp != dq {
		goto aT
	}
	bA = m.Env.PyDict_Copy(m, d)
	a = m.M
	if bA != 0 {
		k = bA
		goto P
	}
	o = 0
	goto c
P:
	ds = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[220])))
	dt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dt)+64))
	if bD == 0 {
		goto aU
	}
	du = m.G1
	dv = m.Env.Py_EnterRecursiveCall(m, du+12782)
	a = m.M
	if dv == 0 {
		goto aV
	}
	o = k
	goto c
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	dr = m.G16
	bB = Fn11241(m, dr, b+68, -2147483647, ab)
	a = m.M
	if bB == ab {
		o = ab
		goto c
	}
	k = bB
	goto P
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto R
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		l = ac
		goto e
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		l = ac
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = ac
	goto e
aU:
	bF = m.Env.PyObject_Call(m, i, bC, k)
	a = m.M
	if bF != 0 {
		ac = bF
		goto Q
	}
	o = k
	goto c
aV:
	bE = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, i, bC, k)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bE != 0 {
		ac = bE
		goto Q
	}
	dw = m.G1
	dx = m.G20
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto aQ
	}
	o = k
	goto c
aR:
	bL = m.Env.PyObject_Str(m, g)
	a = m.M
	if bL != 0 {
		l = bL
		goto e
	}
	p = c
	q = d
	r = 0
	s = G
	t = 126
	goto a
ar:
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[221])))
	dE = m.Env.PyDict_SetItem(m, f, dD, cH)
	a = m.M
	if dE < 0 {
		goto w
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[222])))
	dH = m.Env.PyDict_SetItem(m, f, dG, l)
	a = m.M
	if dH < 0 {
		goto w
	}
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[223])))
	dK = m.Env.PyDict_SetItem(m, f, dJ, n)
	a = m.M
	if dK < 0 {
		goto w
	}
	dL = m.G18
	if d == dL {
		goto S
	}
	dM = m.G17
	if d == dM {
		goto S
	}
	dN = m.G5
	if d != dN {
		goto aW
	}
S:
	dO = m.G18
	bX = base.B2i32(d == dO)
aX:
	if bX == 0 {
		goto T
	}
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[224])))
	dR = m.Env.PyDict_SetItem(m, f, dQ, d)
	a = m.M
	if 0 <= dR {
		goto T
	}
	p = c
	q = d
	r = l
	s = f
	t = 131
	goto a
w:
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto U
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bU
	if bU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	bV = m.G1
	Fn11235(m, bV+12262, 128, bV+1772)
	a = m.M
	bW = 0
	L = c
	N = d
	y = n
	O = bW
	P = l
	Q = bW
	goto j
aW:
	bS = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= bS {
		bX = bS
		goto aX
	}
	p = c
	q = d
	r = l
	s = f
	t = 130
	goto a
T:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bY + 1
aY:
	L = c
	N = d
	y = n
	O = f
	P = l
	Q = f
	goto j
}
