//go:build !arm64 && !amd64

package p79

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p78"
	"unsafe"
)

func Fn610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, cr, b, at, ac, ad, au, ae, av, af, aw, ag, cs, ct, ax, cu int32
	var ay, cv, az, K, cw, ah, cx, L, aA, ai, aj, aB, ak, aC, cy, aD int32
	var cz, aE, B, cA, aF, aG, cB, cC, cD, C, e, f, aH, aI, aJ, cE int32
	var al, cF, D, aK, aL, cG, cH, cI, aM, o, cJ, cK, am, an, aN, aO int32
	var aP, aQ, aR, s, p, aS, cL, cM, t, aT, c, aU, aV, aW, aX, aY int32
	var aZ, a0, cN, cO, a1, a2, N, a3, cP, a4, ao, a5, a6, E, cQ, cR int32
	var cS, cT, a7, a8, a9, cU, cV, cW, O, ba, ap, bb, bc, aq, bd, F int32
	var G, be, bf, h, bg, bh, cX, ar, q, H, cY, cZ, bi, bj, bk, bl int32
	var bm, d, g, bn, bo, bp, bq, c0, c1, br, bs, c2, c3, l, bt, bu int32
	var c4, c5, c6, c7, bv, as, P, Q, R, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, c8, c9, n, bF, bG, da, bH, db, bI, dc, dd, de, df, bJ int32
	var dg, dh, di, bK, bL, A, bM, bN, u, bO, bP, bQ, bR, bS, bT, dj int32
	var bU, bV, dk, dl, dm, r, v, bW, bX, bY, bZ, b0, b1, w, x, y int32
	var z, b2, b3, b4, b5, b6, b7, i, j, k, b8, S, I, T, b9, ca int32
	var cb, cc, U, cd, ce, V, cf, cg, W, ch, ci, cj, X, dn, do, dp int32
	var Y, ck, cl, Z, cm, cn, aa, co, cp, cq, J int32
	var dq, dr int64
	var ds float64
	_, _, _, _, _, _ = cA, cD, cT, cW, dm, dp
	ab = 0
	cr = m.G0
	b = cr - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	at = m.G1
	dq = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dr
	if l3 == ab {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto i
	}
	if ac == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 110344
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 30144
	cA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto X
	}
	aF = B + 6181
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	if l2 < 2 {
		goto Z
	}
	aG = 3
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	cB = m.G10
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, B+122397, b)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Z == 0 {
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cm {
		goto j
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cn
	if cn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
j:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aa == 0 {
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < co {
		goto k
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cp
	if cp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
k:
	cq = m.G1
	Fn388(m, cq+110231, 926, cq+2351)
	a = m.M
	J = 0
g:
	m.G0 = b + 144
	return J
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Y == 0 {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ck {
		goto f
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cl
	if cl != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X + 110344
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X + 30144
	dn = m.G10
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, X+122397, b+80)
	a = m.M
	goto i
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+116))
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
ac:
	aJ = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[2])))
	al = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[3])))
	cF = *(*int32)(unsafe.Add(a, uint32(al)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cE, al, cF)
	a = m.M
	if D == 0 {
		goto ad
	}
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aK {
		o = D
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aK + 1
	o = D
u:
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cK = m.G43
	if cJ == cK {
		goto ae
	}
	aR = b + 128 | 4
	s = o
	p = 0
	aS = -2147483646
af:
	cL = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	cM = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[4])))
	if t == 0 {
		goto ag
	}
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aT + 1
ah:
	c = m.Env.PyObject_Vectorcall(m, s, aR, aS, t)
	a = m.M
	if p == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto v
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	if c != 0 {
		goto ai
	}
	i = e
	j = 927
	k = f
a:
	b8 = m.G1
	Fn388(m, b8+110231, j, b8+2351)
	a = m.M
	S = i
	I = 0
	T = k
aj:
	b9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b9 {
		goto x
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ca
	if ca != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	cb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cb {
		goto y
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cc
	if cc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	U = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if U == 0 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cd {
		goto m
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ce
	if ce != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if V == 0 {
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cf {
		goto n
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cg
	if cg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if W == 0 {
		J = I
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		J = I
		goto g
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		J = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	J = I
	goto g
p:
	switch l2 + -2 {
	case 0:
		ai = ab
		goto z
	case 1:
		goto ak
	default:
		goto W
	}
q:
	ag = 0
	cs = m.G1
	ct = Fn524(m, l3, l1+l2<<2, b+128, ag, b+112, l2, ac, cs+110344, ag)
	a = m.M
	if ct < ag {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ax != 0 {
		K = ax
		goto al
	}
	cu = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ay {
		goto am
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = ay + 1
am:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	K = az
al:
	if 1 < uint32(l2) {
		C = K
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if cw == 0 {
		cj = l2
		goto t
	}
	ah = l2 + 1
	if ah == 2 {
		C = K
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b+112+ah<<2)))
	if cx == 0 {
		cj = ah
		goto t
	}
	C = K
	goto c
r:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aw {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aw + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	goto q
s:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < av {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = av + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	goto r
V:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < au {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = au + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	goto s
z:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aB {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aB + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aC {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aC + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ak
	if ai != 0 {
		C = ai
		goto c
	}
	cy = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aD {
		goto as
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aD + 1
as:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aE
	C = aE
	goto c
ak:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aA {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aA + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	ai = L
	goto z
X:
	aF = B + 7131
	goto Y
Z:
	aG = 2
	goto aa
ad:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto A
	}
	cG = m.G11
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, aL, cH)
	a = m.M
	if cI != 0 {
		goto au
	}
	i = e
	j = 927
	k = f
	goto a
A:
	aM = Fn410(m, al)
	a = m.M
	if aM != 0 {
		o = aM
		goto u
	}
	i = e
	j = 927
	k = f
	goto a
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ae:
	am = *(*int32)(unsafe.Add(a, uint32(o)+8))
	an = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aN + 1
av:
	aO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aO + 1
aw:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	aR = b + 128
	s = am
	p = an
	aS = 3
	goto af
C:
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	i = b5
	j = b6
	k = b7
	goto a
d:
	b2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b2 {
		i = x
		j = y
		k = z
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b3
	if b3 != 0 {
		i = x
		j = y
		k = z
		goto a
	}
	b4 = w
	b5 = x
	b6 = y
	b7 = z
	goto C
e:
	bW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bW {
		goto D
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bX
	if bX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	bY = 927
	if r == 0 {
		i = e
		j = bY
		k = f
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		i = e
		j = bY
		k = f
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	b1 = 927
	if b0 != 0 {
		i = e
		j = b1
		k = f
		goto a
	}
	b4 = r
	b5 = e
	b6 = b1
	b7 = f
	goto C
E:
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		goto F
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	dj = Fn553(m)
	a = m.M
	if dj != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR
	bU = m.G1
	if q != 0 {
		goto ay
	}
	bV = 30144
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU + bV
	dk = m.G25
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, bU+59132, b+64)
	a = m.M
ax:
	if q != 0 {
		r = 0
		v = q
		goto e
	}
	i = e
	j = 927
	k = f
	goto a
G:
	i = g
	j = bQ
	k = d
	goto a
H:
	w = bO
	x = g
	y = bP
	z = d
	goto d
b:
	S = g
	I = u
	T = d
	goto aj
I:
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	if by == 0 {
		goto aA
	}
	bB = m.G30
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		u = bB
		goto b
	}
	bD = m.G30
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	u = bD
	goto b
K:
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bw {
		r = P
		v = Q
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bx
	if bx != 0 {
		r = P
		v = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	r = P
	v = Q
	goto e
ag:
	as = 0
	if p == as {
		r = as
		v = s
		goto e
	}
	P = as
	Q = s
	R = p
	goto K
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = m.G21
	if a0 == cN {
		goto aB
	}
	cO = m.G20
	if a0 != cO {
		goto aC
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 != 2 {
		E = a1
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a3 {
		a4 = a2
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a3 + 1
	cP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = cP
aD:
	ao = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if a5 <= 1073741823 {
		bc = N
		aq = ao
		bd = a5
		goto M
	}
	F = N
	G = ao
N:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		d = F
		g = G
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf == 0 {
		bk = c
		bl = F
		bm = G
		goto O
	}
	d = F
	g = G
h:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto P
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto Q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[5])))
	if g != c1 {
		goto aE
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if br <= 1073741823 {
		goto aF
	}
	u = g
	goto b
O:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	d = bl
	g = bm
	goto h
aC:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h != 0 {
		goto aG
	}
	w = c
	x = e
	y = 927
	z = f
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(aq))) = bd + 1
	F = bc
	G = aq
	goto N
aH:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ba {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ba + 1
aI:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741824 <= bb {
		F = O
		G = ap
		goto N
	}
	bc = O
	aq = ap
	bd = bb
	goto M
L:
	if E < 3 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	cQ = m.G1
	cR = m.G25
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, cQ+122481, b+32)
	a = m.M
	w = c
	x = e
	y = 927
	z = f
	goto d
aB:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a6 == 2 {
		goto aH
	}
	E = a6
	goto L
aJ:
	a7 = 927
	if E < 0 {
		w = c
		x = e
		y = a7
		z = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	a8 = m.G1
	if E == 1 {
		goto aK
	}
	a9 = 30144
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8 + a9
	cU = m.G25
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, a8+59132, b+48)
	a = m.M
	w = c
	x = e
	y = a7
	z = f
	goto d
aK:
	a9 = 122975
	goto aL
aG:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto R
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	cX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(cX)+112))
	q = m.T0[ar].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if q == 0 {
		bR = 0
		goto E
	}
	H = m.T0[ar].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if H == 0 {
		bR = 1
		goto E
	}
	cY = m.T0[ar].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	cZ = Fn556(m, cY)
	a = m.M
	if !(0 <= cZ) {
		P = H
		Q = q
		R = h
		goto K
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		d = q
		g = H
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		d = q
		g = H
		goto h
	}
	bk = h
	bl = q
	bm = H
	goto O
aE:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bs + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	l = m.Env.PyObject_VectorcallMethod(m, c3, b+128, int32(-2147483645), int32(0))
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		goto S
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	if l != 0 {
		goto aN
	}
	bQ = 930
	goto G
aF:
	*(*int32)(unsafe.Add(a, uint32(g))) = br + 1
	u = g
	goto b
aN:
	c4 = m.G31
	if l == c4 {
		goto T
	}
	c5 = m.G30
	if l == c5 {
		goto T
	}
	c6 = m.G5
	if l != c6 {
		goto aO
	}
T:
	c7 = m.G31
	by = base.B2i32(l == c7)
	goto I
aO:
	bv = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bv {
		by = bv
		goto I
	}
	bO = l
	bP = 930
	goto H
aA:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bE + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	n = m.Env.PyObject_VectorcallMethod(m, c9, b+128, int32(-2147483646), int32(0))
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto U
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if n == 0 {
		bQ = 932
		goto G
	}
	da = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[8])))
	db = m.G31
	if n == bH {
		A = db
		goto o
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dc = m.G36
	if bI != dc {
		goto aQ
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	de = m.G30
	df = m.G31
	if dd&1 != 0 {
		goto aR
	}
	bJ = de
aS:
	A = bJ
o:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		u = A
		goto b
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bN
	if bN != 0 {
		u = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = A
	goto b
aQ:
	dg = m.G35
	if bI != dg {
		goto aT
	}
	ds = *(*float64)(unsafe.Add(a, uint32(n)+8))
	dh = m.G30
	di = m.G31
	if base.F64_eq(ds, float64(0)) != 0 {
		goto aU
	}
	bK = dh
aV:
	A = bK
	goto o
aR:
	bJ = df
	goto aS
aT:
	bL = m.Env.PyObject_RichCompare(m, n, bH, int32(2))
	a = m.M
	if bL != 0 {
		A = bL
		goto o
	}
	bO = n
	bP = 932
	goto H
aU:
	bK = di
	goto aV
ay:
	bV = 122975
	goto az
}
func Fn666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b7, b, b8, ag, ah, ar, ai, b9, ca, y, P, cb, cc, cd, Q int32
	var as, c, ce, at, cf, au, cg, R, ch, ci, cj, av, aw, ck, h, cl int32
	var cm, cn, co, ax, ay, az, aA, aB, aC, aD, cp, cq, n, aE, aF, cr int32
	var cs, ct, cu, aG, aH, aI, aJ, aK, aL, cv, cw, aM, cx, cy, G, aN int32
	var aO, aP, aQ, aR, aS, cz, cA, o, aT, aU, cB, cC, cD, cE, aV, aW int32
	var aX, aY, aZ, a0, cF, cG, a1, cH, cI, H, a2, a3, a4, a5, cJ, a6 int32
	var cK, a7, cL, cM, z, cN, cO, cP, d, a8, a9, cQ, ba, cR, bb, cS int32
	var cT, A, aj, cU, cV, bc, bd, be, cW, S, cX, T, cY, cZ, g, c0 int32
	var c1, bf, bg, bh, c2, U, ak, bi, u, v, bj, bk, c3, bl, c4, bm int32
	var c5, c6, B, c7, c8, c9, D, bn, bo, V, bp, bq, br, bs, da, db int32
	var i, dc, bt, dd, bu, de, df, q, bv, al, dg, bw, bx, I, dh, e int32
	var by, bz, bA, bB, bC, bD, di, dj, dk, dl, bE, bF, C, bG, dm, am int32
	var bH, dn, do, f, dp, dq, bI, bJ, bK, dr, W, an, bL, w, X, Y int32
	var bM, bN, bO, bP, bQ, ds, dt, du, dv, dw, ao, bR, bS, bT, j, bU int32
	var Z, aa, ab, J, E, K, L, bV, bW, p, r, s, t, bX, bY, ac int32
	var ad, ae, bZ, b0, F, N, b1, ap, k, l, b2, b3, x, af, b4, b5 int32
	var b6, O int32
	var dx int64
	_, _, _ = cd, cj, dw
	aq = 0
	b7 = m.G0
	b = b7 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	b8 = m.G1
	dx = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dx
	if l3 == aq {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto d
	}
	if ag == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 94960
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R + 122975
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, R+122397, b+16)
	a = m.M
d:
	b6 = m.G1
	Fn388(m, b6+94941, 1672, b6+2351)
	a = m.M
	O = 0
g:
	m.G0 = b + 80
	return O
p:
	if h != 0 {
		goto U
	}
	j = 1674
a:
	bU = m.G1
	Fn388(m, bU+94941, j, bU+2351)
	a = m.M
	x = 0
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if af == 0 {
		O = x
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b4 {
		O = x
		goto g
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b5
	if b5 != 0 {
		O = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	O = x
	goto g
V:
	ck = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	h = ck
	goto p
W:
	if y == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
k:
	ce = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[10])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if au == 0 {
		goto V
	}
	cg = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	h = cg
	goto p
n:
	if l2 != 1 {
		goto T
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	c = Q
	goto k
o:
	ai = 0
	b9 = m.G1
	ca = Fn524(m, l3, l1+l2<<2, b+72, ai, b+68, l2, ag, b9+94960, ai)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ca < ai {
		goto W
	}
	if l2 != 0 {
		c = y
		goto k
	}
	if y != 0 {
		c = y
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 94960
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 122975
	cb = m.G10
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, P+122397, b+48)
	a = m.M
	goto d
S:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ar + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	goto o
b:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		x = k
		goto h
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		x = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	x = k
	goto h
e:
	b1 = m.G1
	Fn388(m, b1+94941, N, b1+2351)
	a = m.M
	ap = 0
	if F == ap {
		x = ap
		goto h
	}
	k = ap
	l = F
	goto b
q:
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bZ {
		F = ad
		N = ae
		goto e
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b0
	if b0 != 0 {
		F = ad
		N = ae
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	F = ad
	N = ae
	goto e
c:
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto r
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bY
	if bY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if r == 0 {
		F = s
		N = t
		goto e
	}
	ac = r
	ad = s
	ae = t
	goto q
i:
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bV {
		goto s
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bW
	if bW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	if J == 0 {
		F = K
		N = L
		goto e
	}
	p = J
	r = 0
	s = K
	t = L
	goto c
j:
	J = 0
	E = Z
	K = aa
	L = ab
	goto i
U:
	cl = m.G31
	if h == cl {
		goto t
	}
	cm = m.G30
	if h == cm {
		goto t
	}
	cn = m.G5
	if h != cn {
		goto Z
	}
t:
	co = m.G31
	az = base.B2i32(h == co)
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if az == 0 {
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
ab:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	n = m.Env.PyObject_VectorcallMethod(m, cq, b+72, int32(-2147483647), aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if n != 0 {
		goto ac
	}
	j = 1675
	goto a
Z:
	ax = 0
	ay = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if ax <= ay {
		az = ay
		goto aa
	}
	Z = h
	aa = ax
	ab = 1674
	goto j
x:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	j = bT
	goto a
v:
	cJ = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[11])))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if a7 == 0 {
		goto ad
	}
	cL = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	z = cL
ae:
	if z != 0 {
		goto af
	}
	j = 1679
	goto a
ac:
	cr = m.G31
	if n == cr {
		goto y
	}
	cs = m.G30
	if n == cs {
		goto y
	}
	ct = m.G5
	if n != ct {
		goto ag
	}
y:
	cu = m.G31
	aI = base.B2i32(n == cu)
ah:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if aI == 0 {
		goto ai
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cw
	aM = 1676
	cx = m.G25
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	G = Fn399(m, cy, b+76, -2147483647)
	a = m.M
	if G == aL {
		j = aM
		goto a
	}
	aN = 0
	Fn401(m, G, aN, aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		j = aM
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	aQ = 1676
	if aP != 0 {
		j = aQ
		goto a
	}
	bS = G
	bT = aQ
	goto x
ag:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if aG <= aH {
		aI = aH
		goto ah
	}
	Z = n
	aa = aG
	ab = 1675
	goto j
ai:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
aj:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	o = m.Env.PyObject_VectorcallMethod(m, cA, b+72, int32(-2147483647), aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if o == 0 {
		j = 1677
		goto a
	}
	cB = m.G31
	if o == cB {
		goto B
	}
	cC = m.G30
	if o == cC {
		goto B
	}
	cD = m.G5
	if o != cD {
		goto ak
	}
B:
	cE = m.G31
	aX = base.B2i32(o == cE)
al:
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if aX == 0 {
		goto v
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cG
	a1 = 1678
	cH = m.G44
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	H = Fn399(m, cI, b+76, -2147483647)
	a = m.M
	if H == a0 {
		j = a1
		goto a
	}
	a2 = 0
	Fn401(m, H, a2, a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		j = a1
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	a5 = 1678
	if a4 == 0 {
		bS = H
		bT = a5
		goto x
	}
	j = a5
	goto a
ak:
	aV = 0
	aW = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if aV <= aW {
		aX = aW
		goto al
	}
	Z = o
	aa = aV
	ab = 1677
	goto j
ad:
	cM = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	z = cM
	goto ae
af:
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[12])))
	cP = m.G5
	d = m.Env.PyNumber_Power(m, cO, z, cP)
	a = m.M
	if d == 0 {
		Z = z
		aa = 0
		ab = 1679
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	cQ = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[13])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if bb == 0 {
		goto am
	}
	cS = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	A = cS
an:
	if A != 0 {
		goto ao
	}
	ao = 1680
E:
	bR = m.G1
	Fn388(m, bR+94941, ao, bR+2351)
	a = m.M
	k = 0
	l = d
	goto b
am:
	cT = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	A = cT
	goto an
ao:
	aj = 0
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[8])))
	bc = Fn595(m, A, cV)
	a = m.M
	if !(aj <= bc) {
		p = A
		r = aj
		s = d
		t = 1680
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	cW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[14])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bc == 0 {
		goto ap
	}
	if T == 0 {
		goto aq
	}
	cY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	g = cY
ar:
	if g != 0 {
		goto as
	}
	ao = 1681
	goto E
ap:
	if T == 0 {
		goto at
	}
	da = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	i = da
au:
	if i != 0 {
		goto av
	}
	ao = 1683
	goto E
aq:
	cZ = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	g = cZ
	goto ar
as:
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c1 = m.G36
	if c0 != c1 {
		goto aw
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if bf <= 1073741823 {
		goto ax
	}
	u = g
l:
	v = Fn667(m, d, u)
	a = m.M
	if v != 0 {
		goto ay
	}
	J = 0
	E = u
	K = d
	L = 1681
	goto i
G:
	if 1073741823 < ak {
		u = U
		goto l
	}
	bi = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		u = U
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = U
	goto l
aw:
	bh = m.Env.PyNumber_Long(m, g)
	a = m.M
	if bh != 0 {
		goto az
	}
	p = g
	r = aj
	s = d
	t = 1681
	goto c
ax:
	bg = bf + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	U = g
	ak = bg
	goto G
az:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	U = bh
	ak = c2
	goto G
ay:
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	c3 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[13])))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if bm == 0 {
		goto aA
	}
	c5 = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, c, bl)
	a = m.M
	B = c5
aB:
	if B != 0 {
		goto aC
	}
	p = v
	r = 0
	s = d
	t = 1681
	goto c
aA:
	c6 = m.Env.PyObject_GetAttr(m, c, bl)
	a = m.M
	B = c6
	goto aB
aC:
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[19])))
	c9 = m.G5
	D = m.Env.PyNumber_Power(m, c8, B, c9)
	a = m.M
	if D == 0 {
		J = v
		E = B
		K = d
		L = 1681
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	V = Fn572(m, v, D, 0)
	a = m.M
	if V == 0 {
		p = v
		r = D
		s = d
		t = 1681
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
J:
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < br {
		k = V
		l = d
		goto b
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	if bs != 0 {
		k = V
		l = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	k = V
	l = d
	goto b
at:
	db = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	i = db
	goto au
av:
	dc = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[13])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bu == 0 {
		goto aD
	}
	de = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	q = de
aE:
	if q != 0 {
		goto aF
	}
	ac = i
	ad = d
	ae = 1683
	goto q
aD:
	df = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	q = df
	goto aE
aF:
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bv)+56))
	if al == 0 {
		goto K
	}
	dg = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if dg == 0 {
		goto K
	}
	bw = 1683
	bx = m.G5
	I = m.Env.PySlice_New(m, bx, q, bx)
	a = m.M
	if I == 0 {
		p = q
		r = i
		s = d
		t = bw
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(al)+4))
	e = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, i, I)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	if e == 0 {
		p = q
		r = i
		s = d
		t = bw
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	di = m.G31
	if e == di {
		goto O
	}
	dj = m.G30
	if e == dj {
		goto O
	}
	dk = m.G5
	if e != dk {
		goto aG
	}
O:
	dl = m.G31
	bF = base.B2i32(e == dl)
aH:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if bF != 0 {
		goto aI
	}
	if 1073741823 < C {
		goto P
	}
	bG = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	dm = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[20])))
	bH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bH {
		f = am
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bH + 1
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[20])))
	f = do
f:
	dp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dq = m.G36
	if dp != dq {
		goto aJ
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if bI <= 1073741823 {
		goto aK
	}
	w = f
m:
	X = Fn667(m, d, w)
	a = m.M
	if X != 0 {
		goto aL
	}
	Y = w
aM:
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		goto Q
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Q:
	bO = m.G1
	Fn388(m, bO+94941, 1683, bO+2351)
	a = m.M
	k = 0
	l = d
	goto b
K:
	ds = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ds
	dt = m.G1
	du = m.G10
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, dt+81188, b)
	a = m.M
	p = q
	r = i
	s = d
	t = 1683
	goto c
aL:
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		k = X
		l = d
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		k = X
		l = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = X
	l = d
	goto b
aG:
	bE = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bE < 0 {
		Y = e
		goto aM
	}
	bF = bE
	goto aH
aI:
	if 1073741823 < C {
		f = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
	if C == 1073741823 {
		f = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		f = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	goto f
R:
	if 1073741823 < an {
		w = W
		goto m
	}
	bL = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bL
	if bL != 0 {
		w = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	w = W
	goto m
aJ:
	bK = m.Env.PyNumber_Long(m, f)
	a = m.M
	if bK != 0 {
		goto aN
	}
	J = 0
	E = f
	K = d
	L = 1683
	goto i
aK:
	bJ = bI + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	W = f
	an = bJ
	goto R
aN:
	dr = *(*int32)(unsafe.Add(a, uint32(f)))
	W = bK
	an = dr
	goto R
}
func Fn800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, cw, b, aS, Q, aT, aj, aU, ak, aV, al, aW, am, cx, cy, an int32
	var aX, ao, aY, ap, aZ, R, cz, cA, cB, aq, cC, cD, a0, a1, ar, as int32
	var cE, at, au, t, u, cF, cG, cH, cI, a2, c, S, a3, cJ, av, cK int32
	var cL, cM, cN, v, aw, ax, cO, cP, A, a4, a5, ay, a6, a7, az, a8 int32
	var cQ, cR, cS, cT, a9, ba, bb, T, cU, bc, aA, d, U, l, i, cV int32
	var cW, bd, cX, aB, be, aC, bf, bg, aD, aE, bh, bi, cY, cZ, c0, bj int32
	var bk, bl, c1, aF, c2, B, bm, bn, c3, c4, c5, bo, e, bp, c6, c7 int32
	var bq, br, bs, bt, V, c8, bu, c9, W, X, aG, Y, bv, f, Z, C int32
	var n, j, da, db, bw, dc, aH, bx, aI, by, aJ, bz, aK, bA, bB, dd int32
	var de, df, bC, bD, dg, w, bE, dh, di, bF, bG, bH, bI, aa, bJ, bK int32
	var bL, dj, aL, dk, bM, dl, dm, dn, do, x, D, dp, dq, E, bN, bO int32
	var bP, bQ, bR, y, bS, o, bT, bU, bV, dr, aM, ds, F, bW, bX, dt int32
	var du, dv, bY, p, bZ, b0, b1, dw, aN, dx, b2, dy, dz, dA, dB, z int32
	var b3, b4, dC, dD, G, b5, b6, H, b7, b8, ab, aO, aP, aQ, q, r int32
	var s, k, b9, ca, I, J, K, cb, cc, cd, ce, cf, g, h, cg, L int32
	var N, ch, ci, ac, cj, ck, ad, cl, cm, ae, cn, co, O, af, dE, dF int32
	var dG, ag, cp, cq, ah, cr, cs, ai, ct, cu, cv, P int32
	var dH, dI int64
	_, _ = cB, dG
	aR = 0
	cw = m.G0
	b = cw - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aS = m.G1
	dH = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dI
	if l3 == aR {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto e
	}
	if Q == 0 {
		goto u
	}
	aT = l1 + l2<<2
	switch l2 {
	case 0:
		goto V
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 18124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 30144
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, R+122397, b)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == 0 {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cr {
		goto k
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cs
	if cs != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == 0 {
		goto l
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		goto l
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cu
	if cu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
l:
	cv = m.G1
	Fn388(m, cv+18105, 4019, cv+2351)
	a = m.M
	P = 0
g:
	m.G0 = b + 96
	return P
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag == 0 {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cp {
		goto f
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cq
	if cq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 18124
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 30144
	dE = m.G10
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, af+122397, b+32)
	a = m.M
	goto e
Y:
	O = u + 2
	goto b
Z:
	O = u + 3
	goto b
aa:
	O = l2 + as
	goto b
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if a3&536870912 != 0 {
		goto ab
	}
	cJ = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[23])))
	cK = m.G5
	if av == cK {
		goto ac
	}
	cL = m.G17
	if S == cL {
		goto x
	}
	if a3&268435456 == 0 {
		goto x
	}
ac:
	cM = m.Env.PyNumber_Remainder(m, av, c)
	a = m.M
	v = cM
ad:
	aw = 4021
	ax = 0
	if v == ax {
		g = aw
		h = ax
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	cO = m.G10
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	A = Fn399(m, cP, b+84, -2147483647)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if A == 0 {
		g = aw
		h = ax
		goto a
	}
	ay = 0
	Fn401(m, A, ay, ay)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		g = aw
		h = ay
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	az = 0
	a8 = 4021
	if a7 == az {
		cd = A
		ce = a8
		cf = az
		goto z
	}
	g = a8
	h = az
a:
	cg = m.G1
	Fn388(m, cg+18105, g, cg+2351)
	a = m.M
	L = 0
	N = h
ae:
	if N == 0 {
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ch {
		goto m
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ci
	if ci != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ac == 0 {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto n
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck
	if ck != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad == 0 {
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cl {
		goto o
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cm
	if cm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == 0 {
		P = L
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cn {
		P = L
		goto g
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = co
	if co != 0 {
		P = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	P = L
	goto g
A:
	a0 = 3
	a1 = l2 & a0
	if a1 == a0 {
		au = l2
		goto af
	}
	ar = b + 64 + l2<<2
	as = 0
ag:
	cE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cE == 0 {
		goto aa
	}
	at = as + 1
	if a1^at != 3 {
		ar = ar + 4
		as = at
		goto ag
	}
	au = l2 + at
af:
	if uint32(l2) < 3 {
		goto h
	}
	t = b + 64 + au<<2
	u = au
ah:
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if cF == 0 {
		O = u
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if cG != 0 {
		goto ai
	}
	O = u + 1
	goto b
V:
	aq = 0
	cC = m.G1
	cD = Fn524(m, l3, aT, b+80, aq, b+64, l2, Q, cC+18124, aq)
	a = m.M
	if cD < aq {
		goto e
	}
	goto A
u:
	if l2 != 3 {
		goto X
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aX {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aX + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aY {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aY + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aZ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aZ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	goto h
v:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aW {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aW + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	am = 0
	cx = m.G1
	cy = Fn524(m, l3, aT, b+80, am, b+64, l2, Q, cx+18124, am)
	a = m.M
	if cy < am {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto A
w:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aV + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	goto v
W:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aU {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	goto w
ai:
	cH = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if cH == 0 {
		goto Y
	}
	cI = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cI == 0 {
		goto Z
	}
	a2 = u + 4
	if a2 != 3 {
		t = t + 16
		u = a2
		goto ah
	}
	goto h
z:
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	g = ce
	h = cf
	goto a
ab:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cS = m.G20
	if S == cS {
		goto ap
	}
	cT = m.G21
	if S != cT {
		goto aq
	}
ap:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		aA = a9
		d = c
		U = a9
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
	bb = 0
	aA = bb
	d = c
	U = bb
B:
	l = aA
	i = 0
ar:
	if U != 0 {
		goto as
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = m.G20
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cV != cW {
		goto at
	}
	if bd <= l {
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(cX+l<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(aB)))
	if be < 1073741824 {
		bg = be
		aD = aB
		goto C
	}
	aE = aB
D:
	bS = l + 1
	o = aE
au:
	if i == 0 {
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		goto p
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	bV = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[2])))
	aM = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[24])))
	ds = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dr, aM, ds)
	a = m.M
	if F == 0 {
		goto av
	}
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		p = F
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bW + 1
	p = F
E:
	bZ = m.Env.PySequence_Contains(m, p, o)
	a = m.M
	if 0 <= bZ {
		goto aw
	}
	q = p
	r = 4023
	s = o
	k = d
c:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b9 {
		goto F
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ca
	if ca != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	if q == 0 {
		g = r
		h = s
		goto a
	}
	I = q
	J = r
	K = s
G:
	cb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cb {
		g = J
		h = K
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cc
	if cc != 0 {
		g = J
		h = K
		goto a
	}
	cd = I
	ce = J
	cf = K
	goto z
x:
	cN = m.Env.PyUnicode_Format(m, av, c)
	a = m.M
	v = cN
	goto ad
q:
	q = 0
	r = aO
	s = aP
	k = aQ
	goto c
aq:
	T = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if T == 0 {
		g = 4022
		h = 0
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cU)+112))
	if bc != 0 {
		aA = -1
		d = T
		U = bc
		goto B
	}
	aO = 4022
	aP = 0
	aQ = T
	goto q
H:
	q = 0
	r = 4023
	s = o
	k = d
	goto c
ax:
	dw = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[25])))
	dx = m.G5
	if aN == dx {
		goto ay
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(b2)+84))
	dz = m.G17
	if b2 == dz {
		goto I
	}
	if dy&268435456 == 0 {
		goto I
	}
ay:
	dA = m.Env.PyNumber_Remainder(m, aN, c)
	a = m.M
	z = dA
az:
	b3 = 4024
	if z != 0 {
		goto aA
	}
	q = 0
	r = b3
	s = o
	k = d
	goto c
i:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	bl = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[2])))
	aF = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[24])))
	c2 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, c1, aF, c2)
	a = m.M
	if B == 0 {
		goto aB
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		e = B
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bm + 1
	e = B
K:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c6 = m.G20
	if bp == c6 {
		goto aC
	}
	c7 = m.G21
	if bp != c7 {
		goto aD
	}
aC:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if bq <= 1073741823 {
		goto aE
	}
	f = e
	Z = 0
	C = 0
r:
	n = Z
	j = i
aF:
	if C != 0 {
		goto aG
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)+4))
	db = m.G20
	bw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if da != db {
		goto aH
	}
	if bw <= n {
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(dc+n<<2)))
	bx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bx < 1073741824 {
		aJ = aH
		bz = bx
		goto L
	}
	aK = aH
M:
	bI = n + 1
	aa = aK
aI:
	if j == 0 {
		goto s
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto s
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	bL = m.Env.PySequence_Contains(m, c, aa)
	a = m.M
	if 0 <= bL {
		goto aJ
	}
	y = 4026
d:
	I = f
	J = y
	K = aa
	goto G
as:
	bh = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bh != 0 {
		bS = l
		o = bh
		goto au
	}
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto i
	}
	cY = m.G22
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = Fn440(m, bi, cZ)
	a = m.M
	if c0 != 0 {
		goto aK
	}
	aO = 4022
	aP = i
	aQ = d
	goto q
C:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bg + 1
	aE = aD
	goto D
at:
	if bd <= l {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d+16+l<<2)))
	bf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bf {
		aE = aC
		goto D
	}
	bg = bf
	aD = aC
	goto C
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aB:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto N
	}
	c3 = m.G11
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, bn, c4)
	a = m.M
	if c5 != 0 {
		goto aL
	}
	g = 4025
	h = i
	goto a
N:
	bo = Fn410(m, aF)
	a = m.M
	if bo != 0 {
		e = bo
		goto K
	}
	g = 4025
	h = i
	goto a
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
O:
	if 1073741823 < aG {
		f = W
		Z = X
		C = Y
		goto r
	}
	bv = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		f = W
		Z = X
		C = Y
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = W
	Z = X
	C = Y
	goto r
aD:
	bt = 4025
	V = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if V == 0 {
		aO = bt
		aP = i
		aQ = e
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(c8)+112))
	if bu == 0 {
		q = V
		r = bt
		s = i
		k = e
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)))
	W = V
	X = -1
	aG = c9
	Y = bu
	goto O
aE:
	br = bq + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	bs = 0
	W = e
	X = bs
	aG = br
	Y = bs
	goto O
aM:
	dj = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[25])))
	dk = m.G5
	if aL == dk {
		goto aN
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(bM)+84))
	dm = m.G17
	if bM == dm {
		goto P
	}
	if dl&268435456 == 0 {
		goto P
	}
aN:
	dn = m.Env.PyNumber_Remainder(m, aL, c)
	a = m.M
	x = dn
aO:
	D = 4027
	if x == 0 {
		y = D
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	dp = m.G54
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	E = Fn399(m, dq, b+84, -2147483647)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bN {
		goto Q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bO
	if bO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	if E == 0 {
		y = D
		goto d
	}
	bP = 0
	Fn401(m, E, bP, bP)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bQ {
		y = D
		goto d
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	if bR != 0 {
		y = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	y = D
	goto d
j:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto R
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	dg = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[26])))
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bE + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cR
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	bF = m.Env.PyObject_VectorcallMethod(m, di, b+80, int32(-2147483644), int32(0))
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bG {
		goto S
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bH
	if bH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	if bF != 0 {
		L = bF
		N = j
		goto ae
	}
	g = 4028
	h = j
	goto a
aG:
	bA = m.T0[C].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if bA != 0 {
		bI = n
		aa = bA
		goto aI
	}
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto j
	}
	dd = m.G22
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = Fn440(m, bB, de)
	a = m.M
	if df != 0 {
		goto aQ
	}
	I = f
	J = 4025
	K = j
	goto G
L:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bz + 1
	aK = aJ
	goto M
aH:
	if bw <= n {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f+16+n<<2)))
	by = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < by {
		aK = aI
		goto M
	}
	aJ = aI
	bz = by
	goto L
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
aJ:
	if bL != 0 {
		n = bI
		j = aa
		goto aF
	}
	goto aM
P:
	do = m.Env.PyUnicode_Format(m, aL, c)
	a = m.M
	x = do
	goto aO
av:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aR
	}
	dt = m.G11
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_GivenExceptionMatches(m, bX, du)
	a = m.M
	if dv == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bY = Fn410(m, aM)
	a = m.M
	if bY == 0 {
		goto H
	}
	p = bY
	goto E
aw:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	if bZ != 0 {
		l = bS
		i = o
		goto ar
	}
	goto ax
I:
	dB = m.Env.PyUnicode_Format(m, aN, c)
	a = m.M
	z = dB
	goto az
aA:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	dC = m.G54
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	G = Fn399(m, dD, b+84, -2147483647)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b5 {
		goto U
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b6
	if b6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	if G == 0 {
		ab = b4
		goto t
	}
	H = 0
	Fn401(m, G, H, H)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		ab = H
		goto t
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		ab = H
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	ab = H
t:
	q = ab
	r = b3
	s = o
	k = d
	goto c
}
func Fn5937(m *base.Module) int32 {
	a := m.M
	var F, b, q, c, e, G, H, I, J, K, r, f, L, N, O, P int32
	var Q, s, g, R, S, T, U, V, t, d, W, X, Y, Z, aa, ab int32
	var u, h, ac, ad, ae, af, ag, v, i, ah, ai, aj, ak, al, w, j int32
	var am, an, ao, ap, aq, x, k, ar, as, at, au, av, y, l, aw, ax int32
	var ay, az, aA, z, A, B, o, C, p, D, E, n int32
	F = m.G0
	b = F - 48
	m.G0 = b
	q = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		n = q
		goto b
	}
	e = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	r = Fn5950(m, b+36, b+40, I, J, K, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))) = r
	if r == 0 {
		goto a
	}
	f = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	s = Fn5950(m, b+32, b+40, O, P, Q, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37]))) = s
	if s == 0 {
		goto a
	}
	g = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	t = Fn5950(m, b+28, b+40, T, U, V, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	u = Fn5950(m, b+24, b+40, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46]))) = u
	if u == 0 {
		goto a
	}
	h = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	v = Fn5950(m, b+20, b+40, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50]))) = v
	if v == 0 {
		goto a
	}
	i = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	w = Fn5950(m, b+16, b+40, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	x = Fn5950(m, b+12, b+40, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	y = Fn5950(m, b+8, b+40, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62]))) = y
	if y == 0 {
		goto a
	}
	l = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[64])))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[61])))
	z = Fn5950(m, b+4, b+40, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65]))) = z
	if z == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		n = 0
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	o = 0
	if B == o {
		E = o
		goto c
	}
	n = o
b:
	m.G0 = b + 48
	return n
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = E
	goto b
a:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		n = q
		goto b
	}
	p = -1
	D = C + p
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		n = p
		goto b
	}
	E = p
	goto c
}
func Fn7134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, cq, c, b, cr, cs, az, ct, cu, cv, aA, aB, cw, ag, cx, x int32
	var aC, aD, cy, cz, cA, aE, l, y, aF, z, cB, aG, cC, cD, cE, cF int32
	var cG, aH, aI, aJ, aK, cH, aL, aM, cI, n, cJ, cK, ah, ai, aN, aO int32
	var aP, aQ, aR, u, A, aS, cL, i, aT, aU, aV, aW, N, cM, aj, cN int32
	var aX, aY, aZ, a0, cO, cP, cQ, cR, cS, a1, cT, ak, O, a2, h, v int32
	var B, a3, a4, a5, cU, P, a6, a7, al, Q, R, a8, a9, S, C, ba int32
	var T, bb, cV, bc, D, cW, bd, cX, cY, cZ, c0, c1, c2, e, f, am int32
	var be, c3, E, U, bf, bg, c4, bh, bi, bj, bk, c5, c6, bl, bm, bn int32
	var V, w, bo, bp, bq, c7, an, c8, c9, p, da, db, ao, ap, br, bs int32
	var bt, bu, bv, bw, F, aq, G, bx, by, bz, bA, bB, ar, bC, bD, bE int32
	var bF, dc, bG, bH, bI, as, g, W, bJ, dd, de, at, bK, X, bL, bM int32
	var bN, df, au, dg, H, bO, bP, dh, di, dj, bQ, bR, bS, dk, o, dl int32
	var dm, I, J, bT, bU, av, aw, bV, bW, Y, q, r, Z, bX, K, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, aa, ax, b7, b8, ab, b9, ca, ac int32
	var ad, ay, cb, dn, L, ae, cc, cd, do, ce, cf, cg, ch, dp, dq, ci int32
	var cj, ck, s, t, cl, cm, af, cn, co, d, dr, cp, ds, j int32
	_ = cS
	k = 0
	cq = m.G0
	c = cq - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cr {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	case 5:
		goto U
	default:
		j = k
	}
c:
	m.G0 = c + 16
	return j
f:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = ds
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6845(m, l0)
	a = m.M
	goto f
a:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dr == 0 {
		goto g
	}
	Fn7095(m, 1)
	a = m.M
	cp = m.G1
	Fn6832(m, cp+80475, d, cp+1435)
	a = m.M
	goto g
v:
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cn {
		d = N
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = co
	if co != 0 {
		d = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = N
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = L
	m.Env.PyObject_GC_Track(m, af)
	a = m.M
	j = af
	goto c
d:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		d = s
		goto a
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		d = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = s
	goto a
h:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cb {
		L = ay
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cb + 1
	dn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = dn
V:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ae == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cc {
		goto k
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cd
	if cd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	do = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[69])))
	if ce == 0 {
		goto W
	}
	cf = m.G1
	cg = ce + -1
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[69]))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(cf+937076+cg<<2+2488)))
	m.Env.X_Py_NewReference(m, ch)
	a = m.M
	af = ch
	goto w
x:
	as = bG
	g = bH
	W = bI
y:
	switch as {
	case 0:
		goto X
	default:
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dd <= W {
		goto Y
	}
	de = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(de+W<<2)))
	bK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bK {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bK + 1
Z:
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	if X == 0 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bL {
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bM
	if bM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	bN = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[66])))
	au = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[70])))
	dg = *(*int32)(unsafe.Add(a, uint32(au)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, df, au, dg)
	a = m.M
	if H == 0 {
		goto aa
	}
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bO {
		o = H
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bO + 1
	o = H
z:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dm = m.G43
	if dl == dm {
		goto ab
	}
	Y = c + 8
	q = 0
	r = o
	Z = -2147483648
m:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	K = Fn6824(m, r, Y, Z)
	a = m.M
	if q == bX {
		goto n
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bY {
		goto n
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	if bZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto A
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	b2 = 298
	if K == 0 {
		s = b2
		t = g
		goto d
	}
	b3 = Fn7091(m, l0, K, c+12)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b4 {
		goto B
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b5
	if b5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	b6 = 1
	aa = W + b6
	if b3 == b6 {
		goto ac
	}
	if b3 != 0 {
		s = b2
		t = g
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b7 {
		ac = aa
		ad = g
		goto h
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b8
	if b8 != 0 {
		ac = aa
		ad = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	ac = aa
	ad = g
	goto h
ad:
	bG = 0
	bH = bq
	bI = k
	goto x
ae:
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto f
i:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
		goto g
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = bF + 1
	goto g
j:
	m.Env.PyErr_Clear(m)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto C
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if c7 != 0 {
		goto ad
	}
	an = 293
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[70])))
	p = Fn6822(m, c9)
	a = m.M
	if p == 0 {
		d = an
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(p)+4))
	db = m.G43
	if da == db {
		goto af
	}
	bv = c + 8
	bw = -2147483648
	F = p
	aq = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	G = Fn6824(m, F, bv, bw)
	a = m.M
	Fn6787(m, aq)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bx {
		goto D
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = by
	if by != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	if G == 0 {
		d = an
		goto a
	}
	bz = Fn7091(m, l0, G, c+12)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	if bz == 1 {
		goto ae
	}
	if bz != 0 {
		d = an
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto i
F:
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < be {
		E = am
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = be + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = c3
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bf {
		goto o
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bg
	if bg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	c4 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[69])))
	if bh == 0 {
		goto ai
	}
	bi = m.G1
	bj = bh + -1
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[69]))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(bi+937076+bj<<2+2488)))
	m.Env.X_Py_NewReference(m, bk)
	a = m.M
	V = bk
aj:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = E
	m.Env.PyObject_GC_Track(m, V)
	a = m.M
	j = V
	goto c
b:
	if f == 0 {
		d = e
		goto a
	}
	s = e
	t = f
	goto d
G:
	c2 = m.Env.PyList_Append(m, C, S)
	a = m.M
	if c2 != -1 {
		goto F
	}
	e = 289
	f = Q
	goto b
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == 0 {
		e = v
		f = h
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if D == 0 {
		e = v
		f = h
		goto b
	}
	cW = m.G63
	bd = *(*int32)(unsafe.Add(a, uint32(cW)))
	if D == bd {
		w = h
		goto j
	}
	cX = m.G22
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.G29
	if D == cY {
		e = v
		f = h
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if D == c0 {
		e = v
		f = h
		goto b
	}
	c1 = Fn6869(m, D, bd)
	a = m.M
	if c1 != 0 {
		w = h
		goto j
	}
	e = v
	f = h
	goto b
p:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	if R == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
q:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(C)+16))
	T = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if ba <= T {
		goto G
	}
	if T <= ba>>1 {
		goto G
	}
	bb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bb {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bb + 1
al:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = T + 1
	cV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(cV+T<<2))) = S
	goto F
e:
	v = 288
	B = Fn7112(m, h)
	a = m.M
	if B == 0 {
		e = v
		f = h
		goto b
	}
	a3 = Fn7091(m, l0, B, c+12)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	if a3 == 1 {
		goto am
	}
	if a3 != 0 {
		goto ak
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	al = cU
	Q = h
	goto p
r:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cK = m.G43
	if cJ == cK {
		goto an
	}
	aR = c + 8
	u = 0
	A = n
	aS = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	cL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cL
	i = Fn6824(m, A, aR, aS)
	a = m.M
	if u == 0 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		goto s
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto I
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	N = 288
	if i == 0 {
		d = N
		goto a
	}
	cM = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[68])))
	if aj != cN {
		goto ap
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if aX <= 1073741823 {
		goto aq
	}
	h = i
	goto e
ar:
	bG = 1
	bH = aL
	bI = cI
	goto x
as:
	e = 298
	f = aJ
	goto b
U:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	if l2 == aM {
		goto at
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	goto ar
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	if l2 == aK {
		goto as
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ac = cH
	ad = aJ
	goto h
S:
	if l2 != 0 {
		goto i
	}
	d = 293
	goto a
R:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if l2 != 0 {
		h = aI
		goto e
	}
	e = 290
	f = aI
	goto b
Q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if l2 != 0 {
		goto au
	}
	y = 288
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aF == 0 {
		e = y
		f = l
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if z == 0 {
		e = y
		f = l
		goto b
	}
	cB = m.G63
	aG = *(*int32)(unsafe.Add(a, uint32(cB)))
	if z == aG {
		w = l
		goto j
	}
	cC = m.G22
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.G29
	if z == cD {
		e = y
		f = l
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if z == cF {
		e = y
		f = l
		goto b
	}
	cG = Fn6869(m, z, aG)
	a = m.M
	if cG == 0 {
		e = y
		f = l
		goto b
	}
	w = l
	goto j
P:
	cs = m.G5
	if l2 == cs {
		goto av
	}
	az = 284
	if l2 == 0 {
		d = az
		goto a
	}
	ct = m.G1
	cu = m.G10
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	m.Env.PyErr_SetString(m, cv, ct+34095)
	a = m.M
	d = az
	goto a
av:
	aA = m.Env.PyList_New(m, int32(0))
	a = m.M
	if aA == 0 {
		d = 287
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[66])))
	ag = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[67])))
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cw, ag, cx)
	a = m.M
	if x == 0 {
		goto aw
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		n = x
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aC + 1
	n = x
	goto r
aw:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto J
	}
	cy = m.G11
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aD, cz)
	a = m.M
	if cA != 0 {
		goto ax
	}
	d = 288
	goto a
J:
	aE = Fn6835(m, ag)
	a = m.M
	if aE != 0 {
		n = aE
		goto r
	}
	d = 288
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
au:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aH {
		al = l2
		Q = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aH + 1
	al = l2
	Q = l
	goto p
at:
	e = 299
	f = aL
	goto b
an:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aN {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aN + 1
ay:
	aO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aO {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aO + 1
az:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto K
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	aR = c + 4
	u = ai
	A = ah
	aS = 2
	goto ao
L:
	if 1073741823 < ak {
		h = O
		goto e
	}
	a2 = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		h = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	h = O
	goto e
ap:
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	if aZ == 0 {
		goto aA
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if a0 != 0 {
		goto aB
	}
aA:
	cO = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	cP = m.G1
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, cP+30007, c)
	a = m.M
	goto v
aq:
	aY = aX + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	ak = aY
	O = i
	goto L
aB:
	a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if a1 == 0 {
		goto v
	}
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = cT
	O = a1
	goto L
am:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a6 {
		goto t
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a7
	if a7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
ai:
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[71])))
	bl = m.Env.X_PyObject_GC_New(m, c6)
	a = m.M
	if bl != 0 {
		V = bl
		goto aj
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		j = k
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		j = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	j = k
	goto c
af:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < br {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = br + 1
aC:
	bs = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bs {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bs + 1
aD:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto M
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	bv = c + 4
	bw = 1
	F = ao
	aq = ap
	goto ag
X:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ + 1
aE:
	as = 1
	W = 0
	goto y
Y:
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		goto N
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	if bS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	as = 0
	g = dk
	goto y
aa:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto O
	}
	dh = m.G11
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bP, di)
	a = m.M
	if dj != 0 {
		goto aF
	}
	s = 298
	t = g
	goto d
O:
	bQ = Fn6835(m, au)
	a = m.M
	if bQ != 0 {
		o = bQ
		goto z
	}
	s = 298
	t = g
	goto d
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
ab:
	I = *(*int32)(unsafe.Add(a, uint32(o)+8))
	J = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bT {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bT + 1
aG:
	bU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bU + 1
aH:
	av = 1
	aw = c + 4
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		Y = aw
		q = J
		r = I
		Z = av
		goto m
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		Y = aw
		q = J
		r = I
		Z = av
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	Y = aw
	q = J
	r = I
	Z = av
	goto m
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto u
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ca
	if ca != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto f
W:
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[71])))
	ci = m.Env.X_PyObject_GC_New(m, dq)
	a = m.M
	if ci != 0 {
		af = ci
		goto w
	}
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		j = k
		goto c
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ck
	if ck != 0 {
		j = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	j = k
	goto c
}
func Fn7179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, cj, b, e, ck, cl, ar, cm, cn, co, as, at, cp, X, cq, z int32
	var au, av, cr, cs, ct, aw, k, A, ax, B, cu, ay, cv, cw, cx, cy int32
	var cz, az, Y, aA, aB, aC, l, cA, cB, Z, aa, aD, aE, aF, aG, aH int32
	var r, C, aI, cC, j, aJ, aK, aL, aM, cD, ab, cE, aN, aO, aP, aQ int32
	var cF, cG, cH, cI, cJ, aR, cK, ac, O, aS, f, s, D, aT, aU, aV int32
	var cL, P, aW, aX, ad, t, Q, aY, aZ, ae, a0, cM, o, cN, cO, a1 int32
	var E, cP, a2, cQ, cR, cS, cT, cU, af, ag, a3, a4, a5, a6, F, u int32
	var a7, a8, cV, G, a9, ba, bb, bc, bd, be, bf, bg, cW, R, bh, bi int32
	var i, g, cX, cY, cZ, c0, bj, bk, bl, bm, c1, bn, c2, ah, c3, H int32
	var bo, bp, c4, c5, c6, bq, ai, br, c7, I, S, bs, bt, c8, bu, bv int32
	var bw, bx, c9, da, by, bz, bA, bB, T, U, V, bC, bD, W, n, db int32
	var dc, aj, ak, bE, bF, bG, bH, J, v, bI, bJ, bK, K, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, al, bT, bU, q, bV, bW, dd, bX, bY, c, d int32
	var bZ, b0, w, b1, b2, de, am, df, dg, p, dh, di, an, ao, b3, b4 int32
	var b5, b6, L, b7, ap, b8, N, b9, ca, cb, cc, cd, aq, ce, cf, cg int32
	var ch, dj, h, dk, ci, dl, x int32
	_ = cJ
	y = 0
	cj = m.G0
	b = cj - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ck {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	case 5:
		goto U
	default:
		x = y
	}
d:
	m.G0 = b + 16
	return x
e:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = dl
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6845(m, l0)
	a = m.M
	goto e
b:
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dk == 0 {
		goto c
	}
	Fn7095(m, 1)
	a = m.M
	ci = m.G1
	Fn6832(m, ci+79393, h, ci+1435)
	a = m.M
	goto c
V:
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	goto e
f:
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ch {
		goto c
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = ch + 1
	goto c
i:
	m.Env.PyErr_Clear(m)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	de = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if de != 0 {
		goto f
	}
	am = 593
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[70])))
	p = Fn6822(m, dg)
	a = m.M
	if p == 0 {
		h = am
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	di = m.G43
	if dh == di {
		goto W
	}
	L = p
	b7 = b + 8
	ap = 0
	b8 = -2147483648
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	N = Fn6824(m, L, b7, b8)
	a = m.M
	Fn6787(m, ap)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b9 {
		goto v
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ca
	if ca != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	if N == 0 {
		h = am
		goto b
	}
	cb = Fn7091(m, l0, N, b+12)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	if cb == 1 {
		goto V
	}
	if cb != 0 {
		h = am
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ce {
		goto f
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cf
	if cf != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto f
a:
	if d == 0 {
		h = c
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		h = c
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		h = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = c
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = g
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto e
g:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		goto Z
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = bW + 1
Z:
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bX {
		goto c
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bY
	if bY != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
j:
	db = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dc = m.G43
	if db == dc {
		goto aa
	}
	J = n
	v = 0
	bI = b + 8
	bJ = -2147483648
ab:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	K = Fn6824(m, J, bI, bJ)
	a = m.M
	if v == bK {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bL {
		goto k
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		goto x
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bO
	if bO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	bP = 585
	if K == 0 {
		c = bP
		d = g
		goto a
	}
	bQ = Fn7091(m, l0, K, b+12)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bR {
		goto y
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bS
	if bS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	if bQ == 1 {
		goto Y
	}
	if bQ != 0 {
		c = bP
		d = g
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bT {
		q = g
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bU
	if bU != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	q = g
	goto g
z:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = I
	m.Env.PyObject_GC_Track(m, W)
	a = m.M
	x = W
	goto d
A:
	bC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bC {
		c = U
		d = V
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bD
	if bD != 0 {
		c = U
		d = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	c = U
	d = V
	goto a
l:
	cX = m.G31
	if i == cX {
		goto B
	}
	cY = m.G30
	if i == cY {
		goto B
	}
	cZ = m.G5
	if i != cZ {
		goto ac
	}
B:
	c0 = m.G31
	bk = base.B2i32(i == c0)
ad:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto C
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if bk != 0 {
		goto ae
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c1 != 0 {
		q = g
		goto g
	}
	bn = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[66])))
	ah = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[70])))
	c3 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, c2, ah, c3)
	a = m.M
	if H == 0 {
		goto af
	}
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		n = H
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bo + 1
	n = H
	goto j
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	cV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cV
	G = Fn6824(m, F, a7, a8)
	a = m.M
	if u == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	bd = 583
	if G == 0 {
		c = bd
		d = t
		goto a
	}
	be = Fn7091(m, l0, G, b+12)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if be == 1 {
		goto ag
	}
	if be != 0 {
		c = bd
		d = t
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = cW
	g = t
	goto l
ah:
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a3 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a3 + 1
ai:
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a4 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a4 + 1
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	F = af
	u = ag
	a7 = b + 4
	a8 = 2
	goto D
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a1 == 0 {
		c = s
		d = f
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if E == 0 {
		c = s
		d = f
		goto a
	}
	cP = m.G63
	a2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if E == a2 {
		w = f
		goto i
	}
	cQ = m.G22
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.G29
	if E == cR {
		c = s
		d = f
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if E == cT {
		c = s
		d = f
		goto a
	}
	cU = Fn6869(m, E, a2)
	a = m.M
	if cU != 0 {
		w = f
		goto i
	}
	c = s
	d = f
	goto a
n:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ad
	if Q == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a0 {
		o = ae
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a0 + 1
	cM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	o = cM
al:
	cN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cO = m.G43
	if cN == cO {
		goto ah
	}
	F = o
	u = 0
	a7 = b + 8
	a8 = -2147483647
	goto D
h:
	s = 582
	D = Fn7112(m, f)
	a = m.M
	if D == 0 {
		c = s
		d = f
		goto a
	}
	aT = Fn7091(m, l0, D, b+12)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	if aT == 1 {
		goto am
	}
	if aT != 0 {
		goto ak
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ad = cL
	t = f
	goto n
p:
	cA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cB = m.G43
	if cA == cB {
		goto an
	}
	aH = b + 8
	r = 0
	C = l
	aI = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	cC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cC
	j = Fn6824(m, C, aH, aI)
	a = m.M
	if r == 0 {
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto I
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	if j != 0 {
		goto ap
	}
	h = 582
	goto b
U:
	if l2 != 0 {
		goto f
	}
	h = 593
	goto b
T:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	if l2 != 0 {
		f = aC
		goto h
	}
	c = 590
	d = aC
	goto a
S:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	if l2 != 0 {
		q = aB
		goto g
	}
	c = 585
	d = aB
	goto a
R:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	if l2 != 0 {
		goto aq
	}
	c = 583
	d = Y
	goto a
Q:
	k = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	if l2 != 0 {
		goto ar
	}
	A = 582
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ax == 0 {
		c = A
		d = k
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if B == 0 {
		c = A
		d = k
		goto a
	}
	cu = m.G63
	ay = *(*int32)(unsafe.Add(a, uint32(cu)))
	if B == ay {
		w = k
		goto i
	}
	cv = m.G22
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.G29
	if B == cw {
		c = A
		d = k
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if B == cy {
		c = A
		d = k
		goto a
	}
	cz = Fn6869(m, B, ay)
	a = m.M
	if cz == 0 {
		c = A
		d = k
		goto a
	}
	w = k
	goto i
P:
	cl = m.G5
	if l2 == cl {
		goto as
	}
	ar = 576
	if l2 == 0 {
		h = ar
		goto b
	}
	cm = m.G1
	cn = m.G10
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+34095)
	a = m.M
	h = ar
	goto b
as:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = as
	at = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[66])))
	X = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[67])))
	cq = *(*int32)(unsafe.Add(a, uint32(X)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cp, X, cq)
	a = m.M
	if z == as {
		goto at
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < au {
		l = z
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = au + 1
	l = z
	goto p
at:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto J
	}
	cr = m.G11
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, av, cs)
	a = m.M
	if ct != 0 {
		goto au
	}
	h = 582
	goto b
J:
	aw = Fn6835(m, X)
	a = m.M
	if aw != 0 {
		l = aw
		goto p
	}
	h = 582
	goto b
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ar:
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < az {
		ad = l2
		t = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = az + 1
	ad = l2
	t = k
	goto n
aq:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aA {
		i = l2
		g = Y
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aA + 1
	i = l2
	g = Y
	goto l
an:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD + 1
av:
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
aw:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto K
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	aH = b + 4
	r = aa
	C = Z
	aI = 2
	goto ao
ap:
	cD = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[68])))
	if ab != cE {
		goto ax
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if aN <= 1073741823 {
		goto ay
	}
	f = j
	goto h
L:
	if 1073741823 < ac {
		f = O
		goto h
	}
	aS = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		f = O
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = O
	goto h
ax:
	aP = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	if aP == 0 {
		goto az
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if aQ != 0 {
		goto aA
	}
az:
	cF = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cF
	cG = m.G1
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, cG+30007, b)
	a = m.M
aB:
	T = j
	U = 582
	V = 0
	goto A
ay:
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	ac = aO
	O = j
	goto L
aC:
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = cK
	O = aR
	goto L
aA:
	aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if aR != 0 {
		goto aC
	}
	goto aB
am:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = f
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aW {
		goto r
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aX
	if aX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto e
aD:
	bB = 583
	if i == 0 {
		c = bB
		d = g
		goto a
	}
	T = i
	U = bB
	V = g
	goto A
ac:
	bj = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bj < 0 {
		goto aD
	}
	bk = bj
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	br = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < br {
		I = ai
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = br + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = c7
aE:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = g
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	c8 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[69])))
	if bu == 0 {
		goto aF
	}
	bv = m.G1
	bw = bu + -1
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[69]))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(bv+937076+bw<<2+2488)))
	m.Env.X_Py_NewReference(m, bx)
	a = m.M
	W = bx
	goto z
af:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto M
	}
	c4 = m.G11
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, bp, c5)
	a = m.M
	if c6 != 0 {
		goto aG
	}
	c = 585
	d = g
	goto a
M:
	bq = Fn6835(m, ah)
	a = m.M
	if bq != 0 {
		n = bq
		goto j
	}
	c = 585
	d = g
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aF:
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[71])))
	by = m.Env.X_PyObject_GC_New(m, da)
	a = m.M
	if by != 0 {
		W = by
		goto z
	}
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		x = y
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		x = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	x = y
	goto d
aa:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bE {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bE + 1
aH:
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bF {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bF + 1
aI:
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	J = aj
	v = ak
	bI = b + 4
	bJ = 1
	goto ab
W:
	an = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b3 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = b3 + 1
aJ:
	b4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = b4 + 1
aK:
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b5 {
		goto O
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b6
	if b6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	L = an
	b7 = b + 4
	ap = ao
	b8 = 1
	goto X
}
func Fn7342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ch, b, aB, ci, aC, ab, ac, aD, ad, aE, cj, ck, aF, L, aG, ae int32
	var cl, N, cm, cn, co, O, aH, aI, P, aJ, af, ag, aK, Q, aL, g int32
	var c, aM, o, cp, ah, v, cq, aN, ai, A, cr, aO, aP, aQ, cs, ct int32
	var cu, R, aR, aS, aT, aU, aj, aV, cv, B, h, i, cw, aW, cx, aX int32
	var cy, cz, e, aY, aZ, a0, a1, cA, cB, cC, cD, w, a2, a3, a4, S int32
	var a5, a6, a7, a8, a9, ba, T, cE, cF, cG, ak, bb, cH, p, cI, bc int32
	var cJ, bd, cK, cL, C, be, bf, bg, bh, bi, al, bj, bk, am, bl, bm int32
	var an, bn, bo, cM, bp, cN, bq, cO, cP, q, ao, cQ, cR, r, cS, br int32
	var cT, bs, cU, cV, D, bt, bu, bv, bw, bx, by, cW, bz, cX, bA, cY int32
	var cZ, H, ap, x, y, z, U, bB, bC, aq, bD, bE, ar, bF, bG, as int32
	var bH, bI, bJ, bK, I, c0, c1, c2, at, c3, bL, c4, bM, c5, c6, d int32
	var bN, au, av, c7, bO, bP, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, V, dj, aw, W, bQ, f, bR, dk, dl, dm, bS, E, bT, bU, ax int32
	var dn, do, F, bV, bW, ay, bX, bY, az, aA, s, t, u, J, X, bZ int32
	var b0, b1, b2, b3, j, k, l, G, Y, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, n, Z, cd, ce, aa, cf, cg, K int32
	var dp int64
	_, _, _ = co, cr, cu
	ch = m.G0
	b = ch - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aB = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	dp = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dp
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto h
	}
	if ab == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 18031
	cr = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto V
	}
	aO = A + 6181
W:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 1 {
		goto X
	}
	aP = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	if l2 < 1 {
		goto Z
	}
	aQ = A + 30144
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, A+122397, b)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	aT = m.G1
	Fn7208(m, aT+17942, 166, aT+2326)
	a = m.M
	K = 0
e:
	m.G0 = b + 96
	return K
w:
	cw = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[74])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aX == 0 {
		goto ab
	}
	cy = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	e = cy
ac:
	if e == 0 {
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+52))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+56))
	if a0 == 0 {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if a1 == 0 {
		goto y
	}
	cA = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	w = cA
z:
	if w == 0 {
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+92))
	S = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = B
	if S == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	if h == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if i != 0 {
		goto ad
	}
	n = w
a:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Z == 0 {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cd {
		goto l
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ce
	if ce != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aa == 0 {
		K = n
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cf {
		K = n
		goto e
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cg
	if cg != 0 {
		K = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	K = n
	goto e
ae:
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aU + 1
af:
	aj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aV {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aV + 1
ag:
	cv = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	B = v
	h = aj
	i = cv
	goto w
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(o)+92))
	ah = cp
ah:
	v = *(*int32)(unsafe.Add(a, uint32(ah)))
	if v == 0 {
		goto ai
	}
	cq = m.G5
	if v != cq {
		goto ae
	}
ai:
	aN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if aN != 0 {
		ah = aN
		goto ah
	}
	ai = 0
	B = ai
	h = ai
	i = ai
	goto w
t:
	switch l2 + -1 {
	case 0:
		af = 0
		goto B
	case 1:
		goto aj
	default:
		goto U
	}
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
u:
	cj = m.G1
	ck = Fn7328(m, l3, l1+l2<<2, b+72, b+56, l2, ab, cj+18031)
	a = m.M
	if ck < 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF != 0 {
		ae = aF
		goto ak
	}
	L = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aG + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	ae = L
ak:
	if l2 != 0 {
		g = ae
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cl != 0 {
		g = ae
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 18031
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 122975
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, N+122397, b+32)
	a = m.M
	goto h
v:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aE {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aE + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	goto u
T:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aD {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	goto v
B:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aK {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aK + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	if af != 0 {
		g = af
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aL {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aL + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	g = Q
	goto f
aj:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aJ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	af = P
	goto B
V:
	aO = A + 7131
	goto W
X:
	aP = 1
	goto Y
Z:
	aQ = A + 122975
	goto aa
ab:
	cz = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	e = cz
	goto ac
x:
	Fn7185(m, e)
	a = m.M
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	cE = m.G54
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = Fn7337(m, o, cF)
	a = m.M
	if cG != 0 {
		goto ar
	}
	Fn7338(m, o, h, B, i)
	a = m.M
	az = 0
	aA = 178
C:
	s = az
	t = 0
	u = aA
g:
	J = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X == J {
		j = s
		k = J
		l = t
		G = u
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bZ {
		j = s
		k = J
		l = t
		G = u
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b0
	if b0 != 0 {
		j = s
		k = J
		l = t
		G = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	j = s
	k = J
	l = t
	G = u
b:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Y == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b4 {
		goto m
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b5
	if b5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b6 {
		goto n
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b7
	if b7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b8 {
		goto o
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b9
	if b9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if k == 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	cc = m.G1
	Fn7208(m, cc+17942, G, cc+2326)
	a = m.M
	n = 0
	goto a
y:
	if aZ == 0 {
		goto as
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if cB != 0 {
		cC = Fn7216(m, e, c)
		a = m.M
		w = cC
		goto z
	}
as:
	cD = Fn7217(m, e, c)
	a = m.M
	w = cD
	goto z
ad:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(a9 <= 1073741823) {
		n = w
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		n = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = w
	goto a
D:
	b3 = 0
	j = b3
	k = b3
	l = b1
	G = b2
	goto b
ar:
	ak = m.G1
	Fn7208(m, ak+17942, 178, ak+2326)
	a = m.M
	Fn7318(m, o, b+88, b+92, b+84)
	a = m.M
	bb = 180
	cH = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[75])))
	p = Fn7198(m, cH)
	a = m.M
	if p == 0 {
		ap = bb
		goto q
	}
	cI = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[76])))
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if bd == 0 {
		goto at
	}
	cK = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, p, bc)
	a = m.M
	C = cK
au:
	if C != 0 {
		goto av
	}
	x = 0
	y = p
	z = bb
r:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn7338(m, o, h, B, i)
	a = m.M
	if U == 0 {
		s = x
		t = y
		u = z
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bB {
		s = x
		t = y
		u = z
		goto g
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bC
	if bC != 0 {
		s = x
		t = y
		u = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	s = x
	t = y
	u = z
	goto g
aw:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn7185(m, c0)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn7185(m, c1)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn7185(m, c2)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	Fn7338(m, o, h, B, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	c3 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[77])))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if bM == at {
		goto ax
	}
	c5 = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, c, bL)
	a = m.M
	d = c5
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	bN = 186
	au = 0
	if d == au {
		b1 = au
		b2 = bN
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c7 = m.G17
	if av != c7 {
		goto az
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if bO <= 1073741823 {
		goto aA
	}
	f = d
s:
	bR = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	dm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	E = Fn7343(m, b+72, dm+47, bS<<25>>31+int32(uint32(bS)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	if E != 0 {
		goto aB
	}
	j = 0
	k = f
	l = au
	G = bN
	goto b
c:
	Fn7338(m, o, h, B, i)
	a = m.M
	n = I
	goto a
E:
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	I = bJ
	goto c
aC:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bD {
		goto F
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bE
	if bE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
F:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bF = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bF {
		goto G
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bG
	if bG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
G:
	as = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bH {
		I = H
		goto c
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bI
	if bI != 0 {
		I = H
		goto c
	}
	bJ = H
	bK = as
	goto E
q:
	x = 0
	y = T
	z = ap
	goto r
at:
	cL = m.Env.PyObject_GetAttr(m, p, bc)
	a = m.M
	C = cL
	goto au
av:
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	if g == C {
		goto aD
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bi + 1
aE:
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
J:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
K:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bn {
		I = g
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bo
	if bo == 0 {
		bJ = g
		bK = an
		goto E
	}
	I = g
	goto c
aD:
	cM = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[80])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bq == 0 {
		goto aF
	}
	cO = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	q = cO
aG:
	ao = 182
	if q == 0 {
		ap = ao
		goto q
	}
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[75])))
	r = Fn7198(m, cR)
	a = m.M
	if r == 0 {
		x = q
		y = T
		z = ao
		goto r
	}
	cS = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[76])))
	cT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if bs == 0 {
		goto aH
	}
	cU = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, r, br)
	a = m.M
	D = cU
aI:
	if D != 0 {
		goto aJ
	}
	x = q
	y = r
	z = ao
	goto r
aF:
	cP = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	q = cP
	goto aG
aH:
	cV = m.Env.PyObject_GetAttr(m, r, br)
	a = m.M
	D = cV
	goto aI
aJ:
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto L
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto M
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	bx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	if q == D {
		goto aw
	}
	cW = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[80])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bA == 0 {
		goto aK
	}
	cY = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, c, bz)
	a = m.M
	H = cY
aL:
	if H != 0 {
		goto aC
	}
	ap = 183
	goto q
aK:
	cZ = m.Env.PyObject_GetAttr(m, c, bz)
	a = m.M
	H = cZ
	goto aL
ax:
	c6 = m.Env.PyObject_GetAttr(m, c, bL)
	a = m.M
	d = c6
	goto ay
O:
	if 1073741823 < aw {
		f = W
		goto s
	}
	bQ = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		f = W
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = W
	goto s
az:
	c8 = m.G36
	if av != c8 {
		goto aM
	}
	c9 = m.G36
	da = *(*int32)(unsafe.Add(a, uint32(c9)+44))
	db = m.T0[da].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	V = db
P:
	if V != 0 {
		goto aN
	}
	az = 0
	aA = 186
	goto C
aA:
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	aw = bP
	W = d
	goto O
aM:
	dc = m.G35
	if av == dc {
		dd = m.G35
		de = *(*int32)(unsafe.Add(a, uint32(dd)+44))
		df = m.T0[de].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		V = df
		goto P
	}
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[81])))
	di = m.Env.PyObject_Format(m, d, dh)
	a = m.M
	V = di
	goto P
aN:
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = dj
	W = V
	goto O
aB:
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	dn = m.G48
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	F = Fn7199(m, do, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bV {
		goto R
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bW
	if bW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if F == 0 {
		b1 = ax
		b2 = 185
		goto D
	}
	ay = 0
	Fn7242(m, F, ay, ay)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bX {
		goto S
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bY
	if bY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	az = ay
	aA = 185
	goto C
}
func Fn8793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var cC, l, cD, aF, aG, aH, aI, cE, aJ, cF, aK, cG, cH, s, cI, cJ int32
	var aL, aM, aN, aO, cK, cL, cM, cN, aP, cO, aQ, cP, cQ, aR, aS, cR int32
	var aT, cS, aU, cT, cU, ai, aV, aW, b, cV, aX, cW, aY, cX, cY, t int32
	var aZ, cZ, c0, a0, a1, a2, c1, c2, c3, c4, aj, c5, a3, a4, c6, ak int32
	var c7, L, al, a5, c8, c9, N, a6, a7, da, db, a8, a9, ba, dc, dd int32
	var am, bb, bc, i, de, bd, df, be, dg, dh, u, bf, di, dj, bg, bh int32
	var bi, bj, dk, dl, dm, dn, bk, do, bl, dp, dq, bm, bn, dr, bo, ds int32
	var bp, dt, du, z, bq, br, j, dv, bs, dw, bt, dx, dy, v, bu, dz int32
	var dA, bv, bw, bx, dB, dC, dD, dE, an, dF, by, bz, dG, ao, dH, O int32
	var ap, bA, dI, dJ, P, bB, bC, dK, dL, bD, bE, bF, dM, dN, A, bG int32
	var bH, o, bI, dO, aq, dP, B, bJ, bK, dQ, dR, dS, bL, p, dT, dU int32
	var ar, as, bM, bN, bO, bP, bQ, bR, C, x, bS, n, bT, bU, bV, bW int32
	var bX, dV, dW, bY, bZ, b0, Q, dX, b1, b2, dY, R, at, S, T, b3 int32
	var U, k, D, q, r, dZ, d0, b4, d1, au, b5, av, b6, aw, b7, ax int32
	var b8, b9, d2, d3, d4, ca, cb, cc, cd, ce, cf, y, V, cg, ch, ci int32
	var cj, d5, d6, d7, W, ck, cl, w, E, F, G, H, I, J, cm, cn int32
	var ay, az, aA, aB, aC, aD, aE, X, Y, Z, aa, ab, ac, ad, co, cp int32
	var c, d, e, f, g, h, cq, ae, af, ag, ah, K, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB int32
	_ = d7
	cC = m.G0
	l = cC - 16
	m.G0 = l
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aF {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aF + 1
I:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < aG {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aG + 1
J:
	aH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < aH {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = aH + 1
K:
	aI = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < aI {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = aI + 1
L:
	cE = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[82])))
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if aK == 0 {
		goto M
	}
	cG = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, l1, aJ)
	a = m.M
	s = cG
N:
	if s != 0 {
		goto O
	}
	c = l2
	d = l3
	e = l4
	f = l5
	g = 0
	h = 255
a:
	cq = m.G1
	Fn8628(m, cq+4364, h, cq+726)
	a = m.M
	ae = c
	af = d
	ag = e
	ah = f
	K = g
	cr = 0
P:
	if K == 0 {
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cs {
		goto f
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ct
	if ct != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
f:
	cu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cu {
		goto n
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv
	if cv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	cw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cw {
		goto o
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cx
	if cx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	cy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cy {
		goto p
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cz
	if cz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cA {
		goto q
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cB
	if cB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
q:
	m.G0 = l + 16
	return cr
M:
	cH = m.Env.PyObject_GetAttr(m, l1, aJ)
	a = m.M
	s = cH
	goto N
O:
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[83])))
	aL = m.Env.PySequence_Contains(m, s, cJ)
	a = m.M
	if 0 <= aL {
		goto Q
	}
	w = s
	E = l2
	F = l3
	G = l4
	H = l5
	I = 255
	J = 0
b:
	cm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cm {
		goto r
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cn
	if cn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	ay = E
	az = F
	aA = G
	aB = H
	aC = 0
	aD = I
	aE = J
R:
	if aE == 0 {
		c = ay
		d = az
		e = aA
		f = aB
		g = aC
		h = aD
		goto a
	}
	X = ay
	Y = az
	Z = aA
	aa = aB
	ab = aC
	ac = aD
	ad = aE
S:
	co = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < co {
		c = X
		d = Y
		e = Z
		f = aa
		g = ab
		h = ac
		goto a
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cp
	if cp != 0 {
		c = X
		d = Y
		e = Z
		f = aa
		g = ab
		h = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	c = X
	d = Y
	e = Z
	f = aa
	g = ab
	h = ac
	goto a
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if aL != 1 {
		b = l2
		goto g
	}
	aO = 0
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[83])))
	cM = m.Env.PyObject_HasAttrWithError(m, l1, cL)
	a = m.M
	switch cM + 1 {
	case 0:
		c = l2
		d = l3
		e = l4
		f = l5
		g = aO
		h = 256
		goto a
	case 1:
		goto T
	default:
	}
	cR = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[83])))
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if aU == 0 {
		goto U
	}
	cT = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l1, aT)
	a = m.M
	ai = cT
V:
	if ai != 0 {
		goto W
	}
	c = l2
	d = l3
	e = l4
	f = l5
	g = aO
	h = 259
	goto a
g:
	cV = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[82])))
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if aY == 0 {
		goto X
	}
	cX = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, l1, aX)
	a = m.M
	t = cX
Y:
	if t != 0 {
		goto Z
	}
	c = b
	d = l3
	e = l4
	f = l5
	g = 0
	h = 260
	goto a
T:
	cN = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[83])))
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cO)+76))
	if aQ == 0 {
		goto aa
	}
	cP = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, l1, aP, l2)
	a = m.M
	aR = cP
ab:
	aS = 0
	if aS <= aR {
		b = l2
		goto g
	}
	c = l2
	d = l3
	e = l4
	f = l5
	g = aS
	h = 257
	goto a
aa:
	cQ = m.Env.PyObject_SetAttr(m, l1, aP, l2)
	a = m.M
	aR = cQ
	goto ab
U:
	cU = m.Env.PyObject_GetAttr(m, l1, aT)
	a = m.M
	ai = cU
	goto V
W:
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aV {
		goto t
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aW
	if aW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
t:
	b = ai
	goto g
X:
	cY = m.Env.PyObject_GetAttr(m, l1, aX)
	a = m.M
	t = cY
	goto Y
Z:
	aZ = 0
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[84])))
	a0 = m.Env.PySequence_Contains(m, t, c0)
	a = m.M
	if !(aZ <= a0) {
		w = t
		E = b
		F = l3
		G = l4
		H = l5
		I = 260
		J = aZ
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2
	if a2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if a0 != 1 {
		i = l4
		goto h
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[84])))
	c3 = m.Env.PyObject_GetOptionalAttr(m, l1, c2, l+8)
	a = m.M
	if c3 != 0 {
		goto ac
	}
	c4 = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aj {
		a4 = aj
		goto ad
	}
	c5 = m.G5
	a3 = aj + 1
	*(*int32)(unsafe.Add(a, uint32(c5))) = a3
	a4 = a3
ad:
	c6 = m.G5
	L = c6
	al = a4
ae:
	if 1073741823 < al {
		goto v
	}
	a5 = al + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a5
	if a5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	c8 = m.G5
	c9 = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[84])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if L != c8 {
		goto af
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+76))
	if a7 == 0 {
		goto ag
	}
	da = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, l1, N, l4)
	a = m.M
	a8 = da
ah:
	a9 = 0
	if a9 <= a8 {
		i = l4
		goto h
	}
	c = b
	d = l3
	e = l4
	f = l5
	g = a9
	h = 262
	goto a
h:
	de = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[82])))
	df = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if be == 0 {
		goto ai
	}
	dg = m.T0[be].(func(*base.Module, int32, int32) int32)(m, l1, bd)
	a = m.M
	u = dg
aj:
	if u != 0 {
		goto ak
	}
	c = b
	d = l3
	e = i
	f = l5
	g = 0
	h = 265
	goto a
ac:
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ak == 0 {
		c = b
		d = l3
		e = l4
		f = l5
		g = 0
		h = 261
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	L = ak
	al = c7
	goto ae
af:
	ba = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ba == 0 {
		goto al
	}
	dc = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, l1, N)
	a = m.M
	am = dc
am:
	if am != 0 {
		goto an
	}
	c = b
	d = l3
	e = l4
	f = l5
	g = 0
	h = 264
	goto a
ag:
	db = m.Env.PyObject_SetAttr(m, l1, N, l4)
	a = m.M
	a8 = db
	goto ah
al:
	dd = m.Env.PyObject_GetAttr(m, l1, N)
	a = m.M
	am = dd
	goto am
an:
	bb = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < bb {
		goto w
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = bc
	if bc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
w:
	i = am
	goto h
ai:
	dh = m.Env.PyObject_GetAttr(m, l1, bd)
	a = m.M
	u = dh
	goto aj
ak:
	bf = 0
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[85])))
	bg = m.Env.PySequence_Contains(m, u, dj)
	a = m.M
	if !(bf <= bg) {
		w = u
		E = b
		F = l3
		G = i
		H = l5
		I = 265
		J = bf
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto x
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bi
	if bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	if bg == 1 {
		goto ao
	}
	j = l3
c:
	dv = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[82])))
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if bt == 0 {
		goto ap
	}
	dx = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, l1, bs)
	a = m.M
	v = dx
aq:
	if v != 0 {
		goto ar
	}
	c = b
	d = j
	e = i
	f = l5
	g = 0
	h = 270
	goto a
ao:
	bj = 0
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[85])))
	dm = m.Env.PyObject_HasAttrWithError(m, l1, dl)
	a = m.M
	switch dm + 1 {
	case 0:
		c = b
		d = l3
		e = i
		f = l5
		g = bj
		h = 266
		goto a
	case 1:
		goto as
	default:
	}
	dr = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[85])))
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bp == 0 {
		goto at
	}
	dt = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, l1, bo)
	a = m.M
	z = dt
au:
	if z != 0 {
		goto av
	}
	c = b
	d = l3
	e = i
	f = l5
	g = bj
	h = 269
	goto a
as:
	dn = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[85])))
	do = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(do)+76))
	if bl == 0 {
		goto aw
	}
	dp = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, l1, bk, l3)
	a = m.M
	bm = dp
ax:
	bn = 0
	if bm < bn {
		goto ay
	}
	j = l3
	goto c
aw:
	dq = m.Env.PyObject_SetAttr(m, l1, bk, l3)
	a = m.M
	bm = dq
	goto ax
ay:
	c = b
	d = l3
	e = i
	f = l5
	g = bn
	h = 267
	goto a
at:
	du = m.Env.PyObject_GetAttr(m, l1, bo)
	a = m.M
	z = du
	goto au
av:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < bq {
		j = z
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = br
	if br != 0 {
		j = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	j = z
	goto c
ap:
	dy = m.Env.PyObject_GetAttr(m, l1, bs)
	a = m.M
	v = dy
	goto aq
ar:
	bu = 0
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[86])))
	bv = m.Env.PySequence_Contains(m, v, dA)
	a = m.M
	if !(bu <= bv) {
		w = v
		E = b
		F = j
		G = i
		H = l5
		I = 270
		J = bu
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto y
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if bv == 1 {
		goto az
	}
	o = l5
d:
	bI = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[87])))
	aq = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[88])))
	dP = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aq, dP)
	a = m.M
	if B == 0 {
		goto aA
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		p = B
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ + 1
	p = B
z:
	dT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dU = m.G43
	if dT == dU {
		goto aB
	}
	bQ = l + 12
	bR = -2147483647
	C = p
	x = 0
aC:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = x
	bS = 0
	n = Fn8626(m, C, bQ, bR, bS)
	a = m.M
	if x == bS {
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bT {
		goto i
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bU
	if bU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bV {
		goto A
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bW
	if bW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	if n == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dV = m.G20
	if bX == dV {
		goto aD
	}
	dW = m.G21
	if bX != dW {
		goto aE
	}
aD:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if bY <= 1073741823 {
		goto aF
	}
	U = 0
	k = n
	D = 0
k:
	q = U
	r = 0
l:
	if D != 0 {
		goto aG
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d0 = m.G20
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if dZ != d0 {
		goto aH
	}
	if b4 <= q {
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	au = *(*int32)(unsafe.Add(a, uint32(d1+q<<2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if b5 < 1073741824 {
		aw = au
		b7 = b5
		goto B
	}
	ax = au
C:
	y = ax
	V = q + 1
aI:
	if r == 0 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		goto m
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ch
	if ch != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	ci = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	if ci != 0 {
		goto aJ
	}
	cj = m.G1
	*(*int32)(unsafe.Add(a, uint32(l))) = cj + 4414
	d5 = m.G15
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, cj+76502, l)
	a = m.M
D:
	ay = b
	az = j
	aA = i
	aB = o
	aC = y
	aD = 276
	aE = k
	goto R
az:
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[86])))
	dD = m.Env.PyObject_GetOptionalAttr(m, l1, dC, l+8)
	a = m.M
	if dD != 0 {
		goto aK
	}
	dE = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < an {
		bz = an
		goto aL
	}
	dF = m.G5
	by = an + 1
	*(*int32)(unsafe.Add(a, uint32(dF))) = by
	bz = by
aL:
	dG = m.G5
	O = dG
	ap = bz
aM:
	if 1073741823 < ap {
		goto E
	}
	bA = ap + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
E:
	dI = m.G5
	dJ = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[86])))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if O != dI {
		goto aN
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if bC == 0 {
		goto aO
	}
	dK = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, l1, P, l5)
	a = m.M
	bD = dK
aP:
	bE = 0
	if bD < bE {
		goto aQ
	}
	o = l5
	goto d
aK:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ao == 0 {
		c = b
		d = j
		e = i
		f = l5
		g = 0
		h = 271
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ao)))
	O = ao
	ap = dH
	goto aM
aN:
	bF = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if bF == 0 {
		goto aR
	}
	dM = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, l1, P)
	a = m.M
	A = dM
aS:
	if A != 0 {
		goto aT
	}
	c = b
	d = j
	e = i
	f = l5
	g = 0
	h = 274
	goto a
aO:
	dL = m.Env.PyObject_SetAttr(m, l1, P, l5)
	a = m.M
	bD = dL
	goto aP
aQ:
	c = b
	d = j
	e = i
	f = l5
	g = bE
	h = 272
	goto a
aR:
	dN = m.Env.PyObject_GetAttr(m, l1, P)
	a = m.M
	A = dN
	goto aS
aT:
	bG = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < bG {
		o = A
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = bH
	if bH != 0 {
		o = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	o = A
	goto d
j:
	c = b
	d = j
	e = i
	f = o
	g = 0
	h = 275
	goto a
aA:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aU
	}
	dQ = m.G11
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bK, dR)
	a = m.M
	if dS == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	bL = Fn8635(m, aq)
	a = m.M
	if bL == 0 {
		goto j
	}
	p = bL
	goto z
aB:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	as = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bM {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bM + 1
aV:
	bN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bN {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bN + 1
aW:
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto F
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	bQ = l + 8
	bR = 2
	C = ar
	x = as
	goto aC
G:
	if 1073741823 < at {
		U = R
		k = S
		D = T
		goto k
	}
	b3 = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b3
	if b3 != 0 {
		U = R
		k = S
		D = T
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	U = R
	k = S
	D = T
	goto k
aE:
	Q = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if Q != 0 {
		goto aX
	}
	b2 = 0
aY:
	w = n
	E = b
	F = j
	G = i
	H = o
	I = 275
	J = b2
	goto b
aF:
	bZ = bY + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	b0 = 0
	R = b0
	at = bZ
	S = n
	T = b0
	goto G
aZ:
	dY = *(*int32)(unsafe.Add(a, uint32(n)))
	R = -1
	at = dY
	S = Q
	T = b1
	goto G
aX:
	dX = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(dX)+112))
	if b1 != 0 {
		goto aZ
	}
	b2 = Q
	goto aY
e:
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto H
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cb
	if cb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	cc = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < cd {
		cf = cc
		goto a0
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = cd + 1
	cf = ce
a0:
	ae = b
	af = j
	ag = i
	ah = o
	K = r
	cr = cf
	goto P
aG:
	b8 = m.T0[D].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if b8 != 0 {
		y = b8
		V = q
		goto aI
	}
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto e
	}
	d2 = m.G22
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = Fn8650(m, b9, d3)
	a = m.M
	if d4 != 0 {
		goto a1
	}
	X = b
	Y = j
	Z = i
	aa = o
	ab = r
	ac = 275
	ad = k
	goto S
B:
	*(*int32)(unsafe.Add(a, uint32(aw))) = b7 + 1
	ax = aw
	goto C
aH:
	if b4 <= q {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(k+16+q<<2)))
	b6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b6 {
		ax = av
		goto C
	}
	aw = av
	b7 = b6
	goto B
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
a2:
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		q = V
		r = y
		goto l
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cl
	if cl != 0 {
		q = V
		r = y
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	q = V
	r = y
	goto l
aJ:
	W = Fn8793(m, ci, y, b, j, i, o)
	a = m.M
	if W != 0 {
		goto a2
	}
	goto D
	goto D
}
func Fn9284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, b, ac, bZ, A, ad, N, ae, O, af, P, b0, b1, Q, ag, R int32
	var ah, B, b2, b3, b4, S, b5, b6, ai, T, U, aj, b7, ak, al, V int32
	var s, t, b8, b9, ca, cb, am, an, c, d, cc, W, cd, u, ao, ap int32
	var ce, cf, cg, aq, h, ch, ar, ci, as, cj, ck, n, C, at, au, av int32
	var aw, X, cl, cm, ax, cn, co, v, Y, ay, az, aA, cp, aB, cq, aC int32
	var cr, cs, aD, aE, aF, ct, cu, o, aG, aH, cv, aI, cw, aJ, cx, cy int32
	var aK, aL, aM, aN, aO, cz, cA, p, aP, aQ, cB, aR, cC, aS, cD, cE int32
	var aT, aU, aV, cF, aW, cG, aX, cH, cI, j, cJ, aY, cK, aZ, cL, cM int32
	var a0, a1, a2, a3, a4, cN, cO, D, a5, a6, a7, a8, a9, cP, cQ, E int32
	var ba, bb, bc, bd, cR, be, cS, bf, cT, cU, f, cV, cW, cX, cY, bg int32
	var bh, bi, bj, bk, bl, bm, cZ, bn, bo, c0, c1, i, Z, c2, bp, c3 int32
	var bq, c4, c5, g, F, br, bs, bt, c6, c7, q, bu, aa, bv, bw, bx int32
	var c8, by, c9, bz, da, db, bA, bB, bC, dc, bD, bE, dd, de, df, dg int32
	var bF, bG, bH, bI, bJ, bK, k, l, bL, bM, G, H, e, bN, ab, bO int32
	var w, x, bP, bQ, r, I, bR, bS, y, J, dh, di, dj, K, bT, bU int32
	var L, bV, bW, bX, z int32
	var dk int64
	_, _ = b4, dj
	bY = m.G0
	b = bY - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ac = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	dk = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dk
	if l3 == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto d
	}
	if A == 0 {
		goto m
	}
	ad = l1 + l2<<2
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
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 30144
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, B+122397, b)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	bX = m.G1
	Fn8947(m, bX+101230, 210, bX+918)
	a = m.M
	z = 0
f:
	m.G0 = b + 80
	return z
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bT {
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bU
	if bU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 30144
	dh = m.G10
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, J+122397, b+32)
	a = m.M
	goto d
K:
	y = s + 2
	goto b
L:
	y = s + 3
	goto b
g:
	an = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cc = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[91])))
	W = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[92])))
	cd = *(*int32)(unsafe.Add(a, uint32(W)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cc, W, cd)
	a = m.M
	if u == 0 {
		goto M
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		h = u
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ao + 1
	h = u
o:
	ch = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[93])))
	ci = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if as == 0 {
		goto N
	}
	cj = m.T0[as].(func(*base.Module, int32, int32) int32)(m, h, ar)
	a = m.M
	n = cj
O:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if n == 0 {
		goto P
	}
	if 1073741823 < C {
		goto p
	}
	at = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	au = m.Env.PyObject_IsInstance(m, c, n)
	a = m.M
	if au != -1 {
		goto Q
	}
	k = 211
	l = n
c:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		e = k
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		e = k
		goto a
	}
	G = k
	H = l
j:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	e = G
a:
	bN = m.G1
	Fn8947(m, bN+101230, e, bN+918)
	a = m.M
	ab = 0
	bO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bO == ab {
		r = ab
		goto k
	}
	w = ab
	x = bO
q:
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bP {
		r = w
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ
	if bQ != 0 {
		r = w
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = w
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		z = r
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bR {
		z = r
		goto f
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bS
	if bS != 0 {
		z = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	z = r
	goto f
r:
	ai = (2 - l2) & 3
	if ai == 0 {
		V = l2
		goto R
	}
	T = l2
	U = b + 72 + l2<<2
	aj = ai
S:
	b7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if b7 == 0 {
		y = T
		goto b
	}
	ak = T + 1
	al = aj + -1
	if al != 0 {
		T = ak
		U = U + 4
		aj = al
		goto S
	}
	V = ak
R:
	if uint32(l2+1) < 3 {
		goto g
	}
	s = V
	t = b + 72 + V<<2
T:
	b8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if b8 == 0 {
		y = s
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if b9 != 0 {
		goto U
	}
	y = s + 1
	goto b
H:
	S = 0
	b5 = m.G1
	b6 = Fn9245(m, l3, ad, b+56, S, b+72, l2, A, b5+102489, S)
	a = m.M
	if b6 < S {
		goto d
	}
	goto r
m:
	if l2 != 2 {
		goto J
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto g
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = 0
	b0 = m.G1
	b1 = Fn9245(m, l3, ad, b+56, P, b+72, l2, A, b0+102489, P)
	a = m.M
	if b1 < P {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
I:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto n
U:
	ca = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if ca == 0 {
		goto K
	}
	cb = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cb == 0 {
		goto L
	}
	am = s + 4
	if am != 2 {
		s = am
		t = t + 16
		goto T
	}
	goto g
M:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto s
	}
	ce = m.G11
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, ap, cf)
	a = m.M
	if cg != 0 {
		goto Z
	}
	e = 211
	goto a
s:
	aq = Fn8967(m, W)
	a = m.M
	if aq != 0 {
		h = aq
		goto o
	}
	e = 211
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
N:
	ck = m.Env.PyObject_GetAttr(m, h, ar)
	a = m.M
	n = ck
	goto O
t:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto u
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bj == 0 {
		goto aa
	}
	cZ = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[94])))
	bo = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if bo == 0 {
		goto ab
	}
	c0 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, d, bn)
	a = m.M
	i = c0
ac:
	Z = 220
	if i == 0 {
		e = Z
		goto a
	}
	c2 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[95])))
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bq == 0 {
		goto ad
	}
	c4 = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, i, bp)
	a = m.M
	g = c4
ae:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if g == 0 {
		goto af
	}
	if 1073741823 < F {
		goto v
	}
	br = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bs + 1
ag:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	q = m.Env.PyObject_VectorcallMethod(m, c7, b+56, int32(-2147483647), bt)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto l
	}
	aa = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		bw = aa
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto l
	}
	bw = bv
ah:
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if q == 0 {
		e = Z
		goto a
	}
	c8 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[97])))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if bz == 0 {
		goto ai
	}
	da = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, d, by, q)
	a = m.M
	bA = da
aj:
	if 0 <= bA {
		goto ak
	}
	k = 220
	l = q
	goto c
P:
	if C <= 1073741823 {
		goto al
	}
	e = 211
	goto a
Q:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if au != 0 {
		goto am
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cm
	ax = 212
	cn = m.G10
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	v = Fn8957(m, co, b+60, -2147483647, X)
	a = m.M
	if v == X {
		e = ax
		goto a
	}
	Y = 0
	Fn8996(m, v, Y, Y, Y)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		e = ax
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	aA = 212
	if az == 0 {
		G = aA
		H = v
		goto j
	}
	e = aA
	goto a
am:
	cp = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[94])))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cq)+76))
	if aC == 0 {
		goto an
	}
	cr = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, d, aB, c)
	a = m.M
	aD = cr
ao:
	if 0 <= aD {
		goto ap
	}
	e = 213
	goto a
an:
	cs = m.Env.PyObject_SetAttr(m, d, aB, c)
	a = m.M
	aD = cs
	goto ao
ap:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
aq:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	o = m.Env.PyObject_VectorcallMethod(m, cu, b+56, int32(-2147483647), aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if o == 0 {
		e = 214
		goto a
	}
	cv = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[100])))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cw)+76))
	if aJ == 0 {
		goto ar
	}
	cx = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, d, aI, o)
	a = m.M
	aK = cx
as:
	if 0 <= aK {
		goto at
	}
	k = 214
	l = o
	goto c
ar:
	cy = m.Env.PyObject_SetAttr(m, d, aI, o)
	a = m.M
	aK = cy
	goto as
at:
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
au:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	p = m.Env.PyObject_VectorcallMethod(m, cA, b+56, int32(-2147483647), aO)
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
	if p == 0 {
		e = 215
		goto a
	}
	cB = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[102])))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cC)+76))
	if aS == 0 {
		goto av
	}
	cD = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, d, aR, p)
	a = m.M
	aT = cD
aw:
	if 0 <= aT {
		goto ax
	}
	k = 215
	l = p
	goto c
av:
	cE = m.Env.PyObject_SetAttr(m, d, aR, p)
	a = m.M
	aT = cE
	goto aw
ax:
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto A
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	cF = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[103])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if aX == 0 {
		goto ay
	}
	cH = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	j = cH
az:
	if j != 0 {
		goto aA
	}
	e = 216
	goto a
ay:
	cI = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	j = cI
	goto az
aA:
	cJ = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[104])))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cK)+76))
	if aZ == 0 {
		goto aB
	}
	cL = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, d, aY, j)
	a = m.M
	a0 = cL
aC:
	if 0 <= a0 {
		goto aD
	}
	k = 216
	l = j
	goto c
aB:
	cM = m.Env.PyObject_SetAttr(m, d, aY, j)
	a = m.M
	a0 = cM
	goto aC
aD:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
aE:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	D = m.Env.PyObject_VectorcallMethod(m, cO, b+56, int32(-2147483647), a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if D == 0 {
		e = 217
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	E = m.Env.PyObject_VectorcallMethod(m, cQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto E
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if E == 0 {
		e = 218
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	cR = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[104])))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if bf == 0 {
		goto aG
	}
	cT = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, d, be)
	a = m.M
	f = cT
aH:
	if f != 0 {
		goto aI
	}
	e = 219
	goto a
aG:
	cU = m.Env.PyObject_GetAttr(m, d, be)
	a = m.M
	f = cU
	goto aH
aI:
	cV = m.G31
	if f == cV {
		goto G
	}
	cW = m.G30
	if f == cW {
		goto G
	}
	cX = m.G5
	if f != cX {
		goto aJ
	}
G:
	cY = m.G31
	bj = base.B2i32(f == cY)
	goto t
aJ:
	bg = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bg {
		bj = bg
		goto t
	}
	k = 219
	l = f
	goto c
al:
	bh = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bh
	bi = 211
	if bh == 0 {
		G = bi
		H = h
		goto j
	}
	e = bi
	goto a
h:
	bI = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
		w = bI
		x = d
		goto q
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ + 1
	w = bK
	x = d
	goto q
af:
	if 1073741823 < F {
		e = Z
		goto a
	}
	bG = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	bH = 220
	if bG != 0 {
		e = bH
		goto a
	}
	G = bH
	H = i
	goto j
aa:
	dc = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[97])))
	bE = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if bE == 0 {
		goto aK
	}
	dd = m.G5
	de = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, d, bD, dd)
	a = m.M
	bF = de
aL:
	if 0 <= bF {
		goto h
	}
	e = 222
	goto a
ab:
	c1 = m.Env.PyObject_GetAttr(m, d, bn)
	a = m.M
	i = c1
	goto ac
ad:
	c5 = m.Env.PyObject_GetAttr(m, i, bp)
	a = m.M
	g = c5
	goto ae
ai:
	db = m.Env.PyObject_SetAttr(m, d, by, q)
	a = m.M
	bA = db
	goto aj
ak:
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto h
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto h
aK:
	df = m.G5
	dg = m.Env.PyObject_SetAttr(m, d, bD, df)
	a = m.M
	bF = dg
	goto aL
}
func Fn9413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ch, b, ci, s, L, N, as, O, at, P, au, Q, av, R, cj, ck int32
	var cl, cm, aw, cn, co, cp, cq, ax, cr, cs, ct, cu, ay, cv, cw, cx int32
	var cy, S, az, cz, cA, T, aA, aB, cB, t, aC, u, aD, cC, aE, cD int32
	var aF, v, aG, cE, aH, cF, aI, w, aJ, cG, aK, cH, aL, x, aM, cI int32
	var aN, cJ, aO, y, aP, cK, aQ, cL, aR, z, aS, cM, aT, cN, aU, A int32
	var aV, cO, aW, cP, aX, B, aY, cQ, aZ, cR, a0, C, cS, U, cT, V int32
	var a1, W, a2, X, a3, Y, a4, cU, cV, a5, cW, cX, cY, cZ, a6, c0 int32
	var c1, c2, c3, a7, c4, c5, c6, c7, Z, a8, c8, c9, aa, a9, ba, da int32
	var D, bb, ab, bc, db, bd, dc, be, ac, bf, dd, bg, de, bh, ad, bi int32
	var df, bj, dg, bk, ae, bl, dh, bm, di, bn, af, bo, dj, bp, dk, bq int32
	var ag, br, dl, bs, dm, bt, ah, bu, dn, bv, do, bw, ai, bx, dp, by int32
	var dq, bz, o, dr, bA, bB, ds, dt, du, e, f, g, h, i, j, k int32
	var l, n, bC, E, aj, ak, al, am, an, ao, ap, bD, dv, bE, bF, F int32
	var dw, dx, bG, bH, bI, bJ, c, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, dy, p, dz, dA, dB, dC, dD, G, b0 int32
	var b1, q, b2, b3, b4, b5, b6, b7, r, aq, H, b8, b9, ca, cb, I int32
	var dE, dF, dG, J, ar, K, cc, cd, ce, cf, cg int32
	var d int64
	_, _, _, _ = dr, du, dw, dG
	ch = m.G0
	b = ch - 208
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	ci = m.G1
	base.MemoryCopy(m, b+64, ci+807488, int32(68))
	if l3 == 0 {
		goto g
	}
	s = 0
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < s {
		J = s
		goto c
	}
	if L == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 50228
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	dr = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto s
	}
	bA = o + 6181
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	if l2 < 2 {
		goto u
	}
	bB = 4
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB
	ds = m.G10
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, o+122397, b)
	a = m.M
	J = 0
c:
	ar = J
w:
	K = *(*int32)(unsafe.Add(a, uint32(b+144+ar)))
	if K == 0 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cc {
		goto d
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cd
	if cd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
d:
	ce = ar + 4
	if ce != 64 {
		ar = ce
		goto w
	}
	cf = m.G1
	Fn8947(m, cf+50194, 1065, cf+918)
	a = m.M
	cg = 0
x:
	m.G0 = b + 208
	return cg
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 50228
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 30144
	dE = m.G10
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, I+122397, b+32)
	a = m.M
	J = s
	goto c
a:
	bC = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[108])))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+164))
	al = *(*int32)(unsafe.Add(a, uint32(b)+160))
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	an = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[109])))
	if bD < 1 {
		goto m
	}
	dv = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if dv != 136 {
		goto m
	}
	bE = m.G1
	bF = bD + -1
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[109]))) = bF
	F = *(*int32)(unsafe.Add(a, uint32(bE+952004+bF<<2)+uint32(_consts[115])))
	base.MemoryFill(m, F, int32(0), int32(136))
	dw = m.Env.PyObject_Init(m, F, E)
	a = m.M
	m.Env.PyObject_GC_Track(m, F)
	a = m.M
	c = F
y:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ap
	bK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bK {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bK + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ao
	bL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bL {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bL + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = an
	bM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bM {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bM + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = am
	bN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bN {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bN + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = al
	bO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bO {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bO + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ak
	bP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bP {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bP + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aj
	bQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bQ {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bQ + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bR + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = f
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bS + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bT {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bT + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = h
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bU + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = i
	bV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bV {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bV + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = j
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bW {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bW + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bX {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bX + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	bY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bY {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bY + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bZ {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ + 1
O:
	dy = m.G2
	p = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	dA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[111])))
	dB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[112])))
	dC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113])))
	dD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[114])))
	G = Fn9271(m, dz, dy+5620, dA, c, dB, dC, dD)
	a = m.M
	if G == 0 {
		q = c
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		r = G
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 == 0 {
		b6 = G
		b7 = c
		goto n
	}
	r = G
b:
	aq = 0
P:
	H = *(*int32)(unsafe.Add(a, uint32(b+144+aq)))
	if H == 0 {
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b8 {
		goto f
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b9
	if b9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	ca = aq + 4
	if ca != 64 {
		aq = ca
		goto P
	}
	cg = r
	goto x
g:
	switch l2 + -2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto Q
	default:
		goto r
	}
h:
	R = 0
	cj = m.G1
	ck = Fn9245(m, l3, l1+l2<<2, b+64, R, b+144, l2, L, cj+50228, R)
	a = m.M
	if ck < R {
		J = s
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cl != 0 {
		goto R
	}
	cm = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aw {
		goto S
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = aw + 1
S:
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
R:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cp != 0 {
		goto T
	}
	cq = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ax {
		goto U
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = ax + 1
U:
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cs
T:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ct != 0 {
		goto V
	}
	cu = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ay {
		goto W
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = ay + 1
W:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cw
V:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cx != 0 {
		goto X
	}
	cy = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[107])))
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < az {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = az + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = S
X:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cz != 0 {
		goto Z
	}
	cA = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[107])))
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aA {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aA + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = T
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aB != 0 {
		u = aB
		goto ab
	}
	cB = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[107])))
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aC + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = t
	u = t
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aD != 0 {
		v = aD
		goto ad
	}
	cC = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aE {
		goto ae
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aE + 1
ae:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aF
	v = aF
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aG != 0 {
		w = aG
		goto af
	}
	cE = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aH {
		goto ag
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = aH + 1
ag:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aI
	w = aI
af:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aJ != 0 {
		x = aJ
		goto ah
	}
	cG = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aK {
		goto ai
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aK + 1
ai:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aL
	x = aL
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aM != 0 {
		y = aM
		goto aj
	}
	cI = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < aN {
		goto ak
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aN + 1
ak:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aO
	y = aO
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aP != 0 {
		z = aP
		goto al
	}
	cK = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < aQ {
		goto am
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = aQ + 1
am:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aR
	z = aR
al:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if aS != 0 {
		A = aS
		goto an
	}
	cM = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aT {
		goto ao
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = aT + 1
ao:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aU
	A = aU
an:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if aV != 0 {
		B = aV
		goto ap
	}
	cO = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < aW {
		goto aq
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = aW + 1
aq:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aX
	B = aX
ap:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if aY != 0 {
		C = aY
		goto ar
	}
	cQ = m.G30
	aZ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aZ {
		goto as
	}
	cR = m.G30
	*(*int32)(unsafe.Add(a, uint32(cR))) = aZ + 1
as:
	a0 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a0
	C = a0
ar:
	if 1 < uint32(l2) {
		e = u
		f = v
		g = w
		h = x
		i = y
		j = z
		k = A
		l = B
		n = C
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if cS == 0 {
		cb = l2
		goto l
	}
	U = l2 + 1
	if U == 2 {
		e = u
		f = v
		g = w
		h = x
		i = y
		j = z
		k = A
		l = B
		n = C
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b+144+U<<2)))
	if cT == 0 {
		cb = U
		goto l
	}
	e = u
	f = v
	g = w
	h = x
	i = y
	j = z
	k = A
	l = B
	n = C
	goto a
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < av {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = av + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Q
	goto h
j:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	goto i
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	goto j
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = N
	goto k
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a3 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a4 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Y
	cU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cU != 0 {
		goto az
	}
	cV = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < a5 {
		goto aA
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = a5 + 1
aA:
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cX
az:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cY != 0 {
		goto aB
	}
	cZ = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < a6 {
		goto aC
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = a6 + 1
aC:
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c1
aB:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if c2 != 0 {
		goto aD
	}
	c3 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < a7 {
		goto aE
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = a7 + 1
aE:
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c5
aD:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if c6 != 0 {
		goto aF
	}
	c7 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[107])))
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a8 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a8 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Z
aF:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if c8 != 0 {
		goto aH
	}
	c9 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[107])))
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a9 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a9 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aa
aH:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ba != 0 {
		ab = ba
		goto aJ
	}
	da = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[107])))
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bb + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = D
	ab = D
aJ:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bc != 0 {
		ac = bc
		goto aL
	}
	db = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < bd {
		goto aM
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = bd + 1
aM:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = be
	ac = be
aL:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bf != 0 {
		ad = bf
		goto aN
	}
	dd = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < bg {
		goto aO
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(de))) = bg + 1
aO:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bh
	ad = bh
aN:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bi != 0 {
		ae = bi
		goto aP
	}
	df = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < bj {
		goto aQ
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = bj + 1
aQ:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bk
	ae = bk
aP:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bl != 0 {
		af = bl
		goto aR
	}
	dh = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < bm {
		goto aS
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = bm + 1
aS:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bn
	af = bn
aR:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bo != 0 {
		ag = bo
		goto aT
	}
	dj = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < bp {
		goto aU
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = bp + 1
aU:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bq
	ag = bq
aT:
	br = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if br != 0 {
		ah = br
		goto aV
	}
	dl = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < bs {
		goto aW
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = bs + 1
aW:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bt
	ah = bt
aV:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bu != 0 {
		ai = bu
		goto aX
	}
	dn = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < bv {
		goto aY
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = bv + 1
aY:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bw
	ai = bw
aX:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bx != 0 {
		e = ab
		f = ac
		g = ad
		h = ae
		i = af
		j = ag
		k = ah
		l = ai
		n = bx
		goto a
	}
	dp = m.G30
	by = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < by {
		goto aZ
	}
	dq = m.G30
	*(*int32)(unsafe.Add(a, uint32(dq))) = by + 1
aZ:
	bz = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bz
	e = ab
	f = ac
	g = ad
	h = ae
	i = af
	j = ag
	k = ah
	l = ai
	n = bz
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a2 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a2 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = W
	goto o
Q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a1 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a1 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = V
	goto p
s:
	bA = o + 7131
	goto t
u:
	bB = 2
	goto v
n:
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	r = b6
	goto b
e:
	b2 = m.G1
	Fn8947(m, b2+50194, 1065, b2+918)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b3 {
		r = 0
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b4
	b5 = 0
	if b4 != 0 {
		r = b5
		goto b
	}
	b6 = b5
	b7 = q
	goto n
m:
	dx = *(*int32)(unsafe.Add(a, uint32(E)+152))
	bG = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, E, 0)
	a = m.M
	if bG != 0 {
		c = bG
		goto y
	}
	bH = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < bI {
		q = bH
		goto e
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI + 1
	q = bJ
	goto e
}
func Fn10967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b0, b, j, p, O, P, aq, Q, ar, R, as, S, at, T, au int32
	var U, av, V, aw, W, ax, X, ay, b1, b2, b3, b4, az, b5, b6, b7 int32
	var b8, aA, b9, ca, cb, cc, Y, aB, cd, Z, aC, aD, q, aE, k, aF int32
	var ce, aG, cf, aH, l, cg, aa, ch, ab, ci, ac, aI, ad, aJ, ae, aK int32
	var af, aL, ag, aM, ah, aN, ai, aO, aj, aP, ak, aQ, cj, ck, aR, cl int32
	var cm, cn, co, aS, cp, cq, cr, cs, al, aT, ct, am, aU, aV, r, aW int32
	var an, aX, cu, aY, cv, aZ, n, cw, a0, a1, cx, cy, cz, f, g, cA int32
	var cB, cC, cD, e, cE, c, a2, a3, a4, cF, cG, d, a5, a6, cH, a7 int32
	var cI, a8, cJ, cK, h, cL, cM, s, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, i, t, bp, bq, u, br, bs, v int32
	var bt, bu, w, bv, bw, x, bx, by, y, bz, bA, z, bB, bC, A, bD int32
	var bE, B, bF, bG, ao, C, cN, cO, cP, D, bH, bI, E, bJ, bK, F int32
	var bL, bM, G, bN, bO, H, bP, bQ, I, bR, bS, J, bT, bU, K, bV int32
	var bW, L, bX, bY, bZ, o int32
	var N, cQ, cR, cS, cT, cU int64
	_, _, _ = cw, cz, cP
	ap = 0
	b0 = m.G0
	b = b0 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	j = m.G1
	cQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cU
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ap {
		goto w
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto e
	}
	if O == 0 {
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
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	case 8:
		goto F
	case 9:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 61193
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30144
	cw = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto W
	}
	a0 = n + 6181
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	if l2 < 3 {
		goto Y
	}
	a1 = 9
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, n+122397, b)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		goto f
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	if bK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bL {
		goto g
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bM
	if bM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bN {
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bO
	if bO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bP {
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ
	if bQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bR {
		goto j
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bS
	if bS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bT {
		goto k
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bU
	if bU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bV {
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bW
	if bW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if L == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	bZ = m.G1
	Fn10781(m, bZ+61147, 160, bZ+884)
	a = m.M
	o = 0
d:
	m.G0 = b + 160
	return o
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bH {
		goto c
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bI
	if bI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 61193
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30144
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, C+122397, b+32)
	a = m.M
	goto e
a:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
aa:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a3 + 1
ab:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	d = m.Env.PyObject_VectorcallMethod(m, cG, b+112, int32(-2147483647), a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	if d == 0 {
		goto H
	}
	cH = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[123])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if a8 == 0 {
		goto ac
	}
	cJ = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, a7)
	a = m.M
	h = cJ
ad:
	if h == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	s = m.Env.PyObject_VectorcallMethod(m, cM, b+112, int32(-2147483637), int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto J
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto K
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	if s == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bf {
		goto L
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	if bg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	bh = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bi {
		i = bh
		goto M
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = bi + 1
	i = bj
M:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bt {
		goto q
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bu
	if bu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto r
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		goto s
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bz {
		goto t
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bA
	if bA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		goto u
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bC
	if bC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A == 0 {
		goto v
	}
	bD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bD {
		goto v
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bE
	if bE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		o = i
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		o = i
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bG
	if bG != 0 {
		o = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	o = i
	goto d
w:
	switch l2 + -3 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	case 5:
		goto S
	case 6:
		goto ae
	default:
		goto V
	}
x:
	b1 = m.G1
	b2 = Fn10947(m, l3, l1+l2<<2, b+112, b+64, l2, O, b1+61193)
	a = m.M
	if b2 < 0 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if b3 != 0 {
		goto af
	}
	b4 = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < az {
		goto ag
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = az + 1
ag:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b6
af:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b7 != 0 {
		goto ah
	}
	b8 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aA {
		goto ai
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = aA + 1
ai:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca
ah:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cb != 0 {
		goto aj
	}
	cc = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[121])))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aB {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aB + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
aj:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cd != 0 {
		goto al
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aC + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
al:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aD != 0 {
		k = aD
		goto an
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aE + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	k = q
an:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aF != 0 {
		l = aF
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	l = aH
ap:
	if 2 < uint32(l2) {
		f = k
		g = l
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cg != 0 {
		goto ar
	}
	ao = l2
	goto n
y:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ay {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ay + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	goto x
z:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ax {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ax + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto y
A:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	goto z
B:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto A
C:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	goto B
D:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	goto C
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	goto D
F:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	goto E
U:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	goto F
ar:
	aa = l2 + 1
	if aa == 3 {
		f = k
		g = l
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b+64+aa<<2)))
	if ch == 0 {
		ao = aa
		goto n
	}
	ab = l2 + 2
	if ab == 3 {
		f = k
		g = l
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b+64+ab<<2)))
	if ci == 0 {
		ao = ab
		goto n
	}
	f = k
	g = l
	goto a
N:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aO + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aP + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aQ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aQ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	cj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cj != 0 {
		goto aE
	}
	ck = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aR {
		goto aF
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = aR + 1
aF:
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cm
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cn != 0 {
		goto aG
	}
	co = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aS {
		goto aH
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = aS + 1
aH:
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cq
aG:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cr != 0 {
		goto aI
	}
	cs = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[121])))
	aT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aT {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aT + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
aI:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ct != 0 {
		goto aK
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aU {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aU + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
aK:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aV != 0 {
		an = aV
		goto aM
	}
	r = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aW + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	an = r
aM:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aX != 0 {
		f = an
		g = aX
		goto a
	}
	cu = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aY {
		goto aO
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aY + 1
aO:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	f = an
	g = aZ
	goto a
O:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aN {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aN + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	goto N
P:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aM {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aM + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	goto O
Q:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	goto P
R:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aK {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aK + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	goto Q
S:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	goto R
ae:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	goto S
W:
	a0 = n + 7131
	goto X
Y:
	a1 = 3
	goto Z
b:
	bo = m.G1
	Fn10781(m, bo+61147, 164, bo+884)
	a = m.M
	i = 0
	goto M
H:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto T
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if d == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto b
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
ac:
	cK = m.Env.PyObject_GetAttr(m, c, a7)
	a = m.M
	h = cK
	goto ad
}
func Fn11256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bZ, b, b0, R, S, aa, b1, b2, l, G, b3, b4, b5, H, ab int32
	var c, b6, ac, b7, ad, b8, I, b9, ca, cb, ae, af, cc, f, ag, ah int32
	var ai, cd, ce, h, aj, T, ak, al, am, cf, cg, ch, ci, an, ao, ap int32
	var aq, ar, cj, U, ck, w, as, at, cl, cm, cn, au, co, av, cp, aw int32
	var cq, cr, cs, ct, ax, i, cu, ay, cv, az, cw, cx, j, aA, aB, aC int32
	var cy, cz, V, W, aD, aE, aF, aG, s, x, aH, aI, cA, cB, J, aJ int32
	var aK, aL, aM, aN, aO, cC, aP, cD, aQ, cE, cF, g, aR, aS, aT, cG int32
	var cH, n, aU, X, aV, aW, aX, cI, aY, cJ, aZ, cK, cL, a0, a1, a2 int32
	var a3, a4, cM, Y, cN, y, a5, a6, cO, cP, cQ, a7, k, cR, a8, cS int32
	var a9, cT, cU, t, ba, bb, cV, cW, K, bc, bd, be, bf, bg, bh, cX int32
	var bi, cY, bj, cZ, c0, e, bk, c1, bl, c2, bm, c3, c4, o, c5, bn int32
	var c6, bo, c7, c8, u, c9, da, p, bp, bq, br, bs, bt, bu, bv, bw int32
	var db, bx, dc, by, dd, de, bz, bA, bB, bC, bD, df, dg, L, bE, bF int32
	var bG, bH, bI, bJ, bK, z, N, O, P, bL, bM, A, B, C, bN, bO int32
	var q, r, bP, bQ, D, E, bR, bS, bT, bU, d, bV, v, Q, bW, bX int32
	var bY, F int32
	var dh int64
	_, _ = b5, cb
	Z = 0
	bZ = m.G0
	b = bZ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	b0 = m.G1
	dh = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dh
	if l3 == Z {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 81513
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 122975
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, I+122397, b)
	a = m.M
b:
	bY = m.G1
	Fn11106(m, bY+81484, 536, bY+2201)
	a = m.M
	F = 0
c:
	m.G0 = b + 80
	return F
m:
	ag = 537
	if f == 0 {
		d = ag
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
P:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	h = m.Env.PyObject_VectorcallMethod(m, ce, b+64, int32(-2147483647), ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto e
	}
	T = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		al = T
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto e
	}
	al = ak
Q:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	if h == 0 {
		d = ag
		goto a
	}
	cf = m.G31
	if h == cf {
		goto n
	}
	cg = m.G30
	if h == cg {
		goto n
	}
	ch = m.G5
	if h != ch {
		goto R
	}
n:
	ci = m.G31
	ao = base.B2i32(h == ci)
S:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if ao == 0 {
		goto T
	}
	ar = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[128])))
	U = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[129])))
	ck = *(*int32)(unsafe.Add(a, uint32(U)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cj, U, ck)
	a = m.M
	if w == 0 {
		goto U
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		i = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = as + 1
	i = w
p:
	cu = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[130])))
	cv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if az == 0 {
		goto V
	}
	cw = m.T0[az].(func(*base.Module, int32, int32) int32)(m, i, ay)
	a = m.M
	j = cw
W:
	if j != 0 {
		goto X
	}
	aA = 0
	z = i
	N = aA
	O = aA
	P = 538
q:
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	if O == 0 {
		q = N
		r = P
		goto f
	}
	A = N
	B = O
	C = P
s:
	bN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bN {
		q = A
		r = C
		goto f
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bO
	if bO != 0 {
		q = A
		r = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	q = A
	r = C
f:
	if q == 0 {
		d = r
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		d = r
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ == 0 {
		bT = q
		bU = r
		goto t
	}
	d = r
a:
	bV = m.G1
	Fn11106(m, bV+81484, d, bV+2201)
	a = m.M
	v = 0
u:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		F = v
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bW {
		F = v
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bX
	if bX != 0 {
		F = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	F = v
	goto c
Y:
	cc = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	f = cc
	goto m
Z:
	if l == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
g:
	b6 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[126])))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if ad == 0 {
		goto Y
	}
	b8 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	f = b8
	goto m
k:
	if l2 != 1 {
		goto O
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	c = H
	goto g
l:
	b1 = m.G1
	b2 = Fn11177(m, l3, l1+l2<<2, b+64, b+60, l2, R, b1+81513)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b2 < 0 {
		goto Z
	}
	if l2 != 0 {
		c = l
		goto g
	}
	if l != 0 {
		c = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 81513
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 122975
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, G+122397, b+32)
	a = m.M
	goto b
N:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aa {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aa + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto l
t:
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	d = bU
	goto a
h:
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		d = E
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bS
	if bS != 0 {
		d = E
		goto a
	}
	bT = D
	bU = E
	goto t
R:
	an = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= an {
		ao = an
		goto S
	}
	D = h
	E = 537
	goto h
d:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
ac:
	a4 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[128])))
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[131])))
	cN = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cM, Y, cN)
	a = m.M
	if y == 0 {
		goto ad
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		k = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a5 + 1
	k = y
v:
	cR = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[132])))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if a9 == 0 {
		goto ae
	}
	cT = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, k, a8)
	a = m.M
	t = cT
af:
	if t != 0 {
		goto ag
	}
	A = k
	B = c
	C = 543
	goto s
T:
	co = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[133])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(cp)+76))
	if aw == 0 {
		goto ah
	}
	cq = m.G5
	cr = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, av, cq)
	a = m.M
	ax = cr
ai:
	if 0 <= ax {
		goto d
	}
	d = 541
	goto a
U:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto w
	}
	cl = m.G11
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, at, cm)
	a = m.M
	if cn != 0 {
		goto aj
	}
	d = 538
	goto a
w:
	au = Fn11122(m, U)
	a = m.M
	if au != 0 {
		i = au
		goto p
	}
	d = 538
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
ah:
	cs = m.G5
	ct = m.Env.PyObject_SetAttr(m, c, av, cs)
	a = m.M
	ax = ct
	goto ai
V:
	cx = m.Env.PyObject_GetAttr(m, i, ay)
	a = m.M
	j = cx
	goto W
X:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	cy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cz = m.G43
	if cy == cz {
		goto ak
	}
	s = 0
	x = j
	aH = b + 68
	aI = -2147483646
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	J = Fn11117(m, x, aH, aI)
	a = m.M
	if s == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if J != 0 {
		goto am
	}
	d = 538
	goto a
ak:
	V = *(*int32)(unsafe.Add(a, uint32(j)+8))
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
an:
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aE {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aE + 1
ao:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	s = W
	x = V
	aH = b + 64
	aI = 3
	goto al
am:
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	cC = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[126])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aQ == 0 {
		goto ap
	}
	cE = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	g = cE
aq:
	aR = 539
	if g == 0 {
		d = aR
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aS + 1
ar:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	n = m.Env.PyObject_VectorcallMethod(m, cH, b+64, int32(-2147483647), aT)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto j
	}
	X = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		aW = X
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV
as:
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if n == 0 {
		d = aR
		goto a
	}
	cI = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[133])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cJ)+76))
	if aZ == 0 {
		goto at
	}
	cK = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, c, aY, n)
	a = m.M
	a0 = cK
au:
	if 0 <= a0 {
		goto av
	}
	D = n
	E = 539
	goto h
ap:
	cF = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	g = cF
	goto aq
at:
	cL = m.Env.PyObject_SetAttr(m, c, aY, n)
	a = m.M
	a0 = cL
	goto au
av:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
B:
	A = 0
	B = c
	C = 543
	goto s
ad:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto aw
	}
	cO = m.G11
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_GivenExceptionMatches(m, a6, cP)
	a = m.M
	if cQ == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	a7 = Fn11122(m, Y)
	a = m.M
	if a7 == 0 {
		goto B
	}
	k = a7
	goto v
ae:
	cU = m.Env.PyObject_GetAttr(m, k, a8)
	a = m.M
	t = cU
	goto af
ag:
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
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	K = m.Env.PyObject_VectorcallMethod(m, cW, b+64, int32(-2147483646), int32(0))
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	if K == 0 {
		d = 543
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	cX = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[126])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if bj == 0 {
		goto ax
	}
	cZ = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	e = cZ
ay:
	if e != 0 {
		goto az
	}
	d = 547
	goto a
ax:
	c0 = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	e = c0
	goto ay
az:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bk + 1
aA:
	c1 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[137])))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if bm == 0 {
		goto aB
	}
	c3 = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, c, bl)
	a = m.M
	o = c3
aC:
	if o != 0 {
		goto aD
	}
	z = e
	N = 0
	O = e
	P = 547
	goto q
aB:
	c4 = m.Env.PyObject_GetAttr(m, c, bl)
	a = m.M
	o = c4
	goto aC
aD:
	c5 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[138])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bo == 0 {
		goto aE
	}
	c7 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	u = c7
aF:
	if u != 0 {
		goto aG
	}
	z = e
	N = o
	O = e
	P = 548
	goto q
aE:
	c8 = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	u = c8
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	p = m.Env.PyObject_VectorcallMethod(m, da, b+64, int32(-2147483645), int32(0))
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if p == 0 {
		d = 547
		goto a
	}
	db = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[140])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dc)+76))
	if by == 0 {
		goto aH
	}
	dd = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, c, bx, p)
	a = m.M
	bz = dd
aI:
	if 0 <= bz {
		goto aJ
	}
	D = p
	E = 546
	goto h
aH:
	de = m.Env.PyObject_SetAttr(m, c, bx, p)
	a = m.M
	bz = de
	goto aI
aJ:
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
aK:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	L = m.Env.PyObject_VectorcallMethod(m, dg, b+64, int32(-2147483647), bD)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto L
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if L == 0 {
		d = 550
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
M:
	bI = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
		v = bI
		goto u
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ + 1
	v = bK
	goto u
}
func Fn11944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b3, b, e, b4, b5, aj, b6, b7, b8, b9, ca, cb, ak, cc, al int32
	var cd, Q, ce, w, am, an, cf, cg, ch, ao, ci, R, cj, x, ap, aq int32
	var ck, cl, cm, ar, as, h, cn, at, co, au, cp, cq, i, av, aw, cr int32
	var cs, S, T, ax, ay, az, aA, y, aB, aC, r, ct, aD, f, aE, aF int32
	var aG, aH, H, cu, cv, cw, cx, aI, aJ, aK, aL, U, cy, cz, I, cA int32
	var cB, z, V, aM, aN, aO, cC, W, cD, A, aP, aQ, cE, cF, cG, aR int32
	var aS, aT, g, cH, aU, cI, aV, cJ, cK, j, J, aW, cL, cM, X, Y int32
	var aX, aY, aZ, a0, B, a1, a2, s, Z, o, a3, a4, a5, a6, a7, a8 int32
	var cN, cO, a9, ba, bb, p, bc, bd, cP, aa, cQ, C, be, bf, cR, cS int32
	var cT, bg, k, cU, bh, cV, bi, cW, cX, t, bj, bk, cY, cZ, c0, c1 int32
	var c2, bl, bm, bn, bo, bp, c3, bq, c4, ab, u, br, bs, c5, c6, K int32
	var bt, bu, q, L, bv, ac, c7, c8, N, bw, bx, c9, da, db, dc, dd int32
	var de, df, dg, dh, di, dj, dk, by, bz, ad, bA, bB, bC, D, O, E int32
	var bD, bE, bF, bG, l, dl, dm, ae, af, bH, bI, bJ, bK, v, F, bL int32
	var bM, ag, G, bN, bO, bP, bQ, bR, bS, bT, bU, ah, bV, bW, ai, bX int32
	var dn, bY, P, bZ, b0, c, d, do, b1, dp, b2 int32
	n = 0
	b3 = m.G0
	b = b3 - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch b4 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
		b2 = n
	}
Q:
	m.G0 = b + 48
	return b2
d:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b2 = dp
	goto Q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11712(m, l0)
	a = m.M
	goto d
a:
	do = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if do == 0 {
		goto b
	}
	b1 = m.G1
	Fn11914(m)
	a = m.M
	Fn11698(m, b1+44053, d, b1+1643)
	a = m.M
	goto b
R:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bZ {
		goto e
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b0
	if b0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto d
c:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bX {
		bY = ai
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bX + 1
	dn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bY = dn
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bY
	goto b
f:
	dl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dm = m.G43
	if dl == dm {
		goto T
	}
	v = 0
	F = l
	bL = -2147483648
	bM = b + 4
U:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	G = Fn11686(m, F, bM, bL, ag)
	a = m.M
	if v == ag {
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bN {
		goto g
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bO
	if bO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	bP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bP {
		goto m
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bQ
	if bQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	bR = 713
	if G == 0 {
		c = l1
		d = bR
		goto a
	}
	bS = Fn11913(m, l0, G, b+44)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto n
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	if bS == 1 {
		goto R
	}
	if bS != 0 {
		c = l1
		d = bR
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bV {
		goto c
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bW
	if bW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto c
o:
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		goto p
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bE
	if bE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	if D == 0 {
		c = l1
		d = E
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bF {
		c = l1
		d = E
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		c = l1
		d = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = l1
	d = E
	goto a
q:
	D = 0
	O = bB
	E = bC
	goto o
r:
	bB = p
	bC = 722
	goto q
V:
	ad = 719
	if 1073741823 < J {
		c = l1
		d = ad
		goto a
	}
	bA = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		c = l1
		d = ad
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = l1
	d = ad
	goto a
W:
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		goto s
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	if bz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	goto b
t:
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn11901(m, q, b+28, b+24, b+20)
	a = m.M
	Fn11877(m, q, b+40, b+36, b+32)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bv + 1
X:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[148])))
	N = m.Env.PyObject_VectorcallMethod(m, c8, b, int32(-2147483647), ac)
	a = m.M
	Fn11661(m, L)
	a = m.M
	if N == ac {
		goto Y
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	da = *(*int32)(unsafe.Add(a, uint32(b)+24))
	db = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn11696(m, q, c9, da, db)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	de = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11708(m, q, dc, dd, de)
	a = m.M
	c = q
	d = 725
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < br {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = br + 1
Z:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	K = m.Env.PyObject_VectorcallMethod(m, c6, b, int32(-2147483647), bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bt {
		goto v
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bu
	if bu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	if K != 0 {
		goto W
	}
	c = l1
	d = 727
	goto a
i:
	cn = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[145])))
	co = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if au == 0 {
		goto aa
	}
	cp = m.T0[au].(func(*base.Module, int32, int32) int32)(m, h, at)
	a = m.M
	i = cp
ab:
	if i != 0 {
		goto ac
	}
	bB = h
	bC = 716
	goto q
P:
	if l2 == 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < as {
		ab = l2
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = as + 1
	ab = l2
	goto h
ad:
	ci = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[144])))
	cj = *(*int32)(unsafe.Add(a, uint32(R)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, al, R, cj)
	a = m.M
	if x == 0 {
		goto ae
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		h = x
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ap + 1
	h = x
	goto i
O:
	if l2 != 0 {
		goto c
	}
	c = l1
	d = 713
	goto a
N:
	b5 = m.G5
	if l2 == b5 {
		goto af
	}
	aj = 710
	if l2 == 0 {
		c = l1
		d = aj
		goto a
	}
	b6 = m.G1
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	m.Env.PyErr_SetString(m, b8, b6+77816)
	a = m.M
	c = l1
	d = aj
	goto a
af:
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[142])))
	ak = Fn11923(m, ca, cb)
	a = m.M
	if !(0 <= ak) {
		c = l1
		d = 712
		goto a
	}
	cc = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[143])))
	if ak == 0 {
		goto ad
	}
	cd = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[149])))
	ce = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, al, Q, ce)
	a = m.M
	if w == 0 {
		goto ag
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < am {
		l = w
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = am + 1
	l = w
	goto f
ag:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto w
	}
	cf = m.G11
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, an, cg)
	a = m.M
	if ch != 0 {
		goto ah
	}
	c = l1
	d = 713
	goto a
w:
	ao = Fn11701(m, Q)
	a = m.M
	if ao != 0 {
		l = ao
		goto f
	}
	c = l1
	d = 713
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
ae:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto x
	}
	ck = m.G11
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, aq, cl)
	a = m.M
	if cm != 0 {
		goto ai
	}
	c = l1
	d = 716
	goto a
x:
	ar = Fn11701(m, R)
	a = m.M
	if ar != 0 {
		h = ar
		goto i
	}
	c = l1
	d = 716
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
aa:
	cq = m.Env.PyObject_GetAttr(m, h, at)
	a = m.M
	i = cq
	goto ab
ac:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	cr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cs = m.G43
	if cr == cs {
		goto aj
	}
	y = i
	aB = b + 4
	aC = -2147483647
	r = 0
ak:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	ct = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ct
	aD = 0
	f = Fn11686(m, y, aB, aC, aD)
	a = m.M
	if r == aD {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	H = 716
	if f == 0 {
		c = l1
		d = H
		goto a
	}
	cu = m.G31
	if f == cu {
		goto A
	}
	cv = m.G30
	if f == cv {
		goto A
	}
	cw = m.G5
	if f != cw {
		goto al
	}
A:
	cx = m.G31
	aJ = base.B2i32(f == cx)
am:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if aJ == 0 {
		goto an
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cz
	I = 717
	cA = m.G25
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	z = Fn11686(m, cB, b+4, -2147483647, U)
	a = m.M
	if z == U {
		c = l1
		d = I
		goto a
	}
	V = 0
	Fn11732(m, z, V, V, V)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		c = l1
		d = I
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		c = l1
		d = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = l1
	d = I
	goto a
aj:
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
ao:
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ay {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ay + 1
ap:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto C
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	y = S
	aB = b
	aC = 2
	r = T
	goto ak
k:
	cH = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[147])))
	cI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aV == 0 {
		goto aq
	}
	cJ = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, g, aU)
	a = m.M
	j = cJ
ar:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 0 {
		goto V
	}
	if 1073741823 < J {
		goto D
	}
	aW = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	cL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cM = m.G43
	if cL == cM {
		goto as
	}
	B = j
	a1 = b + 4
	a2 = -2147483648
	s = 0
at:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	o = Fn11686(m, B, a1, a2, Z)
	a = m.M
	if s == Z {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	if o != 0 {
		goto au
	}
	c = l1
	d = 719
	goto a
av:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		c = l1
		d = H
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		c = l1
		d = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = l1
	d = H
	goto a
al:
	aI = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aI < 0 {
		goto av
	}
	aJ = aI
	goto am
an:
	aO = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[143])))
	W = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[146])))
	cD = *(*int32)(unsafe.Add(a, uint32(W)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cC, W, cD)
	a = m.M
	if A == 0 {
		goto aw
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		g = A
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aP + 1
	g = A
	goto k
aw:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto F
	}
	cE = m.G11
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aQ, cF)
	a = m.M
	if cG != 0 {
		goto ax
	}
	c = l1
	d = 719
	goto a
F:
	aR = Fn11701(m, W)
	a = m.M
	if aR != 0 {
		g = aR
		goto k
	}
	c = l1
	d = 719
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aq:
	cK = m.Env.PyObject_GetAttr(m, g, aU)
	a = m.M
	j = cK
	goto ar
as:
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aX {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aX + 1
ay:
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aY {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aY + 1
az:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto G
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	B = X
	a1 = b
	a2 = 1
	s = Y
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a7 + 1
aA:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	a9 = m.Env.PyObject_VectorcallMethod(m, cO, b, int32(-2147483647), a8)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto H
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if a9 == 0 {
		c = l1
		d = 720
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a9
	p = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bc + 1
aB:
	bd = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[143])))
	aa = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[152])))
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cP, aa, cQ)
	a = m.M
	if C == 0 {
		goto aC
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		k = C
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = be + 1
	k = C
I:
	cU = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[153])))
	cV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if bi == 0 {
		goto aD
	}
	cW = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, k, bh)
	a = m.M
	t = cW
aE:
	if t != 0 {
		goto aF
	}
	D = k
	O = p
	E = 722
	goto o
aC:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aG
	}
	cR = m.G11
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, bf, cS)
	a = m.M
	if cT == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bg = Fn11701(m, aa)
	a = m.M
	if bg == 0 {
		goto r
	}
	k = bg
	goto I
aD:
	cX = m.Env.PyObject_GetAttr(m, k, bh)
	a = m.M
	t = cX
	goto aE
aF:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	cY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cY
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	bl = m.Env.PyObject_VectorcallMethod(m, c2, b, int32(-2147483643), int32(0))
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		goto L
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if bl == 0 {
		c = l1
		d = 721
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bl
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = Fn11913(m, l0, c3, b+44)
	a = m.M
	if bq == 1 {
		goto aH
	}
	if bq != 0 {
		goto t
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ab = c4
	goto h
aH:
	Fn11722(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto d
Y:
	df = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn11696(m, q, df, dg, dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11661(m, di)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn11661(m, dj)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11661(m, dk)
	a = m.M
	c = q
	d = 727
	goto a
T:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bH {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bH + 1
aI:
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bI {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bI + 1
aJ:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	v = af
	F = ae
	bL = 1
	bM = b
	goto U
}
func Fn12685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, b, aO, cC, aP, al, am, aQ, an, aR, ao, cD, cE, aS, S, aT int32
	var ap, cF, T, cG, cH, cI, U, aU, aV, V, aW, aq, ar, aX, W, aY int32
	var d, u, as, c, aZ, w, cJ, a0, a1, a2, cK, cL, cM, X, a3, a4 int32
	var a5, cN, a6, cO, a7, cP, cQ, i, at, a8, a9, Y, cR, cS, h, ba int32
	var au, bb, bc, bd, cT, cU, cV, be, bf, bg, cW, av, n, bh, B, f int32
	var cX, aw, ax, C, bi, cY, e, bj, bk, bl, bm, bn, cZ, c0, j, bo int32
	var bp, bq, ay, c1, c2, c3, c4, br, bs, bt, bu, c5, az, bv, c6, c7 int32
	var bw, c8, D, bx, by, bz, bA, c9, bB, da, bC, db, bD, dc, dd, g int32
	var E, aA, de, bE, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, Z int32
	var bF, bG, dq, o, k, aa, bH, ab, bI, bJ, aB, dr, ds, dt, du, dv int32
	var dw, dx, aC, dy, dz, bK, bL, bM, dA, dB, bN, dC, aD, bO, dD, dE int32
	var aE, p, aF, bP, bQ, bR, dF, dG, aG, aH, bS, bT, bU, bV, bW, bX int32
	var v, x, dH, dI, dJ, F, bY, dK, bZ, ac, b0, b1, b2, b3, aI, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, G, H, ci int32
	var cj, y, z, A, ck, cl, aJ, I, aK, aL, aM, cm, cn, ad, ae, af int32
	var ag, co, cp, J, K, L, q, r, s, cq, cr, N, ah, ai, cs, ct int32
	var cu, aN, O, P, cv, cw, t, l, aj, cx, cy, ak, cz, cA, Q, R int32
	var dL int64
	_, _, _ = cI, cJ, cM
	cB = m.G0
	b = cB - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aO = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	dL = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dL
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto k
	}
	if al == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 111673
	cJ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto U
	}
	a0 = w + 6181
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	if l2 < 1 {
		goto W
	}
	a1 = 2
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	if l2 < 1 {
		goto Y
	}
	a2 = w + 30144
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, w+122397, b)
	a = m.M
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	a5 = m.G1
	Fn12445(m, a5+111409, 924, a5+854)
	a = m.M
	Q = 0
	R = b
f:
	m.G0 = R + 96
	return Q
b:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+56))
	if aj == 0 {
		goto m
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cx {
		goto m
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cy
	if cy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	ak = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if ak == 0 {
		Q = t
		R = l
		goto f
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cz {
		Q = t
		R = l
		goto f
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cA
	if cA != 0 {
		Q = t
		R = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	Q = t
	R = l
	goto f
aa:
	cN = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[157])))
	cO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if a7 == 0 {
		goto ab
	}
	cP = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, u, a6)
	a = m.M
	i = cP
ac:
	at = 925
	if i != 0 {
		goto ad
	}
	a8 = 0
	y = a8
	z = at
	A = a8
c:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aJ = 0
	I = y
	aK = A
	aL = z
	aM = 0
ae:
	if I == 0 {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cm {
		goto n
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cn
	if cn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	if aM == 0 {
		J = aJ
		K = aK
		L = aL
		goto o
	}
	ad = aJ
	ae = aK
	af = aL
	ag = aM
af:
	co = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < co {
		J = ad
		K = ae
		L = af
		goto o
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cp
	if cp != 0 {
		J = ad
		K = ae
		L = af
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	J = ad
	K = ae
	L = af
o:
	if K == 0 {
		N = J
		ah = L
		goto p
	}
	q = J
	r = K
	s = L
d:
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cq {
		N = q
		ah = s
		goto p
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cr
	if cr != 0 {
		N = q
		ah = s
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	N = q
	ah = s
p:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ai == 0 {
		goto q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cs {
		goto q
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ct
	if ct != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	cu = m.G1
	Fn12445(m, cu+111409, ah, cu+854)
	a = m.M
	aN = 0
	if N == aN {
		t = aN
		l = b
		goto b
	}
	O = N
	P = aN
A:
	cv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cv {
		t = P
		l = b
		goto b
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cw
	if cw != 0 {
		t = P
		l = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	t = P
	l = b
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	c = m.Env.PyList_New(m, as)
	a = m.M
	if c != 0 {
		goto aa
	}
	aZ = m.G1
	Fn12445(m, aZ+111409, 925, aZ+854)
	a = m.M
	t = as
	l = b
	goto b
w:
	switch l2 + -1 {
	case 0:
		aq = 0
		goto B
	case 1:
		goto ag
	default:
		goto T
	}
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
x:
	ao = 0
	cD = m.G1
	cE = Fn12564(m, l3, l1+l2<<2, b+64, ao, b+56, l2, al, cD+111673, ao)
	a = m.M
	if cE < ao {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS != 0 {
		ap = aS
		goto ah
	}
	S = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aT {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aT + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	ap = S
ah:
	if l2 != 0 {
		d = ap
		goto g
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cF != 0 {
		d = ap
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 111673
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 122975
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, T+122397, b+32)
	a = m.M
	goto k
y:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aR {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aR + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	goto x
S:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aQ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aQ + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	goto y
B:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aX {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aX + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	if aq != 0 {
		d = aq
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aY {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aY + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	d = W
	goto g
ag:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aW + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	aq = V
	goto B
U:
	a0 = w + 7131
	goto V
W:
	a1 = 1
	goto X
Y:
	a2 = w + 122975
	goto Z
ab:
	cQ = m.Env.PyObject_GetAttr(m, u, a6)
	a = m.M
	i = cQ
	goto ac
ad:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a9 + 1
ao:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	h = m.Env.PyObject_VectorcallMethod(m, cS, b+64, int32(-2147483647), Y)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto r
	}
	au = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		bc = au
		goto ap
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto r
	}
	bc = bb
ap:
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if h == 0 {
		y = 0
		z = at
		A = Y
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cU = m.G20
	if cT != cU {
		goto C
	}
	cV = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, h)
	a = m.M
	if cV == 0 {
		goto C
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if be <= 1073741823 {
		goto aq
	}
	f = h
h:
	cX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= cX {
		goto ar
	}
	D = 0
as:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto D
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if D == 0 {
		goto s
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto s
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c9 == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bB + 1
at:
	da = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[159])))
	db = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if bD == 0 {
		goto au
	}
	dc = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, u, bC)
	a = m.M
	g = dc
av:
	E = 928
	if g == 0 {
		q = c
		r = d
		s = E
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	de = m.G17
	if aA != de {
		goto aw
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bE + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
ay:
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bF {
		goto E
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bG
	if bG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	dq = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[160])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aa != 0 {
		goto az
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	if bH < 1073741824 {
		bJ = bH
		aB = o
		goto F
	}
	p = o
j:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bP {
		goto G
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = bQ
	if bQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
G:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bR
	dF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dG = m.G43
	if dF == dG {
		goto aA
	}
	bW = -2147483646
	bX = b + 64 | 4
	v = bR
	x = d
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	dH = m.G71
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dI
	dJ = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	if F == 0 {
		ca = v
		cb = x
		cc = p
		goto aC
	}
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bY {
		bZ = F
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bY + 1
	dK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bZ = dK
aD:
	ac = m.Env.PyObject_Vectorcall(m, x, bX, bW, bZ)
	a = m.M
	if v == 0 {
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b0 {
		goto t
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b1
	if b1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	b2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b2 {
		goto H
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b3
	if b3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b4 {
		goto I
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = b5
	if b5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
I:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b7 {
		goto J
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b8
	if b8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	b9 = 0
	if ac != 0 {
		goto aE
	}
	ca = b9
	cb = b9
	cc = b6
aC:
	aJ = c
	I = ca
	aK = cb
	aL = 928
	aM = cc
	goto ae
K:
	if 1073741823 < av {
		goto L
	}
	bh = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bh
	if bh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		f = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B + 1
	if B == 1073741823 {
		f = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	if B != 0 {
		f = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = n
	goto h
C:
	bg = m.Env.PySequence_List(m, h)
	a = m.M
	if bg != 0 {
		goto aF
	}
	y = h
	z = at
	A = Y
	goto c
aq:
	bf = be + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	av = bf
	n = h
	goto K
aF:
	cW = *(*int32)(unsafe.Add(a, uint32(h)))
	av = cW
	n = bg
	goto K
u:
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		y = f
		z = G
		A = H
		goto c
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	if cj != 0 {
		y = f
		z = G
		A = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	y = f
	z = G
	A = H
	goto c
ar:
	aw = 0
	ax = aw
	C = aw
	bi = aw
aG:
	cY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e = *(*int32)(unsafe.Add(a, uint32(cY+ax)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bj + 1
aH:
	if C == 0 {
		goto v
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		goto v
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bm + 1
aI:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	j = m.Env.PyObject_VectorcallMethod(m, c0, b+64, int32(-2147483647), bn)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	bq = 926
	ay = 0
	if j == ay {
		G = bq
		H = ay
		goto u
	}
	c1 = m.G31
	if j == c1 {
		goto N
	}
	c2 = m.G30
	if j == c2 {
		goto N
	}
	c3 = m.G5
	if j != c3 {
		goto aJ
	}
N:
	c4 = m.G31
	bs = base.B2i32(j == c4)
aK:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto O
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	if bs == 0 {
		goto P
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c5 <= az {
		goto aL
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bv + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = az + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c6+az<<2))) = e
P:
	bw = bi + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bw < c8 {
		ax = ax + 4
		C = e
		bi = bw
		goto aG
	}
	D = e
	goto as
aJ:
	br = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= br {
		bs = br
		goto aK
	}
	G = bq
	H = j
	goto u
aL:
	c7 = m.Env.PyList_Append(m, c, e)
	a = m.M
	if c7 != 0 {
		G = 925
		H = ay
		goto u
	}
	goto P
i:
	cf = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < cg {
		O = c
		P = cf
		goto A
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = cg + 1
	O = c
	P = ch
	goto A
au:
	dd = m.Env.PyObject_GetAttr(m, u, bC)
	a = m.M
	g = dd
	goto av
aw:
	df = m.G36
	if aA != df {
		goto aN
	}
	dg = m.G36
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+44))
	di = m.T0[dh].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	Z = di
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	if Z != 0 {
		goto ay
	}
	ad = c
	ae = d
	af = 928
	ag = g
	goto af
aN:
	dj = m.G35
	if aA == dj {
		dk = m.G35
		dl = *(*int32)(unsafe.Add(a, uint32(dk)+44))
		dm = m.T0[dl].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		Z = dm
		goto Q
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[163])))
	dp = m.Env.PyObject_Format(m, g, do)
	a = m.M
	Z = dp
	goto Q
aO:
	if aa <= ab^2147483647 {
		goto aP
	}
	dr = m.G1
	ds = m.G44
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	m.Env.PyErr_SetString(m, dt, dr+19920)
	a = m.M
	q = c
	r = d
	s = E
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bJ + 1
	p = aB
	goto j
az:
	ab = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ab != 0 {
		goto aO
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= bI {
		p = k
		goto j
	}
	bJ = bI
	aB = k
	goto F
aP:
	if k == o {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(k)))
	if du != 1 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if dv != -1 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dx = m.G17
	if dw != dx {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aC&3 != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dz = m.G17
	if dy != dz {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bL = 2
	bM = 7
	if uint32(int32(uint32(aC)>>(uint(bL)%32))&bM) < uint32(int32(uint32(bK)>>(uint(bL)%32))&bM) {
		goto a
	}
	if aC&64 == 0 {
		goto aQ
	}
	if bK&64 == 0 {
		goto a
	}
aQ:
	dA = m.Env.PyUnicode_Resize(m, b+92, ab+aa)
	a = m.M
	if dA != 0 {
		q = c
		r = d
		s = E
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bN = 0
	dC = m.Env.PyUnicode_CopyCharacters(m, dB, aa, o, bN, ab)
	a = m.M
	if dC < bN {
		q = c
		r = d
		s = E
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bO {
		p = aD
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bO + 1
	dD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aE = dD
aR:
	if aE == 0 {
		q = c
		r = d
		s = E
		goto d
	}
	p = aE
	goto j
a:
	dE = m.Env.PyUnicode_Concat(m, k, o)
	a = m.M
	aE = dE
	goto aR
aA:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bS {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bS + 1
aS:
	bT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bT {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bT + 1
aT:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto R
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	bW = 3
	bX = b + 64
	v = aH
	x = aG
	goto aB
aE:
	cd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cd {
		goto i
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ce
	if ce != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto i
}
func Fn12789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, cg, b, V, W, X, ap, Y, aq, ch, ci, ar, cj, as, ck, at int32
	var Z, au, cl, av, cm, aw, aa, ax, cn, B, ay, ab, az, co, aA, cp int32
	var aB, ac, cq, C, cr, cs, ct, D, aC, aD, E, aE, ad, ae, aF, cu int32
	var aG, cv, aH, aI, cw, aJ, cx, cy, cz, F, aK, cA, aL, cB, aM, cC int32
	var r, af, ag, ah, k, aN, aO, cD, ai, cE, v, aP, t, cF, aQ, aR int32
	var aS, cG, cH, cI, G, aT, aU, H, aV, aW, I, aX, aY, J, aZ, a0 int32
	var a1, a2, cJ, cK, cL, a3, l, cM, cN, aj, ak, a4, a5, a6, a7, u int32
	var a8, w, a9, c, ba, bb, bc, bd, be, bf, cO, cP, cQ, cR, bg, bh int32
	var bi, bj, cS, cT, K, bk, bl, bm, bn, d, bo, cU, al, cV, x, bp int32
	var bq, cW, cX, cY, br, n, cZ, bs, c0, bt, c1, c2, e, bu, bv, bw int32
	var c3, am, c4, y, bx, by, c5, c6, c7, bz, o, c8, bA, c9, bB, da int32
	var db, h, bC, bD, dc, dd, an, ao, bE, bF, bG, bH, p, bI, i, bJ int32
	var de, s, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, L, bU, bV, bW int32
	var bX, j, q, bY, bZ, N, b0, b1, f, g, b2, O, z, b3, b4, P int32
	var b5, b6, Q, b7, b8, R, b9, ca, S, cb, cc, T, cd, ce, A int32
	var cf, df, dg, dh int64
	_, _, _ = ct, cF, cI
	U = 0
	cg = m.G0
	b = cg - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cf
	V = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dh
	if l3 == U {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto e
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
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 82400
	cF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto T
	}
	aQ = t + 6181
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	if l2 < 1 {
		goto V
	}
	aR = 2
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	if l2 < 1 {
		goto X
	}
	aS = t + 30144
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, t+122397, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aT {
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aU
	if aU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	a1 = m.G1
	Fn12714(m, a1+82393, 256, a1+2921)
	a = m.M
	A = 0
d:
	m.G0 = b + 128
	return A
v:
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b3 {
		goto w
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b4
	if b4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if P == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q == 0 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b7 {
		goto k
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b8
	if b8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b9 {
		goto l
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ca
	if ca != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto m
	}
	cb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cb {
		goto m
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cc
	if cc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == 0 {
		A = z
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cd {
		A = z
		goto d
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ce
	if ce != 0 {
		A = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	A = z
	goto d
a:
	b2 = m.G1
	Fn12714(m, b2+82393, g, b2+2921)
	a = m.M
	O = f
	z = 0
	goto v
n:
	cM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cN = m.G43
	if cM == cN {
		goto Z
	}
	u = 0
	a8 = b + 100
	w = l
	a9 = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	c = Fn12713(m, w, a8, a9)
	a = m.M
	if u == 0 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto o
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto x
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if c != 0 {
		goto ab
	}
	f = k
	g = 258
	goto a
ac:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto y
	}
	cJ = m.G11
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, a2, cK)
	a = m.M
	if cL != 0 {
		goto ad
	}
	f = k
	g = 258
	goto a
p:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aN + 1
ae:
	aO = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[168])))
	ai = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[169])))
	cE = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cD, ai, cE)
	a = m.M
	if v == 0 {
		goto ac
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		l = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aP + 1
	l = v
	goto n
s:
	switch l2 + -1 {
	case 0:
		ad = U
		goto z
	case 1:
		goto af
	default:
		goto S
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aD
	if aD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
t:
	ch = m.G1
	ci = Fn12760(m, l3, l1+l2<<2, b+96, b+64, l2, W, ch+82400)
	a = m.M
	if ci < 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ar != 0 {
		Z = ar
		goto ag
	}
	cj = m.G30
	as = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < as {
		goto ah
	}
	ck = m.G30
	*(*int32)(unsafe.Add(a, uint32(ck))) = as + 1
ah:
	at = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	Z = at
ag:
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au != 0 {
		aa = au
		goto ai
	}
	cl = m.G31
	av = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < av {
		goto aj
	}
	cm = m.G31
	*(*int32)(unsafe.Add(a, uint32(cm))) = av + 1
aj:
	aw = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	aa = aw
ai:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax != 0 {
		ab = ax
		goto ak
	}
	cn = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[167])))
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ay {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ay + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	ab = B
ak:
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if az != 0 {
		ac = az
		goto am
	}
	co = m.G30
	aA = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aA {
		goto an
	}
	cp = m.G30
	*(*int32)(unsafe.Add(a, uint32(cp))) = aA + 1
an:
	aB = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	ac = aB
am:
	if l2 != 0 {
		r = Z
		af = ab
		ag = aa
		ah = ac
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cq != 0 {
		r = Z
		af = ab
		ag = aa
		ah = ac
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 82400
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 122975
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, C+122397, b+32)
	a = m.M
	goto e
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aq {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aq + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	goto t
R:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	goto u
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	if ad != 0 {
		aI = ad
		goto ar
	}
	cu = m.G30
	aG = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aG {
		goto as
	}
	cv = m.G30
	*(*int32)(unsafe.Add(a, uint32(cv))) = aG + 1
as:
	aH = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	aI = aH
ar:
	cw = m.G31
	aJ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aJ {
		goto at
	}
	cx = m.G31
	*(*int32)(unsafe.Add(a, uint32(cx))) = aJ + 1
at:
	cy = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cy
	cz = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[167])))
	aK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aK {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aK + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	cA = m.G30
	aL = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aL {
		goto av
	}
	cB = m.G30
	*(*int32)(unsafe.Add(a, uint32(cB))) = aL + 1
av:
	aM = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	cC = m.G31
	r = aI
	af = F
	ag = cC
	ah = aM
	goto p
af:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aE {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aE + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	ad = E
	goto z
T:
	aQ = t + 7131
	goto U
V:
	aR = 1
	goto W
X:
	aS = t + 122975
	goto Y
y:
	a3 = Fn12720(m, ai)
	a = m.M
	if a3 != 0 {
		l = a3
		goto n
	}
	f = k
	g = 258
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
Z:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a4 + 1
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a5 + 1
ay:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	u = ak
	a8 = b + 96
	w = aj
	a9 = 2
	goto aa
ab:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto B
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	cO = m.G31
	if r == cO {
		goto C
	}
	cP = m.G30
	if r == cP {
		goto C
	}
	cQ = m.G5
	if r != cQ {
		goto az
	}
C:
	cR = m.G31
	bh = base.B2i32(r == cR)
aA:
	if bh != 0 {
		goto aB
	}
	d = c
q:
	bo = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[168])))
	al = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[171])))
	cV = *(*int32)(unsafe.Add(a, uint32(al)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cU, al, cV)
	a = m.M
	if x == 0 {
		goto aC
	}
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		n = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bp + 1
	n = x
D:
	cZ = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[172])))
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if bt == 0 {
		goto aD
	}
	c1 = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, n, bs)
	a = m.M
	e = c1
aE:
	if e == 0 {
		L = n
		goto E
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	bw = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[168])))
	am = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[171])))
	c4 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, c3, am, c4)
	a = m.M
	if y == 0 {
		goto aF
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		o = y
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bx + 1
	o = y
G:
	c8 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[173])))
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if bB == 0 {
		goto aG
	}
	da = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, o, bA)
	a = m.M
	h = da
aH:
	if h == 0 {
		L = o
		goto E
	}
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bC {
		goto H
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bD
	if bD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	dc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dd = m.G43
	if dc == dd {
		goto aI
	}
	p = e
	bI = b + 96 | 4
	i = 0
	bJ = -2147483647
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	de = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[174])))
	if s == 0 {
		goto aK
	}
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bK + 1
aL:
	bL = m.Env.PyObject_Vectorcall(m, p, bI, bJ, s)
	a = m.M
	if i == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto r
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		goto I
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	if bP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bQ {
		goto J
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bR
	if bR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bS {
		goto K
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bT
	if bT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	if bL != 0 {
		O = d
		z = bL
		goto v
	}
	f = d
	g = 262
	goto a
az:
	bg = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= bg {
		bh = bg
		goto aA
	}
	f = c
	g = 260
	goto a
aB:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + 1
aM:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	K = m.Env.PyObject_VectorcallMethod(m, cT, b+96, int32(-2147483647), bj)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto L
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if K == 0 {
		f = c
		g = 261
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		d = K
		goto q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		d = K
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = K
	goto q
aC:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto M
	}
	cW = m.G11
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, bq, cX)
	a = m.M
	if cY != 0 {
		goto aN
	}
	f = d
	g = 262
	goto a
M:
	br = Fn12720(m, al)
	a = m.M
	if br != 0 {
		n = br
		goto D
	}
	f = d
	g = 262
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aD:
	c2 = m.Env.PyObject_GetAttr(m, n, bs)
	a = m.M
	e = c2
	goto aE
aO:
	f = d
	g = 262
	goto a
b:
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bY {
		goto N
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	if bZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	N = 262
	if j == 0 {
		f = d
		g = N
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		f = d
		g = N
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		f = d
		g = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = d
	g = N
	goto a
aK:
	if i == 0 {
		j = h
		q = p
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bW {
		j = h
		q = p
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	if bX != 0 {
		j = h
		q = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = h
	q = p
	goto b
E:
	bU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	if e == 0 {
		goto aO
	}
	j = 0
	q = e
	goto b
aF:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto P
	}
	c5 = m.G11
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, by, c6)
	a = m.M
	if c7 != 0 {
		goto aP
	}
	j = 0
	q = e
	goto b
P:
	bz = Fn12720(m, am)
	a = m.M
	if bz != 0 {
		o = bz
		goto G
	}
	j = 0
	q = e
	goto b
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aG:
	db = m.Env.PyObject_GetAttr(m, o, bA)
	a = m.M
	h = db
	goto aH
aI:
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bE {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bE + 1
aQ:
	bF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bF {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bF + 1
aR:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	p = an
	bI = b + 96
	i = ao
	bJ = 2
	goto aJ
}
func Fn12872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, cm, b, ae, af, ag, aw, ah, ax, ai, ay, aj, az, cn, co, aA int32
	var cp, C, aB, D, aC, cq, aD, cr, aE, E, aF, cs, aG, ct, aH, F int32
	var cu, ak, cv, G, aI, aJ, H, aK, al, am, an, aL, ao, aM, cw, I int32
	var aN, aO, cx, aP, cy, aQ, aR, cz, aS, cA, aT, t, cB, aU, aV, cC int32
	var cD, cE, d, u, c, ap, k, aW, cF, aX, cG, J, cH, g, aY, aZ int32
	var cI, cJ, cK, a0, a1, a2, cL, cM, cN, a3, h, a4, cO, cP, v, w int32
	var a5, a6, aq, ar, a7, a8, K, l, L, n, i, a9, ba, bb, bc, cQ int32
	var cR, as, at, bd, be, bf, bg, r, o, bh, bi, cS, p, bj, N, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, O, x, bu, bv, bw, bx, P int32
	var by, bz, j, cT, cU, au, av, bA, bB, bC, bD, bE, y, s, bF, Q int32
	var bG, bH, bI, bJ, bK, bL, bM, q, bN, cV, cW, R, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, e, f, bW, z, S, bX, bY, T, bZ, b0, U, b1 int32
	var b2, V, b3, b4, W, b5, b6, X, b7, b8, b9, Y, cX, cY, cZ, Z int32
	var ca, cb, aa, cc, cd, ab, ce, cf, ac, cg, ch, ad, ci, cj, ck, A int32
	var cl, c0, c1, c2 int64
	_, _, _ = cB, cE, cZ
	B = 0
	cm = m.G0
	b = cm - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	ae = m.G1
	c0 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c2
	if l3 == B {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto f
	}
	if af == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 14248
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30144
	cB = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto T
	}
	aU = t + 6181
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	if l2 < 2 {
		goto V
	}
	aV = 4
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, t+122397, b)
	a = m.M
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cc {
		goto g
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd
	if cd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ce {
		goto h
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cf
	if cf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cg {
		goto i
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ch
	if ch != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad == 0 {
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ci {
		goto j
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cj
	if cj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
j:
	ck = m.G1
	Fn12830(m, ck+14241, 4, ck+762)
	a = m.M
	A = 0
d:
	m.G0 = b + 128
	return A
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ca {
		goto c
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cb
	if cb != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 14248
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 30144
	cX = m.G10
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, Y+122397, b+32)
	a = m.M
	goto f
e:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
X:
	cF = m.G5
	aX = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[179])))
	J = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[180])))
	cH = *(*int32)(unsafe.Add(a, uint32(J)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, cG, J, cH)
	a = m.M
	if d != cF {
		goto Y
	}
	if g == 0 {
		goto Z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		j = g
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aY + 1
	j = g
z:
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cU = m.G43
	if cT == cU {
		goto aa
	}
	bE = b + 96 | 4
	y = j
	s = 0
	bF = -2147483644
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	Q = Fn12853(m, y, bE, bF)
	a = m.M
	if s == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto A
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	if Q != 0 {
		goto ac
	}
	e = 15
	f = c
a:
	bW = m.G1
	Fn12830(m, bW+14241, e, bW+762)
	a = m.M
	z = 0
	S = f
ad:
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		goto B
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bY
	if bY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
l:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X == 0 {
		A = z
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b7 {
		A = z
		goto d
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b8
	if b8 != 0 {
		A = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	A = z
	goto d
t:
	switch l2 + -2 {
	case 0:
		al = B
		am = 0
		goto C
	case 1:
		aJ = B
		goto D
	case 2:
		goto ae
	default:
		goto S
	}
u:
	cn = m.G1
	co = Fn12873(m, l3, l1+l2<<2, b+96, b+64, l2, af, cn+14248)
	a = m.M
	if co < 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA != 0 {
		D = aA
		goto af
	}
	cp = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[178])))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aB + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = C
af:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC != 0 {
		E = aC
		goto ah
	}
	cq = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aD {
		goto ai
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aD + 1
ai:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	E = aE
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aF != 0 {
		F = aF
		goto aj
	}
	cs = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aG {
		goto ak
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = aG + 1
ak:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	F = aH
aj:
	if 1 < uint32(l2) {
		d = F
		u = E
		c = D
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cu == 0 {
		b9 = l2
		goto y
	}
	ak = l2 + 1
	if ak == 2 {
		d = F
		u = E
		c = D
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b+64+ak<<2)))
	if cv == 0 {
		b9 = ak
		goto y
	}
	d = F
	u = E
	c = D
	goto e
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < az {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = az + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	goto u
w:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ay {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ay + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	goto v
x:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ax {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ax + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	goto w
R:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aw {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aw + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	goto x
C:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aL {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aL + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	if am != 0 {
		aO = am
		goto ar
	}
	cw = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[178])))
	aN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aN + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	aO = I
ar:
	if al != 0 {
		aR = al
		goto at
	}
	cx = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aP {
		goto au
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = aP + 1
au:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	aR = aQ
at:
	cz = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aS {
		goto av
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aS + 1
av:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	d = aT
	u = aR
	c = aO
	goto e
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aK {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aK + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	al = aJ
	am = H
	goto C
ae:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aI {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aI + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	aJ = G
	goto D
T:
	aU = t + 7131
	goto U
V:
	aV = 2
	goto W
b:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bN + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	R = m.Env.PyObject_VectorcallMethod(m, cW, b+96, int32(-2147483645), int32(0))
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto E
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	if R != 0 {
		goto az
	}
	e = 18
	f = q
	goto a
F:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = bM
	goto b
Y:
	if g == 0 {
		goto aA
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		h = g
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
	h = g
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
aB:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = m.G43
	if cO == cP {
		goto aC
	}
	K = b + 100
	l = 0
	L = -2147483647
	n = d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	i = Fn12853(m, n, K, L)
	a = m.M
	if l == 0 {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto q
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto H
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	if i != 0 {
		goto aD
	}
	O = h
	x = 0
aE:
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	if x == 0 {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bw {
		goto r
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bx
	if bx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	P = 17
	if i == 0 {
		e = P
		f = c
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		e = P
		f = c
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		e = P
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = P
	f = c
	goto a
Z:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto J
	}
	cI = m.G11
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, aZ, cJ)
	a = m.M
	if cK != 0 {
		goto aF
	}
	e = 15
	f = c
	goto a
J:
	a0 = Fn12838(m, J)
	a = m.M
	if a0 != 0 {
		j = a0
		goto z
	}
	e = 15
	f = c
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aA:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto K
	}
	cL = m.G11
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, a2, cM)
	a = m.M
	if cN != 0 {
		goto aG
	}
	e = 17
	f = c
	goto a
K:
	a3 = Fn12838(m, J)
	a = m.M
	if a3 != 0 {
		h = a3
		goto G
	}
	e = 17
	f = c
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aC:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a5 + 1
aH:
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a6 + 1
aI:
	aq = 2
	ar = b + 96
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		K = ar
		l = w
		L = aq
		n = v
		goto p
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		K = ar
		l = w
		L = aq
		n = v
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = ar
	l = w
	L = aq
	n = v
	goto p
aD:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cR = m.G43
	if cQ == cR {
		goto aJ
	}
	r = h
	o = 0
	bh = -2147483644
	bi = b + 96 | 4
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	cS = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[181])))
	if p == 0 {
		O = r
		x = o
		goto aE
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bj + 1
aL:
	N = m.Env.PyObject_Vectorcall(m, r, bi, bh, p)
	a = m.M
	if o == 0 {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto L
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	if N != 0 {
		goto aM
	}
	e = 17
	f = c
	goto a
aJ:
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bd {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bd + 1
aN:
	be = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < be {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = be + 1
aO:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto O
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	r = as
	o = at
	bh = 5
	bi = b + 96
	goto aK
aM:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		q = N
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		q = N
		goto b
	}
	bM = N
	goto F
aa:
	au = *(*int32)(unsafe.Add(a, uint32(j)+8))
	av = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bA {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bA + 1
aP:
	bB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bB {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bB + 1
aQ:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto P
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	bE = b + 96
	y = au
	s = av
	bF = 5
	goto ab
ac:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		q = Q
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		q = Q
		goto b
	}
	bM = Q
	goto F
az:
	bQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bQ {
		goto Q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bR
	if bR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Q:
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < bT {
		bV = bS
		goto aR
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = bT + 1
	bV = bU
aR:
	z = bV
	S = q
	goto ad
}
func Fn12894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, cm, b, ae, af, ag, aw, ah, ax, ai, ay, aj, az, cn, co, aA int32
	var cp, C, aB, D, aC, cq, aD, cr, aE, E, aF, cs, aG, ct, aH, F int32
	var cu, ak, cv, G, aI, aJ, H, aK, al, am, an, aL, ao, aM, cw, I int32
	var aN, aO, cx, aP, cy, aQ, aR, cz, aS, cA, aT, t, cB, aU, aV, cC int32
	var cD, cE, d, u, c, ap, k, aW, cF, aX, cG, J, cH, g, aY, aZ int32
	var cI, cJ, cK, a0, a1, a2, cL, cM, cN, a3, h, a4, cO, cP, v, w int32
	var a5, a6, aq, ar, a7, a8, K, l, L, n, i, a9, ba, bb, bc, cQ int32
	var cR, as, at, bd, be, bf, bg, r, o, bh, bi, cS, p, bj, N, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, O, x, bu, bv, bw, bx, P int32
	var by, bz, j, cT, cU, au, av, bA, bB, bC, bD, bE, y, s, bF, Q int32
	var bG, bH, bI, bJ, bK, bL, bM, q, bN, cV, cW, R, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, e, f, bW, z, S, bX, bY, T, bZ, b0, U, b1 int32
	var b2, V, b3, b4, W, b5, b6, X, b7, b8, b9, Y, cX, cY, cZ, Z int32
	var ca, cb, aa, cc, cd, ab, ce, cf, ac, cg, ch, ad, ci, cj, ck, A int32
	var cl, c0, c1, c2 int64
	_, _, _ = cB, cE, cZ
	B = 0
	cm = m.G0
	b = cm - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	ae = m.G1
	c0 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c2
	if l3 == B {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto f
	}
	if af == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 14338
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30144
	cB = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto T
	}
	aU = t + 6181
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	if l2 < 2 {
		goto V
	}
	aV = 4
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, t+122397, b)
	a = m.M
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cc {
		goto g
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd
	if cd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ce {
		goto h
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cf
	if cf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cg {
		goto i
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ch
	if ch != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad == 0 {
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ci {
		goto j
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cj
	if cj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
j:
	ck = m.G1
	Fn12830(m, ck+14331, 57, ck+762)
	a = m.M
	A = 0
d:
	m.G0 = b + 128
	return A
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ca {
		goto c
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cb
	if cb != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 14338
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 30144
	cX = m.G10
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, Y+122397, b+32)
	a = m.M
	goto f
e:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
X:
	cF = m.G5
	aX = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[179])))
	J = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[183])))
	cH = *(*int32)(unsafe.Add(a, uint32(J)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, cG, J, cH)
	a = m.M
	if d != cF {
		goto Y
	}
	if g == 0 {
		goto Z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		j = g
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aY + 1
	j = g
z:
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cU = m.G43
	if cT == cU {
		goto aa
	}
	bE = b + 96 | 4
	y = j
	s = 0
	bF = -2147483644
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	Q = Fn12853(m, y, bE, bF)
	a = m.M
	if s == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto A
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	if Q != 0 {
		goto ac
	}
	e = 69
	f = c
a:
	bW = m.G1
	Fn12830(m, bW+14331, e, bW+762)
	a = m.M
	z = 0
	S = f
ad:
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		goto B
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bY
	if bY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
l:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X == 0 {
		A = z
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b7 {
		A = z
		goto d
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b8
	if b8 != 0 {
		A = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	A = z
	goto d
t:
	switch l2 + -2 {
	case 0:
		al = B
		am = 0
		goto C
	case 1:
		aJ = B
		goto D
	case 2:
		goto ae
	default:
		goto S
	}
u:
	cn = m.G1
	co = Fn12873(m, l3, l1+l2<<2, b+96, b+64, l2, af, cn+14338)
	a = m.M
	if co < 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA != 0 {
		D = aA
		goto af
	}
	cp = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[178])))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aB + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = C
af:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC != 0 {
		E = aC
		goto ah
	}
	cq = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aD {
		goto ai
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aD + 1
ai:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	E = aE
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aF != 0 {
		F = aF
		goto aj
	}
	cs = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aG {
		goto ak
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = aG + 1
ak:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	F = aH
aj:
	if 1 < uint32(l2) {
		d = F
		u = E
		c = D
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cu == 0 {
		b9 = l2
		goto y
	}
	ak = l2 + 1
	if ak == 2 {
		d = F
		u = E
		c = D
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b+64+ak<<2)))
	if cv == 0 {
		b9 = ak
		goto y
	}
	d = F
	u = E
	c = D
	goto e
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < az {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = az + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	goto u
w:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ay {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ay + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	goto v
x:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ax {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ax + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	goto w
R:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aw {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aw + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	goto x
C:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aL {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aL + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	if am != 0 {
		aO = am
		goto ar
	}
	cw = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[178])))
	aN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aN + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	aO = I
ar:
	if al != 0 {
		aR = al
		goto at
	}
	cx = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aP {
		goto au
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = aP + 1
au:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	aR = aQ
at:
	cz = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aS {
		goto av
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aS + 1
av:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	d = aT
	u = aR
	c = aO
	goto e
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aK {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aK + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	al = aJ
	am = H
	goto C
ae:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aI {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aI + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	aJ = G
	goto D
T:
	aU = t + 7131
	goto U
V:
	aV = 2
	goto W
b:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bN + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	R = m.Env.PyObject_VectorcallMethod(m, cW, b+96, int32(-2147483645), int32(0))
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto E
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	if R != 0 {
		goto az
	}
	e = 72
	f = q
	goto a
F:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = bM
	goto b
Y:
	if g == 0 {
		goto aA
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		h = g
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
	h = g
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
aB:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = m.G43
	if cO == cP {
		goto aC
	}
	K = b + 100
	l = 0
	L = -2147483647
	n = d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	i = Fn12853(m, n, K, L)
	a = m.M
	if l == 0 {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto q
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto H
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	if i != 0 {
		goto aD
	}
	O = h
	x = 0
aE:
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	if x == 0 {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bw {
		goto r
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bx
	if bx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	P = 71
	if i == 0 {
		e = P
		f = c
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		e = P
		f = c
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		e = P
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = P
	f = c
	goto a
Z:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto J
	}
	cI = m.G11
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, aZ, cJ)
	a = m.M
	if cK != 0 {
		goto aF
	}
	e = 69
	f = c
	goto a
J:
	a0 = Fn12838(m, J)
	a = m.M
	if a0 != 0 {
		j = a0
		goto z
	}
	e = 69
	f = c
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aA:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto K
	}
	cL = m.G11
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, a2, cM)
	a = m.M
	if cN != 0 {
		goto aG
	}
	e = 71
	f = c
	goto a
K:
	a3 = Fn12838(m, J)
	a = m.M
	if a3 != 0 {
		h = a3
		goto G
	}
	e = 71
	f = c
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aC:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a5 + 1
aH:
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a6 + 1
aI:
	aq = 2
	ar = b + 96
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		K = ar
		l = w
		L = aq
		n = v
		goto p
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		K = ar
		l = w
		L = aq
		n = v
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = ar
	l = w
	L = aq
	n = v
	goto p
aD:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cR = m.G43
	if cQ == cR {
		goto aJ
	}
	r = h
	o = 0
	bh = -2147483644
	bi = b + 96 | 4
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	cS = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[181])))
	if p == 0 {
		O = r
		x = o
		goto aE
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bj + 1
aL:
	N = m.Env.PyObject_Vectorcall(m, r, bi, bh, p)
	a = m.M
	if o == 0 {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto L
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	if N != 0 {
		goto aM
	}
	e = 71
	f = c
	goto a
aJ:
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bd {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bd + 1
aN:
	be = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < be {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = be + 1
aO:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto O
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	r = as
	o = at
	bh = 5
	bi = b + 96
	goto aK
aM:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		q = N
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		q = N
		goto b
	}
	bM = N
	goto F
aa:
	au = *(*int32)(unsafe.Add(a, uint32(j)+8))
	av = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bA {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bA + 1
aP:
	bB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bB {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bB + 1
aQ:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto P
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	bE = b + 96
	y = au
	s = av
	bF = 5
	goto ab
ac:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		q = Q
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		q = Q
		goto b
	}
	bM = Q
	goto F
az:
	bQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bQ {
		goto Q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bR
	if bR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Q:
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < bT {
		bV = bS
		goto aR
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = bT + 1
	bV = bU
aR:
	z = bV
	S = q
	goto ad
}
func Fn13391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, cD, b, cE, am, an, aJ, cF, aK, cG, q, N, cH, cI, cJ, O int32
	var aL, r, ao, cK, aM, cL, aN, cM, P, cN, cO, cP, aO, aP, cQ, h int32
	var aQ, aR, cR, cS, aS, aT, aU, aV, aW, Q, aX, cT, aY, cU, ap, R int32
	var S, T, aZ, U, e, E, a0, a1, d, f, cV, cW, a2, cX, aq, a3 int32
	var ar, a4, as, a5, V, at, a6, cY, cZ, c0, a7, a8, a9, ba, bb, c int32
	var n, bc, bd, F, c1, au, s, c2, be, av, bf, aw, bg, c3, t, g int32
	var i, bh, c4, c5, ax, ay, bi, bj, az, aA, bk, bl, W, X, G, Y int32
	var Z, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, j int32
	var bA, c6, aa, u, o, c7, bB, c8, c9, da, db, dc, aB, bC, aC, bD int32
	var dd, bE, aD, bF, de, df, aE, ab, dg, aF, dh, H, bG, bH, di, dj int32
	var dk, bI, k, dl, bJ, dm, bK, dn, do, l, bL, bM, bN, dp, dq, aG int32
	var aH, bO, bP, bQ, bR, B, I, bS, bT, dr, ds, ac, bU, bV, bW, bX int32
	var bY, bZ, ad, b0, b1, b2, ae, b3, b4, b5, af, b6, b7, b8, ag, b9 int32
	var ca, cb, cc, cd, ce, cf, v, w, cg, ah, ch, ci, cj, ck, cl, cm int32
	var x, y, z, A, ai, cn, co, cp, cq, J, p, K, aj, cr, cs, ak int32
	var ct, cu, cv, cw, cx, C, D, cy, cz, al, cA, cB, cC, L int32
	var dt int64
	_, _ = cJ, cP
	aI = 0
	cD = m.G0
	b = cD - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	cE = m.G1
	dt = *(*int64)(unsafe.Add(a, uint32(cE)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dt
	if l3 == aI {
		goto E
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto b
	}
	if am == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 26056
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 122975
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, P+122397, b)
	a = m.M
b:
	cC = m.G1
	Fn13203(m, cC+26024, 332, cC+2479)
	a = m.M
	L = 0
d:
	m.G0 = b + 80
	return L
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	if h != 0 {
		goto Y
	}
	aQ = 0
	J = aQ
	p = aQ
	K = 333
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aj == 0 {
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cr {
		goto i
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cs
	if cs != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		goto j
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ct {
		goto j
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cu
	if cu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
j:
	if p == 0 {
		goto k
	}
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cv {
		goto k
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cw
	if cw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	cx = m.G1
	Fn13203(m, cx+26024, K, cx+2479)
	a = m.M
	C = 0
	D = J
H:
	if D == 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cy {
		goto l
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cz
	if cz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al == 0 {
		L = C
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cA {
		L = C
		goto d
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cB
	if cB != 0 {
		L = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	L = C
	goto d
Z:
	cQ = m.Env.PyObject_GetAttr(m, r, aM)
	a = m.M
	h = cQ
	goto G
aa:
	if q == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
m:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	cK = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[185])))
	cL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if aN == ao {
		goto Z
	}
	cM = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, r, aM)
	a = m.M
	h = cM
	goto G
E:
	if l2 != 1 {
		goto X
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aL {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aL + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	r = O
	goto m
F:
	cF = m.G1
	aK = 0
	cG = Fn13324(m, l3, l1+l2<<2, b+56, b+52, l2, am, cF+26056, aK)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cG < aK {
		goto aa
	}
	if l2 != 0 {
		r = q
		goto m
	}
	if q != 0 {
		r = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 26056
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 122975
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, N+122397, b+32)
	a = m.M
	goto b
W:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aJ + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	goto F
Y:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cR = m.G20
	if aR == cR {
		goto ad
	}
	cS = m.G21
	if aR != cS {
		goto ae
	}
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if aS <= 1073741823 {
		goto af
	}
	U = 0
	e = h
	E = 0
n:
	a0 = b + 60
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	d = a1
	f = U
a:
	if E != 0 {
		goto ag
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = m.G20
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cV != cW {
		goto ah
	}
	if a2 <= f {
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(cX+f<<2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if a3 < 1073741824 {
		as = aq
		a5 = a3
		goto I
	}
	V = aq
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	c = V
	n = f + 1
ai:
	if d == 0 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	au = c1
aj:
	s = *(*int32)(unsafe.Add(a, uint32(au)))
	if s == 0 {
		goto ak
	}
	c2 = m.G5
	if s != c2 {
		goto al
	}
ak:
	be = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if be != 0 {
		au = be
		goto aj
	}
	av = 0
	t = av
	g = av
	i = av
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = m.G43
	if c4 != c5 {
		W = -2147483647
		X = a0
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bi {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bi + 1
ao:
	bj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bj {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bj + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	az = 2
	aA = b + 56
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		W = az
		X = aA
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		W = az
		X = aA
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	W = az
	X = aA
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Z = Fn13193(m, Y, X, W)
	a = m.M
	if G == 0 {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
K:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	if Z == bq {
		goto aq
	}
	br = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < br {
		goto L
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bs
	if bs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
L:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	if g == bt {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto r
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if t == 0 {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		goto s
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bx
	if bx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if i == 0 {
		d = c
		f = n
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		d = c
		f = n
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		d = c
		f = n
		goto a
	}
M:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = c
	f = n
	goto a
g:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai == 0 {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cn {
		goto t
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = co
	if co != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
t:
	if y == 0 {
		J = x
		p = z
		K = A
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cp {
		J = x
		p = z
		K = A
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cq
	if cq != 0 {
		J = x
		p = z
		K = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	J = x
	p = z
	K = A
	goto e
N:
	if 1073741823 < ap {
		U = R
		e = S
		E = T
		goto n
	}
	aZ = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		U = R
		e = S
		E = T
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	U = R
	e = S
	E = T
	goto n
ae:
	aV = 0
	aW = 333
	Q = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if Q != 0 {
		goto ar
	}
	aX = 0
	x = aX
	y = aX
	z = aV
	A = aW
	goto g
af:
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	aU = 0
	ap = aT
	R = aU
	S = h
	T = aU
	goto N
ar:
	cT = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cT)+112))
	if aY == 0 {
		x = 0
		y = Q
		z = aV
		A = aW
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = cU
	R = -1
	S = Q
	T = aY
	goto N
f:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto O
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	a9 = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ba {
		C = a9
		D = d
		goto H
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba + 1
	C = bb
	D = d
	goto H
ag:
	at = m.T0[E].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	if at != 0 {
		c = at
		n = f
		goto ai
	}
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto f
	}
	cY = m.G22
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = Fn13226(m, a6, cZ)
	a = m.M
	if c0 != 0 {
		goto as
	}
	x = d
	y = e
	z = 0
	A = 333
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(as))) = a5 + 1
	V = as
	goto J
ah:
	if a2 <= f {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e+16+f<<2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a4 {
		V = ar
		goto J
	}
	as = ar
	a5 = a4
	goto I
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
al:
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bf {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bf + 1
at:
	aw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bg {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bg + 1
au:
	c3 = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	t = s
	g = aw
	i = c3
	goto am
aq:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bA = *(*int32)(unsafe.Add(a, uint32(F)+88))
	c6 = m.G11
	aa = 335
	if bA == j {
		v = j
		w = aa
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c6)))
	if u == o {
		goto u
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(c7)+84))
	if bB&67108864 == 0 {
		goto av
	}
	c8 = Fn13392(m, u, o)
	a = m.M
	aE = c8
P:
	if aE == 0 {
		v = j
		w = aa
		goto c
	}
u:
	ab = m.G1
	Fn13203(m, ab+26024, 335, ab+2479)
	a = m.M
	Fn13334(m, F, b+76, b+68, b+72)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[186])))
	aF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[187])))
	dh = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dg, aF, dh)
	a = m.M
	if H == 0 {
		goto aw
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		k = H
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bG + 1
	k = H
Q:
	dl = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[188])))
	dm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bK == 0 {
		goto ax
	}
	dn = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, k, bJ)
	a = m.M
	l = dn
ay:
	bL = 337
	if l != 0 {
		goto az
	}
	v = k
	w = bL
c:
	cg = *(*int32)(unsafe.Add(a, uint32(F)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = t
	if ah == 0 {
		goto v
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ch {
		goto v
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ci
	if ci != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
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
	if i == 0 {
		goto x
	}
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cl {
		goto x
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cm
	if cm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	x = c
	y = e
	z = v
	A = w
	goto g
av:
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+84))
	if -1 < da {
		goto h
	}
	if -1 < bB {
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if db&1073741824 == 0 {
		goto h
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if dc&64 == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if aB == 0 {
		goto aA
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if bC < 1 {
		v = j
		w = aa
		goto c
	}
	aC = aB + 16
	bD = bC
aB:
	dd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dd == o {
		goto u
	}
	bE = bD + -1
	if bE == 0 {
		v = j
		w = aa
		goto c
	}
	aC = aC + 4
	bD = bE
	goto aB
h:
	df = m.Env.PyErr_GivenExceptionMatches(m, u, o)
	a = m.M
	aE = df
	goto P
aA:
	aD = u
aC:
	if aD == 0 {
		goto aD
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aD)+128))
	if bF != o {
		aD = bF
		goto aC
	}
	goto u
aD:
	de = m.G14
	aE = base.B2i32(o == de)
	goto P
R:
	v = j
	w = 337
	goto c
aw:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aE
	}
	di = m.G11
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bH, dj)
	a = m.M
	if dk == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bI = Fn13206(m, aF)
	a = m.M
	if bI == 0 {
		goto R
	}
	k = bI
	goto Q
ax:
	do = m.Env.PyObject_GetAttr(m, k, bJ)
	a = m.M
	l = do
	goto ay
az:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		goto S
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	dp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dq = m.G43
	if dp == dq {
		goto aF
	}
	B = 0
	I = l
	bS = -2147483646
	bT = a0
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ds
	ac = Fn13193(m, I, bT, bS)
	a = m.M
	if B == 0 {
		goto y
	}
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bU {
		goto y
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bV
	if bV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	if ac != 0 {
		goto aH
	}
	v = 0
	w = bL
	goto c
aF:
	aG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bO {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bO + 1
aI:
	bP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bP {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bP + 1
aJ:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		goto U
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bR
	if bR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	B = aH
	I = aG
	bS = 3
	bT = b + 56
	goto aG
aH:
	bY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bY {
		goto V
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bZ
	if bZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
V:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		goto z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b0 {
		goto z
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b1
	if b1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
z:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b2
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == b2 {
		goto A
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b3 {
		goto A
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b4
	if b4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == b5 {
		goto B
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b6 {
		goto B
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b7
	if b7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	b8 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = t
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b9
	if ag == b9 {
		goto C
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ca {
		goto C
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cb
	if cb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
C:
	if g == 0 {
		goto D
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cc {
		goto D
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cd
	if cd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if i == 0 {
		d = c
		f = n
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		d = c
		f = n
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		d = c
		f = n
		goto a
	}
	goto M
	goto M
}
