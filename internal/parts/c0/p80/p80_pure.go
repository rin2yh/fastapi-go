//go:build !arm64 && !amd64

package p80

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p79"
	"unsafe"
)

func Fn280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, e, k, l, f, g, n, h, y, o, z, c, p, q int32
	var d, A, r, s, i, t, B, u, v, C, D, E, F, G, H, j int32
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if x == 0 {
		j = -1
		goto b
	}
	e = l1 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	l = l3 << 2
	f = l2 + l
	g = l + l1 + 4
	n = k
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	o = m.Env.PyDict_GetItemRef(m, l0, y, b+28)
	a = m.M
	if o == 0 {
		c = h
		goto f
	}
	if o <= -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	c = h + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto g
	}
	q = 4
	if c < l4 {
		f = f + q
		g = g + q
		n = p
		h = c
		goto e
	}
g:
	if l4 <= c {
		j = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	A = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if A == d {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto i
	}
	i = l3<<2 + l1 + 4
	t = s
j:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B == r {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = i + 4
		t = u
		goto j
	}
i:
	v = Fn279(m, r, l1, e, b+20, l5)
	a = m.M
	if v == 1 {
		goto c
	}
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = m.G1
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+123879, b)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 32
	return j
c:
	H = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if H != 0 {
		goto h
	}
	goto a
	goto a
}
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 110951
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 30434
	cA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto X
	}
	aF = B + 6331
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
	cD = m.Env.PyErr_Format(m, cC, B+123345, b)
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
	Fn388(m, cq+110838, 926, cq+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X + 110951
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X + 30434
	dn = m.G10
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, X+123345, b+80)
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
	Fn388(m, b8+110838, j, b8+2422)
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
	ct = Fn524(m, l3, l1+l2<<2, b+128, ag, b+112, l2, ac, cs+110951, ag)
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
	aF = B + 7301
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
	bV = 30434
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU + bV
	dk = m.G25
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, bU+59554, b+64)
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
	cT = m.Env.PyErr_Format(m, cS, cQ+123429, b+32)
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
	a9 = 30434
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8 + a9
	cU = m.G25
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, a8+59554, b+48)
	a = m.M
	w = c
	x = e
	y = a7
	z = f
	goto d
aK:
	a9 = 123923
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
	bV = 123923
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 95549
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R + 123923
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, R+123345, b+16)
	a = m.M
d:
	b6 = m.G1
	Fn388(m, b6+95530, 1672, b6+2422)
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
	Fn388(m, bU+95530, j, bU+2422)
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
	ca = Fn524(m, l3, l1+l2<<2, b+72, ai, b+68, l2, ag, b9+95549, ai)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 95549
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 123923
	cb = m.G10
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, P+123345, b+48)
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
	Fn388(m, b1+95530, N, b1+2422)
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
	Fn388(m, bR+95530, ao, bR+2422)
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
	Fn388(m, bO+95530, 1683, bO+2422)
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
	dw = m.Env.PyErr_Format(m, dv, dt+81690, b)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 18358
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 30434
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, R+123345, b)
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
	Fn388(m, cv+18339, 4019, cv+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 18358
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 30434
	dE = m.G10
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, af+123345, b+32)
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
	Fn388(m, cg+18339, g, cg+2422)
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
	cD = Fn524(m, l3, aT, b+80, aq, b+64, l2, Q, cC+18358, aq)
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
	cy = Fn524(m, l3, aT, b+80, am, b+64, l2, Q, cx+18358, am)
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
func Fn1532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dJ = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 104996
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 123923
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, V+123345, b)
	a = m.M
b:
	cz = m.G1
	Fn1370(m, cz+104971, 278, cz+2819)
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
	Fn1370(m, cm+104971, k, cm+2819)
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
	aM = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[29])))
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
	cD = Fn1495(m, l3, l1+l2<<2, b+64, ah, b+60, l2, af, cC+104996, ah)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 104996
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 123923
	cE = m.G10
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, T+123345, b+32)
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
	ca = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[29])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[31])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[30])))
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
	b7 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[29])))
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
	c1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[32])))
	ak = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[33])))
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
	f = Fn1362(m, F, ba, bb)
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
	a5 = Fn1373(m, ak)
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
	c8 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[32])))
	an = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[34])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[35])))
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
	bk = Fn1373(m, an)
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
	dj = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dj
	w = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[37])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[38])))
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
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[39])))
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
	dq = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[32])))
	ar = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[34])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[40])))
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
	bP = Fn1373(m, ar)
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
	b0 = Fn1362(m, J, bY, bZ)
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
func Fn2919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, cy, b, n, X, Y, ay, Z, az, aa, aA, ab, aB, ac, aC, ad int32
	var aD, ae, aE, af, aF, cz, cA, aG, cB, aH, cC, aI, s, aJ, cD, aK int32
	var cE, aL, t, aM, cF, aN, cG, aO, u, aP, cH, aQ, cI, aR, v, aS int32
	var cJ, aT, cK, aU, w, aV, cL, aW, cM, aX, x, aY, cN, aZ, cO, a0 int32
	var y, cP, ag, cQ, ah, a1, ai, a2, aj, a3, ak, a4, al, a5, am, a6 int32
	var an, a7, ao, a8, a9, cR, ba, cS, bb, ap, bc, cT, bd, cU, be, aq int32
	var bf, cV, bg, cW, bh, ar, bi, cX, bj, cY, bk, as, bl, cZ, bm, c0 int32
	var bn, at, bo, c1, bp, c2, bq, au, br, c3, bs, c4, bt, o, c5, bu int32
	var bv, c6, c7, c8, f, g, h, i, j, k, l, bw, z, av, aw, bx int32
	var c9, by, bz, d, da, db, bA, bB, bC, bD, c, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, dc, A, dd, de, bN, df, B, bO, bP, p, bQ, bR int32
	var bS, bT, bU, bV, e, C, bW, bX, D, bY, bZ, E, b0, b1, F, b2 int32
	var b3, G, b4, b5, H, b6, b7, I, b8, b9, J, ca, cb, K, cc, cd int32
	var ce, L, dg, dh, di, N, cf, cg, O, ch, ci, P, cj, ck, Q, cl int32
	var cm, R, cn, co, S, cp, cq, T, cr, cs, U, ct, cu, V, cv, cw int32
	var cx, q int32
	var W, dj, dk, dl, dm, dn, r int64
	_, _, _, _ = c5, c8, da, di
	ax = 0
	cy = m.G0
	b = cy - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ax
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	n = m.G1
	dj = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dn
	if l3 == ax {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto e
	}
	if X == 0 {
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
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 80554
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30434
	c5 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Q
	}
	bu = o + 6331
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	if l2 < 2 {
		goto S
	}
	bv = 8
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, o+123345, b)
	a = m.M
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if O == 0 {
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ch {
		goto f
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ci
	if ci != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if P == 0 {
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cj {
		goto g
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ck
	if ck != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Q == 0 {
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cl {
		goto h
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm
	if cm != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if R == 0 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cn {
		goto i
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = co
	if co != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if S == 0 {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cp {
		goto j
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cq
	if cq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if T == 0 {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cr {
		goto k
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cs
	if cs != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if U == 0 {
		goto l
	}
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ct {
		goto l
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	if cu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if V == 0 {
		goto m
	}
	cv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cv {
		goto m
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cw
	if cw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	cx = m.G1
	Fn2373(m, cx+80534, 176, cx+2299)
	a = m.M
	q = 0
c:
	m.G0 = b + 160
	return q
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if N == 0 {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cf {
		goto b
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cg
	if cg != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 80554
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 30434
	dg = m.G10
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, L+123345, b+32)
	a = m.M
	goto e
a:
	bw = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[46])))
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[47])))
	if bx < 1 {
		goto G
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if c9 != 44 {
		goto G
	}
	by = m.G1
	bz = bx + -1
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[47]))) = bz
	d = *(*int32)(unsafe.Add(a, uint32(by+917812+bz<<2)+4072))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(d))) = r
	da = m.Env.PyObject_Init(m, d, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
U:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aw
	bE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bE {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bE + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = av
	bF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bF {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bF + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bG + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bH + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bI + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bK {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bK + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bL + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bM + 1
ad:
	dc = m.G2
	A = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[48])))
	de = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[49])))
	bN = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[50])))
	df = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[51])))
	B = Fn2885(m, dd, dc+1384, de, c, bN, bN, df)
	a = m.M
	if B == 0 {
		p = c
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		e = B
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP == 0 {
		bU = c
		bV = B
		goto H
	}
	e = B
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if E == 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b0 {
		goto q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b1
	if b1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if F == 0 {
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b2 {
		goto r
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b3
	if b3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	G = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if G == 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b4 {
		goto s
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b5
	if b5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	H = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if H == 0 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b6 {
		goto t
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b7
	if b7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	I = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if I == 0 {
		goto u
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b8 {
		goto u
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b9
	if b9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if J == 0 {
		goto v
	}
	ca = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ca {
		goto v
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cb
	if cb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	K = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if K == 0 {
		q = e
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cc {
		q = e
		goto c
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cd
	if cd != 0 {
		q = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	q = e
	goto c
w:
	switch l2 + -2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	case 5:
		goto N
	case 6:
		goto ae
	default:
		goto P
	}
x:
	cz = m.G1
	cA = Fn2868(m, l3, l1+l2<<2, b+64, b+112, l2, X, cz+80554)
	a = m.M
	if cA < 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG != 0 {
		s = aG
		goto af
	}
	cB = m.G61
	aH = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aH {
		goto ag
	}
	cC = m.G61
	*(*int32)(unsafe.Add(a, uint32(cC))) = aH + 1
ag:
	aI = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	s = aI
af:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ != 0 {
		t = aJ
		goto ah
	}
	cD = m.G61
	aK = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aK {
		goto ai
	}
	cE = m.G61
	*(*int32)(unsafe.Add(a, uint32(cE))) = aK + 1
ai:
	aL = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	t = aL
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aM != 0 {
		u = aM
		goto aj
	}
	cF = m.G61
	aN = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aN {
		goto ak
	}
	cG = m.G61
	*(*int32)(unsafe.Add(a, uint32(cG))) = aN + 1
ak:
	aO = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	u = aO
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP != 0 {
		v = aP
		goto al
	}
	cH = m.G61
	aQ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aQ {
		goto am
	}
	cI = m.G61
	*(*int32)(unsafe.Add(a, uint32(cI))) = aQ + 1
am:
	aR = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	v = aR
al:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aS != 0 {
		w = aS
		goto an
	}
	cJ = m.G61
	aT = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aT {
		goto ao
	}
	cK = m.G61
	*(*int32)(unsafe.Add(a, uint32(cK))) = aT + 1
ao:
	aU = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	w = aU
an:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aV != 0 {
		x = aV
		goto ap
	}
	cL = m.G61
	aW = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aW {
		goto aq
	}
	cM = m.G61
	*(*int32)(unsafe.Add(a, uint32(cM))) = aW + 1
aq:
	aX = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX
	x = aX
ap:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aY != 0 {
		y = aY
		goto ar
	}
	cN = m.G61
	aZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aZ {
		goto as
	}
	cO = m.G61
	*(*int32)(unsafe.Add(a, uint32(cO))) = aZ + 1
as:
	a0 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a0
	y = a0
ar:
	if 1 < uint32(l2) {
		f = t
		g = s
		h = u
		i = v
		j = w
		k = x
		l = y
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if cP == 0 {
		ce = l2
		goto F
	}
	ag = l2 + 1
	if ag == 2 {
		f = t
		g = s
		h = u
		i = v
		j = w
		k = x
		l = y
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b+112+ag<<2)))
	if cQ == 0 {
		ce = ag
		goto F
	}
	f = t
	g = s
	h = u
	i = v
	j = w
	k = x
	l = y
	goto a
y:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aF {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aF + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	goto x
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	goto y
A:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aD + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	goto z
B:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	goto A
C:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	goto B
D:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aa
	goto C
E:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	goto D
O:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ay {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Y
	goto E
I:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a7 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a7 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a8 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a9 != 0 {
		ap = a9
		goto aD
	}
	cR = m.G61
	ba = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ba {
		goto aE
	}
	cS = m.G61
	*(*int32)(unsafe.Add(a, uint32(cS))) = ba + 1
aE:
	bb = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	ap = bb
aD:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bc != 0 {
		aq = bc
		goto aF
	}
	cT = m.G61
	bd = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < bd {
		goto aG
	}
	cU = m.G61
	*(*int32)(unsafe.Add(a, uint32(cU))) = bd + 1
aG:
	be = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = be
	aq = be
aF:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bf != 0 {
		ar = bf
		goto aH
	}
	cV = m.G61
	bg = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < bg {
		goto aI
	}
	cW = m.G61
	*(*int32)(unsafe.Add(a, uint32(cW))) = bg + 1
aI:
	bh = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bh
	ar = bh
aH:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bi != 0 {
		as = bi
		goto aJ
	}
	cX = m.G61
	bj = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < bj {
		goto aK
	}
	cY = m.G61
	*(*int32)(unsafe.Add(a, uint32(cY))) = bj + 1
aK:
	bk = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bk
	as = bk
aJ:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bl != 0 {
		at = bl
		goto aL
	}
	cZ = m.G61
	bm = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < bm {
		goto aM
	}
	c0 = m.G61
	*(*int32)(unsafe.Add(a, uint32(c0))) = bm + 1
aM:
	bn = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bn
	at = bn
aL:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bo != 0 {
		au = bo
		goto aN
	}
	c1 = m.G61
	bp = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < bp {
		goto aO
	}
	c2 = m.G61
	*(*int32)(unsafe.Add(a, uint32(c2))) = bp + 1
aO:
	bq = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bq
	au = bq
aN:
	br = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if br != 0 {
		f = aq
		g = ap
		h = ar
		i = as
		j = at
		k = au
		l = br
		goto a
	}
	c3 = m.G61
	bs = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < bs {
		goto aP
	}
	c4 = m.G61
	*(*int32)(unsafe.Add(a, uint32(c4))) = bs + 1
aP:
	bt = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bt
	f = aq
	g = ap
	h = ar
	i = as
	j = at
	k = au
	l = bt
	goto a
J:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a6 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a6 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	goto I
K:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a5 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a5 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	goto J
L:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a4 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak
	goto K
M:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a3 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
	goto L
N:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a2 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a2 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ai
	goto M
ae:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a1 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a1 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	goto N
Q:
	bu = o + 7301
	goto R
S:
	bv = 2
	goto T
H:
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	e = bV
	goto d
n:
	bQ = m.G1
	Fn2373(m, bQ+80534, 176, bQ+2299)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bR {
		e = 0
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bS
	bT = 0
	if bS != 0 {
		e = bT
		goto d
	}
	bU = p
	bV = bT
	goto H
G:
	db = *(*int32)(unsafe.Add(a, uint32(z)+152))
	bA = m.T0[db].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if bA != 0 {
		c = bA
		goto U
	}
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		p = bB
		goto n
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	p = bD
	goto n
}
func Fn3226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, ch, b, ci, T, U, aq, cj, ck, x, Q, cl, cm, cn, R, ar int32
	var c, co, as, cp, at, cq, S, cr, cs, ct, au, av, cu, d, aw, ax int32
	var cv, V, cw, D, ay, az, cx, cy, cz, aA, k, cA, aB, cB, aC, cC int32
	var cD, l, W, aD, aE, aF, cE, aG, cF, aH, cG, cH, y, aI, aJ, X int32
	var aK, aL, aM, Y, cI, cJ, v, cK, cL, Z, aa, aN, aO, aP, aQ, aR int32
	var ab, E, aS, cM, cN, F, aT, aU, G, aV, aW, aX, aY, aZ, cO, ac int32
	var cP, H, a0, a1, cQ, cR, cS, a2, n, cT, a3, cU, a4, cV, cW, o int32
	var ad, a5, a6, cX, a7, cY, a8, cZ, c0, z, a9, ba, ae, bb, bc, bd int32
	var c1, be, c2, bf, c3, bg, c4, c5, bh, c6, af, c7, I, bi, bj, c8 int32
	var c9, da, bk, p, db, bl, dc, bm, dd, de, q, ag, bn, bo, df, bp int32
	var dg, bq, dh, di, A, br, bs, ah, bt, bu, bv, ai, dj, dk, w, dl int32
	var dm, aj, ak, bw, bx, by, bz, bA, al, J, bB, dn, do, K, bC, bD int32
	var L, bE, bF, bG, am, bH, dp, an, dq, N, bI, bJ, dr, ds, dt, bK int32
	var r, du, bL, dv, bM, dw, dx, s, ao, bN, bO, dy, bP, dz, bQ, dA int32
	var dB, B, bR, bS, bT, bU, bV, bW, bX, bY, bZ, dC, b0, dD, b1, dE int32
	var dF, O, b2, b3, b4, b5, b6, b7, b8, b9, ca, C, t, u, cb, e int32
	var f, g, h, cc, cd, i, j, ce, cf, cg, P int32
	var dG int64
	_, _ = cn, ct
	ap = 0
	ch = m.G0
	b = ch - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	ci = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dG
	if l3 == ap {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto d
	}
	if T == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 49686
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 123923
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, S+123345, b)
	a = m.M
d:
	cg = m.G1
	Fn3107(m, cg+49616, 95, cg+1930)
	a = m.M
	P = 0
f:
	m.G0 = b + 64
	return P
j:
	aw = 0
	if d != 0 {
		goto N
	}
	C = 106
e:
	t = 0
	u = C
b:
	cb = 0
	e = t
	f = cb
	g = cb
	h = u
a:
	Fn3088(m, d)
	a = m.M
	Fn3088(m, g)
	a = m.M
	Fn3088(m, f)
	a = m.M
	Fn3088(m, e)
	a = m.M
	cc = m.G1
	Fn3107(m, cc+49616, h, cc+1930)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cd == 0 {
		P = aw
		goto f
	}
	i = cd
	j = aw
c:
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		P = j
		goto f
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		P = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	P = j
	goto f
O:
	cu = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	d = cu
	goto j
P:
	if x == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
g:
	co = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[53])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if at == 0 {
		goto O
	}
	cq = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	d = cq
	goto j
h:
	if l2 != 1 {
		goto M
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	c = R
	goto g
i:
	cj = m.G1
	ck = Fn3208(m, l3, l1+l2<<2, b+56, b+52, l2, T, cj+49686)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ck < 0 {
		goto P
	}
	if l2 != 0 {
		c = x
		goto g
	}
	if x != 0 {
		c = x
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 49686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 123923
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, Q+123345, b+32)
	a = m.M
	goto d
L:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	goto i
N:
	ax = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[54])))
	V = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[55])))
	cw = *(*int32)(unsafe.Add(a, uint32(V)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cv, V, cw)
	a = m.M
	if D == 0 {
		goto S
	}
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ay {
		k = D
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ay + 1
	k = D
k:
	cA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[56])))
	cB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aC == 0 {
		goto T
	}
	cC = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, k, aB)
	a = m.M
	l = cC
U:
	W = 107
	if l != 0 {
		goto V
	}
	aD = 0
	e = aD
	f = aD
	g = k
	h = W
	goto a
l:
	C = 107
	goto e
S:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto W
	}
	cx = m.G11
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, az, cy)
	a = m.M
	if cz == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aA = Fn3110(m, V)
	a = m.M
	if aA == 0 {
		goto l
	}
	k = aA
	goto k
T:
	cD = m.Env.PyObject_GetAttr(m, k, aB)
	a = m.M
	l = cD
	goto U
V:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	cE = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[57])))
	cF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if aH == 0 {
		goto X
	}
	cG = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, l, aG)
	a = m.M
	y = cG
Y:
	if y == 0 {
		bR = l
		bS = W
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	X = 0
	aK = Fn3214(m, d, y)
	a = m.M
	if X <= aK {
		goto Z
	}
	e = 0
	f = X
	g = y
	h = W
	goto a
X:
	cH = m.Env.PyObject_GetAttr(m, l, aG)
	a = m.M
	y = cH
	goto Y
p:
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	C = ca
	goto e
q:
	t = 0
	u = 109
	goto b
r:
	t = 0
	u = 111
	goto b
s:
	t = 0
	u = 113
	goto b
aa:
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bU {
		goto t
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bV
	if bV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	bW = 0
	bX = Fn3214(m, d, B)
	a = m.M
	if bW <= bX {
		goto ab
	}
	e = bW
	f = 0
	g = B
	h = ao
	goto a
n:
	bT = 0
	e = bT
	f = bR
	g = bT
	h = bS
	goto a
Z:
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	if aK == 0 {
		goto ac
	}
	Y = 108
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[58])))
	v = Fn3099(m, cJ)
	a = m.M
	if v == 0 {
		C = Y
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cL = m.G43
	if cK == cL {
		goto ad
	}
	aR = b + 60
	ab = 0
	E = v
	aS = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cN
	F = Fn3100(m, E, aR, aS)
	a = m.M
	Fn3088(m, ab)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto v
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	if F == 0 {
		C = Y
		goto e
	}
	G = 0
	Fn3141(m, F, G, G, G)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aV {
		t = G
		u = Y
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	aX = 108
	aY = 0
	if aW != 0 {
		e = G
		f = aY
		g = aY
		h = aX
		goto a
	}
	b9 = F
	ca = aX
	goto p
ac:
	aZ = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[54])))
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[55])))
	cP = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cO, ac, cP)
	a = m.M
	if H == 0 {
		goto af
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		n = H
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a0 + 1
	n = H
w:
	cT = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[56])))
	cU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if a4 == 0 {
		goto ag
	}
	cV = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, n, a3)
	a = m.M
	o = cV
ah:
	ad = 109
	if o != 0 {
		goto ai
	}
	e = 0
	f = X
	g = n
	h = ad
	goto a
ad:
	Z = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aN {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aN + 1
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aO + 1
ak:
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	aR = b + 56
	ab = aa
	E = Z
	aS = 2
	goto ae
af:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto al
	}
	cQ = m.G11
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, a1, cR)
	a = m.M
	if cS == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	a2 = Fn3110(m, ac)
	a = m.M
	if a2 == 0 {
		goto q
	}
	n = a2
	goto w
ag:
	cW = m.Env.PyObject_GetAttr(m, n, a3)
	a = m.M
	o = cW
	goto ah
ai:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	cX = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[60])))
	cY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if a8 == 0 {
		goto am
	}
	cZ = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, o, a7)
	a = m.M
	z = cZ
an:
	if z == 0 {
		t = o
		u = ad
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto z
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	ae = 0
	bb = Fn3214(m, d, z)
	a = m.M
	if ae <= bb {
		goto ao
	}
	e = 0
	f = ae
	g = z
	h = ad
	goto a
am:
	c0 = m.Env.PyObject_GetAttr(m, o, a7)
	a = m.M
	z = c0
	goto an
ao:
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto A
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	if bb == 0 {
		goto ap
	}
	c1 = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < be {
		goto aq
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = be + 1
aq:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	c3 = m.G5
	if 1073741823 < bf {
		i = c
		j = c3
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	c4 = m.G5
	if bg != 0 {
		i = c
		j = c4
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c5 = m.G5
	i = c
	j = c5
	goto c
ap:
	bh = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[54])))
	af = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[55])))
	c7 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, c6, af, c7)
	a = m.M
	if I == 0 {
		goto ar
	}
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bi {
		p = I
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bi + 1
	p = I
B:
	db = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[56])))
	dc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bm == 0 {
		goto as
	}
	dd = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, p, bl)
	a = m.M
	q = dd
at:
	ag = 111
	if q != 0 {
		goto au
	}
	e = 0
	f = ae
	g = p
	h = ag
	goto a
ar:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto av
	}
	c8 = m.G11
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, bj, c9)
	a = m.M
	if da == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bk = Fn3110(m, af)
	a = m.M
	if bk == 0 {
		goto r
	}
	p = bk
	goto B
as:
	de = m.Env.PyObject_GetAttr(m, p, bl)
	a = m.M
	q = de
	goto at
au:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto C
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	df = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[61])))
	dg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bq == 0 {
		goto aw
	}
	dh = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, q, bp)
	a = m.M
	A = dh
ax:
	if A == 0 {
		t = q
		u = ag
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto D
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	ah = 0
	bt = Fn3214(m, d, A)
	a = m.M
	if ah <= bt {
		goto ay
	}
	e = ah
	f = 0
	g = A
	h = ag
	goto a
aw:
	di = m.Env.PyObject_GetAttr(m, q, bp)
	a = m.M
	A = di
	goto ax
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	if bt == 0 {
		goto az
	}
	ai = 112
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[62])))
	w = Fn3099(m, dk)
	a = m.M
	if w == 0 {
		C = ai
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dm = m.G43
	if dl == dm {
		goto aA
	}
	bA = b + 60
	al = 0
	J = w
	bB = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do
	K = Fn3100(m, J, bA, bB)
	a = m.M
	Fn3088(m, al)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto F
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bD
	if bD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	if K == 0 {
		C = ai
		goto e
	}
	L = 0
	Fn3141(m, K, L, L, L)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		t = L
		u = ai
		goto b
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	bG = 112
	am = 0
	if bF == am {
		b9 = K
		ca = bG
		goto p
	}
	e = L
	f = am
	g = am
	h = bG
	goto a
az:
	bH = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[54])))
	an = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[55])))
	dq = *(*int32)(unsafe.Add(a, uint32(an)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dp, an, dq)
	a = m.M
	if N == 0 {
		goto aC
	}
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bI {
		r = N
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bI + 1
	r = N
G:
	du = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[56])))
	dv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bM == 0 {
		goto aD
	}
	dw = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, r, bL)
	a = m.M
	s = dw
aE:
	ao = 113
	if s != 0 {
		goto aF
	}
	e = ah
	f = 0
	g = r
	h = ao
	goto a
aA:
	aj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bw {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bw + 1
aG:
	bx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bx {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bx + 1
aH:
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto H
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	bA = b + 56
	al = ak
	J = aj
	bB = 2
	goto aB
aC:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto aI
	}
	dr = m.G11
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, bJ, ds)
	a = m.M
	if dt == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bK = Fn3110(m, an)
	a = m.M
	if bK == 0 {
		goto s
	}
	r = bK
	goto G
aD:
	dx = m.Env.PyObject_GetAttr(m, r, bL)
	a = m.M
	s = dx
	goto aE
aF:
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bN {
		goto I
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bO
	if bO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	dy = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[64])))
	dz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bQ == 0 {
		goto aJ
	}
	dA = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, s, bP)
	a = m.M
	B = dA
aK:
	if B != 0 {
		goto aa
	}
	bR = s
	bS = ao
	goto n
aJ:
	dB = m.Env.PyObject_GetAttr(m, s, bP)
	a = m.M
	B = dB
	goto aK
ab:
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bY {
		goto J
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bZ
	if bZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	if bX == 0 {
		goto aL
	}
	dC = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[65])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if b1 == 0 {
		goto aM
	}
	dE = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, c, b0)
	a = m.M
	O = dE
aN:
	if O != 0 {
		goto aO
	}
	t = 0
	u = 114
	goto b
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto K
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	b6 = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < b7 {
		i = c
		j = b6
		goto c
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = b7 + 1
	i = c
	j = b8
	goto c
aM:
	dF = m.Env.PyObject_GetAttr(m, c, b0)
	a = m.M
	O = dF
	goto aN
aO:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(b2 <= 1073741823) {
		i = c
		j = O
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		i = c
		j = O
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = c
	j = O
	goto c
}
func Fn3683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, cp, b, d, cq, cr, az, cs, ct, cu, ae, aA, cv, e, u, aB int32
	var aC, aD, aE, aF, K, cw, af, aG, aH, ag, q, aI, A, ah, aJ, aK int32
	var ai, aL, cx, aj, cy, B, aM, aN, cz, cA, cB, ak, aO, l, cC, cD int32
	var L, N, aP, aQ, aR, aS, aT, C, v, aU, cE, w, aV, aW, aX, aY int32
	var aZ, a0, a1, O, a2, a3, cF, P, cG, al, r, cH, a4, am, a5, an int32
	var a6, cI, cJ, n, ao, g, h, a7, cK, cL, cM, D, a8, a9, ba, bb int32
	var bc, bd, cN, ap, cO, E, be, bf, cP, cQ, cR, bg, i, cS, cT, F int32
	var G, bh, bi, aq, bj, bk, o, Q, s, R, bl, cU, bm, bn, bo, bp int32
	var bq, f, br, cV, cW, cX, ar, bs, as, bt, bu, bv, bw, S, bx, by int32
	var bz, T, bA, bB, bC, bD, bE, bF, j, U, bG, bH, bI, V, bJ, bK int32
	var bL, W, bM, bN, bO, bP, cY, t, p, cZ, bQ, c0, c1, c2, c3, c4 int32
	var at, bR, bS, au, c5, bT, av, bU, c6, c7, aw, bV, x, bW, bX, c8 int32
	var c9, X, bY, bZ, b0, b1, b2, y, Y, Z, da, db, aa, b3, b4, b5 int32
	var b6, b7, b8, ax, k, b9, ab, ca, cb, cc, cd, ce, cf, c, dc, H int32
	var I, cg, ch, J, ac, ci, cj, ad, ck, cl, dd, cm, ay, de, cn, co int32
	var df int64
	_ = db
	z = 0
	cp = m.G0
	b = cp - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cq {
	case 0:
		goto U
	case 1:
		goto V
	default:
		cn = b
		co = z
	}
W:
	m.G0 = cn + 32
	return co
B:
	de = *(*int32)(unsafe.Add(a, uint32(ay)+28))
	cn = ay
	co = de
	goto W
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3450(m, l0)
	a = m.M
	ay = b
	goto B
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ac == 0 {
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ci {
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cj
	if cj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
g:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ad == 0 {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ck {
		goto h
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cl
	if cl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
h:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dd == 0 {
		goto b
	}
	cm = m.G1
	Fn3644(m)
	a = m.M
	Fn3437(m, cm+39447, J, cm+1025)
	a = m.M
	goto b
C:
	if H == 0 {
		J = I
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cg {
		J = I
		goto c
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ch
	if ch != 0 {
		J = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	J = I
	goto c
a:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	H = dc
	I = c
	goto C
i:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	al = cG
X:
	r = *(*int32)(unsafe.Add(a, uint32(al)))
	if r == 0 {
		goto Y
	}
	cH = m.G5
	if r != cH {
		goto Z
	}
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if a4 != 0 {
		al = a4
		goto X
	}
	am = 0
	n = P
	ao = am
	g = am
	h = am
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a7 + 1
ab:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cK
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	D = m.Env.PyObject_VectorcallMethod(m, cM, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if D != 0 {
		goto ac
	}
	j = 477
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bI
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if V == bI {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bJ {
		goto k
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bK
	if bK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bL
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if W == bL {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cY = m.G70
	if bP == bO {
		k = j
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	p = *(*int32)(unsafe.Add(a, uint32(cY)))
	if t == p {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(cZ)+84))
	if bQ&67108864 == 0 {
		goto ad
	}
	c0 = Fn3633(m, t, p)
	a = m.M
	aw = c0
E:
	if aw == 0 {
		k = j
		goto d
	}
m:
	bV = m.G1
	Fn3437(m, bV+39371, j, bV+1025)
	a = m.M
	Fn3634(m, l1, b+24, b+20, b+16)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bW {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bW + 1
ae:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	X = m.Env.PyObject_VectorcallMethod(m, c9, b, int32(-2147483647), bX)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bY {
		goto F
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ
	if bZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if X != 0 {
		goto af
	}
	k = 480
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ao
	if ab == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ca {
		goto n
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cb
	if cb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
n:
	if g == 0 {
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cc {
		goto o
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cd
	if cd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if h == 0 {
		c = k
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		c = k
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	if cf != 0 {
		c = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = k
	goto a
G:
	cC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cD = m.G43
	if cC == cD {
		goto ag
	}
	aT = b | 4
	C = l
	v = 0
	aU = -2147483645
ah:
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	cE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cE
	df = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(df, int64(32))
	w = Fn3427(m, C, aT, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	if v == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto H
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if w != 0 {
		goto ai
	}
	c = 475
	goto a
V:
	if l2 != 0 {
		goto aj
	}
	c = 475
	goto a
U:
	cr = m.G5
	if l2 == cr {
		goto ak
	}
	az = 448
	if l2 == 0 {
		c = az
		goto a
	}
	cs = m.G1
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	m.Env.PyErr_SetString(m, cu, cs+78268)
	a = m.M
	c = az
	goto a
ak:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aA {
		e = ae
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aA + 1
	cv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = cv
al:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	u = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	if u == 0 {
		H = e
		I = 474
		goto C
	}
	aB = 474
	aC = Fn3674(m, u, e)
	a = m.M
	if aC < 0 {
		c = aB
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto I
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	if aC == aF {
		goto am
	}
	K = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	if K == 0 {
		c = aB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = cw
	q = K
an:
	if 1073741823 < ag {
		goto J
	}
	aI = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
	if A == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	if A != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto K
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK
	if aK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
K:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	aL = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[68])))
	aj = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[69])))
	cy = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cx, aj, cy)
	a = m.M
	if B == ai {
		goto ao
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aM + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	l = B
	goto G
am:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		aH = af
		goto aq
	}
	aG = af + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	aH = aG
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	ag = aH
	q = e
	goto an
ao:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto L
	}
	cz = m.G11
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aN, cA)
	a = m.M
	if cB != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	c = 475
	goto a
L:
	ak = Fn3440(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	if ak != 0 {
		l = ak
		goto G
	}
	c = 475
	goto a
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aO {
		P = l2
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aO + 1
	P = l2
	goto i
ag:
	L = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aP {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aP + 1
as:
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aQ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aQ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto M
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	aT = b
	C = N
	v = L
	aU = 4
	goto ah
ai:
	aZ = Fn3655(m, l0, w, b+28)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto N
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a1
	if a1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	if aZ == 1 {
		goto au
	}
	if aZ != 0 {
		J = 475
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	P = cF
	goto i
au:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a2 {
		goto r
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a3
	if a3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ay = b
	goto B
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a5 + 1
av:
	an = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a6 + 1
aw:
	cI = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	n = cJ
	ao = r
	g = an
	h = cI
	goto aa
ac:
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto O
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bc
	bd = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[68])))
	ap = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[70])))
	cO = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cN, ap, cO)
	a = m.M
	if E == bc {
		goto ax
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		i = E
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = be + 1
	i = E
P:
	cS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cT = m.G43
	if cS == cT {
		goto ay
	}
	o = 0
	Q = b + 4
	s = i
	R = -2147483648
s:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	cU = Fn3427(m, s, Q, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cU
	if o == bl {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto t
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bo {
		goto Q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bp
	if bp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	bq = 478
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f == 0 {
		j = bq
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = br + 1
az:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cV
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	ar = m.Env.PyObject_VectorcallMethod(m, cX, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if bs < 1073741824 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
u:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bw
	if ar == bw {
		j = bq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	if S == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bx {
		goto v
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = by
	if by != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = ao
	if T == 0 {
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bA {
		goto w
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bB
	if bB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	if g == 0 {
		goto x
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto x
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if h == 0 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		goto b
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bF
	if bF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
ax:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto R
	}
	cP = m.G11
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, bf, cQ)
	a = m.M
	if cR != 0 {
		goto aB
	}
	j = 478
	goto e
R:
	bg = Fn3440(m, ap)
	a = m.M
	if bg != 0 {
		i = bg
		goto P
	}
	j = 478
	goto e
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
ay:
	F = *(*int32)(unsafe.Add(a, uint32(i)+8))
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bh + 1
aC:
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bi + 1
aD:
	aq = 1
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		o = G
		Q = b
		s = F
		R = aq
		goto s
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		o = G
		Q = b
		s = F
		R = aq
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = G
	Q = b
	s = F
	R = aq
	goto s
aA:
	as = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bu = as
aF:
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto u
aE:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt
	goto aF
ad:
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+84))
	if -1 < c2 {
		goto f
	}
	if -1 < bQ {
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if c3&1073741824 == 0 {
		goto f
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if c4&64 == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if at == 0 {
		goto aG
	}
	bR = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if bR < 1 {
		k = j
		goto d
	}
	bS = bR
	au = at + 16
aH:
	c5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if c5 == p {
		goto m
	}
	bT = bS + -1
	if bT == 0 {
		k = j
		goto d
	}
	bS = bT
	au = au + 4
	goto aH
f:
	c7 = m.Env.PyErr_GivenExceptionMatches(m, t, p)
	a = m.M
	aw = c7
	goto E
aG:
	av = t
aI:
	if av == 0 {
		goto aJ
	}
	bU = *(*int32)(unsafe.Add(a, uint32(av)+128))
	if bU != p {
		av = bU
		goto aI
	}
	goto m
aJ:
	c6 = m.G14
	aw = base.B2i32(p == c6)
	goto E
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
S:
	b2 = m.Env.PyThreadState_Get(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Z == 0 {
		goto T
	}
	da = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if da == y {
		goto T
	}
	db = m.Env.PyException_SetTraceback(m, Z, y)
	a = m.M
T:
	aa = *(*int32)(unsafe.Add(a, uint32(b2)+88))
	*(*int32)(unsafe.Add(a, uint32(b2)+88)) = Z
	if aa == 0 {
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b3 {
		goto y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4
	if b4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
y:
	if Y == 0 {
		goto z
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b5 {
		goto z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b6
	if b6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	if y == 0 {
		goto A
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		goto A
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b8
	if b8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	k = 481
	goto d
}
func Fn4686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, cj, b, k, H, I, aw, J, ax, K, ay, L, az, N, aA, O int32
	var aB, P, aC, Q, aD, R, aE, ck, cl, cm, cn, S, aF, aG, co, p int32
	var aH, T, aI, cp, aJ, cq, aK, U, aL, cr, aM, cs, aN, V, aO, ct int32
	var aP, cu, aQ, W, aR, cv, aS, cw, aT, X, aU, cx, aV, cy, aW, Y int32
	var aX, cz, aY, cA, aZ, Z, a0, cB, a1, cC, a2, aa, a3, cD, a4, cE int32
	var a5, ab, cF, q, cG, cH, cI, ac, a6, ad, a7, ae, a8, af, a9, ag int32
	var ba, ah, bb, ai, bc, r, bd, be, aj, bf, cJ, bg, cK, ak, bh, bi int32
	var cL, s, bj, al, bk, cM, bl, cN, bm, am, bn, cO, bo, cP, bp, an int32
	var bq, cQ, br, cR, bs, ao, bt, cS, bu, cT, bv, ap, bw, cU, bx, cV int32
	var by, aq, bz, cW, bA, cX, bB, ar, bC, cY, bD, cZ, bE, as, bF, c0 int32
	var bG, c1, bH, t, u, v, w, x, y, z, A, B, c2, l, c, n int32
	var c3, bI, bJ, bK, c4, c5, c6, at, C, bL, bM, bN, bO, f, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, bP, dz, bQ, dA, dB, bR int32
	var bS, bT, dC, dD, g, dE, bU, dF, bV, dG, dH, i, bW, bX, dI, dJ int32
	var dK, bY, bZ, b0, dL, b1, dM, b2, dN, dO, j, dP, dQ, dR, b3, b4 int32
	var b5, b6, b7, D, E, b8, b9, d, e, ca, cb, cc, cd, h, ce, au int32
	var av, F, cf, cg, ch, ci int32
	var o, dS, dT, dU, dV, dW, dX int64
	_, _, _ = cI, c3, c6
	G = 0
	cj = m.G0
	b = cj - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = G
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	k = m.G1
	dS = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dX
	if l3 == G {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto e
	}
	if H == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 103078
	c3 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto F
	}
	bI = n + 6331
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	if l2 < 1 {
		goto H
	}
	bJ = 9
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bJ
	if l2 < 1 {
		goto J
	}
	bK = n + 30434
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bK
	c4 = m.G10
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, n+123345, b)
	a = m.M
e:
	at = 0
L:
	C = *(*int32)(unsafe.Add(a, uint32(b+112+at)))
	if C == 0 {
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bL {
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bM
	if bM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	bN = at + 4
	if bN != 44 {
		at = bN
		goto L
	}
	bO = m.G1
	Fn4407(m, bO+102575, 177, bO+2647)
	a = m.M
	ci = 0
M:
	m.G0 = b + 160
	return ci
g:
	av = 0
N:
	F = *(*int32)(unsafe.Add(a, uint32(b+112+av)))
	if F == 0 {
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cf {
		goto h
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cg
	if cg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	ch = av + 4
	if ch != 44 {
		av = ch
		goto N
	}
	ci = au
	goto M
b:
	ce = m.G1
	Fn4407(m, ce+102575, h, ce+2647)
	a = m.M
	au = 0
	goto g
O:
	f = 192
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[80])))
	c9 = m.Env.PyDict_SetItem(m, c, c8, c2)
	a = m.M
	if c9 < 0 {
		d = f
		e = c
		goto a
	}
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[81])))
	dc = m.Env.PyDict_SetItem(m, c, db, t)
	a = m.M
	if dc < 0 {
		d = f
		e = c
		goto a
	}
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[82])))
	df = m.Env.PyDict_SetItem(m, c, de, u)
	a = m.M
	if df < 0 {
		d = f
		e = c
		goto a
	}
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[83])))
	di = m.Env.PyDict_SetItem(m, c, dh, v)
	a = m.M
	if di < 0 {
		d = f
		e = c
		goto a
	}
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[84])))
	dl = m.Env.PyDict_SetItem(m, c, dk, w)
	a = m.M
	if dl < 0 {
		d = f
		e = c
		goto a
	}
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[85])))
	do = m.Env.PyDict_SetItem(m, c, dn, x)
	a = m.M
	if do < 0 {
		d = f
		e = c
		goto a
	}
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[86])))
	dr = m.Env.PyDict_SetItem(m, c, dq, y)
	a = m.M
	if dr < 0 {
		d = f
		e = c
		goto a
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[87])))
	du = m.Env.PyDict_SetItem(m, c, dt, z)
	a = m.M
	if du < 0 {
		d = f
		e = c
		goto a
	}
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[88])))
	dx = m.Env.PyDict_SetItem(m, c, dw, A)
	a = m.M
	if dx < 0 {
		d = f
		e = c
		goto a
	}
	dy = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[89])))
	dz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dz)+76))
	if bQ == 0 {
		goto P
	}
	dA = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, l, bP, c)
	a = m.M
	bR = dA
Q:
	if 0 <= bR {
		goto R
	}
	d = 191
	e = c
a:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		h = d
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		h = d
		goto b
	}
	cc = d
	cd = e
S:
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	h = cc
	goto b
c:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if c != 0 {
		goto O
	}
	h = 192
	goto b
i:
	switch l2 + -1 {
	case 0:
		be = G
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	case 8:
		goto T
	default:
		goto E
	}
j:
	ck = m.G1
	cl = Fn4667(m, l3, l1+l2<<2, b+64, b+112, l2, H, ck+103078)
	a = m.M
	if cl < 0 {
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cm != 0 {
		goto U
	}
	cn = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[78])))
	aF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aF {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aF + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
U:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG != 0 {
		T = aG
		goto W
	}
	co = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[79])))
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aH + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	T = p
W:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aI != 0 {
		U = aI
		goto Y
	}
	cp = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aJ {
		goto Z
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aJ + 1
Z:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aK
	U = aK
Y:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aL != 0 {
		V = aL
		goto aa
	}
	cr = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aM {
		goto ab
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = aM + 1
ab:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aN
	V = aN
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aO != 0 {
		W = aO
		goto ac
	}
	ct = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aP {
		goto ad
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aP + 1
ad:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	W = aQ
ac:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aR != 0 {
		X = aR
		goto ae
	}
	cv = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aS {
		goto af
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aS + 1
af:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aT
	X = aT
ae:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aU != 0 {
		Y = aU
		goto ag
	}
	cx = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aV {
		goto ah
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = aV + 1
ah:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aW
	Y = aW
ag:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aX != 0 {
		Z = aX
		goto ai
	}
	cz = m.G31
	aY = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aY {
		goto aj
	}
	cA = m.G31
	*(*int32)(unsafe.Add(a, uint32(cA))) = aY + 1
aj:
	aZ = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aZ
	Z = aZ
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a0 != 0 {
		aa = a0
		goto ak
	}
	cB = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < a1 {
		goto al
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = a1 + 1
al:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a2
	aa = a2
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a3 != 0 {
		ab = a3
		goto am
	}
	cD = m.G31
	a4 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < a4 {
		goto an
	}
	cE = m.G31
	*(*int32)(unsafe.Add(a, uint32(cE))) = a4 + 1
an:
	a5 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a5
	ab = a5
am:
	if l2 != 0 {
		t = T
		u = U
		v = V
		w = W
		x = X
		y = Y
		z = Z
		A = aa
		B = ab
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cF != 0 {
		t = T
		u = U
		v = V
		w = W
		x = X
		y = Y
		z = Z
		A = aa
		B = ab
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 123923
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, q+123345, b+32)
	a = m.M
	goto e
k:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aE {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aE + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	goto j
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aD {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aD + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	goto k
m:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aC {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aC + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	goto l
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aB {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aB + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	goto m
o:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aA {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aA + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	goto n
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < az {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = az + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	goto o
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ay {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ay + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	goto p
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ax {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ax + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	goto q
D:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aw {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aw + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = I
	goto r
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bf {
		bg = be
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bf + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bg = cJ
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	if bg != 0 {
		goto ay
	}
	cK = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[78])))
	bh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bh {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bh + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
ay:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bi != 0 {
		al = bi
		goto aA
	}
	cL = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[79])))
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bj + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	al = s
aA:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bk != 0 {
		am = bk
		goto aC
	}
	cM = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < bl {
		goto aD
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = bl + 1
aD:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	am = bm
aC:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bn != 0 {
		an = bn
		goto aE
	}
	cO = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < bo {
		goto aF
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = bo + 1
aF:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bp
	an = bp
aE:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bq != 0 {
		ao = bq
		goto aG
	}
	cQ = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < br {
		goto aH
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = br + 1
aH:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	ao = bs
aG:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bt != 0 {
		ap = bt
		goto aI
	}
	cS = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < bu {
		goto aJ
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = bu + 1
aJ:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bv
	ap = bv
aI:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bw != 0 {
		aq = bw
		goto aK
	}
	cU = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < bx {
		goto aL
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = bx + 1
aL:
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = by
	aq = by
aK:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bz != 0 {
		ar = bz
		goto aM
	}
	cW = m.G31
	bA = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < bA {
		goto aN
	}
	cX = m.G31
	*(*int32)(unsafe.Add(a, uint32(cX))) = bA + 1
aN:
	bB = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	ar = bB
aM:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bC != 0 {
		as = bC
		goto aO
	}
	cY = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < bD {
		goto aP
	}
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bD + 1
aP:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bE
	as = bE
aO:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bF != 0 {
		t = al
		u = am
		v = an
		w = ao
		x = ap
		y = aq
		z = ar
		A = as
		B = bF
		goto c
	}
	c0 = m.G31
	bG = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < bG {
		goto aQ
	}
	c1 = m.G31
	*(*int32)(unsafe.Add(a, uint32(c1))) = bG + 1
aQ:
	bH = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bH
	t = al
	u = am
	v = an
	w = ao
	x = ap
	y = aq
	z = ar
	A = as
	B = bH
	goto c
t:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bd + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	be = r
	goto s
u:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bc {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bc + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	goto t
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bb {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bb + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	goto u
w:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ba {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ba + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ag
	goto v
x:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a9 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a9 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = af
	goto w
y:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a8 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a8 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ae
	goto x
z:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a7 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	goto y
T:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a6 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a6 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ac
	goto z
F:
	bI = n + 7301
	goto G
H:
	bJ = 1
	goto I
J:
	bK = n + 123923
	goto K
P:
	dB = m.Env.PyObject_SetAttr(m, l, bP, c)
	a = m.M
	bR = dB
	goto Q
R:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto A
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	if bT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[90])))
	g = Fn4397(m, dD)
	a = m.M
	if g == 0 {
		h = 202
		goto b
	}
	dE = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[91])))
	dF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bV == 0 {
		goto aZ
	}
	dG = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, g, bU)
	a = m.M
	i = dG
a0:
	if i != 0 {
		goto a1
	}
	d = 202
	e = g
	goto a
aZ:
	dH = m.Env.PyObject_GetAttr(m, g, bU)
	a = m.M
	i = dH
	goto a0
a1:
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto B
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[92])))
	dK = m.Env.PyObject_RichCompare(m, i, dJ, int32(5))
	a = m.M
	bY = Fn4687(m, dK)
	a = m.M
	if 0 <= bY {
		goto a2
	}
	D = 202
	E = i
a3:
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b8 {
		h = D
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b9
	if b9 != 0 {
		h = D
		goto b
	}
	cc = D
	cd = E
	goto S
a2:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto C
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if bY == 0 {
		goto d
	}
	dL = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[89])))
	dM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if b2 == 0 {
		goto a4
	}
	dN = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, l, b1)
	a = m.M
	j = dN
a5:
	if j != 0 {
		goto a6
	}
	h = 203
	goto b
d:
	b5 = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < b6 {
		au = b5
		goto g
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = b6 + 1
	au = b7
	goto g
a4:
	dO = m.Env.PyObject_GetAttr(m, l, b1)
	a = m.M
	j = dO
	goto a5
a6:
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[93])))
	dR = m.Env.PyObject_SetItem(m, j, dQ, B)
	a = m.M
	if !(0 <= dR) {
		D = 203
		E = j
		goto a3
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b3 {
		goto d
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b4
	if b4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto d
}
func Fn7169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, cH, b, c, cI, cJ, aQ, cK, cL, cM, A, aR, cN, as, cO, P int32
	var aS, aT, cP, cQ, cR, aU, p, cS, cT, at, au, aV, aW, aX, aY, aZ int32
	var Q, B, a0, cU, k, a1, a2, a3, a4, av, aw, cV, ax, cW, a5, a6 int32
	var a7, a8, cX, cY, cZ, c0, c1, a9, c2, ay, ba, bb, bc, s, t, bd int32
	var R, c3, be, c4, c5, c6, c7, c8, bf, q, C, S, bg, T, c9, bh int32
	var da, db, dc, dd, de, bi, bj, bk, l, n, bl, bm, az, U, bn, bo int32
	var bp, df, ai, bq, br, dg, dh, di, bs, V, dj, bt, dk, dl, dm, dn int32
	var do, W, D, bu, bv, aA, aB, dp, bw, aC, bx, by, dq, dr, bz, ds int32
	var dt, aj, du, dv, X, aD, bA, bB, dw, dx, bC, bD, dy, dz, ak, dA int32
	var dB, Y, aE, bE, bF, dC, dD, o, bG, aF, dE, dF, u, dG, bH, dH int32
	var bI, dI, dJ, r, bJ, bK, dK, dL, aG, aH, bL, bM, bN, bO, Z, bP int32
	var bQ, aI, aa, bR, bS, bT, dM, dN, aJ, aK, bU, bV, bW, bX, aL, bY int32
	var ab, bZ, E, b0, b1, b2, b3, al, b4, b5, e, F, y, ac, b6, b7 int32
	var b8, dO, am, b9, ca, aM, aN, an, cb, cc, aO, cd, dP, ad, ao, ce int32
	var cf, dQ, cg, ch, ci, cj, ck, ae, dR, cl, dS, dT, dU, dV, dW, dX int32
	var dY, cm, cn, co, ap, G, cp, cq, cr, cs, dZ, i, j, ct, cu, cv int32
	var cw, cx, af, z, ag, ah, cy, cz, f, g, h, aP, H, I, J, K int32
	var cA, cB, v, w, x, cC, cD, cE, cF, d, d0, cG, aq, ar, d1, L int32
	var N int32
	var d2 int64
	_ = c1
	O = 0
	cH = m.G0
	b = cH - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cI {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	default:
		L = b
		N = O
	}
d:
	m.G0 = L + 32
	return N
m:
	d1 = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	L = ar
	N = d1
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6845(m, l0)
	a = m.M
	ar = aq
	goto m
a:
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if d0 == 0 {
		aq = b
		goto g
	}
	Fn7095(m, 1)
	a = m.M
	cG = m.G1
	Fn6832(m, cG+24435, d, cG+1506)
	a = m.M
	aq = b
	goto g
e:
	if w == 0 {
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cC {
		goto n
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cD
	if cD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if x == 0 {
		d = v
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		d = v
		goto a
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		d = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	d = v
	goto a
h:
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cA {
		v = H
		w = I
		x = K
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cB
	if cB != 0 {
		v = H
		w = I
		x = K
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	v = H
	w = I
	x = K
	goto e
b:
	aP = 0
	if h == aP {
		v = f
		w = g
		x = aP
		goto e
	}
	H = f
	I = g
	J = h
	K = aP
	goto h
f:
	cy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cy {
		goto u
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cz
	if cz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	f = af
	g = ag
	h = ah
	goto b
v:
	cx = 0
	af = cv
	z = cw
	ag = cx
	ah = cx
	goto f
w:
	cv = 493
	cw = A
	goto v
c:
	ct = 0
	cu = 493
	if i != 0 {
		af = cu
		z = i
		ag = j
		ah = ct
		goto f
	}
	v = cu
	w = j
	x = ct
	goto e
i:
	m.Env.PyErr_Clear(m)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cp {
		goto x
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cq
	if cq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < cs {
		aq = b
		goto g
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = cs + 1
	aq = b
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ad
	m.Env.PyObject_GC_Track(m, ap)
	a = m.M
	L = b
	N = ap
	goto d
T:
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[94])))
	cm = m.Env.X_PyObject_GC_New(m, dY)
	a = m.M
	if cm != 0 {
		ap = cm
		goto y
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cn {
		L = b
		N = O
		goto d
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = co
	if co != 0 {
		L = b
		N = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	L = b
	N = O
	goto d
U:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ck == 0 {
		f = F
		g = y
		h = e
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if ae == 0 {
		f = F
		g = y
		h = e
		goto b
	}
	dR = m.G63
	cl = *(*int32)(unsafe.Add(a, uint32(dR)))
	if ae == cl {
		G = e
		goto i
	}
	dS = m.G22
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.G29
	if ae == dT {
		f = F
		g = y
		h = e
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	if ae == dV {
		f = F
		g = y
		h = e
		goto b
	}
	dW = Fn6869(m, ae, cl)
	a = m.M
	if dW != 0 {
		G = e
		goto i
	}
	f = F
	g = y
	h = e
	goto b
o:
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aM
	if an == 0 {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cb {
		goto p
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cc
	if cc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cd {
		ad = aO
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cd + 1
	dP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ad = dP
V:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aN
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ce {
		goto q
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cf
	if cf != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	dQ = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[95])))
	if cg == 0 {
		goto T
	}
	ch = m.G1
	ci = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[95]))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(ch+948980+ci<<2+2488)))
	m.Env.X_Py_NewReference(m, cj)
	a = m.M
	ap = cj
	goto y
j:
	F = 502
	y = 0
	ac = Fn7112(m, e)
	a = m.M
	if ac == y {
		f = F
		g = y
		h = e
		goto b
	}
	b6 = Fn7091(m, l0, ac, b+28)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b7 {
		goto z
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b8
	if b8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	if b6 == 1 {
		goto W
	}
	if b6 != 0 {
		goto U
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aM = dO
	aN = e
	goto o
k:
	m.Env.PyErr_Clear(m)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		goto A
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	if bv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = W
	aA = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if aA != -1 {
		goto X
	}
	d = 494
	goto a
B:
	bm = l2
	az = bl
C:
	switch az {
	case 0:
		goto Y
	default:
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bm
	Fn6787(m, dg)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	di = Fn7126(m, l, dh)
	a = m.M
	if di == 0 {
		goto Z
	}
	i = l
	j = n
	goto c
S:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bk
	if l2 != 0 {
		e = bj
		goto j
	}
	f = 503
	g = bk
	h = bj
	goto b
R:
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	if l2 != 0 {
		goto aa
	}
	S = 502
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bg == 0 {
		f = S
		g = C
		h = q
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if T == 0 {
		f = S
		g = C
		h = q
		goto b
	}
	c9 = m.G63
	bh = *(*int32)(unsafe.Add(a, uint32(c9)))
	if T == bh {
		G = q
		goto i
	}
	da = m.G22
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.G29
	if T == db {
		f = S
		g = C
		h = q
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if T == dd {
		f = S
		g = C
		h = q
		goto b
	}
	de = Fn6869(m, T, bh)
	a = m.M
	if de == 0 {
		f = S
		g = C
		h = q
		goto b
	}
	G = q
	goto i
Q:
	s = *(*int32)(unsafe.Add(a, uint32(c)+36))
	t = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	if l2 != 0 {
		goto ab
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bd == 0 {
		i = t
		j = s
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if R == 0 {
		i = t
		j = s
		goto c
	}
	c3 = m.G63
	be = *(*int32)(unsafe.Add(a, uint32(c3)))
	if R == be {
		W = t
		D = s
		goto k
	}
	c4 = m.G22
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.G29
	if R == c5 {
		i = t
		j = s
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if R == c7 {
		i = t
		j = s
		goto c
	}
	c8 = Fn6869(m, R, be)
	a = m.M
	if c8 == 0 {
		i = t
		j = s
		goto c
	}
	W = t
	D = s
	goto k
P:
	cJ = m.G5
	if l2 == cJ {
		goto ac
	}
	aQ = 490
	if l2 == 0 {
		d = aQ
		goto a
	}
	cK = m.G1
	cL = m.G10
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	m.Env.PyErr_SetString(m, cM, cK+34428)
	a = m.M
	d = aQ
	goto a
ac:
	A = m.Env.PyList_New(m, int32(0))
	a = m.M
	if A == 0 {
		d = 493
		goto a
	}
	aR = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[96])))
	as = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[97])))
	cO = *(*int32)(unsafe.Add(a, uint32(as)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, cN, as, cO)
	a = m.M
	if P == 0 {
		goto ad
	}
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aS {
		p = P
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aS + 1
	p = P
D:
	cS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cT = m.G43
	if cS == cT {
		goto ae
	}
	aZ = -2147483647
	Q = p
	B = 0
	a0 = b + 20
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	cU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cU
	k = Fn6824(m, Q, a0, aZ)
	a = m.M
	if B == 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto r
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
E:
	av = 493
	aw = 0
	if k != 0 {
		goto ag
	}
	af = av
	z = A
	ag = aw
	ah = 0
	goto f
ad:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto ah
	}
	cP = m.G11
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, aT, cQ)
	a = m.M
	if cR == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aU = Fn6835(m, as)
	a = m.M
	if aU == 0 {
		goto w
	}
	p = aU
	goto D
ae:
	at = *(*int32)(unsafe.Add(a, uint32(p)+8))
	au = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aV {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aV + 1
ai:
	aW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aW + 1
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	aZ = 2
	Q = at
	B = au
	a0 = b + 16
	goto af
ag:
	cV = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[98])))
	if ax != cW {
		goto ak
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a5 <= 1073741823 {
		goto al
	}
	bc = k
am:
	l = A
	n = bc
	bl = 0
	goto B
G:
	if 1073741823 < ay {
		goto H
	}
	bb = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bc = ba
	goto am
ak:
	a7 = *(*int32)(unsafe.Add(a, uint32(ax)+40))
	if a7 == 0 {
		goto an
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if a8 != 0 {
		goto ao
	}
an:
	cX = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cX
	cY = m.G1
	cZ = m.G10
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, cY+30297, b)
	a = m.M
	af = av
	z = A
	ag = aw
	ah = k
	goto f
al:
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	ay = a6
	ba = k
	goto G
ao:
	a9 = m.T0[a8].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if a9 == 0 {
		af = av
		z = A
		ag = aw
		ah = k
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	ay = c2
	ba = a9
	goto G
ab:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bf {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bf + 1
ap:
	l = t
	n = s
	bl = 1
	goto B
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bi {
		aM = l2
		aN = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bi + 1
	aM = l2
	aN = q
	goto o
aq:
	bm = df
	az = 1
	goto C
Z:
	az = 0
	goto C
ar:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bs == 0 {
		i = l
		j = n
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if V == 0 {
		i = l
		j = n
		goto c
	}
	dj = m.G63
	bt = *(*int32)(unsafe.Add(a, uint32(dj)))
	if V == bt {
		W = l
		D = n
		goto k
	}
	dk = m.G22
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.G29
	if V == dl {
		i = l
		j = n
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if V == dn {
		i = l
		j = n
		goto c
	}
	do = Fn6869(m, V, bt)
	a = m.M
	if do == 0 {
		i = l
		j = n
		goto c
	}
	W = l
	D = n
	goto k
Y:
	U = Fn7112(m, n)
	a = m.M
	if U == 0 {
		i = l
		j = n
		goto c
	}
	bn = Fn7091(m, l0, U, b+28)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
I:
	if bn == 1 {
		goto as
	}
	if bn != 0 {
		goto ar
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ar = b
	goto m
X:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dp = m.G5
	if aB != dp {
		goto at
	}
	bw = m.Env.PyLong_FromSsize_t(m, aA)
	a = m.M
	if bw != 0 {
		goto au
	}
	d = 496
	goto a
l:
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[97])))
	o = Fn6822(m, dD)
	a = m.M
	if o != 0 {
		goto av
	}
	d = 502
	goto a
at:
	dq = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+87)))
	if dr&1 != 0 {
		goto aw
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bz
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dt
	aj = 498
	du = m.G10
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	X = Fn6824(m, dv, b+20, -2147483647)
	a = m.M
	if X == bz {
		d = aj
		goto a
	}
	aD = 0
	Fn6868(m, X, aD, aD, aD)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bA {
		d = aj
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bB
	if bB != 0 {
		d = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	d = aj
	goto a
au:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto l
aw:
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[100])))
	bC = Fn7117(m, aB, dx)
	a = m.M
	if !(0 <= bC) {
		d = 499
		goto a
	}
	if bC == 0 {
		goto l
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bD
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dz
	ak = 500
	dA = m.G25
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	Y = Fn6824(m, dB, b+20, -2147483647)
	a = m.M
	if Y == bD {
		d = ak
		goto a
	}
	aE = 0
	Fn6868(m, Y, aE, aE, aE)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		d = ak
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		d = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	d = ak
	goto a
av:
	bG = 0
	aF = 502
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[102])))
	u = Fn6822(m, dF)
	a = m.M
	if u == 0 {
		H = aF
		I = bG
		J = o
		K = 0
		goto h
	}
	dG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[103])))
	dH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bI == 0 {
		goto ax
	}
	dI = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, u, bH)
	a = m.M
	r = dI
ay:
	if r == 0 {
		H = aF
		I = bG
		J = o
		K = u
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bJ {
		goto J
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	if bK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	dK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dL = m.G43
	if dK == dL {
		goto az
	}
	Z = r
	bP = -2147483646
	bQ = b + 20
	aI = 0
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	d2 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d2
	aa = Fn6824(m, Z, bQ, bP)
	a = m.M
	Fn6787(m, aI)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
K:
	if aa != 0 {
		goto aB
	}
	bT = 0
	H = aF
	I = bT
	J = o
	K = bT
	goto h
ax:
	dJ = m.Env.PyObject_GetAttr(m, u, bH)
	a = m.M
	r = dJ
	goto ay
az:
	aG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bL {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bL + 1
aC:
	bM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bM {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bM + 1
aD:
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bO
	if bO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	Z = aG
	bP = 3
	bQ = b + 16
	aI = aH
	goto aA
aB:
	dM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dN = m.G43
	if dM == dN {
		goto aE
	}
	aL = 0
	bY = -2147483647
	ab = o
	bZ = b + 20
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	E = Fn6824(m, ab, bZ, bY)
	a = m.M
	Fn6787(m, aL)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b0 {
		goto M
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b1
	if b1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
M:
	b2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b2 {
		goto N
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b3
	if b3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
N:
	if E != 0 {
		goto aG
	}
	d = 502
	goto a
aE:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bU + 1
aH:
	bV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bV {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bV + 1
aI:
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto O
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	aL = aK
	bY = 2
	ab = aJ
	bZ = b + 16
	goto aF
aG:
	al = Fn7114(m, E)
	a = m.M
	if al == 0 {
		cv = 502
		cw = E
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b4 {
		e = al
		goto j
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b5
	if b5 != 0 {
		e = al
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	e = al
	goto j
W:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b9 {
		goto t
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ca
	if ca != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ar = b
	goto m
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
	Fn6832(m, ci+79895, h, ci+1506)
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
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[104])))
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
	c2 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[96])))
	ah = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[104])))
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
	m.Env.PyErr_SetString(m, co, cm+34428)
	a = m.M
	h = ar
	goto b
as:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = as
	at = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[96])))
	X = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[97])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[98])))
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
	cJ = m.Env.PyErr_Format(m, cI, cG+30297, b)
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
	bu = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[95])))
	if bu == 0 {
		goto aF
	}
	bv = m.G1
	bw = bu + -1
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[95]))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(bv+948980+bw<<2+2488)))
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
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[94])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[105])))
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
	Fn8628(m, cq+4472, h, cq+775)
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
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[106])))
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
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[106])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[106])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[105])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[106])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[107])))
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
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[107])))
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
	N = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[107])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[105])))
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
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[108])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[105])))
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[108])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[108])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[108])))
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
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[109])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[110])))
	aq = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[111])))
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
	*(*int32)(unsafe.Add(a, uint32(l))) = cj + 4522
	d5 = m.G15
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, cj+76954, l)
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
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[109])))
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
	P = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[109])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	dk = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[113])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 30434
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, B+123345, b)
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
	Fn8947(m, bX+101819, 210, bX+967)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 30434
	dh = m.G10
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, J+123345, b+32)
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
	cc = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[114])))
	W = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[115])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[116])))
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
	Fn8947(m, bN+101819, e, bN+967)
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
	b6 = Fn9245(m, l3, ad, b+56, S, b+72, l2, A, b5+103078, S)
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
	b1 = Fn9245(m, l3, ad, b+56, P, b+72, l2, A, b0+103078, P)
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
	bn = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[117])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[118])))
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
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[119])))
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
	by = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[120])))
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
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[121])))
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
	aB = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[117])))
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
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[122])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[123])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[124])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[125])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[126])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[127])))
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
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[128])))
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
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[129])))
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
	be = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[127])))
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
	bD = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[120])))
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
	base.MemoryCopy(m, b+64, ci+816816, int32(68))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 50582
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30434
	dr = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto s
	}
	bA = o + 6331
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
	du = m.Env.PyErr_Format(m, dt, o+123345, b)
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
	Fn8947(m, cf+50548, 1065, cf+967)
	a = m.M
	cg = 0
x:
	m.G0 = b + 208
	return cg
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 50582
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 30434
	dE = m.G10
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, I+123345, b+32)
	a = m.M
	J = s
	goto c
a:
	bC = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[131])))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+164))
	al = *(*int32)(unsafe.Add(a, uint32(b)+160))
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	an = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[132])))
	if bD < 1 {
		goto m
	}
	dv = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if dv != 136 {
		goto m
	}
	bE = m.G1
	bF = bD + -1
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[132]))) = bF
	F = *(*int32)(unsafe.Add(a, uint32(bE+963908+bF<<2)+uint32(_consts[138])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[133])))
	dA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[134])))
	dB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[135])))
	dC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[136])))
	dD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[137])))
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
	ck = Fn9245(m, l3, l1+l2<<2, b+64, R, b+144, l2, L, cj+50582, R)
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
	S = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[130])))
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
	T = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[130])))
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
	t = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[130])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[130])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[130])))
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
	D = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[130])))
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
	bA = o + 7301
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
	Fn8947(m, b2+50548, 1065, b2+967)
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
	cQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 61615
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	cw = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto W
	}
	a0 = n + 6331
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
	cz = m.Env.PyErr_Format(m, cy, n+123345, b)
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
	Fn10781(m, bZ+61569, 160, bZ+933)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 61615
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, C+123345, b+32)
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
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[145])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[146])))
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
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[147])))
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
	b2 = Fn10947(m, l3, l1+l2<<2, b+112, b+64, l2, O, b1+61615)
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
	Y = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[144])))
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
	al = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[144])))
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
	a0 = n + 7301
	goto X
Y:
	a1 = 3
	goto Z
b:
	bo = m.G1
	Fn10781(m, bo+61569, 164, bo+933)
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
	Fn11698(m, b1+44407, d, b1+1714)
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
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[154])))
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
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[154])))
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
	at = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[151])))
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
	R = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[150])))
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
	m.Env.PyErr_SetString(m, b8, b6+78268)
	a = m.M
	c = l1
	d = aj
	goto a
af:
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[148])))
	ak = Fn11923(m, ca, cb)
	a = m.M
	if !(0 <= ak) {
		c = l1
		d = 712
		goto a
	}
	cc = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[149])))
	if ak == 0 {
		goto ad
	}
	cd = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[155])))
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
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[156])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[153])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[149])))
	W = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[152])))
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
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[157])))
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
	cP = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[149])))
	aa = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[158])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[159])))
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
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[160])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	dL = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[162])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 112280
	cJ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto U
	}
	a0 = w + 6331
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
	a2 = w + 30434
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, w+123345, b)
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
	Fn12445(m, a5+112016, 924, a5+903)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[163])))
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
	Fn12445(m, cu+112016, ah, cu+903)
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
	Fn12445(m, aZ+112016, 925, aZ+903)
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
	cE = Fn12564(m, l3, l1+l2<<2, b+64, ao, b+56, l2, al, cD+112280, ao)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 112280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 123923
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, T+123345, b+32)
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
	a0 = w + 7301
	goto V
W:
	a1 = 1
	goto X
Y:
	a2 = w + 123923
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
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[164])))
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
	bC = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[165])))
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
	o = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[166])))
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
	F = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[167])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[168])))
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
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[169])))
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
	m.Env.PyErr_SetString(m, dt, dr+20154)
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
	dt = *(*int64)(unsafe.Add(a, uint32(cE)+uint32(_consts[170])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 26327
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 123923
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, P+123345, b)
	a = m.M
b:
	cC = m.G1
	Fn13203(m, cC+26295, 332, cC+2568)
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
	Fn13203(m, cx+26295, K, cx+2568)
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
	aM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[171])))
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
	cG = Fn13324(m, l3, l1+l2<<2, b+56, b+52, l2, am, cF+26327, aK)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 26327
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 123923
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, N+123345, b+32)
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
	Fn13203(m, ab+26295, 335, ab+2568)
	a = m.M
	Fn13334(m, F, b+76, b+68, b+72)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[172])))
	aF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[173])))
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
	bJ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[174])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[175])))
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
