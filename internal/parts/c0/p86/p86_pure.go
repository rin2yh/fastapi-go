//go:build !arm64 && !amd64

package p86

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p85"
	"unsafe"
)

func Fn357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn352(m, a+41, l0, l1, l2)
	return b
}
func Fn615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 87864
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 24710
	cA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto X
	}
	aF = B + 5792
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
	cD = m.Env.PyErr_Format(m, cC, B+98279, b)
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
	Fn393(m, cq+87783, 926, cq+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X + 87864
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X + 24710
	dn = m.G10
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, X+98279, b+80)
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
	Fn393(m, b8+87783, j, b8+1936)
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
	ct = Fn529(m, l3, l1+l2<<2, b+128, ag, b+112, l2, ac, cs+87864, ag)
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
	aF = B + 6863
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
	aM = Fn415(m, al)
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
	dj = Fn558(m)
	a = m.M
	if dj != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR
	bU = m.G1
	if q != 0 {
		goto ay
	}
	bV = 24710
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU + bV
	dk = m.G25
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, bU+49421, b+64)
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
	cT = m.Env.PyErr_Format(m, cS, cQ+98363, b+32)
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
	a9 = 24710
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8 + a9
	cU = m.G25
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, a8+49421, b+48)
	a = m.M
	w = c
	x = e
	y = a7
	z = f
	goto d
aK:
	a9 = 98896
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
	cZ = Fn561(m, cY)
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
	bV = 98896
	goto az
}
func Fn821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cA, b, aA, cB, ac, ad, aB, ae, aC, af, cC, cD, aD, cE, L, aE int32
	var ag, cF, N, cG, cH, cI, O, aF, aG, P, aH, ah, ai, aI, cJ, Q int32
	var aJ, e, d, cK, cL, aK, aL, cM, cN, r, aM, aN, s, cO, aO, aP int32
	var aQ, cP, cQ, cR, R, aR, aS, aT, aU, aV, aW, aX, aY, cS, cT, aZ int32
	var a0, a1, cU, aj, cV, z, a2, a3, cW, cX, cY, a4, t, a5, cZ, c0 int32
	var a6, a7, a8, a9, ba, bb, c1, ak, c2, A, bc, bd, c3, c4, c5, be int32
	var g, c6, c7, al, am, bf, bg, bh, bi, bj, u, k, bk, c8, l, bl int32
	var c, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, c9, da, f int32
	var by, bz, bA, db, dc, dd, de, bB, bC, bD, bE, bF, df, bG, dg, bH int32
	var dh, di, n, bI, bJ, bK, bL, h, dj, bM, dk, bN, dl, dm, j, S int32
	var bO, bP, dn, bQ, do, bR, dp, dq, o, bS, v, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, dr, an, ds, B, b5, b6, dt, du, dv int32
	var b7, w, b8, dw, dx, b9, ca, cb, cc, cd, ce, C, D, E, F, G int32
	var ao, H, ap, aq, ar, as, cf, cg, ch, dy, dz, ci, cj, ck, I, cl int32
	var at, au, av, aw, ax, ay, T, U, V, W, X, cm, cn, J, p, Y int32
	var q, co, cp, cq, cr, cs, az, x, y, ct, cu, Z, cv, i, aa, cw int32
	var cx, ab, cy, cz, K int32
	var dA int64
	_, _, _ = cI, cO, cR
	cA = m.G0
	b = cA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
	dA = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dA
	if l3 == 0 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto j
	}
	if ac == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 48009
	cO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aa
	}
	aO = s + 5792
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 1 {
		goto ac
	}
	aP = 2
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	if l2 < 1 {
		goto ae
	}
	aQ = s + 24710
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	cP = m.G10
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, s+98279, b)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	aT = m.G1
	Fn393(m, aT+47990, 4175, aT+1936)
	a = m.M
	K = 0
e:
	m.G0 = b + 80
	return K
a:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa == 0 {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cw {
		goto l
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cx
	if cx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		K = i
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cy {
		K = i
		goto e
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cz
	if cz != 0 {
		K = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	K = i
	goto e
f:
	cv = m.G1
	Fn393(m, cv+47990, Z, cv+1936)
	a = m.M
	i = 0
	goto a
t:
	Z = 4181
	goto f
g:
	ct = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ct {
		i = y
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cu
	if cu != 0 {
		i = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	i = y
	goto a
h:
	if p == 0 {
		goto m
	}
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < co {
		goto m
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cp
	if cp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cq {
		goto n
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cr
	if cr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	cs = m.G1
	Fn393(m, cs+47990, Y, cs+1936)
	a = m.M
	az = 0
	if J == az {
		i = az
		goto a
	}
	x = J
	y = az
	goto g
u:
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cm {
		J = T
		p = V
		Y = W
		q = X
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cn
	if cn != 0 {
		J = T
		p = V
		Y = W
		q = X
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	J = T
	p = V
	Y = W
	q = X
	goto h
v:
	ay = 0
	T = ay
	U = d
	V = ay
	W = 4182
	X = ay
	goto u
w:
	if au == 0 {
		J = at
		p = av
		Y = aw
		q = ax
		goto h
	}
	T = at
	U = au
	V = av
	W = aw
	X = ax
	goto u
b:
	cl = m.G1
	Fn393(m, cl+47990, I, cl+1936)
	a = m.M
	x = c
	y = 0
	goto g
x:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ci = m.Env.PyObject_VectorcallMethod(m, dz, b+64, int32(-2147483646), int32(0))
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if ci != 0 {
		x = c
		y = ci
		goto g
	}
	I = 4190
	goto b
o:
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cf {
		goto z
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cg
	if cg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	at = ao
	au = ap
	av = aq
	aw = ar
	ax = as
	goto w
c:
	ao = C
	H = D
	ap = E
	aq = 0
	ar = F
	as = G
	goto o
A:
	bb = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[2])))
	ak = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[12])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c1, ak, c2)
	a = m.M
	if A == 0 {
		goto ah
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		g = A
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bc + 1
	g = A
B:
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c7 = m.G43
	if c6 == c7 {
		goto ai
	}
	bj = b + 68
	u = g
	k = 0
	bk = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	c8 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[13])))
	if l != 0 {
		goto ak
	}
	bt = u
	bu = k
al:
	bv = 0
	at = bv
	au = bt
	av = bu
	aw = 4186
	ax = bv
	goto w
am:
	aU = 0
	aV = Fn635(m, e, r)
	a = m.M
	if aU <= aV {
		goto an
	}
	aW = 0
	C = aU
	D = r
	E = aW
	F = 4181
	G = aW
	goto c
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+87)))
	if cL&16 == 0 {
		goto A
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aK + 1
ao:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	r = m.Env.PyObject_VectorcallMethod(m, cN, b+64, int32(-2147483647), aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if r != 0 {
		goto am
	}
	goto t
q:
	switch l2 + -1 {
	case 0:
		ah = 0
		goto D
	case 1:
		goto ap
	default:
		goto Z
	}
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
r:
	af = 0
	cC = m.G1
	cD = Fn529(m, l3, l1+l2<<2, b+64, af, b+56, l2, ac, cC+48009, af)
	a = m.M
	if cD < af {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD != 0 {
		ag = aD
		goto aq
	}
	cE = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[11])))
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aE {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aE + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	ag = L
aq:
	if l2 != 0 {
		e = ag
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cF != 0 {
		e = ag
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 48009
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 98896
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, N+98279, b+32)
	a = m.M
	goto j
s:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aC {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aC + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	goto r
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aB {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aB + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	goto s
D:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aI {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aI + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	if ah != 0 {
		e = ah
		goto i
	}
	cJ = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[11])))
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aJ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	e = Q
	goto i
ap:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aH + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	ah = P
	goto D
aa:
	aO = s + 6863
	goto ab
ac:
	aP = 1
	goto ad
ae:
	aQ = s + 98896
	goto af
an:
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if aV != 0 {
		goto ax
	}
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[17])))
	aZ = m.Env.PySequence_Contains(m, e, cT)
	a = m.M
	if aZ < 0 {
		goto t
	}
	if aZ != 1 {
		goto A
	}
ax:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a0 + 1
ay:
	a1 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[2])))
	aj = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[18])))
	cV = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cU, aj, cV)
	a = m.M
	if z == 0 {
		goto az
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		t = z
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a2 + 1
	t = z
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	a5 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	a6 = m.Env.PyObject_VectorcallMethod(m, c0, b+64, int32(-2147483645), int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	if a6 != 0 {
		i = a6
		goto a
	}
	Z = 4182
	goto f
az:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto aA
	}
	cW = m.G11
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, a3, cX)
	a = m.M
	if cY == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	a4 = Fn415(m, aj)
	a = m.M
	if a4 == 0 {
		goto v
	}
	t = a4
	goto F
ah:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto I
	}
	c3 = m.G11
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, bd, c4)
	a = m.M
	if c5 != 0 {
		goto aB
	}
	Z = 4186
	goto f
I:
	be = Fn415(m, ak)
	a = m.M
	if be != 0 {
		g = be
		goto B
	}
	Z = 4186
	goto f
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ai:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bf {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bf + 1
aC:
	bg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bg {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bg + 1
aD:
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto J
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	bj = b + 64
	u = al
	k = am
	bk = 2
	goto aj
aE:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
aF:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, da, b+64, int32(-2147483647), bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bA = 4187
	if f == 0 {
		I = bA
		goto b
	}
	db = m.G31
	if f == db {
		goto L
	}
	dc = m.G30
	if f == dc {
		goto L
	}
	dd = m.G5
	if f != dd {
		goto aG
	}
L:
	de = m.G31
	bD = base.B2i32(f == de)
aH:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto M
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	if bD == 0 {
		goto x
	}
	df = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[21])))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bH == 0 {
		goto aI
	}
	dh = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, c, bG)
	a = m.M
	n = dh
aJ:
	if n == 0 {
		I = bA
		goto b
	}
	bI = 0
	bJ = m.Env.PyObject_Size(m, n)
	a = m.M
	if bJ != -1 {
		goto aK
	}
	bO = n
	bP = 4187
aL:
	C = c
	D = bO
	E = 0
	F = bP
	G = bI
	goto c
ak:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bl + 1
aM:
	c = m.Env.PyObject_Vectorcall(m, u, bj, bk, l)
	a = m.M
	if k == 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto N
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	if bp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bq {
		goto O
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = br
	if br != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	if c != 0 {
		goto aE
	}
	bs = 0
	bt = bs
	bu = bs
	goto al
aG:
	bB = 0
	bC = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bB <= bC {
		bD = bC
		goto aH
	}
	C = c
	D = f
	E = bB
	F = 4187
	G = 0
	goto c
aI:
	di = m.Env.PyObject_GetAttr(m, c, bG)
	a = m.M
	n = di
	goto aJ
aN:
	dn = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[22])))
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bR == 0 {
		goto aO
	}
	dp = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, d, bQ)
	a = m.M
	o = dp
aP:
	if o == 0 {
		C = c
		D = h
		E = j
		F = S
		G = bI
		goto c
	}
	bS = 0
	v = Fn399(m, j, o, bS)
	a = m.M
	if v != 0 {
		goto aQ
	}
	ao = c
	H = h
	ap = j
	aq = bS
	ar = S
	as = o
	goto o
aK:
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bK {
		goto P
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	if bL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	h = m.Env.PyLong_FromSsize_t(m, bJ)
	a = m.M
	if h == 0 {
		I = 4187
		goto b
	}
	dj = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[23])))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bN == 0 {
		goto aR
	}
	dl = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, d, bM)
	a = m.M
	j = dl
aS:
	S = 4187
	if j != 0 {
		goto aN
	}
	bO = h
	bP = S
	goto aL
aR:
	dm = m.Env.PyObject_GetAttr(m, d, bM)
	a = m.M
	j = dm
	goto aS
aO:
	dq = m.Env.PyObject_GetAttr(m, d, bQ)
	a = m.M
	o = dq
	goto aP
aQ:
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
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
	bX = 0
	bY = Fn680(m, h, v)
	a = m.M
	if !(bX <= bY) {
		ao = c
		H = h
		ap = bX
		aq = v
		ar = S
		as = 0
		goto o
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bZ {
		goto S
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b0
	if b0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	if bY == 0 {
		goto x
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b3 + 1
aT:
	b4 = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[2])))
	an = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[18])))
	ds = *(*int32)(unsafe.Add(a, uint32(an)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, dr, an, ds)
	a = m.M
	if B == 0 {
		goto aU
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b5 {
		w = B
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b5 + 1
	w = B
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	b8 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	b9 = m.Env.PyObject_VectorcallMethod(m, dx, b+64, int32(-2147483645), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	cc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cc {
		goto W
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cd
	if cd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	if b9 != 0 {
		x = c
		y = b9
		goto g
	}
	I = 4188
	goto b
X:
	ce = 0
	C = c
	D = d
	E = ce
	F = 4188
	G = ce
	goto c
aU:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto aV
	}
	dt = m.G11
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_GivenExceptionMatches(m, b6, du)
	a = m.M
	if dv == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	b7 = Fn415(m, an)
	a = m.M
	if b7 == 0 {
		goto X
	}
	w = b7
	goto U
}
func Fn1537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, cA, b, cB, af, ag, aK, ah, cC, cD, v, T, cE, cF, cG, U int32
	var aL, c, cH, aM, cI, aN, cJ, V, cK, cL, cM, aO, aP, cN, y, aQ int32
	var aR, D, cO, cP, aS, cQ, aT, cR, cS, e, aU, aV, aW, W, cT, aX int32
	var cU, aY, cV, cW, d, ai, cX, cY, cZ, c0, aZ, a0, a1, aj, a2, c1 int32
	var ak, c2, E, a3, a4, c3, c4, c5, a5, o, c6, c7, al, am, a6, a7 int32
	var a8, a9, F, z, ba, bb, f, bc, bd, be, bf, bg, bh, c8, an, c9 int32
	var G, bi, bj, da, db, dc, bk, p, dd, bl, de, bm, df, dg, q, bn int32
	var bo, bp, dh, di, ao, ap, bq, br, bs, bt, bu, u, n, bv, bw, dj int32
	var w, bx, r, by, bz, bA, bB, bC, bD, aq, bE, dk, bF, dl, bG, dm int32
	var dn, x, X, bH, bI, do, dp, bJ, H, bK, bL, bM, dq, ar, dr, I int32
	var bN, bO, ds, dt, du, bP, s, dv, bQ, dw, bR, dx, dy, t, bS, bT int32
	var dz, dA, as, at, bU, bV, bW, bX, A, J, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, au, K, av, aw, dB, b7, dC, b8, dD, dE, b9, ax, ay int32
	var az, aA, aB, dF, ca, dG, cb, dH, dI, aC, cc, Y, cd, ce, cf, cg int32
	var ch, Z, ci, aa, ab, ac, ad, cj, ck, aD, aE, aF, aG, B, C, aH int32
	var aI, cl, g, h, i, j, k, l, cm, L, N, O, P, Q, R, cn int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, ae, cx, cy, cz, S int32
	var dJ int64
	_, _ = cG, cM
	aJ = 0
	cA = m.G0
	b = cA - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	cB = m.G1
	dJ = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dJ
	if l3 == aJ {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto b
	}
	if af == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 83469
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 98896
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, V+98279, b)
	a = m.M
b:
	cz = m.G1
	Fn1375(m, cz+83444, 278, cz+2201)
	a = m.M
	S = 0
d:
	m.G0 = b + 80
	return S
t:
	if y != 0 {
		goto R
	}
	aV = 0
	aW = 282
S:
	W = 0
	g = W
	h = aV
	i = W
	j = W
	k = aW
	l = W
a:
	cm = m.G1
	Fn1375(m, cm+83444, k, cm+2201)
	a = m.M
	L = g
	N = h
	O = i
	P = j
	Q = 0
	R = l
T:
	if P == 0 {
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cn {
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = co
	if co != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
e:
	if L == 0 {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cp {
		goto f
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cq
	if cq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
f:
	if O == 0 {
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cr {
		goto g
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cs
	if cs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	if R == 0 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ct {
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cu
	if cu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	if N == 0 {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cv {
		goto i
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cw
	if cw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae == 0 {
		S = Q
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cx {
		S = Q
		goto d
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cy
	if cy != 0 {
		S = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	S = Q
	goto d
U:
	cN = m.Env.PyObject_GetAttr(m, c, aM)
	a = m.M
	y = cN
	goto t
V:
	if v == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
j:
	cH = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[26])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aN == 0 {
		goto U
	}
	cJ = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, aM)
	a = m.M
	y = cJ
	goto t
r:
	if l2 != 1 {
		goto Q
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aL {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aL + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	c = U
	goto j
s:
	ah = 0
	cC = m.G1
	cD = Fn1500(m, l3, l1+l2<<2, b+64, ah, b+60, l2, af, cC+83469, ah)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cD < ah {
		goto V
	}
	if l2 != 0 {
		c = v
		goto j
	}
	if v != 0 {
		c = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 83469
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 98896
	cE = m.G10
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, T+98279, b+32)
	a = m.M
	goto b
P:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aK {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aK + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto s
k:
	cl = 0
	g = d
	h = aH
	i = cl
	j = e
	k = aI
	l = cl
	goto a
u:
	aH = 0
	aI = 287
	goto k
c:
	g = d
	h = B
	i = f
	j = e
	k = C
	l = 0
	goto a
v:
	B = bg
	C = 288
	goto c
l:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	g = d
	h = aE
	i = f
	j = e
	k = aF
	l = aG
	goto a
w:
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		g = d
		h = ab
		i = f
		j = e
		k = ac
		l = ad
		goto a
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		g = d
		h = ab
		i = f
		j = e
		k = ac
		l = ad
		goto a
	}
	aD = aa
	aE = ab
	aF = ac
	aG = ad
	goto l
m:
	g = d
	h = H
	i = f
	j = e
	k = 290
	l = x
	goto a
Y:
	g = d
	h = aw
	i = au
	j = K
	k = 292
	l = av
	goto a
Z:
	if n == 0 {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto n
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	if cf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	cg = *(*int32)(unsafe.Add(a, uint32(u)))
	if cg <= 1073741823 {
		goto aa
	}
	B = 0
	C = 288
	goto c
ab:
	if 1073741823 < X {
		B = aq
		C = bE
		goto c
	}
	cc = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cc
	Y = 0
	cd = 288
	if cc == Y {
		aD = r
		aE = Y
		aF = cd
		aG = Y
		goto l
	}
	B = Y
	C = cd
	goto c
x:
	dF = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[26])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if cb == 0 {
		goto ac
	}
	dH = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	aC = dH
ad:
	if aC == 0 {
		goto ae
	}
	L = ax
	N = ay
	O = az
	P = aA
	Q = aC
	R = aB
	goto T
af:
	cT = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[28])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if aY == 0 {
		goto ag
	}
	cV = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	d = cV
ah:
	if d != 0 {
		goto ai
	}
	ai = 0
	g = ai
	h = aU
	i = ai
	j = e
	k = 284
	l = ai
	goto a
R:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	D = 0
	cO = m.G5
	if y != cO {
		ax = D
		ay = D
		az = D
		aA = D
		aB = D
		goto x
	}
	cP = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[27])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if aT == 0 {
		goto aj
	}
	cR = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	e = cR
ak:
	aU = 0
	if e != 0 {
		goto af
	}
	aV = aU
	aW = 283
	goto S
aj:
	cS = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	e = cS
	goto ak
ag:
	cW = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	d = cW
	goto ah
ai:
	cX = m.G31
	if d == cX {
		goto z
	}
	cY = m.G30
	if d == cY {
		goto z
	}
	cZ = m.G5
	if d != cZ {
		goto al
	}
z:
	c0 = m.G31
	a1 = base.B2i32(d == c0)
am:
	if a1 != 0 {
		goto an
	}
	aj = 0
	au = aj
	K = e
	av = aj
	aw = aj
ao:
	dB = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[26])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(dC)+76))
	if b8 == 0 {
		goto ap
	}
	dD = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, c, b7, K)
	a = m.M
	b9 = dD
aq:
	if b9 < 0 {
		goto Y
	}
	ax = d
	ay = aw
	az = au
	aA = K
	aB = av
	goto x
al:
	aZ = 0
	a0 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aZ <= a0 {
		a1 = a0
		goto am
	}
	aH = aZ
	aI = 286
	goto k
an:
	a2 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[29])))
	ak = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[30])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c1, ak, c2)
	a = m.M
	if E == 0 {
		goto ar
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		o = E
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a3 + 1
	o = E
A:
	c6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c7 = m.G43
	if c6 == c7 {
		goto as
	}
	F = o
	z = 0
	ba = b + 68
	bb = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	f = Fn1367(m, F, ba, bb)
	a = m.M
	if z == 0 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto B
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	bg = 0
	if f != 0 {
		goto au
	}
	aH = bg
	aI = 287
	goto k
ar:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto av
	}
	c3 = m.G11
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, a4, c4)
	a = m.M
	if c5 == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	a5 = Fn1378(m, ak)
	a = m.M
	if a5 == 0 {
		goto u
	}
	o = a5
	goto A
as:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a6 + 1
aw:
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a7 + 1
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto C
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	F = al
	z = am
	ba = b + 64
	bb = 2
	goto at
au:
	bh = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[29])))
	an = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[31])))
	c9 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, c8, an, c9)
	a = m.M
	if G == 0 {
		goto ay
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		p = G
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bi + 1
	p = G
D:
	dd = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[32])))
	de = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if bm == 0 {
		goto az
	}
	df = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, p, bl)
	a = m.M
	q = df
aA:
	if q != 0 {
		goto aB
	}
	bn = 0
	aa = p
	ab = bn
	ac = 288
	ad = bn
	goto w
ay:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto aC
	}
	da = m.G11
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bj, db)
	a = m.M
	if dc == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	bk = Fn1378(m, an)
	a = m.M
	if bk == 0 {
		goto v
	}
	p = bk
	goto D
az:
	dg = m.Env.PyObject_GetAttr(m, p, bl)
	a = m.M
	q = dg
	goto aA
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	dh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	di = m.G43
	if dh == di {
		goto aD
	}
	bu = b + 68
	u = q
	n = 0
	bv = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	bw = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dj
	w = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[34])))
	if w == 0 {
		goto Z
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bx {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bx + 1
aF:
	r = m.Env.PyObject_Vectorcall(m, u, bu, bv, w)
	a = m.M
	if n == 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto F
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	aq = 0
	bE = 288
	if r == aq {
		B = aq
		C = bE
		goto c
	}
	dk = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[35])))
	dl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bG == 0 {
		goto aG
	}
	dm = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, r, bF)
	a = m.M
	x = dm
aH:
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if x == 0 {
		goto ab
	}
	if 1073741823 < X {
		goto H
	}
	bH = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	if bH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bI + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bJ = 0
	H = m.Env.PyObject_VectorcallMethod(m, dp, b+64, int32(-2147483646), bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bK {
		goto I
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bL
	if bL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if H != 0 {
		goto aJ
	}
	g = d
	h = bJ
	i = f
	j = e
	k = 289
	l = x
	goto a
aD:
	ao = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bq {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bq + 1
aK:
	br = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < br {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = br + 1
aL:
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto J
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	bu = b + 64
	u = ao
	n = ap
	bv = 2
	goto aE
aG:
	dn = m.Env.PyObject_GetAttr(m, r, bF)
	a = m.M
	x = dn
	goto aH
aJ:
	bM = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[29])))
	ar = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[31])))
	dr = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dq, ar, dr)
	a = m.M
	if I == 0 {
		goto aM
	}
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bN {
		s = I
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bN + 1
	s = I
K:
	dv = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[37])))
	dw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if bR == 0 {
		goto aN
	}
	dx = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, s, bQ)
	a = m.M
	t = dx
aO:
	if t != 0 {
		goto aP
	}
	aa = s
	ab = H
	ac = 290
	ad = x
	goto w
aM:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aQ
	}
	ds = m.G11
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bO, dt)
	a = m.M
	if du == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bP = Fn1378(m, ar)
	a = m.M
	if bP == 0 {
		goto m
	}
	s = bP
	goto K
aN:
	dy = m.Env.PyObject_GetAttr(m, s, bQ)
	a = m.M
	t = dy
	goto aO
aP:
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bS {
		goto L
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bT
	if bT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	dz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dA = m.G43
	if dz == dA {
		goto aR
	}
	A = 0
	J = t
	bY = b + 68
	bZ = -2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	b0 = Fn1367(m, J, bY, bZ)
	a = m.M
	if A == 0 {
		goto q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b1 {
		goto q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b2
	if b2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	b3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b3 {
		goto M
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	if b0 == 0 {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto N
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	au = f
	K = b0
	av = x
	aw = H
	goto ao
aR:
	as = *(*int32)(unsafe.Add(a, uint32(t)+8))
	at = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bU {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bU + 1
aT:
	bV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bV + 1
aU:
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto O
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	A = at
	J = as
	bY = b + 64
	bZ = 2
	goto aS
ap:
	dE = m.Env.PyObject_SetAttr(m, c, b7, K)
	a = m.M
	b9 = dE
	goto aq
ac:
	dI = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	aC = dI
	goto ad
ae:
	g = ax
	h = ay
	i = az
	j = aA
	k = 294
	l = aB
	goto a
aa:
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ch
	Z = 0
	ci = 288
	if ch == Z {
		aD = u
		aE = Z
		aF = ci
		aG = Z
		goto l
	}
	B = Z
	C = ci
	goto c
}
func Fn1806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cC, b, aE, cD, an, ao, aF, ap, aG, aq, cE, cF, aH, cG, T, aI int32
	var ar, cH, U, cI, cJ, cK, V, aJ, aK, W, aL, as, at, aM, cL, X int32
	var aN, y, aO, E, cM, au, cN, F, aP, z, cO, aQ, aR, aS, cP, cQ int32
	var cR, Y, aT, aU, aV, aW, cS, cT, cU, aX, o, cV, cW, av, aw, aY int32
	var aZ, a0, a1, A, a2, G, a3, a4, i, a5, a6, a7, a8, a9, cX, cY int32
	var ba, bb, bc, bd, be, Z, bf, cZ, bg, c0, ax, aa, ab, ac, bh, ad int32
	var e, H, bi, f, h, d, c1, c2, bj, c3, ay, bk, az, bl, bm, aA int32
	var aB, bn, bo, c4, c5, c6, bp, bq, br, c, p, bs, bt, bu, c7, aC int32
	var c8, I, bv, bw, c9, da, db, bx, q, by, bz, bA, bB, ae, dc, dd int32
	var bC, bD, de, bE, df, bF, dg, dh, r, di, dj, bG, bH, bI, bJ, af int32
	var dk, dl, bK, bL, s, t, bM, bN, dm, bO, dn, bP, do, dp, bQ, bR int32
	var bS, dq, bT, dr, bU, ds, dt, u, du, dv, bV, bW, bX, bY, ag, dw int32
	var dx, bZ, b0, g, b1, b2, b3, b4, b5, b6, b7, v, dy, b8, dz, b9 int32
	var dA, dB, ca, cb, cc, w, x, cd, ce, dC, cf, dD, cg, dE, dF, ch int32
	var J, aD, ci, cj, ck, cl, cm, cn, K, L, N, O, ah, ai, aj, ak int32
	var co, cp, j, k, l, n, cq, cr, cs, P, Q, R, ct, B, C, D int32
	var cu, cv, cw, cx, al, cy, cz, am, cA, cB, S int32
	var dG int64
	_, _, _ = cK, cO, cR
	cC = m.G0
	b = cC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aE = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cD
	dG = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dG
	if l3 == 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto j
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
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 39237
	cO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto X
	}
	aQ = z + 5792
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	if l2 < 1 {
		goto Z
	}
	aR = 2
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	if l2 < 1 {
		goto ab
	}
	aS = z + 24710
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	cP = m.G10
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, z+98279, b)
	a = m.M
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	aV = m.G1
	Fn1639(m, aV+39233, 281, aV+787)
	a = m.M
	S = 0
e:
	m.G0 = b + 80
	return S
l:
	if B == 0 {
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cu {
		goto m
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cv
	if cv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	if D == 0 {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cw {
		goto n
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cx
	if cx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == 0 {
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cy {
		goto o
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cz
	if cz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am == 0 {
		S = C
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cA {
		S = C
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cB
	if cB != 0 {
		S = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	S = C
	goto e
c:
	ct = m.G1
	Fn1639(m, ct+39233, Q, ct+787)
	a = m.M
	B = P
	C = 0
	D = R
	goto l
p:
	cs = 0
	P = cs
	Q = 287
	R = cs
	goto c
q:
	cV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cW = m.G43
	if cV == cW {
		goto ad
	}
	A = 0
	a2 = b + 60
	G = o
	a3 = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	a4 = 0
	i = Fn1637(m, G, a2, a3, a4)
	a = m.M
	if A == a4 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	if i == 0 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cX = m.G20
	if a9 == cX {
		goto af
	}
	cY = m.G21
	if a9 != cY {
		goto ag
	}
af:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if ba <= 1073741823 {
		goto ah
	}
	ad = 0
	e = i
	H = 0
s:
	bi = 0
	f = bi
	h = ad
	d = bi
b:
	if H != 0 {
		goto ai
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c2 = m.G20
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c1 != c2 {
		goto aj
	}
	if bj <= h {
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c3+h<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bk < 1073741824 {
		bm = bk
		aA = ay
		goto A
	}
	aB = ay
B:
	c = aB
	p = h + 1
ak:
	if f == 0 {
		goto t
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bu = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[40])))
	aC = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[41])))
	c8 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, c7, aC, c8)
	a = m.M
	if I == 0 {
		goto al
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		q = I
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bv + 1
	q = I
C:
	by = m.Env.PyObject_IsInstance(m, c, q)
	a = m.M
	if by != -1 {
		goto am
	}
	K = q
	L = 290
	N = d
g:
	O = K
	ah = c
	ai = L
	aj = e
	ak = N
D:
	co = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < co {
		goto E
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cp
	if cp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
E:
	if aj == 0 {
		P = ah
		Q = ai
		R = ak
		goto c
	}
	j = ah
	k = ai
	l = aj
	n = ak
a:
	cq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cq {
		P = j
		Q = k
		R = n
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cr
	if cr != 0 {
		P = j
		Q = k
		R = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	P = j
	Q = k
	R = n
	goto c
an:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto ao
	}
	cS = m.G11
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aW, cT)
	a = m.M
	if cU == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aX = Fn1646(m, au)
	a = m.M
	if aX == 0 {
		goto p
	}
	o = aX
	goto q
h:
	aO = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cM = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[40])))
	au = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[42])))
	cN = *(*int32)(unsafe.Add(a, uint32(au)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cM, au, cN)
	a = m.M
	if F == 0 {
		goto an
	}
	aP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aP {
		o = F
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aP + 1
	o = F
	goto q
w:
	switch l2 + -1 {
	case 0:
		as = 0
		goto F
	case 1:
		goto ap
	default:
		goto W
	}
j:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aK
	if aK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
x:
	aq = 0
	cE = m.G1
	cF = Fn1757(m, l3, l1+l2<<2, b+56, aq, b+72, l2, an, cE+39237, aq)
	a = m.M
	if cF < aq {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aH != 0 {
		ar = aH
		goto aq
	}
	cG = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[43])))
	aI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aI {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aI + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	ar = T
aq:
	if l2 != 0 {
		y = ar
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cH != 0 {
		y = ar
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 39237
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 98896
	cI = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, U+98279, b+32)
	a = m.M
	goto j
y:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aG {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aG + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	goto x
V:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aF {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aF + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	goto y
F:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aM {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aM + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	if as != 0 {
		y = as
		goto h
	}
	cL = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[43])))
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aN + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	y = X
	goto h
ap:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aL {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aL + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	as = W
	goto F
X:
	aQ = z + 6863
	goto Y
Z:
	aR = 1
	goto aa
ab:
	aS = z + 98896
	goto ac
ad:
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aY {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aY + 1
ax:
	aZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aZ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aZ + 1
ay:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto G
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	A = aw
	a2 = b + 56
	G = av
	a3 = 2
	goto ae
H:
	j = c
	k = 290
	l = e
	n = d
	goto a
I:
	if 1073741823 < ax {
		ad = aa
		e = ab
		H = ac
		goto s
	}
	bh = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		ad = aa
		e = ab
		H = ac
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ad = aa
	e = ab
	H = ac
	goto s
ag:
	bd = 0
	be = 287
	Z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if Z != 0 {
		goto az
	}
	bf = 0
	O = i
	ah = bf
	ai = be
	aj = bf
	ak = bd
	goto D
ah:
	bb = ba + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	bc = 0
	ax = bb
	aa = bc
	ab = i
	ac = bc
	goto I
az:
	cZ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cZ)+112))
	if bg == 0 {
		O = i
		ah = 0
		ai = be
		aj = Z
		ak = bd
		goto D
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = c0
	aa = -1
	ab = Z
	ac = bg
	goto I
f:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		B = f
		C = E
		D = d
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = br + 1
	B = f
	C = E
	D = d
	goto l
ai:
	bn = m.T0[H].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bn != 0 {
		c = bn
		p = h
		goto ak
	}
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto f
	}
	c4 = m.G22
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = Fn1661(m, bo, c5)
	a = m.M
	if c6 != 0 {
		goto aA
	}
	j = f
	k = 287
	l = e
	n = d
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bm + 1
	aB = aA
	goto B
aj:
	if bj <= h {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(e+16+h<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bl {
		aB = az
		goto B
	}
	bm = bl
	aA = az
	goto A
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
al:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto aB
	}
	c9 = m.G11
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, bw, da)
	a = m.M
	if db == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bx = Fn1646(m, aC)
	a = m.M
	if bx == 0 {
		goto H
	}
	q = bx
	goto C
am:
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		goto K
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	if by == 0 {
		goto aC
	}
	bB = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[44])))
	dc = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[45])))
	dd = m.Env.PyObject_GetOptionalAttr(m, c, dc, b+56)
	a = m.M
	if dd != 0 {
		goto aD
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bC {
		w = ae
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bC + 1
	w = ae
L:
	x = Fn1773(m, w, y, 0)
	a = m.M
	if x != 0 {
		goto aE
	}
	K = w
	L = 291
	N = d
	goto g
M:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	f = c
	h = p
	d = cn
	goto b
aF:
	ck = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ck {
		f = c
		h = p
		goto b
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cl
	if cl != 0 {
		f = c
		h = p
		goto b
	}
	cm = x
	cn = d
	goto M
u:
	ci = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ci {
		goto N
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cj
	if cj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	j = c
	k = aD
	l = e
	n = d
	goto a
aC:
	de = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[46])))
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bF == 0 {
		goto aG
	}
	dg = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	r = dg
aH:
	if r != 0 {
		goto aI
	}
	j = c
	k = 294
	l = e
	n = d
	goto a
aD:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bD != 0 {
		w = bD
		goto L
	}
	j = c
	k = 291
	l = e
	n = d
	goto a
aG:
	dh = m.Env.PyObject_GetAttr(m, c, bE)
	a = m.M
	r = dh
	goto aH
aI:
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[45])))
	bG = m.Env.PySequence_Contains(m, r, dj)
	a = m.M
	if !(0 <= bG) {
		J = r
		aD = 294
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	if bG != 1 {
		goto i
	}
	bJ = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[44])))
	dk = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[45])))
	dl = m.Env.PyObject_GetOptionalAttr(m, c, dk, b+56)
	a = m.M
	if dl != 0 {
		goto aJ
	}
	bK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bK {
		s = af
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bK + 1
	s = af
P:
	t = Fn1773(m, s, y, 0)
	a = m.M
	if t != 0 {
		goto aK
	}
	J = s
	aD = 295
	goto u
i:
	dq = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[46])))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bU == 0 {
		goto aL
	}
	ds = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	u = ds
aM:
	if u != 0 {
		goto aN
	}
	j = c
	k = 297
	l = e
	n = d
	goto a
aJ:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bL != 0 {
		s = bL
		goto P
	}
	j = c
	k = 295
	l = e
	n = d
	goto a
aK:
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bM {
		goto Q
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	if bN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	dm = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[45])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dn)+76))
	if bP == 0 {
		goto aO
	}
	do = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, c, bO, t)
	a = m.M
	bQ = do
aP:
	if 0 <= bQ {
		goto aQ
	}
	K = t
	L = 295
	N = d
	goto g
aO:
	dp = m.Env.PyObject_SetAttr(m, c, bO, t)
	a = m.M
	bQ = dp
	goto aP
aQ:
	bR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bR {
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bS
	if bS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto i
aL:
	dt = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	u = dt
	goto aM
aN:
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[47])))
	bV = m.Env.PySequence_Contains(m, u, dv)
	a = m.M
	if !(0 <= bV) {
		K = u
		L = 297
		N = d
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
R:
	if bV != 1 {
		f = c
		h = p
		goto b
	}
	bY = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[44])))
	dw = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[47])))
	dx = m.Env.PyObject_GetOptionalAttr(m, c, dw, b+56)
	a = m.M
	if dx != 0 {
		goto aR
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bZ {
		g = ag
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bZ + 1
	g = ag
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b1 + 1
aS:
	if d == 0 {
		goto v
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto v
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b6 = m.G5
	if g == b6 {
		f = c
		h = p
		d = b6
		goto b
	}
aT:
	v = Fn1773(m, g, y, 0)
	a = m.M
	if v != 0 {
		goto aU
	}
	j = c
	k = 300
	l = e
	n = g
	goto a
aR:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b0 != 0 {
		g = b0
		goto S
	}
	j = c
	k = 298
	l = e
	n = d
	goto a
T:
	b7 = m.G5
	if g == b7 {
		f = c
		h = p
		d = b7
		goto b
	}
	goto aT
aU:
	dy = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[47])))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(dz)+76))
	if b9 == 0 {
		goto aV
	}
	dA = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, c, b8, v)
	a = m.M
	ca = dA
aW:
	if 0 <= ca {
		goto aX
	}
	K = v
	L = 300
	N = g
	goto g
aV:
	dB = m.Env.PyObject_SetAttr(m, c, b8, v)
	a = m.M
	ca = dB
	goto aW
aX:
	cb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cb {
		f = c
		h = p
		d = g
		goto b
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cc
	if cc != 0 {
		f = c
		h = p
		d = g
		goto b
	}
	cm = v
	cn = g
	goto M
aE:
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	dC = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[45])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(dD)+76))
	if cg == 0 {
		goto aY
	}
	dE = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, c, cf, x)
	a = m.M
	ch = dE
aZ:
	if 0 <= ch {
		goto aF
	}
	J = x
	aD = 291
	goto u
aY:
	dF = m.Env.PyObject_SetAttr(m, c, cf, x)
	a = m.M
	ch = dF
	goto aZ
}
func Fn2295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	dk = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[49])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 24710
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, B+98279, b)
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
	Fn1958(m, bX+81064, 210, bX+1003)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 24710
	dh = m.G10
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, J+98279, b+32)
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
	cc = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[50])))
	W = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[51])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[52])))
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
	Fn1958(m, bN+81064, e, bN+1003)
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
	b6 = Fn2256(m, l3, ad, b+56, S, b+72, l2, A, b5+81865, S)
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
	b1 = Fn2256(m, l3, ad, b+56, P, b+72, l2, A, b0+81865, P)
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
	aq = Fn1978(m, W)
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
	bn = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[53])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[54])))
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
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[55])))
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
	by = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[56])))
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
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cm
	ax = 212
	cn = m.G10
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	v = Fn1968(m, co, b+60, -2147483647, X)
	a = m.M
	if v == X {
		e = ax
		goto a
	}
	Y = 0
	Fn2007(m, v, Y, Y, Y)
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
	aB = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[53])))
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
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[58])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[59])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[60])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[61])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[62])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[63])))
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
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[64])))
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
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[65])))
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
	be = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[63])))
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
	bD = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[56])))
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
func Fn2424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	base.MemoryCopy(m, b+64, ci+651152, int32(68))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 42017
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	dr = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto s
	}
	bA = o + 5792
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
	du = m.Env.PyErr_Format(m, dt, o+98279, b)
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
	Fn1958(m, cf+41983, 1065, cf+1003)
	a = m.M
	cg = 0
x:
	m.G0 = b + 208
	return cg
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 42017
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 24710
	dE = m.G10
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, I+98279, b+32)
	a = m.M
	J = s
	goto c
a:
	bC = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[67])))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+164))
	al = *(*int32)(unsafe.Add(a, uint32(b)+160))
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	an = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[68])))
	if bD < 1 {
		goto m
	}
	dv = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if dv != 136 {
		goto m
	}
	bE = m.G1
	bF = bD + -1
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[68]))) = bF
	F = *(*int32)(unsafe.Add(a, uint32(bE+787972+bF<<2)+uint32(_consts[74])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[69])))
	dA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[70])))
	dB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[71])))
	dC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[72])))
	dD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	G = Fn2282(m, dz, dy+1071, dA, c, dB, dC, dD)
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
	ck = Fn2256(m, l3, l1+l2<<2, b+64, R, b+144, l2, L, cj+42017, R)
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
	S = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[66])))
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
	T = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[66])))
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
	t = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[66])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[66])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[66])))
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
	D = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[66])))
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
	bA = o + 6863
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
	Fn1958(m, b2+41983, 1065, b2+1003)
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
func Fn4955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4723(m, l0)
	a = m.M
	goto d
a:
	do = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if do == 0 {
		goto b
	}
	b1 = m.G1
	Fn4925(m)
	a = m.M
	Fn4709(m, b1+38155, d, b1+1425)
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
	G = Fn4697(m, F, bM, bL, ag)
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
	bS = Fn4924(m, l0, G, b+44)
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
	Fn4912(m, q, b+28, b+24, b+20)
	a = m.M
	Fn4888(m, q, b+40, b+36, b+32)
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
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[81])))
	N = m.Env.PyObject_VectorcallMethod(m, c8, b, int32(-2147483647), ac)
	a = m.M
	Fn4672(m, L)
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
	Fn4707(m, q, c9, da, db)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	de = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn4719(m, q, dc, dd, de)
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
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[81])))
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
	at = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[78])))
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
	R = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[77])))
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
	m.Env.PyErr_SetString(m, b8, b6+64609)
	a = m.M
	c = l1
	d = aj
	goto a
af:
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[75])))
	ak = Fn4934(m, ca, cb)
	a = m.M
	if !(0 <= ak) {
		c = l1
		d = 712
		goto a
	}
	cc = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[76])))
	if ak == 0 {
		goto ad
	}
	cd = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[82])))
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
	ao = Fn4712(m, Q)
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
	ar = Fn4712(m, R)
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
	f = Fn4697(m, y, aB, aC, aD)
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
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cz
	I = 717
	cA = m.G25
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	z = Fn4697(m, cB, b+4, -2147483647, U)
	a = m.M
	if z == U {
		c = l1
		d = I
		goto a
	}
	V = 0
	Fn4743(m, z, V, V, V)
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
	aU = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[80])))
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
	o = Fn4697(m, B, a1, a2, Z)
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
	cC = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[76])))
	W = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[79])))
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
	aR = Fn4712(m, W)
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
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[84])))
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
	cP = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[76])))
	aa = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[85])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[86])))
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
	bg = Fn4712(m, aa)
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
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[87])))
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
	bq = Fn4924(m, l0, c3, b+44)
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
	Fn4733(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto d
Y:
	df = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn4707(m, q, df, dg, dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4672(m, di)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4672(m, dj)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn4672(m, dk)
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
func Fn5696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cC = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	dL = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[89])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 89170
	cJ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto U
	}
	a0 = w + 5792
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
	a2 = w + 24710
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, w+98279, b)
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
	Fn5456(m, a5+89013, 924, a5+939)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[90])))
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
	Fn5456(m, cu+89013, ah, cu+939)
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
	Fn5456(m, aZ+89013, 925, aZ+939)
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
	cE = Fn5575(m, l3, l1+l2<<2, b+64, ao, b+56, l2, al, cD+89170, ao)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 89170
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 98896
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, T+98279, b+32)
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
	a0 = w + 6863
	goto V
W:
	a1 = 1
	goto X
Y:
	a2 = w + 98896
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
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[91])))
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
	bC = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[92])))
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
	o = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[93])))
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
	dH = m.G69
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dI
	dJ = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[94])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[95])))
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
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[96])))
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
	m.Env.PyErr_SetString(m, dt, dr+15873)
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
func Fn6402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dt = *(*int64)(unsafe.Add(a, uint32(cE)+uint32(_consts[97])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 21798
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 98896
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, P+98279, b)
	a = m.M
b:
	cC = m.G1
	Fn6214(m, cC+21766, 332, cC+2050)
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
	Fn6214(m, cx+21766, K, cx+2050)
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
	aM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[98])))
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
	cG = Fn6335(m, l3, l1+l2<<2, b+56, b+52, l2, am, cF+21798, aK)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 21798
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 98896
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, N+98279, b+32)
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
	Z = Fn6204(m, Y, X, W)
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
	c0 = Fn6237(m, a6, cZ)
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
	c8 = Fn6403(m, u, o)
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
	Fn6214(m, ab+21766, 335, ab+2050)
	a = m.M
	Fn6345(m, F, b+76, b+68, b+72)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[99])))
	aF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[100])))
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
	bJ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[101])))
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
	bI = Fn6217(m, aF)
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
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ds
	ac = Fn6204(m, I, bT, bS)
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
func Fn6552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, b, aa, cu, J, aA, ab, aB, ac, aC, ad, aD, ae, aE, af, cv int32
	var cw, ag, aF, ah, aG, ai, aH, aj, aI, K, cx, cy, cz, ak, cA, cB int32
	var aJ, aK, al, aL, am, cC, aM, aN, an, u, v, cD, cE, cF, cG, aO int32
	var aP, aQ, cH, cI, cJ, ao, cK, ap, cL, z, aR, aS, cM, cN, cO, aT int32
	var i, cP, aU, cQ, aV, cR, cS, f, aW, aX, aY, cT, aZ, cU, a0, cV int32
	var cW, g, cX, cY, aq, ar, a1, a2, a3, a4, a5, j, h, a6, cZ, c0 int32
	var r, a7, c, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, c1, c2, bi int32
	var bj, L, bk, c3, bl, as, bm, bn, A, c4, c5, c6, c7, bo, bp, c8 int32
	var c9, da, N, bq, at, br, bs, au, bt, B, C, bu, bv, d, bw, bx int32
	var db, av, l, D, dc, dd, by, bz, bA, bB, bC, k, e, de, df, dg int32
	var n, dh, di, aw, ax, bD, bE, bF, bG, E, bH, ay, bI, F, bJ, bK int32
	var bL, bM, bN, dj, bO, bP, G, bQ, bR, o, p, q, bS, bT, O, az int32
	var bU, w, bV, bW, bX, bY, bZ, b0, dk, b1, b2, dl, dm, dn, x, y int32
	var P, Q, b3, b4, s, b5, b6, b7, b8, b9, ca, t, R, cb, cc, S int32
	var cd, ce, T, cf, cg, U, ch, ci, H, V, do, dp, dq, W, cj, ck int32
	var X, cl, cm, Y, cn, co, Z, cp, cq, cr, I int32
	var cs, dr, ds int64
	_, _, _, _, _ = cz, c7, da, dn, dq
	ct = m.G0
	b = ct - 160
	m.G0 = b
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	aa = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cu
	dr = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ds
	if l3 == 0 {
		goto w
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto w
	}
	aA = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 46637
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + 24710
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, K+98279, b+48)
	a = m.M
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cl {
		goto m
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cm
	if cm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Y == 0 {
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cn {
		goto n
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = co
	if co != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Z == 0 {
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cp {
		goto o
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cq
	if cq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	cr = m.G1
	Fn6457(m, cr+46601, 225, cr+2252)
	a = m.M
	I = 0
f:
	m.G0 = b + 160
	return I
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W == 0 {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cj {
		goto e
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ck
	if ck != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 46637
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V + 24710
	do = m.G10
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, V+98279, b+80)
	a = m.M
	goto d
V:
	H = v + 2
	goto a
W:
	H = v + 3
	goto a
g:
	aQ = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cK = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[106])))
	ap = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[107])))
	cL = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cK, ap, cL)
	a = m.M
	if z == 0 {
		goto X
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		i = z
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aR + 1
	i = z
A:
	cP = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[108])))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if aV == 0 {
		goto Y
	}
	cR = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, i, aU)
	a = m.M
	f = cR
Z:
	if f != 0 {
		goto aa
	}
	aW = 0
	o = i
	p = aW
	q = aW
b:
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bS {
		x = p
		y = q
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT != 0 {
		x = p
		y = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	x = p
	y = q
h:
	if y == 0 {
		s = x
		goto p
	}
	P = x
	Q = y
ab:
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b3 {
		s = P
		goto p
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4
	if b4 != 0 {
		s = P
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	s = P
p:
	if s == 0 {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b5 {
		goto q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b6
	if b6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	b7 = m.G1
	Fn6457(m, b7+46601, 226, b7+2252)
	a = m.M
B:
	t = 0
r:
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if R == 0 {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cb {
		goto s
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cc
	if cc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	S = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if S == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cd {
		goto t
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ce
	if ce != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	T = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if T == 0 {
		goto u
	}
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		goto u
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cg
	if cg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
u:
	U = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if U == 0 {
		I = t
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		I = t
		goto f
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ci
	if ci != 0 {
		I = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	I = t
	goto f
C:
	aJ = 0
	aK = (aJ - l2) & 3
	if aK == aJ {
		an = l2
		goto ac
	}
	al = b + 112 + l2<<2
	aL = aK
	am = l2
ad:
	cC = *(*int32)(unsafe.Add(a, uint32(al)))
	if cC == 0 {
		H = am
		goto a
	}
	aM = am + 1
	aN = aL + -1
	if aN != 0 {
		al = al + 4
		aL = aN
		am = aM
		goto ad
	}
	an = aM
ac:
	if uint32(l2+-1) < 3 {
		goto g
	}
	u = b + 112 + an<<2
	v = an
ae:
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	if cD == 0 {
		H = v
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cE != 0 {
		goto af
	}
	H = v + 1
	goto a
S:
	ak = 0
	cA = m.G1
	cB = Fn6503(m, l3, aA, b+128, ak, b+112, l2, J, cA+46637, ak)
	a = m.M
	if cB < ak {
		goto d
	}
	goto C
w:
	if l2 != 4 {
		goto U
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aI {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	goto g
x:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	af = 0
	cv = m.G1
	cw = Fn6503(m, l3, aA, b+128, af, b+112, l2, J, cv+46637, af)
	a = m.M
	if cw < af {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto C
y:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aD {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aD + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	goto x
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	goto y
T:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ab
	goto z
af:
	cF = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cF == 0 {
		goto V
	}
	cG = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cG == 0 {
		goto W
	}
	aO = 4
	aP = v + aO
	if aP != aO {
		u = u + 16
		v = aP
		goto ae
	}
	goto g
c:
	ca = m.G1
	Fn6457(m, ca+46601, 226, ca+2252)
	a = m.M
	goto B
X:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ao
	}
	cM = m.G11
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, aS, cN)
	a = m.M
	if cO == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aT = Fn6459(m, ap)
	a = m.M
	if aT == 0 {
		goto c
	}
	i = aT
	goto A
Y:
	cS = m.Env.PyObject_GetAttr(m, i, aU)
	a = m.M
	f = cS
	goto Z
i:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto c
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
D:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto E
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	b0 = 0
	dk = Fn6521(m)
	a = m.M
	if dk != 0 {
		x = b0
		y = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX
	b1 = m.G1
	if l != 0 {
		goto ap
	}
	b2 = 24710
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b1 + b2
	dl = m.G25
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, b1+49421, b+32)
	a = m.M
	x = b0
	y = l
	goto h
j:
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		t = w
		goto r
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		t = w
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = w
	goto r
F:
	if 1073741823 < az {
		w = O
		goto j
	}
	bU = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		w = O
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	w = O
	goto j
aa:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto G
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	cT = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[109])))
	cU = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if a0 == 0 {
		goto ar
	}
	cV = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, ao, aZ)
	a = m.M
	g = cV
as:
	if g != 0 {
		goto at
	}
	P = 0
	Q = f
	goto ab
ar:
	cW = m.Env.PyObject_GetAttr(m, ao, aZ)
	a = m.M
	g = cW
	goto as
at:
	cX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cY = m.G43
	if cX == cY {
		goto au
	}
	a5 = b + 128 | 4
	j = f
	h = 0
	a6 = -2147483644
av:
	cZ = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	c0 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[110])))
	if r == 0 {
		goto aw
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a7 + 1
ax:
	c = m.Env.PyObject_Vectorcall(m, j, a5, a6, r)
	a = m.M
	if h == 0 {
		goto v
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto H
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bc {
		goto I
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	if c != 0 {
		goto ay
	}
	bg = m.G1
	Fn6457(m, bg+46601, 226, bg+2252)
	a = m.M
	goto B
au:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a1 + 1
az:
	a2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a2 + 1
aA:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto K
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	a5 = b + 128
	j = aq
	h = ar
	a6 = 5
	goto av
aw:
	G = 0
	if h == G {
		o = g
		p = G
		q = j
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bQ {
		o = g
		p = G
		q = j
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bR
	if bR != 0 {
		o = g
		p = G
		q = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = g
	p = G
	q = j
	goto b
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = m.G21
	if bh == c1 {
		goto aB
	}
	c2 = m.G20
	if bh != c2 {
		goto aC
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bi != 2 {
		A = bi
		goto L
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		bl = bj
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bk + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = c3
aD:
	as = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(as)))
	if bm <= 1073741823 {
		bs = bm
		au = as
		bt = L
		goto M
	}
	B = as
	C = L
N:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		k = B
		e = C
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv == 0 {
		bA = B
		bB = c
		bC = C
		goto O
	}
	k = B
	e = C
k:
	de = m.G5
	if k == de {
		goto aE
	}
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[111])))
	n = Fn6447(m, dg)
	a = m.M
	if n == 0 {
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	di = m.G43
	if dh == di {
		goto aF
	}
	E = n
	bH = b + 132
	ay = 0
	bI = -2147483647
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ay
	F = Fn6454(m, E, bH, bI, 0)
	a = m.M
	Fn6436(m, ay)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		goto P
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	if bK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	if F == 0 {
		goto l
	}
	Fn6525(m, F, 0)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bL {
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bM
	if bM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	bN = m.G1
	Fn6457(m, bN+46601, 228, bN+2252)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(e)))
	O = 0
	az = dj
	goto F
O:
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	k = bA
	e = bC
	goto k
aC:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto Q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	db = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(db)+112))
	l = m.T0[av].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if l != 0 {
		goto aH
	}
	bX = 0
	goto D
M:
	*(*int32)(unsafe.Add(a, uint32(au))) = bs + 1
	B = au
	C = bt
	goto N
aI:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bq {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bq + 1
aJ:
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	br = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741824 <= br {
		B = at
		C = N
		goto N
	}
	bs = br
	au = at
	bt = N
	goto M
L:
	if A < 3 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	c4 = m.G1
	c5 = m.G25
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, c4+98363, b)
	a = m.M
	goto i
aB:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bn == 2 {
		goto aI
	}
	A = bn
	goto L
aK:
	if A < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	bo = m.G1
	if A != 0 {
		goto aL
	}
	bp = 24710
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo + bp
	c8 = m.G25
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bo+49421, b+16)
	a = m.M
	goto i
aL:
	bp = 98896
	goto aM
aH:
	D = m.T0[av].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if D == 0 {
		bX = 1
		goto D
	}
	dc = m.T0[av].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	dd = Fn6520(m, dc)
	a = m.M
	if dd < 0 {
		o = d
		p = D
		q = l
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		k = D
		e = l
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		k = D
		e = l
		goto k
	}
	bA = D
	bB = d
	bC = l
	goto O
aE:
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if bO <= 1073741823 {
		goto aN
	}
	w = e
	goto j
aF:
	aw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bD {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bD + 1
aO:
	bE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bE {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bE + 1
aP:
	bF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bF {
		goto R
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	E = aw
	bH = b + 128
	ay = ax
	bI = 2
	goto aG
aN:
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bP
	O = e
	az = bP
	goto F
ap:
	b2 = 98896
	goto aq
}
func Fn8269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, cf, b, cg, ac, ad, at, ae, ch, ci, r, S, cj, ck, cl, T int32
	var au, c, av, aw, cm, af, cn, D, ax, U, co, cp, cq, ay, az, aA int32
	var cr, cs, ct, aB, g, cu, cv, ag, ah, aC, aD, aE, aF, E, aG, w int32
	var aH, d, aI, aJ, aK, aL, cw, cx, cy, cz, aM, aN, aO, cA, cB, k int32
	var cC, aP, cD, aQ, cE, cF, e, aR, aS, cG, x, aT, cH, cI, l, aU int32
	var aV, aW, cJ, cK, cL, cM, F, G, aX, aY, ai, aj, aZ, a0, s, H int32
	var V, W, I, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, cN, cO int32
	var f, bc, bd, J, be, bf, ak, cP, K, bg, L, bh, bi, cQ, t, bj int32
	var bk, bl, bm, bn, cR, al, cS, N, bo, bp, cT, cU, cV, bq, h, cW int32
	var cX, am, an, br, bs, bt, bu, O, y, bv, bw, cY, cZ, u, bx, by int32
	var bz, bA, bB, bC, bD, c0, ao, c1, P, bE, bF, c2, c3, c4, bG, i int32
	var c5, c6, ap, aq, bH, bI, bJ, bK, z, Q, bL, bM, X, bN, bO, bP int32
	var bQ, bR, bS, Y, bT, bU, bV, c7, c8, c9, da, Z, ar, bW, bX, aa int32
	var bY, bZ, db, dc, dd, de, df, b0, n, o, p, b1, b2, b3, j, b4 int32
	var b5, A, B, C, b6, b7, b8, b9, v, q, ca, cb, ab, cc, cd, ce int32
	var R int32
	var dg int64
	_, _, _, _ = cl, cq, da, df
	as = 0
	cf = m.G0
	b = cf - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	cg = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dg
	if l3 == as {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto c
	}
	if ac == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 4997
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 98896
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, U+98279, b+32)
	a = m.M
c:
	ce = m.G1
	Fn7966(m, ce+4970, 1228, ce+1698)
	a = m.M
	R = 0
e:
	m.G0 = b + 112
	return R
d:
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto r
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ab == 0 {
		R = q
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		R = q
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		R = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	R = q
	goto e
f:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if A == 0 {
		v = B
		q = C
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		v = B
		q = C
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		v = B
		q = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = B
	q = C
	goto d
a:
	b4 = m.G1
	Fn7966(m, b4+4970, j, b4+1698)
	a = m.M
	b5 = 0
	A = b5
	B = c
	C = b5
	goto f
t:
	if aO != 0 {
		goto V
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[115])))
	k = Fn7955(m, cB)
	a = m.M
	if k != 0 {
		goto W
	}
	j = 1236
	goto a
g:
	aN = m.G1
	Fn7966(m, aN+4970, 1234, aN+1698)
	a = m.M
	v = c
	q = 0
	goto d
h:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cv = m.G43
	if cu == cv {
		goto X
	}
	E = g
	aG = b + 100
	w = 0
	aH = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	d = Fn7958(m, E, aG, aH)
	a = m.M
	if w == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	if d == 0 {
		goto g
	}
	cw = m.G31
	if d == cw {
		goto v
	}
	cx = m.G30
	if d == cx {
		goto v
	}
	cy = m.G5
	if d != cy {
		goto Z
	}
v:
	cz = m.G31
	aO = base.B2i32(d == cz)
	goto t
aa:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ab
	}
	cr = m.G11
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aA, cs)
	a = m.M
	if ct == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aB = Fn7969(m, af)
	a = m.M
	if aB == 0 {
		goto g
	}
	g = aB
	goto h
ac:
	if r == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
j:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
ad:
	aw = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[113])))
	af = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[114])))
	cn = *(*int32)(unsafe.Add(a, uint32(af)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cm, af, cn)
	a = m.M
	if D == 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ax {
		g = D
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ax + 1
	g = D
	goto h
p:
	if l2 != 1 {
		goto U
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	c = T
	goto j
q:
	ae = 0
	ch = m.G1
	ci = Fn8112(m, l3, l1+l2<<2, b+96, ae, b+92, l2, ac, ch+4997, ae)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ci < ae {
		goto ac
	}
	if l2 != 0 {
		c = r
		goto j
	}
	if r != 0 {
		c = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S + 4997
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S + 98896
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, S+98279, b+64)
	a = m.M
	goto c
T:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	goto q
X:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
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
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	E = ag
	aG = b + 96
	w = ah
	aH = 2
	goto Y
Z:
	aM = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aM {
		aO = aM
		goto t
	}
	j = 1235
	goto a
x:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	j = b3
	goto a
b:
	b1 = m.G1
	Fn7966(m, b1+4970, p, b1+1698)
	a = m.M
	A = n
	B = o
	C = 0
	goto f
k:
	n = f
	o = t
	p = 1240
	goto b
y:
	n = u
	o = t
	p = b0
	goto b
l:
	b0 = 1241
	goto y
z:
	db = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = db
	dc = m.G1
	dd = m.G10
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, dc+67404, b+16)
	a = m.M
	n = f
	o = c
	p = J
	goto b
A:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		j = aa
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ == 0 {
		b2 = e
		b3 = aa
		goto x
	}
	j = aa
	goto a
B:
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bW {
		goto C
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bX
	if bX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	if e == 0 {
		j = ar
		goto a
	}
	aa = ar
	goto A
ai:
	bV = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	c8 = m.G10
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bV+24481, b)
	a = m.M
	Z = l
	ar = 1237
	goto B
V:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
aj:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	f = m.Env.PyObject_VectorcallMethod(m, cO, b+96, int32(-2147483647), bb)
	a = m.M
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
	if f != 0 {
		goto ak
	}
	n = 0
	o = c
	p = 1238
	goto b
W:
	cC = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[117])))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aQ == 0 {
		goto al
	}
	cE = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, k, aP)
	a = m.M
	e = cE
am:
	if e != 0 {
		goto an
	}
	Z = k
	ar = 1236
	goto B
al:
	cF = m.Env.PyObject_GetAttr(m, k, aP)
	a = m.M
	e = cF
	goto am
an:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cG = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[118])))
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	l = m.Env.PyObject_VectorcallMethod(m, cI, b+96, int32(-2147483646), int32(0))
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if l == 0 {
		aa = 1237
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cJ = m.G17
	if aW == cJ {
		goto ap
	}
	cK = m.G5
	if l != cK {
		goto ai
	}
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cM = m.G43
	if cL == cM {
		goto aq
	}
	s = e
	H = 0
	V = b + 100
	W = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	I = Fn7958(m, s, V, W)
	a = m.M
	Fn7932(m, H)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	a5 = 1236
	if I == 0 {
		j = a5
		goto a
	}
	a6 = 0
	Fn8001(m, I, a6, a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		j = a5
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	a9 = 1236
	if a8 != 0 {
		j = a9
		goto a
	}
	b2 = I
	b3 = a9
	goto x
aq:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aX + 1
ar:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
as:
	ai = 2
	aj = b + 96
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		s = F
		H = G
		V = aj
		W = ai
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		s = F
		H = G
		V = aj
		W = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = F
	H = G
	V = aj
	W = ai
	goto m
ak:
	J = 1239
	be = m.Env.PyObject_Size(m, f)
	a = m.M
	if be == -1 {
		n = f
		o = c
		p = J
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+56))
	if ak == 0 {
		goto z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if cP == 0 {
		goto z
	}
	K = m.Env.PyLong_FromSsize_t(m, be)
	a = m.M
	if K == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	bg = m.G5
	L = m.Env.PySlice_New(m, K, bg, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	if L == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	t = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	if t == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bn = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[113])))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[120])))
	cS = *(*int32)(unsafe.Add(a, uint32(al)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cR, al, cS)
	a = m.M
	if N == 0 {
		goto at
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		h = N
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bo + 1
	h = N
L:
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = m.G43
	if cW == cX {
		goto au
	}
	O = h
	y = 0
	bv = b + 100
	bw = -2147483646
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	u = Fn7958(m, O, bv, bw)
	a = m.M
	if y == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	if u == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bD = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[113])))
	ao = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[122])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ao, c1)
	a = m.M
	if P == 0 {
		goto aw
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		i = P
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bE + 1
	i = P
O:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c6 = m.G43
	if c5 == c6 {
		goto ax
	}
	z = 0
	Q = i
	bL = b + 100
	bM = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	X = Fn7958(m, Q, bL, bM)
	a = m.M
	if z == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	if X == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Q:
	Y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Y != 0 {
		goto az
	}
	b0 = 1242
	goto y
at:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aA
	}
	cT = m.G11
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, bp, cU)
	a = m.M
	if cV == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bq = Fn7969(m, al)
	a = m.M
	if bq == 0 {
		goto k
	}
	h = bq
	goto L
au:
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	br = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < br {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = br + 1
aB:
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bs {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bs + 1
aC:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	O = am
	y = an
	bv = b + 96
	bw = 3
	goto av
aw:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aD
	}
	c2 = m.G11
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, bF, c3)
	a = m.M
	if c4 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bG = Fn7969(m, ao)
	a = m.M
	if bG == 0 {
		goto l
	}
	i = bG
	goto O
ax:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bH {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bH + 1
aE:
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bI {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bI + 1
aF:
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
	z = aq
	Q = ap
	bL = b + 96
	bM = 2
	goto ay
az:
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bT + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = u
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bU + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = t
	A = u
	B = t
	C = Y
	goto f
}
func Fn8317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, cf, b, cg, ac, ad, at, ae, ch, ci, r, S, cj, ck, cl, T int32
	var au, c, av, aw, cm, af, cn, D, ax, U, co, cp, cq, ay, az, aA int32
	var cr, cs, ct, aB, g, cu, cv, ag, ah, aC, aD, aE, aF, E, aG, w int32
	var aH, d, aI, aJ, aK, aL, cw, cx, cy, cz, aM, aN, aO, cA, cB, k int32
	var cC, aP, cD, aQ, cE, cF, e, aR, aS, cG, x, aT, cH, cI, l, aU int32
	var aV, aW, cJ, cK, cL, cM, F, G, aX, aY, ai, aj, aZ, a0, s, H int32
	var V, W, I, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, cN, cO int32
	var f, bc, bd, J, be, bf, ak, cP, K, bg, L, bh, bi, cQ, t, bj int32
	var bk, bl, bm, bn, cR, al, cS, N, bo, bp, cT, cU, cV, bq, h, cW int32
	var cX, am, an, br, bs, bt, bu, O, y, bv, bw, cY, cZ, u, bx, by int32
	var bz, bA, bB, bC, bD, c0, ao, c1, P, bE, bF, c2, c3, c4, bG, i int32
	var c5, c6, ap, aq, bH, bI, bJ, bK, z, Q, bL, bM, X, bN, bO, bP int32
	var bQ, bR, bS, Y, bT, bU, bV, c7, c8, c9, da, Z, ar, bW, bX, aa int32
	var bY, bZ, db, dc, dd, de, df, b0, n, o, p, b1, b2, b3, j, b4 int32
	var b5, A, B, C, b6, b7, b8, b9, v, q, ca, cb, ab, cc, cd, ce int32
	var R int32
	var dg int64
	_, _, _, _ = cl, cq, da, df
	as = 0
	cf = m.G0
	b = cf - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	cg = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dg
	if l3 == as {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto c
	}
	if ac == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 4348
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 98896
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, U+98279, b+32)
	a = m.M
c:
	ce = m.G1
	Fn7966(m, ce+4321, 2318, ce+1698)
	a = m.M
	R = 0
e:
	m.G0 = b + 112
	return R
d:
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto r
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ab == 0 {
		R = q
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		R = q
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		R = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	R = q
	goto e
f:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if A == 0 {
		v = B
		q = C
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		v = B
		q = C
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		v = B
		q = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = B
	q = C
	goto d
a:
	b4 = m.G1
	Fn7966(m, b4+4321, j, b4+1698)
	a = m.M
	b5 = 0
	A = b5
	B = c
	C = b5
	goto f
t:
	if aO != 0 {
		goto V
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[115])))
	k = Fn7955(m, cB)
	a = m.M
	if k != 0 {
		goto W
	}
	j = 2329
	goto a
g:
	aN = m.G1
	Fn7966(m, aN+4321, 2327, aN+1698)
	a = m.M
	v = c
	q = 0
	goto d
h:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cv = m.G43
	if cu == cv {
		goto X
	}
	E = g
	aG = b + 100
	w = 0
	aH = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	d = Fn7958(m, E, aG, aH)
	a = m.M
	if w == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	if d == 0 {
		goto g
	}
	cw = m.G31
	if d == cw {
		goto v
	}
	cx = m.G30
	if d == cx {
		goto v
	}
	cy = m.G5
	if d != cy {
		goto Z
	}
v:
	cz = m.G31
	aO = base.B2i32(d == cz)
	goto t
aa:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ab
	}
	cr = m.G11
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aA, cs)
	a = m.M
	if ct == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aB = Fn7969(m, af)
	a = m.M
	if aB == 0 {
		goto g
	}
	g = aB
	goto h
ac:
	if r == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
j:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
ad:
	aw = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[113])))
	af = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[123])))
	cn = *(*int32)(unsafe.Add(a, uint32(af)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cm, af, cn)
	a = m.M
	if D == 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ax {
		g = D
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ax + 1
	g = D
	goto h
p:
	if l2 != 1 {
		goto U
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	c = T
	goto j
q:
	ae = 0
	ch = m.G1
	ci = Fn8112(m, l3, l1+l2<<2, b+96, ae, b+92, l2, ac, ch+4348, ae)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ci < ae {
		goto ac
	}
	if l2 != 0 {
		c = r
		goto j
	}
	if r != 0 {
		c = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S + 4348
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S + 98896
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, S+98279, b+64)
	a = m.M
	goto c
T:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	goto q
X:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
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
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	E = ag
	aG = b + 96
	w = ah
	aH = 2
	goto Y
Z:
	aM = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aM {
		aO = aM
		goto t
	}
	j = 2328
	goto a
x:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	j = b3
	goto a
b:
	b1 = m.G1
	Fn7966(m, b1+4321, p, b1+1698)
	a = m.M
	A = n
	B = o
	C = 0
	goto f
k:
	n = f
	o = t
	p = 2333
	goto b
y:
	n = u
	o = t
	p = b0
	goto b
l:
	b0 = 2334
	goto y
z:
	db = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = db
	dc = m.G1
	dd = m.G10
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, dc+67404, b+16)
	a = m.M
	n = f
	o = c
	p = J
	goto b
A:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		j = aa
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ == 0 {
		b2 = e
		b3 = aa
		goto x
	}
	j = aa
	goto a
B:
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bW {
		goto C
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bX
	if bX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	if e == 0 {
		j = ar
		goto a
	}
	aa = ar
	goto A
ai:
	bV = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	c8 = m.G10
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bV+24481, b)
	a = m.M
	Z = l
	ar = 2330
	goto B
V:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
aj:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	f = m.Env.PyObject_VectorcallMethod(m, cO, b+96, int32(-2147483647), bb)
	a = m.M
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
	if f != 0 {
		goto ak
	}
	n = 0
	o = c
	p = 2331
	goto b
W:
	cC = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[117])))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aQ == 0 {
		goto al
	}
	cE = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, k, aP)
	a = m.M
	e = cE
am:
	if e != 0 {
		goto an
	}
	Z = k
	ar = 2329
	goto B
al:
	cF = m.Env.PyObject_GetAttr(m, k, aP)
	a = m.M
	e = cF
	goto am
an:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cG = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[124])))
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	l = m.Env.PyObject_VectorcallMethod(m, cI, b+96, int32(-2147483646), int32(0))
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if l == 0 {
		aa = 2330
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cJ = m.G17
	if aW == cJ {
		goto ap
	}
	cK = m.G5
	if l != cK {
		goto ai
	}
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cM = m.G43
	if cL == cM {
		goto aq
	}
	s = e
	H = 0
	V = b + 100
	W = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	I = Fn7958(m, s, V, W)
	a = m.M
	Fn7932(m, H)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	a5 = 2329
	if I == 0 {
		j = a5
		goto a
	}
	a6 = 0
	Fn8001(m, I, a6, a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		j = a5
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	a9 = 2329
	if a8 != 0 {
		j = a9
		goto a
	}
	b2 = I
	b3 = a9
	goto x
aq:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aX + 1
ar:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
as:
	ai = 2
	aj = b + 96
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		s = F
		H = G
		V = aj
		W = ai
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		s = F
		H = G
		V = aj
		W = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = F
	H = G
	V = aj
	W = ai
	goto m
ak:
	J = 2332
	be = m.Env.PyObject_Size(m, f)
	a = m.M
	if be == -1 {
		n = f
		o = c
		p = J
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+56))
	if ak == 0 {
		goto z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if cP == 0 {
		goto z
	}
	K = m.Env.PyLong_FromSsize_t(m, be)
	a = m.M
	if K == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	bg = m.G5
	L = m.Env.PySlice_New(m, K, bg, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	if L == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	t = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	if t == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bn = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[113])))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[120])))
	cS = *(*int32)(unsafe.Add(a, uint32(al)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cR, al, cS)
	a = m.M
	if N == 0 {
		goto at
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		h = N
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bo + 1
	h = N
L:
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = m.G43
	if cW == cX {
		goto au
	}
	O = h
	y = 0
	bv = b + 100
	bw = -2147483646
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	u = Fn7958(m, O, bv, bw)
	a = m.M
	if y == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	if u == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bD = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[113])))
	ao = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[122])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ao, c1)
	a = m.M
	if P == 0 {
		goto aw
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		i = P
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bE + 1
	i = P
O:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c6 = m.G43
	if c5 == c6 {
		goto ax
	}
	z = 0
	Q = i
	bL = b + 100
	bM = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	X = Fn7958(m, Q, bL, bM)
	a = m.M
	if z == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	if X == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Q:
	Y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Y != 0 {
		goto az
	}
	b0 = 2335
	goto y
at:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aA
	}
	cT = m.G11
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, bp, cU)
	a = m.M
	if cV == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bq = Fn7969(m, al)
	a = m.M
	if bq == 0 {
		goto k
	}
	h = bq
	goto L
au:
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	br = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < br {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = br + 1
aB:
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bs {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bs + 1
aC:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	O = am
	y = an
	bv = b + 96
	bw = 3
	goto av
aw:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aD
	}
	c2 = m.G11
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, bF, c3)
	a = m.M
	if c4 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bG = Fn7969(m, ao)
	a = m.M
	if bG == 0 {
		goto l
	}
	i = bG
	goto O
ax:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bH {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bH + 1
aE:
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bI {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bI + 1
aF:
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
	z = aq
	Q = ap
	bL = b + 96
	bM = 2
	goto ay
az:
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bT + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = u
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bU + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = t
	A = u
	B = t
	C = Y
	goto f
}
func Fn8319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, cf, b, cg, ac, ad, at, ae, ch, ci, r, S, cj, ck, cl, T int32
	var au, c, av, aw, cm, af, cn, D, ax, U, co, cp, cq, ay, az, aA int32
	var cr, cs, ct, aB, g, cu, cv, ag, ah, aC, aD, aE, aF, E, aG, w int32
	var aH, d, aI, aJ, aK, aL, cw, cx, cy, cz, aM, aN, aO, cA, cB, k int32
	var cC, aP, cD, aQ, cE, cF, e, aR, aS, cG, x, aT, cH, cI, l, aU int32
	var aV, aW, cJ, cK, cL, cM, F, G, aX, aY, ai, aj, aZ, a0, s, H int32
	var V, W, I, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, cN, cO int32
	var f, bc, bd, J, be, bf, ak, cP, K, bg, L, bh, bi, cQ, t, bj int32
	var bk, bl, bm, bn, cR, al, cS, N, bo, bp, cT, cU, cV, bq, h, cW int32
	var cX, am, an, br, bs, bt, bu, O, y, bv, bw, cY, cZ, u, bx, by int32
	var bz, bA, bB, bC, bD, c0, ao, c1, P, bE, bF, c2, c3, c4, bG, i int32
	var c5, c6, ap, aq, bH, bI, bJ, bK, z, Q, bL, bM, X, bN, bO, bP int32
	var bQ, bR, bS, Y, bT, bU, bV, c7, c8, c9, da, Z, ar, bW, bX, aa int32
	var bY, bZ, db, dc, dd, de, df, b0, n, o, p, b1, b2, b3, j, b4 int32
	var b5, A, B, C, b6, b7, b8, b9, v, q, ca, cb, ab, cc, cd, ce int32
	var R int32
	var dg int64
	_, _, _, _ = cl, cq, da, df
	as = 0
	cf = m.G0
	b = cf - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	cg = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dg
	if l3 == as {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto c
	}
	if ac == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 4385
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 98896
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, U+98279, b+32)
	a = m.M
c:
	ce = m.G1
	Fn7966(m, ce+4358, 2360, ce+1698)
	a = m.M
	R = 0
e:
	m.G0 = b + 112
	return R
d:
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto r
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ab == 0 {
		R = q
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		R = q
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		R = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	R = q
	goto e
f:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if A == 0 {
		v = B
		q = C
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		v = B
		q = C
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		v = B
		q = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = B
	q = C
	goto d
a:
	b4 = m.G1
	Fn7966(m, b4+4358, j, b4+1698)
	a = m.M
	b5 = 0
	A = b5
	B = c
	C = b5
	goto f
t:
	if aO != 0 {
		goto V
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[115])))
	k = Fn7955(m, cB)
	a = m.M
	if k != 0 {
		goto W
	}
	j = 2371
	goto a
g:
	aN = m.G1
	Fn7966(m, aN+4358, 2369, aN+1698)
	a = m.M
	v = c
	q = 0
	goto d
h:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cv = m.G43
	if cu == cv {
		goto X
	}
	E = g
	aG = b + 100
	w = 0
	aH = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	d = Fn7958(m, E, aG, aH)
	a = m.M
	if w == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	if d == 0 {
		goto g
	}
	cw = m.G31
	if d == cw {
		goto v
	}
	cx = m.G30
	if d == cx {
		goto v
	}
	cy = m.G5
	if d != cy {
		goto Z
	}
v:
	cz = m.G31
	aO = base.B2i32(d == cz)
	goto t
aa:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ab
	}
	cr = m.G11
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aA, cs)
	a = m.M
	if ct == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aB = Fn7969(m, af)
	a = m.M
	if aB == 0 {
		goto g
	}
	g = aB
	goto h
ac:
	if r == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
j:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
ad:
	aw = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[113])))
	af = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[126])))
	cn = *(*int32)(unsafe.Add(a, uint32(af)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cm, af, cn)
	a = m.M
	if D == 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ax {
		g = D
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ax + 1
	g = D
	goto h
p:
	if l2 != 1 {
		goto U
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	c = T
	goto j
q:
	ae = 0
	ch = m.G1
	ci = Fn8112(m, l3, l1+l2<<2, b+96, ae, b+92, l2, ac, ch+4385, ae)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ci < ae {
		goto ac
	}
	if l2 != 0 {
		c = r
		goto j
	}
	if r != 0 {
		c = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S + 4385
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S + 98896
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, S+98279, b+64)
	a = m.M
	goto c
T:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	goto q
X:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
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
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	E = ag
	aG = b + 96
	w = ah
	aH = 2
	goto Y
Z:
	aM = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aM {
		aO = aM
		goto t
	}
	j = 2370
	goto a
x:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	j = b3
	goto a
b:
	b1 = m.G1
	Fn7966(m, b1+4358, p, b1+1698)
	a = m.M
	A = n
	B = o
	C = 0
	goto f
k:
	n = f
	o = t
	p = 2375
	goto b
y:
	n = u
	o = t
	p = b0
	goto b
l:
	b0 = 2376
	goto y
z:
	db = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = db
	dc = m.G1
	dd = m.G10
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, dc+67404, b+16)
	a = m.M
	n = f
	o = c
	p = J
	goto b
A:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		j = aa
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ == 0 {
		b2 = e
		b3 = aa
		goto x
	}
	j = aa
	goto a
B:
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bW {
		goto C
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bX
	if bX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	if e == 0 {
		j = ar
		goto a
	}
	aa = ar
	goto A
ai:
	bV = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	c8 = m.G10
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bV+24481, b)
	a = m.M
	Z = l
	ar = 2372
	goto B
V:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
aj:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	f = m.Env.PyObject_VectorcallMethod(m, cO, b+96, int32(-2147483647), bb)
	a = m.M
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
	if f != 0 {
		goto ak
	}
	n = 0
	o = c
	p = 2373
	goto b
W:
	cC = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[117])))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aQ == 0 {
		goto al
	}
	cE = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, k, aP)
	a = m.M
	e = cE
am:
	if e != 0 {
		goto an
	}
	Z = k
	ar = 2371
	goto B
al:
	cF = m.Env.PyObject_GetAttr(m, k, aP)
	a = m.M
	e = cF
	goto am
an:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cG = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[127])))
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	l = m.Env.PyObject_VectorcallMethod(m, cI, b+96, int32(-2147483646), int32(0))
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if l == 0 {
		aa = 2372
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cJ = m.G17
	if aW == cJ {
		goto ap
	}
	cK = m.G5
	if l != cK {
		goto ai
	}
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cM = m.G43
	if cL == cM {
		goto aq
	}
	s = e
	H = 0
	V = b + 100
	W = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	I = Fn7958(m, s, V, W)
	a = m.M
	Fn7932(m, H)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	a5 = 2371
	if I == 0 {
		j = a5
		goto a
	}
	a6 = 0
	Fn8001(m, I, a6, a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		j = a5
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	a9 = 2371
	if a8 != 0 {
		j = a9
		goto a
	}
	b2 = I
	b3 = a9
	goto x
aq:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aX + 1
ar:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
as:
	ai = 2
	aj = b + 96
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		s = F
		H = G
		V = aj
		W = ai
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		s = F
		H = G
		V = aj
		W = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = F
	H = G
	V = aj
	W = ai
	goto m
ak:
	J = 2374
	be = m.Env.PyObject_Size(m, f)
	a = m.M
	if be == -1 {
		n = f
		o = c
		p = J
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+56))
	if ak == 0 {
		goto z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if cP == 0 {
		goto z
	}
	K = m.Env.PyLong_FromSsize_t(m, be)
	a = m.M
	if K == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	bg = m.G5
	L = m.Env.PySlice_New(m, K, bg, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	if L == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	t = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	if t == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bn = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[113])))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[120])))
	cS = *(*int32)(unsafe.Add(a, uint32(al)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cR, al, cS)
	a = m.M
	if N == 0 {
		goto at
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		h = N
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bo + 1
	h = N
L:
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = m.G43
	if cW == cX {
		goto au
	}
	O = h
	y = 0
	bv = b + 100
	bw = -2147483646
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	u = Fn7958(m, O, bv, bw)
	a = m.M
	if y == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	if u == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bD = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[113])))
	ao = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[122])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ao, c1)
	a = m.M
	if P == 0 {
		goto aw
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		i = P
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bE + 1
	i = P
O:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c6 = m.G43
	if c5 == c6 {
		goto ax
	}
	z = 0
	Q = i
	bL = b + 100
	bM = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	X = Fn7958(m, Q, bL, bM)
	a = m.M
	if z == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	if X == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Q:
	Y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Y != 0 {
		goto az
	}
	b0 = 2377
	goto y
at:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aA
	}
	cT = m.G11
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, bp, cU)
	a = m.M
	if cV == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bq = Fn7969(m, al)
	a = m.M
	if bq == 0 {
		goto k
	}
	h = bq
	goto L
au:
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	br = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < br {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = br + 1
aB:
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bs {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bs + 1
aC:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	O = am
	y = an
	bv = b + 96
	bw = 3
	goto av
aw:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aD
	}
	c2 = m.G11
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, bF, c3)
	a = m.M
	if c4 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bG = Fn7969(m, ao)
	a = m.M
	if bG == 0 {
		goto l
	}
	i = bG
	goto O
ax:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bH {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bH + 1
aE:
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bI {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bI + 1
aF:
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
	z = aq
	Q = ap
	bL = b + 96
	bM = 2
	goto ay
az:
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bT + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = u
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bU + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = t
	A = u
	B = t
	C = Y
	goto f
}
func Fn8321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, cf, b, cg, ac, ad, at, ae, ch, ci, r, S, cj, ck, cl, T int32
	var au, c, av, aw, cm, af, cn, D, ax, U, co, cp, cq, ay, az, aA int32
	var cr, cs, ct, aB, g, cu, cv, ag, ah, aC, aD, aE, aF, E, aG, w int32
	var aH, d, aI, aJ, aK, aL, cw, cx, cy, cz, aM, aN, aO, cA, cB, k int32
	var cC, aP, cD, aQ, cE, cF, e, aR, aS, cG, x, aT, cH, cI, l, aU int32
	var aV, aW, cJ, cK, cL, cM, F, G, aX, aY, ai, aj, aZ, a0, s, H int32
	var V, W, I, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, cN, cO int32
	var f, bc, bd, J, be, bf, ak, cP, K, bg, L, bh, bi, cQ, t, bj int32
	var bk, bl, bm, bn, cR, al, cS, N, bo, bp, cT, cU, cV, bq, h, cW int32
	var cX, am, an, br, bs, bt, bu, O, y, bv, bw, cY, cZ, u, bx, by int32
	var bz, bA, bB, bC, bD, c0, ao, c1, P, bE, bF, c2, c3, c4, bG, i int32
	var c5, c6, ap, aq, bH, bI, bJ, bK, z, Q, bL, bM, X, bN, bO, bP int32
	var bQ, bR, bS, Y, bT, bU, bV, c7, c8, c9, da, Z, ar, bW, bX, aa int32
	var bY, bZ, db, dc, dd, de, df, b0, n, o, p, b1, b2, b3, j, b4 int32
	var b5, A, B, C, b6, b7, b8, b9, v, q, ca, cb, ab, cc, cd, ce int32
	var R int32
	var dg int64
	_, _, _, _ = cl, cq, da, df
	as = 0
	cf = m.G0
	b = cf - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	cg = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dg
	if l3 == as {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto c
	}
	if ac == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 4425
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 98896
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, U+98279, b+32)
	a = m.M
c:
	ce = m.G1
	Fn7966(m, ce+4398, 2402, ce+1698)
	a = m.M
	R = 0
e:
	m.G0 = b + 112
	return R
d:
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto r
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ab == 0 {
		R = q
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		R = q
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		R = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	R = q
	goto e
f:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if A == 0 {
		v = B
		q = C
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		v = B
		q = C
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		v = B
		q = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = B
	q = C
	goto d
a:
	b4 = m.G1
	Fn7966(m, b4+4398, j, b4+1698)
	a = m.M
	b5 = 0
	A = b5
	B = c
	C = b5
	goto f
t:
	if aO != 0 {
		goto V
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[115])))
	k = Fn7955(m, cB)
	a = m.M
	if k != 0 {
		goto W
	}
	j = 2412
	goto a
g:
	aN = m.G1
	Fn7966(m, aN+4398, 2410, aN+1698)
	a = m.M
	v = c
	q = 0
	goto d
h:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cv = m.G43
	if cu == cv {
		goto X
	}
	E = g
	aG = b + 100
	w = 0
	aH = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	d = Fn7958(m, E, aG, aH)
	a = m.M
	if w == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	if d == 0 {
		goto g
	}
	cw = m.G31
	if d == cw {
		goto v
	}
	cx = m.G30
	if d == cx {
		goto v
	}
	cy = m.G5
	if d != cy {
		goto Z
	}
v:
	cz = m.G31
	aO = base.B2i32(d == cz)
	goto t
aa:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ab
	}
	cr = m.G11
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aA, cs)
	a = m.M
	if ct == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aB = Fn7969(m, af)
	a = m.M
	if aB == 0 {
		goto g
	}
	g = aB
	goto h
ac:
	if r == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
j:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
ad:
	aw = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[113])))
	af = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[129])))
	cn = *(*int32)(unsafe.Add(a, uint32(af)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cm, af, cn)
	a = m.M
	if D == 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ax {
		g = D
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ax + 1
	g = D
	goto h
p:
	if l2 != 1 {
		goto U
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	c = T
	goto j
q:
	ae = 0
	ch = m.G1
	ci = Fn8112(m, l3, l1+l2<<2, b+96, ae, b+92, l2, ac, ch+4425, ae)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ci < ae {
		goto ac
	}
	if l2 != 0 {
		c = r
		goto j
	}
	if r != 0 {
		c = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S + 4425
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S + 98896
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, S+98279, b+64)
	a = m.M
	goto c
T:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	goto q
X:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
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
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	E = ag
	aG = b + 96
	w = ah
	aH = 2
	goto Y
Z:
	aM = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aM {
		aO = aM
		goto t
	}
	j = 2411
	goto a
x:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	j = b3
	goto a
b:
	b1 = m.G1
	Fn7966(m, b1+4398, p, b1+1698)
	a = m.M
	A = n
	B = o
	C = 0
	goto f
k:
	n = f
	o = t
	p = 2416
	goto b
y:
	n = u
	o = t
	p = b0
	goto b
l:
	b0 = 2417
	goto y
z:
	db = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = db
	dc = m.G1
	dd = m.G10
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, dc+67404, b+16)
	a = m.M
	n = f
	o = c
	p = J
	goto b
A:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		j = aa
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ == 0 {
		b2 = e
		b3 = aa
		goto x
	}
	j = aa
	goto a
B:
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bW {
		goto C
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bX
	if bX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	if e == 0 {
		j = ar
		goto a
	}
	aa = ar
	goto A
ai:
	bV = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	c8 = m.G10
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bV+24481, b)
	a = m.M
	Z = l
	ar = 2413
	goto B
V:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
aj:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	f = m.Env.PyObject_VectorcallMethod(m, cO, b+96, int32(-2147483647), bb)
	a = m.M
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
	if f != 0 {
		goto ak
	}
	n = 0
	o = c
	p = 2414
	goto b
W:
	cC = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[117])))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aQ == 0 {
		goto al
	}
	cE = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, k, aP)
	a = m.M
	e = cE
am:
	if e != 0 {
		goto an
	}
	Z = k
	ar = 2412
	goto B
al:
	cF = m.Env.PyObject_GetAttr(m, k, aP)
	a = m.M
	e = cF
	goto am
an:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cG = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[130])))
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	l = m.Env.PyObject_VectorcallMethod(m, cI, b+96, int32(-2147483646), int32(0))
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if l == 0 {
		aa = 2413
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cJ = m.G17
	if aW == cJ {
		goto ap
	}
	cK = m.G5
	if l != cK {
		goto ai
	}
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cM = m.G43
	if cL == cM {
		goto aq
	}
	s = e
	H = 0
	V = b + 100
	W = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	I = Fn7958(m, s, V, W)
	a = m.M
	Fn7932(m, H)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	a5 = 2412
	if I == 0 {
		j = a5
		goto a
	}
	a6 = 0
	Fn8001(m, I, a6, a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		j = a5
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	a9 = 2412
	if a8 != 0 {
		j = a9
		goto a
	}
	b2 = I
	b3 = a9
	goto x
aq:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aX + 1
ar:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
as:
	ai = 2
	aj = b + 96
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		s = F
		H = G
		V = aj
		W = ai
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		s = F
		H = G
		V = aj
		W = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = F
	H = G
	V = aj
	W = ai
	goto m
ak:
	J = 2415
	be = m.Env.PyObject_Size(m, f)
	a = m.M
	if be == -1 {
		n = f
		o = c
		p = J
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+56))
	if ak == 0 {
		goto z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if cP == 0 {
		goto z
	}
	K = m.Env.PyLong_FromSsize_t(m, be)
	a = m.M
	if K == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	bg = m.G5
	L = m.Env.PySlice_New(m, K, bg, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	if L == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	t = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	if t == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bn = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[113])))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[120])))
	cS = *(*int32)(unsafe.Add(a, uint32(al)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cR, al, cS)
	a = m.M
	if N == 0 {
		goto at
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		h = N
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bo + 1
	h = N
L:
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = m.G43
	if cW == cX {
		goto au
	}
	O = h
	y = 0
	bv = b + 100
	bw = -2147483646
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	u = Fn7958(m, O, bv, bw)
	a = m.M
	if y == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	if u == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bD = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[113])))
	ao = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[122])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ao, c1)
	a = m.M
	if P == 0 {
		goto aw
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		i = P
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bE + 1
	i = P
O:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c6 = m.G43
	if c5 == c6 {
		goto ax
	}
	z = 0
	Q = i
	bL = b + 100
	bM = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	X = Fn7958(m, Q, bL, bM)
	a = m.M
	if z == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	if X == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Q:
	Y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Y != 0 {
		goto az
	}
	b0 = 2418
	goto y
at:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aA
	}
	cT = m.G11
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, bp, cU)
	a = m.M
	if cV == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bq = Fn7969(m, al)
	a = m.M
	if bq == 0 {
		goto k
	}
	h = bq
	goto L
au:
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	br = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < br {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = br + 1
aB:
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bs {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bs + 1
aC:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	O = am
	y = an
	bv = b + 96
	bw = 3
	goto av
aw:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aD
	}
	c2 = m.G11
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, bF, c3)
	a = m.M
	if c4 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bG = Fn7969(m, ao)
	a = m.M
	if bG == 0 {
		goto l
	}
	i = bG
	goto O
ax:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bH {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bH + 1
aE:
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bI {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bI + 1
aF:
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
	z = aq
	Q = ap
	bL = b + 96
	bM = 2
	goto ay
az:
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bT + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = u
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bU + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = t
	A = u
	B = t
	C = Y
	goto f
}
func Fn9200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cf = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cf
	do = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[133])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 50645
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, y+98279, b)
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
	Fn9098(m, cd+50612, 102, cd+1671)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 50645
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 24710
	dl = m.G10
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, H+98279, b+32)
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
	al = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[134])))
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
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[135])))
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
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[136])))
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
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[137])))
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
	cm = Fn9184(m, l3, ab, b+56, b+72, l2, x, cl+50645)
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
	ch = Fn9184(m, l3, ab, b+56, b+72, l2, x, cg+50645)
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
	Fn9098(m, b4+50612, p, b4+1671)
	a = m.M
	o = 0
	goto e
v:
	cC = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[134])))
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
	cG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[139])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[134])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[140])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[134])))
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
	cS = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[139])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[134])))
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
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[141])))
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
	l = Fn9201(m, e, -1, 1)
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
	c0 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[142])))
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
	c2 = m.G31
	if f == c2 {
		goto A
	}
	c3 = m.G30
	if f == c3 {
		goto A
	}
	c4 = m.G5
	if f != c4 {
		goto as
	}
A:
	c5 = m.G31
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
	bs = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[134])))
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
	db = m.G20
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
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[135])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[143])))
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
	Fn9098(m, bK+50612, n, bK+1671)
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
	Fn9098(m, b1+50612, t, b1+1671)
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
	dg = Fn9192(m, e)
	a = m.M
	s = dg
	goto aA
ay:
	df = Fn9191(m, e)
	a = m.M
	by = df
	goto az
}
func Fn9217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c8 = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[144])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 67712
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D + 98896
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, D+98279, c)
	a = m.M
c:
	bI = m.G1
	Fn9098(m, bI+67684, 197, bI+1671)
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
	Fn9098(m, bF+67684, U, bF+1671)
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
	Y = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[145])))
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
	bM = Fn9184(m, l3, l1+l2<<2, c+56, c+52, l2, L, bL+67712)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B + 67712
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = B + 98896
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, B+98279, c+32)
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
	bX = m.G31
	if g == bX {
		goto t
	}
	bY = m.G30
	if g == bY {
		goto t
	}
	bZ = m.G5
	if g != bZ {
		goto Y
	}
t:
	b0 = m.G31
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
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[148])))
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
	Fn9098(m, bC+67684, v, bC+1671)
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
	Fn9098(m, bz+67684, n, bz+1671)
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
	aG = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[149])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[150])))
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
	y = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[151])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[153])))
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
	Fn9098(m, aC+67684, 201, aC+1671)
	a = m.M
	q = 0
	goto d
w:
	ca = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[149])))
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
	ce = m.G31
	if h == ce {
		goto F
	}
	cf = m.G30
	if h == cf {
		goto F
	}
	cg = m.G5
	if h != cg {
		goto al
	}
F:
	ch = m.G31
	aD = base.B2i32(h == ch)
	goto z
aa:
	if 1073741823 < E {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 1
am:
	b3 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[146])))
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
	u = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[147])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[148])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[154])))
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
	cu = m.G31
	if o == cu {
		goto J
	}
	cv = m.G30
	if o == cv {
		goto J
	}
	cw = m.G5
	if o != cw {
		goto au
	}
J:
	cx = m.G31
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
	cr = m.G35
	if Q == cr {
		goto h
	}
	cs = m.G36
	if Q != cs {
		goto aw
	}
	if f != y {
		goto h
	}
	z = 1
	goto i
aw:
	ct = m.G17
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
	cG = m.G31
	if j == cG {
		goto L
	}
	cH = m.G30
	if j == cH {
		goto L
	}
	cI = m.G5
	if j != cI {
		goto ax
	}
L:
	cJ = m.G31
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
	a5 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[154])))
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
	l = Fn9201(m, r, -1, 1)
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
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[155])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[154])))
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
	Fn9098(m, by+67684, 205, by+1671)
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
	cV = m.G20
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
	bo = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[149])))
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
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[156])))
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
	br = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[157])))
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
func Fn9911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cz, b, ad, cA, ae, af, aE, ag, aF, ah, aG, ai, aH, aj, cB, cC int32
	var aI, cD, aJ, cE, aK, ak, aL, cF, H, aM, al, aN, cG, aO, cH, aP int32
	var am, cI, I, cJ, cK, cL, J, aQ, aR, o, K, aS, aT, L, aU, aV int32
	var aW, N, aX, an, ao, ap, aq, aY, cM, aZ, cN, a0, ar, cO, O, a1 int32
	var as, cP, a2, cQ, a3, P, d, Q, R, a4, a5, cR, cS, i, cT, cU int32
	var c, s, a6, a7, cV, cW, a8, cX, a9, cY, p, cZ, ba, bb, bc, c0 int32
	var c1, c2, S, bd, be, T, bf, bg, U, bh, bi, bj, c3, at, c4, bk int32
	var c5, c6, bl, bm, au, V, bn, k, bo, c7, av, c8, t, bp, bq, c9 int32
	var da, db, br, g, dc, dd, aw, ax, bs, bt, bu, bv, u, bw, q, bx int32
	var by, f, bz, bA, bB, bC, bD, de, df, v, w, bE, bF, ay, az, bG int32
	var bH, W, j, h, X, dg, dh, l, bI, e, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, di, n, bT, dj, dk, Y, bU, bV, bW, bX, bY, x int32
	var y, z, A, bZ, b0, b1, b2, b3, b4, b5, b6, dl, dm, b7, b8, b9 int32
	var ca, cb, cc, cd, B, C, ce, aA, aB, aC, aD, cf, D, cg, E, ch int32
	var ci, cj, ck, cl, cm, cn, r, F, co, cp, Z, cq, cr, aa, cs, ct int32
	var ab, cu, cv, ac, cw, cx, G int32
	var cy, dn, do int64
	_, _, _ = cL, cZ, c2
	cz = m.G0
	b = cz - 112
	m.G0 = b
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cy
	ad = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cA
	dn = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = do
	if l3 == 0 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto f
	}
	if ae == 0 {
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
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 52661
	cZ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto W
	}
	ba = p + 5792
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	if l2 < 1 {
		goto Y
	}
	bb = 4
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	if l2 < 1 {
		goto aa
	}
	bc = p + 24710
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	c0 = m.G10
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, p+98279, b)
	a = m.M
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bd {
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = be
	if be != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	bj = m.G1
	Fn9771(m, bj+52639, 173, bj+2156)
	a = m.M
	G = 0
c:
	m.G0 = b + 112
	return G
j:
	co = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < co {
		goto B
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cp
	if cp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto k
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cs {
		goto l
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ct
	if ct != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cu {
		goto m
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cv
	if cv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		G = r
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cw {
		G = r
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cx
	if cx != 0 {
		G = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	G = r
	goto c
C:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto D
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if E == 0 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ck {
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cl
	if cl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if D == 0 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cm {
		goto o
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cn
	if cn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	r = cg
	F = ch
	goto j
p:
	cf = m.G1
	Fn9771(m, cf+52639, aB, cf+2156)
	a = m.M
	D = aA
	cg = 0
	E = aC
	ch = aD
	goto C
q:
	ce = 0
	aA = ce
	aB = 189
	aC = ce
	aD = k
	goto p
a:
	aA = B
	aB = C
	aC = f
	aD = k
	goto p
ac:
	B = e
	C = 195
	goto a
ad:
	cd = m.G1
	Fn9771(m, cd+52639, 187, cd+2156)
	a = m.M
	r = 0
	F = d
	goto j
ae:
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		goto E
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	cc = m.G1
	Fn9771(m, cc+52639, 187, cc+2156)
	a = m.M
	r = 0
	F = d
	goto j
d:
	bo = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[164])))
	av = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[165])))
	c8 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, c7, av, c8)
	a = m.M
	if t == 0 {
		goto af
	}
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		g = t
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bp + 1
	g = t
F:
	dc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dd = m.G43
	if dc == dd {
		goto ag
	}
	u = g
	bw = b + 84
	q = 0
	bx = -2147483648
ah:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	f = Fn9763(m, u, bw, bx)
	a = m.M
	if q == by {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bB {
		goto G
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bC
	if bC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	if f == 0 {
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bD + 1
ai:
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	df = m.G43
	if de == df {
		goto aj
	}
	W = b + 80 | 4
	j = c
	h = 0
	X = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	dg = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	dh = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[166])))
	if l == 0 {
		bQ = j
		bR = h
		goto ak
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bI + 1
al:
	e = m.Env.PyObject_Vectorcall(m, j, W, X, l)
	a = m.M
	if h == 0 {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto H
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bN {
		goto I
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bO
	if bO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if e != 0 {
		goto am
	}
	bP = 0
	bQ = bP
	bR = bP
ak:
	x = 0
	y = 190
	z = bQ
	A = bR
an:
	if z == 0 {
		goto u
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bZ {
		goto u
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b0
	if b0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if A == 0 {
		B = x
		C = y
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b1 {
		B = x
		C = y
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b2
	if b2 != 0 {
		B = x
		C = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	B = x
	C = y
	goto a
J:
	if 1073741823 < au {
		k = V
		goto d
	}
	bn = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		k = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = V
	goto d
ao:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if bl <= 1073741823 {
		goto ap
	}
	k = d
	goto d
K:
	c4 = m.G5
	if at != 0 {
		goto aq
	}
	bk = 0
	aA = bk
	aB = 188
	aC = bk
	aD = c4
	goto p
ar:
	c3 = m.Env.PyObject_GetAttr(m, R, a8)
	a = m.M
	at = c3
	goto K
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
as:
	a5 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[163])))
	i = Fn9760(m, cS, b+80, 1)
	a = m.M
	if i == 0 {
		goto ad
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[162])))
	c = Fn9761(m, i, cU)
	a = m.M
	if c == 0 {
		goto ae
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
	if s == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto L
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	cV = m.G5
	if d != cV {
		goto ao
	}
	cW = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[167])))
	cX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if a9 == 0 {
		goto ar
	}
	cY = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, R, a8)
	a = m.M
	at = cY
	goto K
w:
	o = 0
	switch l2 + -1 {
	case 0:
		an = o
		ao = o
		ap = o
		goto M
	case 1:
		aV = o
		aW = o
		goto N
	case 2:
		aT = o
		goto O
	case 3:
		goto at
	default:
		goto V
	}
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto b
x:
	aj = 0
	cB = m.G1
	cC = Fn9873(m, l3, l1+l2<<2, b+80, aj, b+64, l2, ae, cB+52661, aj)
	a = m.M
	if cC < aj {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aI != 0 {
		ak = aI
		goto au
	}
	cD = m.G30
	aJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aJ {
		goto av
	}
	cE = m.G30
	*(*int32)(unsafe.Add(a, uint32(cE))) = aJ + 1
av:
	aK = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	ak = aK
au:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aL != 0 {
		al = aL
		goto aw
	}
	cF = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[161])))
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aM {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aM + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	al = H
aw:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aN != 0 {
		am = aN
		goto ay
	}
	cG = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aO {
		goto az
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aO + 1
az:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	am = aP
ay:
	if l2 != 0 {
		P = ak
		d = am
		Q = al
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cI != 0 {
		P = ak
		d = am
		Q = al
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 52661
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 98896
	cJ = m.G10
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, I+98279, b+32)
	a = m.M
	goto f
y:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	goto x
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	goto y
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	goto z
U:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	goto A
M:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aY {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aY + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	if an != 0 {
		ar = an
		goto aF
	}
	cM = m.G30
	aZ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aZ {
		goto aG
	}
	cN = m.G30
	*(*int32)(unsafe.Add(a, uint32(cN))) = aZ + 1
aG:
	a0 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	ar = a0
aF:
	if ap != 0 {
		as = ap
		goto aH
	}
	cO = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[161])))
	a1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a1 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a1 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	as = O
aH:
	if ao != 0 {
		P = ar
		d = ao
		Q = as
		goto e
	}
	cP = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < a2 {
		goto aJ
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a2 + 1
aJ:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a3
	P = ar
	d = a3
	Q = as
	goto e
N:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aX {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aX + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	an = N
	ao = aV
	ap = aW
	goto M
O:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aU {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aU + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	aV = aT
	aW = L
	goto N
at:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aS {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aS + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	aT = K
	goto O
W:
	ba = p + 6863
	goto X
Y:
	bb = 1
	goto Z
aa:
	bc = p + 98896
	goto ab
aq:
	c5 = m.G5
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	au = c6
	V = at
	goto J
ap:
	bm = bl + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	au = bm
	V = d
	goto J
af:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aN
	}
	c9 = m.G11
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, bq, da)
	a = m.M
	if db == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	br = Fn9774(m, av)
	a = m.M
	if br == 0 {
		goto q
	}
	g = br
	goto F
ag:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bs {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bs + 1
aO:
	bt = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bt {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bt + 1
aP:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto P
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	u = aw
	bw = b + 80
	q = ax
	bx = 1
	goto ah
aj:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bE + 1
aQ:
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bF {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bF + 1
aR:
	ay = 2
	az = b + 80
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		W = az
		j = v
		h = w
		X = ay
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		W = az
		j = v
		h = w
		X = ay
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	W = az
	j = v
	h = w
	X = ay
	goto s
aS:
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Q:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b5 + 1
aT:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	b7 = m.Env.PyObject_VectorcallMethod(m, dm, b+80, int32(-2147483647), b6)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if b7 == 0 {
		goto ac
	}
	D = e
	cg = b7
	E = f
	ch = k
	goto C
am:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bS + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	di = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[169])))
	if n == 0 {
		bY = e
		goto aV
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bT + 1
aW:
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[170])))
	Y = m.Env.PyObject_VectorcallMethod(m, dk, b+80, int32(-2147483646), n)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto S
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	if Y != 0 {
		goto aS
	}
	bY = 0
aV:
	x = e
	y = 194
	z = bY
	A = 0
	goto an
}
